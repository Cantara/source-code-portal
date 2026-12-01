package manifests

import (
	"cmp"
	"path"
	"slices"
	"strings"

	"github.com/cantara/source-code-portal/internal/lib/buildfile"
	"github.com/cantara/source-code-portal/internal/platform/snapshot"
)

// Module is one node of a repository's tree of modules: a directory with a build file (design/manifests.md, Modules).
type Module struct {
	Path       string             `json:"path"` // the directory, "" for the root module
	Name       string             `json:"name,omitempty"`
	Label      string             `json:"label,omitempty"`
	Kind       string             `json:"kind"`           // module | aggregator | bom
	Role       string             `json:"role,omitempty"` // samples | deploy | docs | test | bench | tools
	Ecosystems []string           `json:"ecosystems"`
	Language   string             `json:"language,omitempty"`
	BuildTool  string             `json:"buildTool,omitempty"`
	Toolchains []ModuleToolchain  `json:"toolchains,omitempty"`
	Version    string             `json:"version,omitempty"`
	Parent     string             `json:"parent,omitempty"` // "" when the parent is the repository
	Members    []string           `json:"members,omitempty"`
	Links      []Link             `json:"links,omitempty"`
	Contracts  []string           `json:"contracts,omitempty"` // the API contracts it holds, relative to its directory
	Readme     bool               `json:"readme,omitempty"`
	Problems   []snapshot.Problem `json:"problems,omitempty"`
	Files      []string           `json:"files,omitempty"` // the build files it is made of
}

// ModuleToolchain is a toolchain version a module's build file states.
type ModuleToolchain struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	File    string `json:"file"`
}

// Link is a module's dependency on another module of the same repository.
type Link struct {
	To   string `json:"to"`   // the other module's path; a pair's half: the directory joined into the module
	Kind string `json:"kind"` // build | bridge (between languages) | contract (an API contract the other module holds)
	Via  string `json:"via"`  // the dependency's name, the bridge (UniFFI, Tauri, ...) or the contract's file
}

// Modules is the tree of a repository's modules, as a list in depth-first order whose nodes name their parents.
type Modules struct {
	Nodes  []Module `json:"nodes,omitempty"`
	Runner string   `json:"runner,omitempty"`
	// Languages are the bytes of each language GitHub counts in the repository; nil when not read.
	Languages map[string]int     `json:"languages,omitempty"`
	Files     int                `json:"files"` // build files read
	Of        int                `json:"of"`    // build files found
	Problems  []snapshot.Problem `json:"problems,omitempty"`
}

// Kinds of node.
const (
	KindModule     = "module"
	KindAggregator = "aggregator"
	KindBOM        = "bom"
)

// Count is the number of modules that count: modules of kind module without a role.
func (ms Modules) Count() int {
	n := 0
	for _, m := range ms.Nodes {
		if counted(m) {
			n++
		}
	}
	return n
}

// Monorepo reports whether the repository has two or more modules that count.
func (ms Modules) Monorepo() bool { return ms.Count() >= 2 }

// Ecosystems are the ecosystems of the modules that count, in order of first appearance.
func (ms Modules) Ecosystems() []string {
	out := []string{}
	for _, m := range ms.Nodes {
		if counted(m) {
			for _, e := range m.Ecosystems {
				if !slices.Contains(out, e) {
					out = append(out, e)
				}
			}
		}
	}
	return out
}

// Node returns the node at path p.
func (ms Modules) Node(p string) (Module, bool) {
	i := slices.IndexFunc(ms.Nodes, func(m Module) bool { return m.Path == p })
	if i < 0 {
		return Module{}, false
	}
	return ms.Nodes[i], true
}

// counted reports whether a module counts: a module (not an aggregator or BOM) without a role, or a bridge client, which is a module
// of its own that runs another.
func counted(m Module) bool {
	return m.Kind == KindModule && (m.Role == "" || m.Role == RoleBridgeClient)
}

