package manifests

import (
	"context"
	"fmt"
	"log/slog"
	"path"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/cantara/source-code-portal/internal/platform/github"
	"github.com/cantara/source-code-portal/internal/platform/httpapi/oapi"
	"github.com/cantara/source-code-portal/internal/platform/snapshot"
	"github.com/cantara/source-code-portal/internal/platform/store"
	"github.com/cantara/source-code-portal/internal/platform/sync"
)

// repo is a fake repository: files by path, blob SHA = the content itself, prefixed.
type repo struct {
	files map[string]string
	err   error
	blobs int
	langs map[string]int
}

func (r *repo) Languages(context.Context, string, string) (map[string]int, error) {
	return r.langs, nil
}

func (r *repo) FilesWhere(_ context.Context, _, _ string, keep, file func(string) bool) ([]github.TreeEntry, error) {
	if r.err != nil {
		return nil, r.err
	}
	var out []github.TreeEntry
	for p, c := range r.files {
		if dir := path.Dir(p); (dir == "." || keep(dir)) && (file == nil || file(p)) {
			out = append(out, github.TreeEntry{Path: p, Type: "blob", SHA: "blob:" + c, Size: int64(len(c))})
		}
	}
	return out, nil
}

func (r *repo) Blob(_ context.Context, _, _, sha string) ([]byte, error) {
	r.blobs++
	return []byte(strings.TrimPrefix(sha, "blob:")), nil
}

func run(t *testing.T, m *Manifests, prev store.Item) (sync.Result, payload) {
	t.Helper()
	res, err := m.Spec().Run(t.Context(), sync.Job{Key: Kind + "/acme/x", Source: "gh", Repo: "acme/x", Prev: prev})
	if err != nil {
		t.Fatal(err)
	}
	return res, decode(res.Payload)
}

func paths(p payload) string {
	var out []string
	for _, r := range p.Records {
		out = append(out, r.Manifest.Path)
	}
	return strings.Join(out, ",")
}

func TestJob(t *testing.T) {
	r := &repo{files: map[string]string{
		"go.mod":                          "module github.com/acme/x\n\ngo 1.27\n",
		"web/package.json":                `{"name":"x-web","dependencies":{"react":"^19"}}`,
		"web/node_modules/a/package.json": `{"name":"a"}`,
		"vendor/b/go.mod":                 "module b\n",
		".github/pom.xml":                 "<project/>",
		"a/b/c/d/e/go.mod":                "module deep\n",
		"a/b/c/d/go.mod":                  "module shallow-enough\n",
		"src/testdata/pom.xml":            "<project/>",
		"service/pom.xml":                 "<project><groupId>g</groupId><artifactId>a</artifactId></project>",
	}}
	m := New(map[string]GitHub{"gh": r})
	res, p := run(t, m, store.Item{})
	if want := "go.mod,service/pom.xml,web/package.json,a/b/c/d/go.mod"; res.State != snapshot.StateOK || paths(p) != want || r.blobs != 4 {
		t.Fatalf("first run: %s, %s, %d blobs; want %s", res.State, paths(p), r.blobs, want)
	}
	prev := store.Item{State: res.State, ContentSHA: res.ContentSHA, Payload: res.Payload}
	if again, _ := run(t, m, prev); !again.Unchanged || r.blobs != 4 {
		t.Errorf("unchanged repository: Unchanged %v, %d blobs", again.Unchanged, r.blobs)
	}
	r.files["go.mod"] = "module github.com/acme/x\n\ngo 1.28\n"
	if again, p := run(t, m, prev); again.Unchanged || r.blobs != 5 || p.Records[0].Manifest.Toolchain[0].Version != "1.28" {
		t.Errorf("changed go.mod: %d blobs, %+v", r.blobs, p.Records[0].Manifest)
	}

	r.files["big/package.json"] = strings.Repeat(" ", maxFileBytes+1)
	if _, p := run(t, m, prev); r.blobs != 6 || p.Records[1].Manifest.Problems[0].Code != "too-large" {
		t.Errorf("a large file is fetched or not reported: %d blobs, %+v", r.blobs, p.Records[1].Manifest)
	}

	r.err = &github.Error{Kind: github.NotFound, Code: "empty"}
	if res, p := run(t, m, prev); res.State != snapshot.StateNoContent || len(p.Records) != 0 {
		t.Errorf("empty repository: %s, %s", res.State, paths(p))
	}
}

