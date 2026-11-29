package manifests

import (
	"bytes"
	"encoding/json"
	"strings"

	"go.yaml.in/yaml/v4"
	"golang.org/x/mod/modfile"

	"github.com/cantara/source-code-portal/internal/lib/untrusted"
)

// parseGoWork reads a go.work file: the modules it uses are its members; it has no code of its own.
func parseGoWork(b []byte) Manifest {
	m := Manifest{Ecosystem: "go", Language: "Go", BuildTool: "Go workspace", Aggregator: true}
	f, err := modfile.ParseWork("go.work", b, nil)
	if err != nil {
		m.Problems = append(m.Problems, problem("", "syntax", "%s", untrusted.FirstLine(err.Error())))
		return m
	}
	if f.Go != nil {
		m.Toolchain = append(m.Toolchain, Toolchain{Name: "go", Version: version(f.Go.Version)})
	}
	var uses []string
	for _, u := range f.Use {
		uses = append(uses, u.Path)
	}
	m.Members = bounded(uses)
	for _, rp := range f.Replace {
		if rp.New.Version == "" && localPath(rp.New.Path) {
			m.Local = appendLocal(m.Local, rp.Old.Path, rp.New.Path)
		}
	}
	return m
}

// parsePnpmWorkspace reads a pnpm-workspace.yaml: its packages are member patterns, those starting with ! leave members out.
func parsePnpmWorkspace(b []byte) Manifest {
	m := Manifest{Ecosystem: "npm", Language: "JavaScript", BuildTool: "pnpm", Aggregator: true}
	var w struct {
		Packages []string `yaml:"packages"`
	}
	if err := yaml.Unmarshal(b, &w); err != nil {
		m.Problems = append(m.Problems, problem("", "syntax", "%s", untrusted.FirstLine(err.Error())))
		return m
	}
	var in, out []string
	for _, p := range w.Packages {
		if ex, ok := strings.CutPrefix(p, "!"); ok {
			out = append(out, ex)
		} else {
			in = append(in, p)
		}
	}
	m.Members, m.Excludes = bounded(in), bounded(out)
	return m
}

// parseLerna reads a lerna.json: its packages are member patterns; the client names the package manager.
func parseLerna(b []byte) Manifest {
	m := Manifest{Ecosystem: "npm", Language: "JavaScript", BuildTool: "npm", Aggregator: true}
	var l struct {
		Packages  []string `json:"packages"`
		NpmClient string   `json:"npmClient"`
	}
	if err := json.Unmarshal(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")), &l); err != nil {
		m.Problems = append(m.Problems, problem("", "syntax", "%s", untrusted.FirstLine(err.Error())))
		return m
	}
	if l.NpmClient == "yarn" || l.NpmClient == "pnpm" {
		m.BuildTool = l.NpmClient
	}
	m.Members = bounded(l.Packages)
	return m
}

// parseNxProject reads an Nx project.json: a project of its own, with the projects it names in implicitDependencies.
func parseNxProject(b []byte, beside func(string) bool) Manifest {
	m := Manifest{Ecosystem: "nx", BuildTool: "Nx"}
	var p struct {
		Name     string   `json:"name"`
		Implicit []string `json:"implicitDependencies"`
	}
	if err := json.Unmarshal(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")), &p); err != nil {
		m.Problems = append(m.Problems, problem("", "syntax", "%s", untrusted.FirstLine(err.Error())))
		return m
	}
	m.Name = name(p.Name)
	if beside("tsconfig.json") || beside("tsconfig.lib.json") || beside("tsconfig.app.json") {
		m.Language = "TypeScript"
	}
	var d deps
	for _, n := range p.Implicit {
		if !strings.HasPrefix(n, "!") {
			d.add(n, "", "runtime")
		}
	}
	d.finish(&m)
	return m
}
