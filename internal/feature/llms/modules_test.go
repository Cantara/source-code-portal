package llms

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/cantara/source-code-portal/internal/platform/snapshot"
)

const modulesFacet snapshot.Facet[[]Module] = "modules"

func TestModules(t *testing.T) {
	s := fixture()
	core := s.Repos["acme/core"]
	modulesFacet.Set(core, []Module{
		{Path: "", Label: "core", Kind: "aggregator", Members: []string{"crates/a", "crates/b c"}},
		{Path: "crates/a", Label: "a [x](https://evil.example)", Kind: "module", Language: "Rust", BuildTool: "Cargo", Parent: "",
			Links:     []ModuleLink{{To: "crates/a/src-tauri", Kind: "bridge", Via: "Tauri"}, {To: "crates/b c", Kind: "build", Via: "b"}},
			Contracts: []string{"openapi.json"}},
		{Path: "crates/b c", Label: "b", Kind: "module", Language: "Rust", BuildTool: "Cargo"},
	}, snapshot.Freshness{})
	docs, fresh := docsFacet.Get(core)
	docsFacet.Set(core, append(docs, Doc{Path: "crates/b c/README.md", Module: true, Hidden: true, Source: []byte("# B\n\nThe b crate.\n")}), fresh)
	o := options()
	o.Modules = func(e *snapshot.RepoEntry) []Module { m, _ := modulesFacet.Get(e); return m }
	l := New(func(context.Context) *snapshot.Snapshot { return s }, "https://scp.example", o)
	h := handler(l)
	h.(interface {
		Handle(string, http.Handler)
	}).Handle("GET /repos/{owner}/{name}/modules/{path...}", l.Module())

	b := get(h, "/repos/acme/core/modules/crates/b%20c.md").Body.String()
	for _, want := range []string{"module: \"crates/b c\"", "# b\n", "## Used by\n\n- [a \\[x\\]\\(https://evil.example\\)](https://scp.example/repos/acme/core/modules/crates/a)", "## README\n\n# B\n\nThe b crate."} {
		if !strings.Contains(b, want) {
			t.Errorf("module page lacks %q:\n%s", want, b)
		}
	}
	a := get(h, "/repos/acme/core/modules/crates/a.md").Body.String()
	for _, want := range []string{"- API: openapi.json\n", "- Joined with: `src-tauri` (Tauri)\n", "## Uses\n\n- [b](https://scp.example/repos/acme/core/modules/crates/b%20c): b\n"} {
		if !strings.Contains(a, want) {
			t.Errorf("crates/a lacks %q:\n%s", want, a)
		}
	}
	if strings.Contains(a, "modules/crates/a/src-tauri") {
		t.Errorf("a pair's half is linked as a module:\n%s", a)
	}
	for _, p := range []string{"/repos/acme/core/modules/nope.md", "/repos/acme/evil/modules/crates/a.md"} {
		if w := get(h, p); w.Code != 404 {
			t.Errorf("%s: %d", p, w.Code)
		}
	}
	if idx := get(h, "/llms.txt").Body.String(); !strings.Contains(idx, "  - [b](https://scp.example/repos/acme/core/modules/crates/b%20c.md): `crates/b c`, Rust, Cargo\n") {
		t.Errorf("llms.txt lacks the module:\n%s", idx)
	}
	k := get(h, "/knowledge.yaml").Body.String()
	if !strings.Contains(k, "path: \"repos/acme/core/modules/crates/b%20c.md\"") || strings.Contains(k, "crates/b c/README") {
		t.Errorf("knowledge.yaml:\n%s", k)
	}
}
