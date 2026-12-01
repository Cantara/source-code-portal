package manifests

import (
	"cmp"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/cantara/source-code-portal/internal/platform/httpapi/oapi"
	"github.com/cantara/source-code-portal/internal/platform/snapshot"
)

// Manifest is one package manifest of a repository (go.mod, package.json, pom.xml) with what it declares.
type Manifest struct {
	Path         string             `json:"path"`
	Ecosystem    string             `json:"ecosystem"` // go | npm | maven | cargo | pypi
	Name         string             `json:"name"`      // Go module path, npm package name, Maven groupId:artifactId
	Version      string             `json:"version,omitempty"`
	Language     string             `json:"language"`
	BuildTool    string             `json:"buildTool"`
	Toolchain    []Toolchain        `json:"toolchain,omitempty"`
	Dependencies []Dependency       `json:"dependencies,omitempty"`
	Problems     []snapshot.Problem `json:"problems,omitempty"`
	// What makes modules of it (modules.go): the members it lists, as written and relative to its directory, those it leaves out,
	// whether it is an aggregator (it lists members and has no code of its own) or a BOM, and its dependencies on a local path.
	Members    []string `json:"members,omitempty"`
	Excludes   []string `json:"excludes,omitempty"`
	Aggregator bool     `json:"aggregator,omitempty"`
	BOM        bool     `json:"bom,omitempty"`
	Local      []Local  `json:"local,omitempty"`
	// What links it to a module of another language (the links between languages): a crate's library kinds ([lib] crate-type:
	// cdylib, staticlib) and the Cargo.toml a maturin package builds, relative to its directory.
	CrateTypes []string `json:"crateTypes,omitempty"`
	Binds      string   `json:"binds,omitempty"`
	// What a build file read as text holds besides (gradle.go, sbt.go): its plugins, its group, how many of its dependencies and
	// members were written in a form not read, and the subprojects an sbt build defines in their directories.
	Plugins    []string `json:"plugins,omitempty"`
	Group      string   `json:"group,omitempty"`
	Unresolved int      `json:"unresolved,omitempty"`
	// VersionFrom names the shared file the version is defined in when the build file refers to it (a gem's X::VERSION).
	VersionFrom string `json:"versionFrom,omitempty"`
	// Part is a build file that is part of its parent's build, no module of its own (a CMakeLists.txt without a project()).
	Part bool       `json:"part,omitempty"`
	Subs []Manifest `json:"subs,omitempty"`
	// A shared file (shared.go) makes no module: the versions it gives by name and its toolchains apply to the build files below it.
	Shared   bool              `json:"shared,omitempty"`
	Versions map[string]string `json:"versions,omitempty"`
}

// Local is a dependency on a directory of the same repository: its name and its path relative to the manifest's directory.
type Local struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// Toolchain is a toolchain version a manifest states.
type Toolchain struct {
	Name    string `json:"name"` // go | node | java
	Version string `json:"version"`
}

// Dependency is one declared dependency.
type Dependency struct {
	Name    string `json:"name"`
	Version string `json:"version,omitempty"` // the requirement as written
	Scope   string `json:"scope"`             // runtime dev peer optional provided test indirect tool parent import
}

// pkg is a package name within its ecosystem.
type pkg struct{ ecosystem, name string }

// graph is the dependency index: who declares a package name, and who depends on whom.
type graph struct {
	providers map[pkg][]snapshot.RepoKey // sorted
	usedBy    map[snapshot.RepoKey][]snapshot.RepoKey
}

const (
	facet        snapshot.Facet[[]Manifest] = "manifests" // by path
	modulesFacet snapshot.Facet[Modules]    = "modules"
	graphIndex   snapshot.Index[graph]      = "manifests"
)

// ModulesOf returns the tree of modules of e with its freshness, with what the repository's scp.yaml declares of them applied
// (SetHints): every reader of the modules sees the same tree, merged once when the tree or the hints are published.
func ModulesOf(e *snapshot.RepoEntry) (Modules, snapshot.Freshness) {
	if hs, _ := hintsFacet.Get(e); len(hs) > 0 {
		return declaredFacet.Get(e)
	}
	return modulesFacet.Get(e)
}

// Of returns the manifests of e, by path, with their freshness.
func Of(e *snapshot.RepoEntry) ([]Manifest, snapshot.Freshness) { return facet.Get(e) }

// providers returns the repositories with a manifest that declares the package name in ecosystem, sorted.
func providers(s *snapshot.Snapshot, ecosystem, name string) []snapshot.RepoKey {
	return graphIndex.Get(s).providers[pkg{family(ecosystem), name}] // Gradle and sbt name Maven coordinates
}

// usedBy returns the repositories that declare a dependency on a package key provides, sorted.
func usedBy(s *snapshot.Snapshot, key snapshot.RepoKey) []snapshot.RepoKey {
	return graphIndex.Get(s).usedBy[key]
}

