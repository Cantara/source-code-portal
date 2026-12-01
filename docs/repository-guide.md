# Repository guide

The portal shows every public repository of the configured organisations and user accounts. This page is for repository owners: what the portal reads
from a repository and how to describe it.

## What the portal reads

| Shown | Read from |
|---|---|
| Name, description, homepage, topics, licence, stars, open issues, open pull requests, last push | the repository on GitHub |
| README | a `README` file (any case and extension, `README.md` preferred) in `.github/`, else the root, else `docs/` |
| Documentation | up to 50 Markdown files (`.md`, `.markdown`) under `docs/`, in path order |
| Latest commits | the 30 newest commits of the default branch |
| Release | the latest GitHub release, else the newest version of a package the repository publishes (`pom.xml`, `package.json`: below) |
| Title, owners, lifecycle, tags, links | the optional `scp.yaml` descriptor (below) |
| Technology, dependencies and modules | the build files: `go.mod`, `go.work`, `package.json`, `pnpm-workspace.yaml`, `lerna.json`, Nx's `project.json` (with an `nx.json` at the root), `pom.xml`, `Cargo.toml`, `pyproject.toml`, Gradle's `settings.gradle(.kts)` and `build.gradle(.kts)`, sbt's `build.sbt`, .NET's `.sln`, `.slnx`, `.csproj`, `.fsproj` and `.vbproj`, Swift's `Package.swift`, Xcode's projects (`*.xcodeproj`) and workspaces (`*.xcworkspace`), CocoaPods' `*.podspec` and `Podfile`, Ruby's `*.gemspec` and `Gemfile`, PHP's `composer.json`, Dart's `pubspec.yaml` and `melos.yaml`, Elixir's `mix.exs`, Deno's `deno.json(c)`, CMake's `CMakeLists.txt`, Meson's `meson.build`, `vcpkg.json`, Conan's `conanfile.txt`, Haskell's `*.cabal`, `cabal.project` and `stack.yaml`, Julia's `Project.toml`, Bazel's `MODULE.bazel`, R's `DESCRIPTION` and Crystal's `shard.yml`, and recognised for their language alone Zig's `build.zig.zon`, Nim's `*.nimble`, Clojure's `deps.edn` and `project.clj` and Erlang's `rebar.config`, with the files they share (Gradle's `gradle/libs.versions.toml` and `gradle.lockfile`, .NET's `Directory.Packages.props`, `Directory.Build.props` and `global.json`, CocoaPods' `Podfile.lock`, Ruby's `Gemfile.lock`, a gem's `lib/**/version.rb` and `.ruby-version`, Bazel's `.bazelversion`). Never inside `Pods` or `Carthage`. Every member a parent lists is read, up to twelve directories deep; up to 100 others, at most four directories deep. Never inside `node_modules`, `vendor`, `testdata`, `fixtures` or hidden directories; inside `test` and `tests` only when a parent lists them (Modules, below) |

A symbolic link is not read as a document or README: link the README to the file you want shown, or keep the file itself. A
document's front matter (with LF or CRLF line endings) may set `title`, `order` (a number; lower comes first) and `hidden: true` (rendered and linkable, but not
listed):

```markdown
---
title: Installing
order: 1
---
```

Documents render as GitHub-flavoured Markdown: tables, task lists, footnotes, alerts (`> [!NOTE]`, `[!TIP]`, `[!IMPORTANT]`,
`[!WARNING]`, `[!CAUTION]`) and highlighted code blocks. Relative links to other documents stay in the portal. Images, relative
ones and `https` ones from other hosts, are served by the portal: PNG, JPEG, GIF, WebP, BMP, ICO, AVIF and SVG up to 5 MiB. Images outside
the root, `.github/` and `docs/` are found in up to five other top-level directories. Scripts, styles, forms and embedded frames are removed. A very large document shows its first part with a
link to the full file on GitHub.

