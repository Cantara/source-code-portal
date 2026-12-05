# Changelog

Notable changes, newest first. Versions follow [Semantic Versioning](https://semver.org/): each release after 2.0.0 bumps the patch
version unless a minor or major bump is decided for it. The GitHub release of each tag lists every change from its Conventional Commit
subjects.

## Unreleased

## 2.3.4

Expanding a diagram works on every device, the iPhone included. No key, schema or permission changes.

- **Expand opens a diagram as a dialog over the page, on every device.** Expand in a diagram's toolbar and the ⤢ button in its corner
  open the drawing in a dialog over the dimmed page; on a phone it takes the whole screen. ✕, Close or Esc closes it. Where the
  browser allows it, Full screen in the dialog fills the screen; an iPhone, whose Safari has no full screen for a page, has the
  dialog. A 3D model in a view taller than wide now fits from side to side.

## 2.3.3

A fix to the diagram frame's controls. No key, schema or permission changes.

- **The ⤢ button in a diagram's corner opens full screen.** It reset the zoom, which did nothing until a diagram was zoomed, though
  it looks like the usual full-screen button. It now toggles full screen for every diagram, graph, map and model (a model had no
  button in its corner); ↺ resets the zoom and shows only once zoomed.

## 2.3.2

Renderers in documents: Mermaid diagrams, Graphviz graphs, maps and 3D models drawn in a sandboxed frame, formulas as MathML
from the server, pictures per theme and emoji shortcodes. A patch release by the owner's decision (P-159). No key,
schema or permission changes. Stored documents are rendered again once after the upgrade.

- **Mermaid diagrams in documents.** A ` ```mermaid ` block in a README, a document, a module's README or a release's notes is
  drawn as a diagram in the portal's theme, every diagram type of Mermaid 12.4, with its source, copy, SVG and PNG downloads, full
  screen, zoom and pan. It is drawn in a sandboxed frame (`/_render/`), so the repository's text never reaches the portal's page;
  without JavaScript it stays code. The pages' policy allows frames from the portal (`frame-src 'self'`).
- **Formulas in documents.** `$…$`, `$$…$$` and ` ```math ` blocks are rendered on the server to MathML, as GitHub writes them;
  prices stay text, and a formula that cannot be read stays its source. The sanitiser lets MathML through.
- **Pictures per theme and emoji.** A `<picture>` with a dark source, and images marked `#gh-dark-mode-only` or
  `#gh-light-mode-only`, show the picture for the portal's theme; emoji shortcodes such as `:tada:` are the emoji.
- **Graphviz graphs, maps and 3D models in documents.** ` ```dot ` and ` ```graphviz ` blocks are drawn with Graphviz,
  ` ```geojson ` and ` ```topojson ` as maps on an outline of the land (no map tiles), and ` ```stl ` as a 3D model that turns, all
  in the same sandboxed frame as Mermaid, with the same source, copy, download and full-screen tools. Stored documents are rendered
  again once (pipeline 7).

## 2.3.1

A fix for the upgrade to 2.3.0: what an older parser made is read again at the start, so the modules show at once. No key, schema or
permission changes.

- **An upgrade reads again at once what an older parser made.** After 2.3.0 a repository's modules showed only when its manifests job
  next came round, up to 6 hours later, because the stored schedule held across the restart. Now an item made by an older version of
  its job (the build files' parser, the documents' pipeline, the descriptor's parser) is due at the start, behind new work and pushes,
  paced by the rate floors.

## 2.3.0

Modules: a repository that holds several projects is read as a tree of modules in some 30 build systems, drawn on the product's
card, in a Modules panel and on a page per module, or as a card per module; a product card in one of four styles. And the fixes of
a full code review of the Go server and the web UI, two of them critical for privacy. No configuration key is required, the store's
schema does not change, and nothing new is asked of GitHub. After the upgrade every repository's build files and documents are read
once more (new parser versions), and sessions signed in with a bearer token sign in again once.

- Internal: `make check` no longer runs the 1,000-repository load, the index-size check or the rehearsals; they are `make measure`,
  run before a release and after a change to the store, the snapshot or the search index. The gate takes about half the time (2 min 50 s locally, from about 5½).
- **Privacy fixes.** A private, internal or uncatalogued repository's Maven parent POM is no longer looked up on Maven Central (it is
  part of its packages' names), nor anything when `packages.public` is off. In the enterprise mode every signed-in person counts as a
  private viewer, so no analytics tracker runs on their pages and their reads leave the audit line; and an administrator's *Who sees
  what* lists only the repositories their own GitHub access reads.
- **Credentials kept straight.** A token's sign-in session ends when the token's secret is replaced (the sessions signed in with a
  token before this release end once at the upgrade: sign in with the token again). In the enterprise mode a token
  of a source taken out of the configuration no longer stops the portal at start, and a listing that ends after a person linked a
  new token no longer writes onto the new one. The personal edition no longer makes a new vault key, losing its stored credentials,
  when the keychain that holds the key cannot be read once (locked, a run over SSH): it stops and says so.
- **Jobs and views that kept stale or partial data.**
  - A source with one failing account backs off again instead of being listed every 30 seconds.
  - A large monorepo's walk that meets the rate floor or the job's end no longer stores a partial list of its modules.
  - A pull request that changed while GitHub's GraphQL failed is asked again at the 10-minute retry.
  - A repository with many branches shows its 10 newest.
  - The public view's live updates move again on a portal with a hidden fork and a private repository.
  - An index that fails to build is never served over a repository the view no longer holds.
  - Search no longer re-reads hidden forks and private repositories on every publish.
- **What counts as whose work.**
  - A coding agent's pull requests and issues count as people's work, as its commits do, so an agent's pull request waiting for review is scored as waiting for review.
  - A GitHub App's commit login is kept, so an App with a person-like git name counts as automation and an agent configured by its App login is an agent.
  - A release with no date (a Swift or Go tag) no longer gives an "Unreleased … 292 years ago" finding.
  - A licence GitHub cannot name shows as "other" everywhere, as the badge already did, and the dashboard card names the licence by its short name.
- **What the readers read.**
  - A Maven dependency with exclusions is no longer recorded as the excluded artifact.
  - A Kotlin module applied by a camelCase catalog alias is read as Kotlin.
  - An unknown Gradle configuration no longer marks a module "Read as text".
  - A Gradle or sbt build that depends on a Maven library of the fleet is listed as its user.
  - Packages are found as deep as the modules (12 directories).
  - Front matter with Windows line endings is read.
  - A symlinked README or document is no longer rendered as its target's path.
  - The module tree draws no invented folder for modules listed from a sibling directory.
  - A module page shows only its own links between languages.
- **The API's edges.**
  - A search page past the best 1,000 hits answers 400, never a 500 from an overflow.
  - The contract allows every toolchain name the readers send and the prerequisite feature `languages`.
  - An assistant answer ends after 5 minutes, so a stalled provider no longer holds a viewer and a concurrency slot.
  - Removing one's GitHub token on `/github` no longer shows an error.
  - `/releases` no longer shows one source's list under another's choice.
- **Editing in the web UI.**
  - A text filter keeps what is typed while the address catches up: a trailing space or a key typed during the load is no longer lost.
  - The product page's name filter no longer drops keys or jumps the caret to the end.
  - The design mode and Who sees what save with the revision their draft started from, so another admin's save in between is refused, not overwritten.
  - `/present` never reloads while its design mode is open.
  - Telling a screen *On a wall* or *Not a wall* in the tap bar wins over the address's `?profile=`.
- **The dashboard, the navigator and the assistant.**
  - The telemetry's Pull requests tile opens the list it counts: people's, when the work that counts leaves automation out.
  - Two products elements no longer drop each other's *A card per module* choices.
  - A card with its footer hidden counts the findings past its list in the header.
  - The *One card* / *A card per module* switch keeps the keyboard focus.
  - A navigator address copied with `?page=N&sha=X` opens the commit's page once the history has grown.
  - `/ask` tells screen readers a failed or stopped answer, and never repeats an earlier one.
- **What a repository declares of its modules.** A repository's own `scp.yaml` can say what its build files cannot: `modules:` maps a
  module's directory or a glob to a `role` (now with `bridge-client`, which counts as a module) and to the modules of the repository
  it `uses`. Such a link is shown as *declared* on the card's tree, the module cards, the Modules panel and the module page; a key or
  name that matches no module is a problem on the repository page (`module-declared`). It works the same for every reader's modules.
  Nothing new is read from GitHub; each existing `scp.yaml` is read once more after the upgrade.
- **A card style.** A product card is drawn in one of four styles: *Full* (as before), *Modules* (the module tree first), *Distilled*
  (people against automation, a tile per repository, the findings as chips) and *Compact* (a few lines). An administrator sets the
  portal's style, and any part over it, in the design mode or in scp.yaml (`card:` on the `products` element); a reader picks their own
  in Settings. The switch to a card per module moves into the card's header. A card always counts the findings it does not draw (`+N`
  after the chips, `N findings` in the footer when the style hides them, in the header when the footer is hidden too), and its member tiles are told to screen readers. `card:` is the
  dashboard's alone: `/present` draws tiles and refuses it. The operators' plugin (`run-scp` 1.17.1) knows `card:`.
- **A card per module.** A product with modules has a switch on its dashboard card: *One card* or *A card per module*, kept per
  product in the reader's browser. As module cards, each module that counts shows its language, build tool, version, package and
  newest release and its links, with its repository's commits (a module has no activity of its own: that would mean reading code).
  `GET /api/v1/groups/{group}/modules` answers the cards (`docs/api.md`). A module at the repository's root links to the repository.
  Nothing new is read from GitHub.
- **Modules of a repository.** A repository that holds several projects is read as a tree of modules, nested at any depth: Maven
  parents and their modules (profiles included), Cargo, npm, pnpm, Lerna, Nx, uv and Go workspaces, and the projects of a mixed
  repository side by side. A Tauri or napi-rs app is one module. Samples, deployments, documents, test kits, benchmarks and tools are
  read with their role and not counted. The repository's detail carries `modules`, its summary `monorepo`, and
  `GET /api/v1/repos/{owner}/{name}/modules/{modulePath}` answers for one module with its dependencies, the repositories and modules
  that use it and its package. Every member a parent lists is read; up to 100 other build files, 1,000 in all, 300 a run; each cut is
  a problem described in `GET /api/v1/rules` (`modules`) that costs no health. Packages are looked for four directories deep.
  Nothing new is asked of GitHub, no key changes, and the store's schema does not change; the build files are read again once.
- **Readers see the modules.** A product's card draws each monorepo's tree (the largest two), every module a link to its own page,
  `/repos/{owner}/{name}/modules/{path}`, with its build file, its place in the repository, what it uses and what uses it, its package
  and its own README. The repository page has a Modules panel; the card, the product table and the product's page count modules,
  and the product's page shows the monorepos only on request. Search has the kind `module`, agents the tool `get_module`, and
  `get_repository`, `/llms.txt`, the sitemap and `/knowledge.yaml` list the modules. A module's README is read beside its build file.
- The action of a finding on a repository's Health card is underlined, so it is told from its sentence without colour.
- **A job keeps to its share of the rate limit while it runs.** The share of a credential's GitHub limit each kind of job leaves
  for the others (40% first reads, 15% refreshes, 2% pushes and webhooks) was checked only when a job started; a large job could then
  spend far into it. Now a job stops before the request that would go below its share and runs again when the limit resets
  (`scp_sync_jobs_total{result="floor"}`).
- **Native builds and the rest.** CMake and Meson projects (with vcpkg and Conan beside them), Haskell (Cabal, `cabal.project`,
  Stack), Julia, Bazel's `MODULE.bazel`, R's `DESCRIPTION` and Crystal's `shard.yml` are read as modules with their dependencies; Zig,
  Nim, Clojure and Erlang builds are recognised with their language and build tool. A `CMakeLists.txt` or `meson.build` without a
  `project()` is part of its parent's build.
- **Ruby, PHP, Dart, Elixir and Deno.** Gemspecs and Gemfiles (with their lock file, a gem's `version.rb` and `.ruby-version`),
  `composer.json` with its path repositories, `pubspec.yaml` with pub and melos workspaces, `mix.exs` with an umbrella's apps, and
  `deno.json(c)` with its workspace are read as modules. A Flutter app is one module with its iOS and Android halves. pub.dev and Hex
  are package registries (`packages.registries[]` `ecosystem: pub` or `hex`; `packages.public` asks pub.dev and hex.pm).
- **Swift, Xcode and CocoaPods.** Swift packages, Xcode projects and workspaces, podspecs and Podfiles (with their lock file) are
  read as modules with their dependencies and links; an Xcode app is a module in the directory that holds its `.xcodeproj`. A React
  Native or Capacitor app is one module with its iOS and Android halves. A `Package.swift` or podspec below the root is a package.
- **Gradle, sbt and .NET.** The modules of a Gradle build (`settings.gradle(.kts)`, each `build.gradle(.kts)`, the version catalog and
  lock file, nested builds), an sbt build (each project `build.sbt` defines) and a .NET solution (`.sln`, `.slnx`, each project file,
  central package versions, `global.json`) are read with their dependencies and the links between them. Gradle's and sbt's files are
  read as text with the forms the repository guide lists; what is written another way is counted as not resolved, never guessed.
  Every Gradle subproject that publishes is a package of its own.
- **Languages and the links between them.** A repository's languages are its real mix: each language GitHub counts with at least
  5% of the bytes, with its share, and each language of a module of its own; `lang:` and the language a product shares match any of
  them. The portal reads GitHub's languages of each repository (the Metadata permission every source already has). Modules are
  linked across languages from their files: UniFFI, Tauri, napi-rs, maturin, wasm-pack, and an API contract (OpenAPI, GraphQL,
  buf) to the module whose generator configuration names it; the links are a line under the card's tree, and the Modules panel names
  each module's contracts and the task runner (`just`, Task, mise and `make` beside Nx, Turborepo and Lerna). A Swift package or
  an Xcode project is a module.

## 2.2.25

Fixes from the review of 2.2.24. Nothing new is asked of GitHub, no key changes, and the store's schema does not change.

- **A rate limit pauses the source again**: since 2.2.24 a rate limit or a refused credential on one account of a source was taken for
  that account's failure, and the source listed again every minute while the limit lasted. Now the source pauses until GitHub's reset.
- **An account GitHub no longer has** (deleted or renamed) lists nothing, and its repositories leave after the confirming listing,
  instead of the source listing every minute and keeping them for ever.
- **A failing account backs off**: the listing runs again in a minute, then two, four, up to `catalog.reconcile_interval`. Its
  repositories are kept as they were, so a repository deleted just before still leaves.
- **No webhook event is lost to discovery**: an event of a repository the portal does not know yet is kept like any other, so one
  that arrives right after a restart is acted on. A repository created within 15 seconds of another gets a listing when those 15
  seconds end, and a repository the source leaves out (`exclude`, private) causes at most one listing an hour.
- **Admin, GitHub, Sources** shows only the accounts the source reads, spelled as on GitHub, and "accounts: not read yet" for an App
  source not listed since the start. A source that is polled no longer gets warnings about webhook events.
- **Contributors**: `.claude/skills/go-review/`, a review of the Go code as it is, one area at a time.

## 2.2.24

With a GitHub App, the repositories selected on the App's installation are what the portal reads: selecting or removing one on
GitHub is the whole configuration. Nothing new is asked of GitHub, and the store's schema does not change. New keys are optional.

- **The App's selection is what the portal reads** (operator guide 1): an App installed on an organisation now lists the
  installation's repositories, as one on a user account already did. *Only select repositories* gives exactly those, *All
  repositories* all of them; the organisation's other public repositories no longer come in, so `exclude` lists that kept them out
  can go. An App on *All repositories* reads what it read before.
- **New repositories appear at once**: adding one to the installation lists that account straight away, and so does a push from a
  repository the portal does not know yet (at most once every 15 seconds per source). Uninstalling or suspending the App on an
  account, or deselecting every repository, empties that account after the confirming listing; a token's empty listing still keeps
  the last catalogue.
- **One account failing does not stop the others**: an account of a source that fails to list keeps its repositories while the
  others are listed, and the listing runs again in a minute.
- **A whole account as a group**: a group with `sources` and no `match` takes every repository of those sources.
- **An App's own webhook secret**: `github.sources[].app.webhook_secret_file`, for Apps that do not share `webhook.secret_file`; a
  delivery signed with any configured secret is accepted.
- **Admin, GitHub, Sources** says per account whether the App reads the selected repositories or all of them.
- **The operator plugin** (`run-scp` 1.15.0) names every scp.yaml key with its default.

## 2.2.23

A deployment can name its own AI assistants, so their commits count as work with AI. The new key `commits.assistants` is optional;
without it nothing changes. Nothing new is asked of GitHub, and the store's schema does not change. Every commit the portal holds is
classified again at the first start, so the counts are right at once, with nothing read again from GitHub.

- **Your own assistants** (operator guide 2.4.7): each has a `name`, the `authors` that are it as a coding agent (a login or name),
  and the `co_authors` that mark a person's commit as made with it (a `Co-authored-by` name, address, or the local part of a
  noreply address on any host, GitHub Enterprise's `users.noreply.<host>` included). A configured `[bot]` co-author counts as AI,
  not automation. Entries match without regard to case; `scp config check` refuses an assistant without a name or entries.

## 2.2.22

Two fixes to 2.2.21. Nothing new is asked of GitHub; no configuration key or store schema changes.

- **The scp.yaml download changes only what Admin changed**: the three sections it writes are spliced into the file as loaded, and
  every other line comes back byte for byte. 2.2.21 encoded the whole file again, folding long values (a group's `description:`)
  onto continuation lines and dropping blank lines, so a straight copy showed changes that were none.
- **The Events tile counts from the start**: the last delivery is held per process, so after a restart the overview says *No delivery
  since the portal started* instead of *Last delivery never*.

## 2.2.21

scp.yaml is the base of everything Admin edits, and Admin downloads it with the changes written in. Nothing new is asked of GitHub; the
configuration gains the keys `visibility` and `layouts`; the store's schema is unchanged (its documents now hold only the admins'
changes from the file).

- **scp.yaml is the base, the store keeps the changes**: `visibility:` (who sees what) and `layouts:` (the pages' layouts) join
  `announcements:` in the file. For each repository, product, rules list, announcement and page, an admin's change wins, else the
  file's, else the built-in default. A change equal to the file is dropped at the start, so after deploying a downloaded file the store
  holds no changes of its own and the next change in git takes effect. The announcements from the file are no longer locked: they can
  be changed or removed, and the page says which come from scp.yaml and which were changed here. `scp config check` checks both new
  sections. Operator guide, section 2.12.
- **Download scp.yaml**: Admin's overview downloads the configuration file in force (`GET /api/v1/admin/config.yaml`): the file as
  loaded, comments and every other section kept, with the three sections replaced by what is in force. A portal started without a
  file answers 409. While the store holds changes the file lacks, the status warns (`config.changes`) and the overview offers the
  download, so a store that is reset loses nothing.
- **The overview's Repositories tile counts every repository by who sees it**: private ones shown to signed-in viewers included; it
  read "0 signed in only" on a portal with private repositories.
- **A store of 2.2.20 keeps the file's rules**: its whole *Who sees what* document wrote an empty rules list for none, which no longer
  replaces the rules in scp.yaml.
- **The enterprise mode under load**: each person's view is built once, outside the lock, for all who ask for it at the same time;
  a person's access set is kept between requests; the GitHub client of a removed, replaced or refused token is dropped at the next
  round of listings.

## 2.2.20

Who sees what, and the Admin page in sections. Nothing new is asked of GitHub and no configuration key changes; the store's schema is
unchanged (the choices are one document in it, `visibility`).

- **Who sees what**: every product and repository is shown to everyone, to signed-in viewers only, or to no one, and what everyone
  sees has a search-engine switch. A repository that is private on GitHub is never shown to everyone. Signed-in viewers see a
  repository the public does not marked *Not public*. Rules choose for repositories that arrive later. Admin's *Who sees what*
  section lists every product and repository, filters, sets several at once, reviews the changes before saving (with a warning when
  five or more come back into public view) and undoes a save. It replaces the *Search engines* and *Parked repositories* cards: a
  2.2.19 store's lists are taken over once (parked to no one, kept from search engines to everyone with search off) and left as they
  are, so 2.2.19 still runs on the store after a rollback. The status adds `snapshot.signedIn`. Operator guide, section 2.11.
- **The Admin page in sections**: Overview, Who sees what, Announcements, GitHub and Assistant, each at its own address
  (`/admin#github`), from a menu at the left (a row on a phone) that marks what needs action. The overview leads with the warnings and
  a tile per area; the Sources table no longer runs a source's name and count together.

## 2.2.19

Parked repositories, a shorter sitemap that opens as a tree in the browser, and webhook answers bounded and shown in the status. Nothing
new is asked of GitHub, no configuration key changes, and the store's schema is unchanged (the parked list is a document in it, as the
search engine list is).

