package docs

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"path"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/cantara/source-code-portal/internal/lib/safehtml"
	"github.com/cantara/source-code-portal/internal/platform/github"
	"github.com/cantara/source-code-portal/internal/platform/snapshot"
	"github.com/cantara/source-code-portal/internal/platform/store"
	"github.com/cantara/source-code-portal/internal/platform/sync"
)

// repo is a fake repository: files by path, blob SHA = the content itself, prefixed.
type repo struct {
	files map[string]string
	links map[string]bool // the paths that are symbolic links: their content is the target's path
	err   error
	blobs int
}

// mode is a file's git mode in the fake's trees.
func (r *repo) mode(p string) string {
	if r.links[p] {
		return "120000"
	}
	return "100644"
}

func (r *repo) Tree(_ context.Context, _, _, ref string, recursive bool) ([]github.TreeEntry, error) {
	if r.err != nil {
		return nil, r.err
	}
	dir := ""
	if ref != "HEAD" {
		dir = strings.TrimPrefix(ref, "tree:")
	}
	seen := map[string]bool{}
	var out []github.TreeEntry
	for _, p := range slices.Sorted(func(yield func(string) bool) {
		for p := range r.files {
			if !yield(p) {
				return
			}
		}
	}) {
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
		out = append(out, github.TreeEntry{Path: rest, Type: "blob", SHA: "blob:" + r.files[p], Size: int64(len(r.files[p])), Mode: r.mode(p)})
	}
	return out, nil
}

func (r *repo) FilesWhere(_ context.Context, _, _ string, keep, file func(string) bool) ([]github.TreeEntry, error) {
	if r.err != nil {
		return nil, r.err
	}
	var out []github.TreeEntry
	for p, c := range r.files {
		if dir := path.Dir(p); (dir == "." || keep(dir)) && file(p) {
			out = append(out, github.TreeEntry{Path: p, Type: "blob", SHA: "blob:" + c, Size: int64(len(c)), Mode: r.mode(p)})
		}
	}
	return out, nil
}

func (r *repo) Blob(_ context.Context, _, _, sha string) ([]byte, error) {
	r.blobs++
	return []byte(strings.TrimPrefix(sha, "blob:")), nil
}

func (r *repo) WebURL() string { return "https://github.com/" }

func run(t *testing.T, d *Docs, prev store.Item) (sync.Result, payload) {
	t.Helper()
	res, err := d.Spec().Run(t.Context(), sync.Job{Key: Kind + "/acme/x", Source: "gh", Repo: "acme/x", Prev: prev})
	if err != nil {
		t.Fatal(err)
	}
	return res, decode(res.Payload)
}

func paths(p payload) string {
	var out []string
	for _, r := range p.Docs {
		out = append(out, r.Path)
	}
	return strings.Join(out, ",")
}

// A symbolic link is no document: a README that links to docs/README.md gives way to it, a docs/index.md that links to the README is
// left out, and a module's README that links to the root's is not its module's README.
func TestSymlinksAreNoDocuments(t *testing.T) {
	r := &repo{files: map[string]string{
		"README.md":          "docs/README.md",
		"docs/README.md":     "# The real one\n\nIts text.\n",
		"docs/index.md":      "../README.md",
		"docs/guide.md":      "# Guide\n",
		"lib/pom.xml":        "<project/>",
		"lib/README.md":      "../README.md",
		"tools/package.json": "{}",
		"tools/README.md":    "# Tools\n",
	}, links: map[string]bool{"README.md": true, "docs/index.md": true, "lib/README.md": true}}
	res, p := run(t, New(map[string]GitHub{"gh": r}, safehtml.New()), store.Item{})
	if res.State != snapshot.StateOK {
		t.Fatal(res.State)
	}
	for _, d := range p.Docs {
		if d.Path == "README.md" || d.Path == "docs/index.md" || d.Path == "lib/README.md" {
			t.Errorf("a symbolic link was read as a document: %s %s", d.Path, d.HTML)
		}
	}
	if len(p.Docs) == 0 || !p.Docs[0].README || p.Docs[0].Path != "docs/README.md" || !strings.Contains(p.Docs[0].HTML, "Its text.") {
		t.Errorf("the README is not the file the link points to: %s", paths(p))
	}
}

