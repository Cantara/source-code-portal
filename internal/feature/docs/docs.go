// Package docs keeps every catalogued repository's README and the Markdown files under docs/, rendered to SafeHTML with a table of
// contents, and serves them.
package docs

//go:generate go run ./chromacss ../../../web/src/styles/chroma.css

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/cantara/source-code-portal/internal/lib/buildfile"
	"github.com/cantara/source-code-portal/internal/lib/safehtml"
	"github.com/cantara/source-code-portal/internal/lib/texmath"
	"github.com/cantara/source-code-portal/internal/platform/github"
	"github.com/cantara/source-code-portal/internal/platform/snapshot"
	"github.com/cantara/source-code-portal/internal/platform/store"
	"github.com/cantara/source-code-portal/internal/platform/sync"
)

// Kind is the job kind of the per-repository refresh.
const Kind = "docs"

const (
	ttl           = time.Hour // pushes notify the job
	root          = "docs"    // the documentation directory
	maxDocs       = 50        // files under docs/, in path order
	maxFileBytes  = 1 << 20   // larger files are not fetched
	maxImageBytes = 5 << 20   // larger repository images are not served
	maxImageDirs  = 5         // top-level directories read for images outside the root, .github/ and docs/
	maxModules    = 100       // modules' READMEs read, shallow first
	maxModuleSize = 256 << 10 // a larger module README is listed, not fetched
	maxModuleDeep = 12        // directories deep a module's README is looked for
	payloadSchema = 1
)

var readmeName = regexp.MustCompile(`(?i)^readme(?:\.[a-z0-9]+)?$`)

// GitHub reads trees and blobs of one source; *github.Source implements it.
type GitHub interface {
	Tree(ctx context.Context, owner, name, ref string, recursive bool) ([]github.TreeEntry, error)
	FilesWhere(ctx context.Context, owner, name string, keep, file func(string) bool) ([]github.TreeEntry, error)
	Blob(ctx context.Context, owner, name, sha string) ([]byte, error)
	WebURL() string
}

// Docs is the docs feature.
type Docs struct {
	sources map[string]GitHub
	pipe    *pipeline
}

// mathRuntimes is how many formulas are rendered at once: each runtime holds Temml (about 15 ms to load, made when first needed).
const mathRuntimes = 2

// New returns the feature for one GitHub per source id.
func New(sources map[string]GitHub, policy *safehtml.Policy) *Docs {
	return &Docs{sources: sources, pipe: &pipeline{policy: policy, math: texmath.New(mathRuntimes)}}
}

// Notes renders a release's notes (Markdown, repository-authored) of the repository e to sanitised HTML for a page that is not a
// document: headings become bold paragraphs, images their alt text, links point to the repository on GitHub. design/releases.md, RL5.
func (d *Docs) Notes(e *snapshot.RepoEntry, md string) safehtml.SafeHTML {
	web := "https://github.com/"
	if gh := d.sources[e.Repo.ID.Source]; gh != nil {
		web = gh.WebURL()
	}
	h, _, _, _, err := d.pipe.markdown([]byte(md), links{web: web, repo: e.Repo.Key(), notes: true})
	if err != nil {
		return safehtml.Text(md)
	}
	return h
}

// record is one stored document. The HTML is untrusted bytes until it passes the sanitiser again at publish.
type record struct {
	Path        string         `json:"path"`
	README      bool           `json:"readme,omitempty"`
	Title       string         `json:"title"`
	Description string         `json:"description,omitempty"`
	Order       int            `json:"order"`
	Hidden      bool           `json:"hidden,omitempty"`
	Module      bool           `json:"module,omitempty"` // a module's README: shown on the module's page, not in the list
	Format      string         `json:"format"`
	HTML        string         `json:"html"`
	Source      []byte         `json:"source,omitempty"`
	TOC         []Heading      `json:"toc,omitempty"`
	BlobSHA     string         `json:"blobSha"`
	Truncated   bool           `json:"truncated,omitempty"`
	State       snapshot.State `json:"state"`
	Images      []Image        `json:"images,omitempty"`
}

