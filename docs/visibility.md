---
title: "Who sees what"
description: "Show private repositories to some people only, close the public view, and choose in Admin who sees each product and repository."
group: Access
order: 20
---

# Who sees what

This page is for the operator and the administrators who decide what each visitor may see. It covers private repositories
(`include_private`, `access.private_groups`), a portal with no public view (`access.require_auth`) and the administrators' *Who sees
what*, where each product and repository is shown to everyone, only to viewers who see private repositories (*Signed in*) or to no
one, and offered to search engines or not.

## Private repositories

The portal can show private and internal repositories to some people and keep them from everyone else. It learns who someone is from
its own sign-in or from your authenticating proxy (oauth2-proxy, an OIDC ingress, an SSO gateway), which it believes; both are in
[Sign-in and administrators](sign-in.md).

1. Give the credential access: a GitHub App installed on the repositories (its *Contents* and *Metadata* read permissions cover private
   ones), or a token that can read them. See [Connect GitHub](github.md).
2. Set `include_private: true` on the source, and the permitted groups in `access.private_groups`:

```yaml
access:
  private_groups: [engineering]       # or ["*"] for every authenticated user
github:
  sources:
    - { id: github, orgs: [acme], app: { id: 123456, private_key_file: /run/secrets/scp-app.pem }, include_private: true }
```

