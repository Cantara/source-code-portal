---
title: "Products and groups"
description: "Sort the repositories into products with catalog.groups: the matchers, the default repository, and how to try the groups before you deploy."
group: Set up
order: 13
---

# Products and groups

A group puts repositories together under one name. This page is for the operator who writes `catalog.groups` in `scp.yaml`: what a
group is to a reader, how its matchers select repositories, and how to see where every repository lands before the portal runs.

## What a group is

To a reader a group is a product: a card on the dashboard, a page at `/groups/{id}` and a filter on every list. The operator defines
the groups in `scp.yaml`. A repository can be in several groups. Repositories in no group are counted on the dashboard and listed by
the API.

```yaml
catalog:
  groups:
    - id: identity
      name: Identity
      description: Sign-in and access management
      default_repo: identity-service
      match: [{ prefix: identity- }, { topic: iam }]
    - { id: other, name: Other, default_repo: handbook, match: [{ unclaimed: true }] }
```

| Field | Required | Meaning |
|---|---|---|
| `id` | yes | the id in the address `/groups/{id}`: lower-case letters, digits and dashes, at most 63 characters, unique |
| `name` | yes | the display name, at most 120 characters |
| `description` | no | at most 500 characters |
| `default_repo` | yes | the name of the group's main repository ([The default repository](#the-default-repository)) |
| `sources` | no | the source ids the group draws from ([Connect GitHub](github.md#sources)); without it, all sources |
| `match` | yes, unless `sources` is set | 1 to 64 matchers; a repository any matcher selects is a member |

The groups are shown in the order of the file: that is the order of the dashboard. There can be at most 500.

## Matchers

Each matcher has exactly one field. Matchers see the repository name, except `topic`:

| Matcher | Selects |
|---|---|
| `exact: name` | the repository with that name (case-insensitive) |
| `prefix: identity-` | names starting with the prefix (case-insensitive) |
| `glob: "*-service"` | the whole name against `*` and `?` (case-insensitive) |
| `regexp: "^scp-(api\|web)$"` | the whole name against an RE2 expression (case-sensitive unless `(?i)`) |
| `topic: iam` | repositories with that GitHub topic |
| `catch_all: true` | every repository |
| `unclaimed: true` | the repositories no other group selects (in at most one group): the ones that still need a home |

- A pattern always matches the whole name: a `regexp` is anchored for you, so `identity` selects only the repository `identity`, and
  `identity.*` the names that start with it.
- A `glob` has at most 6 `*`. A `regexp` is at most 256 bytes, and one that is too complex is refused. RE2 has no look-ahead,
  look-behind or back-references. Quote a `regexp` in single quotes in YAML.
- A `topic` is written as GitHub writes topics: lower-case letters, digits and dashes, at most 50 characters.
- `unclaimed` takes, within the group's `sources`, what no other group selects. It is resolved after the other groups.
- The same matchers, without `catch_all` and `unclaimed`, keep repositories out of the catalogue in a source's `exclude`
  ([Connect GitHub](github.md#what-a-source-leaves-out)). A repository a source leaves out is in no group.

## A group by its sources alone

Without `match`, a group with `sources` takes every repository of those sources. That makes an account's own group with no names:

```yaml
catalog:
  groups:
    - { id: example-person, name: Example person, default_repo: notes, sources: [example-person] }
```

With an App source the installation's selection then decides what the group holds
([Connect GitHub](github.md#the-apps-selection-is-the-subscription)).

## The default repository

`default_repo` is the name of the group's main repository, matched without regard to case among the group's members. The group's
health weighs it more than the others ([Health](health.md)) and the group's release badge is its release ([Badges](badges.md)). A fork
named as a `default_repo` is always shown ([Connect GitHub](github.md#forks)).

At the start the portal checks that the group's own matchers select the name. A `default_repo` that is not among the members later
(the repository was renamed, or the listing does not have it) does not remove the group: the group stays, the API says
`defaultRepoState: missing`, and `scp config groups` prints `MISSING`.

## Retired members

A member GitHub archived, or whose own `scp.yaml` says `lifecycle: deprecated`, is retired. A retired repository is not one of its
product's repositories: the product's page, card and counts leave it out, and the product's page links to its retired ones in the
[Archive](archive.md), which says what is left out and why.

## A group with no visible member

A group (a product) with no repository a viewer can see is not shown to them at all: a product of private repositories is absent for
the public (its page answers 404 like an unknown group) and appears for those who see them; a group that matches nothing is shown to
nobody (`scp config groups` lists what each matcher takes). A group whose members are all retired still exists.
[Who sees what](visibility.md) says who sees which repository.

## What is checked at the start

`scp serve` and `scp config check` refuse a configuration with a group that has a bad or duplicate `id`, a missing `name` or
`default_repo`, an unknown source, a matcher that does not compile or has more than one field, `unclaimed: true` in more than one
group, or a `default_repo` that is not a repository name or that the group's own matchers do not select. Every problem is listed with
its key. Three things are warnings only, printed and not refused: a `default_repo` the matchers do not select in a group that has a
`topic` matcher (the topics are known only from GitHub), more than one group with `catch_all`, and a matcher that matches the empty
name. A group with `unclaimed`, or with `sources` alone, has no such check of its `default_repo`: its members are known only from a
listing.

## Try the groups before you deploy

`scp config groups` shows which group each repository lands in, the repositories no group selects and those the source filters leave
out, from a listing of the accounts (it does not call GitHub itself):

```bash
gh api --paginate "orgs/acme/repos?per_page=100" > repos.json   # or one repository name per line
gh api --paginate "user/repos?affiliation=owner&visibility=all&per_page=100" >> repos.json   # your own user account
scp config groups -c scp.yaml --repos repos.json
```

`--repos` takes the JSON GitHub returns, or a file with one repository name per line (then topics, forks, archived and private
repositories are not known), or `-` for standard input. The command uses the portal's own matching, so what it prints is what the
dashboard shows:

```text
identity: Identity (3 repositories; default acme/identity-service)
  identity-admin
  identity-service
  identity-web
other: Other (1 repositories; default acme/handbook)
  handbook
Left out by the source filters (1):
  billing-internal (private; include_private)
Forks hidden by default (1):
  build-tool (fork; name it as a default_repo or an exact matcher, or set include_forks)
```

After the groups come up to three lists: *In no group*, *Left out by the source filters* (each with the key that would admit it:
`include_archived`, `include_private`, or `exclude`) and *Forks hidden by default*. A group whose default repository is not among
its members says `default MISSING`.

## Move from the Java portal's config.json

The Java portal read `config.json` with `github.organization` and `github.repos[]` (or `groups[]` with `repository-match` in its
newer example). Map each entry:

| Java portal | `scp.yaml` |
|---|---|
| `groupId` | `id`, in lower case with dashes (`PaymentService` becomes `paymentservice` or `payment-service`) |
| `display-name` | `name` |
| `description` | `description` |
| `default-group-repo`, `default-group-repository` | `default_repo` |
| `repo`, `repository-match` patterns | `match` entries (below) |
| `github.organization` | `orgs` of a source in `github.sources` |
| `branch`, `badge`, `external`, `title` | dropped: the portal reads the default branch and has no Jenkins or Snyk badges |

The old patterns were Java regular expressions searched anywhere in the name, case-sensitive. So `Billing*` meant "contains `Billin`",
and `API` meant "contains `API`". The intent was nearly always a name or a prefix. Translate by intent, then let
`scp config groups` confirm:

- `Name` (a plain name) becomes `exact: Name`, unless the old substring match caught more repositories that you want; then
  `regexp: '.*Name.*'`.
- `Name*` becomes `prefix: Name`.
- Anything else becomes a `regexp` with the whole-name pattern you mean; `'.*(?:pattern).*'` keeps the old meaning.

Keep the old `groupId` as the `id`, in lower case: the Java portal's group addresses then find the group, with case and dashes
ignored. Compare the output of `scp config groups` with what the old portal showed, group by group.