type payload struct {
	Schema   int      `json:"schema"`
	Pipeline int      `json:"pipeline"` // pipelineVersion and safehtml.PolicyVersion the HTML was made with
	Policy   int      `json:"policy"`
	Index    string   `json:"index"` // digest of the indexed paths and web host the links were resolved against
	Docs     []record `json:"docs"`
}

// current reports whether a stored item was rendered by this pipeline and policy: one an older release rendered is rendered again at
// the start (an upgrade).
func current(it store.Item) bool {
	p := decode(it.Payload)
	return it.State != snapshot.StateOK || p.Pipeline == pipelineVersion && p.Policy == safehtml.PolicyVersion
}

func decode(b []byte) payload {
	var p payload
	if len(b) == 0 || json.Unmarshal(b, &p) != nil || p.Schema != payloadSchema {
		return payload{}
	}
	return p
}

// Spec is the per-repository refresh job.
func (d *Docs) Spec() sync.Spec {
	return sync.Spec{Kind: Kind, Prio: sync.PrioScheduled, TTL: ttl, On: []sync.Event{sync.EventPush}, Run: d.run, Publish: d.publish,
		Current: current}
}

// file is one document to keep.
type file struct {
	path   string
	entry  github.TreeEntry
	readme bool
	module bool
}

func (d *Docs) run(ctx context.Context, j sync.Job) (sync.Result, error) {
	gh := d.sources[j.Source]
	if gh == nil {
		return sync.Result{}, errors.New("docs: unknown source " + j.Source)
	}
	owner, name, _ := strings.Cut(string(j.Repo), "/")
	files, tree, err := list(ctx, gh, owner, name)
	if err == nil {
		var mods []file
		mods, err = moduleReadmes(ctx, gh, owner, name)
		files = append(files, mods...)
	}
	var e *github.Error
	switch {
	case errors.As(err, &e) && e.Code == "empty":
		return result(snapshot.StateNoContent, payload{}, j.Prev)
	case github.IsNotFound(err):
		return result(snapshot.StateNotFound, payload{}, j.Prev)
	case err != nil:
		return sync.Result{}, err
	}

	l := links{web: gh.WebURL(), repo: j.Repo, indexed: map[string]bool{}}
	digest := sha256.New()
	digest.Write([]byte(l.web + "\n"))
	for _, f := range files {
		if !f.module { // a link to a module's README goes to GitHub; the module's page shows it
			l.indexed[f.path] = true
		}
		digest.Write([]byte(f.path + "\n"))
	}
	next := payload{Schema: payloadSchema, Pipeline: pipelineVersion, Policy: safehtml.PolicyVersion, Index: hex.EncodeToString(digest.Sum(nil))}
	prev := decode(j.Prev.Payload)
	current := prev.Pipeline == next.Pipeline && prev.Policy == next.Policy && prev.Index == next.Index
	prevByPath := map[string]record{}
	for _, r := range prev.Docs {
		prevByPath[r.Path] = r
	}
	for _, f := range files {
		old, seen := prevByPath[f.path]
		seen = seen && old.BlobSHA == f.entry.SHA
		var r record
		switch {
		case f.entry.Size > maxFileBytes || f.module && f.entry.Size > maxModuleSize:
			r = record{Path: f.path, Title: path.Base(f.path), Format: "text", Order: noOrder, State: snapshot.StateTooLarge}
		case seen && (current || old.State != snapshot.StateOK):
			r = old
		case seen: // rendered by another pipeline, policy or index: render the stored source again
			r = d.record(f, old.Source, l)
			r.Truncated = r.Truncated || old.Truncated
		default:
			b, err := gh.Blob(ctx, owner, name, f.entry.SHA)
			if err != nil {
				return sync.Result{}, err
			}
			r = d.record(f, b, l)
		}
		r.README, r.BlobSHA, r.Module = f.readme, f.entry.SHA, f.module
		r.Hidden = r.Hidden || f.module
		next.Docs = append(next.Docs, r)
	}
	if err := resolveImages(ctx, gh, owner, name, tree, next.Docs); err != nil {
		return sync.Result{}, err
	}
	slices.SortStableFunc(next.Docs, func(a, b record) int {
		switch {
		case a.Module != b.Module:
			if b.Module {
				return -1
			}
			return 1
		case a.README != b.README:
			if a.README {
				return -1
			}
			return 1
		case a.Order != b.Order:
			return cmp.Compare(a.Order, b.Order)
		}
		return strings.Compare(a.Path, b.Path)
	})
	state := snapshot.StateOK
	if len(next.Docs) == 0 {
		state = snapshot.StateNotFound
	}
	return result(state, next, j.Prev)
}