- **The Search engines card says what a tick does**: a ticked product or repository leaves `/sitemap.xml` and says noindex once saved;
  each repository shows whether it is in the sitemap or kept out (ticked, with its product, or by a rule); the rules are folded as
  advanced.
- **A shorter sitemap**: `/sitemap.xml` lists the home page, the products and the repositories only. The listing pages and the
  documents are reached from them and are no longer listed.
- **Webhook answers within GitHub's 10 seconds**: an event the store cannot take within 5 seconds is answered 503, so GitHub logs the
  delivery as failed and the catch-up passes it on again, instead of an answer GitHub had stopped waiting for.
- **The status shows how webhooks fare**: `webhook.answers` (how long the portal took to answer GitHub, with a warning past 10 seconds)
  and, for each App, the failed deliveries its log showed, by the answer they got (`401`, `502`, `0` for none in time).
- **Parked repositories**: an admin parks a repository from the *Parked repositories* card. It is shown nowhere, to anyone, while the
  portal keeps reading it from GitHub, webhook events included; unticked, it is back with everything that happened meanwhile. For
  repositories that should have been archived on GitHub.
- **The sitemap opens as an XML tree in the browser**: its CSP now lets the browser's own XML viewer draw it; Chrome showed the bare text.

## 2.2.18

A fix for what the sitemap shows a signed-in viewer. Nothing new is asked of GitHub, and the store is unchanged.

