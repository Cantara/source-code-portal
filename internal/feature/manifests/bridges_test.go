package manifests

import (
	"strconv"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/cantara/source-code-portal/internal/platform/snapshot"
	"github.com/cantara/source-code-portal/internal/platform/store"
)

// links are a tree's links as "from -> to kind via", in node order.
func linksOf(ms Modules) []string {
	out := []string{}
	for _, n := range ms.Nodes {
		for _, l := range n.Links {
			out = append(out, n.Path+" -> "+l.To+" "+l.Kind+" "+l.Via)
		}
	}
	return out
}

func TestBridges(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"UniFFI: a macOS app's generated bindings use the crates that export them (dedupd's shape)", map[string]string{
			"Cargo.toml":                                           "[workspace]\nmembers = [\"crates/*\"]\n",
			"crates/core/Cargo.toml":                               "[package]\nname = \"dedupd-core\"\n",
			"crates/client/Cargo.toml":                             "[package]\nname = \"dedupd-client\"\n[lib]\ncrate-type = [\"staticlib\", \"lib\"]\n[dependencies]\nuniffi = \"0.29\"\ndedupd-core = { path = \"../core\" }\n",
			"crates/api/Cargo.toml":                                "[package]\nname = \"dedupd-api\"\n[dependencies]\nuniffi = \"0.29\"\n",
			"crates/api/uniffi.toml":                               "",
			"macos-app/Dedupd.xcodeproj/project.pbxproj":           "",
			"macos-app/DedupdClient/Generated/dedupd_client.swift": "",
			"macos-app/DedupdClient/Generated/dedupd_clientFFI.h":  "",
		}, []string{"crates/client -> crates/core build dedupd-core", "macos-app -> crates/api bridge UniFFI", "macos-app -> crates/client bridge UniFFI"}},
		{"Tauri: the app's Rust half (apomesh's ui/control-plane)", map[string]string{
			"ui/control-plane/package.json":         `{"name": "control-plane", "dependencies": {"@tauri-apps/api": "2"}}`,
			"ui/control-plane/src-tauri/Cargo.toml": "[package]\nname = \"control-plane\"\n",
			"crates/mesh/Cargo.toml":                "[package]\nname = \"mesh\"\n",
		}, []string{"ui/control-plane -> ui/control-plane/src-tauri bridge Tauri"}},
		{"maturin: a Python package built from a crate elsewhere", map[string]string{
			"python/pyproject.toml":  "[build-system]\nbuild-backend = \"maturin\"\n[project]\nname = \"mesh\"\n[tool.maturin]\nmanifest-path = \"../crates/py/Cargo.toml\"\n",
			"crates/py/Cargo.toml":   "[package]\nname = \"mesh-py\"\n[lib]\ncrate-type = [\"cdylib\"]\n",
			"crates/core/Cargo.toml": "[package]\nname = \"mesh-core\"\n",
		}, []string{"python -> crates/py bridge maturin"}},
		{"maturin beside its own crate is one module of two languages, no link", map[string]string{
			"py/pyproject.toml": "[build-system]\nbuild-backend = \"maturin\"\n[project]\nname = \"fast\"\n",
			"py/Cargo.toml":     "[package]\nname = \"fast\"\n[lib]\ncrate-type = [\"cdylib\"]\n",
			"other/Cargo.toml":  "[package]\nname = \"other\"\n",
		}, []string{}},
		{"napi-rs: the package's native crate", map[string]string{
			"packages/fast/package.json":      `{"name": "fast", "devDependencies": {"@napi-rs/cli": "3"}}`,
			"packages/fast/native/Cargo.toml": "[package]\nname = \"fast\"\n[lib]\ncrate-type = [\"cdylib\"]\n",
			"packages/other/package.json":     `{"name": "other"}`,
		}, []string{"packages/fast -> packages/fast/native bridge napi-rs"}},
		{"wasm-pack: a web app that uses a crate's pkg/ folder", map[string]string{
			"wasm/Cargo.toml":  "[package]\nname = \"engine\"\n[lib]\ncrate-type = [\"cdylib\"]\n[dependencies]\nwasm-bindgen = \"0.2\"\n",
			"web/package.json": `{"name": "web", "dependencies": {"engine": "file:../wasm/pkg"}}`,
		}, []string{"web -> wasm bridge wasm-pack"}},
		{"An OpenAPI contract and the module whose generator configuration names it", map[string]string{
			"Cargo.toml":                     "[workspace]\nmembers = [\"crates/*\"]\n",
			"crates/api-server/Cargo.toml":   "[package]\nname = \"api-server\"\n",
			"crates/api-server/openapi.json": "{}",
			"web/package.json":               `{"name": "web"}`,
			"web/openapitools.json":          `{"generator-cli": {"generators": {"ts": {"inputSpec": "#{cwd}/../crates/api-server/openapi.json"}}}}`,
		}, []string{"web -> crates/api-server contract openapi.json"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if d := cmp.Diff(c.want, linksOf(modulesOf(t, c.files))); d != "" {
				t.Errorf("links (-want +got):\n%s", d)
			}
		})
	}
}

