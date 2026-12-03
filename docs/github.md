---
title: "Connect GitHub"
description: "Give the portal read access with a GitHub App or a token, name the accounts it reads, and let webhooks bring changes within seconds."
group: Set up
order: 11
---

# Connect GitHub

The portal needs read access to the repositories of the organisations and user accounts it shows. This page is for the operator who
connects it: the credential, what each feature needs of GitHub, the sources in `scp.yaml`, webhooks and events, and what the portal
does at a rate limit. [Production setup](production.md) walks through one complete setup.

## A GitHub App or a token

Use a GitHub App (recommended: its own rate limit of up to 12,500 requests an hour per installation) or a personal access token
(5,000 an hour). Both work for every feature. An App gives three things a token cannot:

- It tells the portal which permissions and events it was given, so a missing one is named before anything stays empty.
- Its installation says which repositories the portal reads:
  [the App's selection is the subscription](#the-apps-selection-is-the-subscription).
- It keeps a log of its webhook deliveries, which the portal reads to find what it missed while it was down, and which brings
  events to a portal GitHub cannot reach ([Events without a receiver](#events-without-a-receiver)).

The portal only reads: every permission below is *Read-only*, and it never writes to GitHub.

## What each feature needs

A feature whose permissions are missing stays empty; the events give updates within seconds (without them, or without a webhook, each
feature refreshes on its schedule).

<!-- prerequisites: kept equal to internal/platform/prereq by cmd/scp's TestPrerequisitesDocumented -->
| Feature | Read permissions | Webhook events |
|---|---|---|
| The catalogue: repositories, README and documents, manifests, commits, releases, packages | Contents, Metadata | Push, Release, Repository |
| Languages: each language's share of a repository's bytes | Metadata | Push |
| Pull requests | Pull requests, Checks, Commit statuses | Pull request, Pull request review |
| Issues | Issues | Issues |
<!-- /prerequisites -->

The diff stats of recent commits ([Commits and the work that counts](commits.md)) and the reviews, checks and mergeability of pull
requests ([Pull requests and issues](pulls-and-issues.md)) come from GitHub's GraphQL API with the same credential and no other
permission. GraphQL has its own rate limit, apart from the REST one.

### When something is missing

The portal says so. It reads the App's grants from its installations at every listing and warns where it matters: the page of the
feature (`/pulls`, `/issues`) says the feature is off, the *Admin* page's *GitHub* section (*GitHub prerequisites*) and
`/api/v1/status`'s warnings say which permissions and events are missing on which installation and how to fix it, and the log has a
`prerequisites unmet` line when that changes. With a token, which GitHub does not let the portal ask, the warning comes when GitHub
refuses a feature's reads (403) for most repositories. `GET /api/v1/prerequisites` gives the same; only an administrator sees the
missing permissions, the accounts and the fix. Events are checked only for a source GitHub tells of its changes
([How each source is kept fresh](#how-each-source-is-kept-fresh)).

### After changing an App's permissions

GitHub asks each installation to accept them: an owner of the organisation (Organization settings, GitHub Apps, the App, *Review
request*). Until then the installation keeps its old permissions and the warning stays. Check it with:

```bash
gh api /orgs/<org>/installations --jq '.installations[] | {app_slug, permissions, events}'
```

### Doing without pull requests or issues

An App without the *Pull requests*, *Checks* and *Commit statuses* permissions, or without *Issues*, can switch the feature off
instead of leaving it empty: `features.pulls: false`, `features.issues: false`. GitHub is then never asked for it and its row above
is not checked (no warning); leave its events unticked too. [Pull requests and issues](pulls-and-issues.md) says what a
switched-off feature removes from the portal.

## Create the GitHub App

Create an App in the organisation's settings, or for a user account in your own (Developer settings, GitHub Apps):

1. Repository permissions, all read-only: *Contents*, *Metadata*, *Issues*, *Pull requests*, *Checks* and *Commit statuses*. Nothing
   else. *Issues* lists the open issues; the last three show the open pull requests and whose turn each is; without them the portal
   shows none.
2. Webhook: active, URL `https://<portal>/webhooks/github`, a random secret (for example `openssl rand -hex 32`), and subscribe to the
   events *Push*, *Release*, *Repository*, *Issues*, *Pull request* and *Pull request review*. Leave out *Issue comment*, *Check suite*
   and *Status*: they fire on every comment and every CI update, and the portal does not need them. Installation events
   are sent to Apps without subscribing.
3. Generate a private key (a `.pem` file) and note the App ID.
4. Install the App on each organisation or user account, on all repositories or only the ones to show. An App that may be installed
   only on its own account ("Only on this account") needs one App per account: give each its own source, with the same webhook URL,
   and the same secret or each its own (`app.webhook_secret_file`).

## Use a token instead

A fine-grained token with public repository read access, or a classic token without scopes, in a file. Listed with a token, a user
account shows its public repositories, or all of them, private ones included, when it is the token's own account (the token needs
read access to them). For updates within seconds, add an organisation webhook (for a user account, a webhook on each repository)
(Settings, Webhooks) with content type `application/json`, the same secret and the events *Pushes*, *Releases*, *Repositories*,
*Issues*, *Pull requests* and *Pull request reviews*.

## Sources

`github.sources` is required: one entry per GitHub host and credential.

```yaml
github:
  sources:
    - id: github
      orgs: [acme, acme-labs]
      app: { id: 123456, private_key_file: /run/secrets/scp-app.pem }
    - id: tools
      orgs: [example-person]
      token_file: /run/secrets/github-token
```

- **`id`** is a short id of lower-case letters, digits and dashes (at most 63 characters), unique among the sources. A group names it
  in its `sources` ([Products and groups](groups.md)).
- **`orgs`** lists the organisations and user accounts read with this credential. An account belongs to one source.
- **The credential** is one of `app` (`app.id`, the App ID, and `app.private_key_file`, the App's private key as PEM) or
  `token_file`. With `credential: true` (a token) or `app.credential: true` (an App's key) the secret is in the vault of
  [the personal edition](personal-edition.md); `scp serve` refuses both. A source read with its viewers' own tokens has no
  credential at all ([Enterprise](enterprise.md)).
- **`app.installations`** names the account logins whose installations are used; without it, all of them.
- **`base_url`** is the REST base, ending in `/`. The default is `https://api.github.com/`; GitHub Enterprise Server is
  `https://<host>/api/v3/`. The other addresses of an Enterprise host are in [Enterprise](enterprise.md).

### The App's selection is the subscription

With an App the portal lists the repositories the installation was given, on an organisation and on a user account alike: with *Only
select repositories*, exactly those (the organisation's other public repositories stay out), with *All repositories*, all of them.
There is nothing to configure for it, and no `exclude` is needed. Adding a repository to the installation on GitHub sends the App an
*installation repositories* event (Apps receive it without subscribing), and the portal lists that account again at once: the
repository appears within seconds, in its group or else in the group with `unclaimed: true`. Removing one takes it out after the
confirming listing, 30 seconds later; so does uninstalling or suspending the App on an account. A push from a repository the portal
does not know yet also lists its account at once. The *Admin* page's *GitHub* section says per account whether the source reads the
selected repositories or all of them. Private repositories still need `include_private` on the source: selecting one on GitHub does
not by itself publish it.

### What a source leaves out

- **`include_private`** (default `false`) lists private and internal repositories too. Who then sees them is in
  [Who sees what](visibility.md#private-repositories).
- **`include_archived`** (default `true`) lists archived repositories. They show in the [Archive](archive.md).
- **`exclude`** (default none, at most 64 matchers) keeps repositories out of the catalogue even where the credential reads them:
  matchers as in the groups (`exact`, `prefix`, `glob`, `regexp`, `topic`; [Matchers](groups.md#matchers)). An excluded repository
  is never read and its events are dropped. With an App, select the repositories on the installation instead.

```yaml
github:
  sources:
    - id: github
      orgs: [acme]
      token_file: /run/secrets/github-token
      include_archived: false
      exclude: [{ glob: "client-*" }, { topic: confidential }]
```

### Forks

Forks are always read. Unless the source sets `include_forks: true` (default `false`), a fork is left out of the pages and the API
until the reader asks for it: *Show forks (N)* on the dashboard and the group page, the *Forks* choice in *Settings*, `?forks=show`
in the API. The exception is a fork a group names: its `default_repo`, or an `exact` matcher. Such a fork is an ordinary repository
in every view. Because hidden forks are read like the others, showing them is instant. The dashboard and the group page say how
many are hidden, and `scp config groups` lists them ([Products and groups](groups.md#try-the-groups-before-you-deploy)).

### When a repository leaves

A repository GitHub no longer lists (deleted, transferred, taken out of the App's selection) is removed after two complete listings
in a row miss it; the second runs 30 seconds after the first. One that is listed but no longer admitted (it turned private without
`include_private`, or now matches `exclude`) is removed at once. A renamed or transferred repository keeps its old address as a
redirect.

## Webhooks and events

A webhook tells the portal of a change within seconds. The receiver is `POST /webhooks/github` on the public listener. It is served
when `webhook.secret_file` or an App's `app.webhook_secret_file` is set.

```yaml
webhook:
  secret_file: /run/secrets/webhook-secret
```

- **`webhook.secret_file`** holds the secret you gave GitHub. The portal checks the SHA-256 signature of every delivery before it
  reads the payload.
- **`webhook.previous_secret_file`** holds the old secret, accepted too while you rotate. It needs `webhook.secret_file`.
- **`github.sources[].app.webhook_secret_file`** is an App's own webhook secret, when it is not `webhook.secret_file` (one App per
  account, each with its own secret). A delivery signed with any configured secret is accepted, and a source with its own secret is
  kept fresh by events without `webhook.secret_file`.

A delivery must have the content type `application/json` and may be up to 25 MiB, GitHub's own cap; a proxy in front must let that
through ([Run the portal](running.md)). A delivery GitHub sends twice is acted on once.

### What each event does

| GitHub's event | What the portal reads again |
|---|---|
| *Push* to the default branch | the repository's commits, documents, `scp.yaml`, build files, packages and pull requests |
| *Push* to another branch, a branch deleted | the repository's history |
| *Push* of a tag, a tag deleted, *Release* | the repository's tags, releases and packages |
| *Repository* (created, deleted, renamed, transferred, archived, unarchived, made public or private, edited) | the listing of the account |
| *Installation*, *Installation repositories* | the App's installations and the listing of the account |
| *Pull request*, *Pull request review* | the repository's open pull requests |
| *Issues* | the repository's open issues (a comment waits for the next read) |
| *Ping*, anything else | nothing; it is answered 202 |

An event of a repository the portal does not know yet (a new one, or one newly given to the App) lists its account at once (at most
once every 15 seconds, and once more when those 15 seconds end).

### What happens to a delivery

GitHub sends a delivery once and does not send it again. The portal writes every event to its store before it answers GitHub (an
event it cannot keep within 5 seconds is answered 503, inside GitHub's 10, so GitHub's delivery log shows it failed), passes it on,
and after a restart passes on what was still parked (an update restarts the portal).

With an App it also reads the App's webhook delivery log every two minutes (a read, with the App's own token; no permission needed)
and acts on every delivery from the last days that it did not answer with a success: one that arrived while the portal was down, full
or restarting is found within minutes of its return. The log is read in pages of 100, back to the last complete read, up to 10,000
deliveries (about GitHub's three days of a busy organisation); if it is longer, the newest are passed on, the oldest are left to the
polls below, and the status and the log say so.

`/api/v1/status` lists under `webhook.catchUps` each App's log with when it was last read and why not, and the failed deliveries it
found since the start by the answer they got (`failed`: `401` a wrong secret, `502` the portal restarting, `0` no answer in time),
and warns when one has not been read for 10 minutes. `webhook.answers` says how long the portal took to answer GitHub (`count`,
`slowestSeconds`, `slow` over 5 seconds, `late` over GitHub's 10, which GitHub shows failed although the portal took them; a warning
when any was late). The rest of the status is in [Monitor and troubleshoot](monitoring.md).

A webhook on an organisation or a repository has no such log: there a delivery sent while the portal is down is lost, and the polls
below are the net.

### Events without a receiver

`webhook.catch_up: true` (default `false`) makes the delivery log the way events arrive: the portal reads each GitHub App's log
every two minutes and acts on what it did not answer with a success. It is for a portal GitHub cannot reach (a computer at home,
behind a firewall), and it needs no secret. It needs a source with `app`. The App still has to subscribe to the events and have a
webhook URL (it need not be reachable). Events then arrive up to two minutes late. With a receiver the log is read anyway, as the
net for what the portal missed.

### How each source is kept fresh

Each source is in one of two modes. It is kept fresh by *events* when GitHub tells the portal of its changes: the portal has a
receiver for it (`webhook.secret_file`, or the App's own secret), or it is an App and `webhook.catch_up` is on. Otherwise it is
*polled*. The *Admin* page's *GitHub* section (*Sources*, column *Kept fresh*) and `/api/v1/status` (`sources[].mode`,
`sources[].cadenceSeconds`) list each source's mode and how often each subject is refreshed.

Every subject is also read on a schedule. Under events the schedule is the safety net; for a polled source it is how changes arrive.

| Subject | Read again at least every |
|---|---|
| The listing of every account | `catalog.reconcile_interval` (default `5m`, from `1m` to `24h`) |
| Pull requests | 15 minutes |
| Issues | 15 minutes |
| README and documents | 1 hour |
| Commits | 2 hours |
| Build files (dependencies and modules) | 6 hours |
| Packages | 6 hours |
| Releases | 6 hours; 30 minutes for a polled source, and for a token source behind a receiver (it has no delivery log) |
| `scp.yaml` in a repository | 24 hours |

The listing does more than find repositories. It notices a push (a repository's `pushed_at` changed) and reads that repository as
a *Push* event would, and it asks for a read of the pull requests and issues when a repository's count of open issues and pull
requests moved. So without a webhook, and without `webhook.catch_up`, the portal still refreshes: it lists every account every five
minutes and notices pushes from that listing. The unchanged reads are conditional requests, and GitHub does not count a 304 against
the rate limit.

### Rotate the webhook secret

Set the new secret in `webhook.secret_file` and the old one in `webhook.previous_secret_file`, restart, change the secret on GitHub,
then remove the previous one.

## At a rate limit

`sync.concurrency` (default `4`, from 1 to 64) is how many GitHub jobs run at once.

**The rate limit is shared out.** Every GitHub job runs under a floor, a share of its credential's hourly limit it leaves untouched:
40% for a repository read for the first time, 15% for a scheduled refresh, 2% for a push or a webhook. A job does not start below its
floor, and a running job that reaches it stops before its next request and runs again when the limit resets; what it read so far
is kept by the conditional cache, so the second run costs little. A cold start therefore spreads over several hours instead of
emptying the limit, and changes keep arriving while it does. Each stop is counted as `scp_sync_jobs_total{result="floor"}`.

**When the limit runs out or GitHub fails,** the portal keeps serving the last good data, marks the affected items *Delayed* or
*Update failing*, and retries with backoff. A source GitHub rate-limits is paused until the time GitHub names, then carries on.
`/readyz` stays 200. The *Admin* page's *GitHub* section shows each source's *Rate limit left*; with a token that runs low, consider
a GitHub App.
