---
title: "Sign-in and administrators"
description: "Sign people in through your OpenID Connect provider, name the administrators, issue access tokens, or believe an authenticating proxy."
group: Access
order: 21
---

# Sign-in and administrators

This page is for the operator who decides how the portal knows its viewers. The portal signs people in itself through your
organisation's OpenID Connect provider (Entra ID, Google, Okta, Keycloak, Authentik, ...), lets scripts and people without the
provider in with access tokens, and can believe an authenticating proxy in front of it. What a known viewer then sees is in
[Who sees what](visibility.md).

Sign-in is off until `auth.session_key_file` is set. Without it nobody signs in; configured tokens still work as bearer credentials.

## Who the viewer is

Every request has one viewer, decided once by the server. Behind a proxy that names its users, all of these work together: a page
from the portal's web UI, then a token or a sign-in cookie, then the proxy's headers decide who the viewer is. A request with none of
them is the public. A credential that names nobody (a wrong token) is refused with 401, never served as anonymous.

## Sign in through your provider

Nothing about a user is stored: a sign-in is a cookie sealed with `auth.session_key_file`, so every instance with the same key file
accepts it. Replacing the key signs everyone out.

1. Make the key: `head -c 32 /dev/urandom | base64 > /run/secrets/scp-session-key` (keep it with the other secrets). It must hold at
   least 32 bytes.
2. Register the portal at the provider as a web application with the redirect URI `<server.public_url>/auth/callback` and the
   sign-out redirect `<server.public_url>/`; have it put the user's groups in a claim (`groups` unless you set `auth.oidc.groups_claim`).
3. Configure it:

```yaml
server:
  public_url: https://scp.example.org
access:
  private_groups: [engineering]
auth:
  session_key_file: /run/secrets/scp-session-key
  admin_emails: [ops@example.com]
  oidc:
    issuer: https://login.example.com
    client_id: source-code-portal
    client_secret_file: /run/secrets/scp-oidc-secret
    scopes: [openid, email, profile, groups]
  tokens:
    - { name: ci, secret_file: /run/secrets/scp-token-ci, groups: [engineering] }
```

- `auth.oidc.issuer` turns the provider on. It is an https address (http only on loopback) and needs `auth.session_key_file`,
  `auth.oidc.client_id` and `server.public_url`, since the redirect URI is under it.
- `auth.oidc.client_secret_file` may be left out: the portal is then a public client. The sign-in is the authorisation code flow
  with PKCE either way.
- `auth.oidc.scopes` must include `openid`. Add `groups` where your provider needs the scope to send the claim.
- The provider is discovered at the first sign-in. The email, the name and the groups come from the ID token; the provider's
  userinfo endpoint fills in what the token lacks. The provider's own tokens are not kept.
