package manifests

import (
	"bufio"
	"bytes"
	"encoding/json"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/pelletier/go-toml/v2"
	"go.yaml.in/yaml/v4"
)

// Native builds and the rest (MR7): CMake, Meson, Haskell's .cabal and cabal.project and Bazel's MODULE.bazel are read as text with
// the forms of design/manifests.md only; vcpkg.json, conanfile.txt, stack.yaml, Julia's Project.toml, R's DESCRIPTION and Crystal's
// shard.yml are data. Zig, Nim, Clojure and Erlang builds are recognised: a module with its language and build tool, no
// dependencies. A CMakeLists.txt or meson.build without a project() is part of its parent's build, no module of its own (Part).

var (
	cmakeProject   = regexp.MustCompile(`(?is)\bproject\s*\(\s*([A-Za-z0-9_.+-]{1,200})([^)]{0,1000})\)`)
	cmakeVersion   = regexp.MustCompile(`(?i)\bVERSION\s+([0-9][0-9.]{0,30})`)
	cmakeLanguages = regexp.MustCompile(`(?i)\bLANGUAGES\s+([A-Za-z0-9_ \t\n]{1,200})`)
	cmakeMinimum   = regexp.MustCompile(`(?i)\bcmake_minimum_required\s*\(\s*VERSION\s+([0-9][0-9.]{0,30})`)
	cmakeStandard  = regexp.MustCompile(`(?i)\bset\s*\(\s*CMAKE_(CXX|C)_STANDARD\s+([0-9]{1,3})\s*\)`)
	cmakeSubdir    = regexp.MustCompile(`(?i)\badd_subdirectory\s*\(\s*([^)\s]{1,400})`)
	mesonProject   = regexp.MustCompile(`(?s)\bproject\s*\(\s*'([^'\n]{1,200})'((?:\s*,\s*'[^'\n]{1,40}')*)([^)]{0,1000})\)`)
	mesonVersion   = regexp.MustCompile(`\bversion\s*:\s*'([^'\n]{1,100})'`)
	mesonSubdir    = regexp.MustCompile(`\bsubdir\s*\(\s*([^)\s]{1,400})\s*\)`)
	mesonDep       = regexp.MustCompile(`\bdependency\s*\(\s*([^),]{1,200})([^)]{0,400})\)`)
	mesonQuoted    = regexp.MustCompile(`^'([^'\n]{1,200})'$`)
	cabalField     = regexp.MustCompile(`(?i)^(name|version|tested-with|build-depends|packages)\s*:\s*(.*)$`)
	bazelModule    = regexp.MustCompile(`(?s)\bmodule\s*\(([^)]{0,1000})\)`)
	bazelDep       = regexp.MustCompile(`(?s)\bbazel_dep\s*\(([^)]{0,1000})\)`)
	bazelArg       = regexp.MustCompile(`\b(name|version)\s*=\s*"([^"\n]{1,200})"`)
	nimbleVersion  = regexp.MustCompile(`(?m)^\s*version\s*=\s*"([^"\n]{1,100})"`)
	cljName        = regexp.MustCompile(`\(\s*defproject\s+([^\s()]{1,200})\s+"([^"\n]{1,100})"`)
)

// cmakeLanguage names CMake's languages as the pages do.
var cmakeLanguage = map[string]string{"CXX": "C++", "C": "C", "CUDA": "CUDA", "FORTRAN": "Fortran", "OBJC": "Objective-C", //nolint:gochecknoglobals // fixed table
	"OBJCXX": "Objective-C++", "SWIFT": "Swift", "ASM": "Assembly", "HIP": "HIP", "CSHARP": "C#"}

// mesonLanguage names Meson's languages as the pages do.
var mesonLanguage = map[string]string{"cpp": "C++", "c": "C", "cuda": "CUDA", "fortran": "Fortran", "objc": "Objective-C", //nolint:gochecknoglobals // fixed table
	"objcpp": "Objective-C++", "rust": "Rust", "d": "D", "vala": "Vala", "java": "Java", "cs": "C#", "swift": "Swift"}