Manifests are read, never run: the portal shows what they declare. From `go.mod` the module path, the `go` and `toolchain` versions,
`require` (`// indirect` shown as indirect) and `tool`; from `package.json` the name, version, `engines.node`, `packageManager` (or the
lockfile beside it) and the four dependency fields; from `pom.xml` the coordinates (inherited from `parent`), the parent, the
dependencies with their scopes, BOM imports and the Java version from `maven.compiler.release` (or `target`, `source`, `java.version`),
with `${property}` references replaced from the POM's own properties; from `Cargo.toml` the package, `rust-version` and the
dependency tables (dev, build and target-specific ones included); from `pyproject.toml` the project (PEP 621 or Poetry),
`requires-python`, the dependencies, optional dependencies and dependency groups, and the build tool from the build backend (or `uv.lock`
and `poetry.lock` beside it); from a .NET project the name (`PackageId`, else `AssemblyName`, else the file's), `Version`, the target
frameworks and its `PackageReference`s (a version from `Directory.Packages.props` when it gives none), the SDK from `global.json`;
from `composer.json` the name, version, `require.php`, `require` and `require-dev` and its `path` repositories (its members); from
`pubspec.yaml` the name, version, `environment`, `dependencies` and `dev_dependencies` (a `path` one a link, the Flutter SDK a Flutter
package) and a pub `workspace` (its members), from `melos.yaml` its `packages`; from `deno.json(c)` the name, version, `imports`
(`jsr:` and `npm:`) and `workspace`; from `vcpkg.json` the name, version and dependencies (`version>=` as `>= v`, a `host` one a
tool); from `conanfile.txt` `[requires]` and `[tool_requires]`; from `stack.yaml` the resolver and its packages (members); from
Julia's `Project.toml` the name, version, `[deps]` (with their `[compat]`), `julia` and a `[workspace]`'s projects (members); from
R's `DESCRIPTION` `Package`, `Version`, `R` and `Depends`, `Imports`, `LinkingTo` and `Suggests` (a `DESCRIPTION` without `Package`
is no package); from `shard.yml` the name, version, `crystal` and its dependencies (a `path` one a link). Zig, Nim, Clojure and
Erlang builds give their module, language and build tool and no dependencies;
from an Xcode project (read up to 2 MiB) its name, `MARKETING_VERSION`, `SWIFT_VERSION`, the deployment targets and its Swift
package references (a local one is a link), its language Swift (Objective-C when its sources are); from a workspace the projects it
refers to; from `Podfile.lock` the version a pod in the `Podfile` beside it is locked to. An Xcode project's module is the directory
that holds the `.xcodeproj`.

Gradle's and sbt's build files are programs. They are read as text, never run, and only these forms are understood:

- `settings.gradle(.kts)`: `rootProject.name = "x"`; `include("a", ":b:c")` and `include 'a'` (`:b:c` is `b/c`);
  `project(":x").projectDir = file("path")`; `includeBuild("path")`, a nested build and a parent of its own.
- `build.gradle(.kts)`: the `plugins { }` block (`id("x")`, `id 'x'`, `` `java-library` ``, `kotlin("jvm")`,
  `alias(libs.plugins.x)`) and `apply plugin: 'x'`, which give the language (Java, Kotlin, Groovy, Scala) and, for `java-platform`,
  a BOM; `group` and `version` as literal strings; `java { toolchain { languageVersion = JavaLanguageVersion.of(N) } }` or
  `sourceCompatibility`; in `dependencies { }` a configuration (`implementation`, `api`, `compileOnly`, `runtimeOnly`, the `test`
  ones, `annotationProcessor`, `kapt`, `ksp`) with `"g:a:v"`, `group: "g", name: "a", version: "v"`, `libs.x.y` (through the version
  catalog), `kotlin("x")` or `platform(...)` around one, or `project(":x")`, a link to that module. A version the lock file holds fills
  in a dependency written without one.
- `Package.swift`: the `// swift-tools-version:` line; `Package(name: "x"`; `.package(url: "u", from: "v")`, `exact:`, a range
  `"a"..<"b"`, `branch:` or `revision:` (the dependency is the URL without its scheme and `.git`); `.package(path: "p")`, a link.
