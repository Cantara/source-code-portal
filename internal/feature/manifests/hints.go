package manifests

import (
	"fmt"
	"slices"
	"strings"

	"github.com/cantara/source-code-portal/internal/platform/snapshot"
)

// RoleBridgeClient is the role of a module that runs another module of its repository (a client that starts a bridge and talks to it
// over its standard streams): only the repository's scp.yaml says so (MR8b, P-142), and unlike the other roles it counts.
const RoleBridgeClient = "bridge-client"

// LinkDeclared is the kind of a link the repository's scp.yaml declares (modules: uses) and no build file shows.
const LinkDeclared = "declared"

// Hint is what a repository's scp.yaml says of the modules a path or glob names: their role and the modules they use. The catalog
// reads it (catalog.ModuleHint); cmd/scp hands it over with SetHints.
type Hint struct {
	Pattern string
	Role    string
	Uses    []string
}

const hintsFacet snapshot.Facet[[]Hint] = "module-hints"

// pointer escapes a pattern as one JSON pointer segment.
var pointer = strings.NewReplacer("~", "~0", "/", "~1") //nolint:gochecknoglobals // fixed table

// declaredFacet is the tree with the hints applied, merged when either is published so a read costs nothing (ModulesOf).
const declaredFacet snapshot.Facet[Modules] = "modules-declared"

// Derived reports whether a facet is derived from others (the hints the descriptor holds, the tree merged with them), not data a
// job reads: the metrics of data kinds leave them out, so nothing is counted twice.
func Derived(kind string) bool { return kind == string(hintsFacet) || kind == string(declaredFacet) }

// SetHints keeps the repository's hints on its entry, applied to its modules (ModulesOf); none clears them.
func SetHints(e *snapshot.RepoEntry, hs []Hint, fresh snapshot.Freshness) {
	hintsFacet.Set(e, hs, fresh)
	applyHints(e)
}

// applyHints merges the entry's tree and hints into declaredFacet; with no hints it keeps the tree as it is.
func applyHints(e *snapshot.RepoEntry) {
	ms, fresh := modulesFacet.Get(e)
	if hs, _ := hintsFacet.Get(e); len(hs) > 0 && len(ms.Nodes) > 0 {
		ms = declared(ms, hs)
	}
	declaredFacet.Set(e, ms, fresh)
}

// declared applies hints to a tree: a role replaces the one the path gave, a used module becomes a link of kind declared. A pattern
// that names no module, and a used module that names none or several, is a problem in words; the rest still apply. The tree is
// copied, never changed in place: the facet's value is shared by every reader of the snapshot.
func declared(ms Modules, hs []Hint) Modules {
	out := ms
	out.Nodes = slices.Clone(ms.Nodes)
	out.Problems = slices.Clone(ms.Problems)
	problem := func(pattern, format string, args ...any) {
		out.Problems = append(out.Problems, snapshot.Problem{Pointer: "/modules/" + pointer.Replace(pattern), Code: "module-declared",
			Message: fmt.Sprintf(format, args...)})
	}
	for _, h := range hs {
		var hit []int
		for i, m := range out.Nodes {
			if m.Kind == KindModule && globMatch(h.Pattern, m.Path) {
				hit = append(hit, i)
			}
		}
		if len(hit) == 0 {
			problem(h.Pattern, "scp.yaml's modules: %s names no module", h.Pattern)
			continue
		}
		var to []string
		for _, u := range h.Uses {
			p, msg := usedModule(out.Nodes, u)
			if msg != "" {
				problem(h.Pattern, "scp.yaml's modules: %s uses %s, %s", h.Pattern, u, msg)
				continue
			}
			to = append(to, p)
		}
		for _, i := range hit {
			n := out.Nodes[i]
			if h.Role != "" {
				n.Role = h.Role
			}
			n.Links = slices.Clone(n.Links)
			for _, p := range to {
				// A link a build file already shows is no declared one: declared is what no build file shows.
				if p != n.Path && !slices.ContainsFunc(n.Links, func(l Link) bool { return l.To == p }) {
					n.Links = append(n.Links, Link{To: p, Kind: LinkDeclared, Via: "scp.yaml"})
				}
			}
			out.Nodes[i] = n
		}
	}
	return out
}

// usedModule finds the module a used name means: its path, else the one module whose name or label it is.
func usedModule(nodes []Module, u string) (string, string) {
	var by []string
	for _, m := range nodes {
		if m.Kind != KindModule {
			continue
		}
		if m.Path == u {
			return m.Path, ""
		}
		if m.Name == u || m.Label == u {
			by = append(by, m.Path)
		}
	}
	switch len(by) {
	case 0:
		return "", "which names no module of this repository"
	case 1:
		return by[0], ""
	default:
		return "", fmt.Sprintf("which names %d modules; use its path", len(by))
	}
}

// roleIn is the role of the module a build file at dir with the name n makes in the repository e: the last role its scp.yaml declares
// for dir when dir is a module of its tree (as declared applies roles), else the one its path gives (roleOf).
func roleIn(e *snapshot.RepoEntry, dir, n string) string {
	hs, _ := hintsFacet.Get(e)
	role := ""
	if len(hs) > 0 {
		if ms, _ := modulesFacet.Get(e); slices.ContainsFunc(ms.Nodes, func(m Module) bool { return m.Path == dir && m.Kind == KindModule }) {
			for _, h := range hs {
				if h.Role != "" && globMatch(h.Pattern, dir) {
					role = h.Role
				}
			}
		}
	}
	if role != "" {
		return role
	}
	return roleOf(dir, n)
}

// aside reports whether a role sets a module aside from what the repository is made of (a sample, a test kit): every role but a
// bridge client's.
func aside(role string) bool { return role != "" && role != RoleBridgeClient }
