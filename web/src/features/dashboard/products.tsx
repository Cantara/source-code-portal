"use client"

import Link from "next/link"
import { useFeatures } from "@/lib/rules-context"
import { Fragment, useState, type ReactNode } from "react"
import type { Schemas } from "@/lib/api/client"
import { cn } from "@/lib/cn"
import { ago, count, plural } from "@/lib/format"
import { addressPath, groupPath, repoPath } from "@/lib/paths"
import { Author } from "@/entities/commit/author"
import { levels } from "@/entities/health/health"
import { licence } from "@/entities/repo/licence"
import { FindingList, FindingMark, HealthScore } from "@/entities/health/findings"
import { modulesLine, MonorepoTree } from "@/entities/module/card"
import { EmptyState } from "@/shared/empty-state"
import { RelativeTime } from "@/shared/relative-time"
import { Sparkline } from "@/shared/sparkline"
import { ForksSwitch } from "@/shared/forks-switch"
import {
  by,
  has,
  isEvery,
  maxModuleCards,
  moduleCardsCookie,
  qualifier,
  remember,
  viewCookie,
  type CardStyle,
  type Work,
} from "@/lib/preferences"
import { assistants, counted, maintenance, noun, series, share, weekly } from "./work"
import type { ProductsView } from "./layout"
import { ProductTiles } from "./tiles"
import { ModuleCards } from "./modules"
import { MemberTiles } from "./fleet-map"
import { partsOf, type Parts } from "./card"

type Group = Schemas["DashboardGroup"]

/** cardFindings is how many findings a card shows, the most costly first; the product's page has the rest. */
const cardFindings = 3

/** names is "ada, bo and 3 others" for the people of an activity, each by login (the full name on hover). */
function names(a: Schemas["Activity"]): ReactNode {
  const more = a.authorCount - a.authors.length
  const people = a.authors.map((p, i) => <Author key={i} name={p.name} login={p.login} />)
  const parts: ReactNode[] = more > 0 ? [...people, plural(more, "other", "others")] : people
  return parts.map((p, i) => (
    <span key={i}>
      {i > 0 && (i === parts.length - 1 ? " and " : ", ")}
      {p}
    </span>
  ))
}

/** Trend is an activity's sparkline through the lens. */
function Trend({ a, w, className }: { a: Schemas["Activity"]; w: Work; className?: string }) {
  return <Sparkline parts={series(a, w)} label={weekly(a, w)} className={className} />
}

/** dots are the kinds' colours in text, as the sparklines draw them (no inline style: the CSP forbids it). */
const dots = { hand: "bg-primary", ai: "bg-[var(--ai)]", automation: "bg-muted-foreground" } as const

/** Dot marks a kind of work in text, in the colour the sparklines draw it; only where the lens counts it and there is some. */
function Dot({ kind, on }: { kind: keyof typeof dots; on: boolean }) {
  return on ? <span aria-hidden="true" className={cn("mr-1 inline-block size-2 rounded-xs", dots[kind])} /> : null
}

/** Shared is what most members have in common, said once: the licence, the language and how many are released. */
function Shared({ group }: { group: Group }) {
  const s = group.summary
  const lic = licence(s.license ?? "")
  const facts: ReactNode[] = [
    lic && (lic.url ? lic.short : <span title="A licence file GitHub could not name">{lic.short}</span>),
    s.language,
    `${count(s.released)} of ${count(group.members.length)} released`,
  ].filter(Boolean)
  return (
    <p className="text-xs text-muted-foreground">
      {facts.map((f, i) => (
        <Fragment key={i}>
          {i > 0 && " · "}
          {f}
        </Fragment>
      ))}
    </p>
  )
}

/** icons draw the two ways a product of modules is shown: one card, or a grid of cards. */
const icons = {
  one: <rect x="4" y="4" width="16" height="16" rx="2" />,
  many: (
    <>
      <rect x="3" y="3" width="8" height="8" rx="1.5" />
      <rect x="13" y="3" width="8" height="8" rx="1.5" />
      <rect x="3" y="13" width="8" height="8" rx="1.5" />
      <rect x="13" y="13" width="8" height="8" rx="1.5" />
    </>
  ),
}

/**
 * ModulesSwitch chooses how a product of modules is drawn: one card, or a card per module, as two small icon buttons in the card's
 * header (a row of their own cost a card a line). Only a product with modules has it.
 */