// parseCMake reads a CMakeLists.txt: the project's name, version and languages, the CMake it requires, the C or C++ standard and
// the directories it adds (members); without a project() it is part of its parent's build.
func parseCMake(b []byte) Manifest {
	m := Manifest{Ecosystem: "cmake", Language: "C++", BuildTool: "CMake"}
	if !utf8.Valid(b) {
		m.Problems = append(m.Problems, problem("", "encoding", "the file is not UTF-8"))
		return m
	}
	s := stripRuby(b) // CMake's comments start with # too
	if r := cmakeMinimum.FindStringSubmatch(s); r != nil {
		m.Toolchain = append(m.Toolchain, Toolchain{Name: "cmake", Version: version(r[1])})
	}
	for _, r := range cmakeStandard.FindAllStringSubmatch(s, 2) {
		m.Toolchain = append(m.Toolchain, Toolchain{Name: map[string]string{"CXX": "c++", "C": "c"}[strings.ToUpper(r[1])], Version: r[2]})
	}
	p := cmakeProject.FindStringSubmatch(s)
	if p == nil {
		m.Part = true
	} else {
		m.Name = name(p[1])
		if v := cmakeVersion.FindStringSubmatch(p[2]); v != nil {
			m.Version = version(v[1])
		}
		if l := cmakeLanguages.FindStringSubmatch(p[2]); l != nil {
			if first := strings.Fields(l[1]); len(first) > 0 && cmakeLanguage[strings.ToUpper(first[0])] != "" {
				m.Language = cmakeLanguage[strings.ToUpper(first[0])]
			}
		}
	}
	for _, r := range cmakeSubdir.FindAllStringSubmatch(s, maxMembers) {
		dir := strings.Trim(r[1], `"`)
		if strings.Contains(dir, "${") {
			m.Unresolved++
			continue
		}
		m.Members = append(m.Members, dir)
	}
	m.Members = bounded(m.Members) // a project is a module even when its targets are in the parts it adds
	return m
}

// parseMeson reads a meson.build: the project's name, languages and version, the directories it descends into (members) and its
// dependency() calls; without a project() it is part of its parent's build.
func parseMeson(b []byte) Manifest {
	m := Manifest{Ecosystem: "meson", Language: "C", BuildTool: "Meson"}
	if !utf8.Valid(b) {
		m.Problems = append(m.Problems, problem("", "encoding", "the file is not UTF-8"))
		return m
	}
	s := stripRuby(b)
	if p := mesonProject.FindStringSubmatch(s); p != nil {
		m.Name = name(p[1])
		for _, l := range strings.Split(p[2], ",") {
			if lang := mesonLanguage[strings.Trim(strings.TrimSpace(l), "'")]; lang != "" {
				m.Language = lang
				break
			}
		}
		if v := mesonVersion.FindStringSubmatch(p[3]); v != nil {
			m.Version = version(v[1])
		}
	} else {
		m.Part = true
	}
	for _, r := range mesonSubdir.FindAllStringSubmatch(s, maxMembers) {
		q := mesonQuoted.FindStringSubmatch(strings.TrimSpace(r[1]))
		if q == nil {
			m.Unresolved++
			continue
		}
		m.Members = append(m.Members, q[1])
	}
	m.Members = bounded(m.Members)
	var d deps
	for _, r := range mesonDep.FindAllStringSubmatch(s, maxDependencies) {
		q := mesonQuoted.FindStringSubmatch(strings.TrimSpace(r[1]))
		if q == nil {
			m.Unresolved++
			continue
		}
		v := ""
		if x := mesonVersion.FindStringSubmatch(r[2]); x != nil {
			v = x[1]
		}
		d.add(q[1], v, "runtime")
	}
	d.finish(&m)
	return m
}

