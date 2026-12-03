---
title: "The scp.yaml descriptor"
description: "The optional scp.yaml in a repository: where it goes, every field with its limits, an example, and what happens to a mistake."
group: Repositories
order: 53
---

# The scp.yaml descriptor

A repository can describe itself to the portal in an optional file, `scp.yaml`. This page is for repository owners: where the file
goes, every field it takes and what a mistake does. The descriptor changes what the repository's page displays; group membership
and access come from the portal's configuration ([Products and groups](groups.md), [Who sees what](visibility.md)).

It shares its name with the portal's configuration file ([Configuration reference](configuration.md)) but is a different file: this
one lives in a repository, the other with the person who runs the portal.

## Where the file goes

Place `scp.yaml` (or `scp.yml`, not both) in `.github/` or at the repository root; `.github/` wins when both exist. Both names in
the directory that wins is a problem (`descriptor.ambiguous`), and the repository then has no descriptor.

The file is read from the default branch: when it changes ([how soon](repository-guide.md#how-soon-a-change-shows)) and once a day.

## An example

```yaml
schema: 1
title: Acme Billing               # 1 to 120 characters; the page title
description: Invoices and payments # 1 to 500 characters; replaces the GitHub description on the page
lifecycle: production             # experimental | production | deprecated
owners: ["@acme/billing", "@ann"] # @user or @org/team, at most 20
tags: [java, invoicing]           # lower-case letters, digits and -, at most 20
links:                            # at most 20; title 1 to 80 characters, url https
  - { title: Runbook, url: "https://runbook.example.com/billing" }
modules:                          # what the build files cannot say of the modules
  demo: { role: samples }
```

## The fields

`schema: 1` is required: a file without it is refused. Every other field is optional.

| Field | Value | What it does |
|---|---|---|
| `schema` | `1` | says which version of the descriptor this is |
| `title` | text of 1 to 120 characters | the title of the repository's page, in place of its name |
| `description` | text of 1 to 500 characters | replaces the GitHub description on the page |
| `lifecycle` | `experimental`, `production` or `deprecated` | shown in the page's *About* card; `lifecycle:` in [search](search.md) filters on it. `deprecated` retires the repository: it has no [health](health.md) score, leaves its product and is listed on the *Archive* page ([Archive](archive.md)) |
| `owners` | a list of at most 20, each `@user` or `@org/team` | shown in the *About* card as written; the portal does not check them with GitHub |
| `tags` | a list of at most 20, each 1 to 63 characters of lower-case letters, digits and `-`, starting with a letter or a digit | shown in the *About* card; `topic:` in [search](search.md) matches them like the repository's topics |
| `links` | a list of at most 20, each `{title, url}`: a title of 1 to 80 characters and an `https` address | listed in the *About* card |
| `modules` | a mapping of at most 50 entries, a module's directory or a glob to `{role, uses}` | a module's role and the modules it uses that no build file names: [Modules](modules.md#what-the-repository-declares) |

`title` and `description` are text: quote a value that YAML would read as a number, a date or a boolean (`title: "2026"`). A value
given twice in `owners` or `tags` is kept once. A link's `url` must be `https` with a host and without a user name, and a link
takes no other key than `title` and `url`.

## Mistakes

A field with a wrong value is ignored and listed on the repository page as a problem with its location in the file (`/tags/2`), so
a mistake never hides the rest. An item past a list's limit is ignored with the rest of that list, the ones before it kept. A key
the portal does not know is listed as a problem (*unknown key, ignored*) and ignored.

Some files are refused as a whole, and the repository then has no descriptor:

- a file over 64 KiB, or one that is not UTF-8 or not valid YAML;
- more than one YAML document, or a document that is not a mapping;
- YAML anchors, aliases and merge keys, anywhere in the file;
- nesting deeper than 32 levels;
- `schema` missing or not `1`.

The reason a file was refused is in the repository's answer of the [JSON API](api.md) (`descriptor.problems`); the repository's
page shows the *About* card only for a descriptor that was taken.
