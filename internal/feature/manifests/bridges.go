package manifests

import (
	"cmp"
	"encoding/json"
	"maps"
	"path"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"

	"github.com/cantara/source-code-portal/internal/lib/untrusted"
)

// The links between languages (design/manifests.md, MR3) are found from files only: what a build file says (a crate's library
// kinds, a maturin package's crate, a package's local dependency), the files a module holds (UniFFI's generated bindings, an API
// contract) and the generator configurations that name a contract. The files below are read for their presence only, but for the
// generator configurations, whose blobs are read.

// generators are the generator configurations whose content names a contract another module holds, read by their blobs.
var generators = map[string]bool{"openapitools.json": true, "buf.gen.yaml": true, "codegen.yml": true, "codegen.yaml": true} //nolint:gochecknoglobals // fixed table

// runners are the task runners at the root, the first one present in this order.
var runners = []struct{ file, name string }{ //nolint:gochecknoglobals // fixed table
	{"nx.json", "nx"}, {"turbo.json", "turbo"}, {"lerna.json", "lerna"}, {"justfile", "just"}, {"Justfile", "just"},
	{"Taskfile.yml", "task"}, {"Taskfile.yaml", "task"}, {"mise.toml", "mise"}, {"Makefile", "make"},
}

// marker reports whether the file at p is read for its presence: a mark of a link between languages, a contract, a generator
// configuration, a Swift package or Xcode project (the module's build file until its own reader), or a task runner at the root.
func marker(p string) bool {
	b, dir := path.Base(p), path.Dir(p)
	switch {
	case b == "uniffi.toml", b == "module.modulemap", strings.HasSuffix(b, "FFI.h"), b == "Package.swift",
		b == "project.pbxproj" && strings.HasSuffix(dir, ".xcodeproj"), contractFile(b), b == "buf.yaml", generators[b]:
		return true
	case path.Base(dir) == "Generated" && (strings.HasSuffix(b, ".swift") || strings.HasSuffix(b, ".kt")):
		return true
	}
	return dir == "." && slices.ContainsFunc(runners, func(r struct{ file, name string }) bool { return r.file == b })
}

// contractFile reports whether a file's name is an API contract of its own: an OpenAPI document or a GraphQL schema.
func contractFile(b string) bool {
	return b == "openapi.json" || b == "openapi.yaml" || b == "openapi.yml" || b == "schema.graphql"
}

// presence are the modules known by a file alone until their reader comes: a Swift package (Package.swift) and an Xcode project
// (the module is the directory that holds X.xcodeproj).
func presence(paths map[string]bool) []Manifest {
	var out []Manifest
	for p := range paths {
		switch b, dir := path.Base(p), path.Dir(p); {
		case b == "Package.swift" && searched(dirOf(p)):
			out = append(out, Manifest{Path: p, Ecosystem: "swift", Language: "Swift", BuildTool: "SwiftPM"})
		case b == "project.pbxproj" && strings.HasSuffix(dir, ".xcodeproj") && searched(dirOf(dir)):
			out = append(out, Manifest{Path: dir, Ecosystem: "swift", Language: "Swift", BuildTool: "Xcode"})
		}
	}
	slices.SortFunc(out, func(a, b Manifest) int { return strings.Compare(a.Path, b.Path) })
	return out
}

// refs are the paths a generator configuration names, as written and relative to its directory: openapitools.json's inputSpec of
// each generator, buf.gen.yaml's input directories, codegen.yml's schema.
func refs(file string, b []byte) []string {
	var out []string
	switch path.Base(file) {
	case "openapitools.json":
		var c struct {
			CLI struct {
				Generators map[string]struct {
					InputSpec string `json:"inputSpec"`
				} `json:"generators"`
			} `json:"generator-cli"`
		}
		if json.Unmarshal(b, &c) == nil {
			for _, k := range slices.Sorted(maps.Keys(c.CLI.Generators)) {
				out = append(out, strings.TrimPrefix(c.CLI.Generators[k].InputSpec, "#{cwd}/"))
			}
		}
	case "buf.gen.yaml":
		var c struct {
			Inputs []struct {
				Directory string `yaml:"directory"`
			} `yaml:"inputs"`
		}
		if yaml.Unmarshal(b, &c) == nil {
			for _, in := range c.Inputs {
				out = append(out, in.Directory)
			}
		}
	default: // codegen.yml: schema is a path, a list of them, or a map keyed by them
		var c struct {
			Schema any `yaml:"schema"`
		}
		if yaml.Unmarshal(b, &c) == nil {
			out = append(out, schemas(c.Schema)...)
		}
	}
	var clean []string
	for _, r := range out {
		if r = untrusted.Text(r, maxName); r != "" && !strings.Contains(r, "://") && len(clean) < maxMembers {
			clean = append(clean, r)
		}
	}
	return clean
}

func schemas(v any) []string {
	switch t := v.(type) {
	case string:
		return []string{t}
	case []any:
		var out []string
		for _, x := range t {
			out = append(out, schemas(x)...)
		}
		return out
	case map[string]any:
		return slices.Sorted(maps.Keys(t))
	}
	return nil
}

// within is the deepest node whose directory holds the file at p ("" the root's, false when none does).
func within(nodes map[string]*Module, p string) (string, bool) {
	best, ok := "", false
	for dir := range nodes {
		if (dir == "" || strings.HasPrefix(p, dir+"/")) && (!ok || len(dir) > len(best)) {
			best, ok = dir, true
		}
	}
	return best, ok
}

