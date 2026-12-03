---
title: "Source Code Portal documentation"
description: "The documentation of Source Code Portal: one page per part, for operators, repository owners, readers of the portal and integrators."
order: 0
---

# Source Code Portal documentation

Source Code Portal (SCP) reads the repositories of GitHub organisations and user accounts, keeps what it reads in SQLite and serves
them as products with their health, activity, releases and open work. This documentation has one page per part of the portal. Each
page is true to the released code, and each fact has one home: other pages link to it.

## Start

- [Quick start](quick-start.md): a portal on your own machine against one organisation, with a token and a short `scp.yaml`.
- [Concepts](concepts.md): the words the portal uses, each with a link to its page.
- [The personal edition](personal-edition.md) (experimental): `scp personal`, a portal on your computer for every repository you can read.

## Set up

For operators. The [operator guide](operator-guide.md) is the path through these pages.

- [Production setup](production.md): from nothing to a public portal on one host.
- [Connect GitHub](github.md): a GitHub App or a token, what each feature needs of GitHub, sources, webhooks and events.
- [Configuration reference](configuration.md): how `scp.yaml` is loaded and checked, and every key with its default.
- [Products and groups](groups.md): the matchers that sort repositories into products.
- [Run the portal](running.md): the binary, the image, the listeners, a proxy in front, Docker and Kubernetes.
- [Upgrade, roll back and back up](upgrading.md): releases, the store and what survives a crash.
- [Monitor and troubleshoot](monitoring.md): probes, metrics, the status, the log.

## Access

- [Who sees what](visibility.md): private repositories, and who sees each product and repository.
- [Sign-in and administrators](sign-in.md): OpenID Connect, administrators, tokens, an authenticating proxy.
- [Enterprise](enterprise.md): GitHub Enterprise, Entra ID, and the mode where each person reads with their own token.
- [Security model](security-model.md): what the portal guarantees, what the operator provides, and its limits.

## The portal

What readers see, and how an operator or administrator sets it.

- [The dashboard](dashboard.md), [the presentation page](present.md) and [announcements](announcements.md).
- [Commits and the work that counts](commits.md): by hand, with AI, by automation.
- [Pull requests and issues](pulls-and-issues.md), [releases](releases.md), [published packages](packages.md),
  [the archive](archive.md) and [insights](insights.md).
- [Search](search.md), [the assistant](assistant.md) and [agents: MCP and WebMCP](agents.md).
- [A theme for your deployment](theme.md), [usage analytics](analytics.md) and [the admin page](admin.md).

## Repositories

For the owners of the repositories a portal shows.

- [What the portal reads from a repository](repository-guide.md): the README, documents, build files and more.
- [Modules](modules.md): the tree of modules read from the build files.
- [Health](health.md): the levels, every finding with its penalty and next step.
- [The scp.yaml descriptor](descriptor.md): the optional file a repository adds.

## Reference

For integrators.

- [JSON API](api.md): the `/api/v1` contract.
- [Badges](badges.md): SVG badges for repositories and groups.
- [Markdown, llms.txt and knowledge.yaml](markdown.md): the catalogue for scripts and agents.
- [For search engines](search-engines.md): the sitemap, `robots.txt`, canonical addresses and JSON-LD.

In the portal itself, *Guide* in the header explains the dashboard's signals with pictures.
