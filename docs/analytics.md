---
title: "Usage analytics"
description: "Count the visits to your portal in Plausible Analytics: the two keys, what is sent to Plausible and which visitors are counted."
group: The portal
order: 43
---

# Usage analytics

The portal can count its visits in Plausible Analytics, its service or one you host. One key turns it on, and nothing is counted
without it. This page is for the operator: the keys, what leaves the portal and who is counted.

## Setup

```yaml
web:
  plausible_domain: scp.example.org   # the site as you added it in Plausible
  # plausible_endpoint: https://plausible.example.org/api/event   # only for a self-hosted Plausible
```

In Plausible add the site, choose **NPM** as the installation method (the tracker is `@plausible-analytics/tracker`, already part of
the portal's scripts: there is nothing to install or paste), set the key and restart the portal, and open the portal as a visitor
who is not signed in; "I've installed it" finds the tracker after the first page view.

- `web.plausible_domain` is the site as Plausible knows it: a host name, optionally with a path. Empty (the default): no tracker is
  loaded and nothing is counted.
- `web.plausible_endpoint` is where the portal forwards the events, `https://plausible.io/api/event` by default. Set it only for a
  self-hosted Plausible: an absolute `https` address without credentials, query or fragment (`http` only on loopback). It needs
  `web.plausible_domain`.

`scp config check` refuses a domain that is no host name, an endpoint that is not such an address, and an endpoint without a domain.

**The site check.** Plausible's installation check looks for a script tag, and the tracker is part of the portal's scripts, so it
can show "we detected an issue with your site's cache" until the first page view arrives; it clears then.

## Data sent to Plausible

The tracker posts to the portal itself (`/_v/m`), and the portal forwards each event to Plausible with the visitor's browser and
address and nothing else, no cookie or token. The pages load no script from another host and the page policy is unchanged; the
portal needs to reach the endpoint.

A page's address goes without its query: a search or a filter's login stays with the portal. The campaign's parameters stay
(`utm_*`, `ref`, `source` and `via`).

A reverse proxy must send the visitor's address (`server.trusted_proxies` names the proxies whose `X-Forwarded-For` is believed), or
every visit is the proxy's. Trusting a proxy also makes the portal believe its identity headers: see `access.proxy_identity` in
[Sign-in and administrators](sign-in.md).

`/_v/m` answers before sign-in, also with `access.require_auth`, so the sign-in page is counted too. It refuses a request another
site made, one without a body or with more than 8 KiB, and more than 16 at a time.

## Counted visitors

- **Counted.** Pages, for visitors who see no private repository.
- **Never counted.** A viewer who sees private repositories (an administrator included), so no private repository's name goes to
  Plausible, and the presentation page (`/present`), which reloads itself on a wall. So a portal whose every visitor signs in and
  sees private repositories is not counted at all, which is the point. A signed-in viewer who sees only what everyone sees is
  counted as any visitor.
- **Off.** Custom events, outbound links, downloads and forms.
- **Opting out.** A visitor can opt out with `localStorage.plausible_ignore = "true"`.
