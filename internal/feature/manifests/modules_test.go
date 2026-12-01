package manifests

import (
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/cantara/source-code-portal/internal/lib/buildfile"
	"github.com/cantara/source-code-portal/internal/platform/httpapi/oapi"
	"github.com/cantara/source-code-portal/internal/platform/snapshot"
	"github.com/cantara/source-code-portal/internal/platform/store"
)

// pom is a POM with coordinates g:a, a packaging and modules.
func pomOf(a, packaging string, modules ...string) string {
	var b strings.Builder
	b.WriteString("<project><groupId>g</groupId><artifactId>" + a + "</artifactId><version>1</version>")
	if packaging != "" {
		b.WriteString("<packaging>" + packaging + "</packaging>")
	}
	if len(modules) > 0 {
		b.WriteString("<modules>")
		for _, m := range modules {
			b.WriteString("<module>" + m + "</module>")
		}
		b.WriteString("</modules>")
	}
	b.WriteString("</project>")
	return b.String()
}

// node is what a test compares of a module.
type node struct {
	Path, Kind, Role, Parent string
	Members                  []string
}

func nodes(ms Modules) []node {
	out := []node{}
	for _, m := range ms.Nodes {
		out = append(out, node{m.Path, m.Kind, m.Role, m.Parent, m.Members})
	}
	return out
}

func modulesOf(t *testing.T, files map[string]string) Modules {
	t.Helper()
	_, p := run(t, New(map[string]GitHub{"gh": &repo{files: files}}), store.Item{})
	return p.Modules
}

func codes(ps []snapshot.Problem) []string {
	out := []string{}
	for _, p := range ps {
		out = append(out, p.Code+": "+p.Message)
	}
	return out
}

