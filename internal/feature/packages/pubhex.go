package packages

import (
	"cmp"
	"context"
	"errors"
	"io"
	"net/url"
	"path"
	"regexp"
	"time"

	"go.yaml.in/yaml/v4"

	"github.com/cantara/source-code-portal/internal/lib/jsonstream"
)

const (
	pubDev    = "https://pub.dev/"
	pubBrowse = "https://pub.dev/packages/"
	hexPM     = "https://hex.pm/"
	hexBrowse = "https://hex.pm/packages/"
)

var (
	pubName    = regexp.MustCompile(`^[a-z_][a-z0-9_]{0,63}$`)
	mixAppName = regexp.MustCompile(`\bapp\s*:\s*:([a-z_][a-z0-9_]{0,63})\b`)
	mixPackage = regexp.MustCompile(`\bpackage\s*:`)
	hexName    = regexp.MustCompile(`\bpackage\s*:[^\]]{0,1000}?\bname\s*:\s*"([a-z_][a-z0-9_]{0,63})"`)
)

// PubDev is the provider of Dart and Flutter packages: pubspec.yaml names the package (publish_to: none keeps it out); pub.dev's
// API, and a configured pub server's (the same API), says its newest release and when.
type PubDev struct {
	API string // pub.dev's root; pub.dev when empty
}

// Ecosystem is "pub".
func (PubDev) Ecosystem() string { return "pub" }

// Wants reports whether path is a pubspec.yaml.
func (PubDev) Wants(p string) bool { return path.Base(p) == "pubspec.yaml" }

// Coordinates reads each pubspec.yaml that publishes: a name, and no publish_to: none.
func (PubDev) Coordinates(files []File) []Coordinate {
	var out []Coordinate
	for _, f := range files {
		var p struct {
			Name      string `yaml:"name"`
			PublishTo string `yaml:"publish_to"`
		}
		if yaml.Unmarshal(f.Content, &p) != nil || !pubName.MatchString(p.Name) || p.Name == "_" || p.PublishTo == "none" {
			continue
		}
		out = append(out, Coordinate{Ecosystem: "pub", Name: p.Name, Path: f.Path})
	}
	return out
}

// Latest asks the configured pub servers, then pub.dev.
func (p PubDev) Latest(ctx context.Context, l *Lookup, c Coordinate) (*Version, error) {
	roots := []string{}
	for _, r := range l.Configured("pub") {
		roots = append(roots, r.URL)
	}
	if l.Public() {
		roots = append(roots, cmp.Or(p.API, pubDev))
	}
	return first(roots, func(root string) (*Version, error) { return p.package_(ctx, l, root, c.Name) })
}

// package_ reads a pub server's package document: its latest version and when it was published.
func (p PubDev) package_(ctx context.Context, l *Lookup, root, name string) (*Version, error) {
	var v, at string
	err := l.Get(ctx, root+"api/packages/"+url.PathEscape(name), "application/vnd.pub.v2+json", func(r io.Reader) error {
		d := jsonstream.New(r)
		return d.Object(func(key string) error {
			if key != "latest" {
				return d.Skip()
			}
			return d.Object(func(k string) (err error) {
				switch k {
				case "version":
					v, err = d.String(100)
				case "published":
					at, err = d.String(64)
				default:
					err = d.Skip()
				}
				return err
			})
		})
	})
	if err != nil {
		return nil, err
	}
	if v == "" {
		return nil, ErrNotFound
	}
	out := &Version{Version: v, Registry: l.Name(root)}
	if root == cmp.Or(p.API, pubDev) {
		out.Registry, out.URL = "pub.dev", pubBrowse+name+"/versions/"+url.PathEscape(v)
	}
	if t, err := time.Parse(time.RFC3339, at); err == nil {
		out.Published = t.UTC()
	}
	return out, nil
}

// Hex is the provider of Elixir and Erlang packages: a mix.exs with a package section names the package (its name, else the
// application's); Hex's API, and a configured Hex server's (the same API), says its newest stable release and when.
type Hex struct {
	API string // hex.pm's root; hex.pm when empty
}

// Ecosystem is "hex".
func (Hex) Ecosystem() string { return "hex" }

// Wants reports whether path is a mix.exs.
func (Hex) Wants(p string) bool { return path.Base(p) == "mix.exs" }

// Coordinates reads each mix.exs that has a package section, read as text: it is Elixir code, never run.
func (Hex) Coordinates(files []File) []Coordinate {
	var out []Coordinate
	for _, f := range files {
		app := mixAppName.FindSubmatch(f.Content)
		if app == nil || !mixPackage.Match(f.Content) {
			continue
		}
		n := string(app[1])
		if m := hexName.FindSubmatch(f.Content); m != nil {
			n = string(m[1])
		}
		out = append(out, Coordinate{Ecosystem: "hex", Name: n, Path: f.Path})
	}
	return out
}

// Latest asks the configured Hex servers, then hex.pm.
func (h Hex) Latest(ctx context.Context, l *Lookup, c Coordinate) (*Version, error) {
	roots := []string{}
	for _, r := range l.Configured("hex") {
		roots = append(roots, r.URL)
	}
	if l.Public() {
		roots = append(roots, cmp.Or(h.API, hexPM))
	}
	return first(roots, func(root string) (*Version, error) { return h.package_(ctx, l, root, c.Name) })
}

// package_ reads a Hex server's package document: its newest stable version and when that release was made.
func (h Hex) package_(ctx context.Context, l *Lookup, root, name string) (*Version, error) {
	var v string
	inserted := map[string]string{}
	err := l.Get(ctx, root+"api/packages/"+url.PathEscape(name), "application/json", func(r io.Reader) error {
		d := jsonstream.New(r)
		return d.Object(func(key string) (err error) {
			switch key {
			case "latest_stable_version":
				v, err = d.String(100)
			case "releases":
				err = d.Array(func() error {
					var rv, at string
					err := d.Object(func(k string) (err error) {
						switch k {
						case "version":
							rv, err = d.String(100)
						case "inserted_at":
							at, err = d.String(64)
						default:
							err = d.Skip()
						}
						return err
					})
					if rv != "" && len(inserted) < maxVersions {
						inserted[rv] = at
					}
					return err
				})
			default:
				err = d.Skip()
			}
			return err
		})
	})
	if err != nil {
		return nil, err
	}
	if v == "" {
		return nil, ErrNotFound
	}
	out := &Version{Version: v, Registry: l.Name(root)}
	if root == cmp.Or(h.API, hexPM) {
		out.Registry, out.URL = "hex.pm", hexBrowse+name+"/"+url.PathEscape(v)
	}
	if t, err := time.Parse(time.RFC3339, inserted[v]); err == nil {
		out.Published = t.UTC()
	}
	return out, nil
}

// first asks each root in order: the first release found, else the first failure (none when every root said not found).
func first(roots []string, ask func(root string) (*Version, error)) (*Version, error) {
	var failed error
	for _, root := range distinct(roots) {
		v, err := ask(root)
		switch {
		case errors.Is(err, ErrNotFound):
			continue
		case err != nil:
			failed = cmp.Or(failed, err)
			continue
		}
		return v, nil
	}
	return nil, failed
}
