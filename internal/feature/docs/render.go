package docs

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"io"
	"net/url"
	"path"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	emoji "github.com/yuin/goldmark-emoji/v2"
	"github.com/yuin/goldmark-emoji/v2/definition"
	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer"
	gmhtml "github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/text"
	"github.com/yuin/goldmark/v2/util"
	xhtml "golang.org/x/net/html"

	"github.com/cantara/source-code-portal/internal/lib/safehtml"
	"github.com/cantara/source-code-portal/internal/lib/texmath"
	"github.com/cantara/source-code-portal/internal/lib/untrusted"
	"github.com/cantara/source-code-portal/internal/platform/snapshot"
)

// pipelineVersion is part of every stored document; a different value renders the stored source again. Bump it whenever the output
// for the same input changes (TestPipelineLock).
const pipelineVersion = 7

const (
	maxDocBytes      = 512 << 10 // rendered; the rest is cut at a line boundary
	maxFrontMatter   = 16 << 10
	maxNesting       = 64
	maxInlineStream  = 40 << 10
	maxStreamSquares = 2e9
	maxHighlight     = 4 << 10 // bytes per code block
	highlightBudget  = 1500 * time.Millisecond
	maxTitle         = 120
	maxDescription   = 300
	maxTOCText       = 120
)

// links is what a document's links and images resolve against.
type links struct {
	web     string // https://github.com/
	repo    snapshot.RepoKey
	dir     string           // the document's directory, "" at the root
	indexed map[string]bool  // repository paths with a portal page
	images  map[string]Image // filled with the images the document shows, by id
	notes   bool             // a release's notes in a page of other content: headings become bold paragraphs, images their alt text
}

// rendered is the outcome of the pipeline for one file.
type rendered struct {
	Title, Description string
	Order              int
	Hidden, Truncated  bool
	Format             string
	HTML               safehtml.SafeHTML
	Source             []byte
	TOC                []Heading
	State              snapshot.State
}

// pipeline renders documents: decode, front matter, truncate, shape guard, goldmark, formulas as MathML, link and image rewrite,
// chroma, sanitise.
type pipeline struct {
	policy *safehtml.Policy
	math   *texmath.Renderer // nil: formulas stay their source
	// mathBudget is the time a document's formulas may take; formulaBudget when zero.
	mathBudget time.Duration
}

// render runs the pipeline for the file at p (a repository path) with content b.
func (r *pipeline) render(p string, b []byte, l links) rendered {
	name := path.Base(p)
	b, ok := decodeText(b)
	if !ok {
		return rendered{Title: name, Format: "text", State: snapshot.StateUnsupported}
	}
	out := rendered{Title: name, Format: format(p, b), Order: noOrder, State: snapshot.StateOK}
	if len(b) > maxDocBytes {
		cut := bytes.LastIndexByte(b[:maxDocBytes], '\n')
		if cut < 0 {
			cut = maxDocBytes
		}
		for !utf8.Valid(b[:cut]) {
			cut--
		}
		b, out.Truncated = b[:cut], true
	}
	out.Source = b
	body := b
	if out.Format == "markdown" {
		var fm frontMatter
		fm, body = splitFrontMatter(b)
		out.Order, out.Hidden = fm.order, fm.hidden
		if !shapeOK(body) {
			out.Format = "text"
		}
		if out.Format == "markdown" {
			h, title, desc, toc, err := r.markdown(body, l)
			if err == nil {
				out.HTML, out.TOC = h, toc
				out.Title, out.Description = first(fm.title, title, name), first(fm.description, desc)
				return out
			}
			out.Format = "text"
		}
		out.Title, out.Description = first(fm.title, name), fm.description
	}
	out.HTML = safehtml.Text(string(body))
	return out
}

const noOrder = 1 << 30

func first(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}

// decodeText strips a BOM and replaces invalid UTF-8. UTF-16 and binary input are not text.
func decodeText(b []byte) ([]byte, bool) {
	if bytes.HasPrefix(b, []byte{0xfe, 0xff}) || bytes.HasPrefix(b, []byte{0xff, 0xfe}) {
		return nil, false
	}
	b = bytes.TrimPrefix(b, []byte("\ufeff"))
	head := b[:min(len(b), 8<<10)]
	if bytes.Count(head, []byte{0}) > len(head)/100 {
		return nil, false
	}
	if !utf8.Valid(b) {
		b = bytes.ToValidUTF8(b, []byte("\ufffd"))
	}
	return b, true
}