// families name the build files that may be a member of a file that lists members, by the lister's base name.
var families = map[string][]string{ //nolint:gochecknoglobals // fixed table
	"pom.xml": {"pom.xml"}, "Cargo.toml": {"Cargo.toml"}, "go.work": {"go.mod"}, "pyproject.toml": {"pyproject.toml"},
	"package.json": {"package.json", "project.json"}, "pnpm-workspace.yaml": {"package.json", "project.json"},
	"lerna.json": {"package.json", "project.json"}, "settings.gradle": {"build.gradle", "build.gradle.kts", "settings.gradle", "settings.gradle.kts"},
	"settings.gradle.kts": {"build.gradle", "build.gradle.kts", "settings.gradle", "settings.gradle.kts"}, "build.sbt": {"build.sbt"},
	"contents.xcworkspacedata": {"project.pbxproj"}, "composer.json": {"composer.json"}, "pubspec.yaml": {"pubspec.yaml"},
	"melos.yaml": {"pubspec.yaml"}, "CMakeLists.txt": {"CMakeLists.txt"}, "meson.build": {"meson.build"},
	"cabal.project": {"*.cabal"}, "stack.yaml": {"*.cabal"}, "Project.toml": {"Project.toml"}, "mix.exs": {"mix.exs"}, "deno.json": {"deno.json", "deno.jsonc"}, "deno.jsonc": {"deno.json", "deno.jsonc"},
	"*.sln": {"*.csproj", "*.fsproj", "*.vbproj"}, "*.slnx": {"*.csproj", "*.fsproj", "*.vbproj"}}

// roles name the role of a module by a segment of its path, the first matching segment from the root.
var roles = map[string]string{"samples": "samples", "sample": "samples", "examples": "samples", "example": "samples", //nolint:gochecknoglobals // fixed table
	"deploy": "deploy", "deployment": "deploy", "docs": "docs", "docsite": "docs", "tck": "test", "test": "test", "tests": "test",
	"bench": "bench", "benches": "bench", "benchmarks": "bench", "loadtest": "bench", "tools": "tools", "scripts": "tools"}

// roleOf is the role of a module at dir with the name n: from the first segment of its path that names one, else a test kit's name.
func roleOf(dir, n string) string {
	if dir != "" {
		for _, s := range strings.Split(dir, "/") {
			if r := roles[s]; r != "" {
				return r
			}
		}
	}
	label := labelOf(n, dir)
	for _, suffix := range []string{"-tck", "-testkit", "-testutils"} {
		if strings.HasSuffix(label, suffix) {
			return "test"
		}
	}
	return ""
}

// labelOf is a module's label: its name's last part, else its directory's last segment.
func labelOf(n, dir string) string {
	if n != "" {
		return n[strings.LastIndexAny(n, ":/")+1:]
	}
	if dir == "" {
		return ""
	}
	return path.Base(dir)
}

// dirOf is the directory of a file, "" at the root; an Xcode project's or workspace's file is the directory that holds it
// (buildfile.Dir).
func dirOf(p string) string {
	if d := buildfile.Dir(p); d != "." {
		return d
	}
	return ""
}

// pairs join a build file at a fixed path below a module into it (rule 3): the build file of the module that marks it, the
// dependency that marks it, and the paths of the pair relative to the module.
var pairs = []struct { //nolint:gochecknoglobals // fixed table
	file  string
	marks []string
	paths []string
	via   string
}{
	{"package.json", []string{"@tauri-apps/api", "@tauri-apps/cli"}, []string{"src-tauri/Cargo.toml"}, "Tauri"},
	{"package.json", []string{"@napi-rs/cli"}, []string{"native/Cargo.toml"}, "napi-rs"},
	{"package.json", []string{"react-native"}, append([]string{"ios/Podfile"}, gradleHalf("android")...), "React Native"},
	{"package.json", []string{"@capacitor/core", "@capacitor/ios", "@capacitor/android"}, append([]string{"ios/App/Podfile"}, gradleHalf("android")...), "Capacitor"},
	{"pubspec.yaml", []string{"flutter"}, append([]string{"ios/Podfile", "ios/Runner.xcodeproj/project.pbxproj"}, gradleHalf("android")...), "Flutter"},
}

// gradleHalf are the build files of an app's Android half in dir: its settings and builds, the app's own included.
func gradleHalf(dir string) []string {
	var out []string
	for _, d := range []string{dir, dir + "/app"} {
		for _, f := range []string{"settings.gradle", "settings.gradle.kts", "build.gradle", "build.gradle.kts"} {
			out = append(out, d+"/"+f)
		}
	}
	return out
}

