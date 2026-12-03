---
title: "A theme for your deployment"
description: "Give a deployment its own colours, logo, favicon and name with web.theme_dir and web.product_name, without rebuilding the portal."
group: The portal
order: 42
---

# A theme for your deployment

A deployment can look like its owner's without rebuilding anything: the release binary, the web bundle and the image stay the signed
ones, and the deployment's own repository holds only its configuration and its look. This page is for the operator: the two keys, the
files, the colour tokens a theme may set and what the portal checks.

## The two keys

```yaml
web:
  theme_dir: /srv/scp/theme        # theme.css, logo.svg, favicon.svg: each optional
  product_name: Acme Code          # instead of "Source Code Portal"
```

Both are empty by default: without them nothing changes, and the portal has its built-in look and name.

## The files

```text
acme-portal/               the deployment's repository (not a copy of this one)
├── scp.yaml               github.sources, catalog.groups, web.theme_dir, web.product_name, ...
├── theme/
│   ├── theme.css          sets the colour tokens below
│   ├── logo.svg           shown in the header instead of the portal's mark
│   └── favicon.svg        the tab's icon (and the presentation page's app icon)
└── compose.yaml           the release image, the files mounted read-only (Production setup)
```

Mount the directory beside the configuration, as the [production setup](production.md) does for `scp.yaml` and the secrets, and
upgrading is a new image tag. To ship one artifact instead, start from the release image and copy the files in:
`FROM ghcr.io/cantara/source-code-portal:<version>`, then `COPY theme /theme` and `COPY scp.yaml /etc/scp/scp.yaml` and set
`web.theme_dir: /theme`.

## What is served

The portal serves the directory's stylesheets and pictures (`.css`, `.svg`, `.png`, `.jpg`, `.webp`, `.ico`) under `/theme/`, also to
a visitor who has not signed in (the sign-in page needs its theme); never a listing, a hidden file, a script or anything outside the
directory (a symbolic link out of it is refused). `theme.css` may be 128 KiB at most, other files 1 MiB.

The content security policy is the portal's own: a stylesheet and pictures from the portal itself, no font and no address on another
host (a theme uses the system fonts). A script inside an SVG never runs.

## Read at the start

Each address the pages use carries a hash of the file, so a changed file is a new address; the portal reads the files when it starts,
so restart it after a change.

`scp config check` and the start tell a directory that is missing, a `theme.css` that is too big or not UTF-8, a logo or favicon
that is too big, and a name that is too long ([Configuration reference](configuration.md)).

## The tokens

`theme.css` sets the colour tokens, which every page draws with; it does not restyle components. Set each token in `:root:not(.dark)`
for the light theme and in `.dark` for the dark one: the theme comes after the portal's own stylesheet, so a token set in plain
`:root` would win in dark as well.

| Tokens | What they paint |
|---|---|
| `--background`, `--foreground`, `--card`, `--card-foreground`, `--popover`, `--popover-foreground` | the page, its text, cards and menus |
| `--primary`, `--primary-foreground`, `--ring` | the brand colour: the active navigation, links' accents, buttons and the focus ring |
| `--secondary`, `--muted`, `--accent` (each with `-foreground`; `--muted-foreground` is the quiet text), `--border`, `--input` | quiet surfaces, the active filter chip, lines and form fields |
| `--glow`, `--grid`, `--radius` | the glow behind the mark, the faint grid, the corner radius |
| `--active`, `--recent`, `--quiet`, `--dormant`, `--archived`, `--ai`, `--danger`, `--destructive` (and their `-fg`, where a token has one) | the signals of the guide: activity levels, the work with AI, danger. They carry meaning: change them only to colours that keep the same reading and a contrast of 4.5:1 on the card |
| `--announce-*`, `--diff-add`, `--diff-del`, `--lane-0` to `--lane-5` | the announcements' tones, a commit's added and removed lines, the commit graph's lanes |

```css
/* theme/theme.css: a sample */
:root:not(.dark) { --primary: oklch(0.5 0.17 150); --primary-foreground: oklch(0.99 0 0); --ring: oklch(0.55 0.17 150); }
.dark            { --primary: oklch(0.8 0.16 150); --primary-foreground: oklch(0.15 0.03 150); --ring: oklch(0.8 0.16 150); }
:root            { --radius: 0.25rem; }
```

## The name

`web.product_name` is in the pages' titles, the header, the presentation page's brand, the link previews and the app manifest. It is
at most 60 characters, without control characters. The guide, the assistant and the texts for agents keep the product's name, which
they describe.

## Check it

Look at the dashboard, a repository page and `/present` in both themes (the theme menu in the header), and run a contrast check on
what you changed; the health and activity colours are judged by eye on the fleet map.
