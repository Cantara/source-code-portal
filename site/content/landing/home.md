---
title: "Source Code Portal"
description: >-
  Source Code Portal reads the repositories of GitHub organisations through read-only API calls, keeps them in
  SQLite and serves them as products with health, activity, releases and open work. {version} is released.
eyebrow: "Source Code Portal {version} is released"
headline: "A catalogue of a GitHub organisation's repositories, grouped into products"
subline: >-
  Source Code Portal (SCP) is a single Go binary. It reads the repositories of one or more GitHub organisations and
  user accounts with read-only API calls, keeps what it reads in SQLite, and serves a dashboard, a JSON API, badges
  and an MCP server from that catalogue.
primary-label: "Quick start"
primary-href: "/docs/quick-start/"
secondary-label: "Concepts"
secondary-href: "/docs/concepts/"
---

## What it reads

Per repository: 500 commits of the default branch and the newest other branches and tags, the 20 newest releases,
the open pull requests with their reviews and checks, the open issues, the README and up to 50 Markdown documents
under `docs/`, the languages, and the build files of Go, npm, Maven, Gradle, Cargo, Python, .NET, Swift and some
twenty other build systems, from which it takes modules, dependencies and published packages.
[What the portal reads from a repository](/docs/repository-guide/)

## How it works

Sync jobs read GitHub, started by webhook events or on a schedule, and write every result to SQLite. From the store
the portal builds an immutable snapshot of the catalogue, and every request is answered from that snapshot. When
GitHub is down or the rate limit is spent, the last data is served with its age.
[Concepts](/docs/concepts/)

## Products and their cards

Repositories are grouped into products by rules in the configuration: exact name, prefix, glob, regular expression
or topic. A product's card shows the commits of the last 30 days and their authors, the repositories changed last,
the findings of its repositories, and what most of them share (licence, language). The same data is available as a
sortable table and on a page per product.
[The dashboard](/docs/dashboard/)

## The origin of a commit

Each commit is classified from its author and its trailers: by hand, with AI (an assistant's `Co-authored-by` line,
an AI tool's footer, or a coding agent's own commit) or by automation (bots and release plugins). A subject that
lands in more than 10 repositories on one day is a sweep. A tool that leaves no trace in the commit is not counted,
so the share with AI is a lower bound. Each reader chooses which kinds are counted.
[Commits and the work that counts](/docs/commits/)

## Health rules

A repository starts at 100 and loses points for findings: no change by a person for a long time, no licence, no
release, a pull request that has waited for a review, and others. Each finding names its next step. The rules, with
their thresholds and penalties, are served at `/api/v1/rules`, and the pages draw from that answer.
[Health](/docs/health/)

## Access and security

The limits the portal keeps, each covered by tests.
[Security model](/docs/security-model/)

### Read-only towards GitHub

It asks for read permissions and sends only GET requests and GraphQL queries. It never writes to a repository, an
issue or a setting.

### Private repositories

A private repository is in the answers of viewers who may see it, and absent from every public one: pages, search,
the API, badges, the sitemap and the tools for agents.

### Untrusted content

READMEs and documents pass bounded parsers and one sanitiser, images go through the portal's own proxy, and the
pages run under a Content Security Policy with a nonce per request.

## Interfaces

One catalogue behind every interface, with the same access rules.

### Pages

Server-rendered pages: the dashboard, a page per product, repository and module, search, and a presentation page
for a tablet or a wall. [The presentation page](/docs/present/)

### API and badges

A JSON API under `/api/v1` described by OpenAPI 3.1, SVG badges, and a Markdown answer for every page.
[JSON API](/docs/api/)

### Agents

An MCP server at `/mcp`, WebMCP in the pages, `/llms.txt`, and an optional assistant that answers with the same
tools. [Agents](/docs/agents/)

## Configuration

One YAML file: the sources to read and the groups that make up the products. Every other key has a default, unknown
keys are refused, and `scp config check` validates the file and prints the effective settings.
[Configuration reference](/docs/configuration/)

<!-- label: scp.yaml -->
```yaml
github:
  sources:
    - id: github
      orgs: [acme]
      token_file: /run/secrets/github-token
catalog:
  groups:
    - id: payments
      name: Payments
      default_repo: payments-api
      match:
        - prefix: payments-
    - id: other
      name: Other
      default_repo: handbook
      match:
        - unclaimed: true
```

## Modes

One binary, three commands. A store belongs to the mode that created it.

### `scp serve`

A shared portal for a team, an organisation or the public, with optional OIDC sign-in and administrators.
[Production setup](/docs/production/)

### `scp personal`

A portal on your own computer, on loopback, for the repositories your GitHub login can read. Experimental.
[The personal edition](/docs/personal-edition/)

### `scp enterprise`

Each person links a fine-grained token, and sees the repositories that token can read.
[Enterprise](/docs/enterprise/)

## Run it

You need a GitHub App or a token that can read the organisation, and the file above. The image holds the binary and
the web UI. The public listener is `:9090`; the admin listener `:9091` serves the probes, the metrics and the status.
[Quick start](/docs/quick-start/)

<!-- label: Run the image -->
```bash
docker run --rm -p 9090:9090 -v scp-data:/data \
  -v "$PWD/scp.yaml:/etc/scp/scp.yaml:ro" \
  -v "$PWD/secrets:/run/secrets:ro" \
  ghcr.io/cantara/source-code-portal:{version} \
  serve --config /etc/scp/scp.yaml
```
