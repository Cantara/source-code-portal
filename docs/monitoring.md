---
title: "Monitor and troubleshoot"
description: "The probes, the Prometheus metrics, the status with its warnings, the log and where to look when the portal does not do what you expect."
group: Set up
order: 16
---

# Monitor and troubleshoot

This page is for the operator who watches a running portal. It covers the endpoints of the admin listener, the metrics and the alerts
worth having, the status and its warnings, the log, profiling, and a table of symptoms with where to look.

## The admin endpoints

The admin listener (`server.admin_addr`, `:9091`) asks for no sign-in: keep it inside your own network
([Run the portal](running.md#the-two-listeners)).

| Endpoint (admin) | Answers |
|---|---|
| `/livez` | 200 while the process and its sync loop run; restart on failure |
| `/readyz` | 200 once a catalogue is loaded, 503 before and during shutdown |
| `/metrics` | Prometheus exposition |
| `/api/v1/status` | JSON for people: readiness, snapshot version and age, queue, per-source freshness and rate limit left, webhook deliveries, the cluster role, warnings |
| `/debug/pprof/` | Go profiles, when `ops.pprof` is true |

## Liveness and readiness

`/livez` calls nothing outside the process. It answers 200 (`ok`) while the loop that starts the GitHub jobs has shown life within
the last three minutes, and 503 (`not ready`) otherwise: restart the process then.

`/readyz` answers 200 once a catalogue is loaded (from the store at a start, or after every source's first complete listing on an
empty store) and the web UI server, when `web.dir` is set, has answered. It answers 503 before that and during shutdown. In the
enterprise mode it does not wait for a catalogue, which is there only once a person has linked a token
([Enterprise](enterprise.md)).

`/readyz` stays 200 when GitHub fails or the rate limit runs out: the portal keeps serving the last good data and marks what is
late ([Connect GitHub](github.md#at-a-rate-limit)). Use it as the startup and readiness probe and `/livez` as the liveness probe
([Run the portal](running.md#kubernetes)).

## Status

`GET /api/v1/status` on the admin listener is the portal's own account of itself, as indented JSON:

| Field | Says |
|---|---|
| `mode` | What the process runs as: `shared` (`scp serve`), `personal` or `enterprise` |
| `ready`, `alive` | What `/readyz` and `/livez` answer |
| `snapshot` | The served data: `version`, `builtAt`, `ageSeconds`, `catalogued`, `repos`, and of those `parked` (no one sees them) and `signedIn` (only viewers who see private repositories see them) |
| `queue` | GitHub jobs `waiting` and `running` |
| `sources[]` | Per source: `id`, `repos`, the listing's `freshness` (`fresh`, `stale`, `error`, `unknown`) and `checkedAt`, `rateRemaining` (the fraction of the rate limit left), `mode` (`events` or `poll`), `cadenceSeconds` per kind of data, and for a GitHub App its `accounts` with what each was given (`selected` or `all`) |
| `webhook` | `enabled`, `receiver`, `catchUp`, `deliveries` by result, `lastDelivery`, and the `answers` and `catchUps` that [Connect GitHub](github.md#what-happens-to-a-delivery) explains |
| `cluster` | The cluster role: `enabled`, `connected`, `leader` |
| `search` | The search index: `segments`, `terms`, `bytes`, and `buildMs` of its last build |
| `config` | Whether the portal started from a `file`, and how many `changes` of administrators are kept only in the store |
| `warnings` | What needs action, in words |

```bash
curl -s localhost:9091/api/v1/status | jq .warnings
```

An administrator reads the same in the browser: the *Admin* page's *Overview* leads with the warnings
([The admin page](admin.md#overview)). It is served to administrators alone at `/api/v1/admin/status` on the public listener.

## Warnings

An empty `warnings` list means nothing needs action. Each warning is one sentence that names its subject:

| Warning starts with | Means | Look at |
|---|---|---|
| `source <id>: listing is ...` | The source's listing of repositories is not fresh (`stale`, `error`, or `unknown` before the first one) | The log for `401` and `403`; [Connect GitHub](github.md) |
| `source <id>: N% of the GitHub rate limit left` | Less than 10% of the credential's hourly limit is left | [Connect GitHub](github.md#at-a-rate-limit) |
| `webhook: not configured` | Nothing tells the portal of changes, so pushes show after the next scheduled listing | [Connect GitHub](github.md#webhooks-and-events) |
| `webhook: source <id>: the delivery log ...` | An App's delivery log is not being read, was last read more than 10 minutes ago, or was longer than one read | [Connect GitHub](github.md#what-happens-to-a-delivery) |
| `webhook: N deliveries were answered after GitHub's 10 seconds` | GitHub shows those deliveries failed; the catch-up passes them on again | [Connect GitHub](github.md#what-happens-to-a-delivery) |
| A feature's name and a source, such as `Pull requests (github): ...` | A prerequisite on GitHub is unmet: the sentence says what is missing and how to fix it | [Connect GitHub](github.md#when-something-is-missing) |
| `configuration: N changes are kept only in the store` | Administrators changed who sees what, announcements or layouts, and `scp.yaml` does not hold the changes yet | [The admin page](admin.md#download-scpyaml) |
| `layout <page>: ...`, `announcements: ...` or `visibility: ...` | What administrators saved in the store can no longer be read: the layout or the announcements of `scp.yaml` (else the built-in ones) are served, and for who sees what the configuration's choices apply, until it is saved again | [The admin page](admin.md) |

The prerequisites are also written to the log when they change: a line `prerequisites unmet` per feature and source with the
missing `permissions` and `events` and the `fix`, and `prerequisites hold` when all are met again.

At the start, `serve` and `scp config check` print the warnings of the configuration itself on standard error
([Configuration reference](configuration.md#check-the-file)).

## Metrics

`/metrics` is the Prometheus exposition. Besides the portal's own metrics it holds the Go runtime's and the process's (`go_*`,
`process_*`).

| Metric | Labels | Meaning |
|---|---|---|
| `scp_http_requests_total` | `listener`, `pattern`, `method`, `code` | requests served |
| `scp_http_request_duration_seconds` | `listener`, `pattern` | time to serve a request |
| `scp_private_view_requests_total` | `pattern`, `code` | requests answered from the private view, one per audit line ([The log](#the-log)) |
| `scp_webhook_deliveries_total` | `event`, `result` | webhook deliveries: `accepted`, `ignored`, `duplicate`, `ping`, `invalid_signature`, `malformed`, `too_large`, `busy`, `unavailable` (the event could not be kept; 503), `caught_up` (found in the App's delivery log, not received), `truncated` (an App's delivery log was longer than one read), `unsupported_media_type` |
| `scp_sync_jobs_total` | `kind`, `result` | finished GitHub jobs: `ok`, `not_modified`, `error`, `rate_limited`, `floor` (stopped at its share of the rate limit, runs again at the reset) |
| `scp_sync_job_duration_seconds` | `kind` | time a job ran |
| `scp_sync_queue_depth`, `scp_sync_running` | | jobs due and waiting, jobs running |
| `scp_github_requests_total` | `source`, `code` | GitHub responses by status |
| `scp_github_rate_remaining_ratio` | `source` | smallest fraction of the rate limit left |
| `scp_snapshot_age_seconds` | | time since the served data last changed |
| `scp_items` | `kind`, `freshness` | repositories by data kind and freshness (the kinds the jobs read; what is derived from them is not counted again) |
| `scp_build_info` | `version`, `commit`, `goversion` | the running build |
| `scp_cluster_leader` | | 1 on the instance that leads the cluster, 0 on the others (only with `cluster.addresses`) |
| `scp_assistant_requests_total` | `outcome` | assistant questions: `answered`, `refused` (access, validation, busy), `budget`, `aborted` (the viewer left) or the provider's error (`auth`, `rate_limited`, `overloaded`, `bad_request`, `tools_unsupported`, `network`, `provider`) |
| `scp_assistant_tokens_total` | `kind` | language model tokens the assistant used, `input` and `output` |
| `scp_search_requests_total` | `op` | searches (`search`) and search-box suggestions (`suggest`) answered |
| `scp_search_duration_seconds` | `op` | time a search took |
| `scp_event_streams` | | open `/api/v1/events` streams (at most 1,000 per instance; beyond that browsers poll) |

The `pattern` label is the route's pattern, such as `GET /repos/{owner}/{name}`, never an address with a repository's name in it; a
request that matches no route is `unmatched`.

## Alerts worth having

Useful alerts: `scp_github_rate_remaining_ratio < 0.1` for 15 minutes; `scp_items{freshness="error"}` above zero for an hour;
an increase of `scp_webhook_deliveries_total{result="invalid_signature"}` (a wrong secret or a sender that is not GitHub);
with several instances, `sum(scp_cluster_leader) != 1` for 5 minutes. On the instances that do not lead the queue metrics are 0.

## The log

Logs are JSON lines on stderr (`log.format: text` for people): one line per request with method, route, status and duration, startup
steps, and job failures. Secrets are never logged. `log.level` (or `--log-level`) sets how much is written: `debug`, `info`, `warn` or
`error`.

- **Requests.** Each request leaves a line `request` with `listener`, `pattern`, `method`, `status`, `bytes`, `duration_ms`,
  `request_id` and `client_ip`. Every answer carries its id in the `X-Request-Id` header (the portal keeps the one a well-formed
  request brings), so an answer someone shows you finds its line.
- **Audit.** Every request from a viewer who sees private repositories leaves a log line with the message `audit`: `user`, `via`
  (`proxy`, `oidc`, `token`), `method`, `pattern`, `path`, `status` and `request_id`, never the answer. Static assets and the web UI
  server's own calls are left out. Ship these lines where your access records go.
- **The web UI server.** Its output, and its restarts, carry `component=web`.
- **The store.** `store: copied before the migration` and `store unusable; moved aside, starting empty` tell what an upgrade did to
  the store ([Upgrade, roll back and back up](upgrading.md#the-store)).
- **The assistant.** A provider's error is a line `assistant provider` with the provider's `code`, `status` and `message`.

## Profiling

With `ops.pprof: true` the admin listener serves Go's profiles under `/debug/pprof/` (the index, `profile`, `trace`, `symbol` and
`cmdline`). It is off by default; turn it on while you look for a slow or growing process, then off again.

## Troubleshooting

| Symptom | Look at |
|---|---|
| `config check` exits 2 | every problem is listed with its key; unknown keys and `SCP_*` variables are errors ([Configuration reference](configuration.md)) |
| The portal exits at the start with `store ... cannot be opened by the ... mode` | the store at `store.path` belongs to another way of running; give this one a store of its own ([Upgrade, roll back and back up](upgrading.md#the-store)) |
| `/readyz` stays 503 | `/api/v1/status` sources and warnings; the log for `401`/`403` (credential, App not installed, missing permission); the log's `component=web` lines when the web UI server does not come up |
| The pages answer 503, the API still works | `web.dir` is not set, or the web UI server is not up: the log's `component=web` lines ([Run the portal](running.md#the-web-ui-bundle)) |
| `/pulls` or `/issues` says the feature is off, or stays empty | the *Admin* page's *GitHub* section names the missing permissions and events; grant them in the App's *Permissions & events* and accept them on the installation, or switch the feature off with `features.pulls` or `features.issues` ([Pull requests and issues](pulls-and-issues.md)) |
| A repository is missing | with an App it must be selected on the installation (the *Admin* page's *GitHub* section says per account whether the App has the selected repositories or all); it must be public (or the source has `include_private`), not matched by the source's `exclude`, and in a configured account; a private repository disappears at the next listing, a deleted one after two (the second runs 30 seconds after the first misses it); a fork is hidden unless `include_forks` is set or a group names it (the dashboard says how many are hidden; `scp config groups` lists them) |
| Pushes, issues or pull requests show only after minutes | the webhook: GitHub's delivery log for the App, organisation or repository (a delivery shown as failed is read from that log within minutes: `scp_webhook_deliveries_total{result="caught_up"}`), `scp_webhook_deliveries_total` by result; the App must subscribe to *Issues*, *Pull request* and *Pull request review* (the *GitHub prerequisites* card) |
| The assistant answers with an error | *Test the provider* in the *Admin* page's *Assistant* section; `scp_assistant_requests_total` by outcome; the log's `assistant provider` lines carry the provider's message |
| Pages show *Delayed* | `scp_github_rate_remaining_ratio`; with a token, consider a GitHub App |
| After an upgrade the pages say the portal is loading | the log's `store unusable; moved aside, starting empty`: the store was of an earlier generation or could not be used ([Upgrade, roll back and back up](upgrading.md#when-the-portal-moves-a-store-aside)) |
