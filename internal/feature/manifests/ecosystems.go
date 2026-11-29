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

	"go.yaml.in/yaml/v4"
)

// Ruby (gemspecs, Gemfile), PHP (composer.json), Dart and Flutter (pubspec.yaml, melos.yaml), Elixir (mix.exs) and Deno
// (deno.json, deno.jsonc). A gemspec, a Gemfile and mix.exs are programs, read as text with the forms of design/manifests.md only;
// the others are data.

var (
	gemDependency  = regexp.MustCompile(`(?m)^\s*\w{1,20}\.add_(runtime_|development_)?dependency\s*\(?\s*(.*)$`)
	gemVersionRef  = regexp.MustCompile(`\b\w{1,20}\.version\s*=\s*([A-Z][A-Za-z0-9_]{0,100}(?:::[A-Z][A-Za-z0-9_]{0,100}){0,5})::VERSION\b`)
	gemRuby        = regexp.MustCompile(`\b\w{1,20}\.required_ruby_version\s*=\s*['"]([^'"\n]{1,50})['"]`)
	gemQuoted      = regexp.MustCompile(`['"]([^'"\n]{1,200})['"]`)
	gemLine        = regexp.MustCompile(`(?m)^\s*gem(?:\s+|\s*\()\s*(.*)$`)
	gemPath        = regexp.MustCompile(`(?::path\s*=>|path:)\s*['"]([^'"\n]{1,400})['"]`)
	gemfileRuby    = regexp.MustCompile(`(?m)^\s*ruby\s*\(?\s*['"]([^'"\n]{1,50})['"]`)
	gemGroup       = regexp.MustCompile(`^\s*group\b(.*)\bdo\s*$`)
	gemBlock       = regexp.MustCompile(`\bdo\s*(\|[^|]*\|)?\s*$`)
	rubyVersionDef = regexp.MustCompile(`\bVERSION\s*=\s*['"]([^'"\n]{1,100})['"]`)
	mixApp         = regexp.MustCompile(`\bapp\s*:\s*:([a-z_][a-z0-9_]{0,100})`)
	mixVersion     = regexp.MustCompile(`\bversion\s*:\s*"([^"\n]{1,100})"`)
	mixElixir      = regexp.MustCompile(`\belixir\s*:\s*"([^"\n]{1,50})"`)
	mixAppsPath    = regexp.MustCompile(`\bapps_path\s*:\s*"([^"\n]{1,200})"`)
	mixDeps        = regexp.MustCompile(`(?s)defp?\s+deps\b[^\[]{0,200}\[(.*?)\]\s*end`)
	mixTuple       = regexp.MustCompile(`\{\s*:([a-z_][a-z0-9_]{0,100})\s*(?:,([^{}]{0,400}))?\}`)
	mixRequirement = regexp.MustCompile(`^\s*"([^"\n]{1,100})"`)
	mixPath        = regexp.MustCompile(`\bpath\s*:\s*"([^"\n]{1,400})"`)
	mixOnly        = regexp.MustCompile(`\bonly\s*:\s*\[?\s*:(\w{1,20})`)
	trailingComma  = regexp.MustCompile(`,(\s*[}\]])`)
)

// parseGemspec reads a gemspec: the gem's name, its version (a literal, or X::VERSION, resolved from the lib/**/version.rb below
// it, shared.go), the Ruby version it requires and its dependencies.
func parseGemspec(b []byte) Manifest {
	m := Manifest{Ecosystem: "rubygems", Language: "Ruby", BuildTool: "RubyGems"}
	if !utf8.Valid(b) {
		m.Problems = append(m.Problems, problem("", "encoding", "the file is not UTF-8"))
		return m
	}
	s := stripRuby(b)
	if r := rubyName.FindStringSubmatch(s); r != nil {
		m.Name = name(r[1])
	}
	if r := rubyVersion.FindStringSubmatch(s); r != nil {
		m.Version = version(r[1])
	} else if gemVersionRef.MatchString(s) {
		m.VersionFrom = "version.rb"
	}
	if r := gemRuby.FindStringSubmatch(s); r != nil {
		m.Toolchain = append(m.Toolchain, Toolchain{Name: "ruby", Version: version(r[1])})
	}
	var d deps
	for _, r := range gemDependency.FindAllStringSubmatch(s, maxDependencies) {
		q := gemQuoted.FindAllStringSubmatch(r[2], 5)
		if len(q) == 0 || !strings.HasPrefix(strings.TrimSpace(r[2]), `'`) && !strings.HasPrefix(strings.TrimSpace(r[2]), `"`) {
			m.Unresolved++
			continue
		}
		var reqs []string
		for _, x := range q[1:] {
			reqs = append(reqs, x[1])
		}
		scope := "runtime"
		if r[1] == "development_" {
			scope = "dev"
		}
		d.add(q[0][1], strings.Join(reqs, ", "), scope)
	}
	d.finish(&m)
	return m
}

