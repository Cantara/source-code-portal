---
title: "Pull requests and issues"
description: "The open pull requests and whose turn each is, the open issues and where each stands, where the portal shows them and how to switch them off."
group: The portal
order: 34
---

# Pull requests and issues

The portal lists the open pull requests and the open issues of every repository a reader may see, for the fleet, a product and a
repository. This page tells readers what the states mean and operators what the two features need and how to do without them. Closed
and merged ones are not kept.

## Pull requests: whose turn

*Pull requests* in the header (`/pulls`) lists every open pull request a reader may see, and says for each whose turn it is. A pull
request has one state, the first of these that holds:

| State | When | Whose turn |
|---|---|---|
| *Draft* | it is a draft | the author's |
| *Not read yet* | the portal has listed it and not yet read its reviews and checks | nobody's yet |
| *Conflicts* | it conflicts with its base branch | the author's |
| *Failing checks* | the checks of its newest commit failed | the author's |
| *Changes requested* | a reviewer asked for changes | the author's |
| *Needs review* | a review is required, or none approved yet | the reviewers' |
| *Checks running* | its checks are running | CI's |
| *Ready to merge* | approved, or no review required, and the checks pass or there are none | a maintainer's |

People's come before automation's, those waiting for a review first, then the longest idle. The states are filters with their counts,
and the product, the repository, whose and the order are in the same filter panel
([The dashboard](dashboard.md#the-filter-panel-of-the-list-pages)), a form that works without JavaScript. Drafts are left out until
you switch on *Drafts* or pick the *Draft* state. A row links to the pull request on GitHub and shows its repository and number, its
author, when it was opened and last touched, its size (`+12 -3`) and its labels.

A pull request by Dependabot, Renovate, Snyk (its `snyk-fix-` and `snyk-upgrade-` branches, whoever's account it uses) or any `[bot]`
is automation, and counts only when the work that counts holds automation. A coding agent's pull request is a person's, as its commits
are ([Commits and the work that counts](commits.md#who-made-a-commit)).

### Where else they show

- The dashboard's telemetry and the presentation page's strip count them.
- The dashboard's side panel and the side column of `/present` list the newest ([The dashboard](dashboard.md#the-side-panel)).
- The dashboard's product table (*Pull requests*) and the repository table on a product's page (*PRs*) have a column.
- A product's page has a panel with the ones that wait longest, whose turn first, and a repository's page a panel with its ten that
  wait longest and the counts by state.
- In a repository's commit navigator, a branch with an open pull request carries it beside its name.
- A badge, the search kind `pull` and the tool `open_pull_requests` read the same data ([Badges](badges.md), [Search](search.md),
  [Agents: MCP and WebMCP](agents.md)).

## Issues: where each stands

*Issues* in the header (`/issues`) lists every open issue a reader may see, pull requests left out, and says for each where it
stands:

| State | When |
|---|---|
| *Assigned* | someone is assigned |
| *Needs triage* | no label, milestone or issue type: nobody has looked at it |
| *Unassigned* | looked at, nobody took it |

Its kind is GitHub's issue type when set, else read from its labels: a bug (bug, defect, regression, crash), a feature (enhancement,
feature, improvement), a question (question, support) or other.

People's come before automation's (Renovate's dependency dashboard is automation), those needing triage first, then the longest idle.
The states are filters with their counts, and the kind, the product, the repository, whose and the order are in the same filter panel,
a form that works without JavaScript. A row links to the issue on GitHub and shows its kind, its repository and number, who has it,
its comments and how long it has been idle.

### Where else they show

- A product's and a repository's page have a panel with the ones that wait longest, and the product page's issue counts link to
  them.
- The dashboard's side panel and the side column of `/present` list the newest ([The dashboard](dashboard.md#the-side-panel)).
- The dashboard keeps its signal, the *backlog* finding ([Health](health.md)).
- The search kind `issue` and the tool `open_issues` read the same data.

## Mine

When the portal knows the reader's GitHub login, the two pages show a *Mine* group in their filter panel: *Opened by me* and *Asking my
review* for pull requests, *Opened by me* and *Assigned to me* for issues. The login comes from the reader's token: an `auth.tokens[]`
entry with `login` ([Sign-in and administrators](sign-in.md)), which [the personal edition](personal-edition.md) sets by itself. A
reader without one sees no such group. A review asked of a team is not counted as asked of its members. The filters are plain
address fields (`?reviewer=your-login`), so a filtered page can be bookmarked, and the counts of the states cover what is yours.

## What is read

- **Pull requests**: up to 100 open ones per repository, the most recently updated first, with the exact total. For each: its
  review decision, checks, whether it can be merged, its size and up to 5 labels. No bodies, comments or review text.
- **Issues**: up to 100 open ones per repository, the most recently updated first, from up to 3 pages of GitHub's issues listing (the
  pull requests in that listing are left out). For each: its labels (up to 5), assignees, comment count, milestone and issue type. No
  bodies or comments' text.
- An archived repository's are read once.
- Both are read every 15 minutes and at once when GitHub sends an event. Running checks are asked again after 5, 10, 20 and then 60
  minutes, and every pull request's state once an hour. [Connect GitHub](github.md) has the events and what a missing permission
  does.
- **The cost of pull requests.** The listing is a conditional request, free when nothing changed (GitHub does not count a 304), and
  only a changed repository costs one GraphQL query for the reviews, checks and mergeability of the pull requests that changed.
- **The cost of issues.** GitHub's issues listing is read as conditional requests (an unchanged page is free), with no GraphQL. An
  issue event is sent when one is opened, edited, labelled, assigned or closed; a comment waits for the next read.

They need the App's *Pull requests*, *Checks* and *Commit statuses* read permissions for the pull requests and *Issues* for the
issues; without them GitHub refuses the listing and the page stays empty.

## Health

A repository's open issues do not count its pull requests. Three findings come from these lists: *waiting for review* (a person's pull
request idle while it waits for a review), *old updates* (automation's left open) and *backlog* (many open issues). Their thresholds
and penalties are in [Health](health.md).

## Switching them off

Switch a feature off in `scp.yaml`:

```yaml
features:
  pulls: false    # default true
  issues: false   # default true
```

A switched-off feature is not there at all: it has no page, header link, panel, dashboard element, tool or search kind, and its API
answers `404`. With the pull requests off the `pulls.svg` badges answer `404` too ([Badges](badges.md)); the issues badge stays, as it
shows GitHub's own count. What switching off means on GitHub's side is in
[Connect GitHub](github.md#doing-without-pull-requests-or-issues).

The rest works with what it still reads: the findings of pull requests (*waiting for review*, *old updates*) are not made, and the
*backlog* finding judges the best count held: the issues read, else GitHub's count less the open pull requests read, else GitHub's own
count of issues and pull requests together, which the finding then says.