function ModulesSwitch({ group, on, set }: { group: Group; on: boolean; set: (on: boolean) => void }) {
  if (group.modules === 0) return null
  return (
    <div
      role="group"
      aria-label={`Show ${group.name} as`}
      className="inline-flex flex-none rounded-md border border-border p-0.5"
    >
      {[false, true].map((v) => (
        <button
          key={String(v)}
          type="button"
          aria-pressed={on === v}
          aria-label={v ? "A card per module" : "One card"}
          title={v ? "A card per module" : "One card"}
          onClick={() => set(v)}
          className={cn(
            "grid size-7 place-items-center rounded",
            on === v ? "bg-accent text-accent-foreground" : "text-muted-foreground hover:text-foreground",
          )}
        >
          <svg viewBox="0 0 24 24" aria-hidden="true" className="size-4 fill-none stroke-current stroke-2">
            {v ? icons.many : icons.one}
          </svg>
        </button>
      ))}
    </div>
  )
}

/** Work is the card's commits in the 30 days: counts by kind with weekly bars, people against automation as a bar, or one line. */
function WorkPart({ a, w, as }: { a: Schemas["Activity"]; w: Work; as: Parts["work"] }) {
  if (as === "hidden") return null
  if (as === "line")
    return (
      <p className="text-sm">
        <span className="font-mono font-semibold tabular-nums">{count(counted(a, w))}</span> {noun(counted(a, w), w)} · 30 days
        {a.lastAuthoredAt && (
          <span className="text-xs text-muted-foreground">
            {" "}
            · last <RelativeTime at={a.lastAuthoredAt} />
          </span>
        )}
      </p>
    )
  if (as === "ratio") {
    const people = a.hand + a.ai
    const all = people + maintenance(a)
    const pct = all > 0 ? Math.round((people / all) * 100) : 0
    return (
      <div className="flex items-end gap-3">
        <div className="flex min-w-0 flex-1 flex-col gap-1.5">
          <p className="text-xs">
            {a.authorCount > 0 ? names(a) : <span className="text-muted-foreground">No one</span>}
            <span className="text-muted-foreground">
              {" "}
              · {count(people)} by people, {count(maintenance(a))} by automation · 30 days
            </span>
          </p>
          <span
            role="img"
            aria-label={`${pct}% of the commits in 30 days by people`}
            className="flex h-1.5 overflow-hidden rounded-full bg-muted-foreground/40"
          >
            <span className={cn("bg-primary", widths[Math.round(pct / 5)])} />
          </span>
        </div>
        <Trend a={a} w={w} />
      </div>
    )
  }
  return (
    <div className="flex items-end justify-between gap-3">
      <p className="text-sm">
        <span className="font-mono text-lg font-semibold tabular-nums">{count(counted(a, w))}</span> {noun(counted(a, w), w)}
        <span className="block text-xs text-muted-foreground">
          <Dot kind="hand" on={w.includes("hand") && a.hand > 0} />
          {count(a.hand)} by hand · <Dot kind="ai" on={w.includes("ai") && a.ai > 0} />
          {count(a.ai)} with AI{assistants(a)}
        </span>
        <span className="block text-xs text-muted-foreground">
          <Dot kind="automation" on={w.includes("automation") && maintenance(a) > 0} />
          {count(a.automation)} by automation{a.sweeps > 0 && `, ${count(a.sweeps)} in sweeps`} · 30 days
        </span>
      </p>
      <Trend a={a} w={w} />
    </div>
  )
}

/** widths are the ratio bar's widths in steps of 5% (no inline style: the CSP forbids it). */
const widths = [
  "w-0",
  "w-[5%]",
  "w-[10%]",
  "w-[15%]",
  "w-[20%]",
  "w-[25%]",
  "w-[30%]",
  "w-[35%]",
  "w-[40%]",
  "w-[45%]",
  "w-[50%]",
  "w-[55%]",
  "w-[60%]",
  "w-[65%]",
  "w-[70%]",
  "w-[75%]",
  "w-[80%]",
  "w-[85%]",
  "w-[90%]",
  "w-[95%]",
  "w-full",
]

