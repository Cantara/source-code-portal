// Package safehtml holds SafeHTML, HTML that passed the portal's one sanitiser policy, and that policy.
package safehtml

import (
	"errors"
	"html"
	"regexp"

	"github.com/microcosm-cc/bluemonday"
)

// PolicyVersion changes whenever the policy's output changes; stored HTML of another version is rendered again.
const PolicyVersion = 4

const maxInput = 8 << 20

// ErrTooLarge is returned for input over 8 MiB.
var ErrTooLarge = errors.New("safehtml: input over 8 MiB")

// SafeHTML is sanitised HTML. Sanitize and Text are its only constructors; the zero value is empty.
type SafeHTML struct{ s string }

// String returns the HTML.
func (h SafeHTML) String() string { return h.s }

// Text returns s as escaped text in one <pre>.
func Text(s string) SafeHTML { return SafeHTML{"<pre>" + html.EscapeString(s) + "</pre>"} }

// Policy is the sanitiser. Build one with New and share it; it is safe for concurrent use.
type Policy struct{ p *bluemonday.Policy }

// Sanitize returns b reduced to the policy's elements, attributes and URLs.
func (p *Policy) Sanitize(b []byte) (SafeHTML, error) {
	if len(b) > maxInput {
		return SafeHTML{}, ErrTooLarge
	}
	return SafeHTML{string(p.p.SanitizeBytes(b))}, nil
}

// classToken is one allowed class: chroma token classes, language-*, alerts, footnotes, a picture's theme (md-dark-only,
// md-light-only), formulas (md-math-*, and the classes Temml
// writes for its stylesheet, web/src/styles/math.css).
const classToken = `(?:chroma|line|cl|[a-z]{1,3}[0-9]?|language-[A-Za-z0-9_+#.-]{1,32}|md-alert(?:-[a-z]+)?|footnotes?|footnote-(?:ref|backref)|task-list-item|` +
	`md-math(?:-[a-z]+)?|md-(?:dark|light)-only|(?:tml|wbk|chr|ff)-[a-z0-9-]{1,24}|mathcal|mathscr|menclose|upstrike|downstrike|sout|longdiv-(?:top|arc)|` +
	`phasor-(?:bottom|angle)|circle-pad|textcircle)`

// mathElements are the MathML Core elements formulas are written with (texmath). Not maction, mglyph, malignmark or annotation-xml:
// they act, load or hold HTML, and the last two are where mutation attacks between HTML and MathML start.
var mathElements = []string{"math", "semantics", "annotation", "mrow", "mi", "mn", "mo", "ms", "mtext", "mspace", "msup", "msub", //nolint:gochecknoglobals // lookup table
	"msubsup", "mfrac", "msqrt", "mroot", "mover", "munder", "munderover", "mtable", "mtr", "mtd", "mstyle", "merror", "mpadded",
	"mphantom", "menclose", "mmultiscripts", "mprescripts", "none"}