func TestJob(t *testing.T) {
	r := &repo{files: map[string]string{
		"README.md":            "# X\n\nSee [setup](docs/setup.md).\n",
		"readme.txt":           "older",
		".github/CONTRIBUTING": "c",
		"docs/setup.md":        "---\norder: 1\n---\n# Setup\n",
		"docs/a/deep.markdown": "# Deep\n",
		"docs/b.md":            "---\nhidden: true\n---\n# B\n",
		"docs/image.png":       "png",
		"src/main.go":          "package main",
	}}
	d := New(map[string]GitHub{"gh": r}, safehtml.New())
	res, p := run(t, d, store.Item{})
	if res.State != snapshot.StateOK || paths(p) != "README.md,docs/setup.md,docs/a/deep.markdown,docs/b.md" || r.blobs != 4 {
		t.Fatalf("first run: %s, %s, %d blobs", res.State, paths(p), r.blobs)
	}
	if !strings.Contains(p.Docs[0].HTML, `href="/repos/acme/x/docs/docs/setup"`) || !p.Docs[0].README || !p.Docs[3].Hidden {
		t.Errorf("docs = %+v", p.Docs)
	}

	prev := store.Item{State: res.State, ContentSHA: res.ContentSHA, Payload: res.Payload}
	if again, _ := run(t, d, prev); !again.Unchanged || r.blobs != 4 {
		t.Errorf("unchanged repository: Unchanged %v, %d blobs", again.Unchanged, r.blobs)
	}

	r.files["docs/new.md"] = "# New\n" // the index changes: everything renders again from the stored source, one fetch
	res, p = run(t, d, prev)
	if res.Unchanged || r.blobs != 5 || len(p.Docs) != 5 {
		t.Errorf("new document: %d blobs, %s", r.blobs, paths(p))
	}

	r.files[".github/README.md"] = "# From .github\n"
	if _, p = run(t, d, prev); p.Docs[0].Path != ".github/README.md" {
		t.Errorf(".github/ README does not win: %s", paths(p))
	}

	r.files["docs/huge.md"] = strings.Repeat("x", maxFileBytes+1)
	blobs := r.blobs
	_, p = run(t, d, prev)
	i := slices.IndexFunc(p.Docs, func(r record) bool { return path.Base(r.Path) == "huge.md" })
	if i < 0 || p.Docs[i].State != snapshot.StateTooLarge || r.blobs-blobs > 6 {
		t.Errorf("huge: %+v", p.Docs)
	}

	for name, tc := range map[string]struct {
		err   error
		state snapshot.State
	}{
		"empty":     {&github.Error{Kind: github.NotFound, Code: "empty", Err: errors.New("409")}, snapshot.StateNoContent},
		"not found": {&github.Error{Kind: github.NotFound, Code: "not_found", Err: errors.New("404")}, snapshot.StateNotFound},
	} {
		r := &repo{err: tc.err}
		if res, _ := run(t, New(map[string]GitHub{"gh": r}, safehtml.New()), store.Item{}); res.State != tc.state {
			t.Errorf("%s: %s", name, res.State)
		}
	}
	if res, _ := run(t, New(map[string]GitHub{"gh": &repo{files: map[string]string{"x.go": "x"}}}, safehtml.New()), store.Item{}); res.State != snapshot.StateNotFound {
		t.Errorf("no documents: %s", res.State)
	}
}

func TestPublishSanitisesStoredHTML(t *testing.T) {
	d := New(nil, safehtml.New())
	b, _ := json.Marshal(payload{Schema: payloadSchema, Docs: []record{{Path: "README.md", HTML: `<p>x<script>alert(1)</script></p>`, State: snapshot.StateOK}}})
	p := snapshot.NewPublisher(time.Hour, time.Hour, slog.New(slog.DiscardHandler))
	p.Update(func(bd *snapshot.Builder) {
		bd.ReplaceSource("gh", []*snapshot.RepoEntry{{Repo: snapshot.Repo{ID: snapshot.RepoID{Source: "gh", GitHubID: 1}, Owner: "acme", Name: "x"}}},
			nil, snapshot.SourceStatus{ID: "gh"})
		d.publish(bd, store.Item{Repo: "acme/x", State: snapshot.StateOK, Payload: b}, snapshot.Freshness{})
	})
	p.Flush()
	if docs, _ := Of(p.Current().Repos["acme/x"]); len(docs) != 1 || docs[0].HTML.String() != "<p>x</p>" {
		t.Errorf("published = %+v", docs)
	}
}

