package modulepage

import (
	"context"
	"log/slog"
	"path"
	"strings"
	"testing"
	"time"

	"github.com/cantara/source-code-portal/internal/feature/manifests"
	"github.com/cantara/source-code-portal/internal/platform/github"
	"github.com/cantara/source-code-portal/internal/platform/httpapi/oapi"
	"github.com/cantara/source-code-portal/internal/platform/snapshot"
	"github.com/cantara/source-code-portal/internal/platform/store"
	"github.com/cantara/source-code-portal/internal/platform/sync"
)

// files is a repository in memory: blob SHA = the content, prefixed.
type files map[string]string

func (f files) FilesWhere(_ context.Context, _, _ string, keep, file func(string) bool) ([]github.TreeEntry, error) {
	var out []github.TreeEntry
	for p, c := range f {
		if dir := path.Dir(p); (dir == "." || keep(dir)) && file(p) {
			out = append(out, github.TreeEntry{Path: p, Type: "blob", SHA: "blob:" + c, Size: int64(len(c))})
		}
	}
	return out, nil
}

func (files) Blob(_ context.Context, _, _, sha string) ([]byte, error) {
	return []byte(strings.TrimPrefix(sha, "blob:")), nil
}

func TestGetModule(t *testing.T) {
	spec := manifests.New(map[string]manifests.GitHub{"gh": files{
		"pom.xml":         "<project><groupId>g</groupId><artifactId>root</artifactId><packaging>pom</packaging><modules><module>a</module><module>agg</module></modules></project>",
		"a/pom.xml":       "<project><groupId>g</groupId><artifactId>a</artifactId></project>",
		"agg/pom.xml":     "<project><groupId>g</groupId><artifactId>agg</artifactId><packaging>pom</packaging><modules><module>b c</module></modules></project>",
		"agg/b c/pom.xml": "<project><groupId>g</groupId><artifactId>bc</artifactId></project>",
	}}).Spec()
	res, err := spec.Run(t.Context(), sync.Job{Key: "manifests/acme/mono", Source: "gh", Repo: "acme/mono"})
	if err != nil {
		t.Fatal(err)
	}
	p := snapshot.NewPublisher(time.Hour, time.Hour, slog.New(slog.DiscardHandler), manifests.Graph())
	defer p.Close()
	p.Update(func(b *snapshot.Builder) {
		b.ReplaceSource("gh", []*snapshot.RepoEntry{{Repo: snapshot.Repo{ID: snapshot.RepoID{Source: "gh", GitHubID: 1}, Owner: "acme", Name: "mono"}}},
			map[snapshot.RepoKey]snapshot.RepoKey{"acme/old": "acme/mono"}, snapshot.SourceStatus{ID: "gh"})
		spec.Publish(b, store.Item{Repo: "acme/mono", State: res.State, Payload: res.Payload}, snapshot.Freshness{})
	})
	p.Flush()
	a := API{Current: func(context.Context) *snapshot.Snapshot { return p.Current() }}
	get := func(name, module string) oapi.GetModuleResponseObject {
		t.Helper()
		r, err := a.GetModule(t.Context(), oapi.GetModuleRequestObject{Owner: "acme", Name: name, ModulePath: module})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	ok, isOK := get("mono", "agg/b c").(oapi.GetModule200JSONResponse)
	if !isOK || ok.Body.Module.Label != "bc" || ok.Body.Parent == nil || ok.Body.Parent.Path != "agg" || ok.Body.Package != nil {
		t.Errorf("agg/b c: %+v", ok.Body)
	}
	for _, module := range []string{"agg", "", "nope"} {
		if _, is := get("mono", module).(oapi.GetModule404ApplicationProblemPlusJSONResponse); !is {
			t.Errorf("%q is not a 404", module)
		}
	}
	if _, is := get("none", "a").(oapi.GetModule404ApplicationProblemPlusJSONResponse); !is {
		t.Error("an unknown repository is not a 404")
	}
	if moved, is := get("old", "agg/b c").(oapi.GetModule308Response); !is || moved.Headers.Location != "/api/v1/repos/acme/mono/modules/agg%2Fb%20c" {
		t.Errorf("a renamed repository: %+v", moved)
	}
}