/** Recent is the repositories changed last by the work that counts: in one line, or as a list with their times. */
function RecentPart({ a, w, now, as }: { a: Schemas["Activity"]; w: Work; now: number; as: Parts["recent"] }) {
  if (as === "hidden" || a.recent.length === 0) return null
  return (
    <ul
      aria-label={`Changed last${qualifier(w)}`}
      className={cn("text-xs", as === "list" ? "flex flex-col gap-0.5" : "flex flex-wrap gap-x-3 gap-y-1")}
    >
      {a.recent.map((r) => (
        <li key={r.repo} className={cn("flex min-w-0 items-baseline gap-1", as === "list" && "justify-between gap-3")}>
          <Link prefetch={false} href={addressPath(r.repo)} className="truncate font-medium hover:underline">
            {r.repo.split("/")[1]}
          </Link>
          <time dateTime={r.at} className="flex-none font-mono text-muted-foreground" suppressHydrationWarning>
            {ago(r.at, now)}
          </time>
        </li>
      ))}
    </ul>
  )
}

/** ModulesPart is the product's monorepos: their trees, or a line each linking to its Modules panel. */
function ModulesPart({ group, as }: { group: Group; as: Parts["modules"] }) {
  if (as === "hidden" || group.monorepos.length === 0) return null
  const more =
    group.moreMonorepos > 0 ? (
      <Link href={groupPath(group.id)} className="text-xs text-muted-foreground hover:underline">
        +{plural(group.moreMonorepos, "repository", "repositories")} with modules
      </Link>
    ) : null
  if (as === "line")
    return (
      <div className="flex flex-col gap-0.5 border-t border-border/60 pt-2 text-xs">
        {group.monorepos.map((t) => (
          <p key={t.address} className="flex min-w-0 items-baseline justify-between gap-2">
            <Link
              prefetch={false}
              href={`${repoPath(t.owner, t.name)}#modules`}
              className="truncate font-medium hover:text-primary hover:underline"
            >
              {t.name}
            </Link>
            <span className="flex-none text-muted-foreground">{modulesLine(t.modules, t.nodes)}</span>
          </p>
        ))}
        {more}
      </div>
    )
  return (
    <>
      {group.monorepos.map((t) => (
        <MonorepoTree key={t.address} tree={t} />
      ))}
      {more}
    </>
  )
}

/** Exceptions are the costliest findings: a list with what each is, or chips naming their repositories. */
function ExceptionsPart({ group, as }: { group: Group; as: Parts["exceptions"] }) {
  const h = group.health
  if (as === "hidden" || !h) return null
  const findings = h.findings.slice(0, cardFindings)
  if (findings.length === 0) return <p className="text-xs text-muted-foreground">No exceptions.</p>
  if (as === "chips")
    return (
      <ul aria-label="Findings" className="flex flex-wrap gap-1.5">
        {findings.map((f) => (
          <li key={`${f.repo}-${f.code}`} className="min-w-0">
            <FindingMark
              finding={f}
              label={<span className="truncate text-xs">{f.repo.split("/")[1]}</span>}
              className="max-w-[12rem] rounded-md border border-border px-1.5 py-0.5"
            />
          </li>
        ))}
        {h.findingCount > findings.length && (
          <li>
            <Link
              href={groupPath(group.id)}
              className="inline-flex rounded-md border border-border px-1.5 py-0.5 text-xs text-muted-foreground hover:underline"
            >
              +{count(h.findingCount - findings.length)} <span className="sr-only">more findings of {group.name}</span>
            </Link>
          </li>
        )}
      </ul>
    )
  return <FindingList findings={findings} className="text-xs" />
}

/**
 * findingsNote is what the footer says of the findings the card does not draw: those past the list, or all of them when the style
 * hides them, so a product with findings never looks clean. Chips end with their own count; with the footer hidden, the header
 * says it. The bare phrase: the footer adds its own separator.
 */
function findingsNote(group: Group, as: Parts["exceptions"]): string {
  const n = group.health?.findingCount ?? 0
  if (as === "hidden") return n > 0 ? plural(n, "finding", "findings") : ""
  const more = n - Math.min(group.health?.findings.length ?? 0, cardFindings)
  return as === "list" && more > 0 ? plural(more, "more finding", "more findings") : ""
}

/**
 * ProductCard is one product distilled to what an engineer acts on. Its parts and how each is drawn are the reader's card style or
 * the portal's (parts): the product and its level, the work, who did it, what changed last, the members, the modules, the exceptions
 * and what the members share. The members are tiles on the card when its style shows them, and listed on the product's page.
 */