- Who may sign in is the provider's business (its application assignment). The portal admits every identity the provider signs in
  as a viewer, and grants more only by the lists under [Roles and administrators](#roles-and-administrators).

**Sign in** from the header's *Sign in*: `/signin` offers single sign-on and, when tokens are configured, a form that takes a token. A
failed attempt comes back to `/signin` with what went wrong. A sign-in at the provider may take up to 10 minutes, and brings the
viewer back to the page they came from. *Sign out* ends the portal's session and, when the provider has an end-session endpoint, the
provider's.

Entra ID sends other claims than a generic provider: its settings are in [Enterprise](enterprise.md#entra-id).

## Sessions

- A session lasts `auth.session_ttl` (12 hours unless you set it, from 5 minutes to 720 hours). One older than half its lifetime
  is sealed again when it is used, so an active reader stays signed in, for at most 7 days from the sign-in (or `auth.session_ttl`
  when that is longer). The provider is asked again then, so a person it has removed is let go.
- The cookie is `HttpOnly` and `SameSite=Lax`, and `Secure` when `server.public_url` is https.
- A session keeps only the groups that `access.private_groups` and `auth.admin_groups` name, 64 at most, so it fits in a cookie.
- From a browser, signing out and signing in with a token are accepted only from the portal's own pages.

## Roles and administrators

**Roles** follow from the configuration on every request: a member of `access.private_groups` sees private repositories; an
administrator (a verified email in `auth.admin_emails`, a member of `auth.admin_groups`, or a token with `admin: true`) sees them too
and the *Admin* page with the portal's status. A name or an address removed from a list loses the role at once, and an address added
to `auth.admin_emails` gains it at once. A group added to a list reaches a person at their next sign-in, since a session keeps only
the groups those lists named when it began. Group names are compared exactly; email addresses without regard to letter case.

Prefer `auth.admin_groups`: the provider's groups are its own statement. `auth.admin_emails` matches an address only when the
provider verified it. A provider that sends no `email_verified` claim is taken as verified unless `auth.oidc.require_verified_email`
is on, so with such a provider anyone who can register an address they do not own at it could match the list. Turn the key on where
the provider sends the claim; `scp serve` and `scp config check` warn while private repositories are served, the provider is
configured, `auth.admin_emails` is set and the key is off.

The header shows the viewer's name and how they signed in, with *Admin* for an administrator. What the Admin page holds is in
[The admin page](admin.md).

## Access tokens

**Tokens** are for API clients and agents: `Authorization: Bearer <token>` on any request reads as the token's groups (`curl -H
"Authorization: Bearer $(cat token)" https://scp.example.org/llms-full.txt`); a wrong token is refused with 401, never served as
anonymous. Remove a token from the configuration to revoke it, the sessions it opened included; a token's new secret also ends every
session the old one opened.

Each entry of `auth.tokens[]` has:

- `name`: 1 to 64 of `a-z`, `0-9` and `-`, unique. The viewer is `token:<name>`, which is what the log shows.
- `secret_file`: the file that holds the token's text, at least 32 characters.
- `groups`: the groups the token reads as, matched against `access.private_groups` and `auth.admin_groups`.
- `admin`: `true` makes the token an administrator's.
- `login`: the GitHub login of the person the token stands for, so the lists can offer that person's own work (see
  [Pull requests and issues](pulls-and-issues.md)).

A person without the provider signs in with a token at `/signin`. That form is offered when both a session key and a token are
configured. How agents use tokens is in [Agents: MCP and WebMCP](agents.md) and [JSON API](api.md).

## An authenticating proxy

An authenticating proxy in front of the public listener can name the viewer instead of, or beside, the portal's own sign-in:

```yaml
server:
  trusted_proxies: [10.0.0.0/8]
access:
  private_groups: [engineering]
```

Have the proxy pass the user in `X-Forwarded-User` and the groups in `X-Forwarded-Groups`, comma-separated (or name other headers
with `access.user_header` and `access.groups_header`). A user that holds an `@` is also taken as the viewer's email address, and so
can match `auth.admin_emails`.

The two headers are believed only from an address in `server.trusted_proxies` and dropped from any other, so **the proxy must remove
them from the client's request** before it sets its own: a proxy that passes them on lets anyone claim a user and groups.
`server.trusted_proxies` itself is in [Run the portal](running.md#behind-a-proxy).

- **Not believed at all.** Where viewers sign in with the portal and the proxy is trusted only for the client's address
  ([Usage analytics](analytics.md) needs it), set `access.proxy_identity: false`: the headers are then never believed, and a viewer
  is who signs in or shows a token. `scp serve` and `scp config check` warn about the combination of a trusted proxy, believed
  headers, private repositories and sign-in or tokens.
- **Wide ranges.** `scp serve` and `scp config check` warn when a range in `server.trusted_proxies` is wider than /24 (IPv4) or /64
  (IPv6) while private repositories are served on an address other than loopback: any host in it could claim any user.
- **Signing out.** A viewer named by the proxy signs out at the proxy; the header shows no *Sign out* for them.
- **Caches.** How answers to known viewers are kept out of shared caches is in the
  [Security model](security-model.md#what-the-portal-guarantees).

### Public and private on one address

Visitors without a session should reach the portal directly and see the public repositories, while signed-in users pass the
authenticating proxy. With Traefik and oauth2-proxy: one router sends ``Host(`scp.example.org`)`` to the portal, a higher-priority
router sends ``Host(`scp.example.org`) && (PathPrefix(`/oauth2`) || HeaderRegexp(`Cookie`, `(^|;\s*)_oauth2_proxy(_[0-9]+)?=`))`` to
oauth2-proxy, whose upstream is the portal. Let oauth2-proxy reach the portal over a network of its own and put only that network in
`server.trusted_proxies`, so identity headers that arrive through Traefik are dropped. Sign in at `/oauth2/start?rd=/`, sign out at
`/oauth2/sign_out?rd=/`.
