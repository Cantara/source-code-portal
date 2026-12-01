package manifests

import (
	"bufio"
	"bytes"
	"path"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"

	"github.com/cantara/source-code-portal/internal/lib/buildfile"
)

// Shared files are read like build files but make no module: they apply to the build files below them when the manifests are
// collected (collect): Gradle's version catalog (gradle/libs.versions.toml, for the build whose settings sit above its gradle/
// directory) and lock file (gradle.lockfile, for the build file beside it), and .NET's Directory.Packages.props (central
// versions), Directory.Build.props (target frameworks) and global.json (the SDK), each for the projects below it, the nearest one.

// buildNames map a build file's base name to its ecosystem.
var buildNames = map[string]string{"go.mod": "go", "go.work": "go", "package.json": "npm", "pnpm-workspace.yaml": "npm", //nolint:gochecknoglobals // fixed table
	"lerna.json": "npm", "project.json": "nx", "pom.xml": "maven", "Cargo.toml": "cargo", "pyproject.toml": "pypi",
	"settings.gradle": "gradle", "settings.gradle.kts": "gradle", "build.gradle": "gradle", "build.gradle.kts": "gradle",
	"build.sbt": "sbt", "Package.swift": "swift", "Podfile": "cocoapods", "Gemfile": "rubygems", "composer.json": "composer",
	"pubspec.yaml": "pub", "melos.yaml": "pub", "mix.exs": "hex", "deno.json": "deno", "deno.jsonc": "deno", "CMakeLists.txt": "cmake",
	"meson.build": "meson", "vcpkg.json": "vcpkg", "conanfile.txt": "conan", "cabal.project": "hackage", "stack.yaml": "hackage",
	"Project.toml": "julia", "MODULE.bazel": "bazel", "DESCRIPTION": "cran", "shard.yml": "shards", "build.zig.zon": "zig",
	"deps.edn": "clojure", "project.clj": "clojure", "rebar.config": "rebar"}

// buildSuffixes map a build file's extension to its ecosystem, for the files named by their project.
var buildSuffixes = map[string]string{".csproj": "nuget", ".fsproj": "nuget", ".vbproj": "nuget", ".sln": "nuget", ".slnx": "nuget", //nolint:gochecknoglobals // fixed table
	".podspec": "cocoapods", ".gemspec": "rubygems", ".cabal": "hackage", ".nimble": "nimble"}

// sharedNames map a shared file's base name to its ecosystem.
var sharedNames = map[string]string{"libs.versions.toml": "gradle", "gradle.lockfile": "gradle", //nolint:gochecknoglobals // fixed table
	"Directory.Packages.props": "nuget", "Directory.Build.props": "nuget", "global.json": "nuget", "Podfile.lock": "cocoapods",
	"Gemfile.lock": "rubygems", ".bazelversion": "bazel"}

// ecosystemOf is the ecosystem of the file at p when it is read: a build file or a shared file; "" otherwise.
func ecosystemOf(p string) string {
	b := path.Base(p)
	if e := buildNames[b]; e != "" {
		return e
	}
	if e := buildSuffixes[path.Ext(b)]; e != "" && len(b) > len(path.Ext(b)) {
		return e
	}
	if buildfile.Xcode(p) {
		return "xcode"
	}
	if rubyShared(p) {
		return "rubygems"
	}
	if b == "libs.versions.toml" && path.Base(path.Dir(p)) != "gradle" {
		return ""
	}
	return sharedNames[b]
}

// isShared reports whether the file at p is a shared file.
func isShared(p string) bool {
	return ecosystemOf(p) != "" && (sharedNames[path.Base(p)] != "" || rubyShared(p))
}

// keyOf is the name a build file is known by among its kind: its base name, or *.ext for the files named by their project.
func keyOf(p string) string {
	b := path.Base(p)
	if buildNames[b] == "" && buildSuffixes[path.Ext(b)] != "" {
		return "*" + path.Ext(b)
	}
	return b
}