// build derives the tree of modules from the manifests read (by path), the build files found (files), the directories that hold a
// README.md (rules 1 to 12), the files read for their presence (paths) and the generator configurations read (configs).
func build(ms []Manifest, files []string, readmes, paths map[string]bool, configs map[string][]string) Modules {
	byDir := map[string][]Manifest{}
	for _, m := range ms {
		byDir[dirOf(m.Path)] = append(byDir[dirOf(m.Path)], m)
	}
	found := map[string]bool{}
	for _, f := range files {
		found[f] = true
	}
	res := resolve(ms, found)

	// Rule 11: a package.json with no name, no members and in no declared workspace is tooling, not a module.
	tooling := func(m Manifest) bool {
		return m.Part || path.Base(m.Path) == "package.json" && m.Name == "" && len(m.Members) == 0 && !res.npmListed[dirOf(m.Path)]
	}
	// Rule 3: a known pair joins the module it belongs to.
	joined := map[string]joint{}
	for _, m := range ms {
		dir := dirOf(m.Path)
		for _, p := range pairs {
			if path.Base(m.Path) != p.file || !slices.ContainsFunc(m.Dependencies, func(d Dependency) bool { return slices.Contains(p.marks, d.Name) }) {
				continue
			}
			for _, rel := range p.paths {
				if f := path.Join(dir, rel); slices.ContainsFunc(ms, func(o Manifest) bool { return o.Path == f }) {
					joined[dirOf(f)] = joint{into: dir, via: p.via}
				}
			}
		}
	}
	at := func(dir string) string {
		if j, ok := joined[dir]; ok {
			return j.into
		}
		return dir
	}

	nodes := map[string]*Module{}
	var order []string
	for _, m := range ms {
		if tooling(m) {
			continue
		}
		dir := at(dirOf(m.Path))
		n := nodes[dir]
		if n == nil {
			n = &Module{Path: dir, Ecosystems: []string{}}
			nodes[dir] = n
			order = append(order, dir)
		}
		n.Files = append(n.Files, m.Path)
	}
	slices.Sort(order)
	for _, dir := range order {
		fill(nodes[dir], byDir, joined, readmes)
	}
	for _, dir := range order {
		n := nodes[dir]
		for _, f := range n.Files {
			for _, d := range res.members[f] {
				if d = at(d); d != dir && nodes[d] != nil && !slices.Contains(n.Members, d) {
					n.Members = append(n.Members, d)
				}
			}
			for _, miss := range res.missing[f] {
				n.Problems = append(n.Problems, problem("", "module-missing", "the member %s has no build file", miss))
			}
		}
	}
	parents(nodes, order)
	for _, dir := range order { // a member another lister is nearer to belongs to that one; the root module keeps all it lists
		if n := nodes[dir]; dir != "" {
			n.Members = slices.DeleteFunc(n.Members, func(m string) bool { return nodes[m].Parent != dir })
		}
	}
	links(nodes, order, ms, at)
	bridges(nodes, ms, at, joined, paths, configs)

	var out Modules
	var top []string // the root's members, the order of the nodes under the repository
	if root := nodes[""]; root != nil {
		top = root.Members
	}
	if root := nodes[""]; root != nil && root.Kind == KindAggregator {
		out.Problems = append(out.Problems, root.Problems...)
		delete(nodes, "")
		order = slices.DeleteFunc(order, func(d string) bool { return d == "" })
	}
	out.Nodes = depthFirst(nodes, order, top)
	return out
}

// fill sets a node's facts from the build files it is made of.
func fill(n *Module, byDir map[string][]Manifest, joined map[string]joint, readmes map[string]bool) {
	var files []Manifest
	for d, ms := range byDir {
		if j, ok := joined[d]; d == n.Path || ok && j.into == n.Path {
			for _, m := range ms {
				if slices.Contains(n.Files, m.Path) {
					files = append(files, m)
				}
			}
		}
	}
	slices.SortFunc(files, func(a, b Manifest) int {
		return cmp.Or(cmp.Compare(strings.Count(a.Path, "/"), strings.Count(b.Path, "/")), strings.Compare(a.Path, b.Path))
	})
	primary := slices.IndexFunc(files, func(m Manifest) bool { return m.Name != "" && !m.Aggregator })
	if primary < 0 {
		primary = max(0, slices.IndexFunc(files, func(m Manifest) bool { return m.Name != "" }))
	}
	if len(files) > 0 {
		p := files[primary]
		n.Name, n.Version, n.Language, n.BuildTool = p.Name, p.Version, p.Language, p.BuildTool
	}
	aggregator, bom, unresolved := true, true, 0
	for _, m := range files {
		if !slices.Contains(n.Ecosystems, m.Ecosystem) {
			n.Ecosystems = append(n.Ecosystems, m.Ecosystem)
		}
		n.Language, n.BuildTool = cmpOr(n.Language, m.Language), cmpOr(n.BuildTool, m.BuildTool)
		for _, t := range m.Toolchain {
			n.Toolchains = append(n.Toolchains, ModuleToolchain{Name: t.Name, Version: t.Version, File: m.Path})
		}
		if !m.Aggregator {
			aggregator = false
			bom = bom && m.BOM
		}
		unresolved += m.Unresolved
		if slices.ContainsFunc(m.Problems, func(p snapshot.Problem) bool { return p.Code == "too-large" }) {
			n.Problems = append(n.Problems, problem("", "module-too-large", "%s is over its bound and was not read", path.Base(m.Path)))
		}
	}
	if unresolved > 0 {
		n.Problems = append(n.Problems, problem("", "module-unresolved", "read as text: %d %s not resolved", unresolved,
			plural(unresolved, "dependency or member", "dependencies or members")))
	}
	switch {
	case aggregator:
		n.Kind = KindAggregator
	case bom:
		n.Kind = KindBOM
	default:
		n.Kind = KindModule
	}
	n.Label = labelOf(n.Name, n.Path)
	n.Role = roleOf(n.Path, n.Name)
	n.Readme = readmes[n.Path]
}

