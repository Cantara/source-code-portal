---
title: "Archive"
description: "Which repositories the portal counts as retired, what the Archive page says of each, and how a retired repository leaves its product."
group: The portal
order: 37
---

# Archive

*Archive* in the header (`/archive`) lists the retired repositories a reader may see. This page tells readers and repository owners
what retires a repository and what the portal then shows of it.

## What retires a repository

A repository is retired when GitHub archived it, or when its `scp.yaml` says `lifecycle: deprecated`
([The scp.yaml descriptor](descriptor.md)). Archived wins: a repository that is both is listed as *Archived*.

A quiet repository is not retired, only dormant ([Health](health.md#activity)). There is no age rule.

The page needs no setting and nothing from GitHub that the portal does not already read. A source that does not list archived
repositories (`github.sources[].include_archived: false`, [Connect GitHub](github.md)) keeps them out of the catalogue, and so out of
this page.

## What the page shows

Each row says:

- why the repository is retired: *Archived* or *Deprecated*;
- when it was last active (its newest default-branch commit, else its last push; GitHub dates no archive, so the portal does not
  invent a date of retirement);
- its latest release;
- how many other repositories still depend on it: their build files name one of its packages (archived ones are not counted);
- how many people wrote its recent commits (its newest 100, automation left out), counted and never named.

The reasons are filters with their counts. The product, a name, *Still depended on* and the order (*Last active first*, *Name*,
*Product*, *Most depended on first*) are in the same filter panel ([The dashboard](dashboard.md#the-filter-panel-of-the-list-pages)),
a form that works without JavaScript.

A retired repository that others still depend on is the useful exception: it is a finding for its owners, not a health penalty.

A private archive entry is shown only to those who may see the repository.

## Out of its product

A retired repository is not one of its product's repositories: the product's page, card, counts, health, fleet map and lists of
commits, pull requests, issues and releases leave it out, and the product's page links to its retired ones here. It has no health
score.

A repository archived or deprecated after the portal listed it leaves its product at the next update, and one brought back returns.
Its own page stays: an archived repository is marked *Archived* there, a deprecated one shows its lifecycle.

[Insights](insights.md) leaves retired repositories out too, except as libraries others still use.
