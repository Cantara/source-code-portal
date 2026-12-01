# Package manifests and modules
Status: as built (modules: MR1, P-132; what readers see: MR2, P-133; languages and the links between them: MR3, P-134; Gradle, sbt and .NET: MR4, P-135; Apple: MR5, P-136; Ruby, PHP, Dart, Elixir and Deno: MR6, P-137; native and the rest: MR7, P-138; a card per module: MR8, P-140; what the repository declares: MR8b, P-142). Binding order: ../plan.md > this note.

## Scope
- `internal/feature/manifests` (feature): per repository, the build files read as untrusted input, the technology they state
  (languages, build tools, toolchain versions), their declared dependencies, and the tree of modules they make (`modules.go`).
- Internal dependencies: which catalogued repositories a repository uses and is used by, matched on the names manifests declare.
- `GET /api/v1/repos/{owner}/{name}/manifests`, a technology and dependency panel on the repository page, a section in the
  repository's Markdown; the tree on the repository's detail (`modules`), the summary's `monorepo`, and
  `GET /api/v1/repos/{owner}/{name}/modules/{modulePath}` (`internal/app/modulepage` joins the module with its package and its
  README, `docs.ModuleReadme`).
- Native and the rest (MR7, `native.go`): CMake and Meson as text (a file without `project()` is `Manifest.Part`, left out of
  the modules like a nameless `package.json`; a project is a module even when its targets are in the parts it adds), `vcpkg.json`,
  `conanfile.txt`, `.cabal` (`cabalFields`: continued lines indented deeper), `cabal.project`, `stack.yaml`, Julia's `Project.toml`,
  `MODULE.bazel` with `.bazelversion` shared, R's `DESCRIPTION` (DCF; without `Package` a `Part`) and `shard.yml`; `recognised`:
  Zig, Nim, Clojure (tools.deps, Leiningen) and Erlang give a module with its language and build tool.
- Ruby, PHP, Dart, Elixir and Deno (MR6, `ecosystems.go`): gemspecs (`X::VERSION` is `VersionFrom`, resolved by `rubyApply` from
  the `lib/**/version.rb` below, `lib/<name>/version.rb` first) and the `Gemfile` (groups `:test`/`:development` are dev) as text,
  `Gemfile.lock` and `.ruby-version` shared; `composer.json` (path repositories are members); `pubspec.yaml` (a `workspace` lists
  members, the Flutter SDK dependency makes it Flutter and marks the Flutter pair) and `melos.yaml`; `mix.exs` as text (an umbrella's
  `apps_path` is the member glob `apps/*`, `in_umbrella` a link to the sibling app); `deno.json(c)` (comments and trailing commas
  removed; a `jsr:` import named by its package, an `npm:` one as `npm:name`). Ecosystems `rubygems`, `composer`, `pub`, `hex`,
  `deno`. The pairs name the build file that marks them (`file`). `packages` adds `PubDev` and `Hex` (`pubhex.go`).
- Apple (MR5, `apple.go`): `Package.swift` (text: tools version, name, `.package(url:)` with its requirement, `.package(path:)` a
  link; the dependency is the URL without scheme and `.git`, `packageName`), Xcode's `project.pbxproj` (only the package references'
  objects are read, found by their `isa`, `pbxFields`, `pbxRequirement`; the first of each build setting; Objective-C when it has
  Objective-C sources and no Swift ones) and `contents.xcworkspacedata` (`walkXML`; the one inside a project is not read), podspecs
  and the `Podfile` (Ruby text, `stripRuby`), `Podfile.lock` a shared file for the `Podfile` beside it. `buildfile.Xcode` and
  `buildfile.Dir`: an Xcode file's module is the directory that holds its `.xcodeproj` or `.xcworkspace` (`dirOf` uses it; docs finds
  a module's README there). `limitOf`: 2 MiB for `project.pbxproj` and the lock files. `Pods` and `Carthage` are never read. The pairs
  add React Native and Capacitor (`gradleHalf`); a half inside another half is not linked again. `packages` finds a `Package.swift`
  and a podspec below the root.
