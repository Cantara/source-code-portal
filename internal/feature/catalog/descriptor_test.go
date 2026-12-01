package catalog

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/cantara/source-code-portal/internal/platform/snapshot"
	"github.com/cantara/source-code-portal/internal/platform/store"
	"github.com/cantara/source-code-portal/internal/platform/sync"
)

func codes(d Descriptor) []string {
	var out []string
	for _, p := range d.Problems {
		out = append(out, p.Code+p.Pointer)
	}
	return out
}

func TestParseDescriptor(t *testing.T) {
	full := `schema: 1
title: Whydah SSO
description: Single sign-on
lifecycle: production
owners: ["@cantara", "@cantara/whydah", "nobody"]
tags: [iam, iam, Bad_Tag]
links:
  - {title: Docs, url: "https://wiki.cantara.no/whydah"}
  - {title: Plain, url: "http://insecure.example"}
colour: blue
`
	d := ParseDescriptor([]byte(full))
	if !d.Present || d.Title != "Whydah SSO" || d.Lifecycle != "production" || !slices.Equal(d.Owners, []string{"@cantara", "@cantara/whydah"}) ||
		!slices.Equal(d.Tags, []string{"iam"}) || len(d.Links) != 1 || d.Links[0].URL != "https://wiki.cantara.no/whydah" {
		t.Errorf("descriptor = %+v", d)
	}
	if got := codes(d); !slices.Equal(got, []string{"field.invalid/owners/2", "field.invalid/tags/2", "field.invalid/links/1", "field.unknown/colour"}) {
		t.Errorf("problems = %v", got)
	}

	rejected := map[string]string{
		"too large":     "schema: 1\ntitle: " + strings.Repeat("x", maxDescriptorBytes),
		"syntax":        "schema: [1\n",
		"empty":         "",
		"two documents": "schema: 1\n---\nschema: 1\n",
		"anchor":        "schema: 1\na: &x [1]\nb: *x\n",
		"merge":         "schema: 1\nbase: {title: x}\nother:\n  <<: {title: y}\n",
		"not a mapping": "- schema\n",
		"no schema":     "title: x\n",
		"schema 2":      "schema: 2\n",
		"deep":          "schema: 1\nx: " + strings.Repeat("[", 40) + strings.Repeat("]", 40) + "\n",
		"not utf-8":     "schema: 1\ntitle: \xff\n",
	}
	for name, doc := range rejected {
		if d := ParseDescriptor([]byte(doc)); d.Present || len(d.Problems) != 1 {
			t.Errorf("%s: %+v, want one problem and no descriptor", name, d)
		}
	}

	if d := ParseDescriptor([]byte("schema: 1\ntitle: \"\"\nlifecycle: retired\ndescription: [x]\n")); d.Title != "" || d.Lifecycle != "" ||
		len(d.Problems) != 3 {
		t.Errorf("invalid fields: %+v", d)
	}
}

func FuzzParseDescriptor(f *testing.F) {
	for _, s := range []string{"schema: 1\ntitle: x\n", "a: &a [*a]\n", "schema: 1\nlinks: [{title: t, url: 'https://x'}]\n",
		"schema: 1\nmodules:\n  clients/*: {role: bridge-client, uses: [bridge]}\n"} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		d := ParseDescriptor(b)
		if !d.Present && len(d.Problems) != 1 {
			t.Fatalf("a rejected document has %d problems", len(d.Problems))
		}
		if len(d.Owners) > maxListItems || len(d.Tags) > maxListItems || len(d.Links) > maxListItems || len(d.Modules) > maxModuleHints {
			t.Fatal("list over its cap")
		}
		for _, h := range d.Modules {
			if h.Pattern == "" || len(h.Uses) > maxListItems || strings.Contains("/"+h.Pattern+"/", "/../") {
				t.Fatalf("a module hint out of its bounds: %+v", h)
			}
		}
	})
}