func TestModules(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []node
		count int
	}{
		{"1 a Maven parent with three modules and a BOM", map[string]string{
			"pom.xml":     pomOf("parent", "pom", "a", "b", "c", "bom"),
			"a/pom.xml":   pomOf("a", ""),
			"b/pom.xml":   pomOf("b", "jar"),
			"c/pom.xml":   pomOf("c", ""),
			"bom/pom.xml": strings.Replace(pomOf("bom", "pom"), "</project>", "<dependencyManagement/></project>", 1),
		}, []node{{"a", "module", "", "", nil}, {"b", "module", "", "", nil}, {"c", "module", "", "", nil}, {"bom", "bom", "", "", nil}}, 3},
		{"2 a nested aggregator holding a parent of two, four levels", map[string]string{
			"pom.xml":            pomOf("root", "pom", "core", "agg"),
			"core/pom.xml":       pomOf("core", ""),
			"agg/pom.xml":        pomOf("agg", "pom", "w1", "w2", "deep"),
			"agg/w1/pom.xml":     pomOf("w1", ""),
			"agg/w2/pom.xml":     pomOf("w2", ""),
			"agg/deep/pom.xml":   pomOf("deep", "jar", "x", "y"),
			"agg/deep/x/pom.xml": pomOf("x", ""),
			"agg/deep/y/pom.xml": pomOf("y", ""),
		}, []node{{"core", "module", "", "", nil}, {"agg", "aggregator", "", "", []string{"agg/w1", "agg/w2", "agg/deep"}},
			{"agg/w1", "module", "", "agg", nil}, {"agg/w2", "module", "", "agg", nil},
			{"agg/deep", "module", "", "agg", []string{"agg/deep/x", "agg/deep/y"}},
			{"agg/deep/x", "module", "", "agg/deep", nil}, {"agg/deep/y", "module", "", "agg/deep", nil}}, 6},
		{"3 a Cargo workspace with globbed members and an exclude", map[string]string{
			"go.mod":                     "module m\n",
			"rust/Cargo.toml":            "[workspace]\nmembers = [\"crates/*\"]\nexclude = [\"crates/old\"]\n",
			"rust/crates/a/Cargo.toml":   "[package]\nname = \"a\"\n",
			"rust/crates/b/Cargo.toml":   "[package]\nname = \"b\"\n",
			"rust/crates/old/Cargo.toml": "[package]\nname = \"old\"\n",
		}, []node{{"", "module", "", "", nil}, {"rust", "aggregator", "", "", []string{"rust/crates/a", "rust/crates/b"}},
			{"rust/crates/a", "module", "", "rust", nil}, {"rust/crates/b", "module", "", "rust", nil},
			{"rust/crates/old", "module", "", "rust", nil}}, 4},
		{"4 a Cargo root with a package and a workspace", map[string]string{
			"Cargo.toml":          "[package]\nname = \"app\"\n[workspace]\nmembers = [\"crates/*\"]\n",
			"crates/a/Cargo.toml": "[package]\nname = \"a\"\n",
			"crates/b/Cargo.toml": "[package]\nname = \"b\"\n",
		}, []node{{"", "module", "", "", []string{"crates/a", "crates/b"}}, {"crates/a", "module", "", "", nil}, {"crates/b", "module", "", "", nil}}, 3},
		{"5 an npm workspace and a nested pnpm workspace", map[string]string{
			"package.json":                `{"private":true,"workspaces":["packages/*"]}`,
			"packages/a/package.json":     `{"name":"a"}`,
			"packages/b/package.json":     `{"name":"@acme/b"}`,
			"site/pnpm-workspace.yaml":    "packages:\n  - 'apps/*'\n  - '!apps/skip'\n",
			"site/apps/x/package.json":    `{"name":"x"}`,
			"site/apps/skip/package.json": `{"name":"skip"}`,
		}, []node{{"packages/a", "module", "", "", nil}, {"packages/b", "module", "", "", nil},
			{"site", "aggregator", "", "", []string{"site/apps/x"}}, {"site/apps/x", "module", "", "site", nil},
			{"site/apps/skip", "module", "", "site", nil}}, 4},
		{"6 a package.json with no name outside a workspace is tooling", map[string]string{
			"go.mod":           "module m\n",
			"web/package.json": `{"devDependencies":{"prettier":"3"}}`,
		}, []node{{"", "module", "", "", nil}}, 1},
		{"7 a mixed repository with no parent at the root", map[string]string{
			"backend/Cargo.toml": "[package]\nname = \"backend\"\n",
			"cli/go.mod":         "module example.com/cli\n",
			"web/package.json":   `{"name":"web"}`,
		}, []node{{"backend", "module", "", "", nil}, {"cli", "module", "", "", nil}, {"web", "module", "", "", nil}}, 3},
		{"8 a module nested by directory only", map[string]string{
			"app/pyproject.toml":   "[project]\nname = \"app\"\n",
			"app/web/package.json": `{"name":"app-web"}`,
		}, []node{{"app", "module", "", "", nil}, {"app/web", "module", "", "app", nil}}, 2},
		{"9 a Tauri pair is one module", map[string]string{
			"ui/package.json":         `{"name":"ui","dependencies":{"@tauri-apps/api":"2"}}`,
			"ui/src-tauri/Cargo.toml": "[package]\nname = \"ui-app\"\n",
			"server/Cargo.toml":       "[package]\nname = \"server\"\n",
		}, []node{{"server", "module", "", "", nil}, {"ui", "module", "", "", nil}}, 2},
		{"12 a cycle is broken", map[string]string{
			"a/pom.xml": pomOf("a", "jar", "../b"),
			"b/pom.xml": pomOf("b", "jar", "../a"),
		}, []node{{"a", "module", "", "", []string{"b"}}, {"b", "module", "", "a", nil}}, 2},
		{"15 test data, fixtures, samples and a listed test", map[string]string{
			"Cargo.toml":                   "[workspace]\nmembers = [\"core\", \"tests/integration\"]\n",
			"core/Cargo.toml":              "[package]\nname = \"core\"\n",
			"tests/integration/Cargo.toml": "[package]\nname = \"it\"\n",
			"tests/other/Cargo.toml":       "[package]\nname = \"other\"\n",
			"testdata/pom.xml":             "<project/>",
			"fixtures/package.json":        `{"name":"fixture"}`,
			"examples/demo/package.json":   `{"name":"demo"}`,
		}, []node{{"core", "module", "", "", nil}, {"tests/integration", "module", "test", "", nil}, {"examples/demo", "module", "samples", "", nil}}, 1},
		{"16 a single project", map[string]string{"go.mod": "module m\n"}, []node{{"", "module", "", "", nil}}, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ms := modulesOf(t, c.files)
			if diff := cmp.Diff(c.want, nodes(ms)); diff != "" {
				t.Errorf("nodes (-want +got):\n%s", diff)
			}
			if ms.Count() != c.count {
				t.Errorf("count %d, want %d", ms.Count(), c.count)
			}
		})
	}
}