// parseGemfile reads a Gemfile: the Ruby version, each gem with its requirements (in a test or development group: dev), and a gem
// with a path, a link.
func parseGemfile(b []byte) Manifest {
	m := Manifest{Ecosystem: "rubygems", Language: "Ruby", BuildTool: "Bundler"}
	if !utf8.Valid(b) {
		m.Problems = append(m.Problems, problem("", "encoding", "the file is not UTF-8"))
		return m
	}
	s := stripRuby(b)
	if r := gemfileRuby.FindStringSubmatch(s); r != nil {
		m.Toolchain = append(m.Toolchain, Toolchain{Name: "ruby", Version: version(r[1])})
	}
	var d deps
	var blocks []bool // the open do ... end blocks: whether each is a test or development group
	for _, line := range strings.Split(s, "\n") {
		t := strings.TrimSpace(line)
		switch {
		case gemGroup.MatchString(t):
			g := gemGroup.FindStringSubmatch(t)[1]
			blocks = append(blocks, strings.Contains(g, ":test") || strings.Contains(g, ":development"))
			continue
		case t == "end" && len(blocks) > 0:
			blocks = blocks[:len(blocks)-1]
			continue
		case gemBlock.MatchString(t) && !strings.HasPrefix(t, "gem"):
			blocks = append(blocks, false)
			continue
		}
		r := gemLine.FindStringSubmatch(line)
		if r == nil {
			continue
		}
		args := strings.TrimSpace(r[1])
		q := gemQuoted.FindAllStringSubmatch(args, 5)
		if len(q) == 0 || !strings.HasPrefix(args, `'`) && !strings.HasPrefix(args, `"`) {
			m.Unresolved++
			continue
		}
		if p := gemPath.FindStringSubmatch(args); p != nil {
			m.Local = appendLocal(m.Local, q[0][1], p[1])
			continue
		}
		var reqs []string
		for _, x := range q[1:] {
			if v := x[1]; strings.ContainsAny(v[:1], "<>=~!0123456789") {
				reqs = append(reqs, v)
			}
		}
		scope := "runtime"
		if slices.Contains(blocks, true) {
			scope = "dev"
		}
		d.add(q[0][1], strings.Join(reqs, ", "), scope)
	}
	d.finish(&m)
	return m
}

// parseGemfileLock reads a Gemfile.lock: each gem's locked version, a shared file for the Gemfile beside it.
func parseGemfileLock(b []byte) Manifest {
	m := Manifest{Ecosystem: "rubygems", Shared: true, Versions: map[string]string{}}
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 0, 4096), maxXMLText)
	for sc.Scan() && len(m.Versions) < maxDependencies {
		line := sc.Text()
		if !strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "     ") { // a spec, not its own dependencies
			continue
		}
		if n, v, ok := strings.Cut(strings.TrimSpace(line), " ("); ok {
			m.Versions[name(n)] = version(strings.TrimSuffix(v, ")"))
		}
	}
	return m
}

// parseVersionRb reads a version.rb: the VERSION it defines, a shared file for the gemspecs above it.
func parseVersionRb(b []byte) Manifest {
	m := Manifest{Ecosystem: "rubygems", Shared: true}
	if r := rubyVersionDef.FindSubmatch(b); r != nil {
		m.Versions = map[string]string{"VERSION": version(string(r[1]))}
	}
	return m
}

// parseRubyVersion reads a .ruby-version: the Ruby the projects below it use, a shared file.
func parseRubyVersion(b []byte) Manifest {
	m := Manifest{Ecosystem: "rubygems", Shared: true}
	if v := version(strings.TrimPrefix(strings.TrimSpace(string(b)), "ruby-")); v != "" && utf8.Valid(b) {
		m.Toolchain = []Toolchain{{Name: "ruby", Version: v}}
	}
	return m
}

