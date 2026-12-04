package docs

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/cantara/source-code-portal/internal/lib/safehtml"
	"github.com/cantara/source-code-portal/internal/lib/texmath"
	"github.com/cantara/source-code-portal/internal/platform/snapshot"
)

func testLinks(dir string) links {
	return links{web: "https://github.com/", repo: "acme/x", dir: dir, indexed: map[string]bool{"README.md": true, "docs/setup.md": true}}
}

func TestRender(t *testing.T) {
	src := "---\ntitle: The X\norder: 2\nextra: kept\n---\n# Heading One\n\nFirst *para*graph.\n\n## Setup\n\n## Setup\n\n" +
		"> [!NOTE]\n> Mind the gap.\n\n" +
		"See [setup](docs/setup.md#run), [code](src/main.go), [dir](src/), [top](#setup), [ext](https://e.org), [bad](javascript:x), [up](../../x).\n\n" +
		"![logo](img/logo.png) ![remote](https://e.org/a.png) ![insecure](http://e.org/a.png)\n\n" +
		"<p align=\"center\"><img src=\"img/b.png\" onerror=\"x\" srcset=\"a.png 2x\"></p>\n\n" +
		"```go\nfunc main() {}\n```\n\n```mermaid\ngraph TD\n```\n\n- [x] done\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\nNote[^1].\n\n[^1]: Foot.\n" +
		"<script>alert(1)</script>\n"
	r := &pipeline{policy: safehtml.New()}
	l := testLinks("")
	l.images = map[string]Image{}
	got := r.render("README.md", []byte(src), l)
	h := got.HTML.String()
	if len(l.images) != 3 || l.images["2b1558de6b38c18220eb77d05cf786e6"].Path != "img/logo.png" || l.images["4702d2316f48165aa2bf05493dbf6734"].URL != "https://e.org/a.png" {
		t.Errorf("images = %+v", l.images)
	}
	for _, want := range []string{
		`<h1 id="doc-heading-one">Heading One</h1>`,
		`<h2 id="doc-setup">Setup</h2>`, `<h2 id="doc-setup-1">Setup</h2>`,
		`<blockquote class="md-alert md-alert-note">`, `<p class="md-alert-title">Note</p>`, `Mind the gap.`,
		`href="/repos/acme/x/docs/docs/setup#doc-run"`,
		`href="https://github.com/acme/x/blob/HEAD/src/main.go" rel="noopener noreferrer nofollow ugc"`,
		`href="https://github.com/acme/x/tree/HEAD/src/"`,
		`href="#doc-setup"`, `href="https://e.org" rel="noopener noreferrer nofollow ugc"`,
		`<img src="/images/acme/x/2b1558de6b38c18220eb77d05cf786e6" alt="logo" loading="lazy" referrerpolicy="no-referrer">`,
		`<img src="/images/acme/x/4702d2316f48165aa2bf05493dbf6734"`, `insecure`,
		`<p align="center"><img src="/images/acme/x/553a2a7c9198fb4248495296b1c27aa5" alt="" loading="lazy" referrerpolicy="no-referrer"></p>`,
		`<pre class="chroma"><code class="language-go"><span class="kd">func</span>`,
		`<pre class="chroma"><code class="language-mermaid">graph TD`,
		`<input checked="" disabled="" type="checkbox">`, `<table>`,
		`href="#doc-fn:1"`, `id="doc-fn:1"`,
	} {
		if !strings.Contains(h, want) {
			t.Errorf("missing %s", want)
		}
	}
	for _, bad := range []string{"<script", "javascript", "onerror", "srcset", "http://e.org", "../../x", "[!NOTE]"} {
		if strings.Contains(h, bad) {
			t.Errorf("holds %s", bad)
		}
	}
	if got.Title != "The X" || got.Order != 2 || got.Description != "First paragraph." || got.Format != "markdown" ||
		got.State != snapshot.StateOK || !strings.HasPrefix(string(got.Source), "---\ntitle") {
		t.Errorf("render = %+v", got)
	}
	if len(got.TOC) != 2 || got.TOC[0] != (Heading{Level: 2, ID: "doc-setup", Text: "Setup"}) {
		t.Errorf("toc = %+v", got.TOC)
	}
	if testing.Verbose() {
		t.Log(h)
	}
}

