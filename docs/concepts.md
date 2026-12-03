---
title: "Concepts"
description: "The words the portal uses: source, repository, product, snapshot, freshness, viewer, health, the work that counts, modules and packages."
group: Start
order: 2
---

# Concepts

This page defines the words the portal and these pages use, each in a few sentences with a link to the page that explains it. It
is for anyone who meets the portal for the first time, as a reader or as the person who runs it. It gives no configuration keys,
thresholds or procedures: those are on the pages it links to.

## The portal

Source Code Portal (SCP) is an organisational dashboard for GitHub. It groups an organisation's repositories into the products and
systems they make up and shows, for every product and every repository, how healthy it is: when it last changed, whether it has a
release and a licence, how many issues are open, what it is built with and what it depends on. Commit logs, rendered READMEs and
documentation, status badges and a Markdown surface for LLM agents come from the same catalogue.

It is one program that serves the API and runs the web UI, kept current by GitHub's events and a scheduled sync. It only reads
GitHub: it never writes to it.

```text
GitHub ──events──┐
   │             ▼
   └──reads──▶ sync ──▶ the store (last good) ──▶ snapshot ──▶ pages, API, badges, Markdown, live updates
```

## Source

A source is one GitHub host with one credential, a GitHub App or a token, and the organisations and user accounts read with it.
A portal has one source or several, and an account belongs to one of them. What a source reads, and what each feature needs of
GitHub, is in [Connect GitHub](github.md).

## Repository

A repository is one GitHub repository that a source lists and admits to the catalogue. The portal knows it by GitHub's own
identity, so it survives a rename or a transfer: the old address leads to the new one. For each repository the portal reads its
README and documents, its commits, releases, build files, open pull requests and issues;
[What the portal reads from a repository](repository-guide.md) says what and how much. A repository's owner can add an optional file
named `scp.yaml` to it, [the descriptor](descriptor.md), to state a title, owners and the like. It shares its name with the portal's
configuration file but is a different file: one lives in a repository, the other with the person who runs the portal.

## Product (group)

A product is a named set of repositories that belong together: a system, a library family, a team's services. The person who runs
the portal writes the products in the configuration, where they are called groups: each has matchers that select its repositories
by name or topic, and one default repository that stands for it. A repository can be in more than one product, and new repositories
that fit a matcher join by themselves. A product with no member a viewer may see does not exist for that viewer.
[Products and groups](groups.md) is its home.

## Snapshot and freshness

Everything the portal serves comes from a snapshot: one complete, unchanging picture of the catalogue held in memory. When
something changes the portal builds a new snapshot and swaps it in, so a page never waits for GitHub and never shows half an update.
Open pages follow the swap through live updates.

Failure is data. Each thing the portal reads carries its freshness: when it was fetched, when it was last checked and whether that
worked. A read that fails keeps the last good value and marks it, and the pages say *Up to date*, *Delayed* or *Update failing*.
During a GitHub outage or at a rate limit the portal keeps serving what it has, with its age. The API tells freshness the same way
([JSON API](api.md)).

## Sync: events and polling

The sync is the part that reads GitHub. Every kind of data of every repository (its commits, its documents, its releases and so
on) has a time when it is next due; a job reads it then, and unchanged data costs nothing of the rate limit.

Two things make data due. **Events** are GitHub telling the portal that something happened (a push, a release, a pull request):
the portal reads that repository at once, so a change shows within seconds. **Polling** is the schedule: the portal lists every
account and reads each kind of data again at its own interval. Events only make a read happen sooner, so a lost event is repaired
by the next poll, and a portal that receives no events at all still stays current, later. How events reach a portal, with or
without an address GitHub can deliver to, is in [Connect GitHub](github.md).

## Store

The store is one SQLite file: the one place the portal's data lives. Memory only loads it, so a restart serves the last good
state before the first call to GitHub. Most of it is a copy of GitHub that can be read again, but what administrators save in the
pages is not, so the file is worth backing up. [Upgrade, roll back and back up](upgrading.md) is its home.

## Viewers

A viewer is whoever asks: a person in a browser, a script, an agent. The portal decides once per request who the viewer is and
serves the matching view of the snapshot, on every surface alike (pages, API, badges, Markdown, search, the assistant).

- **The public** is everyone who is not known. It sees the public repositories that are shown to everyone.
- **A signed-in viewer** is known: through the portal's sign-in, a token, or an authenticating proxy the portal trusts.
- **A private viewer** is a signed-in viewer in a group that may see private repositories. To everyone else a private repository
  does not exist: no page, list, count or search hit names it. A private viewer also sees what administrators show to *Signed in*
  only; a viewer who is signed in but in no such group sees what the public sees.
- **An administrator** is a private viewer who may also change things in the pages: who sees what, the layouts, the announcements.

[Who sees what](visibility.md) covers private repositories and the administrators' choices,
[Sign-in and administrators](sign-in.md) how a viewer is known, and [Security model](security-model.md) what is guaranteed.

## Three ways to run

One program runs the portal in three ways, chosen by the command and never by the configuration. A store belongs to one of them
from its first use, and the others refuse it.

- **`scp serve`** is the shared portal: one credential the operator chooses, one catalogue for everyone, with the views above.
  Start at [Quick start](quick-start.md) or [Production setup](production.md).
- **`scp personal`** is a portal of your own on your own computer: you sign in to GitHub once and see every repository you can
  read. It is for one person and serves that computer only ([The personal edition](personal-edition.md)).
- **`scp enterprise`** serves GitHub Enterprise organisations to everyone who signs in: each person links a token of their own and
  sees exactly what GitHub lets them read ([Enterprise](enterprise.md)).

## Health

Health is the portal's judgement of a repository from what it holds: its activity, its release and licence, its open issues and
pull requests. The judgement is a list of findings, each with a penalty and a next step, and a level: good, watch or attention.
A product's health weighs its repositories, the default repository and the recently active ones more. Every rule is in
[Health](health.md), and the portal serves the rules it applies, so no page keeps a threshold of its own.

## The work that counts

The portal tells who made each commit: a person, a person assisted by an AI, a coding agent, or automation (CI, dependency and
release bots). From that it counts three kinds of work: **by hand**, **with AI** and **by automation**. A **sweep**, one change
landing in many repositories on the same day, counts as automation and not as a person's work, however it was authored.

The work that counts is the reader's lens: which of the three kinds the activity, the latest commits and the counts include. Each
reader chooses it for themselves. [Commits and the work that counts](commits.md) is its home.

## Modules

A module is a part of a repository with a build file of its own: a Maven module, a workspace package, a crate, an app. The
portal reads the build files and makes a tree of modules, nested as the repository nests them, with each module's language, its
dependencies and the links between modules. A repository with several is shown as a monorepo, and a module has a page of its own.
[Modules](modules.md) is its home.

## Packages

A package is what a repository publishes for others to use: a Maven artefact, an npm package, a crate, a Go module and so on. The
portal finds what a repository publishes from its build files and asks the registry it is published to for the newest version,
which is often a truer sign of a release than a GitHub release. [Published packages](packages.md) is its home; the releases
themselves are in [Releases](releases.md).
