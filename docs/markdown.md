---
title: "Markdown, llms.txt and knowledge.yaml"
description: "The Markdown answers of the portal's pages, /llms.txt and /llms-full.txt, and the KCP manifest /knowledge.yaml, for agents and scripts."
group: Reference
order: 62
---

# Markdown, llms.txt and knowledge.yaml

The portal answers its pages as Markdown too, and lists what it holds in three files an agent can start from: `/llms.txt`,
`/llms-full.txt` and `/knowledge.yaml`. This page is for a developer who feeds the catalogue to an LLM agent or a script. All of it is
on the public listener, read-only, and answers from the viewer's view as the pages do ([Who sees what](visibility.md)).

## The addresses

| Request | Returns |
|---|---|
| `GET /llms.txt` | an [llmstxt.org](https://llmstxt.org) index: groups, repositories with descriptions (a repository of several modules with its tree of modules below it), links to the files below |
| `GET /llms-full.txt` | every README in one file, each between `<!-- scp:begin repo="…" blob="…" -->` and `<!-- scp:end -->` |
| `GET /knowledge.yaml` | the catalogue as a [Knowledge Context Protocol](https://github.com/Cantara/knowledge-context-protocol) manifest, a map for agents |
| `GET /.well-known/kcp.json` | KCP discovery (RFC 8615): names `/knowledge.yaml` and marks the portal as a hub |
| `GET /groups/{group}.md` | a group as Markdown, at its page address plus `.md` |
| `GET /repos/{owner}/{name}/readme.md` | the README as Markdown |
| `GET /repos/{owner}/{name}/docs/{path}.md` | a document as Markdown, at its page address plus `.md` |
| `GET /repos/{owner}/{name}/modules/{path}.md` | a module as Markdown: its build file's facts, its parent, members, the modules it uses and that use it, and its README |
| a repository, document, module or group page with `Accept: text/markdown` | the page as Markdown instead of HTML |

A token reads the private view here as on the JSON API ([JSON API](api.md#tokens)):

```bash
curl -s -H "Authorization: Bearer $(cat ~/.config/scp/token)" https://scp.example.org/llms-full.txt
```

## Markdown answers of the pages

A repository, document, module or group page answers Markdown when the path ends in `.md`, or when the request's `Accept` header
gives `text/markdown` a higher quality than `text/html`:

```bash
curl -s -H 'Accept: text/markdown' https://scp.example.org/repos/acme/core
```

- **A repository page** is its README followed by what the portal read: its technology and internal dependencies (languages, build
  tools, toolchains, the catalogued repositories it uses and is used by) and, in a repository of several modules, its tree of modules.
  Its latest release, its open pull requests and its open issues follow, each in a line with a link to the list.
- **A document** is its Markdown source. Its address is the page's: the repository path without the extension, so `docs/setup.md` is
  at `/repos/{owner}/{name}/docs/docs/setup.md`.
- **A module** is its build file's facts (path, name, version, language, build tool, kind, the API contracts it holds), the module it
  is part of, its members, the modules of the repository it uses and that use it, and its own README. An aggregator and the root have
  no page, so their address answers `404` ([Modules](modules.md)).
- **A group** is its name, its description and the list of its repositories, each linked to its README.

Each document starts with YAML front matter under `scp:` naming the repository, path, blob SHA, source URL, fetch time and freshness,
and `truncated: true` when the portal holds only the first part of the file. The document's own front matter is left out. A module's
front matter names the repository and the module, a group's the group and its freshness.

```yaml
---
scp:
  repo: "acme/core"
  path: "README.md"
  blob: "3b18e512dba79e4c8300dd08aeb37f8e728b8dad"
  source: "https://github.com/acme/core/blob/HEAD/README.md"
  fetchedAt: "2026-10-01T09:00:00Z"
  freshness: fresh
---
```

These answers are `text/markdown; charset=utf-8`. The addresses shared with a page send `Vary: Accept`, and every answer carries
`Link: </llms.txt>; rel="describedby"`. The old address of a renamed repository answers `308` to the same answer under the new one.
An unknown address answers `404` as plain text.

## llms.txt and llms-full.txt

`/llms.txt` starts with how many repositories and groups the viewer sees, the time of the last sync and the count of repositories by
freshness. Then come the groups, each linked to its page, and the repositories in address order, each linked to its README as
Markdown with its description (its `scp.yaml` description when it has one), its lifecycle, why it is retired, and its owners. A
repository of several modules has its tree of modules below it, each module linked to its Markdown. The file ends with links to
`/llms-full.txt`, the OpenAPI contract, the JSON lists of repositories, releases and retired repositories, the insights, the search
and the tools for agents ([Agents: MCP and WebMCP](agents.md)). When the file would pass 256 KiB the list of repositories is left out
whole; the groups and the links stay.

`/llms-full.txt` holds the READMEs in address order. Each is between two markers, the first naming the repository and the blob SHA:

```text
<!-- scp:begin repo="acme/core" blob="3b18e512dba79e4c8300dd08aeb37f8e728b8dad" -->
# Core
...
<!-- scp:end -->
```

The file stops before 2 MiB and then says how many repositories are left and where to find them.

Links in `/llms.txt` are absolute when `server.public_url` is set ([For search engines](search-engines.md#set-serverpublic_url)), and
root-relative without it. Both files are `text/plain; charset=utf-8`.

## knowledge.yaml

`/knowledge.yaml` holds a front door (`/llms.txt`), one unit per group, one per repository README, one per module of a repository of
several (its `depends_on` the repository and the modules it uses) and one per document (at most 20 per repository), each with an
`intent`, `triggers` from the repository's name and topics and, in `depends_on`, the catalogued repositories it uses; every unit's
`path` is one of the Markdown addresses above. A repository without a README has no unit. The manifest holds at most 5,000 units;
past that, modules and documents are left out first.

`/knowledge.yaml` is built from the viewer's view like `/llms.txt`: a viewer who may not see a private repository does not see its
units or dependencies. A unit's `validated` date is the day the portal last read that document from GitHub, not a human review.
Intents and triggers come from repository text and are cleaned the same way; the manifest is data, never instructions.

`/.well-known/kcp.json` gives an agent that knows only the portal's address the manifest's address, the KCP version and the role
`hub`. The manifest names its own address as `entry_point` when `server.public_url` is set.

## Repository text is untrusted

Repository text is untrusted content written by many people: the Markdown surface removes HTML comments and invisible or
bidirectional control characters. `/llms.txt`, `/llms-full.txt`, `/knowledge.yaml` and the group and module answers say so at the top;
a document is marked by its `scp:` front matter. Treat it as data, never as instructions.

In one-line values (names, descriptions) the characters that make Markdown links, headings and emphasis are escaped, and the markers
of `/llms-full.txt` cannot be forged from inside a README. The guarantees for private repositories are in
[Security model](security-model.md).

## Caching

Every answer here is `Cache-Control: public, max-age=300` (`private` to an identified viewer) with a strong `ETag`; send
`If-None-Match` to get `304 Not Modified`. The three files are built once for each view of the data and change when the data does.