func TestRenderStates(t *testing.T) {
	r := &pipeline{policy: safehtml.New()}
	tests := []struct {
		path, src         string
		format            string
		state             snapshot.State
		truncated, hidden bool
		title             string
	}{
		{"README.rst", "Title\n=====\n<b>x</b>", "text", snapshot.StateOK, false, false, "README.rst"},
		{"README", "# Hello\n", "markdown", snapshot.StateOK, false, false, "Hello"},
		{"README", "plain words\n", "text", snapshot.StateOK, false, false, "README"},
		{"README.md", "\xff\xfeh\x00i\x00", "text", snapshot.StateUnsupported, false, false, "README.md"},
		{"README.md", strings.Repeat("\x00", 100), "text", snapshot.StateUnsupported, false, false, "README.md"},
		{"docs/a.md", "---\nhidden: true\n---\nbody\n", "markdown", snapshot.StateOK, false, true, "a.md"},
		{"docs/a.md", "---\nx: &a 1\n---\nbody\n", "markdown", snapshot.StateOK, false, false, "a.md"},
		{"docs/big.md", strings.Repeat("line of text\n\n", 50000), "markdown", snapshot.StateOK, true, false, "big.md"},
		{"docs/deep.md", strings.Repeat(">", 100) + " x\n", "text", snapshot.StateOK, false, false, "deep.md"},
		{"docs/long.md", strings.Repeat("word ", 10000), "text", snapshot.StateOK, false, false, "long.md"},
	}
	for _, tc := range tests {
		got := r.render(tc.path, []byte(tc.src), testLinks("docs"))
		if got.Format != tc.format || got.State != tc.state || got.Truncated != tc.truncated || got.Hidden != tc.hidden || got.Title != tc.title {
			t.Errorf("%s %.20q: format %s, state %s, truncated %v, hidden %v, title %q", tc.path, tc.src, got.Format, got.State, got.Truncated,
				got.Hidden, got.Title)
		}
		if got.Format == "text" && got.State == snapshot.StateOK && !strings.HasPrefix(got.HTML.String(), "<pre>") {
			t.Errorf("%s: text not in <pre>: %.60s", tc.path, got.HTML)
		}
		if len(got.Source) > maxDocBytes {
			t.Errorf("%s: source of %d bytes", tc.path, len(got.Source))
		}
	}
}

func TestRenderBounds(t *testing.T) {
	r := &pipeline{policy: safehtml.New()}
	for name, tc := range map[string]struct {
		src    string
		format string // markdown when the guard admits it, text when it is rejected
	}{
		"brackets":   {strings.Repeat("[", 400<<10), "text"},
		"emphasis":   {strings.Repeat("*a _b ", 80<<10), "text"},
		"links":      {strings.Repeat("[a](b) ", 70<<10), "text"},
		"backticks":  {strings.Repeat("`", 400<<10), "text"},
		"paragraphs": {strings.Repeat("some *words* and [links](x) in a line\n", 1000) + "\n", "markdown"},
		"lists":      {strings.Repeat("- a *b* [c](d)\n  - e\n", 20<<10), "markdown"},
		"code":       {strings.Repeat("```go\nfunc f() { return }\n```\n", 15<<10), "markdown"},
		"html":       {strings.Repeat("<div>\n", 70<<10), "markdown"},
		"tables":     {"|a|b|\n|-|-|\n" + strings.Repeat("|1|*2*|\n", 50<<10), "markdown"},
		"emphasis2":  {strings.Repeat("*a* _b_ **c** ", 2000) + "\n\n", "markdown"},
	} {
		start := time.Now()
		got := r.render("docs/x.md", []byte(tc.src), testLinks("docs"))
		if d := time.Since(start); d > slowdown*2*time.Second || got.Format != tc.format {
			t.Errorf("%s: %v, format %s, want %s", name, d, got.Format, tc.format)
		}
	}
}

// lockDigest pins the pipeline output for renderCorpus. When it changes, bump pipelineVersion and set the new digest.
const lockDigest = "d8db955e422d083a519d10ae30d40462091a996ab0717813c38f57e966cbf5e5"