3. Give the portal a way to know the viewer: [sign-in through your provider](sign-in.md#sign-in-through-your-provider),
   [access tokens](sign-in.md#access-tokens) or [an authenticating proxy](sign-in.md#an-authenticating-proxy).

A request whose user is in one of `access.private_groups` sees everything; any other request sees the public repositories only, on
every page, in the API, badges, `/llms.txt` and the Markdown answers. An administrator sees the private repositories too. Group names
are compared exactly, letter case included.

A product with no repository a viewer can see does not exist for that viewer: see [Products and groups](groups.md#a-group-with-no-visible-member). Images in a
private repository's documents come through the portal's image proxy, which answers only viewers who see the repository. A
repository page marks a private or internal repository *Private* or *Internal*.

`scp config check` refuses `include_private` without `access.private_groups` and a way to know the viewer: `server.trusted_proxies`
(with the proxy's identity believed), sign-in or `auth.tokens`. The whole of what the portal guarantees for private repositories, and
what you provide, is in the [Security model](security-model.md).

The portal knows one boundary: private or not. Everyone who sees private repositories sees all of them. Where each person must see
only what GitHub lets them read, run [the enterprise mode](enterprise.md#the-enterprise-mode).

## No public view

For a portal whose repositories are nearly all private, set `access.require_auth: true`: there is no public view, and every page, API
answer, badge, image, Markdown and `llms`/KCP file, the sitemap and the event stream answer only an identified viewer (the proxy's
headers, a session or a token). An anonymous request is refused, and a browser is sent to sign in and back to the page it asked for;
the few addresses that stay open are listed in the [Security model](security-model.md#what-the-portal-guarantees). Badges then show
in a README only to readers signed in to the portal.

`scp config check` refuses `access.require_auth` without a way to know the viewer (`server.trusted_proxies`, sign-in or
`auth.tokens`).

## The audience of each product and repository

An administrator chooses, in *Admin*, section *Who sees what* (`/admin#visibility`), who sees each product and repository in the
portal, and whether search engines such as Google are offered what everyone sees. The card lists every catalogued repository under its
products, private ones included, with three choices each:

- ***Everyone.*** The public sees it. Its switch says whether search engines are offered it (see [Search engines](#search-engines)).
- ***Signed in.*** Only viewers who see private repositories (by `access.*`) see it: for work too early to promote. To everyone else it
  does not exist: its address answers 404 and no page, list, feed, search hit, badge, `llms.txt`, sitemap entry or answer to an agent
  names it. A viewer who sees it sees it marked *Not public*.
- ***No one.*** Nobody sees it, you included: for repositories that should have been archived on GitHub.

Whatever you choose, the portal keeps reading every repository from GitHub, webhook events included, so a repository you show again is
back at once with everything that happened meanwhile.

This is not the access control of private repositories: they are private by `access.*`, and the card only narrows who sees a
repository. It is not `github.sources[].exclude` either: `exclude` keeps a repository out of the catalogue, so it is never read and its
events are dropped, while *No one* keeps it read and hidden.

### Where a choice comes from

A repository's own choice wins; then the first rule whose pattern matches its address; then its products (a repository in two
products takes the wider audience; a product with no choice counts as everyone); then the default, everyone and offered to search
engines. Where two of its products share the widest audience, it is offered to search engines when either of them is. Each row says
where its audience comes from, and a choice made on a repository can be undone with *inherit* (on a product: *use the default*).

**Private on GitHub.** GitHub's private flag is a ceiling. A repository private or internal on GitHub is never shown to everyone: it
is *Signed in* unless you choose *No one*, and its *Everyone* choice is locked.

**By address.** A choice is kept by `owner/name`. Renamed on GitHub, a repository takes its audience from rules and products again,
and the card lists the old address under *Chosen, but not in the catalogue now* until you *forget* it.

### Rules for repositories that arrive later

New repositories arrive, so rules, folded under *Rules for repositories that arrive later*, set the audience of every repository
whose address matches (RE2, matched against `owner/name`, not anchored, not case-sensitive: `^acme/mcp-` takes every repository of
`acme` that starts with `mcp-`). Each rule says how many repositories it matches now. A rule wins over a product, a repository's own
choice over a rule, and of two rules that match the first wins. There are at most 50 rules, each pattern at most 256 characters, and
at most 4,000 products and 4,000 repositories with a choice of their own.

### Search engines

The switch on an item everyone sees says whether search engines are offered it: on, it is in `/sitemap.xml`; off, it is left out and
its pages answer `X-Robots-Tag: noindex, nofollow` (the page, its documents and history, the Markdown answers), while the portal still
shows it to everyone. An item not everyone sees is never offered. A product's own page follows the product's own choice.

Submit `/sitemap.xml` to Search Console as usual. `/sitemap.xml` lists the public view for every reader, you signed in included. A
page a search engine already holds is dropped after it fetches the page again and reads the `noindex` (days, not minutes); there is no
`robots.txt` rule on purpose, which would stop it from reading it. The sitemap and the rest of what search engines read are in
[For search engines](search-engines.md).

### Working in the card

- **Several at once.** Tick the rows and choose for all of them in the bar that appears; the chips above the list show only one
  audience (*Everyone*, *Signed in*, *No one*), the ones *Private on GitHub*, the ones *Kept from search engines* or the *Changed*
  ones.
- **Saving.** A change is a draft that the card previews; the bar at the bottom counts the unsaved changes and offers *Discard*.
  *Review and save* lists them by what they do (hidden from everyone, leaving the public view, back in view, search engines) and says
  in words when five or more items come back into the public view or the sitemap. After a save, *Undo* puts the choices back as they
  were. A save made while someone else saved is refused: reload to see theirs.
- **Read-only.** A portal without a store shows the card read-only.

## In scp.yaml

The choices can be set in `visibility:` in `scp.yaml`: `groups` by product id, `repos` by `owner/name`, and `rules` in order. An
`audience` is `everyone`, `signed-in` or `no-one`; `search` is on unless it says `false`.

```yaml
visibility:
  groups:
    data-collector: {audience: no-one}
  repos:
    acme/aipp: {audience: everyone, search: false}   # search is on unless it says false
  rules:
    - {pattern: "^acme/mcp-", audience: signed-in}
```

The file is the base. What is chosen in Admin is kept in the store as changes to it (the document `visibility`, saved before it is
acknowledged), and each row says *set in scp.yaml*, *set here* or *changed here* with *reset to scp.yaml* as the way back to the
file. How the file and the store combine, and the download of `scp.yaml` with the changes written in, are in [The admin
page](admin.md#scpyaml-as-the-base-of-what-administrators-change). `scp config check` and the start refuse a `visibility:` that
does not parse, with its path.

`/api/v1/status` counts the repositories no one sees (`snapshot.parked`) and the public ones only viewers who see private
repositories see (`snapshot.signedIn`).

Upgrading from 2.2.19, the parked repositories become *No one* and the search engine list becomes *Everyone* with search engines off;
the old lists stay in the store, so 2.2.19 still reads them after a rollback.
