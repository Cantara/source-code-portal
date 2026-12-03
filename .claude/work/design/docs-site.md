# The documentation and its site (DS1)

Built. The user documentation is `docs/`, one Markdown page per part of the portal, and `site/` publishes it with a landing page
as static files on GitHub Pages. The site is apart from the portal: nothing under `web/` or in the Go code knows it.

## The pages (`docs/`)

- **One page per part, one home per fact.** A page explains what it owns and links to the page that owns the rest
  (`configuration.md` is the one table of every key; `github.md` holds the prerequisites table between its markers, which
  `TestPrerequisitesDocumented` reads). `docs/README.md` is the index.
- **Flat, under 50 files.** The portal reads up to 50 documents under a repository's `docs/`, this repository's included, so the
  pages stay in one directory and below that count.
- **Frontmatter** on every page: `title`, `description` (at most 160 characters), `group` (Start, Set up, Access, The portal,
  Repositories, Reference) and `order`. The site's sidebar is built from it; nothing else lists the pages.
- **Form.** British English, sentence-case headings without numbers, each a noun phrase that names its subject ("Rate limits",
  not a clause that starts with what, how or who; a UI label that is such a clause is quoted as the label), relative links
  between pages (`page.md#heading`, GitHub's heading ids), full GitHub addresses for files outside `docs/`, made-up names in
  examples, no dashes as punctuation. The text says what a part is and how it works; it does not sell (owner, P-154).
- **Three names are kept** because released portals link to them: `operator-guide.md` (now the path through the set-up pages; its
  heading `1. Connect GitHub` keeps the anchor the admin page uses), `production.md` and `repository-guide.md`.

## The site (`site/`)

A Next.js static export (`output: 'export'`, trailing slashes) with krantho's static packages (`@krantho/static`, filesystem
persistence, no database, Studio or API):

- `krantho.config.ts`, `krantho.collections.ts`: the collection `docs` (directory `../docs`, `README.md` as the index, path
  `/docs/:slug/`) and the singleton `landing` (`content/landing/home.md`), whose `##` sections are the rows of `/` in the order of
  the section contract.
- `lib/krantho.ts` (the loader, `docLinks`: the sidebar from `group` and `order`), `lib/html.ts` (GitHub's heading ids, the table
  of contents, code coloured with shiki), `lib/release.ts` (the newest version from `CHANGELOG.md`, shown where the landing page
  says `{version}`), `lib/share.ts` (Open Graph).
- `app/page.tsx` (the landing page), `app/docs/` (the index and a page per file), `components/` (the brand, the page template, the
  theme switch, `Shot`: a screenshot of the Guide in the reader's theme).
- The pictures are the Guide's screenshots (`web/public/guide/`, sizes from `web/src/features/guide/shots.json`), copied into
  `out/guide` after the build (`copy-shots.mjs`); the site keeps no copy of its own.
- `check-links.mjs` fails the build's job on a link to a page or a heading that does not exist.

## Publishing

`.github/workflows/pages.yml` builds the site on a pull request that changes `docs/`, `site/`, `CHANGELOG.md` or the Guide's
screenshots, and on `main` builds and deploys it to GitHub Pages (the repository's Pages source is GitHub Actions). `ci.yml` leaves
out `site/` and `pages.yml`; `make check` does not build the site.

## Done when

The site builds from a clean checkout, every link between pages resolves (`node check-links.mjs`), `TestPrerequisitesDocumented`
is green, the pages are served under `/source-code-portal/` with both themes at phone and desktop widths.