- a podspec: `s.name`, `s.version`, `s.dependency 'x', 'v'`, `s.swift_version` (Swift, else Objective-C), `s.platform` and
  `s.ios.deployment_target`; a `Podfile`: `platform :ios, 'v'`, `pod 'x', 'v'` and `pod 'x', :path => 'p'` (a link).
- a gemspec: `spec.name`, `spec.version` (a literal, or `X::VERSION` when `lib/**/version.rb` holds `VERSION = "v"`),
  `add_dependency`, `add_runtime_dependency`, `add_development_dependency`, `required_ruby_version`; a `Gemfile`: `gem 'x', 'v'`
  (in a `:test` or `:development` group: development), `gem 'x', path: 'p'` (a link), `ruby 'v'`; `Gemfile.lock` gives the version a
  gem written without one is locked to.
- `mix.exs`: `app: :x`, `version: "v"`, `elixir: "~> v"`, `apps_path: "apps"` (an umbrella: its apps are its members); in `deps`
  the tuples `{:x, "~> v"}`, `{:x, github: ...}`, `{:x, path: "p"}` and `{:x, in_umbrella: true}` (links), `only: :test`.
- `CMakeLists.txt`: `project(Name VERSION v LANGUAGES ...)`, `cmake_minimum_required(VERSION v)`, `set(CMAKE_CXX_STANDARD N)`,
  `add_subdirectory(p)` with a literal path (a member). A `CMakeLists.txt` without a `project()` is part of its parent's build, no
  module of its own. `meson.build`: `project('name', 'c', 'cpp', version: 'v')`, `subdir('p')` (a member), `dependency('x',
  version: 'v')`; without a `project()` it is part of its parent's build.
- a `.cabal` file: `name:`, `version:`, `tested-with:` and each `build-depends:` list (continued lines included); `cabal.project`:
  `packages:` (members). `MODULE.bazel`: `module(name = "x", version = "v")`, `bazel_dep(name = "x", version = "v")`
  (`dev_dependency = True`: development).
- `build.sbt`: `lazy val x = (project in file("p"))` or `project.in(file("p"))`; `.aggregate(a, b)` (members) and
  `.dependsOn(a, b % "test")` (links); `name`, `organization`, `version` and `scalaVersion` (`ThisBuild /` ones too);
  `libraryDependencies += "g" %% "a" % "v"` and `++= Seq(...)` of those.

A dependency or member written another way (a variable, a function, a loop) is not guessed: the module shows the problem *read as
text: N dependencies or members not resolved*. A dependency whose name another catalogued repository declares
(Go module path, npm package name, Maven, Gradle or sbt `groupId:artifactId`, .NET package) links the two repositories: each page lists
what it uses and what uses it.
A file over 512 KiB, or one that does not parse, is listed with the problem.

### Modules

A repository that holds several projects (a Maven parent with its modules, a Cargo, npm, pnpm, uv or Go workspace, or a Rust
backend, a Go tool and a web app side by side) is shown with its modules. The portal reads them from the build files alone:

- **A module is a directory with a build file.** Two build files in one directory are one module with two ecosystems. A Tauri app
  (`src-tauri/Cargo.toml` below a `package.json` that uses `@tauri-apps/api` or `@tauri-apps/cli`) and a napi-rs package
  (`native/Cargo.toml` below a `package.json` that uses `@napi-rs/cli`) are one module, and so are a React Native app (`ios/` with
  its `Podfile` and `android/` with its Gradle build, beside a `package.json` that uses `react-native`) and a Capacitor app (`ios/App/`
  and `android/`, beside one that uses `@capacitor/core`), and a Flutter app (`ios/` and `android/`, beside a `pubspec.yaml` that uses
  the Flutter SDK).