func (d *Docs) record(f file, b []byte, l links) record {
	l.dir = path.Dir(f.path)
	if l.dir == "." {
		l.dir = ""
	}
	l.images = map[string]Image{}
	out := d.pipe.render(f.path, b, l)
	images := slices.SortedFunc(maps.Values(l.images), func(a, b Image) int { return strings.Compare(a.ID, b.ID) })
	return record{Path: f.path, Title: out.Title, Description: out.Description, Order: out.Order, Hidden: out.Hidden, Format: out.Format,
		HTML: out.HTML.String(), Source: out.Source, TOC: out.TOC, Truncated: out.Truncated, State: out.State, Images: images}
}

func result(state snapshot.State, p payload, prev store.Item) (sync.Result, error) {
	b, err := json.Marshal(p)
	if err != nil {
		return sync.Result{}, err
	}
	sum := sha256.New()
	for _, r := range p.Docs {
		sum.Write([]byte(r.Path + " " + r.BlobSHA + "\n"))
	}
	sha := hex.EncodeToString(sum.Sum(nil))
	return sync.Result{State: state, ContentSHA: sha, Payload: b,
		Unchanged: prev.State == state && prev.ContentSHA == sha && bytes.Equal(prev.Payload, b)}, nil
}

// list finds the README (.github/, then the root, then docs/, as GitHub resolves it) and the Markdown files under docs/. It returns
// the entries it read by repository path: the root, .github/ and everything under docs/.
func list(ctx context.Context, gh GitHub, owner, name string) ([]file, map[string]github.TreeEntry, error) {
	top, err := gh.Tree(ctx, owner, name, "HEAD", false)
	if err != nil {
		return nil, nil, err
	}
	tree := map[string]github.TreeEntry{}
	add := func(prefix string, entries []github.TreeEntry) {
		for _, e := range entries {
			e.Path = prefix + e.Path
			tree[e.Path] = e
		}
	}
	add("", top)
	var dotGitHub, docsDir []github.TreeEntry
	for _, e := range top {
		if e.Type != "tree" || e.Path != ".github" && e.Path != root {
			continue
		}
		sub, err := gh.Tree(ctx, owner, name, e.SHA, e.Path == root)
		if err != nil {
			return nil, nil, err
		}
		add(e.Path+"/", sub)
		if e.Path == root {
			docsDir = sub
		} else {
			dotGitHub = sub
		}
	}
	var out []file
	for _, loc := range []struct {
		dir     string
		entries []github.TreeEntry
	}{{".github/", dotGitHub}, {"", top}, {root + "/", docsDir}} {
		if r, ok := readme(loc.entries); ok {
			out = append(out, file{path: loc.dir + r.Path, entry: r, readme: true})
			break
		}
	}
	var docs []file
	for _, e := range docsDir {
		ext := strings.ToLower(path.Ext(e.Path))
		if p := root + "/" + e.Path; e.Type == "blob" && !e.Link() && (ext == ".md" || ext == ".markdown") && (len(out) == 0 || out[0].path != p) {
			docs = append(docs, file{path: p, entry: e})
		}
	}
	slices.SortFunc(docs, func(a, b file) int { return strings.Compare(a.path, b.path) })
	return append(out, docs[:min(len(docs), maxDocs)]...), tree, nil
}

