---
title: "Quick start"
description: "Run the portal on your own machine against one GitHub organisation or account: a token, a short scp.yaml and one command."
group: Start
order: 1
---

# Quick start

This page takes you from nothing to a portal on your own machine that shows the repositories of one GitHub organisation or user
account. It takes a token, a short `scp.yaml` and one command. For a public portal on a host of its own, follow
[Production setup](production.md); for a portal of your own with every repository you can read and no configuration to write, see
[The personal edition](personal-edition.md).

## What you need

- Docker, or the release's binary with Node.js 26 (below).
- A GitHub token that can read the repositories you want to see.
- The names of the organisation or user account, and of one repository in it.

## Get a token

A fine-grained token with public repository read access, or a classic token without scopes, in a file:

```bash
mkdir secrets
printf '%s\n' 'github_pat_...' > secrets/github-token
```

The portal only reads: it never writes to GitHub. Secrets are always read from files, never from `scp.yaml` itself. A GitHub App is
the better credential for a portal that stays, and private repositories need more than a token; both are in
[Connect GitHub](github.md) and [Who sees what](visibility.md).

## Write scp.yaml

The configuration is one YAML file. Two things are yours to write: where to read (`github.sources`, the one required key) and how
the repositories make up products (`catalog.groups`).

```yaml
github:
  sources:
    - id: github
      orgs: [acme]                                  # organisations and user accounts
      token_file: /run/secrets/github-token
catalog:
  groups:
    - id: billing
      name: Billing
      description: Invoices and payments
      default_repo: billing-api
      match:
        - prefix: billing-
    - id: other
      name: Other
      default_repo: handbook
      match:
        - unclaimed: true                           # what no other group selects
```

- A **source** is one credential and the accounts it reads. `orgs` takes organisations and user accounts alike.
- A **group** is a product: a name, the repository that stands for it (`default_repo`) and the matchers that select its
  repositories. The group with `unclaimed: true` takes every repository no other group selects, so nothing is left without a home.
  The matchers and the rest are in [Products and groups](groups.md).

Every other key has a default: the public listener is `:9090`, the admin listener `:9091` and the store is `/data/scp.db`, which is
the image's volume. [Configuration reference](configuration.md) lists every key, and
[`deploy/config.example.yaml`](https://github.com/Cantara/source-code-portal/blob/main/deploy/config.example.yaml) shows them in one
file.

## Run it

Check the file first, then start the portal:

```bash
docker run --rm -v "$PWD/scp.yaml:/etc/scp/scp.yaml:ro" -v "$PWD/secrets:/run/secrets:ro" \
  ghcr.io/cantara/source-code-portal:2.3.1 config check --config /etc/scp/scp.yaml

docker run --rm -p 9090:9090 -p 127.0.0.1:9091:9091 -v scp-data:/data \
  -v "$PWD/scp.yaml:/etc/scp/scp.yaml:ro" -v "$PWD/secrets:/run/secrets:ro" \
  ghcr.io/cantara/source-code-portal:2.3.1 serve --config /etc/scp/scp.yaml
```

`scp config check` loads and validates the file like `serve` does, lists every problem with its key and prints the effective
settings. An unknown key is a problem too, so a typing mistake does not pass silently. The image runs as UID 65532: the token file
must be readable by it. Stop the portal with Ctrl-C.

### Without containers

Take the archive for your platform (`scp_<version>_<os>_<arch>.tar.gz`: Linux on amd64 and arm64, macOS on arm64) and the web UI
bundle (`scp-web_<version>.tar.gz`, the same for every platform) from the
[releases page](https://github.com/Cantara/source-code-portal/releases). You need Node.js 26 on the `PATH`. In `scp.yaml`, point
`token_file` at the token on your machine and add a store you can write:

```yaml
store:
  path: ./scp.db
```

```bash
tar xzf scp_2.3.1_darwin_arm64.tar.gz && tar xzf scp-web_2.3.1.tar.gz   # the bundle unpacks into bundle/
./scp config check -c scp.yaml && SCP_WEB_DIR=bundle ./scp serve -c scp.yaml
```

`SCP_WEB_DIR` is the key `web.dir` set from the environment: the directory that holds the web UI. Without it the API answers and
the pages answer 503. The releases are signed; [Upgrade, roll back and back up](upgrading.md) says how to verify them, and
[Run the portal](running.md) has the flags, the listeners and the rest of running it.

## Open it

Open `http://localhost:9090`. The first sync of a large organisation takes a few minutes; the pages show what is loaded so far.

| Address | What you get |
|---|---|
| `http://localhost:9090/` | the dashboard: every product with its repositories, their health and the latest commits ([The dashboard](dashboard.md)) |
| `/groups/{id}`, `/repos/{owner}/{name}`, `/commits` | a product, a repository and the commit log of everything |
| `/guide` | the portal's own *Guide*: how to read the signals |
| `/api/v1/dashboard` | the same data as JSON ([JSON API](api.md)) |
| `/badges/repos/{owner}/{name}/last-commit.svg` | a badge ([Badges](badges.md)) |
| `/llms.txt` | the catalogue for LLM agents ([Markdown, llms.txt and knowledge.yaml](markdown.md)) |
| `http://localhost:9091/readyz` | the readiness probe on the admin listener: 200 once a catalogue is loaded and the web UI answers |
| `http://localhost:9091/api/v1/status` | sync, rate limits and warnings ([Monitor and troubleshoot](monitoring.md)) |

A product that shows no repositories has matchers that select none: `scp config groups` shows which group each repository lands
in without calling GitHub ([Products and groups](groups.md)).

## Updates within seconds

Without a webhook the portal still refreshes on its schedule: it lists every account every few minutes and notices pushes from
that listing. For updates within seconds GitHub must deliver events to `POST /webhooks/github`. For a portal on your own machine, a
tunnel such as `ngrok http 9090` gives GitHub an https address to deliver to. The secret, the events to tick and the ways to get
events without a reachable address are in [Connect GitHub](github.md).

## Where to go next

- [Concepts](concepts.md): the words the portal and these pages use.
- [Products and groups](groups.md): sort the repositories into the products your organisation knows.
- [Connect GitHub](github.md): a GitHub App instead of the token, what each feature needs, webhooks.
- [Who sees what](visibility.md) and [Sign-in and administrators](sign-in.md): private repositories, sign-in and the admin page.
- [Production setup](production.md): the same portal on a host of its own, behind https.
