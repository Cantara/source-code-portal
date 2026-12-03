---
title: "Configuration reference"
description: "How the portal loads and checks scp.yaml, how secrets are given, and every key with its default and the page that explains it."
group: Set up
order: 12
---

# Configuration reference

The portal is configured by one YAML file, usually called `scp.yaml`. This page says how the file is found, loaded and checked, how
secrets are given, and lists every key with its default. Each key is explained on the page named in its row; this page only lists.

## The file

The configuration is one YAML file given with `--config` (or `-c`). A small one looks like this:

```yaml
server:
  public_url: https://scp.example.org  # absolute links in /llms.txt and Markdown; https also turns on HSTS
  trusted_proxies: [10.0.0.0/8]        # proxies whose X-Forwarded-For names the client
store:
  path: /data/scp.db
github:
  sources:
    - id: github
      orgs: [acme]
      app: { id: 123456, private_key_file: /run/secrets/scp-app.pem }
      # token_file: /run/secrets/github-token     (instead of app)
catalog:
  groups:
    - id: payments
      name: Payments
      description: Cards, invoices and settlement
      default_repo: payments-api
      match: [{ prefix: payments- }, { topic: payments }]
    - { id: other, name: Other, default_repo: handbook, match: [{ unclaimed: true }] }
webhook:
  secret_file: /run/secrets/webhook-secret
```

