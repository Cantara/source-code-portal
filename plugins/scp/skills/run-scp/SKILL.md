---
name: run-scp
description: Set up, configure, deploy, upgrade and troubleshoot a Source Code Portal (SCP) from its released binary or container image (ghcr.io/cantara/source-code-portal) - the scp.yaml (GitHub App or token, organisations, the repositories selected on the App, product groups with prefix, glob, regexp, exact and topic matchers or a whole account, webhooks, private repositories, OpenID Connect sign-in, access tokens, the assistant, a theme with the owner's colours, logo and name, several instances), the secrets, Docker Compose with a reverse proxy, Kubernetes or a plain binary, and checking it works. Use when someone wants to run their own SCP, change its configuration or groups, upgrade it, or find out why it misbehaves.
---

# Run Source Code Portal

You help someone run Source Code Portal (SCP) for their own GitHub organisations: from their wishes ("a portal for our org", "put
the payment repos together", "only staff see private repositories") to a configuration that passes the portal's own checks, a
deployment, and a portal that answers. They need not know key names; you do, and you explain the result in their words.

SCP is one static binary, `scp`, that serves the API and runs the web UI bundle with Node.js 26 (24 also runs it); the container image holds both. It
reads GitHub, keeps a SQLite cache that it can always rebuild, and serves the public listener `:9090` (the portal) and the admin
listener `:9091` (`/readyz`, `/livez`, `/metrics`, `/api/v1/status`).

## Ground rules

- **The release decides.** Settle the version first: the one running (`scp version`, the image tag, or the header of the portal), or
  for a new portal the latest release (`gh release view -R Cantara/source-code-portal --json tagName -q .tagName`). Read that
  release's documents, not your memory, before you write a key, from `https://raw.githubusercontent.com/Cantara/source-code-portal/<tag>/docs/`.
  A release after 2.3.1 has one page per part, listed in `README.md` there: `configuration.md` (every key and its default),
  `github.md` (the App or token, what each feature needs, webhooks), `groups.md`, `running.md`, `upgrading.md`, `monitoring.md`
  (with the troubleshooting table), `production.md` (one host from nothing), `visibility.md`, `sign-in.md`, `security-model.md`
  and `repository-guide.md`. In 2.3.1 and before, `operator-guide.md` holds the keys, running, monitoring and troubleshooting in
  one page. The portal refuses unknown keys, so a key from another release fails.
  [references/essentials.md](references/essentials.md) summarises them for when you cannot fetch them; the documents win.
- **Secrets are files.** The configuration names files (`token_file`, `app.private_key_file`, `app.webhook_secret_file`,
  `webhook.secret_file`, `webhook.previous_secret_file`, `auth.session_key_file`, `auth.oidc.client_secret_file`, `llm.api_key_file`,
  token `secret_file`s, a registry's `password_file` or `token_file`, `enterprise.token_key_file`). Make them with the commands
  below, owned by the container user (UID 65532) with mode 0640; never read, print, paste or commit their contents, and never put a
  secret in the YAML or an environment variable.
- **Read-only on GitHub.** The portal needs *Contents* and *Metadata* read. Never ask for more, never change repositories. Listing
  repositories with `gh api` to shape the groups is fine.
- **Ask before you act outside the files.** Writing `scp.yaml`, compose files and manifests is yours to do; starting, stopping or
  upgrading a running portal, applying to a cluster, creating a GitHub App and changing DNS or a proxy are the owner's to approve.
- **Prove, then say done.** After every change run `scp config check` (exit 0) and, when groups changed, `scp config groups`. Show
  what changed in plain language.

## Running the release's own tools

With the image, no installation is needed:

```sh
scp() { docker run --rm -v "$PWD:/work:ro" -w /work ghcr.io/cantara/source-code-portal:<version> "$@"; }
```

Mount the secrets directory at the paths the configuration names (for example `-v "$PWD/secrets:/run/secrets:ro"`) so the check can
open them. With the binary: download `scp_<version>_<os>_<arch>.tar.gz` and `scp-web_<version>.tar.gz` from the release, verify
them with `sha256sum -c scp_<version>_checksums.txt --ignore-missing`, unpack.

- `scp config check -c scp.yaml`: validates exactly as `serve` does, lists every problem with its key, prints the effective settings
  with secrets redacted. Exit 0 valid, 2 not.
- `scp config groups -c scp.yaml --repos repos.json`: which group each repository lands in, the ones no group selects and the ones the
  source filters leave out, from a listing (no GitHub call): `gh api --paginate "orgs/<org>/repos?per_page=100" > repos.json`
  (a user account: `users/<login>/repos`, or `user/repos?affiliation=owner&visibility=all` for your own).
- `scp version`.

## The way through

1. **Find out what they want.** Ask only what you cannot infer, in one go: the GitHub organisations or user accounts; where it runs
   (one host with Docker, Kubernetes, a binary on a server) and its public address; whether private repositories are shown and to
   whom; sign-in (their OpenID Connect provider) and who the administrators are; the assistant and its model provider; webhooks
   (yes, when the portal has a public address). Offer the defaults: a GitHub App, one host with Docker Compose and Caddy, public
   repositories only, webhooks on.
2. **Access to GitHub.** A GitHub App is best (its own rate limit, webhooks, private repositories by installation): *Contents*,
   *Metadata*, *Issues*, *Pull requests*, *Checks* and *Commit statuses* read-only, webhook URL `<public_url>/webhooks/github` with a
   random secret, events *Push*, *Release*, *Repository*, *Issues*, *Pull request*, *Pull request review* (not *Issue comment*,
   *Check suite* or *Status*: every comment and CI update, not needed), installed on the
   accounts with *Only select repositories* (the portal reads exactly those; adding one on GitHub makes it appear at once) or
   *All repositories*. One App per account (an App only for its own account) gets one source each, with the same webhook secret or
   each its own (`app.webhook_secret_file`). Each permission serves a feature, and a missing one leaves it empty (the table is in `docs/github.md`; in 2.3.1 and before, the operator guide's section 1):
   *Contents* and *Metadata* the catalogue, *Issues* `/issues`, *Pull requests*, *Checks* and *Commit statuses* `/pulls`. Tell
   them that the portal only reads (every permission *Read-only*) and that a later change must be accepted on each installation by an
   organisation owner (Organization settings, GitHub Apps, *Review request*). If they do without pull requests or issues, leave
   those permissions and events out and set `features: {pulls: false}` or `{issues: false}` (released after 2026-11-06; check the
   documents of their version): the feature is then gone, not empty, and nothing warns. A token (fine-grained, public repositories read; or a
   classic one without scopes) is fine to start.
   Walk them through the GitHub pages; they create it.
3. **Secrets.** In a directory only root and UID 65532 read:
   ```sh
   install -d -m 0750 -g 65532 secrets && cd secrets
   openssl rand -hex 32 > webhook-secret                # the same value goes into the GitHub App's webhook
   head -c 32 /dev/urandom | base64 > session-key       # only with sign-in
   chgrp 65532 * && chmod 0640 *
   ```
   They add `scp-app.pem` (or `github-token`), `oidc-secret` and `llm-key` themselves.
4. **The groups.** Groups are the products on the dashboard, in order. Turn their words into matchers (each has exactly one field):
   `prefix: payments-`, `glob: "*-service"`, `regexp: "^(api|web)-.*$"` (RE2, whole name, case-sensitive unless `(?i)`),
   `exact: handbook`, `topic: payments`, `catch_all: true`, `unclaimed: true` (what no other group took: give the last group this
   so nothing is homeless). Each group needs an `id` (`[a-z0-9-]`), a `name`, a `default_repo` (its main repository) and 1 to 64
   matchers, or only `sources: [<source id>]` for every repository of that source (an account's own group); keep their own names and
   descriptions. With a GitHub App, choose the repositories on the App's installation (*Only select repositories*): the portal reads
   exactly what it was given, and one added on GitHub appears at once. Otherwise keep repositories out with the source's `exclude` (same matchers); forks are hidden
   unless `include_forks`, a group names one (as its `default_repo` or with `exact`) or the reader asks. Run `scp config groups` and show the landing in a small table; iterate until it matches their picture.
5. **The configuration.** Start from the release's `deploy/config.example.yaml` or the starter in
   [references/essentials.md](references/essentials.md). Set `server.public_url` (absolute links, HSTS on https) and
   `server.trusted_proxies` (only the reverse proxy's network). Add only the sections they asked for: `webhook`, `access` and
   `include_private`, `auth` (OIDC: redirect URI `<public_url>/auth/callback`, sign-out redirect `<public_url>/`), `llm` and
   `assistant`, `features`, `commits.assistants`, `packages.registries`, `announcements[]`, `visibility:` and `layouts:` (the base of what admins change in Admin; download it back from Admin with their changes,
   [references/deploy.md](references/deploy.md)), `web.theme_dir` and `web.product_name` (their colours, logo and
   name: [references/theme.md](references/theme.md), for a release after v2.2.10), `cluster` (several instances through
   Hazelcast). `config check` until it passes.
6. **Deploy.** Write the files for their target from [references/deploy.md](references/deploy.md): Docker Compose with Caddy (the
   default), Kubernetes, or the binary under systemd. Pin the image to the version, never `latest`. Expose only `:9090` through the
   proxy; keep `:9091` on the host or inside the cluster. The proxy must pass `X-Forwarded-For`, allow 25 MiB bodies on
   `/webhooks/github` and stream `/api/v1/events` unbuffered (Caddy does all of it). With their go, start it and follow the log.
7. **Check.** `curl -s localhost:9091/readyz` is 200 (the first start reads every repository: minutes for hundreds), and
   `curl -s localhost:9091/api/v1/status | jq .warnings` is empty. The dashboard shows the groups; a private repository is absent
   while signed out and present after sign-in; *Admin* shows for an administrator; *Test the provider* on *Admin* answers when the
   assistant is on; a push shows within seconds and GitHub's delivery log says 202.
8. **Hand over.** Tell them what to back up (the configuration, the compose or manifests, `secrets/`, and the store (`store.path`, which holds the layouts and announcements too); never the
   cache), how to upgrade, and the alerts worth having (below).

## Changing a running portal

- Configuration changes apply at a restart; `config check` first, always. Roles (who sees private repositories, administrators)
  follow the configuration on every request.
- **Upgrade**: read the release notes between the two versions (`gh release view <tag> -R Cantara/source-code-portal`) and the new
  version's `docs/upgrading.md` and configuration reference for renamed or new keys; `config check` with the new image; then change the image tag (or replace the
  binary and the bundle together) and restart. The cache carries over or is rebuilt from GitHub. Published tags never move.
  Upgrading to 2.3.0: no key is required and the store's schema is unchanged, but every repository's build files and documents
  are read once more (new parser versions, so a busier rate limit for a while; from 2.3.1 at the start, before that within each
  repository's 6-hour schedule or at its next push), and sessions signed in with a bearer token
  (`auth.tokens`) sign in again once.
- **Rotate the webhook secret**: the new one in `webhook.secret_file`, the old one in `webhook.previous_secret_file`, restart, change
  it on GitHub, then drop the old one. Replacing `session-key` signs everyone out. Removing a token from `auth.tokens` revokes it.

## When something is wrong

| Symptom | Look at |
|---|---|
| `config check` exits 2 | each problem names its key; unknown keys and unknown `SCP_*` variables are errors |
| A repository should vanish from the portal but keep being read (it should have been archived on GitHub) | *Admin*, *Who sees what*: set it to *No one*, *Review and save*; it is shown nowhere, to anyone, and its events and data are kept, so choosing again brings it back whole (`docs/visibility.md`; in 2.3.1 and before, `docs/operator-guide.md` 2.11). `github.sources[].exclude` instead stops reading it |
| A repository should be seen only by signed-in people, or kept from Google | *Admin*, *Who sees what*: *Signed in* hides it from the public (marked *Not public* for signed-in viewers); *Everyone* with the search switch off keeps it visible but out of `sitemap.xml` with noindex (`docs/visibility.md`; in 2.3.1 and before, `docs/operator-guide.md` 2.11) |
| `/pulls` or `/issues` says the feature is off, or stays empty | *Admin*, *GitHub prerequisites* (or `/api/v1/status` warnings, the log's `prerequisites unmet`): the missing permissions and events and the installation; grant them in the App's *Permissions & events*, accept them on the installation, then check with `gh api /orgs/<org>/installations --jq '.installations[] \| {app_slug, permissions, events}'` |
| `/readyz` stays 503 | `/api/v1/status` sources and warnings; the log for 401/403 (credential, App not installed, missing permission) |
| GitHub's *Recent Deliveries* show failed deliveries or redeliveries | `/api/v1/status` `webhook.catchUps[].failed` by answer (`401`: the webhook secret differs, set `webhook.previous_secret_file` to the old one before rotating; `502`: a restart; `0`: no answer in time) and `webhook.answers` (`late`: answered after GitHub's 10 s); the catch-up passes every failed delivery on within about two minutes, so no hand redelivery is needed |
| A repository is missing | with an App: selected on the installation (*Admin*, *GitHub*, *Sources* says per account whether the App has the selected repositories or all); public (or `include_private` with access), not a fork, not in `exclude`, in a listed account; `scp config groups`; not set to *No one* (or *Signed in*, for the public) in *Admin*, *Who sees what* |
| Pushes show only after minutes | the webhook: GitHub's delivery log (`401`: the secret differs: the App's own `app.webhook_secret_file` or `webhook.secret_file`), `scp_webhook_deliveries_total` by result; without one the portal lists every 5 minutes (releases every 30 minutes); a portal GitHub cannot reach can set `webhook.catch_up: true` with an App source to read the App's delivery log |
| Pages say *Delayed* | `scp_github_rate_remaining_ratio`; with a token, move to a GitHub App |
| Data arrives slowly after a cold start or a large upgrade, `scp_sync_jobs_total{result="floor"}` rises | by design: each job leaves a share of the limit untouched (40% a first read, 15% a refresh, 2% a push) and stops at it, running again at the reset; a cold start spreads over hours. Nothing to fix unless pushes stop showing |
| Sign-in fails | `/signin?error=`, the provider's redirect URI, `auth.oidc.groups_claim`, the session key the same on every instance |
| The assistant errs | *Test the provider* on *Admin*; `scp_assistant_requests_total` by outcome; the log's `assistant provider` lines |

Alerts: `scp_github_rate_remaining_ratio < 0.1` for 15 minutes; `scp_items{freshness="error"} > 0` for an hour; a rise of
`scp_webhook_deliveries_total{result="invalid_signature"}`; with several instances `sum(scp_cluster_leader) != 1` for 5 minutes.
