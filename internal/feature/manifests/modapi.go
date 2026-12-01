package manifests

import (
	"cmp"
	"maps"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/cantara/source-code-portal/internal/platform/httpapi/oapi"
	"github.com/cantara/source-code-portal/internal/platform/snapshot"
)

// Detail adds the tree of modules to a repository's detail when it has two or more nodes.
func Detail(_ *snapshot.Snapshot, e *snapshot.RepoEntry, d *oapi.RepoDetail) {
	if ms, _ := ModulesOf(e); len(ms.Nodes) >= 2 {
		out := toModules(ms)
		d.Modules = &out
	}
}

func toModules(ms Modules) oapi.Modules {
	out := oapi.Modules{Nodes: make([]oapi.Module, 0, len(ms.Nodes)), Problems: fileProblems(ms.Problems)}
	out.Read.Files, out.Read.Of = ms.Files, ms.Of
	if ms.Runner != "" {
		out.Runner = &ms.Runner
	}
	for _, m := range ms.Nodes {
		out.Nodes = append(out.Nodes, toModule(m))
	}
	return out
}

func toModule(m Module) oapi.Module {
	out := oapi.Module{Contracts: nilIfEmpty(m.Contracts), Path: m.Path, Name: m.Name, Label: m.Label, Kind: oapi.ModuleKind(m.Kind), Ecosystems: append([]string{}, m.Ecosystems...),
		Language: m.Language, BuildTool: m.BuildTool, Toolchains: make([]oapi.ModuleToolchain, 0, len(m.Toolchains)), Version: m.Version,
		Members: append([]string{}, m.Members...), Links: make([]oapi.ModuleLink, 0, len(m.Links)), Readme: m.Readme, Problems: fileProblems(m.Problems)}
	if m.Role != "" {
		r := oapi.ModuleRole(m.Role)
		out.Role = &r
	}
	if m.Parent != "" {
		p := m.Parent
		out.Parent = &p
	}
	for _, t := range m.Toolchains {
		out.Toolchains = append(out.Toolchains, oapi.ModuleToolchain{Name: t.Name, Version: t.Version, File: t.File})
	}
	for _, l := range m.Links {
		out.Links = append(out.Links, oapi.ModuleLink{To: l.To, Kind: oapi.ModuleLinkKind(l.Kind), Via: l.Via})
	}
	return out
}

func nilIfEmpty(s []string) *[]string {
	if len(s) == 0 {
		return nil
	}
	return &s
}

func fileProblems(ps []snapshot.Problem) []oapi.FileProblem {
	out := make([]oapi.FileProblem, 0, len(ps))
	for _, p := range ps {
		out = append(out, oapi.FileProblem{Pointer: p.Pointer, Code: p.Code, Message: p.Message})
	}
	return out
}

// monorepo is the repository summary's count of modules, nil when it is not a monorepo.
func monorepo(e *snapshot.RepoEntry) *oapi.Monorepo {
	ms, _ := ModulesOf(e)
	if !ms.Monorepo() {
		return nil
	}
	return &oapi.Monorepo{Modules: ms.Count(), Ecosystems: ms.Ecosystems()}
}

// nodeOf is the path of the node a build file belongs to, false when it belongs to none (tooling, or not read into the tree).
func nodeOf(ms Modules, file string) (string, bool) {
	for _, n := range ms.Nodes {
		if slices.Contains(n.Files, file) {
			return n.Path, true
		}
	}
	return "", false
}

// declares reports the module of the repository that declares a package name in the ecosystem's namespace, other than self.
func declares(ms Modules, mans []Manifest, ecosystem, n, self string) (string, bool) {
	for _, m := range mans {
		if m.Name == n && family(m.Ecosystem) == family(ecosystem) {
			if p, ok := nodeOf(ms, m.Path); ok && p != self {
				if node, _ := ms.Node(p); node.Kind != KindAggregator {
					return p, true
				}
			}
		}
	}
	return "", false
}

// ModuleView is the answer for the module at path p of e in s: false when p is not a module's (an aggregator, the root, unknown).
// The package is the caller's to add.
func ModuleView(s *snapshot.Snapshot, e *snapshot.RepoEntry, p string, now time.Time) (oapi.ModuleDetail, bool) {
	ms, fresh := ModulesOf(e)
	n, ok := ms.Node(p)
	if !ok || p == "" || n.Kind == KindAggregator {
		return oapi.ModuleDetail{}, false
	}
	self := e.Repo.Key()
	mans, _ := Of(e)
	out := oapi.ModuleDetail{Address: string(self), Module: toModule(n), Dependencies: []oapi.Dependency{}, UsedBy: []oapi.RepoLink{},
		UsedIn: []oapi.ModuleRef{}, Members: []oapi.ModuleRef{}, Freshness: oapi.FreshnessOf(fresh, now)}
	ref := func(q string) oapi.ModuleRef {
		m, _ := ms.Node(q)
		return oapi.ModuleRef{Path: q, Label: cmpOr(m.Label, path.Base(q))}
	}
	if n.Parent != "" {
		r := ref(n.Parent)
		out.Parent = &r
	}
	for _, m := range n.Members {
		out.Members = append(out.Members, ref(m))
	}
	for _, o := range ms.Nodes {
		if i := slices.IndexFunc(o.Links, func(l Link) bool { return l.To == p }); i >= 0 {
			r := ref(o.Path)
			k := oapi.ModuleRefKind(o.Links[i].Kind)
			r.Kind = &k
			out.UsedIn = append(out.UsedIn, r)
		}
	}
	names := map[pkg]bool{}
	seen := map[[2]string]bool{}
	for _, m := range mans {
		if !slices.Contains(n.Files, m.Path) {
			continue
		}
		if m.Name != "" {
			names[pkg{family(m.Ecosystem), m.Name}] = true
		}
		for _, d := range m.Dependencies {
			if seen[[2]string{d.Name, d.Scope}] {
				continue
			}
			seen[[2]string{d.Name, d.Scope}] = true
			out.Dependencies = append(out.Dependencies, dependency(s, self, ms, mans, m.Ecosystem, d, p))
		}
	}
	users := map[snapshot.RepoKey][]string{}
	for nm := range names {
		for _, k := range usedBy(s, self) {
			u, _ := s.Repo(k)
			if u == nil {
				continue
			}
			ums, _ := Of(u)
			for _, m := range ums {
				for _, d := range m.Dependencies {
					if d.Name == nm.name && family(m.Ecosystem) == nm.ecosystem && !slices.Contains(users[k], d.Name) {
						users[k] = append(users[k], d.Name)
					}
				}
			}
		}
	}
	for _, k := range slices.Sorted(maps.Keys(users)) {
		out.UsedBy = append(out.UsedBy, userLink(s, k, users[k]))
	}
	return out, true
}