A longer example with every section is
[`deploy/config.example.yaml`](https://github.com/Cantara/source-code-portal/blob/main/deploy/config.example.yaml); the release
archives hold a copy.

## How it is loaded

A setting comes from four places, and the later one wins:

1. the built-in defaults (the *Default* column below);
2. the file;
3. environment variables named `SCP_<KEY>` with dots as underscores, for example `SCP_SERVER_PUBLIC_URL` or `SCP_WEB_DIR`;
4. the command-line flags `--log-level`, `--public-addr` and `--admin-addr` ([Run the portal](running.md#commands-and-flags)).

An environment variable can set any key of the tables below but these, which are set in the file only: the lists of entries
(`github.sources[]`, `catalog.groups[]`, `auth.tokens[]`, `packages.registries[]`, `commits.assistants[]`, `announcements[]`,
`enterprise.github[]`), `visibility`, `layouts` and `enterprise.oidc.userinfo`. Without `--config` the portal has the defaults and
the environment alone, which is not enough to start: `github.sources` is required and lives in the file.

Durations are written with their unit: `20s`, `5m`, `12h`.

**Unknown keys are refused.** A key in the file that the portal does not know is an error, and so is a set `SCP_*` variable that names
no key. A misspelt key stops the start; it is never ignored. Every problem is reported in one go, each with its key.

## Check the file

`scp config check -c scp.yaml` validates the file exactly as `serve` does, lists every problem with its key, and prints the effective
settings as YAML (the paths of the secret files, never their contents). It exits 0 when the configuration is valid, 2 when it is not,
and 1 when the file cannot be read.

The check reads what the start reads: every secret file must be there and not empty, `web.dir` must hold a `server.js`,
`web.theme_dir` must be a directory, the groups' matchers must compile, and `visibility:` and `layouts:` must parse.

Some settings are valid but worth a second look. For those the command, and `serve`, print a line starting `scp: warning:` on standard
error and carry on: a group that is allowed but looks unintended ([Products and groups](groups.md#what-is-checked-at-the-start)),
and, while private repositories are served, a trusted proxy range wider than one network, identity headers believed from a proxy
although viewers sign in, and administrators matched on an email address the provider does not verify
([Sign-in and administrators](sign-in.md)).

`scp config groups` tries the groups against a listing of repositories without calling GitHub: see
[Products and groups](groups.md#try-the-groups-before-you-deploy).

## Secrets

Secrets are always read from files, never written in `scp.yaml` or an environment variable: every key that takes one ends in `_file`
and holds a path. The portal reads each file once, at the start, and drops the white space around its content; a file that is missing
or empty is a problem that stops the start. To change a secret, replace the file and restart.

A secret is never logged or printed: where one would show, the portal writes `[redacted]`. The session key
(`auth.session_key_file`), a token's secret (`auth.tokens[].secret_file`) and the key that seals people's tokens
(`enterprise.token_key_file`) must be at least 32 bytes long; `openssl rand -hex 32` makes one.

## Keys

### Server, log and operations

| Key | Default | What it does | Explained in |
|---|---|---|---|
| `server.public_addr` | `:9090` | The public listener, `host:port` (also `--public-addr`) | [Run the portal](running.md#the-two-listeners) |
| `server.admin_addr` | `:9091` | The admin listener, `host:port`; it must differ from the public one (also `--admin-addr`) | [Run the portal](running.md#the-two-listeners) |
| `server.shutdown_grace` | `20s` | Time in-flight requests and jobs get after SIGTERM | [Run the portal](running.md#stop) |
| `server.public_url` | empty | Absolute base URL of the public listener, without query; empty gives root-relative links | [Run the portal](running.md#behind-a-proxy) |
| `server.trusted_proxies` | `[]` | CIDRs allowed to set `X-Forwarded-For`; unless `access.proxy_identity` is `false` they are also believed when they name a user and groups | [Run the portal](running.md#behind-a-proxy) |
| `log.level` | `info` | `debug`, `info`, `warn` or `error` (also `--log-level`) | [Monitor and troubleshoot](monitoring.md#the-log) |
| `log.format` | `json` | `json`, or `text` for local use | [Monitor and troubleshoot](monitoring.md#the-log) |
| `ops.pprof` | `false` | Serve `/debug/pprof/` on the admin listener | [Monitor and troubleshoot](monitoring.md#profiling) |

### Store and sync

| Key | Default | What it does | Explained in |
|---|---|---|---|
| `store.path` | `/data/scp.db` | The SQLite file, where everything the portal keeps is | [Upgrade, roll back and back up](upgrading.md#the-store) |
| `sync.concurrency` | `4` | GitHub jobs running at once, 1 to 64 | [Connect GitHub](github.md#at-a-rate-limit) |

### GitHub sources

A source sets one of `app`, `token_file` or `credential`.

| Key | Default | What it does | Explained in |
|---|---|---|---|
| `github.sources[]` | required | One entry per GitHub host and credential | [Connect GitHub](github.md#sources) |
| `github.sources[].id` | required | Short id, `[a-z0-9-]`, at most 63 characters | [Connect GitHub](github.md#sources) |
| `github.sources[].base_url` | `https://api.github.com/` | REST base ending in `/`; GitHub Enterprise Server: `https://<host>/api/v3/` | [Connect GitHub](github.md#sources) |
| `github.sources[].orgs` | required | Organisations and user accounts read with this credential; an account belongs to one source | [Connect GitHub](github.md#sources) |
| `github.sources[].app.id` | none | GitHub App ID | [Connect GitHub](github.md#sources) |
| `github.sources[].app.private_key_file` | none | The App's private key (PEM) | [Connect GitHub](github.md#sources) |
| `github.sources[].app.installations` | all | Account logins whose installations are used | [Connect GitHub](github.md#sources) |
| `github.sources[].app.webhook_secret_file` | empty | The App's own webhook secret, when it is not `webhook.secret_file` | [Connect GitHub](github.md#webhooks-and-events) |
| `github.sources[].app.credential` | `false` | `true`: the App's private key is in the vault of `scp personal` (instead of `app.private_key_file`); `scp serve` refuses it | [The personal edition](personal-edition.md) |
| `github.sources[].token_file` | none | A token file, instead of `app` | [Connect GitHub](github.md#sources) |
| `github.sources[].credential` | `false` | `true`: the token is in the vault of `scp personal`; `scp serve` refuses it | [The personal edition](personal-edition.md) |
| `github.sources[].include_forks` | `false` | Show forks by default; forks are always read | [Connect GitHub](github.md#forks) |
| `github.sources[].include_archived` | `true` | List archived repositories | [Connect GitHub](github.md#what-a-source-leaves-out) |
| `github.sources[].exclude` | `[]` | Repositories kept out of the catalogue even where the credential reads them: at most 64 matchers (`exact`, `prefix`, `glob`, `regexp`, `topic`) | [Connect GitHub](github.md#what-a-source-leaves-out) |
| `github.sources[].include_private` | `false` | List private and internal repositories too | [Who sees what](visibility.md#private-repositories) |

### Catalogue and groups

| Key | Default | What it does | Explained in |
|---|---|---|---|
| `catalog.reconcile_interval` | `5m` | How often every account is listed, `1m` to `24h` | [Connect GitHub](github.md#how-each-source-is-kept-fresh) |
| `catalog.groups[]` | none | The groups in dashboard order, at most 500 | [Products and groups](groups.md) |
| `catalog.groups[].id` | required | URL id, `[a-z0-9-]`, at most 63 characters | [Products and groups](groups.md) |
| `catalog.groups[].name` | required | Display name, at most 120 characters | [Products and groups](groups.md) |
| `catalog.groups[].description` | empty | At most 500 characters | [Products and groups](groups.md) |
| `catalog.groups[].default_repo` | required | The group's main repository name | [Products and groups](groups.md) |
| `catalog.groups[].sources` | all | Source ids the group draws from | [Products and groups](groups.md) |
| `catalog.groups[].match[]` | required unless `sources` is set | 1 to 64 matchers, each one of `exact`, `prefix`, `glob`, `regexp`, `topic`, `catch_all: true` or `unclaimed: true` | [Products and groups](groups.md) |

### Webhook and events

| Key | Default | What it does | Explained in |
|---|---|---|---|
| `webhook.secret_file` | empty | Webhook secret; the receiver is served when it or an App's `app.webhook_secret_file` is set | [Connect GitHub](github.md#webhooks-and-events) |
| `webhook.previous_secret_file` | empty | The old secret, accepted too while you rotate; it needs `webhook.secret_file` | [Connect GitHub](github.md#webhooks-and-events) |
| `webhook.catch_up` | `false` | Read each GitHub App's webhook delivery log every two minutes and act on what the portal did not answer with a success; it needs a source with `app` | [Connect GitHub](github.md#events-without-a-receiver) |

### Features and commits

| Key | Default | What it does | Explained in |
|---|---|---|---|
| `features.pulls` | `true` | The open pull requests; `false`: switched off, as if the portal had none | [Pull requests and issues](pulls-and-issues.md#switching-them-off) |
| `features.issues` | `true` | The open issues; `false`: switched off | [Pull requests and issues](pulls-and-issues.md#switching-them-off) |
| `commits.assistants[]` | `[]` | Your own AI assistants beside the built-in ones: `name`, `authors`, `co_authors` | [Commits and the work that counts](commits.md#your-own-assistants) |

### Access

| Key | Default | What it does | Explained in |
|---|---|---|---|
| `access.private_groups` | `[]` | Groups whose members see private repositories; `"*"` is every authenticated user | [Who sees what](visibility.md#private-repositories) |
| `access.require_auth` | `false` | No public view: an anonymous request is refused | [Who sees what](visibility.md#no-public-view) |
| `access.proxy_identity` | `true` | `false`: the trusted proxies' identity headers are never believed, and `server.trusted_proxies` then only tells the client's address | [Sign-in and administrators](sign-in.md#an-authenticating-proxy) |
| `access.user_header` | `X-Forwarded-User` | Header in which the authenticating proxy names the user | [Sign-in and administrators](sign-in.md#an-authenticating-proxy) |
| `access.groups_header` | `X-Forwarded-Groups` | Header with the user's groups, comma-separated | [Sign-in and administrators](sign-in.md#an-authenticating-proxy) |

### Sign-in

| Key | Default | What it does | Explained in |
|---|---|---|---|
| `auth.session_key_file` | empty | At least 32 random bytes that seal the sign-in cookies; the same file on every instance; needed for sign-in | [Sign-in and administrators](sign-in.md#sign-in-through-your-provider) |
| `auth.session_ttl` | `12h` | How long a sign-in lasts, `5m` to `720h` | [Sign-in and administrators](sign-in.md#sessions) |
| `auth.admin_emails` | `[]` | Verified email addresses of the administrators | [Sign-in and administrators](sign-in.md#roles-and-administrators) |
| `auth.admin_groups` | `[]` | Groups whose members are administrators | [Sign-in and administrators](sign-in.md#roles-and-administrators) |
| `auth.tokens[]` | `[]` | Access tokens: `name` (`[a-z0-9-]`), `secret_file` (at least 32 characters), `groups`, `admin`, `login` | [Sign-in and administrators](sign-in.md#access-tokens) |
| `auth.oidc.issuer` | empty | The OpenID Connect provider (https; http only on loopback); empty: no single sign-on | [Sign-in and administrators](sign-in.md#sign-in-through-your-provider) |
| `auth.oidc.client_id` | empty | The portal's client at the provider | [Sign-in and administrators](sign-in.md#sign-in-through-your-provider) |
| `auth.oidc.client_secret_file` | empty | The client's secret; empty for a public client (PKCE only) | [Sign-in and administrators](sign-in.md#sign-in-through-your-provider) |
| `auth.oidc.scopes` | `[openid, email, profile]` | The scopes asked for; `openid` is required | [Sign-in and administrators](sign-in.md#sign-in-through-your-provider) |
| `auth.oidc.groups_claim` | `groups` | The claim, in the ID token or from userinfo, that lists the user's groups | [Sign-in and administrators](sign-in.md#sign-in-through-your-provider) |
| `auth.oidc.require_verified_email` | `false` | `true`: an `email_verified` claim the provider does not send counts as not verified | [Sign-in and administrators](sign-in.md#roles-and-administrators) |

### The assistant

| Key | Default | What it does | Explained in |
|---|---|---|---|
| `llm.provider` | empty | The assistant's language model provider: `anthropic`, `openai`, `gemini`, `openrouter` or `ollama`; empty: no assistant | [The assistant](assistant.md#providers-and-models) |
| `llm.model` | the provider's | The model | [The assistant](assistant.md#providers-and-models) |
| `llm.base_url` | the provider's | The provider's API base (https; http only on loopback or without a key) | [The assistant](assistant.md#providers-and-models) |
| `llm.api_key_file` | empty | The provider's API key; required except for `ollama` | [The assistant](assistant.md#providers-and-models) |
| `assistant.access` | `signed-in` | Who may ask: `signed-in`, `admin` or `everyone` | [The assistant](assistant.md#who-may-ask) |
| `assistant.concurrency` | `4` | Answers at once per instance, 1 to 64 | [The assistant](assistant.md#who-may-ask) |
| `assistant.max_turns` | `8` | Model turns for one answer, 1 to 32 | [The assistant](assistant.md#the-budgets-of-one-answer) |
| `assistant.max_tool_calls` | `16` | Tool calls for one answer, 0 to 64 | [The assistant](assistant.md#the-budgets-of-one-answer) |
| `assistant.max_tokens` | `16000` | Tokens for one answer, 256 to 200,000 | [The assistant](assistant.md#the-budgets-of-one-answer) |
| `assistant.max_history` | `40` | Messages of a conversation, 1 to 200 | [The assistant](assistant.md#the-budgets-of-one-answer) |
| `assistant.max_input_chars` | `60000` | Characters of a conversation, 1,000 to 1,000,000 | [The assistant](assistant.md#the-budgets-of-one-answer) |
| `assistant.tool_result_chars` | `12000` | Characters of one tool result given to the model, 1,000 to 200,000 | [The assistant](assistant.md#the-budgets-of-one-answer) |

### The web UI

| Key | Default | What it does | Explained in |
|---|---|---|---|
| `web.dir` | empty | The web UI bundle (the directory holding `server.js`); empty: the pages answer 503 | [Run the portal](running.md#the-web-ui-bundle) |
| `web.node` | `node` | The Node.js executable that runs the bundle | [Run the portal](running.md#the-web-ui-bundle) |
| `web.theme_dir` | empty | A directory with the deployment's `theme.css`, `logo.svg` and `favicon.svg`; empty: the built-in look | [A theme for your deployment](theme.md) |
| `web.product_name` | empty | What the pages call the portal instead of "Source Code Portal", at most 60 characters | [A theme for your deployment](theme.md) |
| `web.plausible_domain` | empty | Turns on Plausible Analytics: the site as Plausible knows it; empty: nothing is counted | [Usage analytics](analytics.md) |
| `web.plausible_endpoint` | Plausible's service | Where the portal forwards the events; it needs `web.plausible_domain` | [Usage analytics](analytics.md) |

### What administrators also change in the pages

These keys are the base of what administrators change in the portal: see [The admin page](admin.md).

| Key | Default | What it does | Explained in |
|---|---|---|---|
| `visibility` | none | Who sees what: `groups`, `repos` and `rules` | [Who sees what](visibility.md#in-scpyaml) |
| `layouts` | none | The pages' layouts by page, `dashboard` and `present` | [The dashboard](dashboard.md#layouts-in-scpyaml) |
| `announcements[]` | `[]` | The deployment's announcements, at most 20: `id`, `title`, `text`, `tone`, `starts`, `ends`, `place`, `link` (`label`, `url`), `lang`, `pages`, `audience`, `from`, `until`, `published` | [Announcements](announcements.md#the-fields) |
| `layout.dir` | empty | Only for an upgrade: a directory with the layouts and announcements an administrator saved before they lived in the store | [Upgrade, roll back and back up](upgrading.md#settings-that-once-lived-in-files) |

### Published packages

| Key | Default | What it does | Explained in |
|---|---|---|---|
| `packages.registries[]` | `[]` | Package registries asked for what a repository publishes: `id`, `ecosystem`, `url` | [Published packages](packages.md#your-own-registries) |
| `packages.registries[].network` | `public` | `public`: reached through the public-only guard; `private`: on your network | [Published packages](packages.md#your-own-registries) |
| `packages.registries[].auth` | none | `user` and `password_file`, or `token_file`, with `header` to send the token in another header | [Published packages](packages.md#your-own-registries) |
| `packages.public` | `true` | Ask the public registries too; `false`: only the configured ones and those the build files name | [Published packages](packages.md#your-own-registries) |

### Enterprise

| Key | Default | What it does | Explained in |
|---|---|---|---|
| `enterprise.enabled` | `false` | Turns on the settings GitHub Enterprise and Entra ID need; while `false` the section's `github`, `oidc` and `token_key_file` keys are refused | [Enterprise](enterprise.md#the-enterprise-section) |
| `enterprise.github[]` | `[]` | Per source: `source`, `web_url`, `graphql_url`, `people`, `login` | [Enterprise](enterprise.md#github-enterprise-addresses) |
| `enterprise.token_key_file` | none | With `people`: the key (at least 32 bytes) that seals the people's tokens in the store | [Enterprise](enterprise.md#configure-and-run-it) |
| `enterprise.access.refresh` | `15m` | With `people`: how often a person's access is read from GitHub, `1m` to `24h` | [Enterprise](enterprise.md#access-lists) |
| `enterprise.access.max_age` | `1h` | With `people`: how old a person's access may be before they see nothing until it is read again | [Enterprise](enterprise.md#access-lists) |
| `enterprise.oidc.identity_claim` | `email` | The claim matched against `auth.admin_emails` and shown as the viewer | [Enterprise](enterprise.md#entra-id) |
| `enterprise.oidc.userinfo` | `true` | `false`: never ask the provider's userinfo endpoint | [Enterprise](enterprise.md#entra-id) |

### Several instances

| Key | Default | What it does | Explained in |
|---|---|---|---|
| `cluster.addresses` | `[]` | Hazelcast members `host:port`; set to run as one of several instances | [Run the portal](running.md#several-instances) |
| `cluster.name` | `dev` | The Hazelcast cluster name | [Run the portal](running.md#several-instances) |
| `cluster.namespace` | `scp` | Prefix of the Hazelcast objects, `[a-z0-9-]`, so several portals can share one Hazelcast cluster | [Run the portal](running.md#several-instances) |