// parseVcpkg reads a vcpkg.json: the port's name and version and its dependencies (a name, or an object with a minimum version).
func parseVcpkg(b []byte) Manifest {
	m := Manifest{Ecosystem: "vcpkg", Language: "C++", BuildTool: "vcpkg"}
	var v struct {
		Name string
		Deps []json.RawMessage
	}
	raw := map[string]json.RawMessage{}
	if err := json.Unmarshal(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")), &raw); err != nil {
		m.Problems = append(m.Problems, problem("", "syntax", "%s", err.Error()))
		return m
	}
	_ = json.Unmarshal(raw["name"], &v.Name)
	_ = json.Unmarshal(raw["dependencies"], &v.Deps)
	m.Name = name(v.Name)
	for _, k := range []string{"version", "version-semver", "version-date", "version-string"} {
		var s string
		if json.Unmarshal(raw[k], &s) == nil && s != "" {
			m.Version = version(s)
			break
		}
	}
	var d deps
	for _, dep := range v.Deps {
		var n string
		if json.Unmarshal(dep, &n) == nil {
			d.add(n, "", "runtime")
			continue
		}
		var o struct {
			Name    string `json:"name"`
			Minimum string `json:"version>="`
			Host    bool   `json:"host"`
		}
		if json.Unmarshal(dep, &o) == nil && o.Name != "" {
			scope := "runtime"
			if o.Host {
				scope = "tool"
			}
			v := ""
			if o.Minimum != "" {
				v = ">= " + o.Minimum
			}
			d.add(o.Name, v, scope)
		}
	}
	d.finish(&m)
	return m
}

// parseConanfile reads a conanfile.txt: [requires] (name/version) and [tool_requires] and [build_requires] (tools).
func parseConanfile(b []byte) Manifest {
	m := Manifest{Ecosystem: "conan", Language: "C++", BuildTool: "Conan"}
	var d deps
	section := ""
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 0, 4096), maxXMLText)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		switch {
		case line == "" || strings.HasPrefix(line, "#"):
		case strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]"):
			section = strings.Trim(line, "[]")
		case section == "requires" || section == "tool_requires" || section == "build_requires":
			ref, _, _ := strings.Cut(line, "@")
			n, v, _ := strings.Cut(ref, "/")
			scope := "runtime"
			if section != "requires" {
				scope = "tool"
			}
			d.add(n, v, scope)
		}
	}
	d.finish(&m)
	return m
}

// parseCabal reads a .cabal file: the package's name and version, the compilers it is tested with and every build-depends list
// (continued lines included), each dependency with its constraint.
func parseCabal(b []byte) Manifest {
	m := Manifest{Ecosystem: "hackage", Language: "Haskell", BuildTool: "Cabal"}
	if !utf8.Valid(b) {
		m.Problems = append(m.Problems, problem("", "encoding", "the file is not UTF-8"))
		return m
	}
	var d deps
	for _, f := range cabalFields(b) {
		switch f.key {
		case "name":
			m.Name = name(f.value)
		case "version":
			m.Version = version(f.value)
		case "tested-with":
			m.Toolchain = append(m.Toolchain, Toolchain{Name: "ghc", Version: version(strings.TrimPrefix(strings.TrimSpace(f.value), "GHC"))})
		case "build-depends":
			for _, item := range strings.Split(f.value, ",") {
				n, c, _ := strings.Cut(strings.TrimSpace(item), " ")
				if n != "" && m.Name != n {
					d.add(n, strings.TrimSpace(c), "runtime")
				}
			}
		}
	}
	d.finish(&m)
	return m
}

// parseCabalProject reads a cabal.project: its packages (directories or globs, a .cabal file standing for its directory), members.
func parseCabalProject(b []byte) Manifest {
	m := Manifest{Ecosystem: "hackage", Language: "Haskell", BuildTool: "Cabal", Aggregator: true}
	for _, f := range cabalFields(b) {
		if f.key == "packages" {
			for _, p := range strings.Fields(strings.ReplaceAll(f.value, ",", " ")) {
				if strings.HasSuffix(p, ".cabal") {
					p = path.Dir(p)
				}
				m.Members = append(m.Members, strings.TrimSuffix(p, "/"))
			}
		}
	}
	m.Members = bounded(m.Members)
	return m
}

// cabalKV is one field of a Cabal file: its key in lower case and its value, its continued lines (indented deeper) joined.
type cabalKV struct{ key, value string }