- **`/sitemap.xml` is the public view for everyone**: a signed-in viewer was given the full catalogue in it, naming private repositories
  and products of private repositories. Search engines never sign in, so the sitemap and `/sitemaps/{n}.xml` now list only what they
  are offered, for every reader. `/llms.txt`, `/llms-full.txt` and `/knowledge.yaml` still follow the viewer, for agents with a token.
  Operator guide, section 2.11.

## 2.2.17

The Search engines card in Admin is easier to use and covers repositories that arrive later. Nothing new is asked of GitHub, and the
store gains no tables (the list is the same document with two more fields).

- **Products with their repositories**: the card lists the public products with their repositories nested under them, a checkbox each,
  so you can tick off what to leave out of `/sitemap.xml`. Private repositories are never offered to search engines and are no longer
  listed; the card says how many there are.
- **Rules**: *Keep out the repositories whose address matches* and *Except the repositories whose address matches* take one regular
  expression per line (RE2, matched against `owner/name`, not case-sensitive), so a repository that arrives later is kept out the day a
  rule matches. A repository or product ticked by hand stays out whatever the exceptions say. Each rule shows how many public
  repositories it matches, a change is previewed before it is saved, and a rule that is not a regular expression is refused. Operator
  guide, section 2.11.

## 2.2.16

