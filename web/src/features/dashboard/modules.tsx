"use client"

import { useQuery } from "@tanstack/react-query"
import Link from "next/link"
import { api, type Schemas } from "@/lib/api/client"
import { cn } from "@/lib/cn"
import { count, plural } from "@/lib/format"
import { modulePath, repoPath } from "@/lib/paths"
import { qualifier, type Work } from "@/lib/preferences"
import { dotOf } from "@/entities/module/language"
import { ecosystemLabel } from "@/entities/repo/packages"
import { ProblemAlert } from "@/shared/problem-alert"
import { RelativeTime } from "@/shared/relative-time"
import { Sparkline } from "@/shared/sparkline"
import { groupModulesQuery } from "./api"
import { counted, noun, series, weekly } from "./work"

type Card = Schemas["ModuleCard"]
type Repo = Schemas["ModuleCardRepo"]

/** linksLine is what a module's card says of its links: "uses 2 modules · used by 3 · UniFFI", or that it has none. */
export function linksLine(c: Card): string {
  // A bridge is told by its tool (UniFFI, Tauri); a shared contract and a link scp.yaml declares by the word.
  const via = [
    ...new Set(
      c.module.links
        .filter((l) => l.kind !== "build")
        .map((l) => (l.kind === "contract" || l.kind === "declared" ? l.kind : l.via)),
    ),
  ]
  const parts = [
    c.uses > 0 && `uses ${plural(c.uses, "module", "modules")}`,
    c.usedBy > 0 && `used by ${count(c.usedBy)}`,
    ...via,
  ].filter(Boolean)
  return parts.length > 0 ? parts.join(" · ") : "no links"
}

/**
 * ModuleCard is one module drawn as a card of its own: what the build files say of it and what it publishes. Its activity is its
 * repository's, said so: telling which commit belongs to which module would mean reading code.
 */
function ModuleCard({ card: c, repo, work: w }: { card: Card; repo: Repo; work: Work }) {
  const m = c.module
  const a = repo.activity
  const n = counted(a, w)
  return (
    <li className="panel flex min-w-0 flex-col gap-2 p-3">
      <div className="flex items-start justify-between gap-2">
        <h4 className="min-w-0 text-sm leading-tight font-semibold">
          <Link
            prefetch={false}
            href={m.path === "" ? repoPath(repo.owner, repo.name) : modulePath(repo.owner, repo.name, m.path)}
            className="hover:text-primary hover:underline"
          >
            {m.label || m.name}
          </Link>
          <span className="block truncate font-mono text-[11px] font-normal text-muted-foreground" title={m.path || "the root"}>
            {m.path || "(root)"}
          </span>
        </h4>
        {m.language && (
          <span className="inline-flex flex-none items-center gap-1 text-xs text-muted-foreground">
            <span aria-hidden="true" className={cn("inline-block size-2 rounded-full", dotOf(m.language))} />
            {m.language}
          </span>
        )}
      </div>
      <p className="text-xs text-muted-foreground">
        {[m.buildTool, m.version && `v${m.version.replace(/^v/, "")}`].filter(Boolean).join(" · ") || "No build facts"}
      </p>
      {c.package && (
        <p className="truncate text-xs" title={c.package.name}>
          {c.package.url ? (
            <a href={c.package.url} rel="noreferrer nofollow" className="font-mono hover:underline">
              {c.package.version}
            </a>
          ) : (
            <span className="font-mono">{c.package.version}</span>
          )}{" "}
          <span className="text-muted-foreground">
            on {ecosystemLabel(c.package.ecosystem)}
            {c.package.publishedAt && (
              <>
                {" "}
                · <RelativeTime at={c.package.publishedAt} />
              </>
            )}
          </span>
        </p>
      )}
      <div className="flex items-end justify-between gap-2">
        <p className="text-xs">
          <span className="font-mono text-base font-semibold tabular-nums">{count(n)}</span> {noun(n, w)} · 30 days
          <span className="block text-muted-foreground">
            {a.lastAuthoredAt ? (
              <>
                Last change{qualifier(w)} <RelativeTime at={a.lastAuthoredAt} />
              </>
            ) : (
              `No change${qualifier(w)} read`
            )}
          </span>
        </p>
        <Sparkline parts={series(a, w)} label={weekly(a, w)} className="h-5 w-14" />
      </div>
      <p className="mt-auto border-t border-border/60 pt-2 text-xs text-muted-foreground">{linksLine(c)}</p>
    </li>
  )
}

/**
 * ModuleCards are a product's modules as cards, a list per repository of several modules. The activity on each card is its
 * repository's: the heading says so once.
 */
export function ModuleCards({ group, work }: { group: string; work: Work }) {
  const { data, error } = useQuery(groupModulesQuery(api, group, work))
  if (error && !data) return <ProblemAlert error={error} />
  if (!data) return <p className="text-sm text-muted-foreground">Reading the modules…</p>
  if (data.repos.length === 0) return <p className="text-sm text-muted-foreground">No repository of this product has modules.</p>
  return (
    <div className="flex flex-col gap-4">
      {data.repos.map((r) => (
        <section key={r.address} aria-label={`Module cards of ${r.name}`} className="flex min-w-0 flex-col gap-2">
          <p className="text-xs text-muted-foreground">
            <Link
              prefetch={false}
              href={`${repoPath(r.owner, r.name)}#modules`}
              className="font-medium text-foreground hover:underline"
            >
              {r.name}
            </Link>{" "}
            · {plural(r.modules.length, "module", "modules")} · the commits are the repository&apos;s, on every card
          </p>
          <ul className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,14rem),1fr))] gap-3">
            {r.modules.map((c) => (
              <ModuleCard key={c.module.path} card={c} repo={r} work={work} />
            ))}
          </ul>
        </section>
      ))}
    </div>
  )
}
