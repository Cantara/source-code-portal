package docs

import (
	"strings"
	"testing"
	"time"

	"github.com/cantara/source-code-portal/internal/lib/safehtml"
	"github.com/cantara/source-code-portal/internal/lib/texmath"
)

// TestMath: GitHub's three forms of a formula become MathML through the sanitiser; prices, escaped dollars, code and broken formulas do not.
func TestMath(t *testing.T) {
	r := &pipeline{policy: safehtml.New(), math: texmath.New(1)}
	render := func(src string) string { return r.render("docs/x.md", []byte(src), testLinks("docs")).HTML.String() }
	tests := []struct {
		src      string
		want     []string
		mustNot  []string
		formulas int
	}{
		{"Einstein: $E=mc^2$, done.", []string{`<p>Einstein: <math><mrow><mi>E</mi>`, `>2</mn></msup></mrow></math>, done.</p>`}, nil, 1},
		{"$$\n\\sum_{i=0}^n i = \\frac{n(n+1)}{2}\n$$\n", []string{`<math display="block"`, `<mfrac>`}, nil, 1},
		{"```math\n\\sqrt{2}\n```\n", []string{`<math display="block"`, `<msqrt>`}, []string{`<pre`}, 1},
		{"Inline $`a_1`$ form.", []string{`<msub><mi>a</mi><mn>1</mn></msub>`}, nil, 1},
		{"It costs $5 and $10 here.", []string{`It costs $5 and $10 here.`}, nil, 0},
		{"US$5 and US$10", []string{`US$5 and US$10`}, nil, 0},
		{"Not \\$x\\$ math.", []string{`Not $x$ math.`}, nil, 0},
		{"`$x$` in code", []string{`<code>$x$</code>`}, nil, 0},
		{"$ x$ and $x $", []string{`$ x$ and $x $`}, nil, 0},
		{"Broken $\\frac{1}{$ here", []string{`<code class="md-math-error">$\frac{1}{$</code>`}, nil, 0},
		{"Link $\\href{javascript:alert(1)}{x}$", []string{`<code class="md-math-error">`}, []string{`href=`}, 0},
		{"$$\n\\def\\a{\\a\\a}\\a\n$$\n", []string{`<pre class="md-math-error"><code>`}, nil, 0},
	}
	for _, tc := range tests {
		got := render(tc.src)
		for _, w := range tc.want {
			if !strings.Contains(got, w) {
				t.Errorf("%q:\n got %s\nwant it to contain %s", tc.src, got, w)
			}
		}
		for _, w := range tc.mustNot {
			if strings.Contains(got, w) {
				t.Errorf("%q: %s contains %s", tc.src, got, w)
			}
		}
		if n := strings.Count(got, "<math"); n != tc.formulas {
			t.Errorf("%q: %d formulas, want %d: %s", tc.src, n, tc.formulas, got)
		}
	}
	// Without a renderer (the feature always has one) a formula is its source.
	plain := (&pipeline{policy: safehtml.New()}).render("docs/x.md", []byte("$x^2$"), testLinks("docs")).HTML.String()
	if !strings.Contains(plain, `<code class="md-math-skipped">$x^2$</code>`) {
		t.Errorf("without a renderer: %s", plain)
	}
}

// TestMathBudget: past maxFormulas, or past the document's time, formulas stay their source, marked skipped and not as errors.
func TestMathBudget(t *testing.T) {
	r := &pipeline{policy: safehtml.New(), math: texmath.New(1), mathBudget: time.Minute}
	src := strings.Repeat("$x$ ", maxFormulas+5)
	got := r.render("docs/x.md", []byte(src), testLinks("docs")).HTML.String()
	if n := strings.Count(got, "<math"); n != maxFormulas {
		t.Errorf("%d formulas rendered, want %d", n, maxFormulas)
	}
	if n := strings.Count(got, `<code class="md-math-skipped">`); n != 5 {
		t.Errorf("%d formulas skipped, want 5", n)
	}
	r.mathBudget = -time.Second // spent before the first formula
	got = r.render("docs/x.md", []byte("$x$ and\n\n$$\ny\n$$\n"), testLinks("docs")).HTML.String()
	if strings.Contains(got, "<math") || !strings.Contains(got, `<code class="md-math-skipped">$x$</code>`) ||
		!strings.Contains(got, `<pre class="md-math-skipped"><code>y</code></pre>`) {
		t.Errorf("past the time: %s", got)
	}
}

// TestMathRuntimeFreed: a document gives its runtime back, so the next one (a pool of one) is not left waiting.
func TestMathRuntimeFreed(t *testing.T) {
	r := &pipeline{policy: safehtml.New(), math: texmath.New(1)}
	for range 3 {
		if got := r.render("docs/x.md", []byte("$x$"), testLinks("docs")).HTML.String(); !strings.Contains(got, "<math>") {
			t.Fatalf("got %s", got)
		}
	}
}
