package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	gosync "sync"
	"testing"
	"testing/synctest"
	"time"

	gogh "github.com/google/go-github/v93/github"

	"github.com/cantara/source-code-portal/internal/feature/commits"
	"github.com/cantara/source-code-portal/internal/feature/docs"
	"github.com/cantara/source-code-portal/internal/feature/manifests"
	"github.com/cantara/source-code-portal/internal/platform/config"
	"github.com/cantara/source-code-portal/internal/platform/github/githubtest"
	"github.com/cantara/source-code-portal/internal/platform/snapshot"
)

const loadRepos = 1000

// inMemory calls the fake GitHub's handler directly, so a synctest bubble can run the whole engine on fake time.
type inMemory struct{ h http.Handler }

func (m inMemory) RoundTrip(req *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	m.h.ServeHTTP(rec, req)
	resp := rec.Result()
	resp.Request = req
	return resp, nil
}

// TestLoad1000 is the M4 load check: a cold start of 1,000 repositories completes within the GitHub budget without hitting the rate
// limit, a warm start serves them at once, and every page of the API answers quickly under concurrent load.
// loadMonorepo is the repository of the load check that holds 300 modules.
const loadMonorepo = 500

// loadHints is the most modules: an scp.yaml may hold: 50 entries, each of a module that uses 20 others by name.
func loadHints() string {
	var b strings.Builder
	b.WriteString("modules:\n")
	for k := range 50 {
		fmt.Fprintf(&b, "  crates/c%03d:\n    uses: [", k)
		for u := range 20 {
			if u > 0 {
				b.WriteString(", ")
			}
			fmt.Fprintf(&b, "c%03d", 100+u)
		}
		b.WriteString("]\n")
	}
	return b.String()
}

// declaredCount is how many links the modules declare.
func declaredCount(ms manifests.Modules) int {
	n := 0
	for _, m := range ms.Nodes {
		for _, l := range m.Links {
			if l.Kind == manifests.LinkDeclared {
				n++
			}
		}
	}
	return n
}