- **A parent lists its members**: `<modules>` in a POM (in its profiles too), `[workspace] members` and `exclude` in `Cargo.toml`,
  `workspaces` in `package.json`, `packages` in `pnpm-workspace.yaml` (`!` leaves one out) and `lerna.json`, `use` in `go.work`, and
  `[tool.uv.workspace] members` and `exclude` in `pyproject.toml`, `include` and `includeBuild` in `settings.gradle(.kts)`, a
  project's `.aggregate` in `build.sbt` (or every project it defines), and the projects a `.sln` or `.slnx` lists. Patterns take `*`, `?` and `**`. A parent with no code of its own
  (a POM with `<packaging>pom</packaging>` and modules, a workspace without a package, a `go.work`, a Gradle `settings.gradle` with a
  root build that applies no language plugin, a solution, an Xcode workspace) is an *aggregator*: a heading for
  its members, not a module. At the root, an aggregator is the repository itself.
- **Modules nest at any depth.** A module's parent is the nearest parent that lists it, else the nearest module whose directory holds
  it, else the repository. A parent may itself be listed by another. Members that list each other are shown under the repository with
  the problem *Modules list each other*.
- **A `package.json` is a module** when it has a `name` or a workspace lists it; one with only scripts and tools is not.
- **A BOM** (a POM with `<packaging>pom</packaging>`, `<dependencyManagement>` and no modules, or a Gradle `java-platform`) is shown as a BOM, not counted as a module.
- **Roles.** A module below `samples`, `sample`, `examples` or `example` is a sample; below `deploy` or `deployment` a deployment;
  below `docs` or `docsite` documentation; below `tck`, `test` or `tests`, or named `-tck`, `-testkit` or `-testutils`, a test kit;
  below `bench`, `benches`, `benchmarks` or `loadtest` a benchmark; below `tools` or `scripts` a tool. A module with a role is shown with
  it, and left out of the count of modules and of the repository's languages.
