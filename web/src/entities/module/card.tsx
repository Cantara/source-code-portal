import Link from "next/link"
import type { Schemas } from "@/lib/api/client"
import { plural } from "@/lib/format"
import { modulePath, repoPath } from "@/lib/paths"
import { Bridges, Tree } from "./tree-view"
import { anchor, bridges, build, counted, languages, type Links } from "./tree"

/** linksOf are the addresses a repository's tree links to. */
export const linksOf = (owner: string, name: string): Links => ({
  module: (p) => modulePath(owner, name, p),
  repo: repoPath(owner, name),
  panel: (p) => `${repoPath(owner, name)}#${anchor(p)}`,
})

/** modulesLine is "11 modules · Java" or "7 modules · 3 languages": the modules that count and their languages. */
export function modulesLine(count: number, nodes: Schemas["Module"][]): string {
  const langs = languages(nodes.filter(counted))
  const l = langs.length === 1 ? langs[0] : langs.length > 1 ? plural(langs.length, "language", "languages") : ""
  return [plural(count, "module", "modules"), l].filter(Boolean).join(" · ")
}

/** MonorepoTree is a repository of several modules on a product's card: its name, its count and its tree, then the links between languages. */
export function MonorepoTree({ tree }: { tree: Schemas["MonorepoTree"] }) {
  const nodes = build(tree.nodes, linksOf(tree.owner, tree.name))
  if (!nodes) return null
  return (
    <section aria-label={`Modules of ${tree.name}`} className="flex min-w-0 flex-col gap-1 border-t border-border/60 pt-2">
      <div className="flex min-w-0 items-center gap-1.5 text-sm font-semibold">
        <svg viewBox="0 0 24 24" aria-hidden="true" className="size-3.5 flex-none fill-none stroke-muted-foreground stroke-2">
          <path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z" />
        </svg>
        <Link
          prefetch={false}
          href={`${repoPath(tree.owner, tree.name)}#modules`}
          className="truncate hover:text-primary hover:underline"
        >
          {tree.name}
        </Link>
        <span className="ml-auto flex-none text-xs font-normal whitespace-nowrap text-muted-foreground">
          {modulesLine(tree.modules, tree.nodes)}
        </span>
      </div>
      <Tree nodes={nodes} className="text-[12.5px]" />
      <Bridges bridges={bridges(tree.nodes)} />
    </section>
  )
}