// New builds the policy: GitHub-flavoured Markdown output, highlighted code with classes, formulas as MathML, raw HTML that READMEs
// commonly use (details, kbd, sub, sup, aligned divs, sized images). Ids must carry the doc- prefix. Links are http, https, mailto or
// relative; images only the image proxy's. Everything else, including style, scripts, forms, embeds, svg and event handlers, is removed.
func New() *Policy {
	p := bluemonday.NewPolicy()
	p.AllowElements("p", "br", "hr", "h1", "h2", "h3", "h4", "h5", "h6", "blockquote", "pre", "code", "em", "strong", "del", "s", "b", "i",
		"u", "mark", "small", "kbd", "sub", "sup", "ul", "ol", "li", "dl", "dt", "dd", "table", "thead", "tbody", "tfoot", "tr", "caption",
		"details", "summary", "span", "div", "abbr", "cite", "q", "samp", "var", "ins", "figure", "figcaption")
	p.AllowAttrs("align").Matching(regexp.MustCompile(`^(?i:left|center|right)$`)).OnElements("div", "p", "td", "th", "img", "h1", "h2", "h3")
	p.AllowAttrs("colspan", "rowspan").Matching(bluemonday.Integer).OnElements("td", "th")
	p.AllowElements("td", "th")
	p.AllowAttrs("start").Matching(bluemonday.Integer).OnElements("ol")
	p.AllowAttrs("open").Matching(regexp.MustCompile(`^(?:|open)$`)).OnElements("details")
	p.AllowAttrs("title").Matching(bluemonday.Paragraph).OnElements("abbr", "a", "img")
	p.AllowAttrs("id").Matching(regexp.MustCompile(`^doc-[A-Za-z0-9_:.-]{1,100}$`)).Globally()
	p.AllowAttrs("class").Matching(regexp.MustCompile(`^` + classToken + `(?: ` + classToken + `)*$`)).Globally()
	p.AllowAttrs("role").Matching(regexp.MustCompile(`^doc-(?:noteref|backlink|endnotes)$`)).OnElements("a", "div", "section", "sup")
	p.AllowElements("section")

	allowMath(p)

	p.SkipElementsContent("script", "style", "iframe", "object", "embed", "svg", "form", "textarea", "select", "button", "noscript",
		"template", "audio", "video", "canvas", "mglyph", "malignmark", "annotation-xml", "maction")
	p.RequireParseableURLs(true)
	p.AllowURLSchemes("http", "https", "mailto")
	p.AllowRelativeURLs(true)
	p.AllowAttrs("href").OnElements("a")
	p.AllowAttrs("rel").Matching(regexp.MustCompile(`^noopener noreferrer nofollow ugc$`)).OnElements("a")
	p.AllowAttrs("src").Matching(regexp.MustCompile(`^/images/[^/?#]+/[^/?#]+/[0-9a-f]{32}$`)).OnElements("img") // the image proxy
	p.AllowAttrs("alt").Matching(bluemonday.Paragraph).OnElements("img")
	p.AllowAttrs("width", "height").Matching(regexp.MustCompile(`^[0-9]{1,4}%?$`)).OnElements("img")
	p.AllowAttrs("loading").Matching(regexp.MustCompile(`^lazy$`)).OnElements("img")
	p.AllowAttrs("referrerpolicy").Matching(regexp.MustCompile(`^no-referrer$`)).OnElements("img")
	p.AllowAttrs("type").Matching(regexp.MustCompile(`^checkbox$`)).OnElements("input")
	p.AllowAttrs("checked", "disabled").Matching(regexp.MustCompile(`^(?:|checked|disabled)$`)).OnElements("input")
	return &Policy{p}
}

// allowMath lets MathML through: its elements and the presentation attributes formulas use, each value of a fixed form; colours only as
// hex. No href, no style, no event handler, as everywhere.
func allowMath(p *bluemonday.Policy) {
	word := regexp.MustCompile(`^[a-z-]{1,32}$`)
	words := regexp.MustCompile(`^[a-z-]{1,32}(?: [a-z-]{1,32}){0,15}$`)
	flag := regexp.MustCompile(`^(?:true|false)$`)
	length := regexp.MustCompile(`^-?[0-9]{0,4}(?:\.[0-9]{1,4})?(?:em|ex|px|pt|mu|%)?$`)
	lengths := regexp.MustCompile(`^-?[0-9.]{1,8}(?:em|ex|px|pt|%)?(?: -?[0-9.]{1,8}(?:em|ex|px|pt|%)?){0,15}$`)
	p.AllowElements(mathElements...)
	p.AllowNoAttrs().OnElements(mathElements...) // bluemonday drops an unknown element left without attributes
	p.AllowAttrs("display").Matching(regexp.MustCompile(`^(?:block|inline)$`)).OnElements("math")
	p.AllowAttrs("encoding").Matching(regexp.MustCompile(`^application/x-tex$`)).OnElements("annotation")
	p.AllowAttrs("mathvariant", "notation").Matching(words).OnElements(mathElements...)
	p.AllowAttrs("form").Matching(regexp.MustCompile(`^(?:prefix|infix|postfix)$`)).OnElements("mo")
	p.AllowAttrs("stretchy", "fence", "separator", "largeop", "symmetric", "movablelimits", "accent", "accentunder", "displaystyle").
		Matching(flag).OnElements(mathElements...)
	p.AllowAttrs("lspace", "rspace", "width", "height", "depth", "voffset", "minsize", "maxsize", "linethickness").Matching(length).
		OnElements(mathElements...)
	p.AllowAttrs("scriptlevel").Matching(regexp.MustCompile(`^[+-]?[0-9]$`)).OnElements(mathElements...)
	p.AllowAttrs("columnalign", "rowalign", "columnlines", "rowlines").Matching(words).OnElements("mtable", "mtr", "mtd")
	p.AllowAttrs("columnspacing", "rowspacing").Matching(lengths).OnElements("mtable")
	p.AllowAttrs("frame").Matching(word).OnElements("mtable")
	p.AllowAttrs("mathcolor", "mathbackground").Matching(regexp.MustCompile(`^#[0-9A-Fa-f]{3,8}$`)).OnElements(mathElements...)
}