function ProductCard({
  group,
  work: w,
  now,
  parts,
  modules = false,
  set,
}: {
  group: Group
  work: Work
  now: number
  parts: Parts
  /** drawn as a card per module, across the grid's width: the same card, so its switch keeps the focus */
  modules?: boolean
  set: (on: boolean) => void
}) {
  const h = group.health
  // With the footer hidden, the header counts the findings the card does not draw.
  const uncounted = parts.footer === "hidden" ? findingsNote(group, parts.exceptions) : ""
  return (
    <li className={cn("panel panel-live flex min-w-0 flex-col gap-3 p-4", modules && "col-span-full")}>
      <div className="flex items-start justify-between gap-3">
        <h3 className="text-base leading-tight font-semibold">
          <Link href={groupPath(group.id)} className="hover:text-primary hover:underline">
            {group.name}
          </Link>
          {modules && (
            <span className="text-sm font-normal text-muted-foreground">
              {" "}
              {plural(group.repoCount, "repository", "repositories")} · {plural(group.modules, "module", "modules")}
            </span>
          )}
        </h3>
        <div className="flex flex-none items-center gap-2">
          <ModulesSwitch group={group} on={modules} set={set} />
          {!modules && uncounted && (
            <Link href={groupPath(group.id)} className="text-xs whitespace-nowrap text-muted-foreground hover:underline">
              {uncounted} <span className="sr-only">of {group.name}</span>
            </Link>
          )}
          {!modules && h && <HealthScore health={h} quiet pill={parts.header === "pill"} />}
        </div>
      </div>
      {modules ? <ModuleCards group={group.id} work={w} /> : <CardBody group={group} w={w} now={now} parts={parts} />}
    </li>
  )
}

/** CardBody is a product card's parts below its header. */
function CardBody({ group, w, now, parts }: { group: Group; w: Work; now: number; parts: Parts }) {
  const a = group.activity
  return (
    <>
      <WorkPart a={a} w={w} as={parts.work} />
      {parts.people === "shown" && (
        <p className="text-sm">
          {a.authorCount > 0 ? (
            <span className={cn(levels.good.className, "inline-flex items-center gap-1.5")}>
              <span aria-hidden="true" className="led" />
              <span className="text-foreground">{names(a)}</span>
            </span>
          ) : (
            <span className="text-muted-foreground">No commit{qualifier(w)} in 30 days</span>
          )}
          <span className="block text-xs text-muted-foreground">
            {a.lastAuthoredAt ? (
              <>
                Last change{qualifier(w)} <RelativeTime at={a.lastAuthoredAt} />
              </>
            ) : (
              `No change${qualifier(w)} read`
            )}
          </span>
        </p>
      )}
      {parts.members === "shown" && group.members.length > 0 && <MemberTiles members={group.members} now={now} spoken />}
      <RecentPart a={a} w={w} now={now} as={parts.recent} />
      <ModulesPart group={group} as={parts.modules} />
      {(parts.exceptions !== "hidden" || parts.footer === "shown") && (
        <div className="mt-auto flex flex-col gap-1 border-t border-border/60 pt-2">
          <ExceptionsPart group={group} as={parts.exceptions} />
          {parts.footer === "shown" && (
            <div className="flex flex-wrap items-baseline justify-between gap-2">
              <Shared group={group} />
              <Link href={groupPath(group.id)} className="text-xs whitespace-nowrap text-muted-foreground hover:underline">
                {findingsNote(group, parts.exceptions) && `${findingsNote(group, parts.exceptions)} · `}
                {plural(group.repoCount, "repository", "repositories")}
                {group.modules > 0 && ` · ${plural(group.modules, "module", "modules")}`}{" "}
                <span className="sr-only">of {group.name}</span>
              </Link>
            </div>
          )}
        </div>
      )}
    </>
  )
}

type Column = {
  key: string
  label: string
  numeric?: boolean
  value: (g: Group) => number | string
  cell: (g: Group) => ReactNode
}