func cabalFields(b []byte) []cabalKV {
	var out []cabalKV
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 0, 4096), maxXMLText)
	cur, indent := -1, 0 // the field being continued (-1: none) and its indentation
	for sc.Scan() && len(out) < maxMembers {
		line := sc.Text()
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "--") {
			continue
		}
		at := len(line) - len(strings.TrimLeft(line, " \t"))
		if r := cabalField.FindStringSubmatch(t); r != nil {
			out = append(out, cabalKV{strings.ToLower(r[1]), r[2]})
			cur, indent = len(out)-1, at
			continue
		}
		if cur >= 0 && at > indent && len(out[cur].value) < maxXMLText {
			out[cur].value += " " + t
			continue
		}
		cur = -1
	}
	return out
}

// parseStack reads a stack.yaml: its packages (members) and its resolver (the toolchain).
func parseStack(b []byte) Manifest {
	m := Manifest{Ecosystem: "hackage", Language: "Haskell", BuildTool: "Stack", Aggregator: true}
	var s struct {
		Resolver string   `yaml:"resolver"`
		Snapshot string   `yaml:"snapshot"`
		Packages []string `yaml:"packages"`
	}
	if err := yaml.Unmarshal(b, &s); err != nil {
		m.Problems = append(m.Problems, problem("", "syntax", "%s", err.Error()))
		return m
	}
	if r := version(cmpOr(s.Resolver, s.Snapshot)); r != "" {
		m.Toolchain = append(m.Toolchain, Toolchain{Name: "stackage", Version: r})
	}
	m.Members = bounded(s.Packages)
	m.Aggregator = len(m.Members) > 0
	return m
}

// parseJuliaProject reads a Julia Project.toml: the package's name and version, its [deps] (by name), the Julia [compat] gives and
// a [workspace]'s projects (members).
func parseJuliaProject(b []byte) Manifest {
	m := Manifest{Ecosystem: "julia", Language: "Julia", BuildTool: "Pkg"}
	var p struct {
		Name      string            `toml:"name"`
		Version   string            `toml:"version"`
		Deps      map[string]string `toml:"deps"`
		Compat    map[string]string `toml:"compat"`
		Workspace struct {
			Projects []string `toml:"projects"`
		} `toml:"workspace"`
	}
	if err := toml.Unmarshal(b, &p); err != nil {
		m.Problems = append(m.Problems, problem("", "syntax", "%s", err.Error()))
		return m
	}
	m.Name, m.Version = name(p.Name), version(p.Version)
	if v := version(p.Compat["julia"]); v != "" {
		m.Toolchain = append(m.Toolchain, Toolchain{Name: "julia", Version: v})
	}
	var d deps
	for _, k := range slices.Sorted(maps.Keys(p.Deps)) {
		d.add(k, p.Compat[k], "runtime")
	}
	d.finish(&m)
	m.Members = bounded(p.Workspace.Projects)
	m.Aggregator = len(m.Members) > 0 && m.Name == ""
	return m
}

// parseBazelModule reads a MODULE.bazel: the module's name and version and its bazel_dep calls.
func parseBazelModule(b []byte) Manifest {
	m := Manifest{Ecosystem: "bazel", BuildTool: "Bazel"}
	if !utf8.Valid(b) {
		m.Problems = append(m.Problems, problem("", "encoding", "the file is not UTF-8"))
		return m
	}
	s := stripRuby(b) // Starlark's comments start with #
	args := func(call string) map[string]string {
		out := map[string]string{}
		for _, a := range bazelArg.FindAllStringSubmatch(call, 4) {
			out[a[1]] = a[2]
		}
		return out
	}
	if r := bazelModule.FindStringSubmatch(s); r != nil {
		a := args(r[1])
		m.Name, m.Version = name(a["name"]), version(a["version"])
	}
	var d deps
	for _, r := range bazelDep.FindAllStringSubmatch(s, maxDependencies) {
		a := args(r[1])
		if a["name"] == "" {
			m.Unresolved++
			continue
		}
		scope := "runtime"
		if strings.Contains(r[1], "dev_dependency = True") {
			scope = "dev"
		}
		d.add(a["name"], a["version"], scope)
	}
	d.finish(&m)
	return m
}