// resolved are the members each listing file resolves to and the literal members that have no build file.
type resolved struct {
	members   map[string][]string // by the lister's path: member directories, in declared order
	missing   map[string][]string // by the lister's path: the literal members with no build file
	npmListed map[string]bool     // directories an npm workspace lists
}

// maxMatches bounds the glob matches of one repository's members.
const maxMatches = 200_000

// resolve matches every listed member against the build files found (rule 12): a literal member is its directory, a pattern every
// directory it matches that holds a build file of the lister's family; the excluded ones are left out.
func resolve(ms []Manifest, found map[string]bool) resolved {
	r := resolved{members: map[string][]string{}, missing: map[string][]string{}, npmListed: map[string]bool{}}
	dirs := map[string][]string{}        // by build file key (keyOf): the directories holding one, sorted
	keys := map[string]map[string]bool{} // by directory: the keys of the build files it holds
	for f := range found {
		k, d := keyOf(f), dirOf(f)
		dirs[k] = append(dirs[k], d)
		if keys[d] == nil {
			keys[d] = map[string]bool{}
		}
		keys[d][k] = true
	}
	for _, ds := range dirs {
		slices.Sort(ds)
	}
	budget := maxMatches // glob matches of one resolve, so no repository's patterns cost more
	match := func(pattern, d string) bool {
		if budget == 0 {
			return false
		}
		budget--
		return globMatch(pattern, d)
	}
	for _, m := range ms {
		dir := dirOf(m.Path)
		fam := families[keyOf(m.Path)]
		if fam == nil || len(m.Members) == 0 {
			continue
		}
		holds := func(d string) bool {
			return slices.ContainsFunc(fam, func(k string) bool { return keys[d][k] })
		}
		var excluded []string
		for _, ex := range m.Excludes {
			if p := member(dir, ex); p != "" {
				excluded = append(excluded, p)
			}
		}
		out := func(d string) bool {
			return slices.ContainsFunc(excluded, func(ex string) bool { return ex == d || match(ex, d) })
		}
		var got []string
		for _, pat := range m.Members {
			p := member(dir, pat)
			if p == "" {
				continue
			}
			if literal(p) {
				switch {
				case out(p):
				case holds(p):
					got = append(got, p)
				default:
					r.missing[m.Path] = append(r.missing[m.Path], p)
				}
				continue
			}
			var matched []string
			for _, b := range fam {
				for _, d := range dirs[b] {
					if d != dir && match(p, d) && !out(d) && !slices.Contains(matched, d) {
						matched = append(matched, d)
					}
				}
			}
			slices.Sort(matched)
			got = append(got, matched...)
		}
		got = slices.Compact(got)
		r.members[m.Path] = got
		if fam[0] == "package.json" {
			for _, d := range got {
				r.npmListed[d] = true
			}
		}
	}
	return r
}

