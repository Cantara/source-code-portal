---
title: "Search"
description: "What the portal's search finds, how to write a query with words, phrases, exclusions and filters, and how the header's search box works."
group: The portal
order: 39
---

# Search

The portal searches what it holds: repositories, products, modules, documents, dependencies, packages, commits, releases, pull
requests and issues. This page is for a reader: what is indexed, how to write a query, what a hit is and how the header's box
suggests. The endpoints a script calls are in the [JSON API](api.md).

## Where to search

- **The header's box.** `/` or Ctrl/⌘ K puts the cursor in it; Enter opens the hits on `/search`.
- **The page `/search`.** Its own form, the hits of the query and, before a search or when nothing was found, *How to search*, the
  query language in short. Both forms work without JavaScript.
- **Agents and the assistant** search with the tool `search` ([Agents: MCP and WebMCP](agents.md)).

Every search answers from the view of the person asking: a private repository's names, text and counts exist only for a viewer who
may see it ([Who sees what](visibility.md)).

## What is indexed

The search reads what the portal already holds, cleaned and bounded, and fetches nothing for it. It does not search source code.

| Kind | What is searched | A hit opens |
|---|---|---|
| `repo` | a repository's name and owner, its descriptor's title, its topics and the descriptor's tags, its descriptions, its languages, licence, lifecycle and owners, and its latest release | the repository's page |
| `group` | a product's name, id and description | the product's page |
| `doc` | the sections of the README and of the documents under `docs/`: the text between two headings (levels 1 to 3), with the document's title and the section's heading | the document at the section's heading |
| `dep` | a manifest: its own name and the names of its dependencies | the repository page's dependencies |
| `package` | a published package: its name, its newest version and registry | the repository page's packages |
| `module` | a module of a repository of several: its name, label, language, build tool, role and directory | the module's page |
| `commit` | a default-branch commit: its subject, the first 4 KiB of its body, its author's name and login | the commit in the repository's commit navigator |
| `release` | a release: its tag, title and the first line of its notes, and who published it | the repository's releases on `/releases` |
| `pull` | an open pull request: its title, author, branch and state | the repository's pull requests on `/pulls` |
| `issue` | an open issue: its title, labels, author, where it stands, its kind and milestone | the repository's issues on `/issues` |

A match in a name weighs more than one in a title, and a title more than body text. A repository or a product weighs more than a
document or a module, and a commit the least. Equal hits are ordered newest first.

Not indexed: the commits of other branches, commits older than the ones the portal keeps of a history
([Commits and the work that counts](commits.md)), a document hidden from the repository's list of documents, images, binary files
and source code. A document section is indexed up to 64 KiB of text. With [pull requests or issues](pulls-and-issues.md) switched
off, their kind is not there.

## How words match

- Upper and lower case are the same.
- A compound is found by the whole or by a part: `Acme-TypeLib`, `session_timeout` and `com.acme.sso` are found by the compound
  as written and by `acme`, `typelib`, `session` or `sso`. A name in camel case is also found by its words: `TypeLib` by `type` and
  `lib`.
- There is no stemming, so a word finds itself and not its other forms. The last word of a query also finds the words it starts, when
  it has two letters or more: `sess` finds `session`.
- A word of five letters or more that nothing holds is searched with one letter changed (`sesion` finds `session`). The page says
  which word it searched for instead.

## The query

| In the query | Finds |
|---|---|
| `session timeout` | every word, anywhere; the last word also as a prefix (`sess`) |
| `"session timeout"` | the words next to each other |
| `oauth -legacy` | without a word |
| `oauth OR saml` | either word |
| `in:doc` | one kind, or several comma-separated (`in:doc,commit`): `repo`, `group`, `doc`, `dep`, `package`, `module`, `commit`, `release`, `pull`, `issue` |
| `group:iam` | within a product, by its id |
| `repo:acme` | repositories whose address (`owner/name`) holds the word |
| `lang:java`, `topic:iam`, `lifecycle:production` | a repository's language, its topic or descriptor tag, its descriptor's lifecycle, each matched whole |
| `dep:slf4j` | repositories with a dependency whose name holds the word |
| `author:ann` | commits, releases, pull requests and issues by an author |
| `kind:ai` | commits of a kind of work: `hand`, `ai` or `automation`, several comma-separated ([Commits and the work that counts](commits.md)) |
| `before:2026-11-01`, `after:2026-10-01` | what is dated before or after a day: commits, releases, and pull requests and issues by their last update |

Words and filters combine: every word and every filter must hold. A query of filters alone is a query (`in:repo lang:java`). A
filter's value with a space goes in quotes: `author:"ann lee"`.

A query is at most 256 characters, 12 words and 8 filters. The search keeps the best 1,000 hits of a query. A query that cannot be
searched (too long, an `in:` that names no kind, a date that is not `2026-11-05`) is refused with the reason.

## The hits

`/search` shows the hits best first, 25 a page. Each hit has its kind, its repository, when it is dated, a title and a snippet of up
to 240 characters around the first match, with the matches marked. The filter panel at the left lists the kinds that have hits with
their counts (*Repositories*, *Modules*, *Groups*, *Documents*, *Dependencies*, *Packages*, *Commits*, *Pull requests*, *Issues*,
*Releases*); choosing one shows that kind alone.

When a word was searched with one letter changed, the page says so above the hits. When nothing is found, it shows *How to search*.

## The header's box

As you type, the box suggests up to 8 repositories, products and documents whose names or titles start with the words, from two
letters on. The arrow keys move through the suggestions, Enter opens the chosen one (or searches when none is chosen) and Escape
closes the list. The box is not shown on `/search`, which has its own form.

A browser can add the portal as a search engine: see [For search engines](search-engines.md).