func TestGoMod(t *testing.T) {
	got := parseGoMod([]byte(`module github.com/acme/x

go 1.27.2

toolchain go1.27.3

require (
	github.com/spf13/cobra v1.10.1
	golang.org/x/mod v0.42.0 // indirect
)

tool github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen
`))
	want := Manifest{Ecosystem: "go", Name: "github.com/acme/x", Language: "Go", BuildTool: "Go modules",
		Toolchain: []Toolchain{{Name: "go", Version: "1.27.2"}, {Name: "go", Version: "1.27.3"}},
		Dependencies: []Dependency{{Name: "github.com/spf13/cobra", Version: "v1.10.1", Scope: "runtime"},
			{Name: "golang.org/x/mod", Version: "v0.42.0", Scope: "indirect"},
			{Name: "github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen", Scope: "tool"}}}
	if d := cmp.Diff(want, got); d != "" {
		t.Error(d)
	}
	bad := parseGoMod([]byte("module x\nrequire (\n\tbroken\n"))
	if len(bad.Problems) != 1 || bad.Problems[0].Code != "syntax" || !strings.HasPrefix(bad.Problems[0].Pointer, "/line/") {
		t.Errorf("syntax error: %+v", bad.Problems)
	}
	if bin := parseGoMod([]byte("module \xff\n")); len(bin.Problems) != 1 || bin.Problems[0].Code != "encoding" {
		t.Errorf("invalid UTF-8: %+v", bin.Problems)
	}
}

func TestPackageJSON(t *testing.T) {
	beside := map[string]bool{"pnpm-lock.yaml": true}
	got := parsePackageJSON([]byte("\xef\xbb\xbf"+`{"name":"@acme/web","version":"2.0.0","engines":{"node":">=24"},
		"dependencies":{"react":"^19.3.0","zod":4},"devDependencies":{"typescript":"~6.0.3","`+"\u202e"+`bidi":"1"},
		"peerDependencies":{"react-dom":"*"},"optionalDependencies":{"fsevents":"^2"},"scripts":{"x":"rm -rf /"}}`),
		func(n string) bool { return beside[n] })
	want := Manifest{Ecosystem: "npm", Name: "@acme/web", Version: "2.0.0", Language: "TypeScript", BuildTool: "pnpm",
		Toolchain: []Toolchain{{Name: "node", Version: ">=24"}},
		Dependencies: []Dependency{{Name: "react", Version: "^19.3.0", Scope: "runtime"}, {Name: "react-dom", Version: "*", Scope: "peer"},
			{Name: "fsevents", Version: "^2", Scope: "optional"}, {Name: "bidi", Version: "1", Scope: "dev"},
			{Name: "typescript", Version: "~6.0.3", Scope: "dev"}}}
	sortDependencies(got.Dependencies)
	if d := cmp.Diff(want, got); d != "" {
		t.Error(d)
	}
	if m := parsePackageJSON([]byte(`{"name":"x","packageManager":"yarn@4.1.0"}`), func(string) bool { return true }); m.BuildTool != "yarn" ||
		m.Language != "TypeScript" {
		t.Errorf("packageManager and tsconfig.json: %+v", m)
	}
	for _, in := range []string{`[`, `[]`, `{"name":1}`, `{"dependencies":[]}`} {
		if m := parsePackageJSON([]byte(in), func(string) bool { return false }); len(m.Problems) != 1 {
			t.Errorf("%s: problems %+v", in, m.Problems)
		}
	}
}

