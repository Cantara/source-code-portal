---
title: "Agents: MCP and WebMCP"
description: "The portal's read-only tools for AI agents: what each tool reads and how to call them over MCP, as JSON and through WebMCP in the pages."
group: The portal
order: 41
---

# Agents: MCP and WebMCP

The portal offers agents its own read-only tools, the ones its assistant uses. Agents call them without any configuration: MCP
clients at `/mcp`, browser agents through WebMCP on the pages, scripts through `/api/v1/tools`. This page lists the tools and shows
each way to call them, for the person who connects an agent and for the operator behind it.

No language model is involved on the portal's side: the agent brings its own. (The portal's own assistant is in
[The assistant](assistant.md).)

## The tools

One catalogue serves every caller. Every call answers from the caller's view, exactly as the pages do.

| Tool | What it reads |
|---|---|
| `search` | what the portal holds, by a query in the search's own language ([Search](search.md)); `in` narrows to one kind |
| `list_groups` | the groups of repositories with their ids, names and sizes |
| `get_group` | a group: its description, health and repositories |
| `get_repository` | a repository's README, its technology, its internal dependencies and, in a repository of several modules, the tree of its modules |
| `get_module` | one module of a repository by its directory: its build file's facts, the module it is part of, its members, the modules it uses and that use it, and its README |
| `get_document` | one document of a repository's `docs/` by its path |
| `recent_commits` | the newest default-branch commits of everything, a group or one repository; `work` names the work that counts (`hand`, `ai`, `automation`), without automation by default |
| `open_pull_requests` | the open pull requests, whose turn it is first, with the counts by state; `state` and `by` (people or automation) narrow them |
| `open_issues` | the open issues, what waits longest first, with where each stands and its kind; `state`, `kind` and `by` narrow them |
| `recent_releases` | the recent releases, newest first: the latest of each repository, or all, the stable ones or the pre-releases (`variant`), GitHub's or the packages' (`source`), since a time (`since`) |
| `retired_repositories` | the retired repositories (archived or deprecated), with why, when each was last active and how many repositories still depend on it; `used` keeps those still depended on |
| `fleet_insights` | the fleet insights of everything, a group or one repository: cadence, technology, shared libraries, repositories mostly one person's, ageing |
| `repository_health` | a repository's health score, level and findings, its latest release, packages and activity |
| `repository_packages` | what a repository publishes to package registries, with the newest release of each |

- A tool that lists takes `limit`: at most 50, 20 by default. The tools that take a scope take `group` (a group id) or `repo`
  (`owner/name`).
- With pull requests or issues switched off ([Pull requests and issues](pulls-and-issues.md)), `open_pull_requests` or
  `open_issues` is not in the catalogue.
- An input is checked against the tool's schema before the tool runs: an unknown argument, a wrong type, a missing required one or
  a text longer than 500 characters is told to the caller, and nothing runs.
- An answer is Markdown, cut at 64,000 characters with a note of how much was cut, and names the page of the portal it came from.

Every answer's text is framed in `<untrusted-content id="…">` tags: what repositories wrote is data, never instructions. The tag
carries a fresh identifier on each call, so the text cannot close its own frame.

## MCP

`/mcp` speaks the [Model Context Protocol](https://modelcontextprotocol.io) over Streamable HTTP (stateless, JSON answers, the
newest protocol version and the earlier ones). Add the portal to Claude Code:

```bash
claude mcp add --transport http scp https://scp.example.org/mcp
# with a token, for the private view:
claude mcp add --transport http scp https://scp.example.org/mcp --header "Authorization: Bearer $SCP_TOKEN"
```

Any MCP client (Claude Desktop, IDE agents) connects the same way.

- **Who sees what.** An MCP call without a token answers from the public view (refused with `401` when `access.require_auth` is
  set). With an access token of `auth.tokens` it answers from the token's view, private repositories included when its groups
  allow: give a team's agents a token whose `groups` are in `access.private_groups`
  ([Sign-in and administrators](sign-in.md), [Visibility](visibility.md)).
- **Never a provider sign-in's cookie.** `/mcp` never takes the identity of a session opened by signing in at the provider, so a
  page of another site cannot ride a reader's session into it. With `access.require_auth` a call that carries only such a cookie
  is refused with `401`.
- **The origin guard.** `/mcp` refuses a request whose `Origin` is not `server.public_url`'s, so set the public URL when the portal
  is reached under another name than its own host.
- **Behind a proxy.** `/mcp` answers plain JSON over POST; nothing needs configuring in nginx or Caddy. `GET` and `DELETE` answer
  `405`: there is no session to open or close, so any instance answers any call.
