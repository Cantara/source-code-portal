# Documentation site

The site at <https://cantara.github.io/source-code-portal/>, built with [krantho](https://krantho.com) and Next.js to
static files: a landing page, and the documentation under `/docs/`. It is apart from the portal's own web UI (`web/`),
which it never changes; it reads `docs/`, the changelog and the Guide's screenshots.

| Address | Page | Source |
|---|---|---|
| `/` | The landing page | `content/landing/home.md`, `app/page.tsx` |
| `/docs/` | The documentation's home page | `../docs/README.md` |
| `/docs/<file name>/` | A documentation page | `../docs/<file name>.md` |

## The documentation

The pages are the markdown files in [docs/](../docs/README.md), one page per part of the portal. The files read the
same on GitHub, in the portal and on the site; links between them become links between pages, and every heading gets
the id GitHub gives it, so `configuration.md#keys` leads to the same place everywhere. Each file starts with
frontmatter that the site reads:

```yaml
---
title: "Connect GitHub"
description: "One sentence: the page's summary for search engines and link previews."
group: Set up            # the sidebar group
order: 11                # the page's place in the documentation; a group stands where its first page does
---
```

A new page is a new file with that frontmatter; nothing else lists the pages. Keep one home per fact: a page explains
what it owns and links to the page that owns the rest.

A picture goes in `docs/images/` and is shown with an image link, `![The dashboard](images/dashboard-dark.png)`.
The build copies the folder to `public/images/` and makes AVIF and WebP copies at several widths, so the site shows
it through `<picture>`. Code blocks are coloured as GitHub colours them and get a copy button; a comment
`<!-- label: ... -->` right before a block labels it.

## The landing page

`content/landing/home.md` holds it. Its frontmatter is the hero (`eyebrow`, `headline`, `subline` and the two
buttons). Each `##` section is a row below it, in the order of `sections` in `krantho.collections.ts`, and a section
missing from that list is not shown. How a section is laid out follows from what it holds (`app/page.tsx`):

- text and code blocks: the text beside the code;
- `###` headings: the text over the width, then a column per heading;
- a section named in `figureOf`: the text beside a picture of the portal (`components/shot.tsx`);
- a pair named in `pairOf`: two sections side by side.

`{version}` in the page is the newest release, read from the first version heading of `../CHANGELOG.md`, so a
release needs no edit here. The pictures are the screenshots of the portal's Guide (`../web/public/guide/`, a made-up
catalogue, in both themes), copied into the built site by `copy-shots.mjs`; the stylesheet shows the one of the theme the
reader picked.

## Layout and themes

`app/globals.css` starts with the tokens, and says which viewports the layout is made for: phones (the sidebar behind
the menu button, the header's links on a row of their own), tablets, laptops (the page's contents beside it from
1344 px) and large screens (the type grows from 1920 px, so 4K and 5K windows show the same page, larger).

The header's switch picks the theme: as the system says, light or dark. The choice is kept in the browser
(`localStorage`) and applied before the page is painted (`components/theme-switch.tsx`).

## Logo and icon

Cantara's mark in the header is traced from Cantara's GitHub avatar into two inks, `public/cantara-mark-paths.svg`.
The header draws each ink with `<use>`, coloured by `--cantara-red` and `--cantara-maroon` in `globals.css`, once for
light and once for dark. The icons are drawn from the same traces; their sources are in `icons/` (`icon.svg` for the
browser tab and `public/favicon.ico`, `icon-full.svg` for a phone's home screen, `icon-maskable.svg` for Android).

A link to the site shows a card where it is shared (Slack, LinkedIn, X, Teams): `public/og.png`, 1200 × 630, rendered
in a browser from `icons/og.html`. Every page names it in its Open Graph and X tags (`lib/share.ts`), with the page's
own title, description and address. Render it again when the headline changes.

## Build

Node 26 and pnpm (the version in `package.json`):

```bash
cd site
pnpm install
pnpm dev                 # http://localhost:3000
pnpm build               # the site, in out/
```

`KRANTHO_SITE_BASE_URL=https://cantara.github.io/source-code-portal pnpm build` builds it as Pages serves it, under
`/source-code-portal`. A link to a page or a heading that does not exist fails `node check-links.mjs` after the build.

## Publish

`.github/workflows/pages.yml` builds the site on a pull request that changes `docs/`, `site/`, the changelog or the
Guide's screenshots, and builds and publishes it to GitHub Pages when they change on `main`. The repository's Pages
setting publishes from GitHub Actions, and only `main` may deploy.
