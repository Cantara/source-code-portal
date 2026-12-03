---
title: "Releases"
description: "What the Releases page lists, where a release's notes come from, how GitHub releases and published packages are told apart, and how fast one shows."
group: The portal
order: 35
---

# Releases

*Releases* in the header (`/releases`) lists what the repositories published, newest first: GitHub releases and the packages published
to registries. This page tells readers what the list holds and operators how a release reaches it.

## What is kept

The portal keeps each repository's 20 newest published releases (drafts are never listed). Of each it keeps the tag, the name, when it
was published and by whom, whether it is a pre-release, and its notes.

The latest stable release is the newest one that is not a pre-release. It is also what the release badges and a repository's summary
show ([Badges](badges.md)).

It needs the App's *Contents* permission and the *Release* event, which the portal already asks for ([Connect GitHub](github.md)).

## The page

By default the page shows the latest release of each repository, the newer of its latest stable GitHub release and the newest release
of the packages it publishes to registries (Maven, npm, PyPI and the others the portal reads, [Published packages](packages.md)): a
repository that publishes only to a registry is listed too, with the registry's name beside its version.

A release shows its tag (a link to GitHub), its name, the first line of its notes, who published it and when; one published by a bot
says so, and a pre-release is marked.

The filter panel at the left ([The dashboard](dashboard.md#the-filter-panel-of-the-list-pages)) holds every choice, applied as it is
made:

| Group | Choices |
|---|---|
| *Which releases* | *Latest per repository*, *Every release*, *Stable* or *Pre-releases*, each with its count |
| *Source* | *GitHub and packages*, *GitHub releases* or *Packages* |
| Product, *Repository* | one product, one repository |
| *Published* | *Any time*, or the last 7, 30 or 90 days or year |
| *Order* | *Newest first*, *Oldest first*, *Repository* or *Product* |

A repository's page has a *Releases* panel, and a product's page lists the latest of each of its repositories. A retired repository's
releases are not in its product's list ([Archive](archive.md)).

## Packages among the releases

- The portal holds a package's newest release only, so the page shows no earlier versions of it.
- A package whose registry gives no publication date is not listed.
- A package published with the version of a GitHub release is that release and is listed once (a leading `v` is ignored).

## Release notes

Under a release, *Release notes* opens the notes of that version (the same on a repository's and a product's page):

- the GitHub release's own text, cut at 6 KiB with a link to the rest, or
- for a package release and a release without a body, the section of the repository's root `CHANGELOG.md` (also `CHANGES`, `HISTORY`,
  `NEWS`, `RELEASES`, `RELEASE_NOTES`) for that version, marked *from the changelog*.

A section starts at a heading that names the version (`## 1.2.3`, `## [1.2.3] - 2026-01-01`, `## v1.2.3`) and ends at the next heading
of its level or above; the ten newest are read, each cut at 3 KiB. A changelog larger than 512 KiB is not read.

The notes are drawn as the portal draws a repository's documents ([What the portal reads from a repository](repository-guide.md)), with
two differences: headings become bold paragraphs, and images become their alternative text.

## How fast a release shows

The portal reads a repository's releases when GitHub sends a *Release* event, and every 6 hours as a safety net. A read is a
conditional request that costs no rate limit when nothing changed.

Where no events reach the portal, or none that can be caught up, it reads every 30 minutes instead: no receiver and no
`webhook.catch_up`, or a receiver for a source without an App. `/api/v1/status` lists each source's mode and how often each subject is
refreshed. [Connect GitHub](github.md) tells how events reach the portal.