func TestPOM(t *testing.T) {
	got := parsePOM([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0">
  <parent><groupId>no.cantara</groupId><artifactId>cantara-parent</artifactId><version>7</version></parent>
  <artifactId>whydah-sso</artifactId>
  <version>${revision}</version>
  <properties>
    <revision>3.1.0-SNAPSHOT</revision>
    <maven.compiler.release>21</maven.compiler.release>
    <jackson.version>2.20.0</jackson.version>
  </properties>
  <dependencyManagement><dependencies>
    <dependency><groupId>com.fasterxml.jackson</groupId><artifactId>jackson-bom</artifactId><version>${jackson.version}</version>
      <type>pom</type><scope>import</scope></dependency>
    <dependency><groupId>org.slf4j</groupId><artifactId>slf4j-api</artifactId><version>2.0.17</version></dependency>
  </dependencies></dependencyManagement>
  <dependencies>
    <dependency><groupId>${project.groupId}</groupId><artifactId>whydah-api</artifactId><version>${project.version}</version></dependency>
    <dependency><groupId>org.slf4j</groupId><artifactId>slf4j-api</artifactId></dependency>
    <dependency><groupId>jakarta.servlet</groupId><artifactId>jakarta.servlet-api</artifactId><scope>provided</scope></dependency>
    <dependency><groupId>org.junit.jupiter</groupId><artifactId>junit-jupiter</artifactId><version>${junit}</version><scope>test</scope></dependency>
  </dependencies>
  <profiles><profile><dependencies><dependency><groupId>p</groupId><artifactId>p</artifactId></dependency></dependencies></profile></profiles>
</project>`))
	want := Manifest{Ecosystem: "maven", Name: "no.cantara:whydah-sso", Version: "3.1.0-SNAPSHOT", Language: "Java", BuildTool: "Maven",
		Toolchain: []Toolchain{{Name: "java", Version: "21"}},
		Dependencies: []Dependency{{Name: "no.cantara:cantara-parent", Version: "7", Scope: "parent"},
			{Name: "com.fasterxml.jackson:jackson-bom", Version: "2.20.0", Scope: "import"},
			{Name: "no.cantara:whydah-api", Version: "3.1.0-SNAPSHOT", Scope: "runtime"}, {Name: "org.slf4j:slf4j-api", Scope: "runtime"},
			{Name: "jakarta.servlet:jakarta.servlet-api", Scope: "provided"},
			{Name: "org.junit.jupiter:junit-jupiter", Version: "${junit}", Scope: "test"}}}
	sortDependencies(got.Dependencies)
	if d := cmp.Diff(want, got); d != "" {
		t.Error(d)
	}

	latin := parsePOM([]byte("<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?><project><groupId>g</groupId><artifactId>caf\xe9</artifactId></project>"))
	if latin.Name != "g:café" || len(latin.Problems) != 0 {
		t.Errorf("ISO-8859-1: %+v", latin)
	}
	if k := parsePOM([]byte(`<project><groupId>org.jetbrains.kotlin</groupId><artifactId>k</artifactId><dependencies><dependency>
		<groupId>org.jetbrains.kotlin</groupId><artifactId>kotlin-stdlib-jdk8</artifactId></dependency></dependencies></project>`)); k.Language != "Kotlin" {
		t.Errorf("Kotlin: %+v", k)
	}
}

func TestPOMHostile(t *testing.T) {
	laughs := `<?xml version="1.0"?><!DOCTYPE project [<!ENTITY a "aaaaaaaaaa"><!ENTITY b "&a;&a;&a;&a;&a;&a;&a;&a;&a;&a;">]>` +
		`<project><artifactId>&b;</artifactId></project>`
	for name, tc := range map[string]struct{ in, code string }{
		"entities":   {laughs, "syntax"},
		"external":   {`<!DOCTYPE project SYSTEM "file:///etc/passwd"><project><artifactId>&xxe;</artifactId></project>`, "syntax"},
		"nesting":    {"<project>" + strings.Repeat("<a>", 100) + strings.Repeat("</a>", 100) + "</project>", "too-complex"},
		"tokens":     {"<project>" + strings.Repeat("<a/>", maxXMLTokens) + "</project>", "too-complex"},
		"encoding":   {`<?xml version="1.0" encoding="UTF-16"?><project/>`, "encoding"},
		"other root": {`<html/>`, "syntax"},
		"empty":      {``, "syntax"},
		"unclosed":   {`<project><artifactId>x`, "syntax"},
	} {
		m := parsePOM([]byte(tc.in))
		if len(m.Problems) != 1 || m.Problems[0].Code != tc.code || m.Name != "" {
			t.Errorf("%s: %+v", name, m)
		}
	}
	long := parsePOM([]byte("<project><groupId>g</groupId><artifactId>" + strings.Repeat("x", maxXMLText+10) + "</artifactId></project>"))
	if len(long.Problems) != 1 || long.Problems[0].Code != "too-long" || len([]rune(long.Name)) > maxName {
		t.Errorf("long value: %d runes, %+v", len([]rune(long.Name)), long.Problems)
	}
}

func FuzzParsers(f *testing.F) {
	for _, s := range []string{"module x\ngo 1.27\nrequire a v1\nreplace a => ../a\n", `{"name":"x","dependencies":{"a":"file:../a"},"workspaces":["p/*"]}`,
		"<project><groupId>g</groupId><artifactId>a</artifactId><packaging>pom</packaging><modules><module>m</module></modules></project>",
		"[workspace]\nmembers = [\"c/*\"]\n[package]\nname = \"x\"\n[dependencies]\ny = { path = \"../y\" }\n",
		"[tool.uv.workspace]\nmembers = [\"p/*\"]\n[tool.uv.sources]\nz = { path = \"z\" }\n", "go 1.27\nuse ./a\nuse ./b\n",
		"packages:\n  - 'a/*'\n  - '!a/x'\n", `{"packages":["p/*"],"npmClient":"yarn"}`, `{"name":"p","implicitDependencies":["q"]}`,
		"rootProject.name = \"x\"\ninclude(\":a:b\", \"c\")\nincludeBuild(\"d\")\n",
		"plugins { id(\"java\") }\ndependencies {\n implementation(\"g:a:1\")\n api(project(\":b\"))\n testImplementation(libs.x) /* c */\n}\n",
		"lazy val a = (project in file(\"a\")).aggregate(b).dependsOn(b)\nlazy val b = project\nlibraryDependencies ++= Seq(\"g\" %% \"a\" % \"1\")\n",
		"Project(\"{FAE04EC0-301F-11D3-BF4B-00C04F79EFBC}\") = \"A\", \"a\\A.csproj\", \"{1}\"\n",
		`<Project><ItemGroup><PackageReference Include="x" Version="1"/><ProjectReference Include="..\b\B.csproj"/></ItemGroup></Project>`,
		"[versions]\nx = \"1\"\n[libraries]\na-b = { module = \"g:a\", version.ref = \"x\" }\n", "g:a:1=compileClasspath\n", `{"sdk":{"version":"9.0.100"}}`,
		"// swift-tools-version:6.0\nlet p = Package(name: \"x\", dependencies: [.package(url: \"u\", from: \"1\"), .package(path: \"p\")])\n",
		"{ objects = { A = { isa = XCRemoteSwiftPackageReference; repositoryURL = \"u\"; requirement = { kind = exactVersion; version = 1; }; }; }; }",
		"platform :ios, '15'\npod 'A', '~> 1'\npod 'B', :path => '../b'\n", "s.name = 'x'\ns.dependency 'y', '1'\n", "PODS:\n  - A (1.0):\n    - B\n",
		`<Workspace><FileRef location="group:a/A.xcodeproj"/></Workspace>`,
		"spec.name = 'x'\nspec.version = X::VERSION\nspec.add_dependency 'y', '>= 1'\n", "gem 'rails', '~> 8'\ngroup :test do\n  gem 'x', path: 'p'\nend\n",
		"GEM\n  specs:\n    pg (1.5)\n", `{"name":"a/b","require":{"php":"^8"},"repositories":[{"type":"path","url":"p/*"}]}`,
		"name: x\nworkspace: [a]\ndependencies:\n  y: ^1\n  z: {path: ../z}\n", "packages:\n  - 'p/**'\n",
		"def project, do: [app: :x, apps_path: \"apps\"]\ndefp deps do\n [{:a, \"~> 1\"}, {:b, in_umbrella: true}]\nend\n",
		`{"name":"@a/b","imports":{"x":"jsr:@std/x@^1"},"workspace":["./p"],}`,
		"project(X VERSION 1 LANGUAGES CXX)\nadd_subdirectory(a)\n", "project('x', 'c', version: '1')\nsubdir('a')\ndependency('z')\n",
		`{"name":"x","dependencies":["a",{"name":"b","version>=":"1"}]}`, "[requires]\nzlib/1.3\n", "name: x\nbuild-depends:\n    base\n  , text\n",
		"packages: a/ b/b.cabal\n", "resolver: lts-1\npackages: [a]\n", "name = \"X\"\n[deps]\nY = \"u\"\n[workspace]\nprojects = [\"a\"]\n",
		"module(name = \"x\")\nbazel_dep(name = \"y\", version = \"1\")\n", "Package: x\nVersion: 1\nImports: a (>= 1),\n  b\n",
		"name: x\ndependencies:\n  y:\n    path: ../y\n", "(defproject a/b \"1\")\n"} {
		f.Add([]byte(s))
	}
	none := func(string) bool { return false }
	f.Fuzz(func(t *testing.T, b []byte) {
		ms := []Manifest{parseGoMod(b), parseGoWork(b), parsePackageJSON(b, none), parsePnpmWorkspace(b), parseLerna(b), parseNxProject(b, none),
			parsePOM(b), parseCargo(b), parsePyproject(b, none), parseGradleSettings(b), parseGradleBuild(b, "d9", ""), parseSbt(b, "d11"),
			parseSolution(b, "d12/A.sln"), parseProject(b, "d13/A.csproj"), parseCatalog(b), parseLockfile(b), parseGlobalJSON(b), parseProps(b),
			parsePackageSwift(b), parsePbxproj(b, "d19/A.xcodeproj/project.pbxproj"), parsePodfile(b), parsePodspec(b), parsePodfileLock(b),
			parseWorkspace(b, "d23/A.xcworkspace/contents.xcworkspacedata"), parseGemspec(b), parseGemfile(b), parseGemfileLock(b), parseComposer(b),
			parsePubspec(b), parseMelos(b), parseMix(b), parseDeno(b), parseVersionRb(b), parseRubyVersion(b), parseCMake(b), parseMeson(b),
			parseVcpkg(b), parseConanfile(b), parseCabal(b), parseCabalProject(b), parseStack(b), parseJuliaProject(b), parseBazelModule(b),
			parseDescription(b), parseShard(b), parseRecognised("project.clj", b), parseRecognised(".nimble", b)}
		for i, m := range ms {
			if len(m.Dependencies) > maxDependencies || len([]rune(m.Name)) > maxName || len(m.Members) > maxMembers || len(m.Local) > maxMembers {
				t.Fatalf("bounds: %d dependencies, %d members, %d local, name %q", len(m.Dependencies), len(m.Members), len(m.Local), m.Name)
			}
			if len(m.Subs) > maxMembers || len(m.Versions) > maxDependencies {
				t.Fatalf("bounds: %d subprojects, %d versions", len(m.Subs), len(m.Versions))
			}
			ms[i].Path = fmt.Sprintf("d%d/%s", i, []string{"go.mod", "go.work", "package.json", "pnpm-workspace.yaml", "lerna.json", "project.json",
				"pom.xml", "Cargo.toml", "pyproject.toml", "settings.gradle", "build.gradle", "build.sbt", "A.sln", "A.csproj",
				"gradle/libs.versions.toml", "gradle.lockfile", "global.json", "Directory.Packages.props", "Package.swift", "A.xcodeproj/project.pbxproj",
				"Podfile", "A.podspec", "Podfile.lock", "A.xcworkspace/contents.xcworkspacedata", "a.gemspec", "Gemfile", "Gemfile.lock",
				"composer.json", "pubspec.yaml", "melos.yaml", "mix.exs", "deno.json", "lib/a/version.rb", ".ruby-version", "CMakeLists.txt",
				"meson.build", "vcpkg.json", "conanfile.txt", "a.cabal", "cabal.project", "stack.yaml", "Project.toml", "MODULE.bazel",
				"DESCRIPTION", "shard.yml", "project.clj", "a.nimble"}[i])
		}
		collected, subs := collect(ms)
		var files []string
		for _, m := range collected {
			files = append(files, m.Path)
		}
		build(collected, append(files, subs...), nil, nil, nil) // never panics, whatever the members say
	})
}

func TestAPI(t *testing.T) {
	p := snapshot.NewPublisher(time.Hour, time.Hour, slog.New(slog.DiscardHandler), Graph())
	entry := func(id int64, name string) *snapshot.RepoEntry {
		return &snapshot.RepoEntry{Repo: snapshot.Repo{ID: snapshot.RepoID{Source: "gh", GitHubID: id}, Owner: "Acme", Name: name}}
	}
	p.Update(func(b *snapshot.Builder) {
		b.ReplaceSource("gh", []*snapshot.RepoEntry{entry(1, "lib"), entry(2, "app")}, map[snapshot.RepoKey]snapshot.RepoKey{"acme/old": "acme/lib"},
			snapshot.SourceStatus{ID: "gh"})
		b.UpdateRepo("acme/lib", func(e *snapshot.RepoEntry) {
			facet.Set(e, []Manifest{{Path: "go.mod", Ecosystem: "go", Name: "github.com/acme/lib", Language: "Go", BuildTool: "Go modules",
				Toolchain: []Toolchain{{Name: "go", Version: "1.27"}}}}, snapshot.Freshness{})
		})
		b.UpdateRepo("acme/app", func(e *snapshot.RepoEntry) {
			facet.Set(e, []Manifest{
				{Path: "go.mod", Ecosystem: "go", Name: "github.com/acme/app", Language: "Go", BuildTool: "Go modules",
					Toolchain:    []Toolchain{{Name: "go", Version: "1.27"}},
					Dependencies: []Dependency{{Name: "github.com/acme/lib", Version: "v1.0.0", Scope: "runtime"}, {Name: "x", Scope: "runtime"}}},
				{Path: "web/package.json", Ecosystem: "npm", Language: "TypeScript", BuildTool: "pnpm",
					Toolchain: []Toolchain{{Name: "node", Version: ">=24"}}, Problems: []snapshot.Problem{{Code: "invalid", Message: "m"}}}}, snapshot.Freshness{})
		})
	})
	p.Flush()
	defer p.Close()
	a := API{Current: func(context.Context) *snapshot.Snapshot { return p.Current() }}
	res, err := a.GetManifests(t.Context(), oapi.GetManifestsRequestObject{Owner: "acme", Name: "APP"})
	if err != nil {
		t.Fatal(err)
	}
	got := res.(oapi.GetManifests200JSONResponse).Body
	if want := (oapi.Technology{Languages: []string{"Go", "TypeScript"}, BuildTools: []string{"Go modules", "pnpm"},
		Toolchains: []oapi.ToolchainVersions{{Name: "go", Versions: []string{"1.27"}}, {Name: "node", Versions: []string{">=24"}}}}); !cmp.Equal(want, got.Technology) {
		t.Errorf("technology: %s", cmp.Diff(want, got.Technology))
	}
	if d := got.Manifests[0].Dependencies; d[0].Repos[0] != "acme/lib" || len(d[1].Repos) != 0 {
		t.Errorf("dependency links: %+v", d)
	}
	if want := []oapi.RepoLink{{Address: "acme/lib", Owner: "Acme", Name: "lib", Via: []string{"github.com/acme/lib"}}}; !cmp.Equal(want, got.Uses) ||
		len(got.UsedBy) != 0 || got.Manifests[1].Problems[0].Code != "invalid" {
		t.Errorf("uses %+v, usedBy %+v", got.Uses, got.UsedBy)
	}
	res, _ = a.GetManifests(t.Context(), oapi.GetManifestsRequestObject{Owner: "acme", Name: "lib"})
	if used := res.(oapi.GetManifests200JSONResponse).Body.UsedBy; len(used) != 1 || used[0].Address != "acme/app" || used[0].Via[0] != "github.com/acme/lib" {
		t.Errorf("usedBy = %+v", used)
	}
	if res, _ := a.GetManifests(t.Context(), oapi.GetManifestsRequestObject{Owner: "acme", Name: "old"}); res.(oapi.GetManifests308Response).Headers.Location !=
		"/api/v1/repos/acme/lib/manifests" {
		t.Errorf("old address: %+v", res)
	}
	if res, _ := a.GetManifests(t.Context(), oapi.GetManifestsRequestObject{Owner: "acme", Name: "nope"}); func() bool {
		_, ok := res.(oapi.GetManifests404ApplicationProblemPlusJSONResponse)
		return !ok
	}() {
		t.Errorf("unknown repository: %T", res)
	}
}

func TestGraph(t *testing.T) {
	p := snapshot.NewPublisher(time.Hour, time.Hour, slog.New(slog.DiscardHandler), Graph())
	defer p.Close()
	entry := func(id int64, name string) *snapshot.RepoEntry {
		return &snapshot.RepoEntry{Repo: snapshot.Repo{ID: snapshot.RepoID{Source: "gh", GitHubID: id}, Owner: "acme", Name: name}}
	}
	set := func(b *snapshot.Builder, key snapshot.RepoKey, ms ...Manifest) {
		b.UpdateRepo(key, func(e *snapshot.RepoEntry) { facet.Set(e, ms, snapshot.Freshness{}) })
	}
	p.Update(func(b *snapshot.Builder) {
		b.ReplaceSource("gh", []*snapshot.RepoEntry{entry(1, "lib"), entry(2, "fork"), entry(3, "app")}, nil, snapshot.SourceStatus{ID: "gh"})
		set(b, "acme/lib", Manifest{Ecosystem: "go", Name: "github.com/acme/lib", Dependencies: []Dependency{{Name: "github.com/acme/lib/v2"}}})
		set(b, "acme/fork", Manifest{Ecosystem: "go", Name: "github.com/acme/lib", Dependencies: []Dependency{{Name: "github.com/acme/lib"}}},
			Manifest{Ecosystem: "npm", Name: "github.com/acme/lib"})
		set(b, "acme/app", Manifest{Ecosystem: "go", Name: "app", Language: "Go", Dependencies: []Dependency{{Name: "github.com/acme/lib"}, {Name: "other"}}},
			Manifest{Ecosystem: "maven", Dependencies: []Dependency{{Name: "github.com/acme/lib"}}})
	})
	p.Flush()
	s := p.Current()
	if got := providers(s, "go", "github.com/acme/lib"); !slices.Equal(got, []snapshot.RepoKey{"acme/fork", "acme/lib"}) {
		t.Errorf("providers = %v", got)
	}
	if got := providers(s, "maven", "github.com/acme/lib"); got != nil {
		t.Errorf("a name in another ecosystem matches: %v", got)
	}
	// fork declares lib's name and depends on it: lib is used by fork, fork by itself is not counted.
	if got := usedBy(s, "acme/lib"); !slices.Equal(got, []snapshot.RepoKey{"acme/app", "acme/fork"}) {
		t.Errorf("usedBy(lib) = %v", got)
	}
	if got := usedBy(s, "acme/fork"); !slices.Equal(got, []snapshot.RepoKey{"acme/app"}) {
		t.Errorf("usedBy(fork) = %v", got)
	}
	if got := usedBy(s, "acme/app"); got != nil {
		t.Errorf("usedBy(app) = %v", got)
	}
	sum := Summarise(s, s.Repos["acme/app"])
	if !slices.Equal(sum.Uses, []snapshot.RepoKey{"acme/fork", "acme/lib"}) || sum.UsedBy != nil || !slices.Equal(sum.Technology.Languages, []string{"Go"}) {
		t.Errorf("summary = %+v", sum)
	}
	var r oapi.Repo
	if Repo(s, s.Repos["acme/app"], &r); r.Language != "Go" {
		t.Errorf("language = %q", r.Language)
	}

	// Gradle and sbt name Maven coordinates: a Gradle build that depends on a Maven-built library of the fleet is its user.
	p.Update(func(b *snapshot.Builder) {
		b.ReplaceSource("gh", []*snapshot.RepoEntry{entry(1, "lib"), entry(2, "fork"), entry(3, "app"), entry(4, "jlib"), entry(5, "japp")}, nil,
			snapshot.SourceStatus{ID: "gh"})
		set(b, "acme/jlib", Manifest{Ecosystem: "maven", Name: "org.acme:lib"})
		set(b, "acme/japp", Manifest{Ecosystem: "gradle", Name: "org.acme:app", Dependencies: []Dependency{{Name: "org.acme:lib"}}})
	})
	p.Flush()
	s = p.Current()
	if got := usedBy(s, "acme/jlib"); !slices.Equal(got, []snapshot.RepoKey{"acme/japp"}) {
		t.Errorf("usedBy(a Maven library) = %v, want its Gradle user", got)
	}
	if got := providers(s, "gradle", "org.acme:lib"); !slices.Equal(got, []snapshot.RepoKey{"acme/jlib"}) {
		t.Errorf("providers of a Gradle dependency = %v", got)
	}
}

// A symbolic link named like a build file is no build file: its blob is the target's path.
func TestDiscoverSkipsLinks(t *testing.T) {
	found, _ := discover([]github.TreeEntry{
		{Path: "pom.xml", Type: "blob", Mode: "120000"},
		{Path: "lib/pom.xml", Type: "blob", Mode: "100644"},
	}, false)
	if len(found) != 1 || found[0].Path != "lib/pom.xml" {
		t.Errorf("%v", found)
	}
}
