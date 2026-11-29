package modulepage

import (
	"context"
	"log/slog"
	"maps"
	"path"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/cantara/source-code-portal/internal/feature/docs"
	"github.com/cantara/source-code-portal/internal/feature/manifests"
	"github.com/cantara/source-code-portal/internal/lib/safehtml"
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

// Tree lists the directory a ref names ("HEAD" the root, "tree:<dir>/" another), every level when recursive.
func (f files) Tree(_ context.Context, _, _, ref string, recursive bool) ([]github.TreeEntry, error) {
	dir := strings.TrimPrefix(strings.TrimPrefix(ref, "HEAD"), "tree:")
	seen := map[string]bool{}
	var out []github.TreeEntry
	for _, p := range slices.Sorted(maps.Keys(f)) {
		rest, ok := strings.CutPrefix(p, dir)
		if !ok {
			continue
		}
		if sub, _, isDir := strings.Cut(rest, "/"); isDir && !recursive {
			if !seen[sub] {
				seen[sub] = true
				out = append(out, github.TreeEntry{Path: sub, Type: "tree", SHA: "tree:" + dir + sub + "/"})
			}
			continue
		}
		out = append(out, github.TreeEntry{Path: rest, Type: "blob", SHA: "blob:" + f[p], Size: int64(len(f[p]))})
	}
	return out, nil
}

func (files) Languages(context.Context, string, string) (map[string]int, error) { return nil, nil }

func (files) WebURL() string { return "https://github.com/" }

func (files) Blob(_ context.Context, _, _, sha string) ([]byte, error) {
	return []byte(strings.TrimPrefix(sha, "blob:")), nil
}

func TestGetModule(t *testing.T) {
	repo := files{
		"README.md":       "# Mono\n",
		"pom.xml":         "<project><groupId>g</groupId><artifactId>root</artifactId><packaging>pom</packaging><modules><module>a</module><module>agg</module></modules></project>",
		"a/pom.xml":       "<project><groupId>g</groupId><artifactId>a</artifactId></project>",
		"agg/pom.xml":     "<project><groupId>g</groupId><artifactId>agg</artifactId><packaging>pom</packaging><modules><module>b c</module><module>sub</module></modules></project>",
		"agg/b c/pom.xml": "<project><groupId>g</groupId><artifactId>bc</artifactId></project>",
		"agg/sub/pom.xml": "<project><groupId>g</groupId><artifactId>sub</artifactId><packaging>pom</packaging><modules><module>leaf</module></modules></project>",
		"agg/sub/leaf/pom.xml": "<project><groupId>g</groupId><artifactId>leaf</artifactId><dependencies><dependency><groupId>g</groupId>" +
			"<artifactId>bc</artifactId></dependency></dependencies></project>",
		"agg/sub/leaf/README.md": "# Leaf\n\nThe leaf.\n\n![diagram](img/d.png)\n",
		"agg/sub/leaf/img/d.png": "png",
	}
	spec := manifests.New(map[string]manifests.GitHub{"gh": repo}).Spec()
	res, err := spec.Run(t.Context(), sync.Job{Key: "manifests/acme/mono", Source: "gh", Repo: "acme/mono"})
	if err != nil {
		t.Fatal(err)
	}
	docSpec := docs.New(map[string]docs.GitHub{"gh": repo}, safehtml.New()).Spec()
	docRes, err := docSpec.Run(t.Context(), sync.Job{Key: "docs/acme/mono", Source: "gh", Repo: "acme/mono"})
	if err != nil {
		t.Fatal(err)
	}
	p := snapshot.NewPublisher(time.Hour, time.Hour, slog.New(slog.DiscardHandler), manifests.Graph())
	defer p.Close()
	p.Update(func(b *snapshot.Builder) {
		b.ReplaceSource("gh", []*snapshot.RepoEntry{{Repo: snapshot.Repo{ID: snapshot.RepoID{Source: "gh", GitHubID: 1}, Owner: "acme", Name: "mono"}}},
			map[snapshot.RepoKey]snapshot.RepoKey{"acme/old": "acme/mono"}, snapshot.SourceStatus{ID: "gh"})
		spec.Publish(b, store.Item{Repo: "acme/mono", State: res.State, Payload: res.Payload}, snapshot.Freshness{})
		docSpec.Publish(b, store.Item{Repo: "acme/mono", State: docRes.State, Payload: docRes.Payload}, snapshot.Freshness{})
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
	leaf, isOK := get("mono", "agg/sub/leaf").(oapi.GetModule200JSONResponse)
	switch {
	case !isOK:
		t.Fatalf("agg/sub/leaf is not found")
	case leaf.Body.Parent == nil || leaf.Body.Parent.Path != "agg/sub" || leaf.Body.Readme == nil:
		t.Errorf("agg/sub/leaf: %+v", leaf.Body)
	case !strings.Contains(leaf.Body.Readme.Html, "/images/acme/mono/") || !strings.Contains(leaf.Body.Readme.Html, "The leaf."):
		t.Errorf("the README's image is not resolved against its folder: %s", leaf.Body.Readme.Html)
	case len(leaf.Body.Dependencies) != 1 || leaf.Body.Dependencies[0].Module == nil || *leaf.Body.Dependencies[0].Module != "agg/b c":
		t.Errorf("the dependency on a module of the repository: %+v", leaf.Body.Dependencies)
	}
	if sub, ok := get("mono", "agg/sub").(oapi.GetModule404ApplicationProblemPlusJSONResponse); !ok {
		t.Errorf("a nested aggregator has a page: %+v", sub)
	}
	if bc := ok.Body; len(bc.UsedIn) != 1 || bc.UsedIn[0].Path != "agg/sub/leaf" || bc.Readme != nil {
		t.Errorf("agg/b c is used in %+v, README %v", bc.UsedIn, bc.Readme)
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
