import type { Schemas } from "@/lib/api/client"
import type { Crumb } from "@/lib/crumbs"
import { modulePath, repoPath } from "@/lib/paths"
import { anchor } from "@/entities/module/tree"

type Module = Schemas["Module"]

/** trail is a module's parents, outermost first, from the repository's tree: a module's own page, an aggregator's group in the panel. */
export function trail(owner: string, name: string, nodes: Module[], path: string): Crumb[] {
  const at = new Map(nodes.map((m) => [m.path, m]))
  const out: Crumb[] = []
  for (let p = at.get(path)?.parent; p && out.length < 64; p = at.get(p)?.parent) {
    const m = at.get(p)
    out.unshift({
      name: m?.label || p,
      path: m?.kind === "aggregator" ? `${repoPath(owner, name)}#${anchor(p)}` : modulePath(owner, name, p),
    })
  }
  return out
}

/** trailHref is where a module of the repository is read: its page, or an aggregator's group in the Modules panel. */
export const trailHref = (owner: string, name: string, nodes: Module[], p: string) =>
  nodes.find((m) => m.path === p)?.kind === "aggregator" ? `${repoPath(owner, name)}#${anchor(p)}` : modulePath(owner, name, p)
