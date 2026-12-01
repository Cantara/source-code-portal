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
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cantara/source-code-portal/internal/lib/untrusted"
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
	parserVersion = 5
)

// beside are the files read only for their presence: lock files and compiler settings beside a build file, the README of a module
// and the task runners at the root.
var beside = map[string]bool{"pnpm-lock.yaml": true, "yarn.lock": true, "bun.lock": true, "bun.lockb": true, "package-lock.json": true, //nolint:gochecknoglobals // fixed table
	"tsconfig.json": true, "tsconfig.lib.json": true, "tsconfig.app.json": true, "uv.lock": true, "poetry.lock": true, "pdm.lock": true,
	"README.md": true, "nx.json": true, "turbo.json": true}

// never are directory names whose build files belong to vendored code or made-up test data; they are never read.
var never = map[string]bool{"node_modules": true, "vendor": true, "testdata": true, "fixtures": true, "Pods": true, "Carthage": true} //nolint:gochecknoglobals // fixed table

// unlisted are directory names whose build files are read only when a parent lists them.
var unlisted = map[string]bool{"test": true, "tests": true} //nolint:gochecknoglobals // fixed table

// GitHub reads files and blobs of one source; *github.Source implements it.
type GitHub interface {
	// FilesWhere returns the blobs of the default branch in the root and the directories keep admits that file admits.
	FilesWhere(ctx context.Context, owner, name string, keep, file func(string) bool) ([]github.TreeEntry, error)
	Blob(ctx context.Context, owner, name, sha string) ([]byte, error)
	// Languages are the bytes of each language GitHub counts in the repository.
	Languages(ctx context.Context, owner, name string) (map[string]int, error)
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
	Configs []config `json:"configs,omitempty"`
}

// config is a generator configuration read with the paths it names (bridges.go).
type config struct {
	Path    string   `json:"path"`
	BlobSHA string   `json:"blobSha"`
	Refs    []string `json:"refs,omitempty"`
}

// maxConfigs is how many generator configurations a repository has read.
const maxConfigs = 50

