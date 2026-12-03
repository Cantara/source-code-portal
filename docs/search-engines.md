---
title: "For search engines"
description: "What the portal gives search engines and link previews: the sitemap, robots.txt, canonical addresses, JSON-LD and OpenSearch."
group: Reference
order: 63
---

# For search engines

The portal is a technical site: it gives search engines and link previews what they read, and nothing more. This page is for the
operator of a public portal and for anyone who reads its pages by machine: what every page carries, the sitemap, `robots.txt`,
OpenSearch, and the one key to set, `server.public_url`.

Which repositories and products are offered to search engines is an administrator's choice, on the admin page: see
[Who sees what](visibility.md).

## What every page carries

Every page is complete HTML from the server, readable without JavaScript, with its own title and description. An unknown page
answers with the status `404`.

- **Canonical addresses.** The pages of the catalogue carry their canonical address: the dashboard, the groups, the repositories
  with their documents, modules and commits, and the list pages (commits, releases, archive, insights, pull requests, issues). A
  repository's page address is its lower-case `/repos/{owner}/{name}`. Another casing shows the same page, whose canonical address is
  the lower-case one. The old address of a renamed or transferred repository answers `308` to the new one.
- **Link previews.** Every page carries Open Graph and X `summary` metadata: its title, its description and, where it has one, its
  canonical address, for the previews chat tools and sites draw.
- **Structured data.** Every page carries one JSON-LD graph, described below.
- **Not for search engines.** The pages of a viewer who sees private repositories say `noindex`, and so do the pages that are
  nobody's landing page: the search page, *Settings*, the admin page, sign-in, the assistant, the presentation page and
  *Your GitHub access*.

## JSON-LD

Each page describes itself in one JSON-LD `@graph` of Schema.org nodes:

| Page | Nodes |
|---|---|
| every page | the site as `WebSite`, with a `SearchAction` on `/search?q=` |
| the dashboard | the page as `CollectionPage` |
| a group | the page as `CollectionPage`, its main entity an `ItemList` of its repositories |
| a repository | the page as `WebPage` and the repository as `SoftwareSourceCode`: `codeRepository` (the repository on GitHub), `programmingLanguage`, `license` as an SPDX URL, `dateModified` from the newest commit, `version` from the latest release, `keywords` from its topics, and as `author` the owning GitHub account, an `Organization` |
| a module | the page as `WebPage` and the module as `SoftwareSourceCode` of its own (its folder on GitHub, its language and version), part of its repository's code |
| a document | the page as `WebPage` and the document as `TechArticle`, part of its repository's code |
| a list page (commits, releases, archive, insights, pull requests, issues) | the page as `WebPage` |

Each of these pages but the dashboard also carries a `BreadcrumbList`: the trail the page header shows, which is the pages above it
and never the way the reader came. A repository sits under the first of its groups in configuration order, and under the dashboard
when it is in none; its commits and documents sit under it.

## The sitemap

`GET /sitemap.xml` lists the home page, every group, every repository and every module's page of the public view that an
administrator offers to search engines (*Admin*, *Who sees what*), each with the date of its newest commit. A group's date is its
newest member's, the home page's the newest of all. The listing pages and the documents are reached from these and are not listed.
Past 50,000 addresses it is an index of `/sitemaps/1.xml`, `/sitemaps/2.xml`, ….

The sitemap is the public view for every reader, a signed-in one included: search engines never sign in, so a private repository is
never in it.

A repository or product an administrator does not offer to search engines is left out of the sitemap, and its pages answer
`X-Robots-Tag: noindex, nofollow` ([Who sees what](visibility.md)).

## robots.txt

`GET /robots.txt` names the sitemap, allows every page and keeps crawlers off `/api/` and the search pages:

```text
User-agent: *
Allow: /
Disallow: /api/
Disallow: /search

Sitemap: https://scp.example.org/sitemap.xml
```

On a portal that answers signed-in viewers only (`access.require_auth`), `robots.txt` disallows everything.

## OpenSearch

`GET /opensearch.xml` describes the portal's search for browsers, which offer to add the portal as a search engine; every page links
to it. It names the search page, `/search?q={searchTerms}`, and the same search as JSON, `/api/v1/search?q={searchTerms}`. What the
search finds is in [Search](search.md).

## Set `server.public_url`

`server.public_url` is the absolute base URL of the public listener (`http` or `https`, without a query):

```yaml
server:
  public_url: https://scp.example.org
```

The canonical addresses, the sitemap, `robots.txt`, `/opensearch.xml` and the JSON-LD use it for their addresses, and so do the
absolute links of `/llms.txt` ([Markdown, llms.txt and knowledge.yaml](markdown.md)). An `https` URL also turns on HSTS
(`Strict-Transport-Security: max-age=31536000`).

Without it, each of these is written with the address the request itself came to. That works on a portal reached under one name,
but then the sitemap, `robots.txt` and `/opensearch.xml` are not kept by any cache (`Cache-Control: no-store`), as the next reader may
ask under another name. Set the key on every public portal; running behind a proxy is in [Run the portal](running.md).

## Caching

With `server.public_url` set, `/sitemap.xml`, `robots.txt` and `/opensearch.xml` are cached by shared caches for an hour
(`Cache-Control: public, max-age=300, s-maxage=3600, stale-while-revalidate=86400`) and carry a strong `ETag`; send `If-None-Match` to
get `304 Not Modified`. The sitemap is built again when the data changes or an administrator changes what is offered.