const columns = (w: Work): Column[] => [
  {
    key: "name",
    label: "Product",
    value: (g) => g.name.toLowerCase(),
    cell: (g) => (
      <Link href={groupPath(g.id)} className="font-medium hover:text-primary hover:underline">
        {g.name}
      </Link>
    ),
  },
  { key: "repos", label: "Repositories", numeric: true, value: (g) => g.repoCount, cell: (g) => count(g.repoCount) },
  {
    key: "modules",
    label: "Modules",
    numeric: true,
    value: (g) => g.modules,
    cell: (g) => (g.modules > 0 ? count(g.modules) : "–"),
  },
  {
    key: "commits",
    label: isEvery(w) ? "Commits, 30 days" : `${by(w).replace(/^./, (c) => c.toUpperCase())}, 30 days`,
    numeric: true,
    value: (g) => counted(g.activity, w),
    cell: (g) => (
      <span className="inline-flex items-center justify-end gap-2">
        {count(counted(g.activity, w))}
        <Trend a={g.activity} w={w} className="h-4 w-12" />
      </span>
    ),
  },
  {
    key: "ai",
    label: "Share with AI",
    numeric: true,
    value: (g) => share(g.activity),
    cell: (g) => (share(g.activity) < 0 ? "–" : `${share(g.activity)}%`),
  },
  {
    key: "automation",
    label: "By automation",
    numeric: true,
    value: (g) => g.activity.automation,
    cell: (g) => count(g.activity.automation),
  },
  {
    key: "authors",
    label: "People",
    numeric: true,
    value: (g) => g.activity.authorCount,
    cell: (g) => count(g.activity.authorCount),
  },
  {
    key: "last",
    label: `Last change${qualifier(w)}`,
    value: (g) => g.activity.lastAuthoredAt ?? "",
    cell: (g) => <RelativeTime at={g.activity.lastAuthoredAt} />,
  },
  {
    key: "pulls",
    label: "Pull requests",
    numeric: true,
    value: (g) => g.pulls.open,
    cell: (g) => (
      <Link
        href={`/pulls?group=${encodeURIComponent(g.id)}${has(w, "automation") ? "" : "&by=people"}`}
        className="hover:underline"
        title={`${count(g.pulls.states.review)} waiting for a review, ${count(g.pulls.states.ready)} ready to merge`}
      >
        {count(g.pulls.open)}
        {g.pulls.states.review > 0 && (
          <span className="text-xs text-muted-foreground"> · {count(g.pulls.states.review)} to review</span>
        )}
      </Link>
    ),
  },
  {
    key: "findings",
    label: "Findings",
    numeric: true,
    value: (g) => g.health?.findingCount ?? 0,
    cell: (g) => count(g.health?.findingCount ?? 0),
  },
  {
    key: "health",
    label: "Health",
    numeric: true,
    value: (g) => g.health?.score ?? -1,
    cell: (g) => (g.health ? <HealthScore health={g.health} className="justify-end" /> : "–"),
  },
]

