package searchfeed

import (
	"context"
	"encoding/json"
	"log/slog"
	"path"
	"strings"
	"testing"
	"time"

	"go.uber.org/goleak"

	"github.com/cantara/source-code-portal/internal/feature/manifests"
	"github.com/cantara/source-code-portal/internal/feature/releases"
	"github.com/cantara/source-code-portal/internal/feature/search"
	"github.com/cantara/source-code-portal/internal/platform/github"
	"github.com/cantara/source-code-portal/internal/platform/snapshot"
	"github.com/cantara/source-code-portal/internal/platform/store"
	"github.com/cantara/source-code-portal/internal/platform/sync"
)

func TestMain(m *testing.M) { goleak.VerifyTestMain(m) }

// TestSearchReadsReleases: each release held is a document of the kind release that opens the repository's releases.
func TestSearchReadsReleases(t *testing.T) {
	p := snapshot.NewPublisher(time.Hour, time.Hour, slog.New(slog.DiscardHandler))
	now := time.Now().UTC()
	spec := releases.New(nil).Spec()
	p.Update(func(b *snapshot.Builder) {
		b.ReplaceSource("gh", []*snapshot.RepoEntry{{Repo: snapshot.Repo{ID: snapshot.RepoID{Source: "gh", GitHubID: 1}, Owner: "acme", Name: "core", Visibility: "public"}}}, nil,
			snapshot.SourceStatus{ID: "gh"})
		payload, _ := json.Marshal(releases.Set{Releases: []releases.Release{
			{Tag: "v2.0.0", Name: "Two", Summary: "Single sign-on", Published: now, Author: "ann"},
			{Tag: "v1.0.0", Published: now.AddDate(0, 0, -30)},
		}})
		spec.Publish(b, store.Item{Repo: "acme/core", State: snapshot.StateOK, Payload: payload}, snapshot.Freshness{State: snapshot.StateOK})
	})
	p.Flush()
	var got []search.Document
	for _, d := range Read(p.Current().Repos["acme/core"]).Documents {
		if d.Kind == search.KindRelease {
			got = append(got, d)
		}
	}
	if len(got) != 2 || got[0].Title != "v2.0.0 Two" || got[1].Title != "v1.0.0" || got[0].URL != "/releases?repo=acme%2Fcore&variant=all" ||
		got[0].Fields[search.FieldText] != "Single sign-on" || got[0].Fields[search.FieldAuthor] != "ann" {
		t.Errorf("release documents = %+v", got)
	}
}

// langs is a repository whose only Swift is what GitHub counts: an Xcode project read by its presence and 40% of the bytes.
type langs map[string]string

func (f langs) FilesWhere(_ context.Context, _, _ string, keep, file func(string) bool) ([]github.TreeEntry, error) {
	var out []github.TreeEntry
	for p, c := range f {
		if dir := path.Dir(p); (dir == "." || keep(dir)) && file(p) {
			out = append(out, github.TreeEntry{Path: p, Type: "blob", SHA: "blob:" + c, Size: int64(len(c))})
		}
	}
	return out, nil
}

func (langs) Blob(_ context.Context, _, _, sha string) ([]byte, error) {
	return []byte(strings.TrimPrefix(sha, "blob:")), nil
}

func (langs) Languages(context.Context, string, string) (map[string]int, error) {
	return map[string]int{"Rust": 5500, "Swift": 4010, "Shell": 490}, nil
}

// TestLanguageFilter: lang: finds a repository by any of its languages, GitHub's share counted; Shell, under 5%, finds nothing.
func TestLanguageFilter(t *testing.T) {
	spec := manifests.New(map[string]manifests.GitHub{"gh": langs{"Cargo.toml": "[package]\nname = \"core\"\n"}}).Spec()
	res, err := spec.Run(t.Context(), sync.Job{Key: "manifests/acme/core", Source: "gh", Repo: "acme/core"})
	if err != nil {
		t.Fatal(err)
	}
	p := snapshot.NewPublisher(time.Hour, time.Hour, slog.New(slog.DiscardHandler), search.Indexer(Options()))
	defer p.Close()
	p.Update(func(b *snapshot.Builder) {
		b.ReplaceSource("gh", []*snapshot.RepoEntry{{Repo: snapshot.Repo{ID: snapshot.RepoID{Source: "gh", GitHubID: 1}, Owner: "acme", Name: "core", Visibility: "public"}}}, nil,
			snapshot.SourceStatus{ID: "gh"})
		spec.Publish(b, store.Item{Repo: "acme/core", State: res.State, Payload: res.Payload}, snapshot.Freshness{State: snapshot.StateOK})
	})
	p.Flush()
	for q, want := range map[string]int{"lang:swift": 1, "lang:rust": 1, "lang:shell": 0} {
		parsed, err := search.Parse(q)
		if err != nil {
			t.Fatal(err)
		}
		repo := search.KindRepo
		if r := search.Of(p.Current()).Search(t.Context(), parsed, &repo, 0, 10); r.Total != want {
			t.Errorf("%s finds %d repositories, want %d", q, r.Total, want)
		}
	}
}
