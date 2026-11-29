package manifests

import (
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// TestCMake: a project with vcpkg's dependencies beside it, the directories it adds (one with its own project, a module; one without,
// part of the root's build; one through a variable, not resolved), the standard and the CMake it requires.
func TestCMake(t *testing.T) {
	ms, mods := read(t, map[string]string{
		"CMakeLists.txt": `cmake_minimum_required(VERSION 3.28)
project(Engine VERSION 2.1.0 LANGUAGES CXX)
set(CMAKE_CXX_STANDARD 20)
add_subdirectory(src)
add_subdirectory(libs/codec)
add_subdirectory(${EXTRA_DIR})
`,
		"vcpkg.json":                `{"name": "engine", "version-semver": "2.1.0", "dependencies": ["fmt", {"name": "boost-asio", "version>=": "1.86.0"}, {"name": "cmake-tool", "host": true}]}`,
		"src/CMakeLists.txt":        "add_library(engine core.cpp)\n",
		"libs/codec/CMakeLists.txt": "project(codec LANGUAGES C)\nadd_library(codec codec.c)\n",
		"libs/codec/conanfile.txt":  "[requires]\nzlib/1.3.1\nlibpng/1.6.44@\n\n[tool_requires]\nnasm/2.16.03\n\n[generators]\nCMakeDeps\n",
	})
	root := ms["CMakeLists.txt"]
	if root.Name != "Engine" || root.Version != "2.1.0" || root.Language != "C++" ||
		!slices.Equal(root.Toolchain, []Toolchain{{"cmake", "3.28"}, {"c++", "20"}}) {
		t.Errorf("root = %+v", root)
	}
	if d := cmp.Diff([]string{"boost-asio >= 1.86.0 runtime", "fmt runtime", "cmake-tool tool"}, depLines(ms["vcpkg.json"])); d != "" {
		t.Errorf("vcpkg (-want +got):\n%s", d)
	}
	if d := cmp.Diff([]string{"libpng 1.6.44 runtime", "zlib 1.3.1 runtime", "nasm 2.16.03 tool"}, depLines(ms["libs/codec/conanfile.txt"])); d != "" {
		t.Errorf("conan (-want +got):\n%s", d)
	}
	if d := cmp.Diff([]node{{"", "module", "", "", []string{"libs/codec"}}, {"libs/codec", "module", "", "", nil}}, nodes(mods)); d != "" {
		t.Errorf("modules (-want +got):\n%s", d)
	}
	if n, _ := mods.Node(""); !slices.Equal(n.Ecosystems, []string{"cmake", "vcpkg"}) {
		t.Errorf("root ecosystems = %v", n.Ecosystems)
	}
	if n, _ := mods.Node("libs/codec"); n.Language != "C" || !slices.Equal(n.Ecosystems, []string{"cmake", "conan"}) {
		t.Errorf("codec = %s %v", n.Language, n.Ecosystems)
	}
	if got := problemsOf(mods, ""); !slices.Equal(got, []string{"module-unresolved: read as text: 1 dependency or member not resolved"}) {
		t.Errorf("problems = %v", got)
	}
}

func TestMeson(t *testing.T) {
	ms, mods := read(t, map[string]string{
		"meson.build": `project('viewer', 'c', 'cpp', version : '0.9.0', default_options : ['cpp_std=c++20'])
gtk = dependency('gtk4', version : '>=4.14')
zlib = dependency('zlib')
dep = dependency(get_option('backend'))
subdir('src')
subdir('plugins/png')
`,
		"src/meson.build":         "executable('viewer', 'main.c', dependencies : [gtk])\n",
		"plugins/png/meson.build": "project('png-plugin', 'c')\nsubdir(plugin_dir)\n",
	})
	v := ms["meson.build"]
	if v.Name != "viewer" || v.Version != "0.9.0" || v.Language != "C" || !slices.Equal(depLines(v), []string{"gtk4 >=4.14 runtime", "zlib runtime"}) {
		t.Errorf("viewer = %s %s %s %v", v.Name, v.Version, v.Language, depLines(v))
	}
	if d := cmp.Diff([]node{{"", "module", "", "", []string{"plugins/png"}}, {"plugins/png", "module", "", "", nil}}, nodes(mods)); d != "" {
		t.Errorf("modules (-want +got):\n%s", d)
	}
	if got := problemsOf(mods, "plugins/png"); !slices.Equal(got, []string{"module-unresolved: read as text: 1 dependency or member not resolved"}) {
		t.Errorf("png problems = %v", got)
	}
}

func TestHaskell(t *testing.T) {
	ms, mods := read(t, map[string]string{
		"cabal.project": "packages: core/\n          app/app.cabal\n\nwith-compiler: ghc-9.10\n",
		"stack.yaml":    "resolver: lts-23.0\npackages:\n  - core\n  - app\n",
		"core/core.cabal": `cabal-version: 3.0
name:          core
version:       0.2.0
tested-with:   GHC == 9.10.1

library
  exposed-modules: Core
  build-depends:
      base >=4.18 && <5
    , text ^>=2.1
  hs-source-dirs: src
`,
		"app/app.cabal": "name: app\nversion: 1.0\n\nexecutable app\n  main-is: Main.hs\n  build-depends: base, core, aeson >= 2.2\n",
	})
	core := ms["core/core.cabal"]
	if core.Name != "core" || core.Version != "0.2.0" || core.Language != "Haskell" ||
		!slices.Equal(depLines(core), []string{"base >=4.18 && <5 runtime", "text ^>=2.1 runtime"}) {
		t.Errorf("core = %s %s %v", core.Name, core.Version, depLines(core))
	}
	if !slices.Contains(ms["stack.yaml"].Toolchain, Toolchain{"stackage", "lts-23.0"}) {
		t.Errorf("stack's resolver = %v", ms["stack.yaml"].Toolchain)
	}
	if d := cmp.Diff([]node{{"core", "module", "", "", nil}, {"app", "module", "", "", nil}}, nodes(mods)); d != "" {
		t.Errorf("modules (-want +got):\n%s", d)
	}
	if d := cmp.Diff([]string{"app -> core build core"}, linksOf(mods)); d != "" {
		t.Errorf("links (-want +got):\n%s", d)
	}
}

func TestJuliaAndBazel(t *testing.T) {
	ms, mods := read(t, map[string]string{
		"Project.toml": "[workspace]\nprojects = [\"Solver\", \"docs\"]\n",
		"Solver/Project.toml": "name = \"Solver\"\nuuid = \"0f8b85d8-7281-11e9-16c2-39a750bddbf1\"\nversion = \"0.3.1\"\n\n[deps]\n" +
			"LinearAlgebra = \"37e2e46d-f89d-539d-b4ee-838fcccc9c8e\"\nJuMP = \"4076af6c-e467-56ae-b986-b466b2749572\"\n\n[compat]\nJuMP = \"1.23\"\njulia = \"1.10\"\n",
		"docs/Project.toml": "[deps]\nDocumenter = \"e30172f5-a6a5-5a46-863b-614d45cd2de4\"\n",
		"native/MODULE.bazel": `module(name = "solver_native", version = "0.1.0")
bazel_dep(name = "rules_cc", version = "0.0.17")
bazel_dep(name = "googletest", version = "1.15.2", dev_dependency = True)
bazel_dep(name = BOOST)
`,
		"native/.bazelversion": "7.4.1\n",
	})
	if s := ms["Solver/Project.toml"]; s.Name != "Solver" || s.Version != "0.3.1" || s.Toolchain[0] != (Toolchain{"julia", "1.10"}) ||
		!slices.Equal(depLines(s), []string{"JuMP 1.23 runtime", "LinearAlgebra runtime"}) {
		t.Errorf("Solver = %+v", s)
	}
	nb := ms["native/MODULE.bazel"]
	if nb.Name != "solver_native" || !slices.Equal(depLines(nb), []string{"rules_cc 0.0.17 runtime", "googletest 1.15.2 dev"}) ||
		!slices.Contains(nb.Toolchain, Toolchain{"bazel", "7.4.1"}) {
		t.Errorf("bazel = %s %v %v", nb.Name, depLines(nb), nb.Toolchain)
	}
	if d := cmp.Diff([]node{{"Solver", "module", "", "", nil}, {"docs", "module", "docs", "", nil}, {"native", "module", "", "", nil}}, nodes(mods)); d != "" {
		t.Errorf("modules (-want +got):\n%s", d)
	}
	if got := problemsOf(mods, "native"); !slices.Equal(got, []string{"module-unresolved: read as text: 1 dependency or member not resolved"}) {
		t.Errorf("bazel problems = %v", got)
	}
}

// TestRecognised: each recognised build gives the module with its language and build tool and no dependencies; R's DESCRIPTION and
// Crystal's shard.yml give name, version and dependencies.
func TestRecognised(t *testing.T) {
	_, mods := read(t, map[string]string{
		"zig/build.zig.zon": ".{ .name = .ziglib, .version = \"0.1.0\" }\n",
		"nim/thing.nimble":  "version = \"1.2.0\"\nrequires \"nim >= 2.0\"\n",
		"clj/deps.edn":      "{:deps {org.clojure/clojure {:mvn/version \"1.12.0\"}}}\n",
		"lein/project.clj":  "(defproject acme/lein-thing \"0.4.0\"\n  :dependencies [[org.clojure/clojure \"1.12.0\"]])\n",
		"erl/rebar.config":  "{deps, [cowboy]}.\n",
		"notes/DESCRIPTION": "This folder holds notes.\n",
	})
	want := map[string][2]string{"zig": {"Zig", "Zig"}, "nim": {"Nim", "Nimble"}, "clj": {"Clojure", "tools.deps"}, "lein": {"Clojure", "Leiningen"},
		"erl": {"Erlang", "rebar3"}}
	for dir, lb := range want {
		n, ok := mods.Node(dir)
		if !ok || n.Language != lb[0] || n.BuildTool != lb[1] || n.Kind != "module" {
			t.Errorf("%s = %+v, want %s built with %s", dir, n, lb[0], lb[1])
		}
	}
	if _, ok := mods.Node("notes"); ok {
		t.Errorf("a DESCRIPTION without a Package is a module")
	}
	if n, _ := mods.Node("lein"); n.Name != "acme/lein-thing" || n.Version != "0.4.0" {
		t.Errorf("lein = %s %s", n.Name, n.Version)
	}

	ms, _ := read(t, map[string]string{
		"r/DESCRIPTION": `Package: tidyfleet
Version: 0.6.2
Depends: R (>= 4.3.0)
Imports:
    dplyr (>= 1.1.0),
    httr2
Suggests: testthat (>= 3.0.0)
`,
		"cr/shard.yml": "name: fleet\nversion: 0.3.0\ncrystal: '>= 1.14.0'\ndependencies:\n  kemal:\n    github: kemalcr/kemal\n    version: ~> 1.6\n" +
			"  local:\n    path: ../local\ndevelopment_dependencies:\n  ameba:\n    github: crystal-ameba/ameba\n",
	})
	if r := ms["r/DESCRIPTION"]; r.Name != "tidyfleet" || r.Version != "0.6.2" || r.Toolchain[0] != (Toolchain{"r", ">= 4.3.0"}) ||
		!slices.Equal(depLines(r), []string{"dplyr >= 1.1.0 runtime", "httr2 runtime", "testthat >= 3.0.0 dev"}) {
		t.Errorf("R = %+v %v", r, depLines(r))
	}
	if c := ms["cr/shard.yml"]; c.Name != "fleet" || c.Version != "0.3.0" || c.Toolchain[0] != (Toolchain{"crystal", ">= 1.14.0"}) ||
		!slices.Equal(depLines(c), []string{"kemal ~> 1.6 runtime", "ameba dev"}) || len(c.Local) != 1 {
		t.Errorf("Crystal = %+v %v", c, depLines(c))
	}
}