// dependency is a declared dependency with the catalogued repositories and the module of the same repository that declare its name.
func dependency(s *snapshot.Snapshot, self snapshot.RepoKey, ms Modules, mans []Manifest, ecosystem string, d Dependency, own string) oapi.Dependency {
	repos := []string{}
	for _, p := range providers(s, ecosystem, d.Name) {
		if p != self {
			repos = append(repos, string(p))
		}
	}
	out := oapi.Dependency{Name: d.Name, Version: d.Version, Scope: oapi.DependencyScope(d.Scope), Repos: repos}
	if d.Scope != "parent" {
		if m, ok := declares(ms, mans, ecosystem, d.Name, own); ok {
			out.Module = &m
		}
	}
	return out
}

// userLink is a repository that depends on another through the names via, with the modules that do in a repository of several.
func userLink(s *snapshot.Snapshot, k snapshot.RepoKey, via []string) oapi.RepoLink {
	l := link(s, k, via)
	u, _ := s.Repo(k)
	if u == nil {
		return l
	}
	ms, _ := ModulesOf(u)
	if len(ms.Nodes) < 2 {
		return l
	}
	mans, _ := Of(u)
	var mods []string
	for _, m := range mans {
		if !slices.ContainsFunc(m.Dependencies, func(d Dependency) bool { return slices.Contains(via, d.Name) }) {
			continue
		}
		if p, ok := nodeOf(ms, m.Path); ok && !slices.Contains(mods, p) {
			mods = append(mods, p)
		}
	}
	if len(mods) > 0 {
		slices.Sort(mods)
		l.Modules = &mods
	}
	return l
}

// maxCardTrees is how many of a product's repositories of several modules its card draws.
const maxCardTrees = 2

// Dashboard adds to each product the modules of its members of several modules, and the largest two with their trees.
func Dashboard(s *snapshot.Snapshot, d *oapi.Dashboard) {
	for i := range d.Groups {
		g := &d.Groups[i]
		var trees []oapi.MonorepoTree
		for _, m := range g.Members {
			e := s.Repos[snapshot.RepoKey(m.Address)]
			if e == nil {
				continue
			}
			ms, _ := ModulesOf(e)
			if !ms.Monorepo() {
				continue
			}
			g.Modules += ms.Count()
			nodes := make([]oapi.Module, 0, len(ms.Nodes))
			for _, n := range ms.Nodes {
				nodes = append(nodes, toModule(n))
			}
			trees = append(trees, oapi.MonorepoTree{Address: m.Address, Owner: e.Repo.Owner, Name: e.Repo.Name, Modules: ms.Count(), Nodes: nodes})
		}
		slices.SortStableFunc(trees, func(a, b oapi.MonorepoTree) int {
			return cmp.Or(cmp.Compare(b.Modules, a.Modules), strings.Compare(a.Address, b.Address))
		})
		g.MoreMonorepos = max(0, len(trees)-maxCardTrees)
		g.Monorepos = append([]oapi.MonorepoTree{}, trees[:min(len(trees), maxCardTrees)]...)
	}
}

// Cards are e's modules that count as cards, in the tree's order, each with the links between them; nil when e is not a monorepo.
// The package is the caller's to add.
func Cards(e *snapshot.RepoEntry) []oapi.ModuleCard {
	ms, _ := ModulesOf(e)
	if !ms.Monorepo() {
		return nil
	}
	usedBy := map[string]int{}
	for _, n := range ms.Nodes {
		for _, to := range linkTargets(n) {
			usedBy[to]++
		}
	}
	var out []oapi.ModuleCard
	for _, n := range ms.Nodes {
		if counted(n) {
			out = append(out, oapi.ModuleCard{Module: toModule(n), Uses: len(linkTargets(n)), UsedBy: usedBy[n.Path]})
		}
	}
	return out
}

// linkTargets are the distinct modules n links to.
func linkTargets(n Module) []string {
	var out []string
	for _, l := range n.Links {
		if l.To != n.Path && !slices.Contains(out, l.To) {
			out = append(out, l.To)
		}
	}
	return out
}

// Group adds to a product's page the modules of its members of several modules.
func Group(s *snapshot.Snapshot, g snapshot.Group, out *oapi.Group) {
	for _, k := range g.Members {
		if e := s.Repos[k]; e != nil {
			if ms, _ := ModulesOf(e); ms.Monorepo() {
				out.Modules += ms.Count()
			}
		}
	}
}