func TestModuleFacts(t *testing.T) {
	t.Run("9 the Tauri pair has both ecosystems", func(t *testing.T) {
		ms := modulesOf(t, map[string]string{
			"ui/package.json":         `{"name":"ui","dependencies":{"@tauri-apps/api":"2"}}`,
			"ui/src-tauri/Cargo.toml": "[package]\nname = \"ui-app\"\n",
		})
		n, _ := ms.Node("ui")
		if diff := cmp.Diff([]string{"npm", "cargo"}, n.Ecosystems); diff != "" {
			t.Error(diff)
		}
	})
	t.Run("12 the module that closes the cycle carries it", func(t *testing.T) {
		ms := modulesOf(t, map[string]string{"a/pom.xml": pomOf("a", "jar", "../b"), "b/pom.xml": pomOf("b", "jar", "../a")})
		n, _ := ms.Node("a")
		if got := codes(n.Problems); len(got) != 1 || !strings.HasPrefix(got[0], "module-cycle") {
			t.Errorf("problems %v", got)
		}
	})
	t.Run("11 a listed member with no build file", func(t *testing.T) {
		ms := modulesOf(t, map[string]string{
			"pom.xml":       pomOf("root", "pom", "a", "gone"),
			"a/pom.xml":     pomOf("a", ""),
			"agg/pom.xml":   pomOf("agg", "pom", "x", "lost"),
			"agg/x/pom.xml": pomOf("x", ""),
		})
		if got := codes(ms.Problems); !cmp.Equal(got, []string{"module-missing: the member gone has no build file"}) {
			t.Errorf("repository problems %v", got)
		}
		n, _ := ms.Node("agg")
		if got := codes(n.Problems); !cmp.Equal(got, []string{"module-missing: the member agg/lost has no build file"}) {
			t.Errorf("agg problems %v", got)
		}
	})
	t.Run("links inside the repository: a local path and a declared name", func(t *testing.T) {
		ms := modulesOf(t, map[string]string{
			"Cargo.toml":          "[workspace]\nmembers = [\"crates/*\"]\n",
			"crates/a/Cargo.toml": "[package]\nname = \"a\"\n[dependencies]\nb = { path = \"../b\" }\nserde = \"1\"\n",
			"crates/b/Cargo.toml": "[package]\nname = \"b\"\n[dependencies]\nc = { workspace = true }\n",
			"crates/c/Cargo.toml": "[package]\nname = \"c\"\n",
			"web/package.json":    `{"name":"web","dependencies":{"ui":"workspace:*"}}`,
			"ui/package.json":     `{"name":"ui"}`,
		})
		got := map[string][]Link{}
		for _, n := range ms.Nodes {
			if len(n.Links) > 0 {
				got[n.Path] = n.Links
			}
		}
		want := map[string][]Link{"crates/a": {{To: "crates/b", Kind: "build", Via: "b"}}, "crates/b": {{To: "crates/c", Kind: "build", Via: "c"}},
			"web": {{To: "ui", Kind: "build", Via: "ui"}}}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Error(diff)
		}
	})
}

func TestModuleLimits(t *testing.T) {
	t.Run("10 a listed member six directories deep is read past the cap", func(t *testing.T) {
		files := map[string]string{"pom.xml": pomOf("root", "pom", "a/b/c/d/e/f")}
		files["a/b/c/d/e/f/pom.xml"] = pomOf("deep", "")
		for i := range 110 {
			files[fmt.Sprintf("x/m%03d/go.mod", i)] = fmt.Sprintf("module m%d\n", i)
		}
		ms := modulesOf(t, files)
		if _, ok := ms.Node("a/b/c/d/e/f"); !ok {
			t.Error("the deep member is not read")
		}
		if got := codes(ms.Problems); !cmp.Equal(got, []string{"module-cut: 10 more build files not read"}) {
			t.Errorf("problems %v", got)
		}
	})
	t.Run("13 150 unlisted build files: 100 read", func(t *testing.T) {
		files := map[string]string{}
		for i := range 150 {
			files[fmt.Sprintf("m/%03d/go.mod", i)] = fmt.Sprintf("module m%d\n", i)
		}
		ms := modulesOf(t, files)
		if len(ms.Nodes) != 100 || ms.Files != 100 || ms.Of != 150 {
			t.Errorf("%d nodes, %d of %d files read", len(ms.Nodes), ms.Files, ms.Of)
		}
		if got := codes(ms.Problems); !cmp.Equal(got, []string{"module-cut: 50 more build files not read"}) {
			t.Errorf("problems %v", got)
		}
	})
	t.Run("14 400 listed members: 300 fetches, then the rest", func(t *testing.T) {
		files := map[string]string{"Cargo.toml": "[workspace]\nmembers = [\"c/*\"]\n"}
		for i := range 400 {
			files[fmt.Sprintf("c/%03d/Cargo.toml", i)] = fmt.Sprintf("[package]\nname = \"c%d\"\n", i)
		}
		r := &repo{files: files}
		m := New(map[string]GitHub{"gh": r})
		res, p := run(t, m, store.Item{})
		if r.blobs != 300 || res.Again != time.Minute {
			t.Errorf("first run: %d blobs, again %v", r.blobs, res.Again)
		}
		if got := codes(p.Modules.Problems); !cmp.Equal(got, []string{"module-partial: read in part: 300 of 401 build files"}) {
			t.Errorf("problems %v", got)
		}
		res, p = run(t, m, store.Item{State: res.State, ContentSHA: res.ContentSHA, Payload: res.Payload})
		if len(p.Modules.Nodes) != 400 || r.blobs != 401 || res.Again != 0 || len(p.Modules.Problems) != 0 {
			t.Errorf("second run: %d nodes, %d blobs, again %v, %v", len(p.Modules.Nodes), r.blobs, res.Again, codes(p.Modules.Problems))
		}
	})
	t.Run("a repository past the ceiling", func(t *testing.T) {
		files := map[string]string{}
		for i := range maxFound + 5 {
			files[fmt.Sprintf("m%04d/go.mod", i)] = "module m\n"
		}
		ms := modulesOf(t, files)
		if got := codes(ms.Problems); !cmp.Equal(got, []string{"module-cut: 900 more build files not read",
			"module-ceiling: 5 build files past the ceiling of 1000 not read"}) {
			t.Errorf("problems %v", got)
		}
	})
}

