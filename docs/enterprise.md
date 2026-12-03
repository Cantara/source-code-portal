---
title: "Enterprise"
description: "Point the portal at GitHub Enterprise, sign people in with Entra ID, and run the mode where each person reads with their own token."
group: Access
order: 22
---

# Enterprise

This page is for the operator of a portal that reads GitHub Enterprise (Server, or Cloud with data residency) or signs people in
with Microsoft Entra ID. It covers the `enterprise` section of `scp.yaml` and the enterprise mode, `scp enterprise`, in which each
person sees exactly what GitHub lets them read.

## The enterprise section

GitHub Enterprise Cloud with data residency (`<name>.ghe.com`) and some GitHub Enterprise Server setups have addresses the portal
cannot work out from the API base, and Entra ID's tokens carry other claims than a generic OpenID Connect provider's. Both are set in
the `enterprise` section, switched on with `enterprise.enabled: true`; without it the portal behaves as everywhere else in this
documentation, and `scp config check` refuses the section's addresses, sign-in settings and token key while it is off.

```yaml
github:
  sources:
    - id: ghe
      base_url: https://api.acme.ghe.com/              # REST, as for any source
      orgs: [acme]
      app: { id: 123456, private_key_file: /run/secrets/scp-app-key }
enterprise:
  enabled: true
  github:
    - source: ghe
      web_url: https://acme.ghe.com/                  # links to repositories and files in documents
      graphql_url: https://api.acme.ghe.com/graphql    # optional
  oidc:
    identity_claim: preferred_username                # Entra ID sends email only when the account has a mail attribute
    userinfo: false                                   # Entra ID's userinfo is on Microsoft Graph and adds no groups
```

## GitHub Enterprise addresses

An entry of `enterprise.github[]` names a source by its `github.sources[].id` (`source`, each source at most once) and gives it:

- `web_url`: the address of the links the portal builds to repositories and files. Required, https (http only on loopback), ending
  in `/`.
- `graphql_url`: where the GraphQL queries go (diff stats, the state of pull requests). Optional, https (http only on loopback).

REST stays on the source's `base_url` (see [Connect GitHub](github.md)).

- GitHub Enterprise Cloud: REST `https://api.<name>.ghe.com/`, GraphQL `https://api.<name>.ghe.com/graphql`, web
  `https://<name>.ghe.com/`.
- GitHub Enterprise Server: REST `https://<host>/api/v3/`, GraphQL `https://<host>/api/graphql`, web `https://<host>/`.

Without an `enterprise.github` entry a source keeps the derived ones: the web address is the base without `/api/v3/`, GraphQL is
beside the base.

## Entra ID

