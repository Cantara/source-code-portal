package texmath

import (
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
)

func TestMathML(t *testing.T) {
	r := New(1)
	tests := []struct {
		tex     string
		display bool
		want    []string
	}{
		{`x^2`, false, []string{`<math>`, `<msup><mi>x</mi><mn`, `>2</mn></msup>`}},
		{`\frac{a}{b}`, true, []string{`display="block"`, `<mfrac><mi>a</mi><mi>b</mi></mfrac>`}},
		{`\textcolor{red}{x}`, false, []string{`mathcolor="#ff0000"`}},
		// Temml writes the text's spaces as no-break spaces.
		{`\text{<img src=x onerror=alert(1)>}`, false, []string{`<mtext>&lt;img`, `alert(1)&gt;</mtext>`}},
	}
	for _, tc := range tests {
		got, err := r.MathML(tc.tex, tc.display)
		if err != nil {
			t.Fatalf("MathML(%q): %v", tc.tex, err)
		}
		for _, w := range tc.want {
			if !strings.Contains(got, w) {
				t.Errorf("MathML(%q) = %s, want it to contain %s", tc.tex, got, w)
			}
		}
		if strings.Contains(got, "style=\"color") {
			t.Errorf("MathML(%q) kept a colour style: %s", tc.tex, got)
		}
	}
}

// TestRefused: links, pictures and HTML commands are off, an endless macro ends, a broken formula and a long one are errors.
func TestRefused(t *testing.T) {
	r := New(1)
	for _, tex := range []string{`\href{javascript:alert(1)}{x}`, `\includegraphics{x.png}`, `\htmlStyle{color:red}{x}`, `\url{https://e.org}`,
		`\def\a{\a\a}\a`, `\frac{1}{`} {
		if got, err := r.MathML(tex, false); err == nil {
			t.Errorf("MathML(%q) = %s, want an error", tex, got)
		} else if strings.Contains(err.Error(), "\n") || strings.Contains(err.Error(), "position") {
			t.Errorf("MathML(%q) error %q, want one line without the position", tex, err)
		}
	}
	if _, err := r.MathML(strings.Repeat("x", MaxFormula+1), false); !errors.Is(err, ErrTooLong) {
		t.Errorf("long formula: %v, want ErrTooLong", err)
	}
	if got, err := r.MathML(`y`, false); err != nil || !strings.Contains(got, "<mi>y</mi>") {
		t.Errorf("after refusals: %q, %v", got, err)
	}
}

// TestConcurrent renders from many goroutines through a pool of two runtimes (run with -race).
func TestConcurrent(t *testing.T) {
	r := New(2)
	var wg sync.WaitGroup
	for i := range 16 {
		wg.Go(func() {
			tex := []string{`a+b`, `\sqrt{x}`, `\sum_{i=0}^n i`, `\frac{1}{`}[i%4]
			if _, err := r.MathML(tex, i%2 == 0); err != nil && tex != `\frac{1}{` {
				t.Errorf("MathML(%q): %v", tex, err)
			}
		})
	}
	wg.Wait()
}

// TestStyles: Temml's inline styles become classes and colour attributes; no style attribute is left.
func TestStyles(t *testing.T) {
	r := New(1)
	tests := []struct{ tex, want string }{
		{`\begin{pmatrix} a & b \\ c & d \end{pmatrix}`, `<mtd class="tml-pl-0 tml-pr-5">`},
		{`\boxed{y}`, `class="tml-pad-box tml-box"`},
		{`\begin{array}{c|c} a & b \\ \hline c & d \end{array}`, `tml-br-solid`},
		{`\colorbox{yellow}{x}`, `mathbackground="#FFFF00" class="tml-pad-color"`},
		{`\color{#00f}{z}`, `mathcolor="#00f"`},
	}
	for _, tc := range tests {
		got, err := r.MathML(tc.tex, true)
		if err != nil {
			t.Fatalf("MathML(%q): %v", tc.tex, err)
		}
		if strings.Contains(got, " style=") || !strings.Contains(got, tc.want) {
			t.Errorf("MathML(%q) = %s, want %s and no style", tc.tex, got, tc.want)
		}
	}
}

// TestStylesheet: web/src/styles/math.css holds every class styles writes.
func TestStylesheet(t *testing.T) {
	css, err := os.ReadFile("../../../web/src/styles/math.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range Classes() {
		if !strings.Contains(string(css), "."+c+" {") {
			t.Errorf("math.css has no rule for .%s", c)
		}
	}
}
