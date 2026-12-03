---
title: "Production setup"
description: "The steps from nothing to a public portal on one host: Docker, Caddy, a GitHub App, sign-in for private repositories and the assistant."
group: Set up
order: 10
---

# Production setup

The steps from nothing to a public portal at `https://scp.example.org` for a GitHub organisation (here `example`): one host with
Docker, a reverse proxy that holds the TLS certificate, a GitHub App, single sign-on for the people who see private repositories and
the admin page, and the assistant. Each step does the thing and links to the page that explains it; the
[Configuration reference](configuration.md) lists every key. Kubernetes and several instances are in [Run the portal](running.md).

## What you need

A Linux host with Docker and ports 80 and 443 open, the DNS name of the portal (here `scp.example.org`) pointing at it, owner rights
on the GitHub organisation, an administrator at the organisation's OpenID Connect provider, and an API key of a language model
provider for the assistant.

## Secrets

Make a directory on the host that only root and the container user (UID 65532) read, and keep everything secret in it. As root:

```bash
install -d -m 0750 -g 65532 /srv/scp/secrets && cd /srv/scp/secrets
openssl rand -hex 32 > webhook-secret                 # shared with GitHub (the next step)
head -c 32 /dev/urandom | base64 > session-key        # seals the sign-in cookies
chgrp 65532 * && chmod 0640 *
```

The later steps add `scp-app.pem` (GitHub App key), `oidc-secret` (sign-in client secret), `llm-key` (assistant) and any access tokens
(`openssl rand -hex 32`, one file each). None of these go into git or the configuration file: the configuration names the files,
and the portal reads every secret from its file.

## GitHub App

In GitHub, the organisation's *Settings*, *Developer settings*, *GitHub Apps*, *New GitHub App*:

- Name: `Example Source Code Portal`; homepage `https://scp.example.org`.
- Webhook: active, URL `https://scp.example.org/webhooks/github`, secret: the contents of `webhook-secret`.
- Repository permissions, all read-only: *Contents*, *Metadata*, *Issues*, *Pull requests*, *Checks*, *Commit statuses*. Nothing else.
- Subscribe to events: *Push*, *Release*, *Repository*, *Issues*, *Pull request*, *Pull request review*. Not *Issue comment*, *Check
  suite* or *Status*: they fire on every comment and CI update, and the portal does not need them.
- Where can it be installed: *Only on this account*.