Register the portal as a web application (see [Sign-in and administrators](sign-in.md#sign-in-through-your-provider)) with the scopes
`openid email profile`. The issuer is `https://login.microsoftonline.com/<tenant-id>/v2.0`.

- `enterprise.oidc.identity_claim` is the claim that is matched against `auth.admin_emails` and shown as the viewer; it is `email`
  unless you set it. Entra ID sends `email` only when the account has a mail attribute, so use `preferred_username`.
- `enterprise.oidc.userinfo: false` never calls the provider's userinfo endpoint: the sign-in uses the ID token's claims only. Groups
  still come from `auth.oidc.groups_claim`.
- Entra ID sends no `email_verified`, so leave `auth.oidc.require_verified_email` off (with it on, `identity_claim` must stay
  `email`). With another identity claim there is no verified flag to ask for: make sure only your organisation's accounts can sign
  in, or name the administrators with `auth.admin_groups`.
- Groups arrive as object ids in `groups` once the registration's token configuration adds them, or use app roles and
  `auth.oidc.groups_claim: roles`; name those ids or roles in `access.private_groups` and `auth.admin_groups`.

Both keys need `auth.oidc.issuer`.

## The enterprise mode

`scp enterprise` serves GitHub Enterprise organisations to everyone who signs in through your OIDC provider, without an App, a
webhook or an administrator's rights on GitHub. Each person links a token of their own, and sees exactly what GitHub lets them read,
everywhere in the portal: the lists, the dashboard, search, the feeds, the documents, the badges, `llms.txt`, the event stream, the
tools and the assistant. Repository data is read once, with the token of one person who can read it, and shared by everyone who can.

With `people: true` on its sources the configuration is one of `scp enterprise`, which `scp serve` refuses, as `scp enterprise`
refuses any other:

- The sources have no credential of their own (no `app`, `token_file` or `credential`), and once one source is read with people's
  tokens every source must be.
- Sign-in through OIDC is required and implies `access.require_auth`: there is no public view.
- There is no webhook, no `auth.tokens` and no `access.private_groups`, and the proxy's identity headers are not read.
- Its store belongs to the mode: the other modes refuse it, as it refuses theirs.

Each person sees only the repositories their own tokens read, and nothing until they are read; until a person has linked a token
GitHub is asked nothing. Everyone signed in counts as a viewer of private repositories: their visits are never counted by
[Usage analytics](analytics.md) and their requests leave the `audit` log line. With no tokens configured, agents reach this mode
through the portal's pages only (see [Agents: MCP and WebMCP](agents.md)). An administrator's
[*Who sees what*](visibility.md#the-audience-of-each-product-and-repository) lists only the repositories their own tokens read, and a
save leaves the choices on the others as they are.

### Configure and run it

```yaml
store: {path: /var/lib/scp/scp.db}
server: {public_url: https://scp.example.org}
auth:
  session_key_file: /run/secrets/session
  oidc: {issuer: "https://login.microsoftonline.com/<tenant-id>/v2.0", client_id: <client-id>,
         client_secret_file: /run/secrets/oidc, scopes: [openid, email, profile]}
github:
  sources:
    - {id: ghe, base_url: "https://api.acme.ghe.com/", orgs: [acme]}   # no app, token_file or credential
catalog:
  groups:
    - {id: all, name: All, default_repo: handbook, match: [{catch_all: true}]}
enterprise:
  enabled: true
  token_key_file: /run/secrets/tokens        # at least 32 random bytes; keep it with the store's backups
  github: [{source: ghe, web_url: "https://acme.ghe.com/", people: true}]
  oidc: {identity_claim: preferred_username, userinfo: false}
```

- `enterprise.github[].people: true`: the source is read with its viewers' tokens.
- `enterprise.github[].login`: how a linked token's GitHub login is tied to the person, `managed` (the default) or `exact`; see step
  3 below. Only for a source with `people`.
- `enterprise.token_key_file`: the key the people's tokens are sealed with in the store, at least 32 bytes. Required with `people`,
  refused without.
- `enterprise.access.refresh` and `enterprise.access.max_age`: see [Access lists](#access-lists).

Run it with `scp enterprise -c scp.yaml` (the container: `scp enterprise` as the command). `scp config check` checks the same
configuration. The portal is ready before anyone has linked a token: it has no catalogue until then.

### What each person does

Once per organisation. The portal's page *Your GitHub access* (`/github`, the key icon in the header, and the empty dashboard's
link) walks them through it:

1. Open GitHub's form for a new fine-grained personal access token, which the page fills in: the name, the organisation as resource
   owner, 90 days, and the repository permissions *Contents*, *Metadata*, *Pull requests*, *Issues*, *Commit statuses* and *Checks*,
   all read-only.
2. Choose *All repositories* (internal repositories are only reached that way) and *Generate token*. An organisation that approves
   fine-grained tokens has to approve it first.
3. Paste it into the page and *Link*. The portal checks it with GitHub before it keeps it: GitHub accepts it, it reads the
   organisation, and it is the person's own: the account's public email is their identity claim, or its login is tied to the claim by
   `login` (`managed`: a managed user's login is the identity before its `@` with other characters as `-`, on some hosts followed by
   `_` and the enterprise's short code; `exact`: the login is the claim). A classic token is refused: it carries write scopes.

The token is sealed (AES-256-GCM, a key derived from `token_key_file`), never shown again, and only read with. The person's
repositories appear within a minute. The page shows when the token ends and warns 14 days before; a token GitHub refuses (expired,
revoked, or refused by the enterprise's network rules) reads nothing until a new one is linked. A new token replaces the one linked
for that organisation, and *Remove the token* takes it away with what it listed.

### Access lists

Each token's repositories are listed every `enterprise.access.refresh` (15 minutes, from 1 minute to 24 hours); a list older than
`enterprise.access.max_age` (1 hour, from the refresh to 168 hours), because GitHub could not be asked, counts for nothing: the
person then sees nothing until it is read again. A repository nobody linked can read any longer leaves the catalogue after two
listings.

### Network and rate limits

**Network.** An enterprise with IP conditions in its identity provider's Conditional Access applies them to personal access tokens:
the portal's outbound address must be allowed, or every token is refused (`unauthorized` on the page).

**Rate limits.** Each person's token has GitHub's 5,000 requests an hour, shared with whatever else they run. The portal spreads a
repository's reads over the people who can read it, choosing the token with the most left, and polls (see
[Connect GitHub](github.md#how-each-source-is-kept-fresh)): with few people and many repositories the first read takes longer.