// current reports whether a stored item was read by this parser: one an older parser read is read again at the start (an upgrade).
func current(it store.Item) bool {
	return it.State != snapshot.StateOK || decode(it.Payload).Parser == parserVersion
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
	return sync.Spec{Kind: Kind, Prio: sync.PrioScheduled, TTL: ttl, On: []sync.Event{sync.EventPush}, Run: m.run, Publish: publish,
		Current: current}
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
	var read []Manifest
	var files []string
	for _, f := range found {
		files = append(files, f.Path)
	}
	for _, f := range want {
		if rec, ok := r.read[f.Path]; ok {
			next.Records = append(next.Records, rec)
			read = append(read, rec.Manifest)
		}
	}
	ms, subs := collect(read)
	files = append(files, subs...)
	readmes := map[string]bool{}
	for p := range paths {
		if path.Base(p) == "README.md" {
			readmes[dirOf(p)] = true
		}
	}
	configs, err := r.configs(ctx, tree, prev.Configs)
	if err != nil {
		return sync.Result{}, err
	}
	next.Configs = configs
	refs := map[string][]string{}
	for _, c := range configs {
		refs[c.Path] = c.Refs
	}
	next.Modules = build(ms, files, readmes, paths, refs)
	next.Modules.Files, next.Modules.Of = len(next.Records), len(found)+ceiling
	next.Modules.Runner = runner(paths)
	next.Modules.Languages = prev.Modules.Languages
	if langs, err := gh.Languages(ctx, owner, name); err == nil { // the metadata GitHub keeps; the last known when it fails
		next.Modules.Languages = bounds(langs)
	}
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
	eco := ecosystemOf(f.Path)
	if f.Size > limitOf(f.Path) {
		r.read[f.Path] = record{BlobSHA: f.SHA, Manifest: Manifest{Path: f.Path, Ecosystem: eco,
			Problems: []snapshot.Problem{{Code: "too-large", Message: fmt.Sprintf("the file is over %d KiB and was not read", limitOf(f.Path)>>10)}}}}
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
func wanted(p string) bool { return ecosystemOf(p) != "" || beside[path.Base(p)] || marker(p) }

// discover picks the build files among the tree's files, shallow paths first, then by path, at most maxFound; it returns how many
// were past that ceiling. An Nx project.json counts only in a repository with an nx.json at its root.
func discover(tree []github.TreeEntry, nx bool) ([]github.TreeEntry, int) {
	var out []github.TreeEntry
	for _, e := range tree {
		b := path.Base(e.Path)
		if e.Type == "blob" && !e.Link() && ecosystemOf(e.Path) != "" && (b != "project.json" || nx) && searched(dirOf(e.Path)) {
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
	for _, r := range runners {
		if paths[r.file] {
			return r.name
		}
	}
	return ""
}

// bounds keeps at most maxMembers languages, the largest, their names cleaned.
func bounds(langs map[string]int) map[string]int {
	out := map[string]int{}
	for _, n := range slices.SortedFunc(maps.Keys(langs), func(a, b string) int { return cmp.Or(cmp.Compare(langs[b], langs[a]), strings.Compare(a, b)) }) {
		if n = untrusted.Text(n, maxName); n != "" && langs[n] > 0 && len(out) < maxMembers {
			out[n] = langs[n]
		}
	}
	return out
}

// configs reads the generator configurations of the tree (at most maxConfigs, within the run's fetch budget), from the last run's
// when their blob is the same.
func (r *reader) configs(ctx context.Context, tree []github.TreeEntry, prev []config) ([]config, error) {
	var out []config
	for _, e := range tree {
		if !generators[path.Base(e.Path)] || !searched(dirOf(e.Path)) || e.Size > maxFileBytes || len(out) == maxConfigs {
			continue
		}
		if i := slices.IndexFunc(prev, func(c config) bool { return c.Path == e.Path && c.BlobSHA == e.SHA }); i >= 0 {
			out = append(out, prev[i])
			continue
		}
		if r.fetches == maxFetches {
			continue
		}
		r.fetches++
		b, err := r.gh.Blob(ctx, r.owner, r.name, e.SHA)
		if err != nil {
			return nil, err
		}
		out = append(out, config{Path: e.Path, BlobSHA: e.SHA, Refs: refs(e.Path, b)})
	}
	return out, nil
}

// file is what a reader is given of a build file: its path, its content and the repository's files, for what sits beside it.
type file struct {
	path  string
	b     []byte
	paths map[string]bool
}

func (f file) dir() string             { return dirOf(f.path) }
func (f file) beside(name string) bool { return f.paths[path.Join(path.Dir(f.path), name)] }

// parser reads one kind of build file.
type parser func(f file) Manifest

// data adapts a reader of the content alone.
func data(read func([]byte) Manifest) parser { return func(f file) Manifest { return read(f.b) } }

// readers are the build files' readers by base name, readersBySuffix by extension (the files named by their project).
var readers = map[string]parser{ //nolint:gochecknoglobals // fixed table
	"settings.gradle": data(parseGradleSettings), "settings.gradle.kts": data(parseGradleSettings),
	"build.gradle": gradleBuild, "build.gradle.kts": gradleBuild,
	"CMakeLists.txt": data(parseCMake), "meson.build": data(parseMeson), "vcpkg.json": data(parseVcpkg), "conanfile.txt": data(parseConanfile),
	"cabal.project": data(parseCabalProject), "stack.yaml": data(parseStack), "Project.toml": data(parseJuliaProject),
	"MODULE.bazel": data(parseBazelModule), "DESCRIPTION": data(parseDescription), "shard.yml": data(parseShard),
	"Gemfile": data(parseGemfile), "composer.json": data(parseComposer), "pubspec.yaml": data(parsePubspec), "melos.yaml": data(parseMelos),
	"mix.exs": data(parseMix), "deno.json": data(parseDeno), "deno.jsonc": data(parseDeno), "Package.swift": data(parsePackageSwift),
	"Podfile": data(parsePodfile), "project.pbxproj": func(f file) Manifest { return parsePbxproj(f.b, f.path) },
	"contents.xcworkspacedata": func(f file) Manifest { return parseWorkspace(f.b, f.path) },
	"build.sbt":                func(f file) Manifest { return parseSbt(f.b, f.dir()) },
	"go.mod":                   data(parseGoMod), "go.work": data(parseGoWork), "package.json": func(f file) Manifest { return parsePackageJSON(f.b, f.beside) },
	"pnpm-workspace.yaml": data(parsePnpmWorkspace), "lerna.json": data(parseLerna),
	"project.json": func(f file) Manifest { return parseNxProject(f.b, f.beside) }, "Cargo.toml": data(parseCargo),
	"pyproject.toml": func(f file) Manifest { return parsePyproject(f.b, f.beside) }, "pom.xml": data(parsePOM),
}

var readersBySuffix = map[string]parser{ //nolint:gochecknoglobals // fixed table
	".cabal": data(parseCabal), ".nimble": func(f file) Manifest { return parseRecognised(".nimble", f.b) },
	".gemspec": data(parseGemspec), ".podspec": data(parsePodspec),
	".sln": func(f file) Manifest { return parseSolution(f.b, f.path) }, ".slnx": func(f file) Manifest { return parseSolution(f.b, f.path) },
	".csproj": dotnetProject, ".fsproj": dotnetProject, ".vbproj": dotnetProject,
}

func gradleBuild(f file) Manifest {
	return parseGradleBuild(f.b, f.dir(), gradleRoot(f.dir(), f.paths))
}

func dotnetProject(f file) Manifest { return parseProject(f.b, f.path) }

// parse reads one build file; paths are the repository's files, for what sits beside it.
func parse(p string, b []byte, paths map[string]bool) Manifest {
	f, base := file{path: p, b: b, paths: paths}, path.Base(p)
	var m Manifest
	switch {
	case isShared(p):
		m = parseShared(base, b)
	case readers[base] != nil:
		m = readers[base](f)
	case recognised[base] != [3]string{}:
		m = parseRecognised(base, b)
	case readersBySuffix[path.Ext(base)] != nil:
		m = readersBySuffix[path.Ext(base)](f)
	default:
		m = Manifest{Ecosystem: ecosystemOf(p)}
	}
	m.Path = p
	sortDependencies(m.Dependencies)
	return m
}

// parseShared reads a shared file by its base name.
func parseShared(base string, b []byte) Manifest {
	switch base {
	case "libs.versions.toml":
		return parseCatalog(b)
	case "gradle.lockfile":
		return parseLockfile(b)
	case "global.json":
		return parseGlobalJSON(b)
	case "Podfile.lock":
		return parsePodfileLock(b)
	case "Gemfile.lock":
		return parseGemfileLock(b)
	case "version.rb":
		return parseVersionRb(b)
	case ".ruby-version":
		return parseRubyVersion(b)
	case ".bazelversion":
		m := Manifest{Ecosystem: "bazel", Shared: true}
		if v := version(strings.TrimSpace(string(b))); v != "" && utf8.Valid(b) {
			m.Toolchain = []Toolchain{{Name: "bazel", Version: v}}
		}
		return m
	}
	return parseProps(b)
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
	read := make([]Manifest, 0, len(p.Records))
	for _, r := range p.Records {
		read = append(read, r.Manifest)
	}
	ms, _ := collect(read)
	b.UpdateRepo(it.Repo, func(e *snapshot.RepoEntry) {
		facet.Set(e, ms, fresh)
		modulesFacet.Set(e, p.Modules, fresh)
		applyHints(e)
	})
}

// limitOf is the size a build file is read up to: 2 MiB for an Xcode project and a lock file, 512 KiB for the rest.
func limitOf(p string) int64 {
	switch path.Base(p) {
	case "project.pbxproj", "Podfile.lock", "gradle.lockfile", "Gemfile.lock":
		return maxLargeBytes
	}
	return maxFileBytes
}
