package manifests

import (
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/cantara/source-code-portal/internal/platform/snapshot"
	"github.com/cantara/source-code-portal/internal/platform/store"
)

// declaredLinks are the links a tree's modules declare, "from -> to".
func declaredLinks(ms Modules) []string {
	out := []string{}
	for _, m := range ms.Nodes {
		for _, l := range m.Links {
			if l.Kind == LinkDeclared {
				out = append(out, m.Path+" -> "+l.To)
			}
		}
	}
	return out
}

func roleOfNode(ms Modules, p string) string {
	m, _ := ms.Node(p)
	return m.Role
}

// The same hints mean the same on every reader's tree: they work on the modules, whatever build files made them.
func TestDeclaredOnEveryReadersTree(t *testing.T) {
	bridged := []Hint{{Pattern: "clients/*", Role: RoleBridgeClient, Uses: []string{"bridge"}}}
	cases := []struct {
		name  string
		files map[string]string
	}{
		{"Maven reactor with clients in four languages", map[string]string{
			"pom.xml":                       pomOf("root", "pom", "api", "bridge"),
			"api/pom.xml":                   pomOf("api", ""),
			"bridge/pom.xml":                pomOf("bridge", ""),
			"clients/go/go.mod":             "module example.com/clients/go\n",
			"clients/rust/Cargo.toml":       "[package]\nname = \"rawdata-client\"\n",
			"clients/python/pyproject.toml": "[project]\nname = \"rawdata-client\"\n",
			"clients/ts/package.json":       `{"name":"rawdata-client"}`,
		}},
		{"Cargo workspace", map[string]string{
			"Cargo.toml":           "[workspace]\nmembers = [\"bridge\", \"clients/*\"]\n",
			"bridge/Cargo.toml":    "[package]\nname = \"bridge\"\n",
			"clients/a/Cargo.toml": "[package]\nname = \"a\"\n",
			"clients/b/Cargo.toml": "[package]\nname = \"b\"\n",
		}},
		{"Go work", map[string]string{
			"go.work":          "go 1.27\nuse (\n\t./bridge\n\t./clients/a\n\t./clients/b\n)\n",
			"bridge/go.mod":    "module example.com/bridge\n",
			"clients/a/go.mod": "module example.com/clients/a\n",
			"clients/b/go.mod": "module example.com/clients/b\n",
		}},
		{"npm workspace", map[string]string{
			"package.json":           `{"private":true,"workspaces":["bridge","clients/*"]}`,
			"bridge/package.json":    `{"name":"bridge"}`,
			"clients/a/package.json": `{"name":"a"}`,
			"clients/b/package.json": `{"name":"b"}`,
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ms := modulesOf(t, c.files)
			before := ms.Count()
			got := declared(ms, bridged)
			var clients []string
			for _, m := range got.Nodes {
				if strings.HasPrefix(m.Path, "clients/") {
					clients = append(clients, m.Path)
				}
			}
			if len(clients) < 2 {
				t.Fatalf("clients = %v in %+v", clients, nodes(got))
			}
			want := []string{}
			for _, p := range clients {
				want = append(want, p+" -> bridge")
				if r := roleOfNode(got, p); r != RoleBridgeClient {
					t.Errorf("%s: role %q, want bridge-client", p, r)
				}
			}
			if links := declaredLinks(got); !slices.Equal(links, want) {
				t.Errorf("declared links = %v, want %v", links, want)
			}
			// A bridge client is a module of its own: the count is what it was.
			if got.Count() != before {
				t.Errorf("count = %d, want %d", got.Count(), before)
			}
			if len(got.Problems) != len(ms.Problems) {
				t.Errorf("problems = %v", codes(got.Problems))
			}
			// The facet's value is shared by every reader of the snapshot: declared never changes it.
			if len(declaredLinks(ms)) != 0 || roleOfNode(ms, clients[0]) != "" {
				t.Error("the tree it was given changed")
			}
		})
	}
}

func TestDeclaredProblemsAndRoles(t *testing.T) {
	ms := modulesOf(t, map[string]string{
		"pom.xml":           pomOf("root", "pom", "api", "web", "admin"),
		"api/pom.xml":       pomOf("api", ""),
		"web/pom.xml":       pomOf("shared", ""),
		"admin/pom.xml":     pomOf("shared", ""),
		"site/package.json": `{"name":"site"}`,
	})
	got := declared(ms, []Hint{
		{Pattern: "site", Role: "docs"},
		{Pattern: "nothing/*", Role: "docs"},
		{Pattern: "api", Uses: []string{"missing", "shared", "web", "api"}},
	})
	if r := roleOfNode(got, "site"); r != "docs" {
		t.Errorf("site's role = %q, want docs", r)
	}
	if links := declaredLinks(got); !slices.Equal(links, []string{"api -> web"}) {
		t.Errorf("declared links = %v; a module never uses itself", links)
	}
	want := []string{
		"module-declared: scp.yaml's modules: nothing/* names no module",
		"module-declared: scp.yaml's modules: api uses missing, which names no module of this repository",
		"module-declared: scp.yaml's modules: api uses shared, which names 2 modules; use its path",
	}
	if c := codes(got.Problems); !slices.Equal(c, want) {
		t.Errorf("problems = %q, want %q", c, want)
	}
	if got.Problems[0].Pointer != "/modules/nothing~1*" {
		t.Errorf("pointer = %q", got.Problems[0].Pointer)
	}
}

