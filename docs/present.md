---
title: "The presentation page"
description: "The portal on a tablet, a desk monitor or a wall: what /present shows, its profiles, how it stays current, and how to set up a screen."
group: The portal
order: 31
---

# The presentation page

`/present` is the presentation page for a tablet or a screen beside the team: the fleet's numbers, every repository's health, the
products as tiles and the newest commits on one screen that never scrolls. This page is for whoever sets up such a screen and for the
administrator who arranges it.

## What the screen shows

- **A strip** across the top with the portal's name and the same signals as the [dashboard's telemetry](dashboard.md#telemetry), each
  as an icon and its value.
- **The fleet's health**: every repository as one square, clustered by product and coloured by its [health](health.md) level. A tap on
  a square names its repository and its product.
- **The products as tiles.** A product at watch or attention gets a wide tile with its findings; the good ones take a line each and
  fold into "N more good" when they do not fit. A product at attention never folds.
- **A side column** at the right with the latest commits, the pull requests and the issues.
- **The [announcements](announcements.md)** for this page, below the strip, while there are any.

The page has no header, search box or Settings. It follows the reader's theme; a screen told it is on a wall is dark unless the reader
chose. Search engines are told not to index it.

## How current it is

The page follows the portal's event stream and shows new data within seconds. The strip ends with how current it is, at all times, as
a word and a colour:

| Word | When |
|---|---|
| *Live* | the event stream is open |
| *Polling* | the stream is closed and the page asks for new data every 30 seconds |
| *Stale* | the stream is closed and there has been no new data for 2 minutes |
| *Offline* | no new data for 10 minutes, or at once while the portal cannot be reached: the page shows the last data that loaded |

## Profiles

The page knows the kind of screen it is on, its *profile*:

| Profile | The screen | The side column |
|---|---|---|
| *Handheld portrait* | a tablet held upright (narrower than 1100 pixels) | below the rest |
| *Handheld landscape* | a tablet on its side, up to 1600 pixels wide | 30% of the screen |
| *Desk* | a wider monitor, or a window on half of one | 60%: the commit log takes most of it |
| *Wall* | a screen read from across a room | 30% |

A wall has a desk's pixels, so tell the screen once: `/present?profile=wall`, or *On a wall* in its controls; `?profile=auto` forgets
it. The controls show the profile.

## The side column

The right side column holds the latest commits, the pull requests and the issues, each with its own scroll and a button that hides it;
the others take its space, and with all three hidden the column folds to a thin rail that brings them back. Each screen remembers its
own choice.

- The latest commits read older ones as you scroll to their end. A minute untouched, the list goes back to the newest. Its label
  chooses the kinds of work it shows, as on the dashboard.
- Drag the side column's edge (or use the arrow keys on it) to make it wider, from 20% up to 60% of the screen; the device remembers
  it for each profile, so a width dragged on the desk leaves the tablet's alone, and a double tap brings back the profile's own.
- The left side then keeps what matters most: the products that need a look and how current the page is stay, the people and the
  counts give way first; the products then fold the good ones, then shrink and fold the mildest to watch.
- A switched-off feature's section is not there ([Pull requests and issues](pulls-and-issues.md#switching-them-off)).

## One screen per team

The address chooses what a screen shows, so each screen is a bookmark:

| Address | Does |
|---|---|
| `/present?groups=payments,identity` | keeps to those products |
| `/present?work=hand,ai` | fixes [the work that counts](commits.md#the-work-that-counts) |
| `/present?profile=wall` | tells the screen it is on a wall |
| `/present?profile=auto` | forgets that |

## What keeps it going

- **Awake.** The page keeps the screen awake while it is visible, where the browser has a wake lock. Safari grants it after the first
  tap.
- **Reloads.** The page reloads for a new release and once an hour, never while the portal cannot be reached and never while the
  design mode is open.
- **Burn-in.** The page shifts a pixel or two every 10 minutes against burn-in.

## Its controls

A tap or a key shows the page's controls at the bottom for a few seconds: the profile and the window's size, *On a wall* (or *Not a
wall*), *Dashboard* (back to it), *Theme*, *Full screen* where the browser has it and, for an administrator, *Design this page*.

## Its design mode

An administrator designs the page as the dashboard ([Layouts and the design mode](dashboard.md#layouts-and-the-design-mode)), with
the draft drawn in the page's frame. It is a layout of its own, the page `present`, saved in the store or set in `scp.yaml`:

```yaml
layouts:
  present:
    elements:
      - { kind: telemetry }
      - { kind: announcements }
      - { kind: fleet-map, color: health }
      - { kind: products, view: tiles }
      - { kind: latest-commits, count: 30 }
      - { kind: pulls, count: 8 }
      - { kind: issues, count: 8 }
```

That is the built-in layout. The elements `latest-commits`, `pulls` and `issues` are the side column's sections, in the layout's
order. The products are tiles here whatever the reader chose on the dashboard, and a `card` on this page is refused.

## Installing it as an app

On an iPad, *Share*, *Add to Home Screen* opens it full screen without the browser (the page's web app manifest starts at `/present`).
Turn off auto-lock or rely on the page's wake lock, which Safari grants after the first tap.

## A screen behind sign-in

With `access.require_auth` ([Who sees what](visibility.md)), sign in once on the tablet: through single sign-on, or on `/signin` with a
token of its own from `auth.tokens` ([Sign-in and administrators](sign-in.md)). A screen is not a person: give it a name such as
`wall-payments` and only the groups it should show. The page reloads every hour, which renews the session within `auth.session_ttl`.

## What the screen remembers

The screen's choices are cookies in its browser, kept for a year, apart from the dashboard's:

| Cookie | Keeps |
|---|---|
| `scp-present-wall` | that this screen is on a wall |
| `scp-present-profile` | the profile the page last found, so the next load draws that profile's column at once |
| `scp-present-column` | the side column's width, per profile |
| `scp-present-sections` | the side column's hidden sections |

The kinds of work the latest commits show (`scp-latest-work`) and the theme are shared with the dashboard
([Settings](dashboard.md#settings)).
