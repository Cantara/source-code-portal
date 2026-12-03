---
title: "The admin page"
description: "What an administrator finds in each section of /admin, how scp.yaml is the base of what is changed there, and the download of the file."
group: The portal
order: 44
---

# The admin page

An administrator opens `/admin` and sees first what needs action, then reaches each area in one step. This page is for the
administrator and the operator: what each section holds, how `scp.yaml` is the base of what is changed in the pages, and how to
download the file with those changes written in.

## Opening it

The viewer menu in the header shows *Admin* to an administrator. Who is an administrator is in
[Sign-in and administrators](sign-in.md). Anyone else who opens `/admin` is told to sign in as an administrator, or that the account
is not one.

## The sections

The page shows one section at a time, each at its own address, so a link, the back button and a reload keep the section; an address
that names no section shows the overview. A menu beside the section (above it on a phone) names them, and a dot marks a section that
needs action.

| Section | Address | What it holds | Its home page |
|---|---|---|---|
| *Overview* | `/admin` | the warnings, a tile per area, the configuration with its download, the instance and the snapshot | [Monitor and troubleshoot](monitoring.md) |
| *Who sees what* | `/admin#visibility` | every product and repository with who sees it, the rules and the search-engine switch | [Who sees what](visibility.md) |
| *Announcements* | `/admin#announcements` | the announcements: written, previewed, published or held, removed | [Announcements](announcements.md) |
| *GitHub* | `/admin#github` | the sources, the webhook and the prerequisites | [Connect GitHub](github.md) |
| *Assistant* | `/admin#assistant` | the provider, the model, who may ask, and *Test the provider* | [The assistant](assistant.md) |

The pages' layouts are not a section here: an administrator changes them in the design mode (*Design this page*) on the page itself
([The dashboard](dashboard.md), [The presentation page](present.md)).

### Overview

The overview leads with the warnings of the portal's status, when there are any; the dot on *Overview* says so. Then four tiles,
each with what it means and a link to where it is acted on:

- *Repositories*: how many the portal holds, and how many everyone, only viewers who see private repositories and no one see
  (*Choose who sees what*).
- *GitHub*: *All set*, or how many things are to fix: sources whose listing is not fresh and prerequisites that are unmet (*See
  sources and prerequisites*).
- *Events*: *On* with the time of the last delivery, or *Polling* (*See the webhook*).
- *Jobs*: how many are running and how many wait.

Below them are the *Configuration* card ([the download](#download-scpyaml)), the *Instance* (ready, the sync engine alive, the jobs)
and the *Snapshot* (its version, when it was built, the repositories it holds, and how many of them only viewers who see private
repositories or no one see).

### GitHub

*Sources* is a table of the configured sources: each with the accounts it reads (for a GitHub App, all repositories or the ones
selected on the App), its count of repositories, the state and time of its listing, how it is kept fresh (*Events* or *Polling*,
with the interval of each kind of data) and the share of its rate limit that is left. *Webhook* tells whether events reach the
portal, the last delivery and the count of deliveries by result. *GitHub prerequisites* lists what a feature lacks from GitHub,
each with its fix. The dot on *GitHub* marks an unmet prerequisite or a listing that is not fresh.

## scp.yaml as the base of what administrators change

Who sees what, the announcements and the pages' layouts can all be set in `scp.yaml`, and changed in Admin. The file is the base; the
store keeps only what administrators changed. For each item, a product or repository, the list of rules, an announcement by its id,
a page's layout, the portal takes the store's change, else the file's, else the built-in default.

```yaml
visibility:
  groups:
    data-collector: {audience: no-one}
  repos:
    acme/aipp: {audience: everyone, search: false}   # search is on unless it says false
  rules:
    - {pattern: "^acme/mcp-", audience: signed-in}
layouts:
  present:
    elements: [{kind: telemetry}, {kind: products, view: tiles}]
announcements:
  - {id: maintenance, title: Planned maintenance, tone: notice, until: "2026-12-01T00:00:00Z"}
```

What each section may hold is on its home page: `visibility:` in [Who sees what](visibility.md), `layouts:` in
[The dashboard](dashboard.md) and `announcements:` in [Announcements](announcements.md).

- **Marked.** Admin marks each item that differs from the file (*changed here*, *added here*, *removed here*) with a way back to
  `scp.yaml`; the design mode says whether a page shows the file's layout and resets to it.
- **After a deploy.** A change in the store equal to the file is dropped at the start, so once the downloaded file is deployed the
  store holds no changes of its own, and the next change made in git takes effect.
- **Until then.** `/api/v1/status` warns while the store holds changes the file does not (*kept only in the store*; `config.changes`
  counts them per document): a store reset or lost would lose them. The overview's *Configuration* card says the same and counts
  them for who sees what, the announcements and the layouts.
- **Checked.** `scp config check` and the start refuse a `visibility:` or `layouts:` that does not parse, with its path. The other
  keys (sources, sign-in, access) are only in the file: nothing in Admin changes them, and nothing writes the file on the server.

## Download scp.yaml

*Admin*, *Overview*, *Download scp.yaml* (`GET /api/v1/admin/config.yaml`, administrators only) gives the file the portal started
with, with `visibility:`, `layouts:` and `announcements:` as they are in force.

Only those sections are written anew; every other line comes back byte for byte (comments, blank lines, long values), so a diff
against your file shows only what Admin changed. A section the file lacks is added at its end, and one that holds nothing is left
out. Put the file in your repository and deploy it; the configuration holds no secret, only the files that do.