func TestDescriptorJob(t *testing.T) {
	l := &lister{repos: map[string][]snapshot.Repo{"acme": {pub(1, "a")}}, files: map[string]string{
		"scp.yaml":         "schema: 1\ntitle: Root\n",
		".github/scp.yaml": "schema: 1\ntitle: Dotgithub\n",
	}}
	c := newCatalog(t, l)
	spec := c.DescriptorSpec()
	job := sync.Job{Key: DescriptorKind + "/acme/a", Source: "gh", Repo: "acme/a"}
	res, err := spec.Run(t.Context(), job)
	if err != nil || res.State != snapshot.StateOK || !strings.Contains(string(res.Payload), "Dotgithub") {
		t.Fatalf("first run = %+v, %v", res, err)
	}
	job.Prev = store.Item{Repo: "acme/a", State: res.State, ContentSHA: res.ContentSHA, Payload: res.Payload}
	if again, _ := spec.Run(t.Context(), job); !again.Unchanged {
		t.Error("same blob SHA is not Unchanged")
	}

	l.files[".github/scp.yml"] = "schema: 1\n"
	if res, _ := spec.Run(t.Context(), job); res.State != snapshot.StateNotFound || !strings.Contains(string(res.Payload), "descriptor.ambiguous") {
		t.Errorf("ambiguous = %+v", res)
	}
	delete(l.files, ".github/scp.yml")
	delete(l.files, ".github/scp.yaml")
	res, _ = spec.Run(t.Context(), job)
	if !strings.Contains(string(res.Payload), "Root") {
		t.Errorf("root fallback = %s", res.Payload)
	}

	p := snapshot.NewPublisher(time.Hour, time.Hour, slog.New(slog.DiscardHandler))
	p.Update(func(b *snapshot.Builder) {
		b.ReplaceSource("gh", []*snapshot.RepoEntry{{Repo: pub(1, "a")}}, nil, snapshot.SourceStatus{ID: "gh"})
		spec.Publish(b, store.Item{Repo: "acme/a", State: res.State, Payload: res.Payload}, snapshot.Freshness{State: res.State})
	})
	p.Flush()
	if d, _ := DescriptorOf(p.Current().Repos["acme/a"]); !d.Present || d.Title != "Root" || d.File != "scp.yaml" {
		t.Errorf("published descriptor = %+v", d)
	}
}

func TestParseModuleHints(t *testing.T) {
	doc := `schema: 1
modules:
  clients/*:
    role: bridge-client
    uses: [rawdata-bridge, rawdata-bridge]
  site: {role: docs}
  /abs: {role: docs}
  ../up: {role: docs}
  tools/x: {role: wizard}
  tools/y: {owner: me}
  tools/z: docs
  tools/w: {}
  tools/v: {uses: []}
  tools/u: {uses: ["/etc"]}
`
	d := ParseDescriptor([]byte(doc))
	want := []ModuleHint{{Pattern: "clients/*", Role: "bridge-client", Uses: []string{"rawdata-bridge"}}, {Pattern: "site", Role: "docs"}}
	if !slices.EqualFunc(d.Modules, want, func(a, b ModuleHint) bool {
		return a.Pattern == b.Pattern && a.Role == b.Role && slices.Equal(a.Uses, b.Uses)
	}) {
		t.Errorf("modules = %+v, want %+v", d.Modules, want)
	}
	// Each bad entry is a problem of its own; its neighbours are kept.
	if got := codes(d); !slices.Equal(got, []string{"field.invalid/modules/~1abs", "field.invalid/modules/..~1up",
		"field.invalid/modules/tools~1x", "field.invalid/modules/tools~1y", "field.invalid/modules/tools~1z",
		"field.invalid/modules/tools~1w", "field.invalid/modules/tools~1v", "field.invalid/modules/tools~1u"}) {
		t.Errorf("problems = %v", got)
	}
	if d := ParseDescriptor([]byte("schema: 1\nmodules: [a]\n")); len(d.Modules) != 0 || !slices.Equal(codes(d), []string{"field.invalid/modules"}) {
		t.Errorf("modules as a list: %+v", d)
	}
	var many strings.Builder
	many.WriteString("schema: 1\nmodules:\n")
	for i := range maxModuleHints + 5 {
		fmt.Fprintf(&many, "  m%d: {role: docs}\n", i)
	}
	if d := ParseDescriptor([]byte(many.String())); len(d.Modules) != maxModuleHints || len(d.Problems) != 1 {
		t.Errorf("past %d entries: %d kept, problems %v", maxModuleHints, len(d.Modules), codes(d))
	}
}

func TestDescriptorReadAgainByANewParser(t *testing.T) {
	l := &lister{repos: map[string][]snapshot.Repo{"acme": {pub(1, "a")}}, files: map[string]string{
		"scp.yaml": "schema: 1\nmodules:\n  clients/*: {uses: [bridge]}\n",
	}}
	spec := newCatalog(t, l).DescriptorSpec()
	job := sync.Job{Key: DescriptorKind + "/acme/a", Source: "gh", Repo: "acme/a"}
	res, err := spec.Run(t.Context(), job)
	if err != nil || res.State != snapshot.StateOK {
		t.Fatal(res, err)
	}
	// What an older parser kept for the same file: no modules, no version. Read again, once.
	job.Prev = store.Item{Repo: "acme/a", State: res.State, ContentSHA: res.ContentSHA, Payload: []byte(`{"present":true,"file":"scp.yaml"}`)}
	again, err := spec.Run(t.Context(), job)
	if err != nil || again.Unchanged || !strings.Contains(string(again.Payload), `"pattern":"clients/*"`) {
		t.Fatalf("an older parser's result = %+v, %v; want the file read again", again, err)
	}
	job.Prev.Payload = again.Payload
	if third, _ := spec.Run(t.Context(), job); !third.Unchanged {
		t.Error("read again with the parser it was read with")
	}
}