// Front matter in a file with Windows line endings is front matter: its title, order and hidden are read and none of it is drawn.
func TestFrontMatterWithCRLF(t *testing.T) {
	src := strings.ReplaceAll("---\ntitle: Setup\nhidden: true\norder: 2\n---\n# Install\n\nBody text.\n", "\n", "\r\n")
	got := (&pipeline{policy: safehtml.New()}).render("docs/setup.md", []byte(src), testLinks("docs"))
	if html := got.HTML.String(); got.Title != "Setup" || !got.Hidden || got.Order != 2 || strings.Contains(html, "<hr") || strings.Contains(html, "title:") {
		t.Errorf("title %q, hidden %v, order %d, html %s", got.Title, got.Hidden, got.Order, html)
	}
}

func TestPipelineLock(t *testing.T) {
	r := &pipeline{policy: safehtml.New(), math: texmath.New(1)}
	h := sha256.New()
	fmt.Fprintf(h, "%d\n", pipelineVersion)
	for _, src := range renderCorpus {
		h.Write([]byte(r.render("docs/x.md", []byte(src), testLinks("docs")).HTML.String()))
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != lockDigest {
		t.Errorf("the pipeline output changed: bump pipelineVersion if needed and set lockDigest = %q", got)
	}
}

var renderCorpus = []string{ //nolint:gochecknoglobals // test table
	"# T\n\ntext *em* **strong** ~~del~~ `code` <kbd>K</kbd>\n",
	"> [!WARNING]\n> careful\n",
	"```python\nprint('x')\n```\n",
	"[a](./b.md) [c](../README.md#x) ![i](i.png) <img src=\"j.png\" width=\"40\">\n",
	"| a |\n|---|\n| 1 |\n\n- [ ] t\n\nx[^n]\n\n[^n]: y\n",
	"<details><summary>s</summary>\n\nbody\n</details>\n",
	"<picture><source media=\"(prefers-color-scheme: dark)\" srcset=\"d.png\"><img src=\"l.png\" alt=\"logo\"></picture>\n\n" +
		"![x](a.png#gh-dark-mode-only) :tada: :octocat:\n",
	"Euler $e^{i\\pi}+1=0$.\n\n$$\n\\int_0^1 x\\,dx\n$$\n\n```math\n\\frac{a}{b}\n```\n",
}

func FuzzRender(f *testing.F) {
	for _, s := range renderCorpus {
		f.Add(s)
	}
	f.Add("<a href=\"javascript:x\">[x](javascript:y)</a> ![](data:image/png;base64,x)")
	f.Add("$x$ $$\\frac{a}{b}$$ $`y`$ \\$ $\\text{<img src=x onerror=y>}$")
	r := &pipeline{policy: safehtml.New(), math: texmath.New(2)}
	f.Fuzz(func(t *testing.T, src string) {
		got := r.render("docs/x.md", []byte(src), testLinks("docs"))
		again, err := r.policy.Sanitize([]byte(got.HTML.String()))
		if err != nil || again != got.HTML {
			t.Fatalf("output is not a sanitiser fixpoint:\n%q\n%q", got.HTML, again)
		}
		if strings.Contains(strings.ToLower(got.HTML.String()), "javascript:") && !strings.Contains(strings.ToLower(src), "javascript:") {
			t.Fatalf("javascript: appeared from nowhere: %q", got.HTML)
		}
	})
}

// TestThemedImages: GitHub's two ways of a picture per theme, and emoji shortcodes.
func TestThemedImages(t *testing.T) {
	r := &pipeline{policy: safehtml.New()}
	render := func(src string) string { return r.render("docs/x.md", []byte(src), testLinks("docs")).HTML.String() }
	tests := []struct {
		src      string
		want     []string
		mustNot  []string
		pictures int
	}{
		{`<picture><source media="(prefers-color-scheme: dark)" srcset="dark.png 2x, dark1.png"><source media="(prefers-color-scheme: light)" srcset="light.png"><img src="fallback.png" alt="Logo" width="200"></picture>`,
			[]string{`<img src="/images/acme/x/` + imageID(Image{Path: "docs/dark.png"}) + `" alt="Logo" width="200" class="md-dark-only"`,
				`<img src="/images/acme/x/` + imageID(Image{Path: "docs/light.png"}) + `" alt="Logo" width="200" class="md-light-only"`},
			[]string{"picture", "source", "srcset", "fallback"}, 2},
		{`<picture><source media="(prefers-color-scheme:dark)" srcset="https://e.org/d.svg"><img src="l.png" alt="L"></picture>`,
			[]string{`/images/acme/x/` + imageID(Image{URL: "https://e.org/d.svg"}) + `" alt="L" class="md-dark-only"`,
				`/images/acme/x/` + imageID(Image{Path: "docs/l.png"}) + `" alt="L" class="md-light-only"`}, nil, 2},
		// a dark source that cannot be shown leaves the img as written, in both themes
		{`<picture><source media="(prefers-color-scheme: dark)" srcset="http://e.org/d.png"><img src="l.png" alt="L"></picture>`,
			[]string{imageID(Image{Path: "docs/l.png"}) + `" alt="L" loading`}, []string{"md-dark-only", "md-light-only"}, 1},
		// a light source that cannot be shown gives way to the img's own
		{`<picture><source media="(prefers-color-scheme: dark)" srcset="d.png"><source media="(prefers-color-scheme: light)" srcset="../../up.png"><img src="l.png" alt="L"></picture>`,
			[]string{imageID(Image{Path: "docs/d.png"}) + `" alt="L" class="md-dark-only"`,
				imageID(Image{Path: "docs/l.png"}) + `" alt="L" class="md-light-only"`}, nil, 2},
		// a picture never closed ends at its img
		{`<picture><source media="(prefers-color-scheme: dark)" srcset="d.png"><img src="l.png" alt="L"><p><img src="other.png" alt="O"></p>`,
			[]string{imageID(Image{Path: "docs/other.png"}) + `" alt="O" loading`}, nil, 3},
		{`<picture><source media="(min-width: 600px)" srcset="wide.png"><img src="narrow.png" alt="N"></picture>`,
			[]string{imageID(Image{Path: "docs/narrow.png"})}, []string{"md-dark-only", "md-light-only", "wide"}, 1},
		{"![Dark](https://e.org/a.png#gh-dark-mode-only)![Light](https://e.org/b.png#gh-light-mode-only)",
			[]string{imageID(Image{URL: "https://e.org/a.png"}) + `" alt="Dark" loading="lazy" referrerpolicy="no-referrer" class="md-dark-only"`,
				imageID(Image{URL: "https://e.org/b.png"}) + `" alt="Light" loading="lazy" referrerpolicy="no-referrer" class="md-light-only"`},
			[]string{"gh-dark-mode-only"}, 2},
		{"Done :tada: :+1: and :octocat:, `:tada:` in code, 10:30:45.", []string{"Done 🎉 👍 and", ":octocat:", "<code>:tada:</code>", "10:30:45"}, nil, 0},
	}
	for _, tc := range tests {
		got := render(tc.src)
		for _, w := range tc.want {
			if !strings.Contains(got, w) {
				t.Errorf("%s:\n got %s\nwant it to contain %s", tc.src, got, w)
			}
		}
		for _, w := range tc.mustNot {
			if strings.Contains(got, w) {
				t.Errorf("%s: %s contains %s", tc.src, got, w)
			}
		}
		if n := strings.Count(got, "<img"); n != tc.pictures {
			t.Errorf("%s: %d images, want %d: %s", tc.src, n, tc.pictures, got)
		}
	}
}

// TestDiagramLanguages: the languages left unhighlighted for the frame are the ones the web UI draws (diagramKinds).
func TestDiagramLanguages(t *testing.T) {
	ts, err := os.ReadFile("../../../web/src/lib/diagram-protocol.ts")
	if err != nil {
		t.Fatal(err)
	}
	block := regexp.MustCompile(`(?s)export const diagramKinds = \{(.*?)\}`).FindSubmatch(ts)
	if block == nil {
		t.Fatal("diagramKinds not found")
	}
	web := map[string]bool{}
	for _, m := range regexp.MustCompile(`(\w+):`).FindAllSubmatch(block[1], -1) {
		web[string(m[1])] = true
	}
	if !maps.Equal(web, diagrams) {
		t.Errorf("web draws %v, the pipeline leaves %v unhighlighted", web, diagrams)
	}
	r := &pipeline{policy: safehtml.New()}
	for lang := range diagrams {
		got := r.render("docs/x.md", []byte("```"+lang+"\ndigraph { a -> b }\n```\n"), testLinks("docs")).HTML.String()
		if !strings.Contains(got, `<code class="language-`+lang+`">digraph { a -&gt; b }`) {
			t.Errorf("%s: %s", lang, got)
		}
	}
}