// format is markdown for .md and .markdown, and for an extensionless README that looks like Markdown; text otherwise.
func format(p string, b []byte) string {
	switch strings.ToLower(path.Ext(p)) {
	case ".md", ".markdown":
		return "markdown"
	case "":
		head := string(b[:min(len(b), 4<<10)])
		if strings.HasPrefix(head, "#") || strings.Contains(head, "```") || strings.Contains(head, "](") ||
			strings.Contains(head, "\n- ") || strings.Contains(head, "\n* ") {
			return "markdown"
		}
	}
	return "text"
}

// shapeOK is a linear check that keeps goldmark's time linear: bounded nesting, bounded inline streams (paragraph-like runs of
// non-blank lines) and a bounded sum of their squared lengths.
func shapeOK(b []byte) bool {
	var stream, squares float64
	for line := range bytes.Lines(b) {
		depth := 0
		for _, c := range line {
			switch c {
			case '>', '[', '(', '*', '_', '`', '<':
				depth++
			case ' ', '\t', '-', '+':
			default:
				goto counted
			}
		}
	counted:
		if depth > maxNesting {
			return false
		}
		if t := bytes.TrimSpace(line); len(t) == 0 || blockStart(t) {
			squares += stream * stream
			stream = 0
		}
		if stream += float64(len(line)); stream > maxInlineStream {
			return false
		}
	}
	return squares+stream*stream <= maxStreamSquares
}

// blockStart reports whether a trimmed line starts a block (list item, heading, table row, quote, fence), which ends an inline stream.
func blockStart(t []byte) bool {
	switch t[0] {
	case '-', '*', '+', '#', '|', '>', '`', '~', '<':
		return true
	}
	i := 0
	for i < len(t) && i < 9 && t[i] >= '0' && t[i] <= '9' {
		i++
	}
	return i > 0 && i < len(t) && (t[i] == '.' || t[i] == ')')
}

// markdown renders body to sanitised HTML and returns the first H1 text, the first paragraph text and the TOC.
func (r *pipeline) markdown(body []byte, l links) (safehtml.SafeHTML, string, string, []Heading, error) {
	deadline := time.Now().Add(highlightBudget)
	budget := r.mathBudget
	if budget == 0 {
		budget = formulaBudget
	}
	formulas := &mathWriter{tex: r.math, budget: budget}
	defer formulas.close()
	hl := &highlighter{deadline: deadline, math: formulas}
	p := parser.New(
		parser.WithExtensions(extension.NewGFMParser(), extension.NewFootnoteParser(), mathExtension{formulas},
			emoji.NewParser(emoji.WithEmojis(definition.Github()))),
		parser.WithAutoHeadingID(),
		parser.WithASTTransformers(util.Prioritized[parser.ASTTransformer](alerts{}, 100)),
	)
	md := gmhtml.New(
		gmhtml.WithExtensions(extension.NewGFMHTMLRenderer(), extension.NewFootnoteHTMLRenderer(), mathExtension{formulas},
			emoji.NewHTMLRenderer(emoji.WithRenderingMethod(emoji.Unicode))),
		gmhtml.WithUnsafe(),
		gmhtml.WithNodeRendererDecorator(ast.KindCodeBlock, func(gmhtml.NodeRenderer) gmhtml.NodeRenderer {
			return renderer.NodeRendererFunc(hl.render)
		}),
	)
	var buf bytes.Buffer
	if err := md.Render(&buf, body, p.Parse(body)); err != nil {
		return safehtml.SafeHTML{}, "", "", nil, err
	}
	rw, err := rewrite(buf.Bytes(), l)
	if err != nil {
		return safehtml.SafeHTML{}, "", "", nil, err
	}
	h, err := r.policy.Sanitize(rw.html)
	return h, rw.title, rw.description, rw.toc, err
}