// bridges adds the links between languages and the contracts to the nodes: UniFFI from an app's generated bindings to the crates
// that export them, a pair's own half (Tauri, napi-rs), maturin to the crate a Python package builds, wasm-pack from a package to
// the crate whose pkg/ it uses, and a contract from the module whose generator configuration names it to the module that holds it.
// configs are the generator configurations read, by path, with what they name.
func bridges(nodes map[string]*Module, ms []Manifest, at func(string) string, joined map[string]joint, paths map[string]bool,
	configs map[string][]string) {
	l := linker{nodes: nodes}
	for _, half := range slices.Sorted(maps.Keys(joined)) { // a pair's half is a link of its module to the directory it joined
		l.link(joined[half].into, half, "bridge", joined[half].via)
	}
	uniffi := crates(l, ms, at, paths)
	for _, app := range uniffiApps(nodes, paths, uniffi) {
		for _, crate := range uniffi {
			l.link(app, crate, "bridge", "UniFFI")
		}
	}
	contracts(l, paths, configs)
	for _, n := range nodes {
		slices.SortStableFunc(n.Links, func(a, b Link) int { return cmp.Or(strings.Compare(a.To, b.To), strings.Compare(a.Kind, b.Kind)) })
		slices.Sort(n.Contracts)
	}
}

// linker adds a link once.
type linker struct{ nodes map[string]*Module }

func (l linker) link(from, to, kind, via string) {
	n := l.nodes[from]
	if n == nil || from == to || slices.ContainsFunc(n.Links, func(k Link) bool { return k.To == to && k.Kind == kind }) {
		return
	}
	n.Links = append(n.Links, Link{To: to, Kind: kind, Via: via})
}

// crates links maturin packages and wasm-pack users to their crates, and returns the crates that export UniFFI bindings.
func crates(l linker, ms []Manifest, at func(string) string, paths map[string]bool) []string {
	var uniffi, wasm []string
	for _, m := range ms {
		dir := at(dirOf(m.Path))
		if l.nodes[dir] == nil {
			continue
		}
		deps := func(n string) bool {
			return slices.ContainsFunc(m.Dependencies, func(d Dependency) bool { return d.Name == n })
		}
		lib := slices.Contains(m.CrateTypes, "cdylib") || slices.Contains(m.CrateTypes, "staticlib")
		switch {
		case m.Ecosystem == "cargo" && deps("uniffi") && (lib || paths[path.Join(dirOf(m.Path), "uniffi.toml")]):
			uniffi = append(uniffi, dir)
		case m.Ecosystem == "cargo" && deps("wasm-bindgen") && slices.Contains(m.CrateTypes, "cdylib"):
			wasm = append(wasm, dir)
		}
		if m.Binds != "" { // maturin: the crate a Python package builds, when it is another module
			if crate := member(dirOf(m.Path), m.Binds); crate != "" && at(crate) != dir && l.nodes[at(crate)] != nil {
				l.link(dir, at(crate), "bridge", "maturin")
			}
		}
	}
	for _, m := range ms { // wasm-pack: a package that uses a crate's pkg/ folder
		for _, loc := range m.Local {
			if p := member(dirOf(m.Path), loc.Path); p != "" && path.Base(p) == "pkg" && slices.Contains(wasm, at(path.Dir(p))) {
				l.link(at(dirOf(m.Path)), at(path.Dir(p)), "bridge", "wasm-pack")
			}
		}
	}
	return uniffi
}

// uniffiApps are the modules with generated Swift or Kotlin bindings, or a module map beside an FFI header, that are not
// themselves crates exporting them.
func uniffiApps(nodes map[string]*Module, paths map[string]bool, uniffi []string) []string {
	headers := map[string]bool{} // the directories holding an FFI header
	for p := range paths {
		if strings.HasSuffix(p, "FFI.h") {
			headers[path.Dir(p)] = true
		}
	}
	apps := map[string]bool{}
	for p := range paths {
		b, d := path.Base(p), path.Dir(p)
		generated := path.Base(d) == "Generated" && (strings.HasSuffix(b, ".swift") || strings.HasSuffix(b, ".kt"))
		if generated || b == "module.modulemap" && headers[d] {
			if app, ok := within(nodes, p); ok && !slices.Contains(uniffi, app) {
				apps[app] = true
			}
		}
	}
	return slices.Sorted(maps.Keys(apps))
}

// contracts gives each contract to the deepest module whose directory holds it, and links a module whose generator configuration
// names one to its holder.
func contracts(l linker, paths map[string]bool, configs map[string][]string) {
	holder := map[string]string{} // a contract's path, or a buf module's directory, -> the module that holds it
	for _, p := range slices.Sorted(maps.Keys(paths)) {
		b := path.Base(p)
		c := p
		switch {
		case contractFile(b):
		case b == "buf.yaml":
			c = path.Dir(p)
		default:
			continue
		}
		dir, ok := within(l.nodes, p)
		if !ok {
			continue
		}
		holder[c] = dir
		label := strings.TrimPrefix(c, dir+"/") // a buf module by its directory, buf.yaml when it is the module's own
		if c == dir || dir == "" && c == "." {
			label = b
		}
		if n := l.nodes[dir]; !slices.Contains(n.Contracts, label) && len(n.Contracts) < maxMembers {
			n.Contracts = append(n.Contracts, label)
		}
	}
	for _, cfg := range slices.Sorted(maps.Keys(configs)) {
		from, ok := within(l.nodes, cfg)
		if !ok {
			continue
		}
		for _, r := range configs[cfg] {
			target := path.Clean(path.Join(path.Dir(cfg), r))
			if to, ok := holder[target]; ok && !strings.HasPrefix(target, "..") {
				l.link(from, to, "contract", path.Base(target))
			}
		}
	}
}

// joint is a pair's half joined into a module: the module and what joins them (Tauri, napi-rs).
type joint struct{ into, via string }
