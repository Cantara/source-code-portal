package main

import (
	"context"
	"encoding/json"
	"net/http"
	"path"
	"strings"
	"testing"

	"github.com/cantara/source-code-portal/internal/feature/packages"
	"github.com/cantara/source-code-portal/internal/platform/config"
	"github.com/cantara/source-code-portal/internal/platform/github"
	"github.com/cantara/source-code-portal/internal/platform/snapshot"
	"github.com/cantara/source-code-portal/internal/platform/sync"
)

// tree is a repository's files for the packages job, held in memory.
type tree map[string]string

func (t tree) Files(_ context.Context, _, _ string, keep func(string) bool) ([]github.TreeEntry, error) {
	var out []github.TreeEntry
	for p, c := range t {
		if d := path.Dir(p); d == "." || keep(d) {
			out = append(out, github.TreeEntry{Path: p, Type: "blob", SHA: "blob:" + c, Size: int64(len(c))})
		}
	}
	return out, nil
}

func (tree) Blob(_ context.Context, _, _, sha string) ([]byte, error) {
	return []byte(strings.TrimPrefix(sha, "blob:")), nil
}

func (tree) Tags(context.Context, string, string) ([]string, error) { return nil, nil }

// TestPubAndHex: pub.dev and Hex through the shared registry client against the in-memory registries: a package found with its
// release and time, one neither holds (404: no release, no problem), then, in a run of its own, one asked while the registry is rate
// limited (429: a problem, asked once). The two runs are apart because lookups run at once: a 429 first would pause the host before
// the found package is asked.
func TestPubAndHex(t *testing.T) {
	reg := newFakeRegistry(t)
	reg.set("pub.dev", "/api/packages/shop_core", `{"name":"shop_core","latest":{"version":"1.4.0","published":"2026-10-01T08:00:00.000Z"}}`)
	reg.set("hex.pm", "/api/packages/shop_web", `{"name":"shop_web","latest_stable_version":"0.9.1",
		"releases":[{"version":"1.0.0-rc.1","inserted_at":"2026-11-02T10:00:00Z"},{"version":"0.9.1","inserted_at":"2026-10-15T09:30:00Z"}]}`)
	reg.fail("hex.pm", "/api/packages/shop_jobs", http.StatusTooManyRequests)
	public := func(snapshot.RepoKey) (snapshot.Repo, bool) { return snapshot.Repo{Visibility: "public"}, true }
	run := func(repo tree) map[string]packages.Package {
		t.Helper()
		p := newPackages(config.Packages{Public: true}, map[string]packages.GitHub{"gh": repo}, deps{registries: reg}, public)
		res, err := p.Spec().Run(t.Context(), sync.Job{Key: packages.Kind + "/acme/shop", Source: "gh", Repo: "acme/shop"})
		if err != nil {
			t.Fatal(err)
		}
		var got struct {
			Packages []packages.Package `json:"packages"`
		}
		if err := json.Unmarshal(res.Payload, &got); err != nil {
			t.Fatal(err)
		}
		byName := map[string]packages.Package{}
		for _, pk := range got.Packages {
			byName[pk.Name] = pk
		}
		return byName
	}
	byName := run(tree{
		"packages/core/pubspec.yaml": "name: shop_core\nversion: 1.4.0\n",
		"packages/gone/pubspec.yaml": "name: shop_gone\n",
		"app/pubspec.yaml":           "name: shop_app\npublish_to: none\n",
		"apps/web/mix.exs":           "def project, do: [app: :shop_web, version: \"0.9.1\", package: package()]\n",
		"apps/internal/mix.exs":      "def project, do: [app: :internal]\n",
	})
	if len(byName) != 3 {
		t.Errorf("packages = %v, want shop_core, shop_gone, shop_web (publish_to: none and no package section left out)", byName)
	}
	if v := byName["shop_core"].Latest; v == nil || v.Version != "1.4.0" || v.Registry != "pub.dev" || v.URL != "https://pub.dev/packages/shop_core/versions/1.4.0" ||
		v.Published.Format("2006-01-02") != "2026-10-01" {
		t.Errorf("shop_core = %+v", v)
	}
	if pk := byName["shop_gone"]; pk.Latest != nil || pk.Problem != "" {
		t.Errorf("a package no registry holds = %+v", pk)
	}
	if v := byName["shop_web"].Latest; v == nil || v.Version != "0.9.1" || v.URL != "https://hex.pm/packages/shop_web/0.9.1" ||
		v.Published.Format("2006-01-02") != "2026-10-15" {
		t.Errorf("shop_web = %+v", v)
	}

	jobs := run(tree{"apps/jobs/mix.exs": "def project, do: [app: :jobs, package: [name: \"shop_jobs\", licenses: [\"MIT\"]]]\n"})
	if pk := jobs["shop_jobs"]; pk.Latest != nil || pk.Problem == "" {
		t.Errorf("a rate-limited lookup = %+v, want its problem", pk)
	}
	if n := reg.times("hex.pm", "/api/packages/shop_jobs"); n != 1 {
		t.Errorf("the rate-limited package was asked %d times, want once", n)
	}
}
