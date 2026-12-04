"use client"

import { useQuery } from "@tanstack/react-query"
import Link from "next/link"
import { Alert } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Card, CardTitle } from "@/components/ui/card"
import { api, type Schemas } from "@/lib/api/client"
import { repoQuery } from "@/lib/api/queries"
import { cn } from "@/lib/cn"
import { crumbs } from "@/lib/crumbs"
import { withoutLeadingH1 } from "@/lib/docs"
import { addressPath, modulePath, repoPath } from "@/lib/paths"
import { linksOf, modulesLine } from "@/entities/module/card"
import { dotOf } from "@/entities/module/language"
import { anchor, bridges, build, noteOf, type Node } from "@/entities/module/tree"
import { Bridges } from "@/entities/module/tree-view"
import { FreshnessBadge } from "@/shared/freshness-badge"
import { PageHeader } from "@/shared/page-header"
import { ProblemAlert } from "@/shared/problem-alert"
import { Diagrams } from "@/shared/diagrams"
import { SafeHtml } from "@/shared/safe-html"
import { moduleQuery } from "./api"
import { trail, trailHref } from "./trail"
import { DependencyTable } from "./view"

/** ModulesPanel is the repository page's tree of modules at every depth, each with its facts, then the links between languages,
 * the runner and the problems in words. Nothing for a repository of one module. */
export function ModulesPanel({ owner, name }: { owner: string; name: string }) {
  const detail = useQuery(repoQuery(api, owner, name)).data
  const ms = detail?.modules
  if (!detail || !ms) return null
  const { owner: o, name: n } = detail.repo
  const links = { ...linksOf(o, n), panel: (p: string) => `#${anchor(p)}` }
  const nodes = build(ms.nodes, links, false)
  if (!nodes) return null
  const problems = [...ms.problems, ...ms.nodes.flatMap((m) => m.problems.map((p) => ({ ...p, pointer: m.path || p.pointer })))]
  return (
    <section aria-labelledby="modules" className="flex min-w-0 flex-col gap-3">
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <h2 id="modules" className="text-lg font-semibold">
          Modules
        </h2>
        <p className="text-sm text-muted-foreground">
          {detail.repo.monorepo ? modulesLine(detail.repo.monorepo.modules, ms.nodes) : ""}
          {ms.runner && ` · run with ${ms.runner}`} · {ms.read.files} of {ms.read.of} build files read
        </p>
      </div>
      <PanelTree nodes={nodes} />
      <Bridges bridges={bridges(ms.nodes)} />
      {problems.length > 0 && (
        <Alert variant="warn">
          <ul className="list-disc pl-5 text-sm">
            {problems.map((p, i) => (
              <li key={i}>
                {p.pointer && <code>{p.pointer}</code>} {p.message}
              </li>
            ))}
          </ul>
        </Alert>
      )}
    </section>
  )
}

/** PanelTree is the full tree, indented: a row per node with its label, path, language, build tool, version, role or kind and a
 * README marker; an aggregator's row carries the anchor the cards link to. */
function PanelTree({ nodes, depth = 0 }: { nodes: Node[]; depth?: number }) {
  return (
    <ul className={cn("flex min-w-0 flex-col", depth > 0 && "ml-3 border-l border-border pl-3")}>
      {nodes.map((n) => (
        <li
          key={n.key}
          id={n.kind === "heading" && n.module ? anchor(n.module.path) : undefined}
          className="min-w-0 scroll-mt-20"
        >
          <PanelRow n={n} />
          {n.children.length > 0 && <PanelTree nodes={n.children} depth={depth + 1} />}
        </li>
      ))}
    </ul>
  )
}

function PanelRow({ n }: { n: Node }) {
  const m = n.module
  return (
    <div className="flex min-w-0 flex-wrap items-baseline gap-x-2 gap-y-0.5 py-1 text-sm">
      {n.kind === "module" && (
        <span aria-hidden="true" className={cn("size-2 flex-none self-center rounded-full", dotOf(n.language))} />
      )}
      {n.href ? (
        <Link
          href={n.href}
          className={cn("break-all hover:text-primary hover:underline", n.kind === "heading" && "font-semibold")}
        >
          {n.label}
        </Link>
      ) : (
        <span className={cn("break-all", n.kind === "folder" && "font-mono", n.kind === "count" && "text-muted-foreground")}>
          {n.label}
        </span>
      )}
      {m && m.path !== "" && <code className="text-xs break-all text-muted-foreground">{m.path}</code>}
      {m && <span className="text-xs text-muted-foreground">{noteOf(m)}</span>}
      {m?.version && <span className="font-mono text-xs text-muted-foreground">{m.version}</span>}
      {m?.contracts?.map((c) => (
        <span key={c} className="text-xs text-muted-foreground">
          API: <code>{c}</code>
        </span>
      ))}
      {m?.readme && <Badge>README</Badge>}
    </div>
  )
}

/** ModuleView is one module's page: its build file, its place in the repository, what it uses and what uses it, what it publishes
 * and its own README. */