- Gradle, sbt and .NET (MR4): a build file is named by `ecosystemOf` (`shared.go`: `buildNames`, `buildSuffixes` for the files
  named by their project, `sharedNames`) and known among its kind by `keyOf` (`*.csproj`), which `families` and `resolve` use;
  `lib/buildfile` names the same (`TestBuildFilesAgree`). `gradle.go` reads `settings.gradle(.kts)` (members from `include`,
  `projectDir` and `includeBuild`) and `build.gradle(.kts)` as text over the comments stripped (`strip`, `blocks`, `statements`):
  plugins give the language, `java-platform` a BOM, a build with no language plugin and no dependency is an aggregator, Java by
  default for one with dependencies; `project(":x")` is a `Local` link from the nearest settings' directory (`gradleRoot`); `libs.`
  accessors stay as they are. `sbt.go` reads `build.sbt`: every `lazy val x = project` is a project, the build's directory one is
  this manifest and the others its `Subs` at `<dir>/build.sbt`. `dotnet.go` reads solutions (`.sln` lines, `.slnx` through `walkXML`)
  and project files (`PackageReference`, its `Version` child, `ProjectReference` links, `PrivateAssets="all"` as dev), and the shared
  `Directory.Packages.props`, `Directory.Build.props` and `global.json`. Shared files (`Manifest.Shared`, `Versions`) make no module:
  `collect` (in the job and at publish, on copies so the records stay as stored) expands the `Subs`, resolves the catalog's
  accessors and plugins and the lock file's versions (`gradleResolve`), and gives .NET projects the nearest central versions,
  frameworks and SDK. What a text reader did not resolve is `Manifest.Unresolved`, the module's problem `module-unresolved`; a Gradle statement of a
  configuration the reader does not know is ignored, not unresolved (P-135). A POM dependency's fields are its element's own
  children (its exclusions name other artifacts), and a plugin's catalog alias is looked up as Gradle's accessor names it (camelCase
  kept, lower-cased as the catalog's keys). Gradle and sbt names are Maven coordinates (`family`), in a repository and in the fleet's
  dependency index alike (`Graph`, `providers`, a module's users): a Gradle build that depends on a Maven-built library is its user. `packages` reads a coordinate per Gradle build file that publishes.
- Languages and the links between them (MR3, `bridges.go`): the job asks GitHub for the repository's languages
  (`github.Source.Languages`, `GET /repos/{o}/{n}/languages`, ETag-cached; the last known kept when it fails) into
  `Modules.Languages`; `LanguagesOf` is each with 5% or more of the bytes and each language of a module that counts, the summary's
  `languages`, what `lang:` and the dashboard summary's shared language match. Files read for their presence (`marker`): UniFFI's
  `uniffi.toml`, `Generated/*.swift|*.kt`, `module.modulemap` beside `*FFI.h`; contracts (`openapi.*`, `schema.graphql`, `buf.yaml`);
  the generator configurations (`openapitools.json`, `buf.gen.yaml`, `codegen.yml`), whose blobs are read (`config`, kept by SHA, 50 a
  repository, within the run's fetch budget) for the paths they name (`refs`); the root's task runners (`runners`); and
  `Package.swift` and `*.xcodeproj` as modules of their own (`presence`, until MR5 reads them). `bridges` adds the typed links:
  `bridge` (UniFFI from the app to every crate that exports bindings; a pair's half, Tauri or napi-rs, as a link to the directory
  joined into the module; maturin to the crate `[tool.maturin] manifest-path` names; wasm-pack from a package to the crate whose `pkg/`
  it uses) and `contract` (from the module whose generator configuration names a contract to the module that holds it); each node's
  `contracts`. The Cargo reader keeps `[lib] crate-type`, the pyproject reader maturin's crate (`Manifest.CrateTypes`, `Binds`).
- What readers see (MR2): `Dashboard` adds to each product its modules (`modules`) and its largest two monorepos with their trees
  (`monorepos`, `moreMonorepos`), `Group` the count on a product's page. The web side: `web/src/entities/module/` (`tree.ts`:
  `build`, the card's rules (a folder of two or more modules a branch, more than 8 children a count `N · language`, past 3 levels
  `+N deeper`, a nested aggregator a heading linking to `#modules-<path>`, the top level capped at 12 rows), `bridges` (the links
  between languages and the pairs); `tree-view.tsx` draws them; `card.tsx` the card's section; `language.ts` the language dots);
  `web/src/features/manifests/modules.tsx` (the repository page's Modules panel, the module page), `module-route.tsx`
  (`/repos/{o}/{n}/modules/{path...}`), `trail.ts` (the trail through the parents; an aggregator's crumb is its group in the panel).
  A module's README is read by the docs job (`moduleReadmes`: `README.md` beside a build file, `internal/lib/buildfile` names the
  build files both features look for; up to 100 a repository, 256 KiB each, hidden from the document list). Search has the kind
  `module`, the tools `get_module`, llms the module's Markdown, its lines in `/llms.txt` and the repository's, its sitemap entry
  and its KCP unit (`internal/feature/llms/modules.go`, `Options.Modules`).

## Decisions
- A card per module (MR8): `GET /api/v1/groups/{group}/modules` (`modulepage.API.GetGroupModules`, an app package: it joins
  `manifests.Cards` (each module that counts, in the tree's order, with how many modules of the repository it links to and how many
  link to it), `packages.InDir` and `commits.RepoActivity` (the repository's activity through the lens `work`)). Nothing is read from
  GitHub: a commit is not tied to a module (that would mean its paths, then code), so every card of a repository carries the
  repository's activity, and the page says so. The web side: `ModulesSwitch` and `ProductCard` (with `modules`) in `features/dashboard/products.tsx`,
  the cards in `modules.tsx`; the choice per product in the cookie `scp-module-cards` (ids, the newest 50, the newest choice last), read
  by the server, which prefetches the cards of the products the dashboard still shows with modules so the first render has them. A
  module at the repository's root links to the repository (as the tree does) and names its path `(root)`; the links line names a
  bridge by its tool and a shared contract by the word `contract`, never its file.
- What the repository declares (MR8b, P-142): its own `scp.yaml`'s `modules:` (`catalog.ParseDescriptor`, `ModuleHint`: a path or
  glob, a `role`, `uses`; 50 entries, 20 uses, 200 characters a value) is handed to manifests each time the descriptor is published
  (`cmd/scp/hints.go`, `withModuleHints`, `manifests.SetHints`, the facet `module-hints`) and merged with the tree once, when either
  is published (`applyHints`, `declared` in `hints.go`, the facet `modules-declared`), so `ModulesOf` only reads it and every reader
  sees the same tree (the load check holds 50 entries of 20 uses over 300 modules). A role replaces the path's on a module, never on
  an aggregator (`roleIn` places a module's build files the same way for the dependency index, the language and the technology); a
  used module (its path, else the one module of that name or label) is a link of kind `declared`, via `scp.yaml`, unless a build
  file already links the two (declared is what no build file shows); a pattern or name that matches no module, or a name several share,
  is the problem `module-declared`. `bridge-client` counts as a module (`counted`). The descriptor's parser version
  (`descriptorParser`) makes each existing scp.yaml read once more; nothing else is asked of GitHub. A module page's `usedIn` carries
  each link's kind, so *declared* shows there.
- Declared dependencies only: no lockfiles, no registry lookups, no build tools run. The manifest says what the repository asks for.
- One recursive tree call on `HEAD` finds the files (`github.FilesWhere`: the build files and the files read for their presence only, with ETag, so an unchanged tree costs nothing); a blob is fetched
  only when its SHA changed or the parser version moved. The tree streams and only the files of the searched directories are kept, so
  a repository of any size costs only what is kept. A tree GitHub truncated (past 100,000 entries or 7 MB) is read again directory by
  directory, the searched ones only, shallow first, at most 100 calls: a giant repository keeps its manifests. A walk that meets the
  job's end, its rate floor, the rate limit or the credential fails the run (it runs again, the stored manifests kept), never stores a
  partial list.
- Discovery (`discover`, `reader.readAll`): base names `go.mod`, `go.work`, `package.json`, `pnpm-workspace.yaml`, `lerna.json`,
  `project.json` (only with a root `nx.json`), `pom.xml`, `Cargo.toml`, `pyproject.toml`; never inside `node_modules`, `vendor`,
  `testdata`, `fixtures` or a directory starting with `.`; shallow paths first, then by path; at most 1,000 (`module-ceiling` past it).
  Every member a read parent lists is read, up to 12 directories deep; the others up to 100 (`module-cut`), at most 4 deep and not
  inside `test`/`tests`. The reading repeats until no newly listed member waits. A run fetches at most 300 blobs; the rest gives
  `module-partial` and `Result.Again` (a minute). Files over 512 KiB are listed with a `too-large` problem and not fetched.
- Parsers are pure functions of the bytes with fixed bounds (1,000 dependencies per file, names 256 bytes, versions 128 bytes, every string
  through `untrusted.Text`); a parse failure is a problem on that file, never a job failure.
  - `go.mod`: `golang.org/x/mod/modfile.ParseLax`: module path, `go`, `toolchain`, `require` (`// indirect` is scope `indirect`), `tool`.
  - `package.json`: `encoding/json` into a fixed struct: `name`, `version`, `dependencies`, `devDependencies`, `peerDependencies`,
    `optionalDependencies`, `engines.node`, `packageManager`. TypeScript when `typescript` is a dependency or `tsconfig.json` sits beside it;
    the build tool from `packageManager`, else the lockfile beside it (`pnpm-lock.yaml`, `yarn.lock`, `bun.lock`, `package-lock.json`), else npm.
  - `pom.xml`: `encoding/xml` token stream (strict, no entities beyond the five predefined, depth 64, 200,000 tokens, UTF-8, US-ASCII or
    ISO-8859-1): coordinates (group and version inherited from `parent`), `parent` (scope `parent`), `dependencies` (scope `compile`
    and `runtime` are `runtime`, `provided` and `system` are `provided`, `test`), BOM imports in `dependencyManagement` (scope `import`),
    `properties`; `${name}` is replaced once from the properties and `project.version`/`project.groupId`/`project.parent.version`. Java
    version from `maven.compiler.release`, `maven.compiler.target`, `maven.compiler.source` or `java.version`.
  - `go.work` (`modfile.ParseWork`): `use` members, local `replace`; `pnpm-workspace.yaml` (YAML): `packages`, `!` excludes;
    `lerna.json`: `packages`, `npmClient`; Nx `project.json`: `name`, `implicitDependencies`. The existing readers also keep members
    (`<modules>` with its profiles', `[workspace] members`/`exclude`, `workspaces`, `[tool.uv.workspace]`), whether a file is an
    aggregator (a POM `pom` with modules, a workspace without a package, an unnamed `package.json` with workspaces) or a BOM (a POM
    `pom` with `dependencyManagement` and no modules), and its local dependencies (Cargo `path`, npm `file:`/`link:`, a Go `replace`
    with a directory, `[tool.uv.sources]` `path`).
- Modules (`build`, rules 1 to 12 of the owner's plan): a node per directory with build files (a Tauri `src-tauri/Cargo.toml` and a
  napi-rs `native/Cargo.toml` join the `package.json` above); a `package.json` with no name, no members and in no npm workspace is
  tooling, not a node. Member patterns (`member`, `globMatch`: `*`, `?`, `**` in time bounded by the lengths, 200,000 matches a
  repository) match the directories holding a build file of the lister's family; a literal member with none gives `module-missing`.
  The parent: the nearest lister (deepest ancestor, else the longest shared prefix), else the nearest node above it by directory, else
  the repository; the root's members sit under the repository; a cycle is broken at its first repeat (`module-cycle`). A node is an
  `aggregator` when all its files are, a `bom` when all its others are BOMs, else a `module`; a root aggregator is not a node. Roles
  from the first segment of the path that names one (`samples`, `deploy`, `docs`, `test`, `bench`, `tools`) or a `-tck`, `-testkit`,
  `-testutils` label; a module with a role is not counted and leaves the technology and the summary's language. Links: a local
  dependency's directory, else a name another node declares in the same namespace (npm and Nx share one); never to an aggregator. The
  list is depth first: the root module, then the root's declared members, then by path. Monorepo: two or more counted modules.
- Names: Go the module path, npm the package name, Maven `groupId:artifactId`. A dependency is internal when another catalogued repository
  declares a manifest with the same ecosystem and name; a name declared by several repositories links to each of them.
- The index (name to repositories, repository to users) is built with each snapshot, like the commit feeds; a sample's, a deployment's
  or a document's name provides nothing. A dependency that another module of the same repository declares names it (`module`); a
  repository of several modules that uses another names the modules that do (`RepoLink.modules`).
- The module problems (`module-cycle`, `module-missing`, `module-unresolved`, `module-too-large`, `module-cut`, `module-ceiling`,
  `module-partial`) are described in `GET /api/v1/rules` `modules` (`health.Describe`) and cost no health.
- Job `manifests` per repository: TTL 6 h plus `EventPush`. Tuning is constants; no config keys.

## Shapes
```go
// internal/platform/snapshot
type Manifest struct {
    Path, Ecosystem, Name, Version string // ecosystem: go | npm | maven
    Language, BuildTool                    string
    Toolchain                              []Toolchain // go, node, java
    Dependencies                           []Dependency // sorted by scope order, then name
    Problems                               []Problem
}
type Toolchain struct{ Name, Version string }
type Dependency struct{ Name, Version, Scope string } // runtime dev peer optional provided test indirect tool parent import
type Modules struct{ Nodes []Module; Runner string; Files, Of int; Problems []Problem } // the facet "modules", ModulesOf(e)
type Module struct{ Path, Name, Label, Kind, Role string; Ecosystems []string; Language, BuildTool, Version, Parent string
    Toolchains []ModuleToolchain; Members []string; Links []Link; Readme bool; Problems []Problem; Files []string }
// The manifests are the facet "manifests" (by path, Of(e)); the index "manifests" (Graph(), passed to NewPublisher) holds who
// declares a package name and who depends on whom. Repo(e, *oapi.Repo) adds the language to a summary; Summarise(s, e) feeds llms.
```

API `GET /api/v1/repos/{owner}/{name}/manifests`: `technology` (languages, build tools, toolchains with their versions), `manifests`
(each dependency carries `repo` when it is internal), `uses` and `usedBy` (repository references with the names that link them),
`freshness`. Weak ETag as every API response; an old address answers 308.

## Tests
- `internal/feature/manifests`: `TestGoMod`, `TestPackageJSON`, `TestPOM` (inheritance, interpolation, scopes), `TestPOMHostile` (deep nesting,
  entity declarations, token counts, invalid encodings), `FuzzParsers` (no panic, bounds hold), `TestJob` (discovery rules, blob reuse by
  SHA, too-large files, empty repositories), `TestAPI`; `modules_test.go`: `TestModules` and `TestModuleFacts` (the plan's fixtures node
  by node: a Maven parent and a BOM, four levels of nesting, globs and excludes, a root module, npm and nested pnpm workspaces, tooling,
  a mixed repository, nesting by directory, the Tauri pair, a cycle, a missing member, roles, links), `TestModuleLimits` (a deep member
  past the cap, the cap, the fetch budget over two runs, the ceiling), `TestGlob`, `TestGlobHostile`, `TestModuleAPI`;
  `internal/app/modulepage` `TestGetModule` (a module three levels deep with its parent, its README and an image resolved against
  its folder, a dependency on a module of the repository; 404 for the root, an aggregator and an unknown path); the load check holds a
  repository of 300 modules. MR2: `docs` `TestModuleReadmes`, `llms` `TestModules` (the module's Markdown, `/llms.txt`,
  `/knowledge.yaml`), the Vitest `entities/module/tree.test.ts` (each rule of the card's tree by name), the leak and twin tests (a
  private repository's module, its routes, search and `get_module`), and `web/e2e/modules.spec.ts` (the card, the panel and a module
  page three levels deep at 1280 and 375 px in both themes with axe; search; the Markdown answer).
- `internal/platform/snapshot` `TestDependencyIndex` (both directions, several providers, self-reference ignored); end to end in
  `cmd/scp/run_test.go`; the panel in `web/src/app/views.test.tsx` and the Playwright smoke.
