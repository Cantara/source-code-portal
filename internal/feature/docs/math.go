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

// maxFormulas is the most formulas a document renders as MathML; the rest stay their source.
const maxFormulas = 1000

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
	if c := block.PrecedingCharacter(); c < 0x80 && isAlnum(byte(c)) || c == '$' {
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
		switch {
		case line[i] == '\n' || line[i] == '\r':
			return -1
		case line[i] == '\\':
			i++ // \$ and \\ are the formula's
		case line[i] == '$':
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

func isAlnum(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' }

// mathWriter writes formulas as MathML within the document's budgets: a count, and the time the code blocks share. A formula Temml
// refuses, or one past a budget, is its source in a code element, as GitHub shows one it cannot render.
type mathWriter struct {
	tex      *texmath.Renderer
	deadline time.Time
	count    int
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
	out, err := "", error(nil)
	if m.tex == nil || m.count > maxFormulas || time.Now().After(m.deadline) {
		err = texmath.ErrTimeout
	} else {
		out, err = m.tex.MathML(tex, display)
	}
	switch {
	case err != nil && display:
		_, _ = io.WriteString(w, `<pre class="md-math-error"><code>`+html.EscapeString(tex)+"</code></pre>")
	case err != nil:
		_, _ = io.WriteString(w, `<code class="md-math-error">$`+html.EscapeString(tex)+"$</code>")
	default:
		_, _ = io.WriteString(w, out)
	}
}

// mathExtension adds the formulas to the parser and the renderer.
type mathExtension struct{ w *mathWriter }

func (e mathExtension) ParserOptions(*parser.Config) []parser.Option {
	return []parser.Option{parser.WithInlineParsers(util.Prioritized[parser.InlineParser](mathParser{}, 150))}
}

func (e mathExtension) RendererOptions(*gmhtml.Config) []gmhtml.Option {
	return []gmhtml.Option{gmhtml.WithNodeRenderers(map[ast.NodeKind]gmhtml.NodeRenderer{KindMath: gmhtml.NodeRendererFunc(e.w.render)})}
}
