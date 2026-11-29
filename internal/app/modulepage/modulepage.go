// Package modulepage answers for one module of a repository: the module and its dependencies (manifests) joined with what it
// publishes (packages) and its README (docs).
package modulepage

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/cantara/source-code-portal/internal/feature/docs"
	"github.com/cantara/source-code-portal/internal/feature/manifests"
	"github.com/cantara/source-code-portal/internal/feature/packages"
	"github.com/cantara/source-code-portal/internal/platform/httpapi/oapi"
	"github.com/cantara/source-code-portal/internal/platform/snapshot"
)

// API serves GET /api/v1/repos/{owner}/{name}/modules/{modulePath} from the viewer's view.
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