func TestLoad1000(t *testing.T) {
	if race {
		t.Skip("the load check measures time: it runs without the race detector (make measure)")
	}
	gh := githubtest.New(t)
	gh.AddToken("ghp_load")
	commit := func(i, n int) githubtest.Commit {
		return githubtest.Commit{SHA: fmt.Sprintf("%040x", i*10+n), Message: fmt.Sprintf("change %d", n), AuthorName: "Ann", AuthorLogin: "ann",
			Date: time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC).Add(time.Duration(i*10+n) * time.Minute)}
	}
	for i := range loadRepos {
		name := fmt.Sprintf("g%d-svc-%03d", i%10, i)
		id := gh.AddRepo("acme", gogh.Repository{Name: new(name), Visibility: new("public"), Description: new("Service " + name)})
		gh.SetCommits(id, commit(i, 3), commit(i, 2), commit(i, 1))
		if i%100 == 0 { // a long history: 600 commits, of which the newest 500 are kept
			long := make([]githubtest.Commit, 600)
			for n := range long {
				long[n] = githubtest.Commit{SHA: fmt.Sprintf("%040x", 1<<40+i*1000+600-n), Message: fmt.Sprint("change ", 600-n),
					AuthorName: "Ann", Date: time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC).Add(time.Duration(600-n) * time.Minute)}
			}
			gh.SetCommits(id, long...)
		}
		gh.SetFile(id, "README.md", "# "+name+"\n\nWhat "+name+" does.\n\n## Use\n\nRun it.\n")
		if i%2 == 0 {
			gh.SetRelease(id, "v1.0."+fmt.Sprint(i), "Release", time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC))
		}
		if i == loadMonorepo { // a monorepo of 300 modules, more than one run of its manifests job reads
			gh.SetFile(id, "Cargo.toml", "[workspace]\nmembers = [\"crates/*\"]\n")
			for c := range 300 {
				gh.SetFile(id, fmt.Sprintf("crates/c%03d/Cargo.toml", c), fmt.Sprintf("[package]\nname = \"c%03d\"\n[dependencies]\nc000 = { path = \"../c000\" }\n", c))
			}
		}
		if i%10 == 0 {
			gh.SetFile(id, "docs/guide.md", "# Guide\n\nSteps.\n")
			descriptor := "schema: 1\nlifecycle: production\n"
			if i == loadMonorepo { // the most scp.yaml may declare: 50 entries of 20 used modules each over 300 modules (MR8b)
				descriptor += loadHints()
			}
			gh.SetFile(id, ".github/scp.yaml", descriptor)
		}
	}
	dir := t.TempDir()
	token := filepath.Join(dir, "token")
	if err := os.WriteFile(token, []byte("ghp_load"), 0o600); err != nil {
		t.Fatal(err)
	}
	var groups strings.Builder
	for g := range 10 {
		fmt.Fprintf(&groups, "    - {id: g%d, name: Group %d, default_repo: g%d-svc-%03d, match: [{prefix: g%d-}]}\n", g, g, g, g, g)
	}
	path := filepath.Join(dir, "scp.yaml")
	body := "store: {path: " + filepath.Join(dir, "scp.db") + "}\nsync: {concurrency: 8}\ngithub:\n  sources:\n    - {id: gh, base_url: \"" +
		gh.BaseURL() + "\", orgs: [acme], token_file: " + token + "}\ncatalog:\n  groups:\n" + groups.String() +
		"    - {id: all, name: All, default_repo: g0-svc-000, match: [{catch_all: true}]}\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, _, err := config.Load(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Server.PublicAddr, cfg.Server.AdminAddr = "127.0.0.1:0", "127.0.0.1:0"
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	// Cold start on fake time.
	synctest.Test(t, func(t *testing.T) {
		srv, err := newServer(t.Context(), cfg, deps{github: inMemory{gh.Config.Handler}, registries: newFakeRegistry(t)}, log)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan error, 1)
		go func() { done <- srv.engine.Run(ctx) }()
		start := time.Now()
		for !complete(srv.pub.Current()) {
			if time.Since(start) > 4*time.Hour {
				t.Fatalf("cold start incomplete after %v", time.Since(start))
			}
			time.Sleep(30 * time.Second)
		}
		took := time.Since(start)
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
		srv.pub.Close()
		_ = srv.publicLn.Close()
		_ = srv.adminLn.Close()
		if err := srv.store.Close(); err != nil {
			t.Error(err)
		}
		ledger := gh.Ledger()
		limited := slices.IndexFunc(ledger, func(l string) bool { return strings.HasSuffix(l, " 403") || strings.HasSuffix(l, " 429") })
		// GraphQL has a rate limit of its own (design/diffstat.md): its calls are counted apart from the REST ones.
		graphQL := len(slices.DeleteFunc(slices.Clone(ledger), func(l string) bool { return !strings.HasPrefix(l, "POST /graphql ") }))
		charged := len(slices.DeleteFunc(slices.Clone(ledger), func(l string) bool {
			return strings.HasSuffix(l, " 304") || strings.HasPrefix(l, "POST /graphql ")
		}))
		t.Logf("cold start: %v of GitHub time, %d calls (%d REST charged, %d GraphQL)", took, len(ledger), charged, graphQL)
		if graphQL > 3*loadRepos {
			t.Errorf("cold start asked %d stats queries, want at most %d (three per repository)", graphQL, 3*loadRepos)
		}
		if limited >= 0 {
			t.Errorf("the rate limit was hit: %s", ledger[limited])
		}
		// Per repository: the listing share, commits, branches, tags, README, descriptor, the open pull requests and issues, the manifests'
		// tree, its languages (P-134), the release listing and the long histories' pages. Jobs due together run in the order of their
		// keys, so the release listing (kind "releases") is among the last to be first read and a complete cold start has read the pull
		// requests and issues too.
		if charged > 11*loadRepos {
			t.Errorf("cold start was charged %d calls, want at most %d", charged, 11*loadRepos)
		}
	})

	// Warm start on real time, then concurrent load on the public handler.
	srv, err := newServer(t.Context(), cfg, testDeps(t), log)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- srv.run(ctx) }()
	defer func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}()
	warm := time.Now()
	for !loaded(srv.pub.Current()) {
		if time.Since(warm) > 10*time.Second {
			t.Fatal("the warm start did not serve the stored catalogue")
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Logf("warm start: %v", time.Since(warm))
	restrictLoad(t, srv.pub.Current, log)
	pages := []string{"/api/v1/dashboard", "/api/v1/groups", "/api/v1/groups/g3", "/api/v1/repos", "/api/v1/repos?group=g5",
		"/api/v1/repos/acme/g3-svc-003", "/api/v1/repos/acme/g3-svc-003/docs", "/api/v1/commits?limit=200",
		"/api/v1/commits?group=g7&limit=50", "/api/v1/repos/acme/g0-svc-100/history", "/api/v1/repos/acme/g0-svc-100/history?q=change+4", "/api/v1/repos/acme/g0-svc-100/history?page=4&limit=25",
		"/api/v1/snapshot", "/badges/repos/acme/g4-svc-004/last-commit.svg",
		"/badges/groups/all/repos.svg", "/llms.txt", "/llms-full.txt", "/repos/acme/g0-svc-010/readme.md",
		"/api/v1/repos/acme/g0-svc-500", "/api/v1/repos/acme/g0-svc-500/manifests", "/api/v1/repos/acme/g0-svc-500/modules/crates%2Fc000"}
	var mu gosync.Mutex
	took := map[string][]time.Duration{}
	var wg gosync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 25 {
				for _, p := range pages {
					req := httptest.NewRequest(http.MethodGet, p, nil)
					req.Header.Set("Accept-Encoding", "gzip")
					rec := httptest.NewRecorder()
					t0 := time.Now()
					srv.public.Handler.ServeHTTP(rec, req)
					d := time.Since(t0)
					if rec.Code != http.StatusOK || rec.Header().Get("X-Content-Type-Options") != "nosniff" ||
						!strings.Contains(rec.Header().Get("Content-Security-Policy"), "default-src 'none'") {
						t.Errorf("%s: %d %v", p, rec.Code, rec.Header())
						return
					}
					mu.Lock()
					took[p] = append(took[p], d)
					mu.Unlock()
				}
			}
		})
	}
	wg.Wait()
	for _, p := range pages {
		ds := took[p]
		slices.Sort(ds)
		p99 := ds[len(ds)*99/100]
		bound := 100 * time.Millisecond * slack()
		if strings.Contains(p, "/history") {
			bound = 50 * time.Millisecond * slack()
		}
		if p99 > bound {
			t.Errorf("%s: p99 %v over %v", p, p99, bound)
		}
	}
}