// parseComposer reads a composer.json: the package's name, version and type, the PHP version it requires, its requirements and
// development requirements, and the path repositories it lists, its members.
func parseComposer(b []byte) Manifest {
	m := Manifest{Ecosystem: "composer", Language: "PHP", BuildTool: "Composer"}
	var c struct {
		Name         string            `json:"name"`
		Version      string            `json:"version"`
		Require      map[string]string `json:"require"`
		RequireDev   map[string]string `json:"require-dev"`
		Repositories json.RawMessage   `json:"repositories"`
	}
	if err := json.Unmarshal(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")), &c); err != nil {
		m.Problems = append(m.Problems, problem("", "syntax", "%s", err.Error()))
		return m
	}
	m.Name, m.Version = name(c.Name), version(c.Version)
	var d deps
	for _, req := range []struct {
		list  map[string]string
		scope string
	}{{c.Require, "runtime"}, {c.RequireDev, "dev"}} {
		for _, k := range slices.Sorted(maps.Keys(req.list)) {
			switch {
			case k == "php":
				m.Toolchain = append(m.Toolchain, Toolchain{Name: "php", Version: version(req.list[k])})
			case strings.HasPrefix(k, "ext-") || strings.HasPrefix(k, "lib-"):
			default:
				d.add(k, req.list[k], req.scope)
			}
		}
	}
	type repo struct {
		Type string `json:"type"`
		URL  string `json:"url"`
	}
	var repos []repo
	if json.Unmarshal(c.Repositories, &repos) != nil { // or an object of them by name
		var byName map[string]repo
		_ = json.Unmarshal(c.Repositories, &byName)
		for _, k := range slices.Sorted(maps.Keys(byName)) {
			repos = append(repos, byName[k])
		}
	}
	for _, r := range repos {
		if r.Type == "path" && r.URL != "" {
			m.Members = append(m.Members, r.URL)
		}
	}
	m.Members = bounded(m.Members)
	m.Aggregator = m.Name == "" && len(m.Members) > 0
	d.finish(&m)
	return m
}

// pubDependency is a pubspec dependency: a version constraint, or a map with a version, a path, an sdk, git or hosted.
type pubDependency struct {
	version, path, sdk string
}

func (p *pubDependency) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		p.version = n.Value
		return nil
	}
	var m map[string]any
	if err := n.Decode(&m); err != nil {
		return nil //nolint:nilerr // a form not read is no dependency's version
	}
	p.version, _ = m["version"].(string)
	p.path, _ = m["path"].(string)
	p.sdk, _ = m["sdk"].(string)
	return nil
}

// parsePubspec reads a pubspec.yaml: the package's name and version, the SDKs it requires, its dependencies (a path one is a link,
// the Flutter SDK makes it a Flutter package) and the members of a pub workspace.
func parsePubspec(b []byte) Manifest {
	m := Manifest{Ecosystem: "pub", Language: "Dart", BuildTool: "pub"}
	var p struct {
		Name        string                   `yaml:"name"`
		Version     string                   `yaml:"version"`
		PublishTo   string                   `yaml:"publish_to"`
		Environment map[string]string        `yaml:"environment"`
		Deps        map[string]pubDependency `yaml:"dependencies"`
		DevDeps     map[string]pubDependency `yaml:"dev_dependencies"`
		Workspace   []string                 `yaml:"workspace"`
		Flutter     any                      `yaml:"flutter"`
	}
	if err := yaml.Unmarshal(b, &p); err != nil {
		m.Problems = append(m.Problems, problem("", "syntax", "%s", err.Error()))
		return m
	}
	m.Name, m.Version = name(p.Name), version(p.Version)
	for _, k := range []string{"sdk", "flutter"} {
		if v := version(p.Environment[k]); v != "" {
			m.Toolchain = append(m.Toolchain, Toolchain{Name: map[string]string{"sdk": "dart", "flutter": "flutter"}[k], Version: v})
		}
	}
	var d deps
	for _, list := range []struct {
		deps  map[string]pubDependency
		scope string
	}{{p.Deps, "runtime"}, {p.DevDeps, "dev"}} {
		for _, k := range slices.Sorted(maps.Keys(list.deps)) {
			dep := list.deps[k]
			switch {
			case dep.sdk == "flutter":
				m.BuildTool = "Flutter"
				d.add(k, "", list.scope) // the mark of a Flutter app (pairs)
			case dep.sdk != "":
			case dep.path != "":
				m.Local = appendLocal(m.Local, k, dep.path)
			default:
				d.add(k, dep.version, list.scope)
			}
		}
	}
	m.Members = bounded(p.Workspace)
	m.Aggregator = len(m.Members) > 0 && len(p.Deps) == 0
	d.finish(&m)
	return m
}

// parseMelos reads a melos.yaml: the workspace's name and the packages it lists (globs), its members.
func parseMelos(b []byte) Manifest {
	m := Manifest{Ecosystem: "pub", Language: "Dart", BuildTool: "Melos", Aggregator: true}
	var c struct {
		Name     string   `yaml:"name"`
		Packages []string `yaml:"packages"`
	}
	if err := yaml.Unmarshal(b, &c); err != nil {
		m.Problems = append(m.Problems, problem("", "syntax", "%s", err.Error()))
		return m
	}
	m.Name, m.Members = name(c.Name), bounded(c.Packages)
	return m
}

