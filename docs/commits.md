---
title: "Commits and the work that counts"
description: "How the portal tells people's commits from AI-assisted ones, agents' and automation's, what it reads of a history, and how to browse commits."
group: The portal
order: 33
---

# Commits and the work that counts

The portal reads every repository's commits and says of each who made it: a person, a person with an AI, a coding agent or
automation. This page is the home of those rules, of what is read of a history and of the pages that show commits. It is for readers
who want to know what the numbers count, and for operators who add assistants of their own.

## Who made a commit

Every commit has one origin, the first of these that holds:

| Origin | When | Counted as |
|---|---|---|
| automation | the subject starts with `[maven-release-plugin]` | automation |
| agent | the author is a coding agent: Claude, Copilot's coding agent, Devin, Jules, Codex, Cursor or OpenHands by their GitHub accounts, or an author of your [own assistants](#your-own-assistants) | people's work, with AI |
| automation | the author is a bot: a login or name ending in `[bot]`, ` bot`, `-bot` or `_bot`, or Renovate, Dependabot, GitHub Actions, Jenkins or `snyk-bot` | automation |
| assisted | a `Co-authored-by` trailer names an AI (as Claude Code, Copilot and Cursor write them), or the message has an AI tool's footer (Claude Code's *Generated with Claude Code* line) | people's work, with AI |
| automation | a `Co-authored-by` trailer names a bot: a bot's pull request merged by a person | automation |
| person | none of the above | people's work, by hand |

- A commit by a bot or a release plugin is automation. It does not count as a person's work, and not as change for a repository's
  [health](health.md), though it does count as an unreleased change.