Each permission serves a feature: *Contents* and *Metadata* the catalogue, *Issues* the open issues, *Pull requests*, *Checks* and
*Commit statuses* the open pull requests and whose turn each is. Without one, that feature stays empty, and the portal says so on its
page and on the *Admin* page ([Connect GitHub](github.md#what-each-feature-needs)). A portal that should do without pull requests or
issues leaves their permissions and events out and switches the feature off in `scp.yaml`: `features: {pulls: false}` or
`{issues: false}`; then nothing warns. Changing them later needs the installation to accept them
([Connect GitHub](github.md#after-changing-an-apps-permissions)).

Create it, note the *App ID*, generate a private key and store it as `/srv/scp/secrets/scp-app.pem` (group 65532, mode 0640). Then
*Install App* on the organisation, *All repositories* (or the ones the portal shows: the
[selection is what the portal reads](github.md#the-apps-selection-is-the-subscription)).

## Sign-in

Register the portal at the organisation's OpenID Connect provider (Google Workspace, Entra ID, Keycloak, ...) as a web application:

- Redirect URI: `https://scp.example.org/auth/callback`; sign-out redirect: `https://scp.example.org/`.
- Scopes `openid email profile`, and a `groups` claim when the provider has groups (the claim's name is `auth.oidc.groups_claim`).

Store the client secret as `/srv/scp/secrets/oidc-secret`. Decide who sees private repositories (`access.private_groups`) and who is
an administrator (`auth.admin_emails` or `auth.admin_groups`). Without groups from the provider, `private_groups: ["*"]` admits
everyone who signs in. [Sign-in and administrators](sign-in.md) explains the keys, and
[Who sees what](visibility.md#private-repositories) the private repositories.

## The configuration

`/srv/scp/scp.yaml` (not secret: it names files, never their contents):

```yaml
server:
  public_url: https://scp.example.org
  trusted_proxies: [172.30.0.0/24]          # the compose network of the Run step: the reverse proxy
log:
  level: info
store:
  path: /data/scp.db
github:
  sources:
    - id: github
      orgs: [example]
      app: { id: 123456, private_key_file: /run/secrets/scp-app.pem }   # the App ID of the GitHub App step
      include_private: true                  # only for viewers in access.private_groups
access:
  private_groups: [developers]               # a group of the provider, or ["*"]
  proxy_identity: false                      # viewers sign in; the proxy only tells the client's address
auth:
  session_key_file: /run/secrets/session-key
  admin_emails: [admin@example.org]          # the administrators' verified addresses
  oidc:
    issuer: https://accounts.google.com      # the provider of the Sign-in step
    client_id: <client id>
    client_secret_file: /run/secrets/oidc-secret
    scopes: [openid, email, profile]
    require_verified_email: true             # where the provider sends email_verified; else use auth.admin_groups
llm:
  provider: anthropic
  api_key_file: /run/secrets/llm-key
assistant:
  access: signed-in
webhook:
  secret_file: /run/secrets/webhook-secret
catalog:
  groups:
    - { id: identity, name: Identity, description: Sign-in and access management, default_repo: identity-service,
        match: [{ prefix: identity- }] }
    - { id: other, name: Other, default_repo: handbook, match: [{ unclaimed: true }] }
```

Two keys are there because this portal serves private repositories to people who sign in. `access.proxy_identity: false` stops the
portal from believing a user and groups named in the request's headers, which Caddy passes on from the client; without it
`config check` warns. `auth.oidc.require_verified_email: true` keeps an address the provider has not verified from matching
`auth.admin_emails`; a provider that never sends `email_verified` (Entra ID) needs `auth.admin_groups` instead. Both are explained
in [Sign-in and administrators](sign-in.md). The assistant's keys are in [The assistant](assistant.md).

Shape the groups before going live: list the organisation's repositories and see where each lands
([Products and groups](groups.md#try-the-groups-before-you-deploy)):

```bash
gh api --paginate "orgs/example/repos?per_page=100" > /srv/scp/repos.json
portal() { docker run --rm -v /srv/scp:/srv/scp:ro -v /srv/scp/secrets:/run/secrets:ro ghcr.io/cantara/source-code-portal:2.3.1 "$@"; }
portal config groups -c /srv/scp/scp.yaml --repos /srv/scp/repos.json
portal config check -c /srv/scp/scp.yaml
```

`config check` must exit 0 and print no warning; it prints the effective settings
([Configuration reference](configuration.md#check-the-file)).

## Run

`/srv/scp/compose.yaml`, with Caddy as the reverse proxy (it gets and renews the certificate for `scp.example.org` itself):

```yaml
services:
  scp:
    image: ghcr.io/cantara/source-code-portal:2.3.1
    command: [serve, --config, /etc/scp/scp.yaml]
    restart: unless-stopped
    read_only: true
    cap_drop: [ALL]
    volumes:
      - scp-data:/data
      - ./scp.yaml:/etc/scp/scp.yaml:ro
      - ./secrets:/run/secrets:ro
    ports: ["127.0.0.1:9091:9091"]           # admin: health and metrics, on the host only
    networks: [edge]
  caddy:
    image: caddy:2
    restart: unless-stopped
    ports: ["80:80", "443:443"]
    volumes:
      - ./Caddyfile:/etc/caddy/Caddyfile:ro
      - caddy-data:/data
    networks: [edge]
networks:
  edge:
    ipam: { config: [{ subnet: 172.30.0.0/24 }] }
volumes:
  scp-data:
  caddy-data:
```

`/srv/scp/Caddyfile`:

```text
scp.example.org {
	encode zstd gzip
	reverse_proxy scp:9090
}
```

Caddy passes `X-Forwarded-For` and streams the server-sent events (`/api/v1/events`, the assistant's answers) without buffering.
Start it and follow the log:

```bash
cd /srv/scp && docker compose up -d && docker compose logs -f scp
```

The first start reads every repository (with the App, a few minutes for a few hundred); the pages say the portal is loading meanwhile.
[Run the portal](running.md) explains the image, the two listeners and what a proxy must pass.

## Check

- `curl -s localhost:9091/readyz` answers 200, and `curl -s localhost:9091/api/v1/status | jq .warnings` is empty.
- `https://scp.example.org` shows the dashboard with the groups; a private repository is absent while signed out.
- *Sign in*, then the private repositories show, and an administrator sees *Admin* in the header with the portal's status.
- On *Admin*, section *Assistant*, *Test the provider* answers with the time it took; *Ask* in the header answers a question with
  links into the portal.
- Push to a repository: the commit shows within seconds; GitHub's App settings, *Advanced*, list the deliveries with status 202.
- A badge, for example `https://scp.example.org/badges/groups/identity/health.svg`, renders in a README ([Badges](badges.md)).

## Operate

- **Upgrade**: change the image tag in `compose.yaml` and run `docker compose up -d`; the store in `scp-data` carries over and is
  rebuilt from GitHub when it cannot ([Upgrade, roll back and back up](upgrading.md)).
- **Back up**: `scp.yaml`, `compose.yaml`, `Caddyfile` and `secrets/`, and the store (`scp-data`) if administrators change who sees
  what, layouts or announcements in the portal: it holds them, and the rest of it comes back from GitHub
  ([Upgrade, roll back and back up](upgrading.md)).
- **Monitor**: scrape `localhost:9091/metrics`; [Monitor and troubleshoot](monitoring.md) lists the alerts worth having.
- **Rotate** the webhook secret with `webhook.previous_secret_file` ([Connect GitHub](github.md#rotate-the-webhook-secret));
  replacing `session-key` signs everyone out; removing a token from `auth.tokens` revokes it at the restart.