- **A monorepo** is a repository with two or more modules that count. A dependency on another module of the same repository (a local
  `path`, `file:` or `workspace:` dependency, a Go `replace` with a directory, Gradle's `project(":x")`, sbt's `.dependsOn`, a .NET
  `ProjectReference`, a pod, gem, pub or Mix dependency with a path, Mix's `in_umbrella`, or a name another module declares) links the two.

- **A repository's languages** are each language GitHub counts with at least 5% of its bytes, with its share, and each language of
  a module of its own ("Rust 55% · Swift 40% · TypeScript"). `lang:` in search and the language a product's members share match
  any of them.
- **Links between languages** are found from files alone, never by building:
  - UniFFI: a crate that depends on `uniffi` and builds a `cdylib` or `staticlib` (or has a `uniffi.toml`) and an app whose
    folder holds generated bindings (`Generated/*.swift` or `*.kt`, or a `module.modulemap` beside a `*FFI.h`);
  - Tauri and napi-rs: the app's or package's own Rust half (`src-tauri/`, `native/`);
  - maturin: a Python package with `build-backend = "maturin"` and the crate it builds (`[tool.maturin] manifest-path`; beside
    it, the two are one module);
  - wasm-pack: a crate with `wasm-bindgen` building a `cdylib`, and a package that depends on its `pkg/` folder;
  - a contract: an `openapi.json` or `.yaml`, a `schema.graphql`, or a folder of `.proto` files with a `buf.yaml` is the API of
    the module that holds it, and a module whose generator configuration (`openapitools.json`, `buf.gen.yaml`, `codegen.yml`)
    names it is linked to it.
- **The task runner** at the root: Nx, Turborepo, Lerna, `just`, Task, mise or `make`.
- **What the build files cannot say**, the repository says in its own `scp.yaml` (below): a module's role, and the modules of the
  repository it uses that no build file names, such as a client in Go, Python, Rust or TypeScript that starts a Java bridge and talks
  to it over its standard streams. The portal shows such a link as *declared*.

Where readers see them:

- **The product card** draws the tree of each member with modules (the largest two, then a count of the rest): the repository, then
  its modules, each a link to its page. A folder that holds two or more modules is a branch of its own (`crates/`); more than eight
  children are a count (`78 · Rust`); past three levels the rest is `+N deeper`; a nested aggregator is a heading that links to its
  group on the repository page. Links between modules of different languages, and pairs, are a line under the tree. The card, the
  product table (a *Modules* column) and the product's page count modules beside repositories; the product's page filters to the
  repositories with modules (*Monorepos only*).
- **A card per module**: a product with modules has a switch in its card's header (two small buttons), *One card* or *A card per module*; the reader's choice is
  kept per product in their browser. Chosen, the product spans the dashboard's width with a card for each module that counts: its
  name (a link to its page), path, language, build tool and version, the package it publishes with its newest release, and its
  links (the modules it uses, the ones using it, a bridge between languages). The commits on a module's card are its repository's,
  the same on every card of that repository and said so: telling which commit belongs to which module would mean reading code,
  which the portal never does. Nothing more is read from GitHub for these cards.
- **The repository page** has a *Modules* panel: the whole tree, each module with its path, language, build tool, version, role or
  kind and whether it has a README, then the links between languages, the task runner and the problems of reading it.
- **A module's page**, `/repos/{owner}/{name}/modules/{path}`: its build file, its parent and members, the modules it uses and that
  use it, its dependencies, the repositories that use it, what it publishes and its own `README.md` (beside its build file, up to
  100 modules a repository, 256 KiB each). An aggregator has no page; the root module is the repository's page.
- **Search** finds a module by its name, label, path and language (`in:module`), and agents read the tree with `get_repository` and
  one module with `get_module`; `/llms.txt`, the sitemap and `/knowledge.yaml` list every module's page.

Every listed member is read. The others are read up to 100 per repository, shallowest first, and up to 1,000 build files in all;
a run of the portal reads at most 300 build files and reads the rest a minute later. Each cut is told on the repository's page,
never silent.

Packages are what the repository publishes, read from its build files up to four directories deep. The newest stable release (no
pre-release, nothing yanked) shows on the release chip and in the page's *Packages* panel.

| Build file | The package | Where it is looked up |
|---|---|---|
| `pom.xml` | `groupId:artifactId` | its `distributionManagement` repository (or its parent POM's), the configured Maven registries, Maven Central |
| `build.gradle(.kts)` with `maven-publish` (each subproject's, or every subproject's when the root applies it in `subprojects` or `allprojects`) | `group` (its own, its `gradle.properties`' or the root's) and the publication's `artifactId`, else `rootProject.name` for the root and the directory's name for a subproject | the repositories of its `publishing` block, the configured Maven registries, Maven Central |
| `package.json` | `name`, unless `"private": true` | its `publishConfig.registry`, the configured npm registries, registry.npmjs.org |
| `pyproject.toml`, `setup.cfg` | the project's name, unless a `Private ::` classifier or Poetry's `package-mode = false` | the configured indexes, pypi.org (the Simple API) |
| `Cargo.toml` | the package, unless `publish = false` | the registries `publish` names (the configured Cargo registries' sparse indexes, crates.io) |
| `go.mod` | the module path | the configured proxies and proxy.golang.org; else the repository's tags for the module's directory and major version |
| `Package.swift` (at the root or below it) | the package's name | the repository's tags |
| `*.podspec` (at the root or below it) | the pod's name | CocoaPods trunk |
| `*.csproj`, `*.fsproj`, `*.vbproj` that pack (`PackageId`, `IsPackable` or `GeneratePackageOnBuild`), `*.nuspec` | the `PackageId` (else the project's file name), the nuspec's `id` | the configured NuGet feeds, nuget.org |
| `*.gemspec` at the root | the gem's `name` | the configured gem servers (the compact index), rubygems.org |
| `composer.json`, unless `"type": "project"` | `name` | the configured Composer repositories (`p2` metadata), Packagist |
| `pubspec.yaml`, unless `publish_to: none` | `name` | the configured pub servers, pub.dev |
| `mix.exs` with a `package` section | the package's `name`, else the application's | the configured Hex servers, hex.pm |

A private repository's packages are never named to a public registry (Maven Central, npm, PyPI, crates.io, the Go proxy, CocoaPods
trunk, nuget.org, rubygems.org, Packagist, pub.dev, hex.pm): only to the registries its build files name and those the portal is configured with; a private Go module's versions are its
tags.

Changes show within seconds when the portal's webhook is set up (within a couple of minutes when it reads the GitHub App's delivery log instead, `webhook.catch_up`), otherwise after the next scheduled check (a push is noticed within
the listing interval, five minutes by default).

## Health

Every repository gets a health score from 0 to 100, so the owner of a product sees what needs attention. It starts at 100 and loses
points for each finding, and the portal shows the findings beside the score:

| Finding | Points | When |
|---|---|---|
| SCP cannot update it | 25 | the portal failed to read the repository or its commits three times in a row |
| dormant | 30 | no change by a person for 2 years: archive it or revive it |
| quiet | 10 | no change by a person for 6 months |
| unreleased changes | 20 | commits landed after the latest release, and that release is older than 90 days |
| no licence | 20 | a public repository where GitHub detects no licence |
| backlog | 10 or 20 | more than 20 open issues, or more than 50 (pull requests are not counted) |
| waiting for review | 5 or 15 | a person's pull request idle for more than 7 days waiting for a review, or more than 30 |
| old updates | 5 | a pull request by automation open for more than 30 days |

Commits by automation do not count as change: authors ending in `[bot]` or named like a bot (Renovate, Dependabot, GitHub Actions,
`snyk-bot`), a bot's pull request merged by a person (a bot `Co-authored-by` trailer) and `[maven-release-plugin]` commits. Commits by
coding agents (Claude, Copilot's coding agent, Devin, Jules, Codex) and commits with an AI co-author do count: someone set the agent to
work. They do count as unreleased changes. 80 and above is good, 50 and above is to watch, below 50 needs
attention. Archived repositories and those with `lifecycle: deprecated`
in their descriptor have no score and leave their product; the portal lists them on its *Archive* page.

A group's health weighs its repositories: one changed in the last 6 months counts twice, the group's default repository three times
more. A group with a repository that needs attention is never shown as good.

## The `scp.yaml` descriptor

Place `scp.yaml` (or `scp.yml`, not both) in `.github/` or at the repository root; `.github/` wins when both exist. Every field is
optional:

```yaml
schema: 1
title: Whydah Core                # 1 to 120 characters; the page title
description: Identity and access  # 1 to 500 characters; replaces the GitHub description on the page
lifecycle: production             # experimental | production | deprecated
owners: ["@cantara/iam", "@ann"]  # @user or @org/team, at most 20
tags: [java, identity]            # lower-case letters, digits and -, at most 20
links:                            # at most 20; title 1 to 80 characters, url https
  - { title: Runbook, url: "https://runbook.example.org/core" }
```

`modules:` says what the build files cannot (at most 50 entries). A key is a module's directory or a glob over directories (`*`, `?`
and `**`), matched as the readers match members, so it means the same for a Cargo crate, a Maven module or a Swift app:

```yaml
modules:
  clients/*:                       # every module below clients/
    role: bridge-client            # samples | deploy | docs | test | bench | tools | bridge-client
    uses: [rawdata-bridge]         # modules of this repository, by directory or name; at most 20
  demo: { role: samples }
```

- `role` replaces the role the directory gives. A module with a role is shown with it and not counted as a module, except a
  `bridge-client`: a module of its own that runs another module of the repository.
- `uses` links the module to the ones named, as kind *declared*: on the card's tree, the module cards, the repository's *Modules*
  panel and the module's page (*Uses*, *Used in*). A name several modules share is refused; name the module by its directory.
- It never makes a module: a key or a used module that names none is listed on the repository page as a problem
  (`module-declared`), and the other entries still apply. Links to other repositories come from the build files alone.

The descriptor changes what the page displays; group membership and access come from the portal's configuration. A field with a wrong
value is ignored and listed on the repository page as a problem with its location in the file, so a mistake never hides the rest. Files
over 64 KiB, YAML anchors and aliases are refused as a whole.