// ModulesOf applies the hints SetHints keeps, for every reader, and only while they are kept.
func TestModulesOfAppliesHints(t *testing.T) {
	files := map[string]string{
		"pom.xml":                 pomOf("root", "pom", "bridge"),
		"bridge/pom.xml":          pomOf("bridge", ""),
		"clients/go/go.mod":       "module example.com/clients/go\n",
		"clients/rust/Cargo.toml": "[package]\nname = \"rawdata-client\"\n",
	}
	res, _ := run(t, New(map[string]GitHub{"gh": &repo{files: files}}), store.Item{})
	p := snapshot.NewPublisher(time.Hour, time.Hour, slog.New(slog.DiscardHandler), Graph())
	t.Cleanup(p.Close)
	entry := &snapshot.RepoEntry{Repo: snapshot.Repo{ID: snapshot.RepoID{Source: "gh", GitHubID: 1}, Owner: "acme", Name: "rawdata"}}
	p.Update(func(b *snapshot.Builder) {
		b.ReplaceSource("gh", []*snapshot.RepoEntry{entry}, nil, snapshot.SourceStatus{ID: "gh"})
		publish(b, store.Item{Repo: "acme/rawdata", State: res.State, Payload: res.Payload}, snapshot.Freshness{})
		b.UpdateRepo("acme/rawdata", func(e *snapshot.RepoEntry) {
			SetHints(e, []Hint{{Pattern: "clients/*", Role: RoleBridgeClient, Uses: []string{"bridge"}}}, snapshot.Freshness{})
		})
	})
	p.Flush()
	ms, _ := ModulesOf(p.Current().Repos["acme/rawdata"])
	if links := declaredLinks(ms); !slices.Equal(links, []string{"clients/go -> bridge", "clients/rust -> bridge"}) {
		t.Errorf("declared links = %v", links)
	}
	p.Update(func(b *snapshot.Builder) {
		b.UpdateRepo("acme/rawdata", func(e *snapshot.RepoEntry) { SetHints(e, nil, snapshot.Freshness{}) })
	})
	p.Flush()
	if ms, _ := ModulesOf(p.Current().Repos["acme/rawdata"]); len(declaredLinks(ms)) != 0 {
		t.Error("hints cleared, links still declared")
	}
}

// A declared role sets a module's build file aside as the path's role does (a sample's name is no package, and not the language), and
// only a module's: an aggregator's directory keeps the role its path gives, as the tree shows it.
func TestDeclaredRoleInTheIndexAndLanguage(t *testing.T) {
	e := &snapshot.RepoEntry{}
	modulesFacet.Set(e, Modules{Nodes: []Module{
		{Path: "demo", Kind: KindModule}, {Path: "clients/go", Kind: KindModule}, {Path: "agg", Kind: KindAggregator},
	}}, snapshot.Freshness{})
	SetHints(e, []Hint{{Pattern: "demo", Role: "samples"}, {Pattern: "clients/*", Role: RoleBridgeClient}, {Pattern: "agg", Role: "samples"}},
		snapshot.Freshness{})
	if r := roleIn(e, "demo", "demo"); !aside(r) {
		t.Errorf("demo: role %q is not set aside", r)
	}
	if r := roleIn(e, "clients/go", "client"); r != RoleBridgeClient || aside(r) {
		t.Errorf("clients/go: role %q, a bridge client is part of the repository", r)
	}
	if r := roleIn(e, "examples/x", "x"); r != "samples" {
		t.Errorf("examples/x: role %q, want the path's samples", r)
	}
	if r := roleIn(e, "agg", "agg"); r != "" {
		t.Errorf("agg: role %q, an aggregator takes no declared role", r)
	}
}

// A link a build file shows is not declared again: the module is listed once, as the build file links it.
func TestDeclaredNeverDuplicatesABuildLink(t *testing.T) {
	ms := Modules{Nodes: []Module{
		{Path: "a", Kind: KindModule, Links: []Link{{To: "b", Kind: "build", Via: "b"}}},
		{Path: "b", Kind: KindModule},
		{Path: "c", Kind: KindModule},
	}}
	got := declared(ms, []Hint{{Pattern: "a", Uses: []string{"b", "c"}}})
	a, _ := got.Node("a")
	want := []Link{{To: "b", Kind: "build", Via: "b"}, {To: "c", Kind: LinkDeclared, Via: "scp.yaml"}}
	if !slices.Equal(a.Links, want) {
		t.Errorf("links = %+v, want %+v", a.Links, want)
	}
}

// The merged tree is kept when the tree or the hints are published, whichever comes last, so a read applies nothing.
func TestModulesMergedOnPublish(t *testing.T) {
	e := &snapshot.RepoEntry{}
	SetHints(e, []Hint{{Pattern: "a", Uses: []string{"b"}}}, snapshot.Freshness{})
	tree := Modules{Nodes: []Module{{Path: "a", Kind: KindModule}, {Path: "b", Kind: KindModule}}}
	modulesFacet.Set(e, tree, snapshot.Freshness{})
	applyHints(e) // as publish does after setting the tree
	if ms, _ := ModulesOf(e); !slices.Equal(declaredLinks(ms), []string{"a -> b"}) {
		t.Errorf("hints first, then the tree: %v", declaredLinks(ms))
	}
	SetHints(e, nil, snapshot.Freshness{})
	if ms, _ := ModulesOf(e); len(declaredLinks(ms)) != 0 || len(ms.Nodes) != 2 {
		t.Errorf("hints cleared: %+v", ms)
	}
}