// restrictLoad is the enterprise mode's share of the load check (EN7): 200 people of 20 distinct access sets of half the fleet each read
// their views of one snapshot. A set's view is built once per snapshot, whoever of its people asks first, within a bound; the others'
// requests take the kept view.
func restrictLoad(t *testing.T, current func() *snapshot.Snapshot, log *slog.Logger) {
	t.Helper()
	s := current()
	keys := slices.Sorted(maps.Keys(s.Repos))
	sets := make([]map[snapshot.RepoID]bool, 20)
	for n := range sets {
		sets[n] = map[snapshot.RepoID]bool{}
		for i, k := range keys {
			if (i+n)%2 == 0 || i%20 == n { // half the fleet, and one repository in twenty that only this set reads
				sets[n][s.Repos[k].Repo.ID] = true
			}
		}
	}
	type personKey struct{}
	pv := newPeopleViews(current, func(ctx context.Context) (string, map[snapshot.RepoID]bool) {
		n := ctx.Value(personKey{}).(int) % len(sets)
		return fmt.Sprint(n), sets[n]
	}, log)
	var builds, reads []time.Duration
	for person := range 200 {
		ctx := context.WithValue(t.Context(), personKey{}, person)
		t0 := time.Now()
		v := pv.of(ctx, false)
		d := time.Since(t0)
		if person < len(sets) {
			builds = append(builds, d)
		} else {
			reads = append(reads, d)
		}
		if want := person % len(sets); len(v.Repos) == 0 || len(v.Repos) > len(sets[want]) {
			t.Fatalf("person %d reads %d repositories of a set of %d", person, len(v.Repos), len(sets[want]))
		}
	}
	slices.Sort(builds)
	slices.Sort(reads)
	t.Logf("restricted views: a set's first view %v (slowest %v), a kept one %v (p99)", builds[len(builds)/2], builds[len(builds)-1], reads[len(reads)*99/100])
	if worst, bound := builds[len(builds)-1], 100*time.Millisecond*slack(); worst > bound {
		t.Errorf("a set's view took %v to build, over %v", worst, bound)
	}
	if p99, bound := reads[len(reads)*99/100], time.Millisecond*slack(); p99 > bound {
		t.Errorf("a kept view took %v (p99), over %v", p99, bound)
	}

	// The same people at once on a fresh cache: the sets' views are built side by side, each once, its people sharing it.
	pv = newPeopleViews(current, pv.allowed, log)
	views := make([]*snapshot.Snapshot, 200)
	var wg gosync.WaitGroup
	t0 := time.Now()
	for person := range views {
		wg.Go(func() { views[person] = pv.of(context.WithValue(t.Context(), personKey{}, person), false) })
	}
	wg.Wait()
	all := time.Since(t0)
	t.Logf("restricted views at once: 200 people of %d sets in %v", len(sets), all)
	for person, v := range views {
		if v != views[person%len(sets)] {
			t.Fatalf("person %d's view was built again for their set", person)
		}
	}
	if bound := time.Duration(len(sets)) * 100 * time.Millisecond * slack(); all > bound {
		t.Errorf("200 people at once took %v, over %v", all, bound)
	}
}

// complete reports whether every repository is catalogued with fresh commits, documents, descriptor and release.
func complete(s *snapshot.Snapshot) bool {
	if len(s.Repos) != loadRepos {
		return false
	}
	now := time.Now()
	for _, e := range s.Repos {
		fresh := map[string]bool{}
		for kind, f := range e.Facets() {
			fresh[kind] = f.Derive(now) == snapshot.StatusFresh
		}
		for _, kind := range []string{"commits", "docs", "descriptor", "releases"} {
			if !fresh[kind] {
				return false
			}
		}
		if ms, _ := manifests.ModulesOf(e); e.Repo.Name == fmt.Sprintf("g0-svc-%03d", loadMonorepo) && (ms.Count() != 300 || declaredCount(ms) != 50*20) {
			return false // read whole: in two runs of its manifests job, with every link its scp.yaml declares
		}
	}
	return true
}

// loaded reports whether the stored catalogue with its commits and READMEs is in the snapshot (its times are the bubble's, long past).
func loaded(s *snapshot.Snapshot) bool {
	if !s.Catalogued || len(s.Repos) != loadRepos {
		return false
	}
	for _, e := range s.Repos {
		cs, _ := commits.Of(e)
		ds, _ := docs.Of(e)
		if (len(cs) != 3 && len(cs) != 500) || len(ds) == 0 || !ds[0].README {
			return false
		}
	}
	return true
}