// diagrams are the fenced languages the web UI draws in its frame (web/src/lib/diagram-protocol.ts diagramKinds,
// TestDiagramLanguages): they stay plain code, which the frame reads.
var diagrams = map[string]bool{"mermaid": true, "dot": true, "graphviz": true, "geojson": true, "topojson": true, "stl": true} //nolint:gochecknoglobals // lookup table

// highlighter renders code blocks, fenced ones with chroma token classes, within a per-block size and a per-document time budget; a
// ```math block is a displayed formula.
type highlighter struct {
	deadline time.Time
	math     *mathWriter
}

func (h *highlighter) render(w io.Writer, src []byte, n ast.Node, entering bool, _ renderer.Context) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	cb := n.(*ast.CodeBlock) //nolint:forcetypeassert // registered for this kind only
	code := cb.Value.Str(src)
	lang := ""
	if l, ok := cb.Language(src); ok && validLanguage(l) {
		lang = l
	}
	if strings.EqualFold(lang, "math") {
		h.math.write(w, strings.TrimSpace(code), true)
		return ast.WalkSkipChildren, nil
	}
	if lang == "" {
		_, _ = io.WriteString(w, "<pre><code>")
	} else {
		_, _ = fmt.Fprintf(w, `<pre class="chroma"><code class="language-%s">`, lang)
	}
	if lexer := lexers.Get(lang); lang != "" && !diagrams[strings.ToLower(lang)] && lexer != nil && len(code) <= maxHighlight && time.Now().Before(h.deadline) {
		if it, err := lexer.Tokenise(nil, code); err == nil {
			var out bytes.Buffer
			if chromahtml.New(chromahtml.WithClasses(true), chromahtml.PreventSurroundingPre(true)).Format(&out, styles.Fallback, it) == nil {
				_, _ = w.Write(out.Bytes())
				_, _ = io.WriteString(w, "</code></pre>\n")
				return ast.WalkSkipChildren, nil
			}
		}
	}
	_, _ = io.WriteString(w, html.EscapeString(code))
	_, _ = io.WriteString(w, "</code></pre>\n")
	return ast.WalkSkipChildren, nil
}

func validLanguage(l string) bool {
	if l == "" || len(l) > 32 {
		return false
	}
	for _, c := range l {
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') && !strings.ContainsRune("_+#.-", c) {
			return false
		}
	}
	return true
}

// alerts turns a blockquote that starts with [!NOTE], [!TIP], [!IMPORTANT], [!WARNING] or [!CAUTION] into a GitHub alert:
// class md-alert md-alert-<kind> and a p.md-alert-title.
type alerts struct{}

func (alerts) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	src := reader.Source()
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		bq, ok := n.(*ast.Blockquote)
		if !entering || !ok {
			return ast.WalkContinue, nil
		}
		p, ok := bq.FirstChild().(*ast.Paragraph)
		if !ok || len(p.Source()) == 0 {
			return ast.WalkContinue, nil
		}
		marker := strings.TrimSpace(p.Source()[0].Str(src))
		kind := ""
		for _, k := range []string{"NOTE", "TIP", "IMPORTANT", "WARNING", "CAUTION"} {
			if strings.EqualFold(marker, "[!"+k+"]") {
				kind = k
			}
		}
		if kind == "" {
			return ast.WalkContinue, nil
		}
		for c := p.FirstChild(); c != nil; {
			next := c.NextSibling()
			p.RemoveChild(c)
			if t, ok := c.(*ast.Text); ok && (t.SoftLineBreak() || t.HardLineBreak()) {
				break
			}
			c = next
		}
		if p.ChildCount() == 0 {
			bq.RemoveChild(p)
		}
		title := ast.NewParagraph()
		title.SetAttribute("class", text.NewMultiLineValue("md-alert-title", text.IdentityDecoder))
		title.AppendChild(ast.NewText(text.NewSingleLineValueFromString(kind[:1]+strings.ToLower(kind[1:]), text.IdentityDecoder)))
		bq.InsertBefore(bq.FirstChild(), title)
		bq.SetAttribute("class", text.NewMultiLineValue("md-alert md-alert-"+strings.ToLower(kind), text.IdentityDecoder))
		return ast.WalkSkipChildren, nil
	})
}