An administrator can keep chosen products and repositories out of search engines, and a portal behind a proxy that passes a client's
headers on can stop believing the identity headers. Nothing new is asked of GitHub, and the store gains no tables (the new list is a
document in the existing one).

- **Search engines card in Admin**: products and repositories kept out of search engines such as Google leave `/sitemap.xml` (with their
  documents) and their pages answer `X-Robots-Tag: noindex, nofollow`, Markdown answers included. The portal itself and the API show
  everything as before. A repository only in products that are all kept out follows them. It is not access control, and
  `/llms.txt`, `/llms-full.txt` and `/knowledge.yaml` are unchanged. Operator guide, section 2.11.
- **`access.proxy_identity`** (default `true`, nothing changes): `false` never believes `access.user_header` and
  `access.groups_header`, so `server.trusted_proxies` only tells the visitor's address (Plausible needs it) and viewers sign in or show
  a token. `serve` and `config check` warn when private repositories, a trusted proxy, believed headers and sign-in meet: a proxy that
  passes a client's headers on lets anyone claim a user and groups, so strip them there or set the key to `false`. Operator guide, 2.1.
- **Plausible's site check** may show "an issue with your site's cache" until the first page view, because the tracker is part of the
  portal's scripts; the operator guide says so (2.10).

## 2.2.15

A portal can count its visits in Plausible Analytics, its service or one you host, with one key. Nothing is counted without it, and
nothing new is asked of GitHub. The tracker is part of the portal's own scripts: the browser talks only to the portal, the pages'
policy is unchanged, and there is no third-party script for a filter list to block.

- **Optional Plausible Analytics**: `web.plausible_domain` (the site as Plausible knows it) turns it on; `web.plausible_endpoint` is
  only for a self-hosted Plausible. The tracker (`@plausible-analytics/tracker`) loads as a chunk of its own when configured and
  posts to the portal's `/_v/m`, which forwards each event with only the visitor's browser and address. Operator guide, section 2.10.
- **Privacy**: a viewer who sees private repositories is never counted, a page's address goes without its query (the campaign's
  `utm_*`, `ref`, `source` and `via` stay), and the presentation page is not counted.
- **The JavaScript budget** of the build is 430 KB (it was 420).

## 2.2.14

A product that holds no repository a viewer can see is no longer shown to them. A product made only of private repositories is gone
for the public, instead of appearing as an empty card with "0 repositories", and it appears for the people who see those repositories.
Nothing to configure, and nothing new is asked of GitHub.

- **Groups without visible repositories are hidden**: the dashboard's cards, the groups API, `/llms.txt`, `/knowledge.yaml`, the
  sitemap, the group filters, the assistant's tools and the counts of repositories and groups leave out a group the viewer sees no
  repository of, live or retired. Its page, its API answer and its badges answer 404, as for a group that never existed.
- **A group that matches nothing** is shown to nobody, administrators included; `scp config groups` lists what each matcher takes.
- **Forks** hidden by default count as not visible until the reader shows forks.

## 2.2.13

A retired repository, archived on GitHub or marked `lifecycle: deprecated` in its `scp.yaml`, is no longer one of its product's
repositories: users find it in the Archive. Nothing to configure, and nothing new is asked of GitHub.

- **Retired repositories leave their product**: the product's page and count, the dashboard's cards and fleet map, the product's
  health and its lists of commits, pull requests, issues and releases leave them out; the product's page links to its retired ones in
  the Archive (`/archive?group=`). A repository archived later leaves at the next refresh, and one brought back returns.
- **The Archived badge** marks an archived repository wherever one is still listed.

## 2.2.12

A portal can serve a GitHub Enterprise with sign-in through Microsoft Entra ID, and a new command, `scp enterprise`, serves one to
everyone who signs in, each person seeing exactly what GitHub lets them read, with no App, webhook or administrator's rights on
GitHub. Nothing changes for a portal without the new `enterprise` section: its keys are off by default, and nothing new is asked of
GitHub. The store gains three empty tables at the first start (an additive migration; the copy `<store.path>.pre-0002` is taken
first). Built with Go 1.27.4.

- **GitHub Enterprise and Entra ID**: the `enterprise` section, behind `enterprise.enabled`, gives a source its web and GraphQL
  addresses (`enterprise.github[].web_url`, `graphql_url`: GitHub Enterprise Cloud with data residency on `*.ghe.com`, or Enterprise
  Server) and adapts sign-in to Entra ID (`enterprise.oidc.identity_claim`, for example `preferred_username`, matched against
  `auth.admin_emails`; `enterprise.oidc.userinfo: false`). Operator guide, section 2.8.
- **The enterprise mode, `scp enterprise`**: with `people: true` on its sources, the portal reads GitHub with the tokens of the people
  who sign in. Each person links a read-only fine-grained token of their own on **Your GitHub access** (`/github`, the key in the header:
  GitHub's form pre-filled, the token checked with GitHub, tied to the person, kept encrypted with `enterprise.token_key_file`, a warning
  before it ends) and then sees exactly the repositories their token lists, everywhere: the lists, the dashboard, search, the feeds,
  the documents, the badges, `llms.txt`, the event stream, the tools and the assistant. Repository data is read once, with the token of
  a person who can read it, and shared by everyone who can. A list older than `enterprise.access.max_age` shows nothing (fail
  closed). The mode has its own store, no public view and no webhook; `scp serve` refuses its configuration. Operator guide, section 2.9.
- **Go 1.27.4**, for the standard library's GO-2026-6859.

## 2.2.11

A portal can wear its owner's colours, logo and name from files, without a build. Nothing changes for a portal that sets neither new key
(`web.theme_dir`, `web.product_name`): the store, the sync and every other key are as in 2.2.10, and nothing new is asked of GitHub.

