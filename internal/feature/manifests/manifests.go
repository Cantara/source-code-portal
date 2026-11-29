// Package manifests reads the package manifests of every catalogued repository (go.mod, package.json, pom.xml) as untrusted input
// and keeps the technology and the dependencies they declare. Internal dependencies between repositories are indexed by the snapshot.
package manifests

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/cantara/source-code-portal/internal/platform/github"
	"github.com/cantara/source-code-portal/internal/platform/snapshot"
	"github.com/cantara/source-code-portal/internal/platform/store"
	"github.com/cantara/source-code-portal/internal/platform/sync"
)

// Kind is the job kind of the per-repository refresh.
const Kind = "manifests"

const (
	ttl           = 6 * time.Hour // pushes notify the job
	maxUnlisted   = 100           // build files no parent lists, read at most
	maxFound      = 1000          // build files of a repository considered at most
	maxFetches    = 300           // blobs one run fetches at most; the rest wait for the next run
	again         = time.Minute   // a repository read in part runs again after this
	maxDirDepth   = 4             // directories deep an unlisted build file is looked for
	maxListed     = 12            // directories deep a listed member is read
	maxFileBytes  = 512 << 10
	payloadSchema = 1
	// parserVersion moves when any parser's output or the modules' rules change; stored manifests made by another version are
	// parsed again.
	parserVersion = 2
)

// ecosystems maps a build file's base name to its ecosystem.
var ecosystems = map[string]string{"go.mod": "go", "go.work": "go", "package.json": "npm", "pnpm-workspace.yaml": "npm", //nolint:gochecknoglobals // fixed table
	"lerna.json": "npm", "project.json": "nx", "pom.xml": "maven", "Cargo.toml": "cargo", "pyproject.toml": "pypi"}

// beside are the files read only for their presence: lock files and compiler settings beside a build file, the README of a module
// and the task runners at the root.
var beside = map[string]bool{"pnpm-lock.yaml": true, "yarn.lock": true, "bun.lock": true, "bun.lockb": true, "package-lock.json": true, //nolint:gochecknoglobals // fixed table
	"tsconfig.json": true, "tsconfig.lib.json": true, "tsconfig.app.json": true, "uv.lock": true, "poetry.lock": true, "pdm.lock": true,
	"README.md": true, "nx.json": true, "turbo.json": true}

// never are directory names whose build files belong to vendored code or made-up test data; they are never read.
var never = map[string]bool{"node_modules": true, "vendor": true, "testdata": true, "fixtures": true} //nolint:gochecknoglobals // fixed table

// unlisted are directory names whose build files are read only when a parent lists them.
var unlisted = map[string]bool{"test": true, "tests": true} //nolint:gochecknoglobals // fixed table

// GitHub reads files and blobs of one source; *github.Source implements it.
type GitHub interface {
	// FilesWhere returns the blobs of the default branch in the root and the directories keep admits that file admits.
	FilesWhere(ctx context.Context, owner, name string, keep, file func(string) bool) ([]github.TreeEntry, error)
	Blob(ctx context.Context, owner, name, sha string) ([]byte, error)
}

// Manifests is the manifests feature.
type Manifests struct {
	sources map[string]GitHub
}

// New returns the feature for one GitHub per source id.
func New(sources map[string]GitHub) *Manifests { return &Manifests{sources: sources} }

// record is one stored manifest with the blob it was parsed from.
type record struct {
	BlobSHA  string   `json:"blobSha"`
	Manifest Manifest `json:"manifest"`
}

type payload struct {
	Schema  int      `json:"schema"`
	Parser  int      `json:"parser"`
	Records []record `json:"records"`
	Modules Modules  `json:"modules"`
}

func decode(b []byte) payload {
	var p payload
	if len(b) == 0 || json.Unmarshal(b, &p) != nil || p.Schema != payloadSchema {
		return payload{}
	}
	return p
}

// Spec is the per-repository refresh job.
func (m *Manifests) Spec() sync.Spec {
	return sync.Spec{Kind: Kind, Prio: sync.PrioScheduled, TTL: ttl, On: []sync.Event{sync.EventPush}, Run: m.run, Publish: publish}
}