func TestContractsAndRunner(t *testing.T) {
	ms := modulesOf(t, map[string]string{
		"justfile":                  "build:\n",
		"Cargo.toml":                "[workspace]\nmembers = [\"crates/*\"]\n",
		"crates/api/Cargo.toml":     "[package]\nname = \"api\"\n",
		"crates/api/openapi.yaml":   "openapi: 3.1.0\n",
		"crates/rpc/Cargo.toml":     "[package]\nname = \"rpc\"\n",
		"crates/rpc/proto/buf.yaml": "version: v2\n",
		"crates/rpc/proto/a.proto":  "",
		"crates/gql/Cargo.toml":     "[package]\nname = \"gql\"\n",
		"crates/gql/schema.graphql": "type Query { a: Int }\n",
		"app/Package.swift":         "",
	})
	got := map[string][]string{}
	for _, n := range ms.Nodes {
		if len(n.Contracts) > 0 {
			got[n.Path] = n.Contracts
		}
	}
	want := map[string][]string{"crates/api": {"openapi.yaml"}, "crates/gql": {"schema.graphql"}, "crates/rpc": {"proto"}}
	if d := cmp.Diff(want, got); d != "" {
		t.Errorf("contracts (-want +got):\n%s", d)
	}
	if ms.Runner != "just" {
		t.Errorf("runner %q", ms.Runner)
	}
	if n, ok := ms.Node("app"); !ok || n.Language != "Swift" || n.BuildTool != "SwiftPM" {
		t.Errorf("a Swift package is a module: %+v", n)
	}
}

func TestLanguages(t *testing.T) {
	r := &repo{files: map[string]string{
		"Cargo.toml":                           "[workspace]\nmembers = [\"crates/*\"]\n",
		"crates/a/Cargo.toml":                  "[package]\nname = \"a\"\n",
		"app/Dedupd.xcodeproj/project.pbxproj": "",
		"site/package.json":                    `{"name": "site"}`,
		"site/tsconfig.json":                   "{}",
	}, langs: map[string]int{"Rust": 5500, "Swift": 4010, "Shell": 490}}
	_, p := run(t, New(map[string]GitHub{"gh": r}), store.Item{})
	e := &snapshot.RepoEntry{}
	modulesFacet.Set(e, p.Modules, snapshot.Freshness{})
	var got []string
	for _, l := range LanguagesOf(e) {
		got = append(got, l.Name+" "+strconv.Itoa(l.Percent))
	}
	// Shell is under 5% and has no module; TypeScript has a module and no bytes GitHub counts.
	if d := cmp.Diff([]string{"Rust 55", "Swift 40", "TypeScript 0"}, got); d != "" {
		t.Errorf("languages (-want +got):\n%s", d)
	}
}