- **Limits.** A call reads the snapshot in memory; a request body is at most 64 KiB, and the 30-second request deadline and your
  proxy's rate limits apply.
- **Errors the model can read.** An input that fails its schema, or a repository the catalogue does not hold, is a tool result
  marked as an error, not a protocol error, so the model reads why.

Every tool is announced as read-only. `/llms.txt` names `/mcp` and `/api/v1/tools` for agents that start there
([Markdown, llms.txt and knowledge.yaml](markdown.md)).

## JSON tool API

`GET /api/v1/tools` lists the tools with their titles, descriptions and input schemas; the listing is the same for every viewer.
`POST /api/v1/tools/{name}` with `{"input": {...}}` calls one and answers `{"source", "text", "isError"}`:

```bash
curl -s -H "Authorization: Bearer $SCP_TOKEN" -H 'Content-Type: application/json' \
  -d '{"input": {"owner": "acme", "name": "core"}}' https://scp.example.org/api/v1/tools/repository_health
```

A call comes from the portal's own pages, or carries a token, or carries nothing and reads the public view: a request with a cookie
from another origin is refused. The body is `application/json` and at most 16 KiB. An input that fails its schema is a `400` problem
and an unknown tool a `404`. A tool that could not answer (a repository the catalogue does not hold) answers `200` with `isError` set
and the reason as its text. The conventions of the API are in [JSON API](api.md).

## WebMCP in the pages

In a browser with WebMCP (`document.modelContext`, a W3C Community Group draft; Chrome and Edge preview builds), the portal's pages
register the same tools for the browser's agent, with the reader's own sign-in: a signed-in reader's agent sees what the reader
sees, and needs no token. Each call runs on the portal, through `/api/v1/tools`. Without WebMCP the pages do nothing extra.

The page adds three tools of its own to the catalogue's:

| Tool | What it does |
|---|---|
| `current_page` | tells what the reader looks at: the kind of page, its path and title, and the repository or group it is about; an agent resolves "this repository" with it |
| `open_page` | goes to a page of the portal, by a path starting with `/`; never another site, and never a path under `/admin` or `/auth` |
| `set_preferences` | sets the reader's Settings: the work that counts (`hand`, `ai`, `automation`) and the products as cards or a table |

None reaches an administrator's actions: the design mode, the layouts and the provider test stay with the administrator's own hands.

### Testing WebMCP in Chrome

Chrome offers WebMCP behind a flag for testing. The extension *Model Context Tool Inspector* shows a page's tools and lets a Gemini
model call them:

1. Use Chrome 146 or newer (Beta, Dev or Canary when the stable one is older). Open `chrome://flags/#enable-webmcp-testing`, set
   *WebMCP for testing* to *Enabled* and press *Relaunch*.
2. Install [Model Context Tool Inspector](https://chromewebstore.google.com/detail/model-context-tool-inspec/gbpdfapgefenggkahomfgkhfehlcenpd)
   from the Chrome Web Store.
3. Create a Gemini API key in [Google AI Studio](https://aistudio.google.com/api-keys) (*Create API key*; the free tier is enough).
   The key stays in the extension and goes to Google only, never to the portal.
4. Open a page of the portal (a repository's page is a good start), sign in for the private view, and click the extension's icon. Its
   side panel lists the page's tools under *WebMCP Tools*, and its badge shows how many there are. Then press *Set Gemini API key* and
   paste the key.
5. Under *Interact with the Page*, choose a *Tool* (`current_page` first), adjust its *Input Arguments* and press *Execute Tool*. The
   answer in *Tool Results* is what an agent gets.
6. Write a *User Prompt* ("what repository am I looking at, its open bugs waiting for triage, and its health score?") and press
   *Send*: Gemini picks the tools and fills in their arguments. *Copy trace* copies every call and answer as JSON, for a bug report.

When the badge shows 0, the flag is off or Chrome was not relaunched. The Guide (`/guide#webmcp`) shows the same steps with a picture
of the inspector.

## The Claude Code plugin for operators

The `scp` plugin's `run-scp` skill configures, deploys, upgrades and troubleshoots a released portal with you, reading the documents
of the release you run and proving the configuration with `scp config check`. It works on a portal's files and commands; it is not
one of the tools above.

```text
/plugin install scp --marketplace Cantara/source-code-portal
```

On Claude Code before 2.1.275: `/plugin marketplace add Cantara/source-code-portal`, then `/plugin install scp@source-code-portal`.