func (m *Manifests) run(ctx context.Context, j sync.Job) (sync.Result, error) {
	gh := m.sources[j.Source]
	if gh == nil {
		return sync.Result{}, errors.New("manifests: unknown source " + j.Source)
	}
	owner, name, _ := strings.Cut(string(j.Repo), "/")
	tree, err := gh.FilesWhere(ctx, owner, name, searched, wanted)
	var e *github.Error
	switch {
	case errors.As(err, &e) && e.Code == "empty":
		return result(snapshot.StateNoContent, payload{Schema: payloadSchema, Parser: parserVersion}, j.Prev, false)
	case github.IsNotFound(err):
		return result(snapshot.StateNotFound, payload{Schema: payloadSchema, Parser: parserVersion}, j.Prev, false)
	case err != nil:
		return sync.Result{}, err
	}
	prev := decode(j.Prev.Payload)
	known := map[string]record{}
	if prev.Parser == parserVersion {
		for _, r := range prev.Records {
			known[r.Manifest.Path] = r
		}
	}
	paths := map[string]bool{}
	for _, e := range tree {
		paths[e.Path] = true
	}
	found, ceiling := discover(tree, paths["nx.json"])
	r := reader{gh: gh, owner: owner, name: name, known: known, paths: paths, read: map[string]record{}}
	want, cut, err := r.readAll(ctx, found)
	if err != nil {
		return sync.Result{}, err
	}
	next := payload{Schema: payloadSchema, Parser: parserVersion}
	var ms []Manifest
	var files []string
	for _, f := range found {
		files = append(files, f.Path)
	}
	for _, f := range want {
		if rec, ok := r.read[f.Path]; ok {
			next.Records = append(next.Records, rec)
			ms = append(ms, rec.Manifest)
		}
	}
	slices.SortFunc(ms, func(a, b Manifest) int { return strings.Compare(a.Path, b.Path) })
	readmes := map[string]bool{}
	for p := range paths {
		if path.Base(p) == "README.md" {
			readmes[dirOf(p)] = true
		}
	}
	next.Modules = build(ms, files, readmes)
	next.Modules.Files, next.Modules.Of = len(next.Records), len(found)+ceiling
	next.Modules.Runner = runner(paths)
	if cut > 0 {
		next.Modules.Problems = append(next.Modules.Problems, problem("", "module-cut", "%d more build files not read", cut))
	}
	if ceiling > 0 {
		next.Modules.Problems = append(next.Modules.Problems, problem("", "module-ceiling",
			"%d build files past the ceiling of %d not read", ceiling, maxFound))
	}
	partial := len(next.Records) < len(want)
	if partial {
		next.Modules.Problems = append(next.Modules.Problems, problem("", "module-partial", "read in part: %d of %d build files",
			len(next.Records), len(want)))
	}
	return result(snapshot.StateOK, next, j.Prev, partial)
}

// reader reads the build files of one repository within the run's fetch budget.
type reader struct {
	gh          GitHub
	owner, name string
	known       map[string]record // the last run's, by path
	paths       map[string]bool   // every file of the tree kept
	read        map[string]record
	fetches     int
}

// readAll reads the listed members and the first unlisted build files (rules 9 and 12) until nothing more is wanted or the budget
// is spent. It returns what is wanted, in reading order, and how many unlisted ones were cut.
func (r *reader) readAll(ctx context.Context, found []github.TreeEntry) ([]github.TreeEntry, int, error) {
	paths := make(map[string]bool, len(found))
	for _, f := range found {
		paths[f.Path] = true
	}
	for {
		var ms []Manifest
		for _, rec := range r.read {
			ms = append(ms, rec.Manifest)
		}
		listed := map[string]bool{}
		for _, ds := range resolve(ms, paths).members {
			for _, d := range ds {
				listed[d] = true
			}
		}
		var want []github.TreeEntry
		cut, unl := 0, 0
		for _, f := range found {
			dir := dirOf(f.Path)
			switch {
			case listed[dir] || (dir == "" && depth(dir) == 0):
				want = append(want, f)
			case depth(dir) > maxDirDepth || inUnlisted(dir):
			case unl < maxUnlisted:
				want = append(want, f)
				unl++
			default:
				cut++
			}
		}
		progress := false
		for _, f := range want {
			if _, ok := r.read[f.Path]; ok {
				continue
			}
			ok, err := r.readOne(ctx, f)
			if err != nil {
				return nil, 0, err
			}
			progress = progress || ok
		}
		if !progress {
			return want, cut, nil
		}
	}
}

// readOne reads one build file, from the last run when its blob is the same; false when the fetch budget is spent.
func (r *reader) readOne(ctx context.Context, f github.TreeEntry) (bool, error) {
	if rec, ok := r.known[f.Path]; ok && rec.BlobSHA == f.SHA {
		r.read[f.Path] = rec
		return true, nil
	}
	eco := ecosystems[path.Base(f.Path)]
	if f.Size > maxFileBytes {
		r.read[f.Path] = record{BlobSHA: f.SHA, Manifest: Manifest{Path: f.Path, Ecosystem: eco,
			Problems: []snapshot.Problem{{Code: "too-large", Message: "the file is over 512 KiB and was not read"}}}}
		return true, nil
	}
	if r.fetches == maxFetches {
		return false, nil
	}
	r.fetches++
	b, err := r.gh.Blob(ctx, r.owner, r.name, f.SHA)
	if err != nil {
		return false, err
	}
	rec := record{BlobSHA: f.SHA, Manifest: parse(f.Path, b, r.paths)}
	r.read[f.Path] = rec
	return true, nil
}