// rewritten is the output of rewrite.
type rewritten struct {
	html               []byte
	title, description string
	toc                []Heading
}

// rewrite resolves links and images, prefixes ids with doc-, drops what the policy would strip anyway in a way that keeps the text
// (images without a usable source become their alt text), and collects the first H1, the first paragraph and the h2/h3 headings. It
// works on the HTML, so raw HTML in Markdown is treated like rendered Markdown.
func rewrite(in []byte, l links) (rewritten, error) {
	w := rewriter{l: l}
	z := xhtml.NewTokenizer(bytes.NewReader(in))
	for {
		tt := z.Next()
		if tt == xhtml.ErrorToken {
			if errors.Is(z.Err(), io.EOF) {
				w.out.html = w.buf.Bytes()
				return w.out, nil
			}
			return w.out, z.Err()
		}
		tok := z.Token()
		switch tt {
		case xhtml.CommentToken, xhtml.DoctypeToken:
			continue
		case xhtml.TextToken:
			if w.capture != nil {
				w.capture.WriteString(tok.Data)
			}
		case xhtml.StartTagToken, xhtml.SelfClosingTagToken:
			if !w.start(&tok, tt == xhtml.StartTagToken) {
				continue
			}
		case xhtml.EndTagToken:
			if !w.end(tok) {
				continue
			}
		}
		w.buf.WriteString(tok.String())
	}
}

// rewriter is rewrite's state over the tokens of one document.
type rewriter struct {
	l       links
	out     rewritten
	buf     bytes.Buffer
	capture *strings.Builder // text of the heading or paragraph being collected
	tag, id string           // the collected element's tag and id
	pic     *picture         // the <picture> being read: its sources for the dark and light themes
}

// start rewrites a start tag in place, and reports whether it is written.
func (w *rewriter) start(tok *xhtml.Token, opens bool) bool {
	if w.l.notes {
		switch tok.Data {
		case "img":
			w.buf.WriteString(html.EscapeString(attr(tok.Attr, "alt")))
			return false
		case "h1", "h2", "h3", "h4", "h5", "h6":
			w.buf.WriteString("<p><strong>")
			return false
		}
	}
	if w.pictureTag(tok) {
		return false
	}
	as, keep := rewriteAttrs(tok.Data, tok.Attr, w.l)
	if !keep {
		if tok.Data == "img" {
			w.buf.WriteString(html.EscapeString(attr(tok.Attr, "alt")))
		}
		return false
	}
	tok.Attr = as
	if w.capture == nil && opens && (tok.Data == "h1" && w.out.title == "" || tok.Data == "h2" || tok.Data == "h3" ||
		tok.Data == "p" && w.out.description == "") {
		w.capture, w.tag, w.id = &strings.Builder{}, tok.Data, attr(tok.Attr, "id")
	}
	return true
}

// end handles an end tag: the collected heading or paragraph ends; it reports whether the tag is written.
func (w *rewriter) end(tok xhtml.Token) bool {
	switch {
	case tok.Data == "picture":
		w.pic = nil
		return false
	case tok.Data == "source":
		return false
	case w.l.notes && len(tok.Data) == 2 && tok.Data[0] == 'h' && tok.Data[1] >= '1' && tok.Data[1] <= '6':
		w.buf.WriteString("</strong></p>")
		return false
	}
	if w.capture == nil || tok.Data != w.tag {
		return true
	}
	t := untrusted.Text(w.capture.String(), maxTOCText+1)
	switch w.tag {
	case "h1":
		w.out.title = untrusted.Text(t, maxTitle)
	case "p":
		w.out.description = untrusted.Text(w.capture.String(), maxDescription)
	default:
		if w.id != "" && t != "" {
			w.out.toc = append(w.out.toc, Heading{Level: int(w.tag[1] - '0'), ID: w.id, Text: untrusted.Text(t, maxTOCText)})
		}
	}
	w.capture = nil
	return true
}

