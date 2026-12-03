---
title: "Operator guide"
description: "The path of an operator through the documentation: connect GitHub, configure, run, upgrade, monitor and troubleshoot a portal."
group: Set up
order: 9
---

# Operator guide

This page is the path of an operator through the documentation, from GitHub access to a monitored portal. Each step names the pages
that hold it; nothing is explained here. To go from nothing to a public portal on one host in one sitting, follow
[Production setup](production.md) instead.

## 1. Connect GitHub

Give the portal read access with a GitHub App or a token, name the organisations and user accounts it reads, and let webhooks bring
changes: [Connect GitHub](github.md). What each feature needs of GitHub is in its table,
[What each feature needs](github.md#what-each-feature-needs).

## 2. Configure

The portal reads one file, `scp.yaml`: [Configuration reference](configuration.md) says how it is loaded and checked and lists
every key. The parts of it, each on its own page:

- the products: [Products and groups](groups.md);
- access: [Who sees what](visibility.md), [Sign-in and administrators](sign-in.md), [Enterprise](enterprise.md);
- the pages: [The dashboard](dashboard.md), [The presentation page](present.md), [Announcements](announcements.md),
  [Commits and the work that counts](commits.md), [Pull requests and issues](pulls-and-issues.md), [Releases](releases.md),
  [Published packages](packages.md), [Archive](archive.md), [Insights](insights.md), [Search](search.md);
- [The assistant](assistant.md) and [Agents: MCP and WebMCP](agents.md);
- a deployment's own look and numbers: [A theme for your deployment](theme.md), [Usage analytics](analytics.md);
- what administrators change in the pages, with `scp.yaml` as its base: [The admin page](admin.md).

## 3. Run

The binary, the web UI bundle and the image, the two listeners, a proxy in front, Docker, Kubernetes and several instances:
[Run the portal](running.md).

## 4. Lifecycle

Releases, upgrading and going back, the store and its backup: [Upgrade, roll back and back up](upgrading.md).

## 5. Monitor

The probes, the metrics, the status and the log: [Monitor and troubleshoot](monitoring.md).

## 6. Troubleshooting

The table of symptoms and where to look: [Monitor and troubleshoot](monitoring.md#troubleshooting).