// parseDescription reads an R package's DESCRIPTION (Debian control format): Package, Version, the R it depends on and its
// Depends, Imports, LinkingTo and Suggests; a DESCRIPTION without a Package is no R package's.
func parseDescription(b []byte) Manifest {
	m := Manifest{Ecosystem: "cran", Language: "R", BuildTool: "R CMD"}
	fields := map[string]string{}
	last := ""
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 0, 4096), maxXMLText)
	for sc.Scan() && len(fields) < 200 {
		line := sc.Text()
		if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			if last != "" && len(fields[last]) < maxXMLText {
				fields[last] += " " + strings.TrimSpace(line)
			}
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			last = ""
			continue
		}
		last = strings.TrimSpace(k)
		fields[last] = strings.TrimSpace(v)
	}
	if fields["Package"] == "" {
		m.Part = true
		return m
	}
	m.Name, m.Version = name(fields["Package"]), version(fields["Version"])
	var d deps
	for _, f := range []struct{ key, scope string }{{"Depends", "runtime"}, {"Imports", "runtime"}, {"LinkingTo", "runtime"}, {"Suggests", "dev"}} {
		for _, item := range strings.Split(fields[f.key], ",") {
			n, c, _ := strings.Cut(strings.TrimSpace(item), "(")
			n, c = strings.TrimSpace(n), strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(c), ")"))
			if n == "R" {
				m.Toolchain = append(m.Toolchain, Toolchain{Name: "r", Version: version(c)})
				continue
			}
			d.add(n, c, f.scope)
		}
	}
	d.finish(&m)
	return m
}

// parseShard reads a Crystal shard.yml: the shard's name and version, the Crystal it requires and its dependencies and development
// dependencies (a path one is a link).
func parseShard(b []byte) Manifest {
	m := Manifest{Ecosystem: "shards", Language: "Crystal", BuildTool: "Shards"}
	type dep struct {
		Version string `yaml:"version"`
		Path    string `yaml:"path"`
	}
	var s struct {
		Name    string         `yaml:"name"`
		Version string         `yaml:"version"`
		Crystal string         `yaml:"crystal"`
		Deps    map[string]dep `yaml:"dependencies"`
		DevDeps map[string]dep `yaml:"development_dependencies"`
	}
	if err := yaml.Unmarshal(b, &s); err != nil {
		m.Problems = append(m.Problems, problem("", "syntax", "%s", err.Error()))
		return m
	}
	m.Name, m.Version = name(s.Name), version(s.Version)
	if v := version(s.Crystal); v != "" {
		m.Toolchain = append(m.Toolchain, Toolchain{Name: "crystal", Version: v})
	}
	var d deps
	for _, list := range []struct {
		deps  map[string]dep
		scope string
	}{{s.Deps, "runtime"}, {s.DevDeps, "dev"}} {
		for _, k := range slices.Sorted(maps.Keys(list.deps)) {
			if p := list.deps[k].Path; p != "" {
				m.Local = appendLocal(m.Local, k, p)
				continue
			}
			d.add(k, list.deps[k].Version, list.scope)
		}
	}
	d.finish(&m)
	return m
}

// recognised are the builds a module is recognised by, with its language and build tool and no dependencies: Zig, Nim, Clojure
// (tools.deps and Leiningen) and Erlang.
var recognised = map[string][3]string{ //nolint:gochecknoglobals // fixed table
	"build.zig.zon": {"zig", "Zig", "Zig"}, "deps.edn": {"clojure", "Clojure", "tools.deps"}, "project.clj": {"clojure", "Clojure", "Leiningen"},
	"rebar.config": {"rebar", "Erlang", "rebar3"}, ".nimble": {"nimble", "Nim", "Nimble"}}

// parseRecognised gives a recognised build its module: the ecosystem, language and build tool, and the name and version a
// Leiningen project or a nimble file states.
func parseRecognised(key string, b []byte) Manifest {
	r := recognised[key]
	m := Manifest{Ecosystem: r[0], Language: r[1], BuildTool: r[2]}
	switch key {
	case "project.clj":
		if p := cljName.FindSubmatch(b); p != nil {
			m.Name, m.Version = name(string(p[1])), version(string(p[2]))
		}
	case ".nimble":
		if p := nimbleVersion.FindSubmatch(b); p != nil {
			m.Version = version(string(p[1]))
		}
	}
	return m
}
