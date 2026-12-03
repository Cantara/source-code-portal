---
title: "Health"
description: "How the portal scores a repository and a product: the levels, every finding with its points and next step, and where the rules are served."
group: Repositories
order: 52
---

# Health

Every repository gets a health score from 0 to 100, so the owner of a product sees what needs attention. This page is for the
owners of repositories and products: what costs points, what to do about each finding, and how the repositories of a product are
weighed into one score. Every point a score loses is a finding the reader can see: the score summarises, the findings say what to
do.

## The score and its levels

A repository starts at 100 and loses points for each finding, at most once per kind of finding and never below 0.

| Level | Score |
|---|---|
| *Good* | 80 and above |
| *Watch* | 50 and above |
| *Needs attention* | below 50 |

Archived repositories and those with `lifecycle: deprecated` in their [descriptor](descriptor.md) have no score and leave their
product; the portal lists them on its *Archive* page ([Archive](archive.md)).

## The findings

| Finding | Code | Points | When | Next step on GitHub |
|---|---|---|---|---|
| *Dormant* | `dormant` | 30 | no change by a person for more than 2 years | archive it in its settings, or revive it |
| *Not updating* | `failing` | 25 | the portal failed to read the repository or its commits three times in a row, or has never read them | check that it is still on GitHub |
| *Unreleased* | `unreleased` | 20 | commits landed after the latest release, and that release is more than 90 days old | draft a release |
| *No licence* | `no-licence` | 20 | a public repository where GitHub detects no licence | add a licence |
| *Backlog* | `issues` | 10 or 20 | more than 20 open issues, or more than 50 | triage the open issues |
| *Waiting for review* | `reviews` | 5 or 15 | a person's pull request idle for more than 7 days waiting for a review, or more than 30 | review the open pull requests |
| *Old updates* | `updates` | 5 | a pull request by automation open for more than 30 days | merge or close the dependency updates |
| *Quiet* | `quiet` | 10 | no change by a person for more than 6 months | look at its last changes |

A finding's severity follows its points: *High* from 25, *Medium* from 20, *Low* below. *Dormant* and *Quiet* are one scale: a
repository has one of them or neither.

**A change by a person.** The last change is the newest commit of the default branch that is people's work; without commits it is
the last push. Commits by automation, and sweeps, do not count as change. Commits by coding agents and commits with an AI co-author
do count: someone set the agent to work. What makes a commit one or the other is in
[Commits and the work that counts](commits.md). When every commit the portal has read is automation's, the oldest of them stands
in, and the finding says *more than*.

**Unreleased.** The latest release is the latest GitHub release or the newest version of a package the repository publishes,
whichever is newer ([Releases](releases.md), [Published packages](packages.md)). Every commit after it counts, automation's too. A
release that carries no date (a Swift or Go version that is only a tag) is never unreleased, and a repository without a release has
no such finding.

**Backlog.** Pull requests are not counted: the portal counts the open issues it has read, else GitHub's count less the open pull
requests. When neither the issues nor the pull requests are read (both [switched off](pulls-and-issues.md)), GitHub's count of
both stands in, and the finding says *open issues and pull requests*.

**Waiting for review** counts from the pull request's last update, and takes the one that has waited longest. **Old updates**
costs its points once, however many of automation's pull requests are old. With the pull requests switched off
([Pull requests and issues](pulls-and-issues.md)) neither finding is made.

## Activity

Beside its health a repository has an activity on the dashboard, from its last change of the work that counts: the kinds of work
the reader has chosen to count ([Commits and the work that counts](commits.md)). Health itself always counts people's work.

| Activity | When |
|---|---|
| *Active* | changed in the last 30 days |
| *Recent* | changed in the last 6 months |
| *Quiet* | changed in the last 2 years |
| *Dormant* | no change for 2 years, or none read |
| *Archived* | archived on GitHub |

The last 30 days are also the window of the activity counts on the [dashboard](dashboard.md).

## A product's health

A product's health weighs its repositories: one changed in the last 6 months counts twice, the product's default repository three
times more. The product's score is the weighted mean of its scored members, rounded. A product with a repository that needs attention
is never shown as good: its level is *Watch* at best.

The product's findings are its members' findings, the most costly first (the points times the member's weight). The dashboard shows
the first five and says how many there are; the product's page shows them all. The fleet is weighed the same way over every
repository, without a default repository.

Health is worked out for each request from what the viewer may see: a product's score for a signed-in viewer counts the private
repositories that viewer sees, and the public's score does not.

## Where it shows

- **The repository's page** has a *Health* card: the score, its level and each finding, ending with its next step as a link to the
  place on GitHub where it is taken. A finding's mark on a card or a product's page links to this card (`#finding-<code>`).
- **The dashboard, the product cards and the product's page** show the fleet's and each product's score, level and findings
  ([The dashboard](dashboard.md)).
- **Badges**: a health badge for a repository and for a product ([Badges](badges.md)).
- **The JSON API**: `health` on a repository, a group and the dashboard ([JSON API](api.md)).

## Where the rules are served

Every threshold and penalty on this page is served by `GET /api/v1/rules`, in words built from the values the portal applies:
`windowDays`, the `levels` with the scores they start at, the `severities`, the `activity` levels, and every kind of `findings`
with its `code`, `label`, why it matters (`about`), its `penalties` (the points and when) and its next step (`action`: a label and
a path below the repository's page on GitHub). The pages of the portal explain from this answer and hold no threshold of their own.
The answer also lists the problems of reading [modules](modules.md#problems-of-reading) (`modules`), none of which costs health,
and leaves out the findings of a feature that is switched off.
