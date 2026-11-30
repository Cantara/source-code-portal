// Package modulepage answers for the modules of repositories: one module and its dependencies (manifests) joined with what it
// publishes (packages) and its README (docs), and a group's modules as cards with their repository's activity (commits).
package modulepage

import (
	"cmp"
	"context"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/cantara/source-code-portal/internal/feature/commits"
	"github.com/cantara/source-code-portal/internal/feature/docs"
	"github.com/cantara/source-code-portal/internal/feature/manifests"
	"github.com/cantara/source-code-portal/internal/feature/packages"
	"github.com/cantara/source-code-portal/internal/platform/httpapi/oapi"
	"github.com/cantara/source-code-portal/internal/platform/snapshot"
)

// API serves GET /api/v1/repos/{owner}/{name}/modules/{modulePath} and GET /api/v1/groups/{group}/modules from the viewer's view.
type API struct {
	Current func(context.Context) *snapshot.Snapshot
}

func (a API) GetModule(ctx context.Context, req oapi.GetModuleRequestObject) (oapi.GetModuleResponseObject, error) {
	s := a.Current(ctx)
	notFound := func(detail string) oapi.GetModuleResponseObject {
		return oapi.GetModule404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: oapi.NotFoundApplicationProblemPlusJSONResponse(
			oapi.NewProblem(http.StatusNotFound, "not-found", "Not Found", detail))}
	}
	e, moved := s.Repo(snapshot.KeyOf(req.Owner, req.Name))
	switch {
	case e == nil:
		return notFound("no such repository"), nil
	case moved:
		return oapi.GetModule308Response{Headers: oapi.MovedResponseHeaders{
			Location: "/api/v1/repos/" + string(e.Repo.Key()) + "/modules/" + url.PathEscape(req.ModulePath)}}, nil
	}
	d, ok := manifests.ModuleView(s, e, req.ModulePath, time.Now())
	if !ok {
		return notFound("no such module"), nil
	}
	d.Package = packages.InDir(e, req.ModulePath)
	if doc, ok := docs.ModuleReadme(e)(req.ModulePath); ok {
		_, fresh := docs.Of(e)
		r := docs.ToAPI(e, doc, fresh, time.Now())
		d.Readme = &r
	}
	return oapi.GetModule200JSONResponse{Body: d}, nil
}

// GetGroupModules answers the modules of the group's members of several modules as cards. Nothing is read from GitHub: the cards are
// the tree the manifests job built, the packages the packages job found and the repository's commits.
func (a API) GetGroupModules(ctx context.Context, req oapi.GetGroupModulesRequestObject) (oapi.GetGroupModulesResponseObject, error) {
	s := a.Current(ctx)
	g, ok := s.Group(req.Group)
	if !ok {
		return oapi.GetGroupModules404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: oapi.NotFoundApplicationProblemPlusJSONResponse(
			oapi.NewProblem(http.StatusNotFound, "not-found", "Not Found", "no such group"))}, nil
	}
	w := commits.WorkOf(oapi.WorkOrDefault(req.Params.Work, oapi.Work{oapi.WorkKindHand, oapi.WorkKindAi, oapi.WorkKindAutomation}), commits.WorkEvery)
	now := time.Now()
	out := oapi.ModuleCards{Group: g.ID, Repos: []oapi.ModuleCardRepo{}}
	for _, k := range g.Members {
		e := s.Repos[k]
		if e == nil {
			continue
		}
		cards := manifests.Cards(e)
		if len(cards) == 0 {
			continue
		}
		for i := range cards {
			cards[i].Package = packages.InDir(e, cards[i].Module.Path)
		}
		_, fresh := commits.Of(e)
		out.Repos = append(out.Repos, oapi.ModuleCardRepo{Address: string(k), Owner: e.Repo.Owner, Name: e.Repo.Name,
			Activity: commits.RepoActivity(s, k, w), Freshness: oapi.FreshnessOf(fresh, now), Modules: cards})
	}
	slices.SortStableFunc(out.Repos, func(x, y oapi.ModuleCardRepo) int {
		return cmp.Or(cmp.Compare(len(y.Modules), len(x.Modules)), strings.Compare(x.Address, y.Address))
	})
	return oapi.GetGroupModules200JSONResponse{Body: out}, nil
}