- **The operators' plugin knows how to theme a portal**: its skill `run-scp` has a reference on theming (what to ask, the deployment repository, `theme.css` with the tokens for light and dark, mounting, proving it) for the release that has `web.theme_dir` (plugin 1.10.0).
- **A theme for your deployment**: `web.theme_dir` (a `theme.css` that sets the colour tokens, a `logo.svg`, a `favicon.svg`, served under `/theme/`, also before sign-in) and `web.product_name` make a portal look like its owner's without rebuilding anything: the release binary, bundle and image stay the signed ones, and a deployment's repository holds only its configuration and theme. No font and no address on another host (the policy is unchanged); the files are read at the start. Operator guide, section 2.7.

## 2.2.10

The store's schema is flat, forks can be shown on demand, events from GitHub report themselves, and the modes are kept apart. **The first
start after the upgrade moves the old database aside (`<store.path>.quarantine-<time>`) and reads everything from GitHub again**: a few
minutes for a few hundred repositories, with the pages saying the portal is loading until it has filled. Delete the moved-aside file when
the new start has proved itself. No configuration change is needed; nothing new is asked of GitHub.

- **Forks on demand**: the listing always reads forks, so showing them is instant. They stay hidden unless the source sets
  `include_forks`, or a group names one (its `default_repo` or an `exact` match). The dashboard and the groups say how many are hidden,
  and a switch (the dashboard, Settings) shows them for that reader, with `?forks=show` on the address and the cookie `scp-forks`.

- **Review fixes before 2.2.10**: a store whose mode could not be read at the first look is judged on the open store and never takes another mode's mark; removing a sealed credential is synced to disk like writing one; a changelog that cannot be read no longer costs a repository its releases (the sections known stay); a tag pushed or deleted refreshes the history's tag labels; the live stream follows the forks the reader chose; the rendered release notes are kept (4 MiB) instead of rendered at every request; `https://github.com/` and `GitHub.com` are github.com in the personal wizard.

- **The store's schema is flat**: the four migrations became one baseline (`0001_init.sql`, marked with the application id `SCP1`). A store made by an earlier release is moved aside on the first start (`<store.path>.quarantine-<time>`, nothing to do, the newest two are kept) and the catalogue is read again from GitHub, a minute or two; it held only what GitHub gives again. An older release can still open the new store, and renaming the moved-aside file back restores the old one. From here on the store changes only by additive migrations again, with the `.pre-NNNN` copy first. `make rehearse` proves both generations.

- **Branch pushes and deleted refs reach the portal**: a push to a branch other than the default, and a deleted branch, make the history read that repository again at once (it waited for the 2-hour poll); a deleted tag reads the tags and releases again. A source with a webhook receiver but no GitHub App, whose missed deliveries nothing can recover, reads its releases every 30 minutes instead of every 6 hours.
- **Events report themselves**: the App's webhook delivery log is read up to 10,000 deliveries a round (it was 500, and a longer log was taken as complete and the older deliveries were lost); a log longer than that is passed on as far as it reaches and said so. `/api/v1/status` lists each log under `webhook.catchUps` (last read, last error) and warns when one has not been read for 10 minutes; a failing read is a warning in the log every time. The audit line carries `component=audit`.
- **The modes are kept apart**: `scp serve` (the shared site) and `scp personal` are chosen by the command and nothing in a configuration. A store now belongs to one of them from its first use and each refuses the other's before touching it (an existing site's store is claimed as shared on its next start; nothing else changes for it). The admin status and the start-up log say the mode. A new server build (`go build -tags server`, `make server`) leaves `scp personal` out of the binary altogether; the container image is that build, and the release adds `scp-server_<version>_linux_<arch>` archives next to the unchanged `scp_<version>_<os>_<arch>` ones.

- **The personal edition's GitHub calls use the libraries the portal already has**: creating a GitHub App from a manifest, listing where it is installed and the sign-in's reads (who you are, your organisations and repositories) go through go-github, the App's token is signed by `ghinstallation` and the sign-in by device code uses `golang.org/x/oauth2`, instead of code of our own. Nothing changes for `scp serve`.
- **Hardened profile, the last two gaps**: the private view's audit line now has a counter, `scp_private_view_requests_total` (by route pattern and status, never a path, viewer or repository). A new `auth.oidc.require_verified_email` (default off, so nothing changes) treats an `email_verified` claim the provider does not send as not verified, and `scp serve` and `scp config check` warn when `auth.admin_emails` is trusted on a provider's silence while private repositories are served. See `docs/security-model.md`. A test now fails when a registered route is neither walked by the leak and twin tests as the public nor named with the test that holds it; the legacy addresses, `/index`, `/repos/{owner}/{name}` and `/robots.txt` joined the walk.

- **Everything in SQLite, and an instance that dies survives**: the layouts and announcements administrators save now live in the store
  (the new `document` table, a copy `scp.db.pre-0004` is taken first) instead of files, and every acknowledged write (a saved
  document, a sealed credential, a parked webhook event) is synced to disk before it returns. `layout.dir` is now only read once, at
  the start, to import the files an earlier version kept; after that remove it. `make rehearse` kills a real instance with SIGKILL
  after the saves and proves the restart serves everything.

- **Upgrade and rollback rehearsal**: `make rehearse` (part of `make check`) runs the newest release and the current tree on one store against a fake GitHub and proves the migration keeps the data, takes the `.pre-NNNN` copy, that the older build quarantines a migrated store, and that the copy brings the data back.

- **Personal edition: events with a GitHub App of your own**: a new "Events" step in the setup page makes a read-only GitHub App per
  account with GitHub's one-click manifest flow. Accounts with the App installed get events within a couple of minutes (the portal
  reads the App's delivery log; nothing needs to reach your computer), the others are polled with your token. `personal.yaml` then
  has a source per mode and `webhook.catch_up`; the App's key is sealed in the vault (`app.credential`). Nothing changes for
  `scp serve`.

- **A mode per source, a cadence per subject**: a source the portal hears nothing from (no webhook receiver, no `webhook.catch_up`) now
  asks GitHub for new releases every 30 minutes instead of every 6 hours (conditional requests: an unchanged answer is free); sources
  with events keep the 6-hour net. The Admin status lists each source's mode (events or polling) and how often each subject is
  refreshed.
- **Events without a receiver**: the new `webhook.catch_up` (default off) reads each GitHub App's webhook delivery log every two minutes and
  acts on what was not answered with a success, as the receiver's net already did, without needing `webhook.secret_file`. For a portal
  GitHub cannot reach. `GET /api/v1/admin/status` says whether the receiver and the catch-up run. Nothing changes for a configuration
  without the key.

Release notes on the Releases page, the repository's and the product's pages, and a store that migrates without losing data, plus a
personal edition (`scp personal`). No configuration change is needed to upgrade.

- **Release notes**: a release's notes show under its row as a disclosure ("Release notes"), on `/releases` and in the Releases panels of
  a repository and a product. They are the GitHub release's own text; a package release, and a GitHub release without a body, shows the
  section of the repository's `CHANGELOG.md` (or `CHANGES`, `HISTORY`, `NEWS`, `RELEASES`) for its version, marked "from the changelog".
  Long notes are cut with a link to the rest. `GET /api/v1/releases` rows carry `notes`, `notesCut` and `notesFrom`. The portal makes
  two more conditional requests per repository to read the changelog; no new permission.
- **The database is copied before a migration**: a store that holds data is copied to `<store.path>.pre-NNNN` (mode 0600, once) before
  a later release changes its schema, and a migration only adds. Put the copy back to go back to the previous version; without it an
  older version moves a newer database aside and resyncs from GitHub.
- **Two sources that list one `owner/name` no longer take it from each other**: the source whose id sorts first owns it and the other's
  repository is left out and named in the log (before, the address changed hands at every listing and its data was deleted each time).
  Not reachable with today's configuration, which keeps an account in one source.