// parents gives every node its parent (rule 5): the nearest node that lists it, else the nearest node whose directory holds it,
// else the repository; the root's children are the repository's. A cycle is broken at its first repeat.
func parents(nodes map[string]*Module, order []string) {
	listers := map[string][]string{}
	for _, dir := range order {
		for _, m := range nodes[dir].Members {
			listers[m] = append(listers[m], dir)
		}
	}
	for _, dir := range order {
		n := nodes[dir]
		if dir == "" {
			continue
		}
		if ls := listers[dir]; len(ls) > 0 {
			n.Parent = nearest(dir, ls)
		} else {
			for d := dirOf(dir); d != ""; d = dirOf(d) {
				if nodes[d] != nil {
					n.Parent = d
					break
				}
			}
		}
	}
	// A cycle: a node that is its own ancestor. The node whose parent closes the loop goes to the repository.
	for _, dir := range order {
		seen := map[string]bool{dir: true}
		for d := nodes[dir].Parent; d != ""; d = nodes[d].Parent {
			if seen[d] {
				nodes[d].Parent = ""
				nodes[d].Problems = append(nodes[d].Problems, problem("", "module-cycle", "its parent lists a module that lists it back; shown under the repository"))
				break
			}
			seen[d] = true
		}
	}
}

// nearest is the lister of dir closest to it: the deepest one whose directory holds it, else the one sharing the longest prefix.
func nearest(dir string, listers []string) string {
	shared := func(a string) int {
		as, bs := strings.Split(a, "/"), strings.Split(dir, "/")
		if a == "" {
			return 0
		}
		i := 0
		for i < len(as) && i < len(bs) && as[i] == bs[i] {
			i++
		}
		return i
	}
	best := listers[0]
	for _, l := range listers[1:] {
		if s, b := shared(l), shared(best); s > b || (s == b && l < best) {
			best = l
		}
	}
	return best
}

// links are each module's dependencies on the other modules of the repository: a local path it names, else a name another module
// declares in its ecosystem.
func links(nodes map[string]*Module, order []string, ms []Manifest, at func(string) string) {
	byName := map[[2]string]string{}
	for _, m := range ms {
		dir := at(dirOf(m.Path))
		if m.Name != "" && nodes[dir] != nil && nodes[dir].Kind != KindAggregator {
			if _, ok := byName[[2]string{family(m.Ecosystem), m.Name}]; !ok {
				byName[[2]string{family(m.Ecosystem), m.Name}] = dir
			}
		}
	}
	for _, m := range ms {
		dir := at(dirOf(m.Path))
		n := nodes[dir]
		if n == nil {
			continue
		}
		add := func(to, via string) {
			if to == dir || nodes[to] == nil || nodes[to].Kind == KindAggregator ||
				slices.ContainsFunc(n.Links, func(l Link) bool { return l.To == to }) {
				return
			}
			n.Links = append(n.Links, Link{To: to, Kind: "build", Via: via})
		}
		for _, l := range m.Local {
			if p := member(dirOf(m.Path), l.Path); p != "" {
				add(at(p), l.Name)
			}
		}
		for _, d := range m.Dependencies {
			if d.Scope == "parent" {
				continue
			}
			if to, ok := byName[[2]string{family(m.Ecosystem), d.Name}]; ok {
				add(to, d.Name)
			}
		}
	}
	for _, dir := range order {
		slices.SortStableFunc(nodes[dir].Links, func(a, b Link) int { return strings.Compare(a.To, b.To) })
	}
}

// family joins the ecosystems whose names one namespace holds: npm packages and Nx projects.
func family(ecosystem string) string {
	switch ecosystem {
	case "nx":
		return "npm"
	case "gradle", "sbt": // Maven coordinates, group:artifact
		return "maven"
	}
	return ecosystem
}

// depthFirst lists the nodes from the repository down: the root module first, then each node followed by its children, children in
// their parent's declared order and then by path.
func depthFirst(nodes map[string]*Module, order, top []string) []Module {
	children := map[string][]string{}
	var tops []string
	for _, dir := range order {
		if n := nodes[dir]; n.Parent == "" {
			tops = append(tops, dir)
		} else {
			children[n.Parent] = append(children[n.Parent], dir)
		}
	}
	byDeclared := func(cs, declared []string) {
		slices.SortStableFunc(cs, func(a, b string) int {
			ia, ib := slices.Index(declared, a), slices.Index(declared, b)
			if ia < 0 {
				ia = len(declared)
			}
			if ib < 0 {
				ib = len(declared)
			}
			return cmp.Or(cmp.Compare(ia, ib), strings.Compare(a, b))
		})
	}
	for p, cs := range children {
		byDeclared(cs, nodes[p].Members)
	}
	byDeclared(tops, append([]string{""}, top...)) // the root module first
	out := make([]Module, 0, len(order))
	var walk func(string)
	walk = func(dir string) {
		out = append(out, *nodes[dir])
		for _, c := range children[dir] {
			walk(c)
		}
	}
	for _, t := range tops {
		walk(t)
	}
	return out
}

// plural is one or many by n.
func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