export function ModuleView({ owner, name, path }: { owner: string; name: string; path: string }) {
  const { data, error } = useQuery(moduleQuery(api, owner, name, path))
  const detail = useQuery(repoQuery(api, owner, name)).data
  const o = detail?.repo.owner ?? owner
  const n = detail?.repo.name ?? name
  const m = data?.module
  const label = m?.label || path.split("/").at(-1) || path
  const nodes = detail?.modules?.nodes ?? []
  const labelOf = (p: string) => nodes.find((x) => x.path === p)?.label || p.split("/").at(-1) || p
  return (
    <>
      <PageHeader
        title={label}
        meta={data && <FreshnessBadge freshness={data.freshness} />}
        trail={crumbs.module(o, n, detail?.group, trail(o, n, nodes, path), path, label)}
      >
        <p className="flex flex-wrap gap-x-3 text-sm text-muted-foreground">
          <span>
            Module of{" "}
            <Link href={`${repoPath(o, n)}#modules`} className="text-foreground hover:underline">
              {o}/{n}
            </Link>
          </span>
          <code>{path}</code>
        </p>
      </PageHeader>
      {error && !data && <ProblemAlert error={error} />}
      {data && m && (
        <div className="grid gap-6 lg:grid-cols-[1fr_18rem]">
          <div className="flex min-w-0 flex-col gap-6">
            {data.readme ? (
              <article aria-label={`README of ${label}`}>
                <Diagrams>
                  <SafeHtml html={withoutLeadingH1(data.readme.html)} className="doc" />
                </Diagrams>
              </article>
            ) : (
              <p className="text-sm text-muted-foreground">This module has no README of its own.</p>
            )}
            {data.dependencies.length > 0 && (
              <section aria-labelledby="dependencies" className="flex flex-col gap-2">
                <h2 id="dependencies" className="text-lg font-semibold">
                  Dependencies
                </h2>
                <DependencyTable deps={data.dependencies} module={(p) => modulePath(o, n, p)} />
              </section>
            )}
          </div>
          <div className="flex min-w-0 flex-col gap-4">
            <Card aria-labelledby="build">
              <CardTitle id="build">Build file</CardTitle>
              <dl className="mt-2 grid grid-cols-[auto_1fr] gap-x-3 gap-y-1 text-sm">
                <Fact label="Name" value={m.name} code />
                <Fact label="Version" value={m.version} code />
                <Fact label="Language" value={m.language} />
                <Fact label="Build tool" value={m.buildTool} />
                <Fact label="Kind" value={m.kind === "module" && !m.role ? "" : noteOf(m)} />
                <Fact label="Toolchains" value={m.toolchains.map((t) => `${t.name} ${t.version}`).join(", ")} />
                <Fact label="API" value={m.contracts?.join(", ") ?? ""} code />
              </dl>
            </Card>
            <Card aria-labelledby="place">
              <CardTitle id="place">In the repository</CardTitle>
              <dl className="mt-2 grid grid-cols-[auto_1fr] gap-x-3 gap-y-1 text-sm">
                <Refs label="Part of" refs={data.parent ? [data.parent] : []} href={(p) => trailHref(o, n, nodes, p)} />
                <Refs label="Members" refs={data.members} href={(p) => trailHref(o, n, nodes, p)} />
                <Refs
                  label="Uses"
                  refs={m.links
                    .filter((l) => nodes.some((x) => x.path === l.to))
                    .map((l) => ({ path: l.to, label: labelOf(l.to), kind: l.kind }))}
                  href={(p) => modulePath(o, n, p)}
                />
                <Refs label="Used in" refs={data.usedIn} href={(p) => modulePath(o, n, p)} />
              </dl>
              <div className="mt-2">
                <Bridges bridges={bridges(nodes).filter((b) => b.path === path)} />
              </div>
            </Card>
            {(data.usedBy.length > 0 || data.package) && (
              <Card aria-labelledby="outside">
                <CardTitle id="outside">Beyond the repository</CardTitle>
                <dl className="mt-2 grid grid-cols-[auto_1fr] gap-x-3 gap-y-1 text-sm">
                  {data.package && (
                    <>
                      <dt className="text-muted-foreground">Publishes</dt>
                      <dd className="break-all">
                        {data.package.url ? (
                          <a href={data.package.url} className="hover:underline" rel="noreferrer">
                            {data.package.name}
                          </a>
                        ) : (
                          data.package.name
                        )}{" "}
                        <span className="font-mono text-muted-foreground">{data.package.version}</span>
                      </dd>
                    </>
                  )}
                  {data.usedBy.length > 0 && (
                    <>
                      <dt className="text-muted-foreground">Used by</dt>
                      <dd>
                        <ul>
                          {data.usedBy.map((u) => (
                            <li key={u.address}>
                              <Link
                                href={u.owner && u.name ? repoPath(u.owner, u.name) : addressPath(u.address)}
                                className="hover:underline"
                              >
                                {u.owner && u.name ? `${u.owner}/${u.name}` : u.address}
                              </Link>
                            </li>
                          ))}
                        </ul>
                      </dd>
                    </>
                  )}
                </dl>
              </Card>
            )}
          </div>
        </div>
      )}
    </>
  )
}

function Fact({ label, value, code }: { label: string; value: string; code?: boolean }) {
  if (!value) return null
  return (
    <>
      <dt className="text-muted-foreground">{label}</dt>
      <dd className="min-w-0 break-all">{code ? <code>{value}</code> : value}</dd>
    </>
  )
}

function Refs({ label, refs, href }: { label: string; refs: Schemas["ModuleRef"][]; href: (path: string) => string }) {
  if (refs.length === 0) return null
  return (
    <>
      <dt className="text-muted-foreground">{label}</dt>
      <dd className="min-w-0">
        <ul>
          {refs.map((r) => (
            <li key={r.path}>
              <Link href={href(r.path)} className="break-all hover:underline">
                {r.label}
              </Link>
              {r.kind === "declared" && (
                <span className="text-muted-foreground" title="The repository's scp.yaml declares it; no build file shows it">
                  {" "}
                  · declared
                </span>
              )}
            </li>
          ))}
        </ul>
      </dd>
    </>
  )
}
