package docs

import (
	"bytes"
	"html"
	"io"
	"time"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer"
	gmhtml "github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/text"
	"github.com/yuin/goldmark/v2/util"

	"github.com/cantara/source-code-portal/internal/lib/texmath"
)

const (
	// maxFormulas is the most formulas a document renders as MathML; the rest stay their source.
	maxFormulas = 1000
	// formulaBudget is the time a document's formulas may take, counted from when its runtime is free; the rest stay their source.
	formulaBudget = 5 * time.Second
)

// Math is a formula in a document: $…$ inline, $$…$$ displayed (GitHub's syntax); a ```math block is a code block (highlighter).
type Math struct {
	ast.BaseInline
	Tex     string
	Display bool
}

// KindMath is the node kind of a formula.
var KindMath = ast.NewNodeKind("Math") //nolint:gochecknoglobals // goldmark's node kinds are package values

// Kind implements ast.Node.
func (n *Math) Kind() ast.NodeKind { return KindMath }

// Dump implements ast.Node.
func (n *Math) Dump(_ []byte) *ast.NodeDump { return ast.NewNodeDump(n, map[string]any{"Tex": n.Tex}) }

func newMath(tex string, display bool) *Math {
	n := &Math{Tex: tex, Display: display}
	n.Init(n)
	return n
}

// mathParser reads $…$ and $$…$$ as GitHub does: an inline formula opens on a $ not after a letter or digit and not before a space,
// and closes on the first $ of the same line not after a space or a backslash and not before a digit; a displayed formula runs to the
// next $$, over lines of the same paragraph. $`…`$ is an inline formula too. \$ is a dollar sign, in a formula and out of one.
type mathParser struct{}

func (mathParser) Trigger() []byte { return []byte{'$'} }

func (mathParser) CloseBlock(ast.Node, parser.Context) {}

func (mathParser) Parse(_ ast.Node, block text.Reader, _ parser.Context) ast.Node {
	if c := block.PrecedingCharacter(); c == '$' || '0' <= c && c <= '9' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' {
		return nil
	}
	line, _ := block.PeekLine()
	if len(line) > 1 && line[1] == '$' {
		return displayed(block)
	}
	end := inlineEnd(line)
	if end < 0 {
		return nil
	}
	tex := string(line[1:end])
	if len(tex) > 1 && tex[0] == '`' && tex[len(tex)-1] == '`' {
		tex = tex[1 : len(tex)-1]
	}
	block.Advance(end + 1)
	return newMath(tex, false)
}

// inlineEnd returns the index of the $ that closes the inline formula opened at line[0], or -1.
func inlineEnd(line []byte) int {
	if len(line) < 3 || isSpace(line[1]) {
		return -1
	}
	for i := 2; i < len(line); i++ {
		switch line[i] {
		case '\n', '\r':
			return -1
		case '\\':
			i++ // \$ and \\ are the formula's
		case '$':
			if isSpace(line[i-1]) || (i+1 < len(line) && (line[i+1] >= '0' && line[i+1] <= '9')) {
				continue
			}
			return i
		}
	}
	return -1
}

// displayed reads $$…$$ from the reader at the opening $$, over the lines of the paragraph; nil when no $$ closes it.
func displayed(block text.Reader) ast.Node {
	l, pos := block.Position()
	block.Advance(2)
	var tex []byte
	for {
		line, _ := block.PeekLine()
		if line == nil {
			block.SetPosition(l, pos)
			return nil
		}
		for i := 0; i < len(line); i++ {
			switch line[i] {
			case '\\':
				i++
			case '$':
				if i+1 < len(line) && line[i+1] == '$' {
					tex = append(tex, line[:i]...)
					block.Advance(i + 2)
					if len(bytes.TrimSpace(tex)) == 0 {
						block.SetPosition(l, pos)
						return nil
					}
					return newMath(string(bytes.TrimSpace(tex)), true)
				}
			}
		}
		tex = append(tex, line...)
		if len(tex) > texmath.MaxFormula {
			block.SetPosition(l, pos)
			return nil
		}
		block.AdvanceLine()
	}
}

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' }

// mathWriter writes a document's formulas as MathML on one runtime (a texmath.Session, taken at the first formula), within its
// budgets: a count, and a time that starts once the runtime is free. A formula Temml refuses is its source marked md-math-error, as
// GitHub shows one it cannot render; one past a budget, or without a renderer, its source marked md-math-skipped.
type mathWriter struct {
	tex      *texmath.Renderer
	budget   time.Duration
	session  *texmath.Session
	deadline time.Time
	count    int
}

// close gives the runtime back.
func (m *mathWriter) close() {
	if m.session != nil {
		m.session.Close()
	}
}

func (m *mathWriter) render(w io.Writer, _ []byte, n ast.Node, entering bool, _ renderer.Context) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	f := n.(*Math) //nolint:forcetypeassert // registered for this kind only
	m.write(w, f.Tex, f.Display)
	return ast.WalkSkipChildren, nil
}

// write writes one formula; display wraps it in a block of its own.
func (m *mathWriter) write(w io.Writer, tex string, display bool) {
	m.count++
	if m.tex != nil && m.session == nil {
		m.session = m.tex.Session()
		m.deadline = time.Now().Add(m.budget)
	}
	if m.tex == nil || m.count > maxFormulas || time.Now().After(m.deadline) {
		source(w, "md-math-skipped", tex, display)
		return
	}
	out, err := m.session.MathML(tex, display)
	if err != nil {
		source(w, "md-math-error", tex, display)
		return
	}
	_, _ = io.WriteString(w, out)
}

// source writes a formula as its text in a code element of the class.
func source(w io.Writer, class, tex string, display bool) {
	if display {
		_, _ = io.WriteString(w, `<pre class="`+class+`"><code>`+html.EscapeString(tex)+"</code></pre>")
		return
	}
	_, _ = io.WriteString(w, `<code class="`+class+`">$`+html.EscapeString(tex)+"$</code>")
}

// mathExtension adds the formulas to the parser and the renderer.
type mathExtension struct{ w *mathWriter }

func (e mathExtension) ParserOptions(*parser.Config) []parser.Option {
	return []parser.Option{parser.WithInlineParsers(util.Prioritized[parser.InlineParser](mathParser{}, 150))}
}

func (e mathExtension) RendererOptions(*gmhtml.Config) []gmhtml.Option {
	return []gmhtml.Option{gmhtml.WithNodeRenderers(map[ast.NodeKind]gmhtml.NodeRenderer{KindMath: gmhtml.NodeRendererFunc(e.w.render)})}
}