func depth(dir string) int {
	if dir == "" {
		return 0
	}
	return strings.Count(dir, "/") + 1
}

func inUnlisted(dir string) bool {
	return dir != "" && slices.ContainsFunc(strings.Split(dir, "/"), func(s string) bool { return unlisted[s] })
}

// searched reports whether build files are looked for in dir: at most maxListed deep, never in vendored code, test data or a hidden
// directory.
func searched(dir string) bool {
	if dir == "." || dir == "" {
		return true
	}
	segs := strings.Split(dir, "/")
	return len(segs) <= maxListed && !slices.ContainsFunc(segs, func(s string) bool { return never[s] || strings.HasPrefix(s, ".") })
}

// wanted reports whether a file of the tree is kept: a build file, or one read for its presence.
func wanted(p string) bool { b := path.Base(p); return ecosystems[b] != "" || beside[b] }

// discover picks the build files among the tree's files, shallow paths first, then by path, at most maxFound; it returns how many
// were past that ceiling. An Nx project.json counts only in a repository with an nx.json at its root.
func discover(tree []github.TreeEntry, nx bool) ([]github.TreeEntry, int) {
	var out []github.TreeEntry
	for _, e := range tree {
		b := path.Base(e.Path)
		if e.Type == "blob" && ecosystems[b] != "" && (b != "project.json" || nx) && searched(dirOf(e.Path)) {
			out = append(out, e)
		}
	}
	slices.SortFunc(out, func(a, b github.TreeEntry) int {
		return cmp.Or(cmp.Compare(strings.Count(a.Path, "/"), strings.Count(b.Path, "/")), strings.Compare(a.Path, b.Path))
	})
	if len(out) > maxFound {
		return out[:maxFound], len(out) - maxFound
	}
	return out, 0
}

// runner is the task runner at the root the repository is built with, from the files the tree holds.
func runner(paths map[string]bool) string {
	switch {
	case paths["nx.json"]:
		return "nx"
	case paths["turbo.json"]:
		return "turbo"
	case paths["lerna.json"]:
		return "lerna"
	}
	return ""
}

// parse reads one build file; paths are the repository's files, for what sits beside it.
func parse(p string, b []byte, paths map[string]bool) Manifest {
	var m Manifest
	dir := path.Dir(p)
	besideIt := func(name string) bool { return paths[path.Join(dir, name)] }
	switch path.Base(p) {
	case "go.mod":
		m = parseGoMod(b)
	case "go.work":
		m = parseGoWork(b)
	case "package.json":
		m = parsePackageJSON(b, besideIt)
	case "pnpm-workspace.yaml":
		m = parsePnpmWorkspace(b)
	case "lerna.json":
		m = parseLerna(b)
	case "project.json":
		m = parseNxProject(b, besideIt)
	case "Cargo.toml":
		m = parseCargo(b)
	case "pyproject.toml":
		m = parsePyproject(b, besideIt)
	default:
		m = parsePOM(b)
	}
	m.Path = p
	sortDependencies(m.Dependencies)
	return m
}

// scopeOrder is the display order of dependency scopes.
var scopeOrder = []string{"parent", "import", "runtime", "peer", "optional", "provided", "dev", "test", "tool", "indirect"} //nolint:gochecknoglobals // fixed table

func sortDependencies(ds []Dependency) {
	slices.SortStableFunc(ds, func(a, b Dependency) int {
		return cmp.Or(cmp.Compare(slices.Index(scopeOrder, a.Scope), slices.Index(scopeOrder, b.Scope)), strings.Compare(a.Name, b.Name))
	})
}

func result(state snapshot.State, p payload, prev store.Item, partial bool) (sync.Result, error) {
	b, err := json.Marshal(p)
	if err != nil {
		return sync.Result{}, err
	}
	sum := sha256.New()
	for _, r := range p.Records {
		sum.Write([]byte(r.Manifest.Path + " " + r.BlobSHA + "\n"))
	}
	sha := hex.EncodeToString(sum.Sum(nil))
	res := sync.Result{State: state, ContentSHA: sha, Payload: b,
		Unchanged: prev.State == state && prev.ContentSHA == sha && bytes.Equal(prev.Payload, b)}
	if partial {
		res.Again = again
	}
	return res, nil
}

func publish(b *snapshot.Builder, it store.Item, fresh snapshot.Freshness) {
	p := decode(it.Payload)
	ms := make([]Manifest, 0, len(p.Records))
	for _, r := range p.Records {
		ms = append(ms, r.Manifest)
	}
	slices.SortFunc(ms, func(a, b Manifest) int { return strings.Compare(a.Path, b.Path) })
	b.UpdateRepo(it.Repo, func(e *snapshot.RepoEntry) {
		facet.Set(e, ms, fresh)
		modulesFacet.Set(e, p.Modules, fresh)
	})
}