func attr(as []xhtml.Attribute, key string) string {
	for _, a := range as {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

// rewriteAttrs returns the attributes of one start tag, and false when the tag is dropped.
func rewriteAttrs(tag string, as []xhtml.Attribute, l links) ([]xhtml.Attribute, bool) {
	switch tag {
	case "source", "picture":
		return nil, false
	case "input":
		if !strings.EqualFold(attr(as, "type"), "checkbox") {
			return nil, false
		}
	}
	out := as[:0:0]
	external, marked := false, ""
	for _, a := range as {
		switch a.Key {
		case "name", "srcset", "rel", "loading", "referrerpolicy":
			continue
		case "id":
			if !strings.HasPrefix(a.Val, "doc-") {
				a.Val = "doc-" + a.Val
			}
		case "href":
			if tag != "a" {
				continue
			}
			if a.Val, external = l.link(a.Val); a.Val == "" {
				continue
			}
		case "src":
			if tag != "img" {
				continue
			}
			marked = themeMark(a.Val)
			if a.Val = l.image(a.Val); a.Val == "" {
				return nil, false
			}
		}
		out = append(out, a)
	}
	switch {
	case tag == "img" && attr(out, "src") == "":
		return nil, false
	case tag == "img":
		if !slices.ContainsFunc(out, func(a xhtml.Attribute) bool { return a.Key == "alt" }) {
			out = append(out, xhtml.Attribute{Key: "alt"})
		}
		out = append(out, xhtml.Attribute{Key: "loading", Val: "lazy"}, xhtml.Attribute{Key: "referrerpolicy", Val: "no-referrer"})
		if marked != "" {
			out = withClass(out, marked)
		}
	case tag == "a" && external:
		out = append(out, xhtml.Attribute{Key: "rel", Val: "noopener noreferrer nofollow ugc"})
	}
	return out, true
}

// link resolves an href: fragments get the doc- prefix, indexed documents their portal page, other repository paths their GitHub
// page; http, https and mailto stay. external is true for links that leave the portal.
func (l links) link(href string) (string, bool) {
	href = strings.TrimSpace(href)
	if frag, ok := strings.CutPrefix(href, "#"); ok {
		if frag == "" {
			return "", false
		}
		if !strings.HasPrefix(frag, "doc-") {
			frag = "doc-" + frag
		}
		return "#" + frag, false
	}
	u, err := url.Parse(href)
	switch {
	case err != nil || href == "":
		return "", false
	case u.Scheme == "http" || u.Scheme == "https" || u.Scheme == "mailto":
		return u.String(), true
	case u.Scheme != "" || u.Host != "":
		return "", false
	}
	p, dir, ok := l.resolve(u.Path)
	if !ok {
		return "", false
	}
	if p == "" {
		return l.web + string(l.repo), true
	}
	frag := ""
	if u.Fragment != "" {
		frag = "#" + u.Fragment
	}
	if l.indexed[p] && !dir {
		if frag != "" {
			frag = "#doc-" + strings.TrimPrefix(u.Fragment, "doc-")
		}
		return snapshot.DocPage(l.repo, p) + frag, false
	}
	kind := "blob"
	if dir {
		kind, p = "tree", p+"/"
	}
	return l.web + string(l.repo) + "/" + kind + "/HEAD/" + escapePath(p) + frag, true
}

// image resolves an img src to its address on the portal and records the image: a repository path, or an absolute https URL.
// Anything else is "".
func (l links) image(src string) string {
	u, err := url.Parse(strings.TrimSpace(src))
	var img Image
	switch {
	case err != nil || src == "":
		return ""
	case u.Scheme == "https" && u.Host != "":
		u.Fragment, u.RawFragment = "", ""
		img.URL = u.String()
	case u.Scheme != "" || u.Host != "":
		return ""
	default:
		p, dir, ok := l.resolve(u.Path)
		if !ok || dir || p == "" {
			return ""
		}
		img.Path = p
	}
	img.ID = imageID(img)
	if l.images != nil {
		l.images[img.ID] = img
	}
	return "/images/" + string(l.repo) + "/" + img.ID
}

// imageID names an image within its repository: 16 bytes of SHA-256 over its path or URL, hex.
func imageID(img Image) string {
	ref := img.URL
	if img.Path != "" {
		ref = "path:" + img.Path
	}
	sum := sha256.Sum256([]byte(ref))
	return hex.EncodeToString(sum[:16])
}

// resolve turns a relative path into a repository path; a leading / is repository-relative. ok is false above the root.
func (l links) resolve(p string) (string, bool, bool) {
	dir := strings.HasSuffix(p, "/")
	if !strings.HasPrefix(p, "/") {
		p = l.dir + "/" + p
	}
	clean := path.Clean("/" + p)
	if strings.Contains(p, "..") {
		// path.Clean keeps the result at the root; refuse paths that tried to leave it.
		depth := 0
		for _, seg := range strings.Split(p, "/") {
			switch seg {
			case "", ".":
			case "..":
				if depth--; depth < 0 {
					return "", false, false
				}
			default:
				depth++
			}
		}
	}
	return strings.TrimPrefix(clean, "/"), dir, true
}

func escapePath(p string) string { return (&url.URL{Path: p}).EscapedPath() }

// picture is what a <picture> says of its pictures for the two themes: the first address of the srcset of its sources whose media
// asks for prefers-color-scheme dark or light (GitHub's way of a picture per theme).
type picture struct{ dark, light string }

func (p *picture) read(as []xhtml.Attribute) {
	if p == nil {
		return
	}
	media := strings.ToLower(strings.ReplaceAll(attr(as, "media"), " ", ""))
	first, _, _ := strings.Cut(strings.TrimSpace(attr(as, "srcset")), ",")
	src, _, _ := strings.Cut(strings.TrimSpace(first), " ")
	switch {
	case src == "":
	case strings.Contains(media, "prefers-color-scheme:dark") && p.dark == "":
		p.dark = src
	case strings.Contains(media, "prefers-color-scheme:light") && p.light == "":
		p.light = src
	}
}

// pictureTag handles the tags a <picture> is made of, and reports whether it took the token: a picture's start and its sources are
// read into w.pic; its img, when a source for the dark theme can be shown, is written first as the dark theme's picture, then
// becomes the light theme's (the light source, else, when that cannot be shown, the img's own), each shown in its theme only. With
// no dark picture to show, the img is as written, in both themes. The picture ends at its img, so one never closed themes no other.
func (w *rewriter) pictureTag(tok *xhtml.Token) bool {
	switch {
	case tok.Data == "picture":
		w.pic = &picture{}
		return true
	case tok.Data == "source":
		w.pic.read(tok.Attr)
		return true
	case tok.Data == "img" && w.pic != nil:
		p := *w.pic
		w.pic = nil
		dark, keep := rewriteAttrs("img", themedImage(tok.Attr, p.dark, "md-dark-only"), w.l)
		if p.dark == "" || !keep {
			return false
		}
		w.buf.WriteString((&xhtml.Token{Type: xhtml.StartTagToken, Data: "img", Attr: dark}).String())
		light := themedImage(tok.Attr, p.light, "md-light-only")
		if _, ok := rewriteAttrs("img", slices.Clone(light), w.l); !ok {
			light = themedImage(tok.Attr, "", "md-light-only")
		}
		tok.Attr = light
	}
	return false
}

// themedImage is an img's attributes with src (when given) and the class that shows it in one theme only.
func themedImage(as []xhtml.Attribute, src, class string) []xhtml.Attribute {
	out := make([]xhtml.Attribute, 0, len(as)+1)
	for _, a := range as {
		if a.Key == "src" && src != "" {
			a.Val = src
		}
		out = append(out, a)
	}
	return withClass(out, class)
}

// themeMark is the class GitHub's address markers ask for: an image shown in the dark or the light theme only.
func themeMark(src string) string {
	switch {
	case strings.HasSuffix(src, "#gh-dark-mode-only"):
		return "md-dark-only"
	case strings.HasSuffix(src, "#gh-light-mode-only"):
		return "md-light-only"
	}
	return ""
}

// withClass adds a class to the attributes, to the class attribute there is or to a new one.
func withClass(as []xhtml.Attribute, class string) []xhtml.Attribute {
	for i, a := range as {
		if a.Key == "class" {
			if !slices.Contains(strings.Fields(a.Val), class) {
				as[i].Val = strings.TrimSpace(a.Val + " " + class)
			}
			return as
		}
	}
	return append(as, xhtml.Attribute{Key: "class", Val: class})
}