// parseCatalog reads a Gradle version catalog: each library's coordinates and version by its accessor (libs.a.b for the alias
// a-b, a_b or a.b), and each plugin's id by libs.plugins.x.
func parseCatalog(b []byte) Manifest {
	m := Manifest{Ecosystem: "gradle", Shared: true, Versions: map[string]string{}}
	var c struct {
		Versions  map[string]any `toml:"versions"`
		Libraries map[string]any `toml:"libraries"`
		Plugins   map[string]any `toml:"plugins"`
	}
	if err := toml.Unmarshal(b, &c); err != nil {
		m.Problems = append(m.Problems, problem("", "syntax", "%s", err.Error()))
		return m
	}
	ver := func(v any) string { // "1.2", { ref = "x" } or { strictly = "1.2" }, ...
		switch t := v.(type) {
		case string:
			return t
		case map[string]any:
			if ref, ok := t["ref"].(string); ok {
				s, _ := c.Versions[ref].(string)
				return s
			}
			for _, k := range []string{"strictly", "require", "prefer"} {
				if s, ok := t[k].(string); ok {
					return s
				}
			}
		}
		return ""
	}
	for alias, v := range c.Libraries {
		coords := ""
		switch t := v.(type) {
		case string:
			coords = t
		case map[string]any:
			mod, _ := t["module"].(string)
			if g, ok := t["group"].(string); ok && mod == "" {
				n, _ := t["name"].(string)
				mod = g + ":" + n
			}
			coords = mod
			if vr := ver(t["version"]); vr != "" {
				coords += ":" + vr
			} else if r, ok := t["version.ref"].(string); ok {
				s, _ := c.Versions[r].(string)
				coords += ":" + s
			}
		}
		if len(m.Versions) < maxDependencies && strings.Count(coords, ":") >= 1 {
			m.Versions["libs."+accessor(alias)] = name(coords)
		}
	}
	for alias, v := range c.Plugins {
		id := ""
		switch t := v.(type) {
		case string:
			id, _, _ = strings.Cut(t, ":")
		case map[string]any:
			id, _ = t["id"].(string)
		}
		if id != "" && len(m.Versions) < maxDependencies {
			m.Versions["libs.plugins."+accessor(alias)] = name(id)
		}
	}
	return m
}

// accessor is an alias as Gradle's generated accessor names it: its separators as dots, lower case.
func accessor(alias string) string {
	return strings.ToLower(strings.NewReplacer("-", ".", "_", ".").Replace(alias))
}

// parseLockfile reads a gradle.lockfile: the version locked for each module (group:artifact:version=configurations).
func parseLockfile(b []byte) Manifest {
	m := Manifest{Ecosystem: "gradle", Shared: true, Versions: map[string]string{}}
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 0, 4096), maxXMLText)
	for sc.Scan() && len(m.Versions) < maxDependencies {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "empty=") {
			continue
		}
		coords, _, _ := strings.Cut(line, "=")
		if parts := strings.Split(coords, ":"); len(parts) == 3 {
			m.Versions[name(parts[0]+":"+parts[1])] = version(parts[2])
		}
	}
	return m
}

// collect turns the manifests read into the ones the modules are made of: an sbt build's subprojects become manifests of their
// own, the shared files are applied to the build files they cover and left out. It returns the paths of the subprojects too, to
// be found beside the tree's build files.
func collect(read []Manifest) ([]Manifest, []string) {
	var ms, shared []Manifest
	var subs []string
	for _, m := range read {
		if m.Shared {
			shared = append(shared, m)
			continue
		}
		ms = append(ms, m)
		for _, s := range m.Subs {
			if !slices.ContainsFunc(read, func(o Manifest) bool { return o.Path == s.Path }) {
				ms, subs = append(ms, s), append(subs, s.Path)
			}
		}
	}
	for i := range ms {
		ms[i].Subs = nil
		apply(&ms[i], shared)
	}
	slices.SortFunc(ms, func(a, b Manifest) int { return strings.Compare(a.Path, b.Path) })
	return ms, subs
}