- **What is yours**: the Pull requests and Issues pages have a "Mine" group in their filter panel (opened by me, asking my review,
  assigned to me) for a session whose credential knows its GitHub login: a token configured with the new `auth.tokens[].login`
  (`scp personal` sets it). New query parameters `author`, `reviewer` (pull requests) and `author`, `assignee` (issues); `GET
  /api/v1/me` carries `login`. The pull requests' people asked to review are now kept by login (up to 10), read from the same
  listing as before; no new request or permission.
- **A personal edition**: `scp personal` signs you in to GitHub (github.com, a GitHub Enterprise Server or a GHE.com tenant) with a code
  on GitHub or a pasted token, keeps the credential sealed in the store (the key in the operating system's keychain, else a 0600 file),
  writes an editable `personal.yaml` and serves a portal on this computer only that refuses every request without a session; a link
  that works once signs the owner in. See [the personal edition](docs/personal-edition.md). New key `github.sources[].credential`
  (`scp serve` refuses it); new store table `credential` (migration 0003, a copy first); new dependencies `go-keyring` and `x/term`.
- **Products by drag and drop, with rules that keep fitting**: the first run's product step lists your repositories per account and
  lets you drag them into products; the rules a product's repositories share (a name that starts the same, a topic) are derived
  and written to `personal.yaml`, so a repository you create later joins by itself, with a hint when unassigned repositories start
  like a product's. The repositories are read as a background job with a progress bar and a Cancel button (no more 500-repository
  cap), and the start has a staged bar.
- **A first run in the browser**: `scp personal` opens a page on this computer that signs you in (a code on GitHub with `--client-id`,
  or a pasted token), lists your accounts and repositories and lets you sort them into products (suggested from the names), then
  starts the portal and signs you in (a button takes the token the GitHub CLI already holds). `--terminal` keeps the questions in the terminal, `--no-browser` only prints the link.

## 2.2.9

One filter panel for every list page, published packages in the Releases page, and a tidier logo. No configuration change is needed to
upgrade; nothing new is asked of GitHub.

- **Filters at the left**: Commits, Pull requests, Issues, Releases, Archive, Insights, Search and a repository's history have their
  selectors in a panel at the left, every choice in view with its count (no menus, no Apply button), hidden and shown with a button and
  kept for every list page. On a phone it starts folded. Without JavaScript it is a form with an Apply button. A *Clear* link undoes
  the filters.
- **The same row everywhere**: commits, pull requests, issues, releases and the archive draw their rows alike (avatar, title, what
  weighs the row at the right, then the details), each list in one card.
- **Releases include published packages**: each package a repository publishes to a registry (Maven, npm, PyPI, ...) is a row with its
  newest release, beside the GitHub releases; the latest of a repository is the newer of both, so a repository that only publishes to a
  registry is listed. A *Source* choice limits the page to GitHub's or the packages'. `GET /api/v1/releases` gains `source` and each
  row `source` and `package`; the tool `recent_releases` takes `source`. The product page's Release column follows the same rule. A
  package version equal to a GitHub release's tag is listed once; a package whose registry gives no date is not listed.
- The header's logo no longer says "Mission control".

## 2.2.8

Insights are drawn as graphs, and Alumni is now called Archive. No configuration change is needed to upgrade; nothing new is asked of GitHub.

- **Insights as graphs** (`/insights`): a heatmap of releases per product over the last 52 weeks, ranked bars for languages, build tools
  and dependants, a version ladder per runtime with the oldest version marked, a matrix of the internal libraries against the repositories
  that use them, a histogram of how much the busiest author wrote (never naming anyone), and activity bars per product. Each graph has a
  text alternative and its table under *Show as a table*; the charts are inline SVG, so the JavaScript budget is unchanged.
  `GET /api/v1/insights` gains the numbers they draw.
- **Alumni is now Archive**: `/alumni` is `/archive` and `GET /api/v1/alumni` is `GET /api/v1/archive` (the list is `archive`, a row an
  `ArchiveEntry`). The old addresses are gone; the `retired_repositories` tool keeps its name. The 2.2.7 entry below uses the new name.

## 2.2.7

Three new pages and their tools. No configuration change is needed to upgrade; nothing new is asked of GitHub (the App's *Contents*
permission and the *Release* event are already required).

- **Releases** (`/releases`, `GET /api/v1/releases`): the 20 newest published releases of each repository, newest first, as the latest
  stable release of each repository (the default), every release, the stable ones or the pre-releases, with a time window and four
  sorts. A repository's page and a product's page show their own. One read per repository now serves both the badges' latest release
  and this list.
- **Archive** (`/archive`, `GET /api/v1/archive`): the retired repositories, those GitHub archived and those whose `scp.yaml` says
  `lifecycle: deprecated`, with why, when last active, how many repositories still depend on them and how many people wrote their
  recent commits (counted, never named). A product's page says `N retired`.
- **Insights** (`/insights`, `GET /api/v1/insights`): how often the fleet ships, what it is built on, which internal libraries most
  repositories lean on, which repositories are mostly one person's (the repository, never the person) and which have gone quiet. Derived
  from what the portal holds; no new job and no GitHub call.
- The assistant, MCP and WebMCP get the tools `recent_releases`, `retired_repositories` and `fleet_insights`; search finds releases
  (`in:release`); `llms.txt` and a repository's Markdown page say the latest release and mark retired repositories.
- The header's links scroll sideways on a phone instead of wrapping into a taller bar.
- Internal: the browser tests and the load check no longer run in CI (they run in `make check`); the leak and twin tests are far faster.

## 2.2.6

Dependency updates only; no configuration change is needed to upgrade.

- Next.js 16.4.5 (security fixes for `use cache`, Cache Components, the image optimiser and the edge runtime) and oapi-codegen 2.8.2
  (security release; the generated code is unchanged), with Vite 8.3.6, TanStack Query 5.106.1, goldmark 2.1.15, SQLite (modernc) 1.61.1,
  pnpm 12.18, GoReleaser 2.20 and docker/login-action 4.8. TypeScript stays on 6 for the tooling API and on 7.0 for `tsc`.
- The documents pipeline builds its Markdown extensions per render (goldmark 2.1.14 deprecated the shared ones); rendered output is
  unchanged.

## 2.2.5

Fixes from a review of the code, webhooks that are not lost, and every dependency brought up to date. No configuration change is needed
to upgrade. The web UI is now built and run on Node.js 26 (the LTS) in the images and in CI; a host that runs the release bundle can keep
Node.js 24 (the bundle starts and serves under it) but the documentation names 26.

- Every dependency is current: go-github v93, go.yaml.in/yaml v4, oapi-codegen 2.8.1, Next.js 16.4.3, Vitest 5.1, Playwright 1.65,
  jsdom 31, Tailwind 4.3.5, ESLint 10.14, pnpm 12.17, GoReleaser 2.19 and the rest of the Dependency Dashboard; Node.js 24.22.1 and later
  carry security fixes (HTTP agent, TLS IP checks, permission model, brotli, OpenSSL 3.5.9, undici). TypeScript stays on 6 for the tooling
  API and on 7.0 for `tsc`; Renovate holds 7.1.
