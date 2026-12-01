package github

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"path"

	"github.com/cantara/source-code-portal/internal/lib/jsonstream"
)

const (
	maxWalk = 100  // tree calls a walk of a truncated tree makes at most
	maxPath = 4096 // bytes of an entry's path kept; Git allows no longer one on most hosts
)

// Files returns the blobs of the default branch in the directories keep admits: the root always, another directory when keep
// admits its path (keep sees every directory's whole path, so it rules on its parents too). It reads the recursive tree as a
// stream and keeps only those entries, so a repository of any size costs the memory of what is kept. A tree GitHub truncated (past
// 100,000 entries or 7 MB) is read again directory by directory, shallow ones first, at most maxWalk calls: a directory GitHub answers
// with an error of its own and what the walk did not reach are left out; the job's end, its rate floor, the rate limit or the
// credential ends the walk with that error, never a partial list.
func (s *Source) Files(ctx context.Context, owner, name string, keep func(dir string) bool) ([]TreeEntry, error) {
	return s.FilesWhere(ctx, owner, name, keep, nil)
}

// FilesWhere is Files keeping only the blobs file admits by their whole path (every blob when file is nil), so a search of deep
// directories for a few kinds of file holds only those.
func (s *Source) FilesWhere(ctx context.Context, owner, name string, keep, file func(string) bool) ([]TreeEntry, error) {
	wanted := func(e TreeEntry) bool {
		return e.Type == "blob" && (path.Dir(e.Path) == "." || keep(path.Dir(e.Path))) && (file == nil || file(e.Path))
	}
	entries, truncated, err := s.readTree(ctx, owner, name, "HEAD", true, wanted)
	if err != nil || !truncated {
		return entries, err
	}
	s.log.Info("tree truncated: walking it", "repo", owner+"/"+name)
	return s.walk(ctx, owner, name, keep, file)
}

// walk reads the tree level by level from the root, entering the directories keep admits.
func (s *Source) walk(ctx context.Context, owner, name string, keep, file func(string) bool) ([]TreeEntry, error) {
	type dir struct{ ref, path string }
	var out []TreeEntry
	queue := []dir{{"HEAD", ""}}
	for calls := 0; len(queue) > 0 && calls < maxWalk; calls++ {
		d := queue[0]
		queue = queue[1:]
		entries, _, err := s.readTree(ctx, owner, name, d.ref, false, func(TreeEntry) bool { return true })
		if err != nil {
			if d.ref == "HEAD" {
				return nil, err
			}
			// What ends the whole job (its end, its rate floor, the limit, the credential) ends the walk: a partial list is never
			// returned as the whole. A directory GitHub answers with an error of its own is left out.
			var e *Error
			if ctx.Err() != nil || !errors.As(err, &e) || e.Kind == RateLimited || e.Kind == Auth {
				return nil, err
			}
			continue
		}
		for _, e := range entries {
			e.Path = path.Join(d.path, e.Path)
			switch {
			case e.Type == "blob" && (file == nil || file(e.Path)):
				out = append(out, e)
			case e.Type == "tree" && keep(e.Path):
				queue = append(queue, dir{e.SHA, e.Path})
			}
		}
	}
	return out, nil
}

// readTree reads one tree, keeping the entries want admits, and reports whether GitHub truncated it.
func (s *Source) readTree(ctx context.Context, owner, name, ref string, recursive bool, want func(TreeEntry) bool) ([]TreeEntry, bool, error) {
	c, err := s.client(ctx, owner, name)
	if err != nil {
		return nil, false, err
	}
	u := "repos/" + url.PathEscape(owner) + "/" + url.PathEscape(name) + "/git/trees/" + url.PathEscape(ref)
	if recursive {
		u += "?recursive=1"
	}
	req, err := c.NewRequest(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, false, err
	}
	resp, err := c.BareDo(req)
	if resp != nil {
		defer func() { _ = resp.Body.Close() }()
	}
	if err != nil {
		return nil, false, classify(resp, err)
	}
	entries, truncated, err := decodeTree(resp.Body, want)
	switch {
	case errors.Is(err, jsonstream.ErrSyntax):
		return nil, false, classify(resp, err) // a 200 that is not JSON: malformed
	case err != nil:
		return nil, false, &Error{Kind: Transient, Code: "transient", Err: err} // the connection broke mid-answer
	}
	return entries, truncated, nil
}

// decodeTree reads GitHub's tree answer: per entry its path, type, SHA and size, and the truncated flag; the rest streams by.
func decodeTree(body io.Reader, want func(TreeEntry) bool) ([]TreeEntry, bool, error) {
	d := jsonstream.New(body)
	var out []TreeEntry
	truncated := false
	err := d.Object(func(key string) (err error) {
		switch key {
		case "truncated":
			truncated, err = d.Bool()
			return err
		case "tree":
			return d.Array(func() error {
				var e TreeEntry
				err := d.Object(func(key string) (err error) {
					switch key {
					case "path":
						e.Path, err = d.String(maxPath)
					case "type":
						e.Type, err = d.String(16)
					case "sha":
						e.SHA, err = d.String(64)
					case "size":
						e.Size, err = d.Int()
					case "mode":
						e.Mode, err = d.String(8)
					default:
						err = d.Skip()
					}
					return err
				})
				if err == nil && e.Path != "" && want(e) {
					out = append(out, e)
				}
				return err
			})
		}
		return d.Skip()
	})
	return out, truncated, err
}
