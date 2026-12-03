---
title: "Insights"
description: "The five questions the Insights page answers about your fleet, what each answer is derived from and what is left out."
group: The portal
order: 38
---

# Insights

*Insights* in the header (`/insights`) answers five questions from what the portal already holds: how often the fleet ships, what
it is built on, what it leans on, where knowledge sits with one person and what has gone quiet. This page tells a reader what each
answer is derived from, and an operator that there is nothing to set up.

## What the page is

Insights reads nothing more from GitHub and needs no setting. Every answer is derived on request from the data the other features
already keep (the releases, the build files, the commits), in the view of the person asking: a private repository counts only for
those who may see it.

The page is five cards. Each card has its question as the heading and the answer first, a number or a sentence, then a graph. *Show
as a table* under a graph opens the exact figures. The filter panel at the left narrows the page to one product, and a product's page
links to its own insights (*Insights of this product*, `/insights?group=<id>`).

Insights answers questions. It does not rank people or products.

Agents read the same answers with the tool `fleet_insights` ([Agents: MCP and WebMCP](agents.md)), and scripts with
`GET /api/v1/insights` ([JSON API](api.md)), whose answer also tells the thresholds named below.

## How often does the fleet ship?

The card counts the stable releases of the last 12 months, month by month, and gives each product the median days between its last
five stable releases (a product that ships weekly is not better than one that ships quarterly). Pre-releases do not count. A product
needs two stable releases for a median, and one that never released says *None released*.

The graph is the release rhythm: the last 52 weeks, a row for each of the 12 products with the most stable releases, a cell for each
week (a week starts on Monday, UTC). Only the 20 newest releases of each repository are held ([Releases](releases.md)), so the weeks
before that are empty for a repository that ships often.

## What is the fleet built on?

The card counts the languages and build tools the build files name, each with its share of the fleet, and for each runtime the
versions the build files name (`go 1.21`, `node >=18`), from the oldest to the newest. The oldest version of each runtime is
marked: where the fleet is behind.

It counts only what build files say. A repository with no build file that names a language is counted apart, as one that named no
language, and a version without a number in it is left out. What the portal reads of a build file is in
[What the portal reads from a repository](repository-guide.md).

## What does the fleet lean on?

The card lists the internal libraries with the most dependants, at most 10: the repositories of the scope that other repositories
depend on, with the count of those dependants, up to 10 of them by name and the library's latest release. A retired library that is
still used is marked *Archived, still used* or *Deprecated, still used* (what retires a repository is in [Archive](archive.md)).

Below the bars is the matrix *Who leans on which*: the libraries as rows and, as columns, the 24 repositories that use most of them. A
column filled in many rows is a repository tied to many libraries; a full row is a library everything leans on.

## Where does knowledge sit with one person?

The card lists the repositories where one person wrote 90% or more of the people's recent commits. The rule reads the 100 newest
commits of the default branch, leaves out automation and sweeps ([Commits and the work that counts](commits.md)), and judges a
repository only when at least 20 commits by people remain.

It names repositories and never the person, in the page, the API and the tool alike. The list is of places to share the knowledge,
not of people to watch. The graph shows how much of the people's recent commits the busiest author wrote, in bands of 10%, over the
repositories the rule judges.

## What has gone quiet?

The card counts the repositories by how long ago they changed, in the activity bands the fleet map uses (active, recent, quiet,
dormant; the bands are told in [Health](health.md#activity)), for the fleet and for each product. It lists the dormant ones, the
candidates for retirement, the longest quiet first and at most 50. Here a repository's last change is its newest commit on the
default branch, whoever made it, else its last push.

## What is left out

- Retired repositories (archived, or marked deprecated) are left out of all five insights but the libraries, where a retired library
  still in use is the point.
- Automation and sweeps do not count as a person's commits.
- No author is ever returned: the answers hold counts and repositories.
- Repositories the viewer may not see: every answer is from the viewer's own view.