- The Guide's pictures show the default work that counts (every kind, automation included), the pull requests tile and the side panel.
- New issues and pull requests show without waiting for the next poll: a run a webhook caused that found nothing new reads again after 30 seconds (GitHub's
  listing can lag the event), and the catalogue's listing every 5 minutes asks for a read when a repository's count of open issues and
  pull requests moved, so a missed webhook costs minutes, not the 15-minute TTL. The event stream sends a `ping` event every 25 seconds;
  the page opens a silent or closed stream again and when the tab or the network comes back.
- A webhook is not lost: every event is parked in the store before GitHub is answered (503 when it cannot be kept) and passed on again
  after a restart until the jobs it asked for have run; with an App, the App's webhook delivery log is read every two minutes and every delivery the portal did not answer
  with a success (it was down, restarting or full) is acted on. New result labels `unavailable` and `caught_up` on
  `scp_webhook_deliveries_total`.
- The dashboard and `/present` refresh their data at most once in 15 seconds (a run of snapshots was one refresh each) and no longer
  prefetch every repository link.
- GitHub's conditional-request cache is keyed by credential, not by an installation's hourly token, and is bounded by bytes.
- An instance that cannot read the cluster's state map does not take the lead.
- Text from repositories loses every invisible format character (the tag block spells invisible text); the sitemap, `robots.txt`
  and `opensearch.xml` are not cached by shared caches when `server.public_url` is not set; the webhook receiver reads at most four
  deliveries over 1 MiB at once (`busy`, 503); an OIDC `email_verified` of the string `"false"` is not verified; a tool schema whose constraints
  could not be enforced is refused.
- The web UI: an agent's `open_page` cannot reach `/admin` or `/auth` by a percent-encoded path; an announcement being edited is
  found by its id, not its place; the assistant's answer is read out once whole and a broken stream frame is skipped; a screen's
  wake lock is held once; full screen that the browser refuses is not an error; the search shortcut `/` goes to the page's own search
  first.
- A sign-in lasts at most 7 days however it is renewed (or `auth.session_ttl` when that is longer): the groups and the verified email
  come from the provider at sign-in, so someone it removed is let go. An index that cannot be built keeps its last good value and
  the rest of a publish goes out. The sitemap is built once per snapshot, whatever Host a request names.

## 2.2.4

The presentation page, open pull requests and issues, announcements and commit diff stats; the dashboard's side panel in sections.
No configuration change is needed to upgrade. Pull requests and issues need the GitHub App's *Pull requests* and *Issues* read
permissions and their events (the operator guide, section 1): without them the portal says what is missing and keeps working, or
`features.pulls: false` and `features.issues: false` switch them off.

- `/present`, the fleet on one screen for a tablet, a desk or a wall: the status strip with the data's age, the fleet by health,
  products as tiles that fold the good ones, and a side column. Profiles (Handheld portrait, Handheld landscape, Desk, Wall) each
  keep their own column width; on a wall it stays awake, reloads and shifts against burn-in. An admin designs it as the dashboard.
- Open pull requests and whose turn each is (`/pulls`, `GET /api/v1/pulls`, the tool `open_pull_requests`, search `in:pull`, the
  pulls badges); open issues and where each stands (`/issues`, `GET /api/v1/issues`, the tool `open_issues`, search `in:issue`).
  The health findings for reviews waiting and old updates come from them.
- The dashboard's side panel and `/present`'s side column in sections: the latest commits, the pull requests (newest first) and the
  issues (newest first), sharing the height equally, each scrolling on its own and loading more at its end, each hidden by its
  button; all hidden, the panel folds to a rail. Each screen remembers its choice.
- Announcements at the top of the dashboard and `/present`, from `scp.yaml` and written by admins in the pages, with QR codes on
  `/present`.
- Commit diff stats (+a −d and a five-block bar) in every commit list, from GitHub's GraphQL API, for the last 90 days.
- The portal says what GitHub must grant each feature: `GET /api/v1/prerequisites`, the warnings on the admin status and the pages.
  It stays read-only towards GitHub, and the App subscribes only to the events that change what it shows.
- `features.pulls` and `features.issues` (default on) switch a feature off everywhere: pages, API, tools, search, badges, sitemap.
- The public cannot tell a portal with private repositories from one without them.
- The Guide covers the presentation page, pull requests, issues and trying WebMCP in Chrome; the operator guide, the API guide and
  the operators' plugin follow.

## 2.2.3

Search across what the portal holds. No configuration change is needed to upgrade: the index is built in memory from what the portal
already reads, never stored and never asked of GitHub.

- Search repositories, groups, the sections of READMEs and `docs/` documents, manifests with their dependencies, published packages
  and default-branch commits, best first, from the viewer's view: a public reader never finds a private repository. Not source code.
- The query: every word (the last one also as a prefix), "phrases", -exclusions, OR, and the filters `in:`, `group:`, `repo:`,
  `lang:`, `topic:`, `lifecycle:`, `author:`, `kind:` (hand, ai, automation), `dep:`, `before:` and `after:`; a word nothing holds is
  searched with one letter changed, and the page says so.
- `/search` (rendered on the server, so it works without JavaScript) shows the hits by kind with their counts and snippets, the
  matches marked; a document opens at the section that matched. The header has a search box: `/` or Ctrl/⌘ K, and it suggests
  repositories, groups and documents by name as you type.
- `GET /api/v1/search` and `/api/v1/search/suggest`; agents get the tool `search` (the assistant, MCP and WebMCP) in place of
  `search_repositories`. `/opensearch.xml` lets a browser add the portal as a search engine; robots.txt keeps crawlers off `/search`.
- The admin status shows the index (`search`: segments, terms, bytes, build time); `scp_search_requests_total` and
  `scp_search_duration_seconds` are new metrics.
- The Guide has a section on searching; the API guide, the operator guide, the security model and the operators' plugin cover it.

## 2.2.2

AI agents can ask the portal what a person would, through the portal's own read-only tools. No configuration change is needed to
upgrade: nothing new to set, and no language model runs on the portal for it.

- One tool catalogue for agents: search the repositories, list and read groups, read a repository or a document, the recent
  commits (with the work that counts), a repository's health and its published packages. The assistant (`/ask`) uses it too. Every
  call answers from the caller's view, and what it returns is framed as untrusted repository text.
- MCP at `/mcp` (Model Context Protocol, Streamable HTTP, stateless, protocol 2026-07-28 and earlier) for Claude Code and other MCP
  clients: `claude mcp add --transport http scp https://portal.example.org/mcp`. Without a token the public view; with an access
  token (`auth.tokens`) the token's. A browser's session cookie is never an identity there, and a page of another site is refused.
- WebMCP (`document.modelContext`, the W3C Community Group draft): in a browser with WebMCP the pages offer the same tools to the
  browser's agent with the reader's own sign-in, plus `current_page`, `open_page` and `set_preferences`. Without WebMCP nothing
  changes.
- `GET /api/v1/tools` lists the tools and `POST /api/v1/tools/{name}` calls one; `/llms.txt` names `/mcp`.
- The Guide has a section on agents; the operator guide (2.6), the API guide and the security model cover them.

## 2.2.1

A release is also what a repository publishes to a package registry. No configuration change is needed to upgrade: the new
`packages.*` keys are optional, and the public registries are asked for public repositories by default (`packages.public`).