/** ProductTable is every product in one row, sortable by any column, so many products compare at once. */
function ProductTable({ groups, work }: { groups: Group[]; work: Work }) {
  const [sort, setSort] = useState<{ key: string; dir: 1 | -1 }>({ key: "", dir: 1 })
  const cols = columns(work)
  const col = cols.find((c) => c.key === sort.key)
  const rows = col
    ? [...groups].sort((a, b) => {
        const x = col.value(a)
        const y = col.value(b)
        return (x < y ? -1 : x > y ? 1 : 0) * sort.dir
      })
    : groups
  return (
    <div className="panel overflow-x-auto">
      <table className="w-full text-sm">
        <caption className="sr-only">Products, sortable by every column</caption>
        <thead>
          <tr className="border-b border-border text-xs text-muted-foreground">
            {cols.map((c) => (
              <th
                key={c.key}
                scope="col"
                aria-sort={sort.key === c.key ? (sort.dir === 1 ? "ascending" : "descending") : undefined}
                className={cn("px-3 py-2 font-medium", c.numeric ? "text-right" : "text-left")}
              >
                <button
                  type="button"
                  className="inline-flex items-center gap-1 hover:text-foreground"
                  onClick={() =>
                    setSort((s) =>
                      s.key === c.key ? { key: c.key, dir: s.dir === 1 ? -1 : 1 } : { key: c.key, dir: c.numeric ? -1 : 1 },
                    )
                  }
                >
                  {c.label}
                  <span aria-hidden="true">{sort.key === c.key ? (sort.dir === 1 ? "▲" : "▼") : ""}</span>
                </button>
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((g) => (
            <tr key={g.id} className="border-b border-border/60 last:border-b-0">
              {cols.map((c, i) =>
                i === 0 ? (
                  <th key={c.key} scope="row" className="px-3 py-2 text-left font-normal">
                    {c.cell(g)}
                  </th>
                ) : (
                  <td key={c.key} className={cn("px-3 py-2 font-mono tabular-nums", c.numeric ? "text-right" : "text-left")}>
                    {c.cell(g)}
                  </td>
                ),
              )}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

/** ModuleChoice is the products the reader shows as a card per module, and the switch that changes the list and its cookie. */
export type ModuleChoice = readonly [string[], (id: string) => (on: boolean) => void]

/** useModuleCards holds the reader's module cards: one list for the page, so one products element never drops another's choice. */
export function useModuleCards(initial: string[] = []): ModuleChoice {
  const [asModules, setAsModules] = useState(initial)
  const showModules = (id: string) => (on: boolean) => {
    const next = (on ? [...asModules.filter((x) => x !== id), id] : asModules.filter((x) => x !== id)).slice(-maxModuleCards)
    setAsModules(next)
    remember(moduleCardsCookie, next.join(","))
  }
  return [asModules, showModules] as const
}

/**
 * Products are the groups as distilled cards or as one table, the reader's choice remembered in a cookie; a layout may draw them as
 * compact tiles until the reader chooses.
 */
export function Products({
  groups,
  repoCount,
  hiddenForks,
  view: initial,
  work,
  now,
  moduleCards = [],
  shared,
  card,
  cardStyle,
}: {
  groups: Group[]
  repoCount: number
  hiddenForks: number
  view: ProductsView | "tiles"
  work: Work
  now: number
  /** the products the reader shows as a card per module (the cookie) */
  moduleCards?: string[]
  /** the page's one list of them, when the page has several products elements (Elements) */
  shared?: ModuleChoice
  /** how the layout draws a card */
  card?: Schemas["CardLayout"]
  /** the reader's card style (the cookie), which replaces the layout's */
  cardStyle?: CardStyle
}) {
  const [view, setView] = useState(initial)
  const parts = partsOf(card, cardStyle)
  const own = useModuleCards(moduleCards)
  const [asModules, showModules] = shared ?? own
  const { people } = useFeatures()
  const choose = (v: ProductsView) => {
    setView(v)
    remember(viewCookie, v)
  }
  return (
    <section aria-labelledby="products" className="min-w-0">
      <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
        <h2 id="products" className="text-xs font-medium tracking-widest text-muted-foreground uppercase">
          Products
        </h2>
        <div className="flex flex-wrap items-center gap-2">
          <ForksSwitch hidden={hiddenForks} />
          <div role="group" aria-label="Show products as" className="inline-flex rounded-md border border-border p-0.5 text-xs">
            {(["cards", "table"] as const).map((v) => (
              <button
                key={v}
                type="button"
                aria-pressed={view === v}
                onClick={() => choose(v)}
                className={cn(
                  "rounded px-2 py-1 capitalize",
                  view === v ? "bg-accent font-medium text-accent-foreground" : "text-muted-foreground hover:text-foreground",
                )}
              >
                {v}
              </button>
            ))}
          </div>
        </div>
      </div>
      {groups.length === 0 && people ? (
        <EmptyState title="Nothing you can read yet">
          This portal shows what GitHub lets you read.{" "}
          <Link href="/github" className="font-medium underline underline-offset-2">
            Link your GitHub token
          </Link>{" "}
          and your repositories appear here a minute later.
        </EmptyState>
      ) : groups.length === 0 ? (
        <EmptyState title="No groups configured">{plural(repoCount, "repository", "repositories")} in the catalogue.</EmptyState>
      ) : view === "tiles" ? (
        <ProductTiles groups={groups} work={work} now={now} heading={false} />
      ) : view === "table" ? (
        <ProductTable groups={groups} work={work} />
      ) : (
        <ul className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,20rem),1fr))] gap-4">
          {groups.map((g) => (
            <ProductCard
              key={g.id}
              group={g}
              work={work}
              now={now}
              parts={parts}
              modules={g.modules > 0 && asModules.includes(g.id)}
              set={showModules(g.id)}
            />
          ))}
        </ul>
      )}
    </section>
  )
}