// Graph is the indexer of the dependencies between the repositories, for snapshot.NewPublisher.
func Graph() snapshot.Indexer {
	return graphIndex.Build(func(s *snapshot.Snapshot) graph {
		keys := slices.Sorted(maps.Keys(s.Repos))
		g := graph{providers: map[pkg][]snapshot.RepoKey{}}
		for _, k := range keys {
			ms, _ := Of(s.Repos[k])
			for _, m := range ms {
				if r := roleIn(s.Repos[k], dirOf(m.Path), m.Name); r == "samples" || r == "docs" || r == "deploy" {
					continue // a sample's name is no package others use
				}
				if p := (pkg{family(m.Ecosystem), m.Name}); m.Name != "" && !slices.Contains(g.providers[p], k) {
					g.providers[p] = append(g.providers[p], k)
				}
			}
		}
		users := map[snapshot.RepoKey]map[snapshot.RepoKey]bool{}
		for _, k := range keys {
			ms, _ := Of(s.Repos[k])
			for _, m := range ms {
				for _, d := range m.Dependencies {
					for _, p := range g.providers[pkg{family(m.Ecosystem), d.Name}] {
						if p != k {
							if users[p] == nil {
								users[p] = map[snapshot.RepoKey]bool{}
							}
							users[p][k] = true
						}
					}
				}
			}
		}
		g.usedBy = make(map[snapshot.RepoKey][]snapshot.RepoKey, len(users))
		for p, us := range users {
			g.usedBy[p] = slices.Sorted(maps.Keys(us))
		}
		return g
	})
}

// ArchiveEntry completes a retired repository's row with the repositories that still depend on it, archived ones not counted
// (design/archive.md).
func ArchiveEntry(s *snapshot.Snapshot, e *snapshot.RepoEntry, a *oapi.ArchiveEntry) {
	for _, k := range usedBy(s, e.Repo.Key()) {
		if u := s.Repos[k]; u != nil && !u.Repo.Archived {
			a.UsedBy++
		}
	}
}

// Lang is a language of a repository with its share of the bytes GitHub counts (0: none, a module's language).
type Lang struct {
	Name    string
	Percent int
	bytes   int
}

// minShare is the share of the bytes a language needs to be a language of the repository without a module of its own.
const minShare = 0.05

// LanguagesOf are the languages of e, the most bytes first: each one GitHub counts with at least 5% of the bytes, and each
// language of a module that counts.
func LanguagesOf(e *snapshot.RepoEntry) []Lang {
	ms, _ := ModulesOf(e)
	total := 0
	for _, b := range ms.Languages {
		total += b
	}
	share := func(b int) float64 { return float64(b) / float64(max(total, 1)) }
	var out []Lang
	for n, b := range ms.Languages {
		if share(b) >= minShare {
			out = append(out, Lang{Name: n, Percent: int(share(b)*100 + 0.5), bytes: b})
		}
	}
	for _, m := range ms.Nodes {
		if counted(m) && m.Language != "" && !slices.ContainsFunc(out, func(l Lang) bool { return strings.EqualFold(l.Name, m.Language) }) {
			b := ms.Languages[m.Language]
			out = append(out, Lang{Name: m.Language, Percent: int(share(b)*100 + 0.5), bytes: b})
		}
	}
	slices.SortFunc(out, func(a, b Lang) int { return cmp.Or(cmp.Compare(b.bytes, a.bytes), strings.Compare(a.Name, b.Name)) })
	return out
}

// Repo adds the language of the first manifest that names one, samples and the like left out, its languages and the count of
// modules of a monorepo to a repository summary.
func Repo(_ *snapshot.Snapshot, e *snapshot.RepoEntry, r *oapi.Repo) {
	r.Monorepo = monorepo(e)
	if langs := LanguagesOf(e); len(langs) > 0 {
		out := make([]oapi.RepoLanguage, 0, len(langs))
		for _, l := range langs {
			out = append(out, oapi.RepoLanguage{Name: l.Name, Percent: l.Percent})
		}
		r.Languages = &out
	}
	ms, _ := Of(e)
	for _, m := range ms {
		if m.Language != "" && !aside(roleIn(e, dirOf(m.Path), m.Name)) {
			r.Language = m.Language
			return
		}
	}
}

// Summary is what the manifests of a repository declare, for the Markdown surface.
type Summary struct {
	Technology   oapi.Technology
	Uses, UsedBy []snapshot.RepoKey // the other catalogued repositories it depends on and that depend on it, sorted
}

// Summarise sums up the manifests of e in s.
func Summarise(s *snapshot.Snapshot, e *snapshot.RepoEntry) Summary {
	v := view(s, e, time.Now())
	out := Summary{Technology: v.Technology, UsedBy: usedBy(s, e.Repo.Key())}
	for _, u := range v.Uses {
		out.Uses = append(out.Uses, snapshot.RepoKey(u.Address))
	}
	return out
}
