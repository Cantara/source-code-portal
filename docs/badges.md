---
title: "Badges"
description: "Every badge address for repositories and groups, what each badge shows, and how badges are cached."
group: Reference
order: 61
---

# Badges

The portal draws flat SVG badges for READMEs and wikis: a repository's last commit, release, licence, open issues, open pull requests
and health, and the same for a group. This page is for whoever puts one in a README. The portal draws them itself, so no third-party
service sees your traffic.

## Put a badge in a README

A badge is an image address on the public listener. Link it to the page it tells about:

```markdown
[![last commit](https://scp.example.org/badges/repos/acme/core/last-commit.svg)](https://scp.example.org/repos/acme/core)
```

The owner and the name match in any casing, and the old address of a renamed repository still answers its badge. Each badge says its
label and value to screen readers (`role="img"`, an `aria-label` and a `title`), and its white text has a contrast of 4.5:1 or more on
every colour.

## Repository badges

| Badge | Path | Shows |
|---|---|---|
| last commit | `/badges/repos/{owner}/{name}/last-commit.svg` | the age of the newest default-branch commit in UTC days (`today`, `yesterday`, `5 days ago`, `3 weeks ago`, `4 months ago`, `2 years ago`): green up to 90 days, blue up to a year, amber beyond |
| latest release | `/badges/repos/{owner}/{name}/release.svg` | the tag of the latest stable release ([Releases](releases.md)) |
| licence | `/badges/repos/{owner}/{name}/license.svg` | the SPDX id GitHub gives; `other` for a licence GitHub does not recognise |
| open issues | `/badges/repos/{owner}/{name}/issues.svg` | `12 open`, green at `0 open`. Pull requests are left out once the portal has read the issues or the pull requests; until then it is GitHub's count of both |
| open pull requests, and how many wait for a review | `/badges/repos/{owner}/{name}/pulls.svg` | `3 open, 1 to review`, `3 open` when none waits for a review, `none open` in green |
| health score | `/badges/repos/{owner}/{name}/health.svg` | the score, 0 to 100, in the colour of its level: green for good, amber for watch, red for attention ([Health](health.md)) |

## Group badges

| Badge | Path | Shows |
|---|---|---|
| repositories in a group | `/badges/groups/{group}/repos.svg` | the count of its repositories |
| a group's weighed health | `/badges/groups/{group}/health.svg` | the group's score in the colour of its level |
| a group's newest commit | `/badges/groups/{group}/last-commit.svg` | the age of the newest commit among its repositories, coloured as a repository's |
| a group's release (its default repository's, else the newest) | `/badges/groups/{group}/release.svg` | the tag of the default repository's latest stable release, else of the newest among its repositories |
| a group's open pull requests | `/badges/groups/{group}/pulls.svg` | the open pull requests of all its repositories, and how many wait for a review |

`{group}` is the group's id ([Products and groups](groups.md)). Counts of 1,000 and more are shortened (`1.2k`, `3M`).

## When there is nothing to show

- **None.** A grey badge says `none` when the portal has read the repository and there is nothing: no commit, no release, no licence,
  or no health score (a retired repository has none).
- **Unknown.** A grey badge says `unknown` until the portal has read the commits, the releases or the pull requests. A group's pull
  requests badge says so until every repository of the group is read.
- **Not found.** An address that names no repository, group or badge the viewer sees answers `404` with a grey `badge: unknown` image,
  so a README shows a badge and not a broken picture.
- **Starting.** Until the portal has loaded its catalogue, every badge answers `503` with `badge: starting` and `Retry-After: 15`.

## Who sees a badge

A badge answers from the viewer's view, as every page does ([Who sees what](visibility.md)). The badge of a private repository
answers `404` to the public, and on a portal that answers signed-in viewers only, badges show in a README only to readers signed in
to the portal. Badges are addressed by the repository and answer for a fork whatever the choice of `forks` ([JSON API](api.md#forks)).

A portal with the open pull requests switched off has no `pulls.svg`: the address answers `404`
([Pull requests and issues](pulls-and-issues.md)).

## Caching

Badges are cached for five minutes (`Cache-Control: public, max-age=300`) and carry a strong `ETag`; send `If-None-Match` to get
`304 Not Modified`. A badge that says `none` or `unknown` is cached for one minute and carries no `ETag`, so the value shows soon
after it is read. The `starting` badge is not stored. An age changes at midnight UTC, with no change of data. A badge answered to an
identified viewer is `Cache-Control: private`.

Badges are served as `image/svg+xml` with `Cross-Origin-Resource-Policy: cross-origin`, so any site may show them.

## Badge addresses of the Java portal

When the portal replaces the earlier Java portal on the same host name, the badges other repositories' READMEs still hold keep
working: `/badge/license|shields-issues|shields-commits|shields-releases/{repo}/{branch}` redirects (`308`) to
`/badges/repos/{owner}/{repo}/license.svg`, `issues.svg`, `last-commit.svg` and `release.svg`. The repository is found by its name.
Jenkins and Snyk badges answer `410 Gone`.
