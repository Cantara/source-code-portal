---
title: "JSON API"
description: "The /api/v1 contract for integrators: conventions, every endpoint, tokens, the OpenAPI document and the event stream."
group: Reference
order: 60
---

# JSON API

Everything the portal shows is readable by scripts as JSON under `/api/v1`. This page is for a developer who integrates with the
portal: how to send a token, the conventions every answer follows, the endpoints, and how to learn about new data. All of it is on
the public listener and read-only.

Anonymous answers cover what the public sees. An identified viewer sees what its groups allow, private repositories included
([Who sees what](visibility.md)).

## The contract

The contract is OpenAPI 3.1, served by the portal at `/api/v1/openapi.yaml` (and in the repository at
[`api/openapi.yaml`](https://github.com/Cantara/source-code-portal/blob/main/api/openapi.yaml)). It names every parameter and every
field; this page says what each endpoint is for.

Answers are `application/json` with camelCase names. Times are RFC 3339; an announcement's times keep the offset they were written
with. Every `GET` also answers `HEAD`. An answer of 1 KiB or more is compressed for a client that sends `Accept-Encoding: gzip`.

```bash
curl -s https://scp.example.org/api/v1/repos/acme/core | jq '.repo.description, .commits[0].subject'
```

## Tokens

Send an access token the operator configured ([Sign-in and administrators](sign-in.md)) as `Authorization: Bearer <token>` on any
request to read as its groups. The same token works on the [badges](badges.md) and the [Markdown answers](markdown.md). A token that
names nobody is refused with `401` and `WWW-Authenticate: Bearer`, never served as anonymous. Answers to an identified viewer are
`Cache-Control: private`.

```bash
curl -s -H "Authorization: Bearer $(cat ~/.config/scp/token)" https://scp.example.org/api/v1/repos
```

On a portal that answers signed-in viewers only (`access.require_auth`, [Who sees what](visibility.md)), a request without an
identity gets `401` on every address below but `/api/v1/me`.

## Conventions

### Addresses

A repository is `{owner}/{name}` in lower case; another casing finds the same repository. After a rename or transfer the old address
answers `308` with the new one in `Location`; clients that follow redirects need nothing else.

### Freshness

Responses carry `freshness` objects. `status` is derived when you ask:

| `status` | Means |
|---|---|
| `fresh` | checked within its interval |
| `stale` | older than one and a half times that interval, or the last attempts failed (for example during a GitHub outage) and the last good data is shown |
| `error` | the attempts fail and nothing was ever read |
| `unknown` | not read yet |

`fetchedAt` is when the content was last read, `checkedAt` when it was last confirmed; both are `null` until then. Data is never dropped
because GitHub fails. The freshness of a list covers every repository in its scope: `fresh` when all are fresh, `stale` otherwise, with
the oldest times.

### Numbered pages

The commits, a history, the pull requests, the issues, the releases, the archive and the search hits come in numbered pages; every
other list is returned whole. `page` is 1 to 100000 (default 1) and `limit` 1 to 200 (default 50; 100 for a history; 1 to 100 and 25 by
default for a search). The answer's `page` is `{number, size, total, pages}`; a page past the last is empty. `group` and `repo` narrow a
list and intersect; a group or repository the viewer does not see is `404`.

Pages count from the start of the list's order: for commits from the newest, so new commits move older ones to later pages. On a
history, `at` (a SHA or a prefix of 4 to 40 hex digits) returns the page holding that commit instead, and names it in `at` (`null` when
it is not in the stored history).

### Caching and new data

Responses have a weak `ETag` and `Cache-Control: no-cache`; send `If-None-Match` to get `304 Not Modified` when nothing changed. The
`ETag` covers the whole body, the derived freshness included, so a change from `fresh` to `stale` changes it.

To learn about new data, listen to `GET /api/v1/events` ([below](#the-event-stream)) or poll `GET /api/v1/snapshot` about every 30
seconds, and refetch when `version` differs from the one you saw; it identifies the data and is the same on every instance, so compare
it for equality only.

### Forks

Forks of other repositories are left out of every answer (the repositories, the groups and their counts, the search, `llms.txt` and
the sitemap) unless the portal shows them ([Connect GitHub](github.md#forks)). Add `forks=show` to any `GET` to have them all; the
dashboard and a group say how many are left out (`hiddenForks`). A repository says whether it is a fork (`fork`).

### Errors

Errors are `application/problem+json` (RFC 9457) with a stable `code`, a `type` of `urn:scp:problem:<code>` and a fixed `detail`. The
request id is in the `X-Request-Id` header of every response, and in `instance` (`urn:scp:request:<id>`) when the problem carries
one. Send your own `X-Request-Id` (letters, digits and hyphens, at most 64) and the portal uses it.

| Status | `code` |
|---|---|
| 400 | `validation-failed`, `unknown-ref` (a history's `ref` names no branch or tag held) |
| 401 | `unauthenticated` (a token that names nobody; a portal that answers signed-in viewers only; an administrator's address or the assistant without a sign-in) |
| 403 | `forbidden` (an administrator's address, the assistant open to administrators only, a tool called with a sign-in cookie from another site), `cross-origin` (a sign-in form or a question posted from another site) |
| 404 | `not-found`, `switched-off` (the open pull requests or the open issues are switched off on this portal) |
| 405 | `method-not-allowed` |
| 406 | `not-acceptable` (the API answers `application/json`) |
| 415 | `unsupported-media-type` (a question or a tool's input that is not `application/json`) |
| 429 | `too-many-requests` (the assistant is busy; `Retry-After` says when to try again) |
| 500 | `internal` |
| 502 | `image-unavailable` (a document's image could not be fetched) |
| 503 | `too-many-streams` (the event stream; `Retry-After` says when to try again), `unavailable` (a tool's call took too long) |

```json
{ "type": "urn:scp:problem:not-found", "title": "Not Found", "status": 404, "code": "not-found", "detail": "No such API resource.", "instance": "urn:scp:request:4f1c2a9e07b3d5a1c8e2f6a4" }
```

## Endpoints

### The catalogue

| Request | Returns |
|---|---|
| `GET /api/v1/dashboard[?work=hand,ai,automation]` | every group with its activity (the team's commits by hand and with AI, by automation and in sweeps over 30 days, 12 weekly counts of each kind, the AI assistants, and of the work that counts: the people, the last change, the repositories it changed last), its members' last change of that work, what most members share, its health, its open pull requests (`pulls`), how many modules it holds (`modules`) and the trees of its two largest repositories of several modules (`monorepos`); the fleet's activity, health and `pulls`; the 10 latest commits of that work; repositories by freshness. `work` is the lens, one or more kinds comma-separated: `hand`, `ai` and `automation` (bots and sweeps); without it, every kind ([Commits and the work that counts](commits.md)) |
| `GET /api/v1/pages/{dashboard,present}` | a page's layout, the landing page's or the presentation page's: its elements in order, as an administrator designed it (`stored`) or built in ([The dashboard](dashboard.md)), and `announcements`, the ones this viewer may see on that page now (at most three, in display order: `title`, `text`, `tone`, `startsAt` and `endsAt` with the offset they were written in, `place`, `link`, `lang`, `until`, a `revision` that changes when it is edited, and `qr`, its link as a QR code in SVG path data; [Announcements](announcements.md)) |
| `GET /api/v1/groups` | groups in configuration order, each with its count of repositories and its default repository |
| `GET /api/v1/groups/{group}` | one group with its repositories, its health with every finding, `hiddenForks` and how many modules it holds |
| `GET /api/v1/groups/{group}/modules[?work=]` | a group's modules as cards: `repos[]`, each repository of the group with modules (`address`, `owner`, `name`), its 30-day `activity` through the lens `work` (every kind by default) and its `freshness`, and its `modules[]`, each module that counts (no aggregator, sample or test kit) with its build file's facts (`module`), its `package` when published (else `null`) and how many modules of its repository it `uses` and is `usedBy`; the activity is the repository's on every card, as a module has no commits of its own; 404 for an unknown group |
| `GET /api/v1/repos[?group=]` | every repository sorted by address, optionally of one group. A repository summary carries its `health`, `languages` (each with its `percent` of the bytes GitHub counts: 5% or more, or a module of its own), `monorepo` (`modules`, `ecosystems`) when two or more modules count, `release` (its latest stable GitHub release), `packages` (what it publishes to a registry: `ecosystem`, `name`, `version`, `publishedAt`, `url`, `registry`, the newest first), `openPulls`, and `openIssues`, which counts issues only once the issues or the pull requests are read (`openIssuesWithPulls` says when it still counts both) |
| `GET /api/v1/repos/{owner}/{name}` | one repository with its `scp.yaml` descriptor ([The scp.yaml descriptor](descriptor.md)) and latest commits, the first of its groups (`group`), and `modules` when it holds two or more: the tree as a list in depth-first order, each node naming its `parent` (absent under the repository), with the build files `read` of those found, the task `runner` and the `problems` of reading them, each module's `contracts` and its `links` (`build`: a dependency, `bridge`: between languages, `contract`: an API contract the other module holds, `declared`: what the repository's `scp.yaml` says; [Modules](modules.md)) |
| `GET /api/v1/repos/{owner}/{name}/docs` | the repository's documents, README first, then `docs/` in navigation order |
| `GET /api/v1/repos/{owner}/{name}/docs/{docId}` | one rendered document (sanitised `html`, its headings in `toc`, `blobSha`, `sourceUrl`); `docId` is its path, percent-encoded into one segment (`docs%2Fsetup.md`); the path without its extension also matches |
| `GET /api/v1/repos/{owner}/{name}/manifests` | the repository's build files with their dependencies, the technology they state, and the catalogued repositories it uses and is used by; a dependency another module of the same repository declares names it in `module`, and a repository of several modules that uses this one names its `modules` ([What the portal reads from a repository](repository-guide.md)) |
| `GET /api/v1/repos/{owner}/{name}/modules/{modulePath}` | one module: its build file's facts (`name`, `label`, `kind`, `role`, `ecosystems`, `language`, `buildTool`, `toolchains`, `version`, `members`, `links`, `readme`, `problems`), its `dependencies`, the catalogued repositories that use it (`usedBy`), the modules of the same repository that use it (`usedIn`), its `package` when published, its `parent` and `members`; `modulePath` is its directory, percent-encoded into one segment (`crates%2Fcore`); `readme` is its own `README.md` rendered as a document is, `null` when it has none; 404 for an aggregator, the root and an unknown path |

### Lists in numbered pages

| Request | Returns |
|---|---|
| `GET /api/v1/commits[?group=][&repo=owner/name][&automation=false][&work=][&page=][&limit=]` | default-branch commits newest first; `automation=false` leaves out bots and release-plugin commits; `work=` keeps only the kinds it names (`hand`, `ai`, `automation`, comma-separated); each commit says its `kind` (`person`, `assisted`, `agent`, `automation`), the `assistant` it names and, for a commit of the last 90 days, its `stats` (`additions`, `deletions`, `files`) ([Commits and the work that counts](commits.md)) |
| `GET /api/v1/repos/{owner}/{name}/history[?ref=][&author=][&q=][&automation=false][&page=][&limit=][&at=]` | the stored history (500 default-branch commits, the newest 10 other branches, the newest 100 tags) in graph order with branch and tag labels; `ref` keeps what a branch or tag reaches, `author`, `q` (subject, body, SHA prefix; at most 200 characters) and `automation` filter and set `filtered`; each commit carries its row of the git graph (`graph`, `null` on a filtered page) and `lanes` is the page's width |
| `GET /api/v1/pulls[?group=][&repo=owner/name][&state=][&by=people\|automation][&author=login][&reviewer=login][&drafts=true][&sort=waiting\|newest\|updated][&page=][&limit=]` | open pull requests, whose turn first (people's before automation's, those waiting for a review first, then the longest idle); each its `state` (`draft`, `conflicts`, `failing`, `changes`, `review`, `checks`, `ready`, `unknown`), whom it `waitsFor` (`author`, `reviewers`, `ci`, `maintainer`, `unknown`), `bot` (Dependabot, Renovate, Snyk, any `[bot]`), `checks`, `labels` and `stats`; `counts` gives every state over the scope and `by`, so the states can be offered as filters. Drafts are left out unless `drafts=true` or `state=draft`. `author` and `reviewer` (GitHub logins, case does not matter) keep the pull requests that person opened and the ones that ask them to review (people asked by name; teams are not expanded), and `counts` cover them. The dashboard and its groups carry `pulls`, the counts of the work that counts ([Pull requests and issues](pulls-and-issues.md)) |
| `GET /api/v1/issues[?group=][&repo=owner/name][&state=triage\|unassigned\|assigned][&kind=bug\|feature\|question\|other][&by=people\|automation][&author=login][&assignee=login][&sort=waiting\|newest\|updated][&page=][&limit=]` | open issues, pull requests left out, what waits first (people's before automation's, those needing triage first, then unassigned, then assigned, the longest idle first); each its `state`, `kind` (GitHub's issue type, else from its labels), `bot`, `labels`, `assignees` (the first three; `assigned` counts them all), `comments`, `milestone` and `type`; `counts` gives every state and kind over the scope and `by`; `author` and `assignee` (GitHub logins) keep the issues that person opened and the ones assigned to them, and `counts` cover them |
| `GET /api/v1/releases[?group=][&repo=owner/name][&variant=latest\|all\|stable\|pre][&source=all\|github\|packages][&since=30d][&sort=newest\|oldest\|repo\|group][&page=][&limit=]` | recent releases from each repository's 20 newest published ones. `variant=latest`, the default, is one row per repository, its newest release (the newer of its latest stable GitHub release and its packages' newest); `all` lists every kept release, `stable` the non-pre-releases, `pre` the pre-releases. `since` keeps those published at or after an RFC 3339 time or a number of days (`30d`). `source` limits the rows to `github` or `packages`: a repository's published packages are releases too, one row for the newest release of each package. Each row has `repo`, `groups`, `source` (`github`, or the ecosystem: `maven`, `npm`, ...), `package` (its name; empty for GitHub's), `tag` (a package's version), `title`, `summary` (the first line of its notes), `url`, `publishedAt`, `prerelease`, `author`, `bot`, `assets` and the notes of the version: `notes` (sanitised HTML: headings as bold paragraphs, images as their alt text), `notesCut` (cut at 6 KiB; the rest is on the release's page) and `notesFrom` (`release`, the GitHub release's own, or `changelog`, the section of the repository's root changelog for the version; empty with none); `counts` gives every variant over the scope and `since` under the chosen `source`, and each source under the chosen variant, so they can be offered as filters ([Releases](releases.md)) |
| `GET /api/v1/archive[?group=][&q=][&reason=archived\|deprecated][&used=true][&sort=active\|name\|group\|used][&page=][&limit=]` | the retired repositories ([Archive](archive.md)), last active first; each a repository summary with its `reason`, `lastActive`, `usedBy` and `authors` (how many people wrote its recent commits, counted and never named); `q` is part of the name; `counts` gives the total, each reason and those still used over the group and `q`, so they can be offered as filters |

`/api/v1/pulls` and `/api/v1/issues` answer `404` with the code `switched-off` on a portal that switched the feature off.

### The fleet, the viewer and the data

| Request | Returns |
|---|---|
| `GET /api/v1/insights[?group=][&repo=owner/name]` | what the held data says about the fleet, derived on request: `cadence` (stable releases month by month, and per product the stable releases held, the median days between its last stable releases, the newest one and its weekly counts), `technology` (languages and build tools with their repositories and share, the oldest and newest version of each runtime a manifest names, the repositories naming no language), `libraries` (the internal libraries with the most live dependants, the first dependants of each named, a retired one still used marked) and the `matrix` of who depends on which, `singleAuthor` (repositories where one author wrote nearly all of the people's commits: the repository and the count, never the author) with the `concentration` in bands, and `ageing` (counts by activity, per product too, and the dormant repositories). `thresholds` tells the numbers used. Retired repositories are left out except as libraries ([Insights](insights.md)) |
| `GET /api/v1/rules` | the rules the portal judges by, as it applies them: the window of the activity counts, the health levels and the scores they start at, the severities of findings and the penalties they start at, the activities and the ages of the last change they cover, and every kind of finding (its code, name, why it matters, what it costs and when, and its next step: a label and a path below the repository's GitHub page). A finding's `code` names one of these kinds; a client explains findings, levels and ages from here and holds no thresholds of its own ([Health](health.md)). `modules` describes the problems of reading a repository's modules the same way; none of them costs health. `features` says which parts are switched on (`pulls`, `issues`, `people`) |
| `GET /api/v1/prerequisites` | the features whose GitHub prerequisites do not hold ([Connect GitHub](github.md)): each `feature` (`catalogue`, `languages`, `pulls`, `issues`), `title` and `effect`; an administrator also gets the `source`, the `owners` whose installation lacks it, the missing `permissions` and `events` as GitHub's settings name them, `refused` (a token GitHub refused) and the `fix`. Empty when everything holds |
| `GET /api/v1/me` | the viewer: signed in or not, name, how identified (`proxy`, `oidc`, `token`; `none` when anonymous), whether it sees private repositories and is an administrator, its GitHub `login` when the credential knows it, and the ways to sign in |
| `GET /api/v1/snapshot` | the `version` and time (`builtAt`) of the data being served, readiness (`ready`) and each source with its count of repositories and its freshness |
| `GET /api/v1/events` | server-sent events announcing every new snapshot ([below](#the-event-stream)) |
| `GET /api/v1/openapi.yaml` | the contract |

### Search, tools and the assistant

| Request | Returns |
|---|---|
| `GET /api/v1/search?q=[&in=][&page=][&limit=]` | the hits of a query, best first, with the count of every kind; the query syntax is in [Search](search.md), the answer is [below](#the-search-answer) |
| `GET /api/v1/search/suggest?q=` | up to 8 repositories, groups and documents whose names start with the words, for a search box |
| `GET /api/v1/tools` | the read-only tools agents call, with their input schemas ([Agents: MCP and WebMCP](agents.md)) |
| `POST /api/v1/tools/{name}` | calls one tool with `{"input": {...}}` (16 KiB at most) and answers from the viewer's view |
| `GET /api/v1/assistant` | whether the assistant is set up, whether this viewer may ask, who may (`signed-in`, `admin`, `everyone`), the provider and model ([The assistant](assistant.md)) |
| `POST /api/v1/assistant/chat` | asks the assistant ([below](#ask-the-assistant)); answers server-sent events |

The addresses the admin page itself calls under `/api/v1/admin/` are not part of the contract.

## The event stream

`GET /api/v1/events` is a `text/event-stream`. It sends `event: snapshot` with the same JSON as `/api/v1/snapshot`, when the stream
opens and whenever the data changes, and `event: ping` (data `{}`) every 25 seconds, so a client can tell a quiet stream from a dead
one. The stream starts with `retry: 5000`, the wait a browser's `EventSource` keeps before it connects again.

```bash
curl -sN https://scp.example.org/api/v1/events
```

At most 1,000 streams are open at once. Past that the portal answers `503` with the code `too-many-streams` and `Retry-After: 30`:
poll `/api/v1/snapshot` instead.

## The search answer

The answer of `GET /api/v1/search` holds the count of every kind (`counts`), a numbered page of the best of at most 1,000 hits, and
`in=` to page through one kind. `corrections` reports a word that was searched with one letter changed. Each hit has its kind, its
repository, the page it opens (a document at the section's heading, a commit in the navigator) and a title and snippet as text in
parts, the matches flagged (`{"text": "session", "mark": true}`): never HTML. A query that cannot be searched is a `400` problem
saying why.

```bash
curl -s 'https://scp.example.org/api/v1/search?q=dep:slf4j+in:repo' | jq '.counts, [.hits[].repo]'
```

## Ask the assistant

Post the conversation to `POST /api/v1/assistant/chat` as JSON, the question last, user and assistant messages taking turns; the
portal keeps none of it. The answer is a stream of events: `tool` (`{"name", "label"}`, what the assistant reads), `text` (`{"text"}`,
pieces of the Markdown answer), then `done` (`{"usage": {"inputTokens", "outputTokens"}}`) or `error` (`{"code", "message"}`: `budget`,
`refusal`, or the provider's `auth`, `rate_limited`, `overloaded`, `bad_request`, `tools_unsupported`, `network`, `provider`). A comment
line is sent every 15 seconds. A request with a sign-in cookie must come from the portal's own pages; a token needs no such check.

```bash
curl -sN -H "Authorization: Bearer $(cat ~/.config/scp/token)" -H "Content-Type: application/json" \
  -d '{"messages":[{"role":"user","content":"Which repositories use acme-core?"}]}' https://scp.example.org/api/v1/assistant/chat
```

Who may ask, the budgets and what the assistant can read are in [The assistant](assistant.md).

## Images

Documents show images at `/images/{owner}/{name}/{id}`, served by the portal with a strong `ETag` and
`Cache-Control: public, max-age=3600`. They are addressed by the repository and answer for a fork whatever the choice of `forks`.
