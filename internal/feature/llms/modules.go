package llms

import (
	"bytes"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/cantara/source-code-portal/internal/platform/snapshot"
)

// Module is one node of a repository's tree of modules as the surface says it (Options.Modules).
type Module struct {
	Path, Name, Label, Kind, Role, Language, BuildTool, Version, Parent string
	Members                                                             []string
	Links                                                               []ModuleLink // to other modules of the repository
	Contracts                                                           []string     // the API contracts it holds
}

// ModuleLink is a module's link to another module of the same repository (kind build, bridge or contract), or for a pair to the
// directory joined into it.
type ModuleLink struct{ To, Kind, Via string }

// modules are the nodes of e's tree, depth first; nil when the repository has fewer than two or Options.Modules is unset.
func (l *LLMs) modules(e *snapshot.RepoEntry) []Module {
	if l.opts.Modules == nil {
		return nil
	}
	if ms := l.opts.Modules(e); len(ms) >= 2 {
		return ms
	}
	return nil
}

// paged reports whether a node has a page of its own: a module or a BOM below the root.
func paged(m Module) bool { return m.Path != "" && m.Kind != "aggregator" }

// depth is how many parents a node has in its tree.
func depth(ms []Module, m Module) int {
	d := 0
	for p := m.Parent; p != "" && d < 64; d++ {
		i := slices.IndexFunc(ms, func(o Module) bool { return o.Path == p })
		if i < 0 {
			break
		}
		p = ms[i].Parent
	}
	return d
}

// moduleLines are the tree of e's modules as a nested list, each module linked to its page (with suffix, ".md" for the Markdown
// answer); indent is put before every line.
func (l *LLMs) moduleLines(e *snapshot.RepoEntry, ms []Module, indent, suffix string) string {
	var b strings.Builder
	for _, m := range ms {
		pad := indent + strings.Repeat("  ", depth(ms, m))
		label := line(cmpOr(m.Label, m.Path, e.Repo.Name), maxDescription)
		if paged(m) {
			fmt.Fprintf(&b, "%s- [%s](%s)", pad, label, l.url(snapshot.ModulePage(e.Repo.Key(), m.Path)+suffix))
		} else {
			fmt.Fprintf(&b, "%s- %s", pad, label)
		}
		var facts []string
		if m.Path != "" {
			facts = append(facts, "`"+line(m.Path, maxDescription)+"`")
		}
		for _, f := range []string{m.Language, m.BuildTool, roleWord(m)} {
			if f != "" {
				facts = append(facts, line(f, maxDescription))
			}
		}
		if len(facts) > 0 {
			b.WriteString(": " + strings.Join(facts, ", "))
		}
		b.WriteString("\n")
	}
	return b.String()
}

// roleWord says a node's kind or role in words; empty for a plain module.
func roleWord(m Module) string {
	switch m.Kind {
	case "aggregator":
		return "aggregator"
	case "bom":
		return "BOM"
	}
	return map[string]string{"samples": "sample", "deploy": "deployment", "docs": "documentation", "test": "test kit", "bench": "benchmark",
		"tools": "tool", "bridge-client": "bridge client"}[m.Role]
}

// modulesSection is the repository page's section on its modules; empty when it has fewer than two.
func (l *LLMs) modulesSection(e *snapshot.RepoEntry) string {
	ms := l.modules(e)
	if ms == nil {
		return ""
	}
	return "\n## Modules\n\nRead by the portal from the repository's build files.\n\n" + l.moduleLines(e, ms, "", "")
}

// Module serves the negotiated page of one module: its build file's facts, its parent, members and links, and its README.
func (l *LLMs) Module() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		e, ok := l.repo(w, r)
		if !ok {
			return
		}
		ms := l.modules(e)
		want := strings.TrimSuffix(r.PathValue("path"), ".md")
		i := slices.IndexFunc(ms, func(m Module) bool { return m.Path == want && paged(m) })
		if i < 0 {
			notFound(w)
			return
		}
		m := ms[i]
		label := func(p string) string {
			if j := slices.IndexFunc(ms, func(o Module) bool { return o.Path == p }); j >= 0 && ms[j].Label != "" {
				return ms[j].Label
			}
			return p
		}
		var b bytes.Buffer
		fmt.Fprintf(&b, "---\nscp:\n  repo: %s\n  module: %s\n---\n\n# %s\n\n%s\n\n", quote(string(e.Repo.Key())), quote(m.Path),
			line(cmpOr(m.Label, m.Path), maxDescription), untrustedNote)
		facts := [][2]string{{"Repository", fmt.Sprintf("[%s](%s)", line(e.Repo.Owner+"/"+e.Repo.Name, maxDescription), l.url(snapshot.RepoPage(e.Repo.Key())))},
			{"Path", "`" + line(m.Path, maxDescription) + "`"}, {"Name", line(m.Name, maxDescription)}, {"Version", line(m.Version, maxDescription)},
			{"Language", line(m.Language, maxDescription)}, {"Build tool", line(m.BuildTool, maxDescription)}, {"Kind", roleWord(m)},
			{"API", line(strings.Join(m.Contracts, ", "), maxDescription)}}
		for _, k := range m.Links { // a pair's half: the directory joined into this module
			if k.Kind == "bridge" && strings.HasPrefix(k.To, m.Path+"/") {
				facts = append(facts, [2]string{"Joined with", "`" + line(strings.TrimPrefix(k.To, m.Path+"/"), maxDescription) + "` (" +
					line(k.Via, maxDescription) + ")"})
			}
		}
		if m.Parent != "" {
			facts = append(facts, [2]string{"Part of", fmt.Sprintf("[%s](%s)", line(label(m.Parent), maxDescription),
				l.url(snapshot.ModulePage(e.Repo.Key(), m.Parent)))})
		}
		for _, f := range facts {
			if f[1] != "" {
				fmt.Fprintf(&b, "- %s: %s\n", f[0], f[1])
			}
		}
		refs := func(title string, paths []string, via func(int) string) {
			if len(paths) == 0 {
				return
			}
			fmt.Fprintf(&b, "\n## %s\n\n", title)
			for n, p := range paths {
				fmt.Fprintf(&b, "- [%s](%s)%s\n", line(label(p), maxDescription), l.url(snapshot.ModulePage(e.Repo.Key(), p)), via(n))
			}
		}
		refs("Members", m.Members, func(int) string { return "" })
		var uses, via []string
		for _, k := range m.Links {
			if slices.ContainsFunc(ms, func(o Module) bool { return o.Path == k.To && paged(o) }) {
				uses, via = append(uses, k.To), append(via, k.Via)
			}
		}
		refs("Uses", uses, func(n int) string { return ": " + line(via[n], maxDescription) })
		var usedBy []string
		for _, o := range ms {
			if slices.ContainsFunc(o.Links, func(k ModuleLink) bool { return k.To == m.Path }) {
				usedBy = append(usedBy, o.Path)
			}
		}
		refs("Used by", usedBy, func(int) string { return "" })
		docs, _ := l.opts.Docs(e)
		if j := slices.IndexFunc(docs, func(d Doc) bool { return d.Module && d.Path == m.Path+"/README.md" }); j >= 0 {
			b.WriteString("\n## README\n\n" + body(docs[j].Source))
		}
		serve(w, r, "text/markdown; charset=utf-8", b.Bytes())
	})
}

func cmpOr(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
