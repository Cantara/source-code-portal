package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	gosync "sync"
	"syscall"
	"testing"
	"time"

	gogh "github.com/google/go-github/v93/github"

	"github.com/cantara/source-code-portal/internal/platform/auth/oidctest"
	"github.com/cantara/source-code-portal/internal/platform/config"
	"github.com/cantara/source-code-portal/internal/platform/github/githubtest"
	"github.com/cantara/source-code-portal/internal/platform/snapshot"
	"github.com/cantara/source-code-portal/internal/platform/sync"
)

// logoPNG is a 1x1 PNG for the README image.
const logoPNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="

// TestServeForPlaywright serves the portal against a fake GitHub on E2E_SCP_ADDR until it is interrupted: the server of the web
// e2e suite (web/playwright.config.ts runs it), with the web UI server of web/bundle (`pnpm -C web build`) as its child. Without
// E2E_SCP_ADDR it is skipped. E2E_CONTROL_ADDR, when set,
// serves POST /push?repo={name}&message={text}: a new commit on the fake GitHub and a push to the engine, as a webhook would.
// Sign-in is on: a fake provider signs in Ada Lovelace (ada@example.org, an admin, in staff), the token e2e-token-… is in staff,
// and staff sees the private repository vault.
func TestServeForPlaywright(t *testing.T) {
	addr := os.Getenv("E2E_SCP_ADDR")
	if addr == "" {
		t.Skip("E2E_SCP_ADDR not set")
	}
	gh := githubtest.New(t)
	gh.AddToken("ghp_e2e")
	core := gh.AddRepo("acme", gogh.Repository{Name: new("Whydah-Core"), Description: new("Identity and access server"),
		Visibility: new("public"), Topics: []string{"iam"}, License: &gogh.License{SPDXID: new("Apache-2.0")}})
	sso := gh.AddRepo("acme", gogh.Repository{Name: new("whydah-sso"), Description: new("Single sign-on"), Visibility: new("public")})
	tool := gh.AddRepo("acme", gogh.Repository{Name: new("tool"), Description: new("A tool"), Visibility: new("public")})
	gh.AddRepo("acme", gogh.Repository{Name: new("vault"), Description: new("Secrets of the staff"), Visibility: new("private")})
	legacy := gh.AddRepo("acme", gogh.Repository{Name: new("legacy-sso"), Description: new("Retired single sign-on"), Visibility: new("public"),
		Archived: new(true)})
	idp := oidctest.New("scp-e2e")
	defer idp.Close()
	idp.SetUser(oidctest.User{Subject: "u-1", Email: "ada@example.org", Name: "Ada Lovelace", Groups: []string{"staff"}})
	start := time.Now().Add(-48 * time.Hour)
	history := map[int64][]githubtest.Commit{}
	for i, id := range []int64{core, sso, tool} {
		var cs []githubtest.Commit
		for j := range 30 {
			cs = append(cs, githubtest.Commit{SHA: fmt.Sprintf("%02d%038d", i, 30-j), Message: fmt.Sprintf("Change %d of repository %d", 30-j, i),
				AuthorName: "Ann Example", AuthorLogin: "ann", Date: start.Add(time.Duration(30-j)*time.Hour + time.Duration(i)*time.Minute),
				Additions: 3 * (j + 1), Deletions: j % 4, Files: 1 + j%3}) // diff stats for the lists (design/diffstat.md)
		}
		if id == core { // a feature branch (4, 6) forked from 7 and merged back at 1, beside the main line 2, 3, 5
			for j, ps := range map[int][]int{1: {2, 4}, 2: {3}, 3: {5}, 4: {6}, 5: {7}, 6: {7}} {
				for _, p := range ps {
					cs[j].Parents = append(cs[j].Parents, cs[p].SHA)
				}
			}
			cs[1].Message = "Merge pull request #7 from acme/feature"
		}
		if id == tool { // a long history: 600 commits, of which the portal keeps 500
			for j := 30; j < 600; j++ {
				cs = append(cs, githubtest.Commit{SHA: fmt.Sprintf("%02d%038d", i, 1000+600-j), Message: fmt.Sprintf("Old change %d of repository %d", 600-j, i),
					AuthorName: "Ann Example", AuthorLogin: "ann", Date: start.Add(-time.Duration(j-30) * time.Hour)})
			}
		}
		gh.SetCommits(id, cs...)
		history[id] = cs
	}
	gh.SetCommits(legacy, githubtest.Commit{SHA: fmt.Sprintf("%040x", 0xd1), Message: "Archive the repository", AuthorName: "Ann Example",
		AuthorLogin: "ann", Date: start.Add(-400 * 24 * time.Hour)}) // the archive entry, last active long ago
	// A branch off the main line at 3, a renovate branch the portal leaves out, and tags: four at the head, one further down.
	core0 := history[core]
	gh.SetBranch(core, "feature/sso", githubtest.Commit{SHA: fmt.Sprintf("%040x", 0xb2), Message: "Bridge the SSO session",
		AuthorName: "Bo Example", AuthorLogin: "bo", Date: start.Add(27*time.Hour + 40*time.Minute)},
		githubtest.Commit{SHA: fmt.Sprintf("%040x", 0xb1), Message: "Start the SSO bridge\n\nThe bridge keeps one session per user.",
			AuthorName: "Bo Example", AuthorLogin: "bo", Date: start.Add(27*time.Hour + 30*time.Minute), Parents: []string{core0[3].SHA}})
	gh.SetBranch(core, "renovate/slf4j", githubtest.Commit{SHA: fmt.Sprintf("%040x", 0xc1), Message: "chore(deps): update slf4j",
		AuthorName: "renovate[bot]", Date: start.Add(29*time.Hour + 30*time.Minute), Parents: []string{core0[0].SHA}})
	for _, tag := range []string{"v1.3.0", "v1.3.0-rc2", "v1.3.0-rc1", "nightly"} {
		gh.SetTag(core, tag, core0[0].SHA)
	}
	gh.SetTag(core, "v1.2.0", core0[10].SHA)
	gh.SetFile(core, ".github/scp.yaml", "schema: 1\ntitle: Whydah Core\nlifecycle: production\nowners: ['@acme/iam']\ntags: [java]\n"+
		"links: [{title: Runbook, url: 'https://runbook.example/core'}]\n")
	logo, _ := base64.StdEncoding.DecodeString(logoPNG)
	gh.SetFile(core, "docs/logo.png", string(logo))
	gh.SetFile(core, "README.md", "# Whydah Core\n\n![Whydah logo](docs/logo.png)\n\nIdentity. See [setup](docs/setup.md).\n\n> [!NOTE]\n> Read the docs.\n\n"+
		"```go\nfunc main() { println(\"hi\") }\n```\n\n| a | b |\n|---|---|\n| 1 | 2 |\n")
	gh.SetFile(core, "docs/setup.md", "# Setup\n\n## Install\n\nRun it.\n\n## Configure\n\n<script>alert(1)</script>\n")
	gh.SetFile(core, "docs/architecture.md", "# Architecture\n\nHow a sign-in flows.\n\n```mermaid\nflowchart LR\n  accTitle: Sign-in flow\n"+
		"  A[Browser] --> B{Whydah SSO}\n  B -->|token| C[(Core)]\n  click A call alert(1)\n"+
		"  classDef start fill:#e3f2fd\n  class A start\n```\n\nA broken one:\n\n```mermaid\nflowchart LR\n  A --> \n```\n\n"+
		"## Cost\n\nA sign-in costs $O(\\log n)$, at $5 a month.\n\n$$\n\\sum_{i=1}^{n} i = \\frac{n(n+1)}{2}\n$$\n\n"+
		"```math\n\\begin{pmatrix} a & b \\\\ c & d \\end{pmatrix} \\quad f(x) = \\begin{cases} 1 & x > 0 \\\\ 0 & \\text{otherwise} \\end{cases}\n```\n\nA broken formula: $\\frac{1}{$.\n\n## Pictures\n\nShipped :rocket:\n\n"+
		"<picture><source media=\"(prefers-color-scheme: dark)\" srcset=\"logo.png\"><img src=\"logo.png\" alt=\"Themed logo\"></picture>\n")
	// graphics.md: the frame's other renderers (design/content.md, "Diagrams"): a graph, a map from GeoJSON and from TopoJSON, a
	// model, and a map that cannot be drawn.
	gh.SetFile(core, "docs/graphics.md", "# Graphics\n\n## Graph\n\n```dot\ndigraph deploy {\n  build -> test -> release\n  release [style=filled fillcolor=\"#ffe08a\"]\n}\n```\n\n"+
		"## Map\n\n```geojson\n{\"type\":\"FeatureCollection\",\"features\":[{\"type\":\"Feature\",\"properties\":{\"name\":\"Office\",\"marker-color\":\"#dd3333\"},\"geometry\":{\"type\":\"Point\",\"coordinates\":[10.75,59.91]}},{\"type\":\"Feature\",\"properties\":{\"name\":\"Route\"},\"geometry\":{\"type\":\"LineString\",\"coordinates\":[[10.75,59.91],[10.6,59.6],[10.4,59.3]]}},{\"type\":\"Feature\",\"properties\":{\"name\":\"Area\"},\"geometry\":{\"type\":\"Polygon\",\"coordinates\":[[[10.5,59.8],[11.0,59.8],[11.0,60.0],[10.5,60.0],[10.5,59.8]]]}}]}\n```\n\n## Topology\n\n```topojson\n{\"type\":\"Topology\",\"objects\":{\"zone\":{\"type\":\"GeometryCollection\",\"geometries\":[{\"type\":\"Polygon\",\"arcs\":[[0]],\"properties\":{\"name\":\"Zone\"}}]}},\"arcs\":[[[0,0],[10,0],[10,10],[0,10],[0,0]]]}\n```\n\n"+
		"## Model\n\n```stl\nsolid tetra\nfacet normal 0 0 0\n outer loop\n  vertex 0 0 0\n  vertex 1 0 0\n  vertex 0 1 0\n endloop\nendfacet\nfacet normal 0 0 0\n outer loop\n  vertex 0 0 0\n  vertex 0 1 0\n  vertex 0 0 1\n endloop\nendfacet\nfacet normal 0 0 0\n outer loop\n  vertex 0 0 0\n  vertex 0 0 1\n  vertex 1 0 0\n endloop\nendfacet\nfacet normal 0 0 0\n outer loop\n  vertex 1 0 0\n  vertex 0 1 0\n  vertex 0 0 1\n endloop\nendfacet\nendsolid tetra\n```\n\n## Broken\n\n```geojson\n{\"type\":\"Nope\"}\n```\n")
	gh.SetFile(core, "docs/hostile.md", "# Hostile\n\n```mermaid\nflowchart LR\n  X[\"<img src=x onerror=alert(1)>\"] --> Y[\"<script>alert(2)</script>\"]\n"+
		"  Z[Away] --> X\n  click X href \"javascript:alert(3)\"\n  click Z href \"https://example.invalid/\"\n```\n")
	gh.SetFile(sso, "README.md", "# SSO\n")
	// tool is a repository of several modules (design/manifests.md): a Cargo workspace, a Maven aggregator nested three deep
	// with a folder name that needs escaping, and a TypeScript site its scp.yaml declares uses the command line.
	for f, c := range map[string]string{
		"Cargo.toml":                            "[workspace]\nmembers = [\"crates/*\"]\n",
		"crates/core/Cargo.toml":                "[package]\nname = \"tool-core\"\nversion = \"0.3.0\"\n",
		"crates/cli/Cargo.toml":                 "[package]\nname = \"tool-cli\"\nversion = \"0.3.0\"\n\n[dependencies]\ntool-core = { path = \"../core\" }\n",
		"crates/cli/README.md":                  "# Tool CLI\n\nThe command line of the tool.\n",
		"server/pom.xml":                        "<project><groupId>no.acme</groupId><artifactId>tool-server</artifactId><packaging>pom</packaging><modules><module>services</module></modules></project>",
		"server/services/pom.xml":               "<project><groupId>no.acme</groupId><artifactId>tool-services</artifactId><packaging>pom</packaging><modules><module>auth server</module></modules></project>",
		"server/services/auth server/pom.xml":   "<project><groupId>no.acme</groupId><artifactId>tool-auth</artifactId><version>2.1.0</version></project>",
		"server/services/auth server/README.md": "# Tool auth\n\nSigns the tool's users in.\n\n![Flow](flow.png)\n",
		"server/services/auth server/flow.png":  string(logo),
		"site/package.json":                     `{"name": "tool-site", "private": true}`,
		"site/tsconfig.json":                    "{}",
		"crates/core/openapi.json":              "{}",
		"justfile":                              "build:\n",
		// What no build file shows: the site runs the command line (MR8b).
		"scp.yaml": "schema: 1\nmodules:\n  site:\n    uses: [tool-cli]\n",
	} {
		gh.SetFile(tool, f, c)
	}
	gh.SetLanguages(tool, map[string]int{"Rust": 5500, "Java": 3000, "TypeScript": 1000, "Shell": 100})
	gh.SetFile(sso, "CHANGELOG.md", "# Changelog\n\n## [Unreleased]\n\n- soon\n\n## [1.4.0] - 2026-10-01\n\n### Added\n\n- Sign in over OIDC\n")
	gh.SetFile(core, "pom.xml", "<project><groupId>no.acme</groupId><artifactId>whydah-core</artifactId><version>1.0</version>"+
		"<properties><maven.compiler.release>21</maven.compiler.release></properties><dependencies>"+
		"<dependency><groupId>org.slf4j</groupId><artifactId>slf4j-api</artifactId><version>2.0.17</version></dependency></dependencies></project>")
	gh.SetFile(sso, "pom.xml", "<project><groupId>no.acme</groupId><artifactId>whydah-sso</artifactId><dependencies>"+
		"<dependency><groupId>no.acme</groupId><artifactId>whydah-core</artifactId><version>1.0</version></dependency></dependencies></project>")
	gh.SetReleases(core, githubtest.Release{Tag: "v1.2.0", Name: "1.2.0", Body: "## Highlights\n\n- Single sign-on\n\n```dot\ndigraph { rankdir=LR; sso -> core }\n```\n", Published: start, Author: "ann"},
		githubtest.Release{Tag: "v1.3.0-rc1", Name: "1.3.0 candidate", Pre: true, Published: start.Add(time.Hour), Author: "ann"})
	// Open pull requests (design/pulls.md): one waiting for a review on the SSO branch, one ready, one failing, a draft and
	// Renovate's update.
	gh.SetPulls(core,
		githubtest.Pull{Number: 12, Title: "Bridge the SSO session", Author: "bo", Created: start.Add(20 * time.Hour), Updated: start.Add(28 * time.Hour),
			Base: "main", Head: "feature/sso", HeadSHA: fmt.Sprintf("%040x", 0xb2), Labels: []string{"enhancement"}, Requested: 1,
			Review: "REVIEW_REQUIRED", Checks: "SUCCESS", Additions: 120, Deletions: 8, Files: 4},
		githubtest.Pull{Number: 11, Title: "Explain the token lifetime", Author: "ann", Created: start, Updated: start.Add(40 * time.Hour),
			Base: "main", Head: "docs/token", HeadSHA: fmt.Sprintf("%040x", 0xd1), Approved: true, Checks: "SUCCESS", Additions: 14, Deletions: 2, Files: 1},
		githubtest.Pull{Number: 10, Title: "Draft: rotate the signing keys", Author: "ann", Draft: true, Created: start, Updated: start.Add(time.Hour),
			Base: "main", Head: "keys", HeadSHA: fmt.Sprintf("%040x", 0xd2)},
		githubtest.Pull{Number: 9, Title: "chore(deps): update slf4j", Author: "renovate[bot]", Bot: true, Created: start, Updated: start.Add(29 * time.Hour),
			Base: "main", Head: "renovate/slf4j", HeadSHA: fmt.Sprintf("%040x", 0xc1), Checks: "SUCCESS", Additions: 1, Deletions: 1, Files: 1})
	gh.SetPulls(sso, githubtest.Pull{Number: 3, Title: "Keep the session on refresh", Author: "bo", Created: start, Updated: start.Add(30 * time.Hour),
		Base: "main", Head: "refresh", HeadSHA: fmt.Sprintf("%040x", 0xe1), Approved: true, Checks: "FAILURE", Additions: 30, Deletions: 12, Files: 2})
	gh.SetIssues(core,
		githubtest.Issue{Number: 21, Title: "Login loops after a password reset", Author: "cy", Created: start.Add(2 * time.Hour), Updated: start.Add(3 * time.Hour)},
		githubtest.Issue{Number: 20, Title: "Tokens expire an hour early", Author: "ann", Created: start, Updated: start.Add(26 * time.Hour),
			Labels: []string{"bug"}, Comments: 3},
		githubtest.Issue{Number: 19, Title: "Support passkeys", Author: "bo", Created: start, Updated: start.Add(10 * time.Hour),
			Type: "Feature", Assignees: []string{"ann"}, Milestone: "2.0"},
		githubtest.Issue{Number: 2, Title: "Dependency Dashboard", Author: "renovate[bot]", Bot: true, Created: start, Updated: start.Add(29 * time.Hour)})

	bundle, err := filepath.Abs("../../web/bundle")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	token, key, e2eToken := filepath.Join(dir, "token"), filepath.Join(dir, "session-key"), filepath.Join(dir, "e2e-token")
	llmKey, model := filepath.Join(dir, "llm-key"), fakeAnthropic(t)
	path, layouts := filepath.Join(dir, "scp.yaml"), filepath.Join(dir, "layouts")
	if err := os.Mkdir(layouts, 0o700); err != nil {
		t.Fatal(err)
	}
	// The announcements: an event in six days at a fixed offset (shown as written), and a notice for signed-in viewers alone.
	now, oslo := time.Now().Truncate(time.Hour), time.FixedZone("CET", 3600)
	body := `store: {path: ` + filepath.Join(dir, "scp.db") + `}
server: {public_addr: "` + addr + `", admin_addr: "127.0.0.1:0", public_url: "http://` + addr + `"}
web: {dir: ` + bundle + `}
layout: {dir: ` + layouts + `}
access: {private_groups: [staff]}
auth:
  session_key_file: ` + key + `
  admin_emails: [ada@example.org]
  tokens: [{name: e2e, secret_file: ` + e2eToken + `, groups: [staff]}]
  oidc: {issuer: "` + idp.Issuer() + `", client_id: scp-e2e, scopes: [openid, email, profile, groups]}
llm: {provider: anthropic, model: claude-e2e, base_url: "` + model.URL + `", api_key_file: ` + llmKey + `}
github:
  sources:
    - {id: gh, base_url: "` + gh.BaseURL() + `", orgs: [acme], token_file: ` + token + `, include_private: true}
catalog:
  groups:
    - {id: whydah, name: Whydah, description: Identity and access, default_repo: Whydah-Core, match: [{prefix: whydah-}]}
    - {id: other, name: Other, default_repo: tool, match: [{catch_all: true}]}
announcements:
  - id: juleol
    title: Juleølsmaking på Rebel Makerspace
    text: Det avholdes juleølsmaking i år.
    tone: event
    starts: "` + now.Add(6*24*time.Hour).In(oslo).Format(time.RFC3339) + `"
    ends: "` + now.Add(6*24*time.Hour+5*time.Hour).In(oslo).Format(time.RFC3339) + `"
    place: Rebel Makerspace
    link: {label: Meld deg på her, url: "https://example.org/pamelding"}
    lang: nb
  - {id: vault-move, title: The vault moves to the new cluster, tone: notice, audience: signed-in, pages: [dashboard],
     until: "` + now.Add(30*24*time.Hour).Format(time.RFC3339) + `"}
`
	if os.WriteFile(token, []byte("ghp_e2e"), 0o600) != nil || os.WriteFile(path, []byte(body), 0o600) != nil ||
		os.WriteFile(key, []byte("e2e-session-key-e2e-session-key-0123"), 0o600) != nil ||
		os.WriteFile(e2eToken, []byte("e2e-token-0123456789abcdef0123456789abcdef"), 0o600) != nil ||
		os.WriteFile(llmKey, []byte("sk-test"), 0o600) != nil {
		t.Fatal("write config")
	}
	cfg, _, err := config.Load(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	registry := newFakeRegistry(t) // both publish to Maven Central: whydah-sso shows its package where it has no GitHub release
	for _, a := range []string{"whydah-core", "whydah-sso"} {
		registry.set("repo1.maven.org", "/maven2/no/acme/"+a+"/maven-metadata.xml",
			"<metadata><versioning><release>1.4.0</release><lastUpdated>"+start.Add(-48*time.Hour).UTC().Format("20060102150405")+"</lastUpdated></versioning></metadata>")
	}
	srv, err := newServer(t.Context(), cfg, deps{registries: registry}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(t.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if control := os.Getenv("E2E_CONTROL_ADDR"); control != "" {
		repos := map[string]int64{"whydah-core": core, "whydah-sso": sso, "tool": tool}
		var mu gosync.Mutex
		mux := http.NewServeMux()
		mux.HandleFunc("POST /push", func(w http.ResponseWriter, r *http.Request) {
			name := r.URL.Query().Get("repo")
			id, ok := repos[name]
			if !ok {
				http.NotFound(w, r)
				return
			}
			mu.Lock()
			history[id] = append([]githubtest.Commit{{SHA: fmt.Sprintf("%040x", time.Now().UnixNano()), Message: r.URL.Query().Get("message"),
				AuthorName: "Ann Example", AuthorLogin: "ann", Date: time.Now()}}, history[id]...)
			gh.SetCommits(id, history[id]...)
			mu.Unlock()
			srv.engine.Notify(sync.EventPush, snapshot.KeyOf("acme", name))
			w.WriteHeader(http.StatusNoContent)
		})
		ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", control)
		if err != nil {
			t.Fatal(err)
		}
		cs := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
		go func() { _ = cs.Serve(ln) }()
		defer func() { _ = cs.Shutdown(context.Background()) }()
	}
	if err := srv.run(ctx); err != nil {
		t.Fatal(err)
	}
}
