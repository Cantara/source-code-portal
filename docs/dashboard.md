---
title: "The dashboard"
description: "What the dashboard shows, how a reader sets it in Settings and how an administrator arranges it in the design mode or in scp.yaml."
group: The portal
order: 30
---

# The dashboard

The dashboard is the portal's landing page (`/`). This page tells a reader what each part of it says and where their own choices
are kept, and an administrator how to arrange it. The filter panel that the list pages share is described here too.

## What the dashboard shows

The dashboard shows signals, not every attribute of every repository. It is a list of elements, in this order until an administrator
changes it:

1. The [announcements](announcements.md), while there are any.
2. A telemetry row: the fleet's numbers.
3. A fleet map with every repository as one tile.
4. The products, as cards or a sortable table.
5. Beside the products, a side panel with the latest commits, the newest open pull requests and the newest open issues.

Which commits are a person's work, with AI or automation, and what a sweep is, are in
[Commits and the work that counts](commits.md).

A retired repository (archived, or deprecated by its owners) is not on the dashboard: it is listed in the [archive](archive.md).

## Telemetry

The telemetry row is one tile per signal. Point at a tile, focus it or tap it for a small card with what it counts and up to three of
its parts.

| Tile | What it says |
|---|---|
| *Commits by hand* | people's commits with no trace of an AI in the last 30 days, and how many people made them |
| *Commits with AI* | commits with an AI co-author or by a coding agent in the last 30 days, and the assistants named |
| *Commits by automation* | commits by CI, dependency and release bots in the last 30 days, and how many of them were in sweeps |
| *Active repositories* | the repositories changed in the last 30 days by the work that counts, of how many |
| *Findings* | the health findings of the fleet, and how many products need attention or are to watch |
| *Pull requests* | the open pull requests, how many wait for a review and how long the oldest has been idle; it links to `/pulls` |
| *Products* | the products by their health, and the repositories in no product |
| *In sync* | whether the catalogue is current: the share of repositories read from GitHub on time, and how many fail to update |

Each commit tile says whether its kind is in the work that counts. The *Pull requests* tile is there only while
[pull requests](pulls-and-issues.md) are switched on. The presentation page's strip shows the same signals
([The presentation page](present.md)).

## The fleet map