func TestImagesFollowTheTree(t *testing.T) {
	r := &repo{files: map[string]string{
		"README.md":       "![logo](assets/logo.png) ![badge](https://img.example/b.svg) ![gone](missing.png) ![big](big.png)\n",
		"assets/logo.png": "png1",
		"big.png":         strings.Repeat("x", maxImageBytes+1),
	}}
	d := New(map[string]GitHub{"gh": r}, safehtml.New())
	res, p := run(t, d, store.Item{})
	imgs := p.Docs[0].Images
	byPath := map[string]Image{}
	for _, img := range imgs {
		byPath[img.Path+img.URL] = img
		if !strings.Contains(p.Docs[0].HTML, `src="/images/acme/x/`+img.ID+`"`) {
			t.Errorf("the HTML does not show %+v", img)
		}
	}
	if len(imgs) != 4 || byPath["assets/logo.png"].BlobSHA != "blob:png1" || byPath["missing.png"].BlobSHA != "" ||
		byPath["big.png"].BlobSHA != "" || byPath["https://img.example/b.svg"].BlobSHA != "" {
		t.Fatalf("images = %+v", imgs)
	}

	r.files["assets/logo.png"] = "png2" // a changed image, the same README: no new render, a new blob
	blobs := r.blobs
	prev := store.Item{State: res.State, ContentSHA: res.ContentSHA, Payload: res.Payload}
	res, p = run(t, d, prev)
	if res.Unchanged || r.blobs != blobs {
		t.Errorf("changed image: Unchanged %v, %d blob fetches", res.Unchanged, r.blobs-blobs)
	}
	for _, img := range p.Docs[0].Images {
		if img.Path == "assets/logo.png" && img.BlobSHA != "blob:png2" {
			t.Errorf("the image keeps its old blob: %+v", img)
		}
	}
}

// TestNotes: a release's notes are rendered for a page that is not a document: headings are bold paragraphs, images their alt text,
// links go to the repository on GitHub, and nothing unsafe passes.
func TestNotes(t *testing.T) {
	d := New(map[string]GitHub{"gh": &repo{}}, safehtml.New())
	e := &snapshot.RepoEntry{Repo: snapshot.Repo{ID: snapshot.RepoID{Source: "gh", GitHubID: 1}, Owner: "acme", Name: "x"}}
	h := d.Notes(e, "# Big\n\n## What's new\n\n- **faster** [PR](https://github.com/acme/x/pull/3), [file](src/a.go)\n\n![shot](https://e.org/a.png)\n\n<script>alert(1)</script>\n<img src=x onerror=y>\n").String()
	for _, want := range []string{"<p><strong>Big</strong></p>", "<p><strong>What&#39;s new</strong></p>", "<strong>faster</strong>",
		`href="https://github.com/acme/x/blob/HEAD/src/a.go"`, "shot"} {
		if !strings.Contains(h, want) {
			t.Errorf("missing %s in %s", want, h)
		}
	}
	for _, bad := range []string{"<h1", "<h2", "<img", "<script", "onerror", "/images/"} {
		if strings.Contains(h, bad) {
			t.Errorf("holds %s in %s", bad, h)
		}
	}
}

func TestModuleReadmes(t *testing.T) {
	r := &repo{files: map[string]string{
		"README.md":               "# Root\n",
		"Cargo.toml":              "[workspace]\n",
		"crates/a/Cargo.toml":     "[package]\n",
		"crates/a/README.md":      "# Crate a\n\n![logo](img/logo.png) [b](../b/README.md)\n",
		"crates/a/img/logo.png":   "png",
		"notes/README.md":         "# Not a module\n",
		"docs/guide/README.md":    "# Guide\n",
		"docs/guide/package.json": "{}",
		".hidden/x/README.md":     "# Hidden\n",
		".hidden/x/package.json":  "{}",
	}}
	_, p := run(t, New(map[string]GitHub{"gh": r}, safehtml.New()), store.Item{})
	var mods []string
	for _, d := range p.Docs {
		if d.Module {
			mods = append(mods, d.Path)
			if !d.Hidden || d.Title != "Crate a" || len(d.Images) != 1 || d.Images[0].Path != "crates/a/img/logo.png" {
				t.Errorf("module README %+v", d)
			}
		}
	}
	if !slices.Equal(mods, []string{"crates/a/README.md"}) {
		t.Errorf("module READMEs %v", mods)
	}
}
