---
title: "Modules"
description: "How the portal reads the modules of a repository from its build files, links them, shows them, and what scp.yaml can add."
group: Repositories
order: 51
---

# Modules

A repository that holds several projects (a Maven parent with its modules, a Cargo, npm, pnpm, uv or Go workspace, or a Rust
backend, a Go tool and a web app side by side) is shown with its modules. This page is for the owner of such a repository: how the
portal finds the modules, what it calls them, how it links them and where readers see them. The portal reads the modules from the
build files alone. The build files it knows, and what each gives of technology and dependencies, are in
[What the portal reads from a repository](repository-guide.md#build-files).

## What a module is

- **A module is a directory with a build file.** Two build files in one directory are one module with two ecosystems. An Xcode
  project's module is the directory that holds the `.xcodeproj`.
- **Pairs are one module.** A Tauri app (`src-tauri/Cargo.toml` below a `package.json` that uses `@tauri-apps/api` or
  `@tauri-apps/cli`) and a napi-rs package (`native/Cargo.toml` below a `package.json` that uses `@napi-rs/cli`) are one module,
  and so are a React Native app (`ios/` with its `Podfile` and `android/` with its Gradle build, beside a `package.json` that uses
  `react-native`) and a Capacitor app (`ios/App/` and `android/`, beside one that uses `@capacitor/core`), and a Flutter app
  (`ios/` and `android/`, beside a `pubspec.yaml` that uses the Flutter SDK).
- **A `package.json` is a module** when it has a `name` or a workspace lists it; one with only scripts and tools is not.
- **A part of another build is no module.** A `CMakeLists.txt` or a `meson.build` without a `project()` is part of its parent's
  build, and a `DESCRIPTION` without `Package` is no R package.
- **A BOM** (a POM with `<packaging>pom</packaging>`, `<dependencyManagement>` and no modules, or a Gradle `java-platform`) is
  shown as a BOM, not counted as a module.
- **An aggregator** is a parent with no code of its own: a POM with `<packaging>pom</packaging>` and modules, a workspace without
  a package, a `go.work`, a Gradle `settings.gradle` with a root build that applies no language plugin, a solution, an Xcode
  workspace. It is a heading for its members, not a module. At the root, an aggregator is the repository itself.
- **A monorepo** is a repository with two or more modules that count ([roles](#roles) say which do).

## Where members are listed

A parent lists its members. Patterns take `*`, `?` and `**`, and match the directories that hold a build file of the parent's
kind.

| Build file | Its members |
|---|---|
| `pom.xml` | `<modules>`, in its profiles too |
| `Cargo.toml` | `[workspace] members` and `exclude` |
| `package.json` | `workspaces` |
| `pnpm-workspace.yaml`, `lerna.json` | `packages` (in `pnpm-workspace.yaml`, `!` leaves one out) |
| `go.work` | `use` |
| `pyproject.toml` | `[tool.uv.workspace] members` and `exclude` |
| `settings.gradle(.kts)` | `include("a", ":b:c")` and `include 'a'` (`:b:c` is `b/c`); `project(":x").projectDir = file("path")`; `includeBuild("path")`, a nested build and a parent of its own. `rootProject.name = "x"` names the build |
| `build.sbt` | `lazy val x = (project in file("p"))` or `project.in(file("p"))` defines a project; a project's `.aggregate(a, b)` lists its members, else every project the build defines is one |
| `.sln`, `.slnx` | the projects it lists |
| an Xcode workspace | the projects it refers to |
| `composer.json` | its `path` repositories |
| `pubspec.yaml`, `melos.yaml` | a pub `workspace`; `packages` in `melos.yaml` |
| `mix.exs` | `apps_path: "apps"` (an umbrella: its apps are its members) |
| `deno.json(c)` | `workspace` |
| `CMakeLists.txt`, `meson.build` | `add_subdirectory(p)` with a literal path; `subdir('p')` |
| `cabal.project`, `stack.yaml` | `packages` |
| Julia's `Project.toml` | a `[workspace]`'s `projects` |

Gradle's, sbt's, Mix's, CMake's and Meson's files are read as text, never run: a member written another way (a variable, a
function, a loop) is not guessed, and the module shows the problem *Read as text* ([below](#problems-of-reading)). The forms
understood for dependencies are in [What the portal reads from a repository](repository-guide.md#build-files-read-as-text).

**Modules nest at any depth.** A module's parent is the nearest parent that lists it, else the nearest module whose directory holds
it, else the repository. A parent may itself be listed by another. Members that list each other are shown under the repository with
the problem *Modules list each other*.

## Roles

A module below `samples`, `sample`, `examples` or `example` is a sample; below `deploy` or `deployment` a deployment; below `docs`
or `docsite` documentation; below `tck`, `test` or `tests`, or named `-tck`, `-testkit` or `-testutils`, a test kit; below `bench`,
`benches`, `benchmarks` or `loadtest` a benchmark; below `tools` or `scripts` a tool. The first directory of its path that names a
role decides. A module with a role is shown with it, and left out of the count of modules and of the repository's languages.

The repository can give a module another role, or the role `bridge-client`, in its own `scp.yaml`
([below](#what-the-repository-declares)).

## Links between modules

A dependency on another module of the same repository links the two: a local `path` dependency (Cargo, uv, a pod, a gem, pub, Mix,
a shard, a Swift package or an Xcode project's local package), an npm `file:` or `link:` dependency, a Go `replace` with a
directory, Gradle's `project(":x")`, sbt's `.dependsOn(a, b % "test")`, a .NET `ProjectReference`, Mix's `in_umbrella`, or a name
another module declares (which is how an npm `workspace:` dependency is found). A link never goes to an aggregator.

**Links between languages** are found from files alone, never by building:

- UniFFI: a crate that depends on `uniffi` and builds a `cdylib` or `staticlib` (or has a `uniffi.toml`) and an app whose folder
  holds generated bindings (`Generated/*.swift` or `*.kt`, or a `module.modulemap` beside a `*FFI.h`);
- Tauri and napi-rs: the app's or package's own Rust half (`src-tauri/`, `native/`);
- maturin: a Python package with `build-backend = "maturin"` and the crate it builds (`[tool.maturin] manifest-path`; beside it,
  the two are one module);
- wasm-pack: a crate with `wasm-bindgen` building a `cdylib`, and a package that depends on its `pkg/` folder;
- a contract: an `openapi.json`, `.yaml` or `.yml`, a `schema.graphql`, or a folder of `.proto` files with a `buf.yaml` is the API
  of the module that holds it, and a module whose generator configuration (`openapitools.json`, `buf.gen.yaml`, `codegen.yml` or
  `.yaml`) names it is linked to it. Up to 50 generator configurations a repository are read.

**The task runner** at the root is named too: Nx, Turborepo, Lerna, `just`, Task, mise or `make`.

## What is read and the limits

Every member a parent lists is read, up to twelve directories deep. The others are read up to 100 per repository, shallowest first
and at most four directories deep, and up to 1,000 build files in all. A run of the portal reads at most 300 build files and reads
the rest a minute later. Each cut is told on the repository's page, never silent.

Build files are never read inside `node_modules`, `vendor`, `testdata`, `fixtures`, `Pods`, `Carthage` or hidden directories;
inside `test` and `tests` only when a parent lists them. A symbolic link is not read. A build file over 512 KiB (2 MiB for an Xcode
project and the lock files) is listed with the problem *Build file too large*.

## What the repository declares

What the build files cannot say, the repository says in its own `scp.yaml` ([The scp.yaml descriptor](descriptor.md)): a module's
role, and the modules of the repository it uses that no build file names, such as a client in Go, Python, Rust or TypeScript that
starts a Java bridge and talks to it over its standard streams.

`modules:` holds at most 50 entries. A key is a module's directory or a glob over directories (`*`, `?` and `**`), relative to the
repository's root and at most 200 characters, matched as the readers match members, so it means the same for a Cargo crate, a Maven
module or a Swift app:

```yaml
schema: 1
modules:
  clients/*:                       # every module below clients/
    role: bridge-client            # samples | deploy | docs | test | bench | tools | bridge-client
    uses: [bridge]                 # modules of this repository, by directory or name; at most 20
  demo: { role: samples }
```

- `role` replaces the role the directory gives. A module with a role is shown with it and not counted as a module, except a
  `bridge-client`: a module of its own that runs another module of the repository.
- `uses` links the module to the ones named, as kind *declared*: on the card's tree, the module cards, the repository's *Modules*
  panel and the module's page (*Uses*, *Used in*). A name several modules share is refused; name the module by its directory. A
  link a build file already shows stays as it is.
- It never makes a module, and it never changes an aggregator or a BOM: a key or a used module that names none is listed on the
  repository page as a problem (*Declared module not found*, `module-declared`), and the other entries still apply. Links to other
  repositories come from the build files alone.

## Where readers see them

- **The product card** draws the tree of each member with modules (the largest two, then a count of the rest): the repository, then
  its modules, each a link to its page. A folder that holds two or more modules is a branch of its own (`crates/`); more than eight
  children are a count (`78 · Rust`); past three levels the rest is `+N deeper`; the top level shows at most twelve rows; a nested
  aggregator is a heading that links to its group on the repository page. Links between modules of different languages, and pairs,
  are a line under the tree. The card, the product table (a *Modules* column) and the product's page count modules beside
  repositories; the product's page filters to the repositories with modules (*Monorepos only*).
- **A card per module**: a product with modules can be drawn as a card for each module that counts
  ([The dashboard](dashboard.md#a-card-per-module)).
- **The repository page** has a *Modules* panel: the whole tree, each module with its path, language, build tool, version, role or
  kind, the contracts it holds and whether it has a README, then the links between languages, the task runner, how many build
  files were read and the problems of reading it.
- **A module's page** ([below](#the-module-page)).
- **Search** finds a module by its name, label, path and language (`in:module`, [Search](search.md)), and agents read the tree
  with `get_repository` and one module with `get_module` ([Agents: MCP and WebMCP](agents.md)); `/llms.txt`, the sitemap and
  `/knowledge.yaml` list every module's page ([Markdown, llms.txt and knowledge.yaml](markdown.md)).

## The module page

A module has a page at `/repos/{owner}/{name}/modules/{path}`, the path being its directory:

- *Build file*: its name, version, language, build tool, kind or role, toolchains and the contracts it holds;
- *In the repository*: its parent (*Part of*), its *Members*, the modules it uses (*Uses*) and that use it (*Used in*);
- *Beyond the repository*: what it publishes with its newest release (*Publishes*, [Published packages](packages.md)) and the
  repositories that use it (*Used by*);
- its *Dependencies*, a dependency on another module of the repository a link to that module;
- its own `README.md`, the one beside its build file. Up to 100 modules a repository have their README read, shallowest first, up
  to twelve directories deep and 256 KiB each; a larger one is not read. It is rendered as the documents are
  ([What the portal reads from a repository](repository-guide.md#rendering)) and is not in the list of documents.

An aggregator has no page; the root module is the repository's page.

## Problems of reading

A problem is told in words on the repository's page with its next step. None costs [health](health.md). The same list is served by
`GET /api/v1/rules` (`modules`).

| Problem | Code | When | Next step |
|---|---|---|---|
| *Modules list each other* | `module-cycle` | a module's parent lists a module that lists it back, so the portal shows it under the repository | remove the member that points back up |
| *Missing member* | `module-missing` | a build file lists a member that has no build file of its own | remove the member or add its build file |
| *Read as text* | `module-unresolved` | a build file written as a program was read as text; some of its dependencies or members could not be resolved and are left out | write them as literal strings |
| *Build file too large* | `module-too-large` | a build file is over the size the portal reads | split the build file |
| *Some build files not read* | `module-cut` | past 100 build files that no parent lists, the deepest ones are not read | list the modules in their parent's build file |
| *Too many build files* | `module-ceiling` | past 1,000 build files in one repository, the rest are not read | move vendored or generated build files into a `vendor` or `testdata` folder |
| *Read in part* | `module-partial` | the repository has more build files than one read takes; the rest are read in the next minutes | wait for the next read |
| *Declared module not found* | `module-declared` | the repository's `scp.yaml` (`modules:`) names a module, by path, glob or name, that no build file makes, or a name several modules share | name the module by its directory in `scp.yaml` |