func TestGlob(t *testing.T) {
	for _, c := range []struct {
		pattern, path string
		want          bool
	}{
		{"crates/*", "crates/a", true}, {"crates/*", "crates/a/b", false}, {"crates/**", "crates/a/b", true}, {"**/x", "a/b/x", true},
		{"**/x", "x", true}, {"c?", "ca", true}, {"c?", "cab", false}, {"[", "[", false},
	} {
		if got := globMatch(c.pattern, c.path); got != c.want {
			t.Errorf("globMatch(%q, %q) = %v", c.pattern, c.path, got)
		}
	}
	for _, c := range []struct{ dir, pattern, want string }{
		{"", "a/pom.xml", "a"}, {"x", "../y", "y"}, {"", "../out", ""}, {"", "/abs", ""}, {"a", "./b/", "a/b"},
	} {
		if got := member(c.dir, c.pattern); got != c.want {
			t.Errorf("member(%q, %q) = %q, want %q", c.dir, c.pattern, got, c.want)
		}
	}
}

// published is a snapshot of repositories whose build files the job read, by repository name.
func published(t *testing.T, repos map[string]map[string]string) *snapshot.Publisher {
	t.Helper()
	p := snapshot.NewPublisher(time.Hour, time.Hour, slog.New(slog.DiscardHandler), Graph())
	var entries []*snapshot.RepoEntry
	var id int64
	for n := range repos {
		id++
		entries = append(entries, &snapshot.RepoEntry{Repo: snapshot.Repo{ID: snapshot.RepoID{Source: "gh", GitHubID: id}, Owner: "acme", Name: n}})
	}
	items := map[string]store.Item{}
	for n, files := range repos {
		res, _ := run(t, New(map[string]GitHub{"gh": &repo{files: files}}), store.Item{})
		items[n] = store.Item{Repo: snapshot.KeyOf("acme", n), State: res.State, Payload: res.Payload}
	}
	p.Update(func(b *snapshot.Builder) {
		b.ReplaceSource("gh", entries, nil, snapshot.SourceStatus{ID: "gh"})
		for _, it := range items {
			publish(b, it, snapshot.Freshness{})
		}
	})
	p.Flush()
	t.Cleanup(p.Close)
	return p
}