// moduleReadmes are the README.md files beside a build file below the root (not in docs/ or a hidden directory), shallow first, at most
// maxModules: each module's own README. The recursive tree is the one manifests reads, so it is usually answered from the ETag cache.
func moduleReadmes(ctx context.Context, gh GitHub, owner, name string) ([]file, error) {
	keep := func(dir string) bool {
		segs := strings.Split(dir, "/")
		return len(segs) <= maxModuleDeep && segs[0] != root && !slices.ContainsFunc(segs, func(s string) bool {
			return strings.HasPrefix(s, ".") || s == "node_modules" || s == "vendor" || s == "testdata" || s == "fixtures"
		})
	}
	entries, err := gh.FilesWhere(ctx, owner, name, keep, func(p string) bool { return path.Base(p) == "README.md" || buildfile.Is(p) })
	if err != nil {
		return nil, err
	}
	built := map[string]bool{}
	for _, e := range entries {
		if buildfile.Is(e.Path) {
			built[buildfile.Dir(e.Path)] = true
		}
	}
	var out []file
	for _, e := range entries {
		if dir := path.Dir(e.Path); dir != "." && path.Base(e.Path) == "README.md" && built[dir] && !e.Link() {
			out = append(out, file{path: e.Path, entry: e, module: true})
		}
	}
	slices.SortFunc(out, func(a, b file) int {
		return cmp.Or(cmp.Compare(strings.Count(a.path, "/"), strings.Count(b.path, "/")), strings.Compare(a.path, b.path))
	})
	return out[:min(len(out), maxModules)], nil
}

// resolveImages sets the blob of every repository image at HEAD, on every run, so a changed image shows without a changed document. Images
// outside what list read are looked up in the recursive tree of their top-level directory, for at most maxImageDirs directories.
func resolveImages(ctx context.Context, gh GitHub, owner, name string, tree map[string]github.TreeEntry, docs []record) error {
	var dirs []string
	for _, r := range docs {
		for _, img := range r.Images {
			top, _, nested := strings.Cut(img.Path, "/")
			if _, known := tree[img.Path]; !known && nested && tree[top].Type == "tree" && !slices.Contains(dirs, top) {
				dirs = append(dirs, top)
			}
		}
	}
	slices.Sort(dirs)
	for _, dir := range dirs[:min(len(dirs), maxImageDirs)] {
		sub, err := gh.Tree(ctx, owner, name, tree[dir].SHA, true)
		if err != nil {
			return err
		}
		for _, e := range sub {
			e.Path = dir + "/" + e.Path
			tree[e.Path] = e
		}
	}
	for i := range docs {
		docs[i].Images = slices.Clone(docs[i].Images)
		for j, img := range docs[i].Images {
			e, ok := tree[img.Path]
			docs[i].Images[j].BlobSHA = ""
			if ok && img.Path != "" && e.Type == "blob" && !e.Link() && e.Size <= maxImageBytes {
				docs[i].Images[j].BlobSHA = e.SHA
			}
		}
	}
	return nil
}

// readme picks the README among the direct entries of one tree: README.md first, then by name. A symbolic link is no README: its
// blob is the path it points to.
func readme(entries []github.TreeEntry) (github.TreeEntry, bool) {
	var found []github.TreeEntry
	for _, e := range entries {
		if e.Type == "blob" && !e.Link() && !strings.Contains(e.Path, "/") && readmeName.MatchString(e.Path) {
			found = append(found, e)
		}
	}
	if len(found) == 0 {
		return github.TreeEntry{}, false
	}
	slices.SortFunc(found, func(a, b github.TreeEntry) int {
		if am, bm := strings.EqualFold(a.Path, "README.md"), strings.EqualFold(b.Path, "README.md"); am != bm {
			if am {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Path, b.Path)
	})
	return found[0], true
}

// publish sanitises the stored HTML again (the store is untrusted) and sets the repository's documents.
func (d *Docs) publish(b *snapshot.Builder, it store.Item, fresh snapshot.Freshness) {
	p := decode(it.Payload)
	docs := make([]Doc, 0, len(p.Docs))
	for _, r := range p.Docs {
		h, err := d.pipe.policy.Sanitize([]byte(r.HTML))
		if err != nil {
			h = safehtml.SafeHTML{}
		}
		docs = append(docs, Doc{Path: r.Path, README: r.README, Title: r.Title, Description: r.Description, Order: r.Order,
			Hidden: r.Hidden, Module: r.Module, Format: r.Format, HTML: h, Source: r.Source, TOC: r.TOC, BlobSHA: r.BlobSHA, Truncated: r.Truncated, State: r.State,
			Images: r.Images})
	}
	b.UpdateRepo(it.Repo, func(e *snapshot.RepoEntry) { facet.Set(e, docs, fresh) })
}
