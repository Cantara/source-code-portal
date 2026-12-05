---
title: "What the portal reads from a repository"
description: "For repository owners: the README and documents, the build files, languages, dependencies, licence, topics, forks and archived repositories."
group: Repositories
order: 50
---

# What the portal reads from a repository

The portal shows every public repository of the configured organisations and user accounts, and the private ones when it is set up
for them ([Who sees what](visibility.md)). This page is for repository owners: what the portal reads from a repository, the limits
of each read and how the result is shown. It only reads: nothing in a repository is run, built or changed.

## What is read

| What | Read from |
|---|---|
| Name, description, homepage, topics, licence, stars, open issues, last push, whether it is a fork or archived | the repository on GitHub |
| README | a `README` file (any case and extension, `README.md` preferred) in `.github/`, else the root, else `docs/` |
| Documentation | up to 50 Markdown files (`.md`, `.markdown`) under `docs/`, in path order |
| Latest commits | the 30 newest commits of the default branch on the repository's page; the history that is read is in [Commits and the work that counts](commits.md) |
| Open pull requests and issues | GitHub's listings ([Pull requests and issues](pulls-and-issues.md)) |
| Release | the latest GitHub release ([Releases](releases.md)) and the newest version of a package the repository publishes ([Published packages](packages.md)) |
| Title, owners, lifecycle, tags, links | the optional `scp.yaml` descriptor ([The scp.yaml descriptor](descriptor.md)) |
| Technology and dependencies | the build files ([below](#build-files)) |
| Modules | the same build files ([Modules](modules.md)) |
| Health | all of the above ([Health](health.md)) |

Stars are read and served by the [JSON API](api.md); no page draws them.

## The README and the documents

The README is found as GitHub finds it: in `.github/`, then the root, then `docs/`. In one directory `README.md` comes first, then
the others by name. A README that is not Markdown (`.adoc`, `.rst`, `.txt`) is shown as plain text; one without an extension is
read as Markdown when its start looks like Markdown.

The documents are the Markdown files under `docs/`, at any depth: the first 50 in path order. The README is listed once, also when
it lies in `docs/`. The repository's page shows the README and lists the documents in its *Documentation* card. Each document has a
page of its own at `/repos/{owner}/{name}/docs/{path}`, the path without its extension, with a table of contents of its second and
third level headings (*On this page*).

A symbolic link is not read as a document or README: link the README to the file you want shown, or keep the file itself.

A document's front matter (with LF or CRLF line endings) may set `title`, `description`, `order` (a whole number from 0; lower
comes first) and `hidden: true` (rendered and linkable, but not listed):

```markdown
---
title: Installing
order: 1
---
```

Without a `title` the document is named by its first top-level heading, else by its file name; without a `description` its first
paragraph is used. Documents without an `order` come after those with one, by path. Front matter is one YAML mapping of at most
16 KiB without anchors or aliases; a block that is not, is left in the text.

The limits:

| Limit | What happens past it |
|---|---|
| 50 documents under `docs/` | the rest, in path order, are not read |
| 512 KiB a file | the first part is shown, cut at a line, with *Only the first part of this document is shown.* and the link to the file on GitHub |
| 1 MiB a file | the file is not fetched; its page says it is too large and links to it on GitHub |
| a file that is UTF-16 or not text | its page says it is not in a supported format and links to it on GitHub |

## Rendering

Documents render as GitHub-flavoured Markdown: tables, task lists, strikethrough, autolinks, footnotes, alerts (`> [!NOTE]`,
`[!TIP]`, `[!IMPORTANT]`, `[!WARNING]`, `[!CAUTION]`) and highlighted code blocks. A code block over 4 KiB is shown without
highlighting. A document of an extreme shape (very deep nesting, one paragraph of more than 40 KiB) is shown as plain text.

### Diagrams

A ` ```mermaid ` block is drawn as a diagram, with every diagram type of Mermaid 12.4: flowcharts, sequence, class, state and
entity-relationship diagrams, Gantt charts, pie and XY charts, git graphs, mind maps, timelines, Sankey, C4, architecture, kanban,
block, packet, radar, treemap, Venn and the others. The drawing follows the portal's light or dark theme and its colours, and a
node whose fill the diagram sets gets a label colour that reads on it. Each diagram has:

- **Source** and **Copy**: the block's text, shown in place of the drawing or copied.
- **SVG** and **PNG**: the drawing as a file.
- **Expand**, from the toolbar or the ⤢ button in the drawing's corner: the drawing opens in a dialog over the page (on a phone, the
  whole screen), with zoom (the buttons, Ctrl or ⌘ with the wheel, a pinch, `+`, `-` and `0`) and dragging to pan. Once zoomed, ↺
  resets the zoom. **Close**, ✕ or Esc closes it. Where the browser allows it, **Full screen** in the dialog fills the screen.

Other blocks are drawn the same way, with the same tools:

- ` ```dot ` or ` ```graphviz `: a Graphviz graph (Graphviz 16.1 compiled to WebAssembly; the graph's `layout` attribute picks
  `dot`, `neato`, `fdp`, `sfdp`, `circo`, `twopi`, `osage` or `patchwork`), in the portal's colours where the graph sets none. Images a graph names are not drawn.
- ` ```geojson ` and ` ```topojson `: a map of the shapes on a plain outline of the world's land, with no map tiles, so a map asks
  no server for anything. A shape takes GitHub's `stroke`, `fill`, `marker-color`, `fill-opacity` and `stroke-opacity` (colours as
  hex) and shows its `name`, `title` or `id` on hover. A map wider than a quarter of the globe is drawn in the Equal Earth projection,
  a smaller one in Mercator.
- ` ```stl `: a 3D model from ASCII STL, turned by dragging, zoomed with the wheel or a pinch, saved as a PNG of the view.

A diagram that cannot be drawn stays a code block, with the reason under it. Without JavaScript, and in the Markdown answers
and `llms.txt`, a diagram is its source. Mermaid's `accTitle` names the diagram for screen readers, a map its number of shapes and
a model its number of triangles. PlantUML is not drawn: it needs a server of its own, and a public one would see a private
repository's diagrams.

A diagram is drawn in a frame of its own (`/_render/`), sandboxed so that nothing in it can reach the page, the portal's cookies or
its API: the diagram's text is the repository's, and Mermaid runs in its strict mode, where labels are text and `click` links and
callbacks do nothing. A page loads a renderer only when it has a block for it, and each Mermaid diagram type only when it is
drawn.

### Formulas

Formulas are written as on GitHub, in LaTeX: `$…$` within a line, `$$…$$` on lines of their own, and a ` ```math ` block. They
are rendered by the portal's server to MathML, which the browser draws with its own maths font, so a page with formulas loads no
script for them, and they read the same without JavaScript. `$` before a digit or after a space does not close a formula, so prices
stay text; `\$` is a dollar sign. A formula that cannot be read, or one past 4 KiB, stays its source, marked as an error. A
document's formulas past the 1,000th, or past 5 seconds of rendering, stay their source unmarked. MathML written as raw HTML is kept
too, its elements and attributes held to the same list. Links, pictures and HTML within a formula (`\href`, `\url`, `\includegraphics`, `\htmlStyle`) are not supported. The
Markdown answers and `llms.txt` keep the TeX.

Relative links to other documents stay in the portal. A relative link to any other file or directory of the repository goes to it
on GitHub. `http`, `https` and `mailto` links are kept, and a link of another scheme loses its address and keeps its text.

Images, relative ones and `https` ones from other hosts, are served by the portal: PNG, JPEG, GIF, WebP, BMP, ICO, AVIF and SVG up
to 5 MiB. Images outside the root, `.github/` and `docs/` are found in up to five other top-level directories. A symbolic link is
no image. An image the portal cannot serve (another scheme, a path above the repository's root) is replaced by its alternative
text. `srcset` is dropped. An image from another host is fetched by the portal, over `https` from a public address only, and kept
for an hour, so a reader's browser never contacts that host.

A picture for each theme is written as on GitHub, and shown in the portal's theme (which a reader can set apart from the system's):

- a `<picture>` with a `<source media="(prefers-color-scheme: dark)" srcset="…">`: its first address is the dark theme's picture,
  a source for `light`, else the `<img>`, the light theme's; a `<picture>` with other sources is its `<img>`;
- an image whose address ends in `#gh-dark-mode-only` or `#gh-light-mode-only`.

Emoji shortcodes (`:tada:`, `:+1:`) are the emoji, as GitHub lists them; one GitHub draws as a picture only (`:octocat:`) stays its
shortcode.

Raw HTML in Markdown is rendered like Markdown and then cleaned: scripts, styles, forms and embedded frames are removed, and so are
inline SVG, audio and video. Only a fixed list of elements and attributes is kept.

## Build files

Manifests are read, never run: the portal shows what they declare. These build files are read:

| Ecosystem | Build files | Files they share |
|---|---|---|
| Go | `go.mod`, `go.work` | |
| npm, pnpm, Lerna, Nx | `package.json`, `pnpm-workspace.yaml`, `lerna.json`, Nx's `project.json` (with an `nx.json` at the root) | |
| Maven | `pom.xml` | |
| Rust | `Cargo.toml` | |
| Python | `pyproject.toml` | |
| Gradle | `settings.gradle(.kts)`, `build.gradle(.kts)` | `gradle/libs.versions.toml`, `gradle.lockfile` |
| sbt | `build.sbt` | |
| .NET | `.sln`, `.slnx`, `.csproj`, `.fsproj`, `.vbproj` | `Directory.Packages.props`, `Directory.Build.props`, `global.json` |
| Swift and Xcode | `Package.swift`, Xcode's projects (`*.xcodeproj`) and workspaces (`*.xcworkspace`) | |
| CocoaPods | `*.podspec`, `Podfile` | `Podfile.lock` |
| Ruby | `*.gemspec`, `Gemfile` | `Gemfile.lock`, a gem's `lib/**/version.rb`, `.ruby-version` |
| PHP | `composer.json` | |
| Dart | `pubspec.yaml`, `melos.yaml` | |
| Elixir | `mix.exs` | |
| Deno | `deno.json(c)` | |
| C and C++ | CMake's `CMakeLists.txt`, Meson's `meson.build`, `vcpkg.json`, Conan's `conanfile.txt` | |
| Haskell | `*.cabal`, `cabal.project`, `stack.yaml` | |
| Julia | `Project.toml` | |
| Bazel | `MODULE.bazel` | `.bazelversion` |
| R | `DESCRIPTION` | |
| Crystal | `shard.yml` | |
| Zig, Nim, Clojure, Erlang | `build.zig.zon`, `*.nimble`, `deps.edn` and `project.clj`, `rebar.config`: recognised for their module, language and build tool alone, no dependencies | |

Which of a repository's build files are read (how deep, how many, the directories never read) is in
[Modules](modules.md#what-is-read-and-the-limits). A build file that is too large or does not parse is listed with the problem. At
most 1,000 dependencies a file are kept.

The repository's page shows the result in its *Technology* card (languages, build tools, toolchains, *Uses*, *Used by*) and its
table of dependencies.

### What each build file gives

From `go.mod` the module path, the `go` and `toolchain` versions, `require` (`// indirect` shown as indirect) and `tool`; from
`package.json` the name, version, `engines.node`, `packageManager` (or the lockfile beside it) and the four dependency fields (the
language is TypeScript when `typescript` is a dependency or a `tsconfig.json` lies beside it); from `pom.xml` the coordinates
(inherited from `parent`), the parent, the dependencies with their scopes, BOM imports and the Java version from
`maven.compiler.release` (or `target`, `source`, `java.version`), with `${property}` references replaced from the POM's own
properties; from `Cargo.toml` the package, `rust-version` and the dependency tables (dev, build and target-specific ones included);
from `pyproject.toml` the project (PEP 621 or Poetry), `requires-python`, the dependencies, optional dependencies and dependency
groups, and the build tool from the build backend (or `uv.lock`, `poetry.lock` and `pdm.lock` beside it); from a .NET project the
name (`PackageId`, else `AssemblyName`, else the file's), `Version`, the target frameworks and its `PackageReference`s (a version
from `Directory.Packages.props` when it gives none), the SDK from `global.json`; from `composer.json` the name, version,
`require.php`, `require` and `require-dev`; from `pubspec.yaml` the name, version, `environment`, `dependencies` and
`dev_dependencies` (the Flutter SDK a Flutter package); from `deno.json(c)` the name, version and `imports` (`jsr:` and `npm:`);
from `vcpkg.json` the name, version and dependencies (`version>=` as `>= v`, a `host` one a tool); from `conanfile.txt`
`[requires]`, `[tool_requires]` and `[build_requires]`; from `stack.yaml` the resolver; from Julia's `Project.toml` the name,
version, `[deps]` (with their `[compat]`) and `julia`; from R's `DESCRIPTION` `Package`, `Version`, `R` and `Depends`, `Imports`,
`LinkingTo` and `Suggests`; from `shard.yml` the name, version, `crystal` and its dependencies. Zig, Nim, Clojure and Erlang builds
give their module, language and build tool and no dependencies.

From an Xcode project its name, `MARKETING_VERSION`, `SWIFT_VERSION`, the deployment targets and its Swift
package references, its language Swift (Objective-C when its sources are); from `Podfile.lock` the version a pod in the `Podfile`
beside it is locked to.

How a build file lists the members of a workspace or a parent, and how a dependency with a local path links two modules, is in
[Modules](modules.md#where-members-are-listed).

### Build files read as text

Gradle's and sbt's build files are programs. They, and the other files in this list, are read as text, never run, and only these
forms are understood:

- `build.gradle(.kts)`: the `plugins { }` block (`id("x")`, `id 'x'`, `` `java-library` ``, `kotlin("jvm")`,
  `alias(libs.plugins.x)`) and `apply plugin: 'x'`, which give the language (Java, Kotlin, Groovy, Scala) and, for `java-platform`,
  a BOM; `group` and `version` as literal strings; `java { toolchain { languageVersion = JavaLanguageVersion.of(N) } }` or
  `sourceCompatibility`; in `dependencies { }` a configuration (`implementation`, `api`, `compileOnly`, `runtimeOnly`, the `test`
  ones, `annotationProcessor`, `kapt`, `ksp`) with `"g:a:v"`, `group: "g", name: "a", version: "v"`, `libs.x.y` (through the version
  catalog), `kotlin("x")` or `platform(...)` around one, or `project(":x")`, a link to that module. A version the lock file holds
  fills in a dependency written without one. A statement of a configuration of your own is ignored.
- `Package.swift`: the `// swift-tools-version:` line; `Package(name: "x"`; `.package(url: "u", from: "v")`, `exact:`, a range
  `"a"..<"b"`, `branch:` or `revision:` (the dependency is the URL without its scheme and `.git`); `.package(path: "p")`, a link.
- a podspec: `s.name`, `s.version`, `s.dependency 'x', 'v'`, `s.swift_version` (Swift, else Objective-C), `s.platform` and
  `s.ios.deployment_target`; a `Podfile`: `platform :ios, 'v'`, `pod 'x', 'v'` and `pod 'x', :path => 'p'` (a link).
- a gemspec: `spec.name`, `spec.version` (a literal, or `X::VERSION` when `lib/**/version.rb` holds `VERSION = "v"`),
  `add_dependency`, `add_runtime_dependency`, `add_development_dependency`, `required_ruby_version`; a `Gemfile`: `gem 'x', 'v'`
  (in a `:test` or `:development` group: development), `gem 'x', path: 'p'` (a link), `ruby 'v'`; `Gemfile.lock` gives the version a
  gem written without one is locked to.
- `mix.exs`: `app: :x`, `version: "v"`, `elixir: "~> v"`; in `deps` the tuples `{:x, "~> v"}`, `{:x, github: ...}`,
  `{:x, path: "p"}` and `{:x, in_umbrella: true}` (links), `only: :test`.
- `CMakeLists.txt`: `project(Name VERSION v LANGUAGES ...)`, `cmake_minimum_required(VERSION v)`, `set(CMAKE_CXX_STANDARD N)`.
  `meson.build`: `project('name', 'c', 'cpp', version: 'v')`, `dependency('x', version: 'v')`.
- a `.cabal` file: `name:`, `version:`, `tested-with:` and each `build-depends:` list (continued lines included). `MODULE.bazel`:
  `module(name = "x", version = "v")`, `bazel_dep(name = "x", version = "v")` (`dev_dependency = True`: development).
- `build.sbt`: `name`, `organization`, `version` and `scalaVersion` (`ThisBuild /` ones too);
  `libraryDependencies += "g" %% "a" % "v"` and `++= Seq(...)` of those.

A dependency written another way (a variable, a function, a loop) is not guessed: the module shows the problem *read as text: N
dependencies or members not resolved* ([the problems of reading modules](modules.md#problems-of-reading)).

## Languages

A repository's languages are each language GitHub counts with at least 5% of its bytes, with its share, and each language of a
module of its own ("Rust 55% · Swift 40% · TypeScript"). `lang:` in [search](search.md) and the language a product's members share
match any of them. A module with a role (a sample, a test kit) adds no language.

## Dependencies between repositories

A dependency whose name another catalogued repository declares in the same ecosystem (a Go module path, an npm package name, a
Maven, Gradle or sbt `groupId:artifactId`, a .NET package) links the two repositories: each page lists what it uses and what uses
it. Gradle and sbt names are Maven coordinates, so a Gradle build that depends on a library built with Maven is its user. A name
several repositories declare links to each of them. The name of a sample, a deployment or a documentation module provides nothing.

Only declared dependencies count: no registry is asked what a dependency itself depends on.

## Licence, topics, forks and archived repositories

- **Licence**: the licence GitHub detects, by its SPDX id. A public repository without one has a [health](health.md) finding.
- **Topics**: the repository's topics on GitHub. A product can take its members by topic ([Products and groups](groups.md)), and
  `topic:` in [search](search.md) matches them and the descriptor's `tags`.
- **Forks**: a fork of another repository is read like any other and carries the mark *Fork*. It is left out of the pages and the
  API until the reader asks for it (*Show forks (N)* on the dashboard and the product's page, *Forks* in *Settings*), unless the
  portal shows forks by default or a product names the fork ([Connect GitHub](github.md#forks)).
- **Archived**: an archived repository has no health score, leaves its product and is listed on the *Archive* page
  ([Archive](archive.md)). Its page carries the mark *Archived*.

## How soon a change shows

Changes show within seconds when the portal's webhook is set up (within a couple of minutes when it reads the GitHub App's delivery
log instead, `webhook.catch_up`), otherwise after the next scheduled check: a push is noticed within the listing interval, five
minutes by default. The set-up of both is in [Connect GitHub](github.md). A file that did not change is not fetched again.