func TestModuleAPI(t *testing.T) {
	p := published(t, map[string]map[string]string{
		"mono": {
			"pom.xml":            pomOf("root", "pom", "core", "agg"),
			"core/pom.xml":       pomOf("core", ""),
			"agg/pom.xml":        pomOf("agg", "pom", "deep"),
			"agg/deep/pom.xml":   strings.Replace(pomOf("deep", ""), "</project>", "<dependencies><dependency><groupId>g</groupId><artifactId>core</artifactId></dependency><dependency><groupId>x</groupId><artifactId>y</artifactId><version>2</version></dependency></dependencies></project>", 1),
			"agg/deep/README.md": "# deep",
		},
		"single": {"pom.xml": strings.Replace(pomOf("single", ""), "</project>", "<dependencies><dependency><groupId>g</groupId><artifactId>deep</artifactId></dependency></dependencies></project>", 1)},
		"other": {
			"a/pom.xml": strings.Replace(pomOf("other-a", ""), "</project>", "<dependencies><dependency><groupId>g</groupId><artifactId>deep</artifactId></dependency></dependencies></project>", 1),
			"b/pom.xml": pomOf("other-b", ""),
		},
	})
	s := p.Current()
	mono, _ := s.Repo("acme/mono")
	single, _ := s.Repo("acme/single")

	var r oapi.Repo
	Repo(s, mono, &r)
	if r.Monorepo == nil || r.Monorepo.Modules != 2 || !cmp.Equal(r.Monorepo.Ecosystems, []string{"maven"}) {
		t.Errorf("monorepo %+v", r.Monorepo)
	}
	var d oapi.RepoDetail
	Detail(s, mono, &d)
	if d.Modules == nil || len(d.Modules.Nodes) != 3 || d.Modules.Read.Files != 4 || d.Modules.Read.Of != 4 {
		t.Fatalf("modules %+v", d.Modules)
	}
	r, d = oapi.Repo{}, oapi.RepoDetail{}
	Repo(s, single, &r)
	Detail(s, single, &d)
	if r.Monorepo != nil || d.Modules != nil {
		t.Errorf("16 a single project: monorepo %+v, modules %+v", r.Monorepo, d.Modules)
	}

	got, ok := ModuleView(s, mono, "agg/deep", time.Now())
	if !ok {
		t.Fatal("agg/deep is not a module")
	}
	if got.Module.Label != "deep" || got.Parent == nil || got.Parent.Path != "agg" || !got.Module.Readme {
		t.Errorf("module %+v, parent %+v", got.Module, got.Parent)
	}
	deps := map[string]oapi.Dependency{}
	for _, dep := range got.Dependencies {
		deps[dep.Name] = dep
	}
	if m := deps["g:core"].Module; m == nil || *m != "core" {
		t.Errorf("g:core resolves to %v", m)
	}
	if deps["x:y"].Module != nil || deps["x:y"].Version != "2" {
		t.Errorf("x:y %+v", deps["x:y"])
	}
	want := []oapi.RepoLink{
		{Address: "acme/other", Owner: "acme", Name: "other", Via: []string{"g:deep"}, Modules: &[]string{"a"}},
		{Address: "acme/single", Owner: "acme", Name: "single", Via: []string{"g:deep"}},
	}
	if diff := cmp.Diff(want, got.UsedBy); diff != "" {
		t.Errorf("usedBy (-want +got):\n%s", diff)
	}
	core, _ := ModuleView(s, mono, "core", time.Now())
	build := oapi.ModuleRefKindBuild
	if !cmp.Equal(core.UsedIn, []oapi.ModuleRef{{Path: "agg/deep", Label: "deep", Kind: &build}}) {
		t.Errorf("core is used in %+v", core.UsedIn)
	}
	for _, p := range []string{"agg", "", "nope"} {
		if _, ok := ModuleView(s, mono, p, time.Now()); ok {
			t.Errorf("%q answers as a module", p)
		}
	}
	m := view(s, mono, time.Now())
	for _, man := range m.Manifests {
		for _, dep := range man.Dependencies {
			if dep.Name == "g:core" && (dep.Module == nil || *dep.Module != "core") {
				t.Errorf("the manifests answer: %s's g:core resolves to %v", man.Path, dep.Module)
			}
		}
	}
}

func TestGlobHostile(t *testing.T) {
	pattern := strings.Repeat("**/", 80) + "x"
	start := time.Now()
	if globMatch(pattern, strings.Repeat("a/", 11)+"b") || time.Since(start) > time.Second {
		t.Errorf("a pattern of 80 ** took %v", time.Since(start))
	}
}

// The build files manifests reads are the ones buildfile names, so docs finds a module's README beside the same files.
func TestBuildFilesAgree(t *testing.T) {
	for _, n := range buildfile.Names() {
		if ecosystemOf(n) == "" || isShared(n) {
			t.Errorf("buildfile names %s, manifests does not read it as a build file", n)
		}
	}
	for n := range buildNames {
		if !buildfile.Is(n) {
			t.Errorf("manifests reads %s, buildfile does not name it", n)
		}
	}
	for _, x := range buildfile.Suffixes() {
		if buildSuffixes[x] == "" {
			t.Errorf("buildfile names *%s, manifests does not read it", x)
		}
	}
	for x := range buildSuffixes {
		if !buildfile.Is("Core" + x) {
			t.Errorf("manifests reads *%s, buildfile does not name it", x)
		}
	}
	for n := range sharedNames {
		if buildfile.Is(n) {
			t.Errorf("%s is shared, no build file of a module", n)
		}
	}
}
