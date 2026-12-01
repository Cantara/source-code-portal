# Commit navigator (C1)
Status: as built. Binding order: ../plan.md > this note.

## Goal
`/commits` is where an owner follows the work of a product: the product's commits as one timeline, and for any of its repositories a
git graph navigator like the professional tools: compact rows, stable lanes, branch and tag labels, filters, keyboard, a detail
panel and pagination through the stored history.

## What the tools do (research)
- VS Code Git Graph (mhutchie.git-graph): coloured lanes (rounded or angular), branch and tag labels at their commits (local and remote
  combined), find (Ctrl/Cmd+F), branch filter, a details panel with the changed files, compare two commits.
- GitLab repository graph (`/-/network/<branch>`): a dot per commit, newest on top, grey branch labels at each head, picked by ref.
- Gitea and Forgejo `/{owner}/{repo}/graph`: a server-rendered graph with pagination and a branch filter: the closest model to a
  server-rendered portal.
- JetBrains Git log, Fork, GitKraken, Sourcetree: one compact row per commit (graph, refs and subject, author, date, hash), filters
  (branch, author, text, date), selection with a details pane, keyboard navigation, scrolling over long histories.

Kept: the compact row with aligned columns, labels at heads, branch, author, text and automation filters, the details panel,
keyboard, numbered pages (Gitea's model) of a size the reader chooses, with the server rendering the page asked for. Left out: write actions (checkout, merge,
cherry-pick: the portal reads), diffs and changed files (one GitHub call per commit viewed and a request-time fetch; the panel links to
GitHub's diff), compare. A graph across repositories is not drawn: commits of different repositories share no parents, so a product
is a timeline, and a repository is a graph.

## Data (`internal/feature/commits`)
Today: the latest 30 default-branch commits, subject only. The `commits` job grows into the history a navigator needs, still read
only from the snapshot by the handlers:
1. Default branch: up to 500 commits (`per_page=100`). A cold run reads 5 pages; a later run reads page 1 (ETag, a 304 is free) and
   follows pages only until it reaches a SHA it holds.
2. Branches: `GET /branches` (one page, 100). The 10 newest branches by head date, without `renovate/`, `dependabot/`, `snyk-fix-`
   and `snyk-upgrade-` (automation
   branches merge themselves within hours and would push people's branches out), read up to 100 commits each, stopping at a SHA
   already held; a full re-read every 24 hours drops what was deleted. Every listed head read once is kept with its date (`heads`:
   a commit's date never changes), so the 10 reads a run go first to the newest dated heads not held, then to heads never read: the
   newest 10 are found within a few runs whatever their place in GitHub's alphabetical listing, and an unchanged repository reads
   no branch.
3. Tags: `GET /tags` (one page, 100): labels for commits in the history.
4. A commit gains its message body (cleaned with `untrusted.Strip`, at most 4 KiB) and its committer; parents as today. A message of
   any length is read: the list streams, keeping 16 KiB of its start and 8 KiB of its end (`design/github.md`), and a cut body keeps
   its closing trailers, so a long squashed pull request is still known as made with an AI.
5. A failure keeps what was read: a page after the first that fails (anything but a rate limit or the source's credentials, which
   pause the source and leave the stored history) keeps the pages before it merged with the held history; a branch, the branch list or
   the tags that fail cost only themselves, never the default branch. Such a cut read runs again after 10 minutes, in full, so no gap
   stays between the new pages and the held ones.
6. Payload schema 3; the facet holds commits (deduplicated by SHA) and refs (`{name, kind: branch|tag, sha, default}`).
   A cold start costs about 7 calls per repository (the load test's bound). Budget: at 1,000 repositories about 1,000 x 600 commits x 400 B, 240 MB worst case; the caps above hold it, and the load test
   measures it.

## API
- `GET /api/v1/repos/{owner}/{name}/history?ref=&author=&q=&automation=&page=&limit=&at=` (limit 1..200, default 100; page
  1..100000): the commits in graph order (newest first by committer date, a parent never before its child), each with its refs and its
  row of the git graph, in numbered pages (`{number, size, total, pages}`); `at` (a SHA or prefix) answers the page holding that commit
  and names it in `at`. The graph is laid out on the server (`graph.go`) once per snapshot over the whole history, so every page
  starts with the lanes the pages before it left open and a row is the same whatever the page size; `lanes` is the page's width. `ref` limits to the commits reachable from that branch or tag (laid out as a history of its own); `author`, `q` (subject and body) and
  `automation=false` filter, and a filtered page says so (`filtered: true`), because a filtered list draws no graph.
- `GET /api/v1/commits?group=` gains `automation=false` and numbered pages and serves the product timeline.
- Contract in `api/openapi.yaml`; `make gen`.

## Web
- `/commits`: a product picker (the groups; `?group=`) and, inside a product, its repositories with their activity. The product's
  timeline is the merged feed grouped by day, a repository chip per row, filters for repository and automation. Choosing a
  repository opens its navigator (`/repos/{o}/{n}/commits`, which the repository page links to as today).
- Navigator (`features/commits/navigator.tsx`, `history.ts`): a listbox of rows 32 px with columns graph | refs and subject | author |
  date | hash, each row's graph cell drawn from the row the API laid out (lanes never shift, freed lanes reused, merge rings, dashed lines to
  parents in the API's `beyond`); branch and tag pills with their icons at their commits (the default branch marked, `+N` past
  three); numbered pages (`shared/pager.tsx`: first, last and two either side of the current page, previous and next, the range shown)
  above and below the list, 25, 50, 100 or 200 rows (the reader's choice, kept in the cookie `scp-per-history` for a year; 100 until
  chosen), every row in the DOM (a page holds at most 200, so nothing is virtualised); a new page size keeps the first commit shown in
  view; the first page follows new snapshots, a later one stays and offers "New commits"; selecting a
  commit highlights its lane and opens the details panel (message, author and committer, exact UTC time, parents and children that
  select their commit, refs, GitHub links to the commit and its files). A filtered page is a list without a graph.
- URL state: `group`, `ref`, `author`, `q`, `automation`, `page`, `per` (only when it differs from the reader's size), `sha` (the
  selected commit; a prefix of 4 or more hex digits selects too), filters and pages pushed and the selection replaced through `history`
  (no server round trip); back and forward restore. A `sha` without `page` asks the API for the page holding it (`at`); one outside the
  stored history says so and links to GitHub. A page that no longer holds its `sha` (a copied address, or a kept page after new commits
  pushed the commit further) drops its number, so `at` follows the commit to its page. A page past the last says so and links to the last.
- Timelines (`/commits`, `/groups/{g}/commits`): the same pager and page sizes (cookie `scp-per-commits`, 50 until chosen).
- The repository page's "Latest commits" is the commits feature's side panel (`features/commits/panels.tsx`): the first 30 of the
  history with their graph rows and a link to the navigator.
- Keyboard: up and down or j and k move the selection (past a page's last row to the next page's first, before its first to the
  previous page's last), Home and End, Enter opens the panel, Escape closes it, `/` focuses the search.
- Without JavaScript the page asked for renders on the server; the pager's links page.

## Acceptance criteria
1. History: the fake GitHub's ledger proves the reads above: a cold run of a 700-commit repository with 3 branches stores 500 + its
   branch commits and the 100 newest tags; a warm run with no change makes only 304s and the branch and tag listings; a push reads
   page 1 and stops at the first held SHA. A warm start serves the history from the store before any GitHub call.
2. Order and pages: on random DAGs (merges, octopus merges, criss-cross, branches off and back) every page keeps a parent after its
   child; numbered pages cover the history once, a page past the last is empty, and `at` finds the page of any held commit.
3. Layout: for every random DAG the rows are identical whatever the page size; every line meets a node or continues into the next
   row; at most 8 lanes, a commit beyond them sits in the last.
4. Labels: every branch and tag of the history shows at its commit; the default branch is marked; four or more labels show three and
   `+N`.
5. Performance: a page of 200 rows renders without a long task over 50 ms; the history API answers p99 under 50 ms at 1,000 repositories in the load test; the JavaScript stays within the
   300 KB budget.
6. Navigation: product, repository, branch, author, text, automation, page and page-size filters work from the URL alone; back and
   forward restore; the chosen page size is remembered across visits; `?sha=` opens the page holding the commit, selects and scrolls to
   it, or says it is older than the stored history; the keyboard crosses page ends.
7. Details: the panel shows the message body, author, committer, exact time, parents and children (each selects its commit when
   loaded), refs and the GitHub links.
8. Accessibility: axe clean in both themes on the timeline, the navigator and the panel; the whole flow works by keyboard; each row
   says in text what the graph shows (a merge, its parents, its labels); colour is never the only signal.
9. Without JavaScript the first page of the timeline and of the navigator render with working older and newer links (the SEO spec).
10. The product timeline merges only the product's repositories, grouped by day in UTC, with no graph across repositories.

## Where the criteria are proved
1. `internal/feature/commits/github_test.go` (`TestHistory`: ledger of the cold, warm and push runs); `cmd/scp/run_test.go` (warm start).
2. `internal/feature/commits/history_test.go` (`TestHistoryPages`, `TestHistoryPush`, `TestHistoryFilters`), `commits_test.go` (`TestGraphOrder`).
3. `web/src/entities/commit/graph.test.ts` (random histories).
4, 6, 7, 10. `web/e2e/navigator.spec.ts`.
5. `web/e2e/navigator.spec.ts` (rows and long tasks), `cmd/scp/load_test.go` (the history p99 under 50 ms), the bundle budget.
8. `web/e2e/smoke.spec.ts` (axe in both themes on the timeline, the navigator and the open panel), `navigator.spec.ts` (keyboard).
9. `web/e2e/seo.spec.ts` (older and newer links without JavaScript).