The fleet map draws every repository as one tile, grouped by product and coloured by its last change by a person (by the work that
counts, once a reader has chosen it), in the levels of [activity](health.md#activity). An administrator can colour it by
[health](health.md) instead. A tile's card names the repository and what its colour means.

## Products as cards or a table

A product is a group of repositories ([Products and groups](groups.md)). The switch above the products chooses cards or a table; a
reader's choice of cards or table is kept in a cookie.

People and agents work together, so the cards rank neither: each leads with the team's commits and says how many were by hand and how
many with AI. The cards and the telemetry count the commits with AI and name the assistants, the sparklines draw them at the foot of
each week, and the commit lists mark them. Each card says once what most of its repositories share (the licence, the language) and
shows only the exceptions; the members are listed on the product's page, and drawn as tiles on the card in the *Distilled* style.

The table has a row per product and sorts by any column: *Product*, *Repositories*, *Modules*, the commits of the last 30 days,
*Share with AI*, *By automation*, *People*, the last change, *Pull requests*, *Findings* and *Health*.

### How a card is drawn

A product card is made of parts: the score (a ring or a pill), the work (counts by kind with weekly bars, people against automation as
a bar, or one line), the people and the last change, the repositories changed last (in a line or as a list), a tile per repository,
the modules (each monorepo's tree, or a line each; the tree's rules are in [Modules](modules.md#where-readers-see-them)), the
findings (a list or chips) and what the members share. Four styles choose them:

| Style | Score | Work | People | Changed last | Repositories | Modules | Findings | Shared facts |
|---|---|---|---|---|---|---|---|---|
| *Full* (the default) | ring | counts and bars | shown | in a line | hidden | tree | list | shown |
| *Modules* | pill | counts and bars | shown | hidden | hidden | tree | hidden | shown |
| *Distilled* | pill | people against automation | hidden | as a list | tiles | a line each | chips | shown |
| *Compact* | pill | one line | hidden | hidden | hidden | a line each | chips | hidden |

Every style counts the findings it does not draw: chips end with *+N*, a hidden list leaves *N findings* in the footer (with the
footer hidden too, the card's header says *N findings*).

In the design mode an administrator picks the style for the products element and may draw any part otherwise (*Parts of the card*).
In Settings a reader picks a style of their own, which replaces the portal's until they choose *As the portal's default* again. The
card style is the dashboard's: on `/present` the products are tiles, and `card` is refused there.

### A card per module

A product with [modules](modules.md) has a switch in its card's header (two small buttons), *One card* or *A card per module*; the
reader's choice is kept per product in their browser. Chosen, the product spans the dashboard's width with a card for each module that
counts: its name (a link to its page), path, language, build tool and version, the package it publishes with its newest release, and
its links (the modules it uses, the ones using it, a bridge between languages). The commits on a module's card are its repository's,
the same on every card of that repository and said so: telling which commit belongs to which module would mean reading code, which the
portal never does. Nothing more is read from GitHub for these cards.

## The side panel

On a wide screen the latest commits, the pull requests and the issues are sections of a side panel at the right of the products. The
panel stays in place while the page scrolls and is as tall as the window below the header.

- Each section has its own scroll and reads more as its end nears (up to 10 pages more, then a link to its page: `/commits`, `/pulls`
  or `/issues`).
- Each section's header ends with a button that hides it; the others take its space (three open: a third each). With all three hidden
  the panel folds to a thin rail whose button brings them back.
- Drag the panel's left edge, or use the arrow keys on it, to set its width.
- The latest commits show the work that counts. Their label is a button that chooses the kinds they show instead (one at least);
  *Same as the work that counts* forgets that choice.
- The pull requests and the issues are the newest first, each with whose turn it is or where it stands
  ([Pull requests and issues](pulls-and-issues.md)). A switched-off feature's section is not there, and the others share the panel.

On a narrow screen there is no side panel: the sections follow the products, each still hiding by its button.

## Settings

*Settings* in the header (`/settings`) lets every reader choose how the portal looks to them. Each choice is kept at once in the
reader's browser, never on the server, and the pages follow it.

| Section | What you choose |
|---|---|
| *Work that counts* | any of *By hand*, *With AI* and *By automation* (maintenance: the bots and sweeps); all three until you choose, and one at least ([Commits and the work that counts](commits.md#the-work-that-counts)) |
| *Products* | *Cards* or *Table*, and the card style: *As the portal's default*, *Full*, *Modules*, *Distilled* or *Compact* |
| *Forks* | *Hidden* or *Shown*: whether you see the forks the configuration does not show by itself ([What the portal reads from a repository](repository-guide.md#licence-topics-forks-and-archived-repositories)) |
| *Page sizes* | 25, 50, 100 or 200 items a page for the commit timelines, the repository histories, the pull requests, the issues, the releases and the archive; *Default* forgets the choice |
| *Theme* | *System*, *Dark* or *Light* |

The choices are cookies of the portal's own, kept for a year, so the server draws the first page with them:

| Cookie | Keeps |
|---|---|
| `scp-work` | the work that counts |
| `scp-view-products` | the products as cards or a table |
| `scp-card` | the card style |
| `scp-module-cards` | the products shown as a card per module (the newest 50) |
| `scp-forks` | that forks are shown |
| `scp-per-<list>` | the page size of a list: `commits`, `history`, `pulls`, `issues`, `releases`, `archive` |
| `scp-latest-work` | the kinds of work the latest commits show |
| `scp-side-commits` | the side panel open or folded, and its width |
| `scp-side-sections` | the side panel's hidden sections |
| `scp-filters` | the filter panel of the list pages shown or hidden |
| `scp-announcements` | the announcements dismissed ([Announcements](announcements.md#what-a-reader-sees)) |

The theme is kept in the browser's local storage (`scp-theme`), not in a cookie. The presentation page keeps cookies of its own
([The presentation page](present.md#what-the-screen-remembers)).

## The filter panel of the list pages

The list pages (*Commits*, *Pull requests*, *Issues*, *Releases*, *Archive* and a repository's history) and the two pages that narrow
what they show (*Insights* and *Search*) have their filters in one panel at the left.

- Every choice is in view: a choice is one of several or a switch, never a menu. A long list (the products, the branches) scrolls
  inside its group.
- The states, variants, reasons and kinds show their counts. A choice that holds nothing is dimmed and cannot be picked.
- A choice is applied as it is made, and the browser's back button undoes it. A text field applies on Enter, on leaving the field and
  half a second after the last key.
- *Clear* returns to the unfiltered list. The page size (*Per page*) is in the panel too and is not a filter.
- The panel hides and shows with its button; the choice is kept for every list page. A reader who never chose has it open on a wide
  screen and folded on a narrow one.
- Without JavaScript the panel is a form with an *Apply* button.

## Layouts and the design mode

An administrator can arrange the page: *Design this page* on the dashboard opens the design mode, with the page's elements in a list
to add, move (the arrows, or drag them), set up and remove, beside a live preview.

| Element (`kind`) | Shows | Options |
|---|---|---|
| `announcements` | the [announcements](announcements.md) for this page while they last; nothing when there are none | none |
| `telemetry` | the telemetry row | none |
| `fleet-map` | the fleet map | `groups`; `color`: `activity` (the last change, the default) or `health` |
| `products` | the products | `groups`; `view`: `cards`, `table` or `tiles` (the presentation page's compact tiles); `card`: a `style` and `parts` |
| `latest-commits` | the newest commits of the work that counts | `count`, 1 to 50 |
| `pulls` | the newest open pull requests | `count`, 1 to 50 |
| `issues` | the newest open issues | `count`, 1 to 50 |
| `heading` | a heading and a line of text that divide the page, plain text only | `text` (required, at most 120 characters), `note` (at most 500) |

- `groups` chooses products by their ids, in your order (1 to 100); without it the element shows every product.
- The elements `latest-commits`, `pulls` and `issues` right after `products` are the side panel's sections.
- A layout names groups, never repositories; a viewer sees only the groups with repositories they may see.
- A layout has 1 to 50 elements and is at most 64 KiB.
- `view` is how the products are drawn until the reader switches. Changing it to table or tiles drops `card`.

The parts of a card, as `card.parts` names them and as *Parts of the card* shows them:

| Part | In the design mode | Values |
|---|---|---|
| `header` | *Score* | `ring`, `pill` |
| `work` | *Work* | `bars`, `ratio`, `line`, `hidden` |
| `people` | *People* | `shown`, `hidden` |
| `recent` | *Changed last* | `inline`, `list`, `hidden` |
| `members` | *Repositories* | `shown` (tiles), `hidden` |
| `modules` | *Modules* | `tree`, `line`, `hidden` |
| `exceptions` | *Findings* | `list`, `chips`, `hidden` |
| `footer` | *Shared facts* | `shown`, `hidden` |

*Save* keeps the layout for every viewer. *Discard changes* drops the draft, and *Done* leaves the design mode (it asks before
dropping unsaved changes). *Back to the layout in scp.yaml* (or *to the built-in layout* when the file has none) removes the saved
change. The presentation page has a layout and a design mode of its own
([The presentation page](present.md#its-design-mode)).

### Layouts in scp.yaml

A page's layout can also be set in `layouts:` in `scp.yaml`, by page (`dashboard` and `present`), each with `elements` as the design
mode saves them:

```yaml
layouts:
  dashboard:
    elements:
      - { kind: telemetry }
      - { kind: heading, text: Products with work this month }
      - { kind: products, groups: [payments, identity], card: { style: modules, parts: { recent: list } } }
      - { kind: latest-commits, count: 10 }
```

`scp config check` and the start refuse a `layouts:` that does not parse, with its path. The file is the base and a layout saved in
the design mode is a change to it: [The admin page](admin.md) tells how the two meet and how to download the file with the changes
written in.

### Where saved layouts are kept

Saved layouts (and announcements) live in the store, the SQLite file at `store.path`
([Upgrade, roll back and back up](upgrading.md#the-store)): they survive a restart or a crash, and a save is synced to disk before
it is acknowledged.

- Two administrators never overwrite each other: a save based on a layout someone else changed since is refused with an offer to load
  theirs (*Load the saved layout*).
- A layout that does not validate is not saved. A saved layout that no longer validates is not served: the layout in `scp.yaml`, else
  the built-in one, is shown, and `/api/v1/status` and the design mode say why.
- Resetting the store loses the layouts saved there and not yet written into `scp.yaml`.
- Only an upgrade from a release that kept them in files uses `layout.dir`
  ([Upgrade, roll back and back up](upgrading.md#settings-that-once-lived-in-files)).