- A person's commit with an AI `Co-authored-by` trailer or an AI tool's footer, and a coding agent's own commit, are people's work "with
  AI": someone set the agent to work. Where the pages show them is in
  [The dashboard](dashboard.md#products-as-cards-or-a-table).
- A tool that leaves no trace (inline completion) is not counted, so the share with AI is a lower bound.
- An AI co-author is known by its address: the names `claude`, `copilot`, `cursoragent` and `codex` before the `@` (on a GitHub noreply
  address, the part after `<id>+`), the accounts of Devin, Jules and Gemini Code Assist, or the no-reply address of Anthropic, Claude,
  Cursor, Aider, OpenAI or Cognition. A person with an address at one of those companies is a person.
- The assistant is named by its trailer, without a note in parentheses at its end: `Claude Opus 5 (1M context)` is *Claude Opus 5*. The
  cards name the assistants' families (*Claude*, *Copilot*), three at most.
- A message cut for its length keeps its closing trailers, so a long squashed pull request is still known as made with an AI.

The same test tells people from automation among the [pull requests and issues](pulls-and-issues.md).

## Sweeps

A commit whose subject landed in more than 10 repositories on one day (UTC) is a sweep: one change to the fleet, not work in each
repository. A sweep is counted with automation, not as a person's work, whoever made it. Sweeps are found among the default-branch
commits of the repositories a viewer may see.

## The work that counts

People and agents work together, and automation maintains, so the portal ranks none of them. Every reader chooses the work that
counts, any of:

| Kind | Holds |
|---|---|
| *By hand* | people's commits with no trace of an AI |
| *With AI* | people's commits with an AI co-author, and a coding agent's |
| *By automation* | maintenance: CI, dependency and release bots, and sweeps |

All three count until a reader chooses, in *Settings* ([The dashboard](dashboard.md#settings)). The choice changes the numbers, the
sparklines, who made the work, the last change, the fleet map and the latest commits; it is kept in the reader's browser, never on
the server. The kinds that do not count stay in sight beside it: a card names every kind under its number.

A screen fixes it in its address (`/present?work=hand,ai`, [The presentation page](present.md#one-screen-per-team)), and the API
takes the same `work` ([JSON API](api.md)). Health does not follow the reader's choice: it always judges by people's work, by hand
and with AI.

## Your own assistants

The portal knows the public assistants by the traces they leave: their own accounts as authors, their `Co-authored-by` trailers and
their footers. An assistant of your own (an internal agent, an assistant committing through your GitHub Enterprise) is added to the
same rules with `commits.assistants`, and is then counted with AI and named on the cards, the telemetry and the commit lists:

```yaml
commits:
  assistants:
    - name: Helper                      # the name the pages show
      authors: [Helper]                 # an author's login or name: the commit, pull request or issue is the agent's own
      co_authors: [helper@example.com]  # a Co-authored-by name, address or local part: a person's commit with AI
    - name: Helper Cloud
      co_authors: ["helper-cloud[bot]", Helper Cloud]
```

- Entries are matched without regard to case. A co-author matches by the trailer's name (`Helper Cloud`), its whole address
  (`helper@example.com`) or the address's local part, which on a GitHub noreply address is the part after `<id>+` on any host
  (`7+helper-cloud[bot]@users.noreply.<your host>` is `helper-cloud[bot]`).
- A configured co-author wins over the reading of a bot: `helper-cloud[bot]` above counts as AI work, not as automation, while other
  bots (`renovate[bot]`) stay automation. A configured author is an agent even when its name looks like a bot's.
- Quote an entry with `[` in a list written in brackets (`["helper-cloud[bot]"]`); YAML reads it as a list otherwise.
- The change counts at the next start for every commit the portal holds; nothing is read again from GitHub. `scp config check`
  refuses an assistant without a name or entries, an entry with `<`, `>` or a line break, and an entry named twice.

## What is read of a history

| Read | How much |
|---|---|
| The default branch | its 500 newest commits |
| Other branches | the 10 with the newest heads, 100 commits each; the dependency bots' branches (`renovate/`, `dependabot/`, `snyk-fix-`, `snyk-upgrade-`) are left out |
| Tags | up to 100, as labels on the commits held |
| A commit | its subject (at most 200 characters), its message body (cleaned, at most 4,096 characters), author, committer, time and parents |

A push makes the portal read the repository's newest commits and stop at the first one it holds
([Connect GitHub](github.md) tells how a push reaches the portal). As a safety net every history is also read every two hours. Once a
day the whole history is read again, which drops what a force push rewrote. A read cut by a failure keeps what it got and runs again,
in full, after 10 minutes.

A repository's page shows its 30 newest commits; the pages below show everything held.

## Diff stats

Each recent commit's diff stats (lines added and removed, files changed) come from GitHub's GraphQL API with the same credential and
no other permission: up to 100 commits a query and 300 a read, only commits of the last 90 days, each asked once; GraphQL has its own
rate limit, apart from the REST one.

The lists draw them as `+12 -3` and five blocks shared between added and removed, on the latest commits (the dashboard and
`/present`), the commit lists and the repository histories. A commit without stats (an older one, or one GitHub has none for) shows
nothing, never a wrong number.

## The commits pages

*Commits* in the header (`/commits`) is the timeline of the commits a reader may see, newest first and grouped by day (UTC), in
numbered pages.

- The filter panel ([The dashboard](dashboard.md#the-filter-panel-of-the-list-pages)) has the product, the *Repository* and *Hide
  automation*. With a product chosen, the page lists its repositories, the most recently changed first, each opening its history.
- A product's own timeline is `/groups/{group}/commits`: only that product's repositories, merged into one list. Commits of different
  repositories share no parents, so a product is a timeline and a repository is a graph.
- A page holds 25, 50, 100 or 200 commits: 50 until the reader chooses.

### The commit navigator

A repository's history is `/repos/{owner}/{name}/commits`, a git graph like the desktop tools draw: one compact row per commit with
its graph lanes, its branch and tag labels, the subject, the author, the date and the hash.

- **Labels.** Every branch and tag held shows at its commit; the default branch is marked, and past three labels the rest are a count
  (*+N*). A branch with an open pull request carries the pull request beside its name.
- **Filters.** *Branch or tag*, *Author*, *Search* (the subject and the body, or the start of a hash) and *Hide automation*. A filtered
  page is a list without a graph.
- **Details.** Selecting a commit highlights its lane and opens a panel with the message, the author and committer, the exact time,
  its parents and children (each selects its commit), its labels and links to the commit on GitHub. The portal shows no diff: the
  panel links to GitHub's.
- **Pages.** Numbered pages of 25, 50, 100 or 200 rows, 100 until the reader chooses. The first page follows new commits as they
  arrive; a later page stays as it is and offers *New commits*.
- **Addresses.** The filters, the page and the selected commit are in the address, so a link opens the same view. `?sha=` with a hash
  (or its first 4 or more digits) opens the page holding that commit and selects it; a commit older than the stored history says so
  and links to GitHub.
- **Keyboard.** Up and down, or `j` and `k`, move the selection, across page ends too; Home and End go to the first and last row;
  Enter opens the panel and Escape closes it; `/` goes to the search field.
- Without JavaScript the page asked for is drawn by the server, and the pager's links page.

The API behind both is in [JSON API](api.md).
