package fleethealth

import (
	"github.com/cantara/source-code-portal/internal/feature/manifests"
	"github.com/cantara/source-code-portal/internal/platform/httpapi/oapi"
	"github.com/cantara/source-code-portal/internal/platform/snapshot"
)

// sharedBy is the share of a group's members a value must have to be said once for the group instead of on every repository.
const sharedBy = 0.8

// DashboardSummary says once per group what most of its members share: the licence and the language (from the catalogue and the
// manifests), and how many members have a release.
func DashboardSummary(s *snapshot.Snapshot, out *oapi.Dashboard) {
	for i := range out.Groups {
		g := &out.Groups[i]
		licences, languages := map[string]int{}, map[string]int{}
		n := 0
		for _, m := range g.Members {
			e := s.Repos[snapshot.RepoKey(m.Address)]
			if e == nil {
				continue
			}
			n++
			licences[e.Repo.License]++
			var r oapi.Repo
			manifests.Repo(s, e, &r)
			// The language most members share: any of a member's languages counts once for it.
			seen := map[string]bool{r.Language: true}
			if r.Languages != nil {
				for _, l := range *r.Languages {
					seen[l.Name] = true
				}
			}
			for l := range seen {
				languages[l]++
			}
			if _, _, ok := released(e); ok {
				g.Summary.Released++
			}
		}
		g.Summary.License, g.Summary.Language = shared(licences, n), shared(languages, n)
	}
}

// shared is the non-empty value at least sharedBy of n have, the one most have (then the first by name) when several do; nil when
// there is none.
func shared(counts map[string]int, n int) *string {
	var best string
	for v, c := range counts {
		if v != "" && float64(c) >= sharedBy*float64(n) && (best == "" || c > counts[best] || c == counts[best] && v < best) {
			best = v
		}
	}
	if best == "" {
		return nil
	}
	return &best
}