- Published packages: the portal reads what a repository publishes from its build files and asks the registry for the newest stable
  version: Maven (`pom.xml` with its parent chain's `distributionManagement`, Gradle with `maven-publish`), npm, PyPI, Cargo, Go,
  Swift, CocoaPods, NuGet, RubyGems and Packagist. The version shows on the release chip where there is no GitHub release, in the
  repository page's Packages panel and in the API's `packages` field, and it counts as a release for health.
- Private registries (`packages.registries`): Nexus, Artifactory, GitHub Packages, Verdaccio, a Cargo registry, a Go proxy and more,
  signed in with Basic, a bearer token or a header of their own; credentials go only to the registry's own URL, never on a redirect
  away from it. `network: private` reaches a registry on your network. A private repository's packages are never named to a public
  registry.
- Manifests read `Cargo.toml` and `pyproject.toml` too.
- A licence shows its short name (APL2, MIT, ...) and links its text; the open issues link to the issue tracker.
- The Guide: connecting GitHub first, access tokens before single sign-on, and a section on packages and private registries.
- More robust reads: trees and the commit list stream in bounded memory, a read that fails part-way keeps what it read, a new
  release runs failed jobs again at its first start, and a GitHub answer larger than 1 MiB is no longer cut short.

## 2.2.0

The dashboard becomes a page of signals the reader tunes, and the portal explains itself. No configuration change is needed to
upgrade: the new keys are optional and off by default.

- A landing page of signals: telemetry, a fleet map of every repository coloured by its last change, distilled product cards or a
  sortable table, and the latest commits beside the products as a side panel that folds away and resizes.
- The work that counts: commits are told apart as by hand, with AI (an AI co-author, a tool's footer or a coding agent) and by
  automation (CI, dependency and release bots, and sweeps across many repositories). The reader chooses any of them in the new
  Settings page (cookie `scp-work`); `/api/v1/dashboard?work=` and `/api/v1/commits?work=` take the same choice.
- Every colour signal (fleet tiles, legends, activity lights, health and release chips, the AI mark) names itself in a small card at
  once on hover, focus or a tap.
- A Getting started page (`/guide`, *Guide* in the header) explains the signals with screenshots and how to run a portal; the header's
  right holds the Guide, Settings and the theme as icons.
- A design mode for administrators: the dashboard's elements, their order and their groups, kept in `layout.dir` (empty: the
  built-in layout, no design mode).
- `unclaimed: true`, a group matcher for the repositories no other group selects (for an "Other" group instead of `catch_all: true`).
- A Claude Code plugin for operators: `/plugin install scp --marketplace Cantara/source-code-portal`.
- Fixes: a repository without a commit of the work that counts no longer looks active; each commit is classified once per snapshot.

## 2.1.0

The web UI moves to Next.js and the portal gains the features around it. Upgrading a binary install needs the web UI bundle and Node.js 24
(see "Web UI bundle"); the container image already holds both.

- Web UI bundle: the pages are rendered by a Next.js server that `scp serve` supervises and proxies (`web.dir`, `web.node`; a release
  ships `scp-web_<version>.tar.gz` next to the binaries, checksummed and signed with them). With `web.dir` empty every page answers 503;
  the API, badges, `llms.txt` and webhooks still work.
- A mission-control dashboard with the health badges of every repository per product; badges on the dashboard cards and in the group
  table; the portal's release shown next to its name.
- A health score for every repository, weighed into a score per product.
- Manifests: `go.mod`, `package.json` and `pom.xml` per repository, with technology, dependencies and internal links.
- Commit history: 500 default-branch commits kept per repository, a commit navigator with a git graph and numbered pages of a chosen
  size, product timelines.
- Sign-in through OIDC with PKCE or a bearer token, with administrators (`docs/production.md`, operator guide).
- An assistant at `/ask` that answers from the catalogue through Anthropic, OpenAI, Gemini, OpenRouter or Ollama. Off by default.
- Private repositories for permitted groups behind a trusted authenticating proxy.
- Several instances on Hazelcast with one leader, shared outcomes and webhook de-duplication.
- Live updates: server-sent snapshot events, a content-derived snapshot version and an image proxy for document images.
- Search-engine and link-preview support: one page address in Go and the web, JSON-LD graphs, Open Graph text, complete breadcrumbs.
- `scp config groups` previews the groups on a repository list; user accounts are listed too (an App's user installation).
- Fixes: overlapping snapshot builds no longer drop updates; the web UI server restarts when its bundle is replaced; the system theme
  follows the system preference.
- `GET /knowledge.yaml` and `GET /.well-known/kcp.json`: the catalogue as a Knowledge Context Protocol manifest, so an agent that
  knows only the portal's address finds a map of groups, repositories and documents with intents and reading order. `GET
  /groups/{group}.md` answers like the other `.md` addresses.
- The Java portal's addresses (`/dashboard`, `/group/{id}`, `/contents/...`, `/commits/...`, `/badge/...`) redirect to their
  successors; Jenkins and Snyk badges, the wiki and the old webhook answer 410.
- For portals of private repositories (`docs/security-model.md`): `access.require_auth` (no public view), `github.sources[].exclude`,
  an `audit` log line per request in the private view, a warning for wide `server.trusted_proxies`, deleted repositories gone within
  about 30 seconds, and one test that holds every public route to the same view.

## 2.0.0

The first release of the Go rewrite (2.0.0 follows the Java product's 1.x line): one static binary and container image serving an
organisational dashboard for GitHub, with a server-rendered web UI.

- Catalogue of the repositories of one or more organisations (GitHub App or token, github.com or Enterprise Server), grouped by
  configured matchers, with renames and transfers followed.
- Pages: dashboard, group, repository (descriptor, badges, README, documents, commits), documentation viewer and commit logs, in light
  and dark themes, accessible (WCAG 2.2 AA).
- README and `docs/` rendering with highlighting and GitHub alerts through one sanitiser; the optional `scp.yaml` descriptor.
- Freshness from webhooks within seconds and scheduled sync otherwise; the last good data is served through GitHub outages.
- JSON API `/api/v1` (OpenAPI 3.1), SVG badges, `/llms.txt`, `/llms-full.txt` and Markdown answers for agents.
- Operations: separate admin listener with probes, Prometheus metrics and a status page; signed images for linux/amd64 and linux/arm64.
- Package manifests: `go.mod`, `package.json` and `pom.xml` are read per repository; the repository page shows the technology and
  dependencies they declare and the catalogued repositories it uses and is used by (`/api/v1/repos/{owner}/{name}/manifests`, and in the
  repository's Markdown).
- Private and internal repositories (`include_private`), shown only to the groups in `access.private_groups` as named by a trusted
  authenticating proxy; everyone else sees the public repositories on every surface.
- Several instances serve one portal through Hazelcast (`cluster.addresses`): one leads and alone calls GitHub, every instance serves
  the same data, webhook deliveries are de-duplicated across instances and reach the leader from any of them, and another instance takes
  over when the leader stops.
- Images in documents load from the portal (`/images/...`), relative and external ones alike, also for private repositories; the web
  UI's CSP is `img-src 'self'`.
- Live updates: `/api/v1/events` streams server-sent events, and an open page shows new data within seconds without polling. The
  snapshot `version` identifies the data and is equal on every instance.
- The web UI is rendered on the server with Next.js: every page arrives as complete HTML, readable without JavaScript, with its own
  title, description and canonical URL, and `/sitemap.xml` and `/robots.txt` list the pages. `scp serve` runs the web UI bundle with
  Node.js (`web.dir`, `web.node`); releases carry it as `scp-web_<version>.tar.gz`, and the image includes Node.js and the bundle.
- Every page under a renamed or transferred repository answers 308 to the same page at its current address, and its canonical URL
  names the repository as GitHub spells it; a failed panel offers Retry.
- Internally, each feature owns its data, its GitHub calls and its pages, so a new feature is its own package or folder plus one wiring
  line.