// apply applies the shared files that cover m to it, on copies: the manifest read stays as it was stored.
func apply(m *Manifest, shared []Manifest) {
	m.Plugins, m.Dependencies, m.Toolchain = slices.Clone(m.Plugins), slices.Clone(m.Dependencies), slices.Clone(m.Toolchain)
	dir := dirOf(m.Path)
	nearest := func(base string, covers func(sharedDir string) bool) *Manifest {
		var best *Manifest
		for i := range shared {
			s := &shared[i]
			if path.Base(s.Path) == base && covers(dirOf(s.Path)) && (best == nil || len(s.Path) > len(best.Path)) {
				best = s
			}
		}
		return best
	}
	below := func(d string) bool { return d == "" || d == dir || strings.HasPrefix(dir, d+"/") }
	switch m.Ecosystem {
	case "gradle":
		catalog := nearest("libs.versions.toml", func(d string) bool { return below(dirOf(d)) })
		lock := nearest("gradle.lockfile", func(d string) bool { return d == dir })
		gradleResolve(m, catalog, lock)
	case "rubygems":
		rubyApply(m, dir, shared, nearest, below)
	case "bazel":
		if bv := nearest(".bazelversion", below); bv != nil {
			m.Toolchain = append(m.Toolchain, bv.Toolchain...)
		}
	case "cocoapods":
		if lock := nearest("Podfile.lock", func(d string) bool { return d == dir }); lock != nil {
			for i, d := range m.Dependencies {
				if d.Version == "" {
					m.Dependencies[i].Version = lock.Versions[d.Name]
				}
			}
		}
	case "nuget":
		if central := nearest("Directory.Packages.props", below); central != nil {
			for i, d := range m.Dependencies {
				if d.Version == "" {
					m.Dependencies[i].Version = central.Versions[d.Name]
				}
			}
		}
		if props := nearest("Directory.Build.props", below); props != nil && len(m.Toolchain) == 0 && len(m.Members) == 0 {
			m.Toolchain = append(m.Toolchain, props.Toolchain...)
		}
		if sdk := nearest("global.json", below); sdk != nil && len(m.Members) == 0 {
			m.Toolchain = append(m.Toolchain, sdk.Toolchain...)
		}
	}
}

// gradleResolve resolves a Gradle build's catalog accessors (libs.x) through its version catalog, a missing one counted
// unresolved, and gives the dependencies without a version the one its lock file holds.
func gradleResolve(m *Manifest, catalog, lock *Manifest) {
	var resolved bool
	for i, p := range m.Plugins {
		if strings.HasPrefix(p, "libs.plugins.") && catalog != nil && catalog.Versions[accessor(p)] != "" {
			m.Plugins[i], resolved = catalog.Versions[accessor(p)], true // the key the catalog's aliases are kept by, as libraries
		}
	}
	if resolved {
		gradleKind(m)
	}
	var d deps
	for _, dep := range m.Dependencies {
		if !strings.HasPrefix(dep.Name, "libs.") {
			d.add(dep.Name, dep.Version, dep.Scope)
			continue
		}
		var coords string
		if catalog != nil {
			coords = catalog.Versions[accessor(dep.Name)]
		}
		parts := strings.SplitN(coords, ":", 3)
		if len(parts) < 2 {
			m.Unresolved++
			continue
		}
		v := ""
		if len(parts) == 3 {
			v = parts[2]
		}
		d.add(parts[0]+":"+parts[1], v, dep.Scope)
	}
	m.Dependencies = nil
	d.finish(m)
	if lock != nil {
		for i, dep := range m.Dependencies {
			if dep.Version == "" {
				m.Dependencies[i].Version = lock.Versions[dep.Name]
			}
		}
	}
	sortDependencies(m.Dependencies)
}

// rubyApply gives a Gemfile the versions its lock file holds, a gemspec the VERSION its lib/**/version.rb defines (the one at
// lib/<name>/version.rb first) and a Ruby project the Ruby of the nearest .ruby-version when it names none.
func rubyApply(m *Manifest, dir string, shared []Manifest, nearest func(string, func(string) bool) *Manifest, below func(string) bool) {
	if lock := nearest("Gemfile.lock", func(d string) bool { return d == dir }); lock != nil {
		for i, d := range m.Dependencies {
			if d.Version == "" {
				m.Dependencies[i].Version = lock.Versions[d.Name]
			}
		}
	}
	if m.VersionFrom == "version.rb" {
		lib := path.Join(dir, "lib") + "/"
		var found *Manifest
		for i := range shared {
			s := &shared[i]
			if path.Base(s.Path) != "version.rb" || !strings.HasPrefix(s.Path, lib) || s.Versions["VERSION"] == "" {
				continue
			}
			if found == nil || s.Path == lib+m.Name+"/version.rb" || len(s.Path) < len(found.Path) && found.Path != lib+m.Name+"/version.rb" {
				found = s
			}
		}
		if found != nil {
			m.Version = found.Versions["VERSION"]
		}
	}
	if rv := nearest(".ruby-version", below); rv != nil && len(m.Toolchain) == 0 {
		m.Toolchain = append(m.Toolchain, rv.Toolchain...)
	}
}