// parseMix reads a mix.exs: the application, its version, the Elixir it requires, an umbrella's apps directory (its apps are the
// members) and the dependencies of its deps function (a path or an umbrella sibling is a link).
func parseMix(b []byte) Manifest {
	m := Manifest{Ecosystem: "hex", Language: "Elixir", BuildTool: "Mix"}
	if !utf8.Valid(b) {
		m.Problems = append(m.Problems, problem("", "encoding", "the file is not UTF-8"))
		return m
	}
	s := stripRuby(b) // Elixir's comments are Ruby's
	if r := mixApp.FindStringSubmatch(s); r != nil {
		m.Name = name(r[1])
	}
	if r := mixVersion.FindStringSubmatch(s); r != nil {
		m.Version = version(r[1])
	}
	if r := mixElixir.FindStringSubmatch(s); r != nil {
		m.Toolchain = append(m.Toolchain, Toolchain{Name: "elixir", Version: version(r[1])})
	}
	if r := mixAppsPath.FindStringSubmatch(s); r != nil {
		m.Members, m.Aggregator = []string{strings.TrimSuffix(r[1], "/") + "/*"}, true
	}
	var d deps
	if body := mixDeps.FindStringSubmatch(s); body != nil {
		for _, t := range mixTuple.FindAllStringSubmatch(body[1], maxDependencies) {
			opts := t[2]
			scope := "runtime"
			if o := mixOnly.FindStringSubmatch(opts); o != nil && (o[1] == "test" || o[1] == "dev") {
				scope = map[string]string{"test": "test", "dev": "dev"}[o[1]]
			}
			switch {
			case mixPath.MatchString(opts):
				m.Local = appendLocal(m.Local, t[1], mixPath.FindStringSubmatch(opts)[1])
			case strings.Contains(opts, "in_umbrella: true"):
				m.Local = appendLocal(m.Local, t[1], "../"+t[1])
			case mixRequirement.MatchString(opts):
				d.add(t[1], mixRequirement.FindStringSubmatch(opts)[1], scope)
			case strings.Contains(opts, "github:") || strings.Contains(opts, "git:"):
				d.add(t[1], "", scope)
			default:
				m.Unresolved++
			}
		}
		if open := strings.Count(body[1], "{:"); open > len(mixTuple.FindAllString(body[1], maxDependencies)) {
			m.Unresolved += open - len(mixTuple.FindAllString(body[1], maxDependencies))
		}
	}
	d.finish(&m)
	return m
}

// parseDeno reads a deno.json or deno.jsonc: the package's name and version, its imports (jsr: ones by the package's name, npm: ones
// as npm:name) and the members of a workspace.
func parseDeno(b []byte) Manifest {
	m := Manifest{Ecosystem: "deno", Language: "TypeScript", BuildTool: "Deno"}
	if !utf8.Valid(b) {
		m.Problems = append(m.Problems, problem("", "encoding", "the file is not UTF-8"))
		return m
	}
	var c struct {
		Name      string            `json:"name"`
		Version   string            `json:"version"`
		Imports   map[string]string `json:"imports"`
		Workspace []string          `json:"workspace"`
	}
	text := trailingComma.ReplaceAllString(strip(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))), "$1")
	if err := json.Unmarshal([]byte(text), &c); err != nil {
		m.Problems = append(m.Problems, problem("", "syntax", "%s", err.Error()))
		return m
	}
	m.Name, m.Version = name(c.Name), version(c.Version)
	var d deps
	for _, k := range slices.Sorted(maps.Keys(c.Imports)) {
		spec := c.Imports[k]
		for _, registry := range []string{"jsr:", "npm:"} {
			ref, ok := strings.CutPrefix(spec, registry)
			if !ok {
				continue
			}
			n, v := ref, ""
			if at := strings.LastIndex(ref, "@"); at > 0 {
				n, v = ref[:at], ref[at+1:]
			}
			if registry == "npm:" {
				n = "npm:" + n
			}
			d.add(n, v, "runtime")
		}
	}
	m.Members = bounded(c.Workspace)
	m.Aggregator = len(m.Members) > 0 && m.Name == "" && len(c.Imports) == 0
	d.finish(&m)
	return m
}

// rubyShared reports whether the file at p is one of Ruby's shared files: a version.rb below a lib directory, a .ruby-version.
func rubyShared(p string) bool {
	switch path.Base(p) {
	case "version.rb":
		return strings.HasPrefix(p, "lib/") || strings.Contains(p, "/lib/")
	case ".ruby-version":
		return true
	}
	return false
}
