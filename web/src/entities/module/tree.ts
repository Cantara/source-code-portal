import type { Schemas } from "@/lib/api/client"

type Module = Schemas["Module"]

/** maxChildren is how many children a node of the card's tree shows; more collapse to "N · language". */
export const maxChildren = 8
/** maxTop is how many rows the top level of the card's tree shows; the rest are one count. */
export const maxTop = 12
/** maxLevels is how many levels below the repository the card's tree shows; deeper ones collapse into "+N deeper". */
export const maxLevels = 3

/**
 * Node is one row of a drawn tree: a module (a link to its page, or to the repository for the root module), a nested aggregator
 * (a heading linking to its group in the repository page's Modules panel), a folder that gathers modules (`crates/`), or a count
 * that stands for what is not drawn.
 */
export interface Node {
  kind: "module" | "heading" | "folder" | "count"
  key: string
  label: string
  /** note is the language and build tool, the role or kind, or a count */
  note: string
  /** language colours the dot; empty for a heading, folder or count */
  language: string
  href?: string
  /** module is the module a module or heading row draws */
  module?: Module
  children: Node[]
}

/** Bridge is a line under the tree: a module (its path, and its label as drawn) and the modules of another language (or a pair) it links to. */
export interface Bridge {
  path: string
  from: string
  to: string[]
  via: string
}

const roleNotes: Record<string, string> = {
  samples: "sample",
  deploy: "deploy",
  docs: "docs",
  test: "test kit",
  bench: "load test",
  tools: "tool",
  "bridge-client": "bridge client",
}

/** noteOf is what a module's row says beside its name: its role or kind, else its language and build tool. */
export function noteOf(m: Module): string {
  if (m.kind === "bom") return "BOM"
  if (m.kind === "aggregator") return "aggregator"
  if (m.role) return roleNotes[m.role] ?? m.role
  return [m.language, m.buildTool].filter(Boolean).join(" · ")
}

/** counted reports whether a module counts: a module (not an aggregator or BOM) without a role, or a bridge client (MR8b). */
export const counted = (m: Module) => m.kind === "module" && (!m.role || m.role === "bridge-client")

/** summary is "78 · Rust, Python" for modules: how many, then their languages, the most common first. */
export function summary(ms: Module[], prefix = ""): string {
  return [`${prefix}${ms.length}`, languages(ms).slice(0, 2).join(", ")].filter(Boolean).join(" · ")
}

/** languages are the languages of modules, the most common first. */
export function languages(ms: Module[]): string[] {
  const n = new Map<string, number>()
  for (const m of ms) if (m.language) n.set(m.language, (n.get(m.language) ?? 0) + 1)
  return [...n].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0])).map(([l]) => l)
}

/** Links are how a drawn tree reaches pages: a module's page and the repository page's Modules panel at a path. */
export interface Links {
  module: (path: string) => string
  repo: string
  /** panel is the address of a nested aggregator's group in the Modules panel; on that page itself only the fragment */
  panel: (path: string) => string
}

/** anchor is the id of a module's group in the Modules panel. */
export const anchor = (path: string) => `modules-${path.replaceAll(/[^A-Za-z0-9_-]/g, "-")}`

const parentOf = (m: Module) => m.parent ?? ""

/**
 * build is a repository's tree as the card draws it, from its nodes in depth-first order: the top level below the repository,
 * each node's children in order, a folder of two or more modules that is not a node a branch of its own, more than maxChildren
 * children collapsed to a count, and below maxLevels levels a count of what is deeper. Every module node links to its page; the
 * root module links to the repository; a nested aggregator is a heading linking to the Modules panel. null when it is no tree:
 * fewer than two nodes.
 */
export function build(nodes: Module[], links: Links, limit = true): Node[] | null {
  if (nodes.length < 2) return null
  const kids = new Map<string, Module[]>()
  for (const m of nodes) {
    if (m.path === "") continue
    const p = parentOf(m)
    kids.set(p, [...(kids.get(p) ?? []), m])
  }
  const under = (path: string): Module[] => (kids.get(path) ?? []).flatMap((m) => [m, ...under(m.path)])

  const node = (m: Module, level: number): Node => {
    // The root module is the top level's first row, beside the others, not their parent.
    const children = m.path === "" || (level >= maxLevels && limit) ? [] : level0(m.path, kids.get(m.path) ?? [], level + 1)
    const deeper = m.path !== "" && level >= maxLevels && limit ? under(m.path).length : 0
    const base = { key: m.path, label: m.label || m.path.split("/").at(-1) || m.path, language: "", module: m }
    const out: Node =
      m.kind === "aggregator"
        ? {
            ...base,
            kind: "heading",
            note: `aggregator · ${under(m.path).filter(counted).length}`,
            href: links.panel(m.path),
            children,
          }
        : {
            ...base,
            kind: "module",
            note: noteOf(m),
            language: m.language,
            href: m.path === "" ? links.repo : links.module(m.path),
            children,
          }
    if (deeper > 0)
      out.children = [
        { kind: "count", key: `${m.path}/+deeper`, label: `+${deeper} deeper`, note: "", language: "", children: [] },
      ]
    return out
  }

  // level0 draws the children of the node at parent, gathering those that share a folder of their own.
  const level0 = (parent: string, ms: Module[], level: number): Node[] => {
    const prefix = parent === "" ? "" : `${parent}/`
    const folderOf = (m: Module) => {
      if (!m.path.startsWith(prefix)) return "" // listed from outside its parent's directory: drawn as itself
      const rest = m.path.slice(prefix.length).split("/")
      return rest.length > 1 ? (rest[0] ?? "") : ""
    }
    const byFolder = new Map<string, Module[]>()
    for (const m of ms) {
      const f = folderOf(m)
      if (f) byFolder.set(f, [...(byFolder.get(f) ?? []), m])
    }
    const isNode = new Set(nodes.map((m) => m.path))
    const done = new Set<string>()
    const out: Node[] = []
    for (const m of ms) {
      const f = folderOf(m)
      const group = f ? (byFolder.get(f) ?? []) : []
      if (group.length >= 2 && !isNode.has(prefix + f)) {
        if (done.has(f)) continue
        done.add(f)
        const folder: Node = { kind: "folder", key: `${prefix}${f}/`, label: `${f}/`, note: "", language: "", children: [] }
        if (limit && level >= maxLevels) {
          folder.note = summary(group.flatMap((g) => [g, ...under(g.path)]).filter(counted))
        } else {
          folder.children = group.map((g) => node(g, level + 1))
          collapse(folder, group, true)
        }
        out.push(folder)
        continue
      }
      out.push(node(m, level))
    }
    return out
  }

  // collapse puts a count in place of more than maxChildren children: on a folder as its note, else as one child.
  const collapse = (n: Node | null, ms: Module[], folder: boolean): void => {
    if (!limit || !n || n.children.length <= maxChildren) return
    const all = ms.flatMap((m) => [m, ...under(m.path)]).filter(counted)
    if (folder) {
      n.note = summary(all)
      n.children = []
    } else {
      n.children = [{ kind: "count", key: `${n.key}/+count`, label: summary(all), note: "", language: "", children: [] }]
    }
  }

  const root = nodes.find((m) => m.path === "")
  const top = level0("", kids.get("") ?? [], 1)
  const all: Node[] = root ? [node(root, 1), ...top] : top
  // A node's children past maxChildren collapse; the top level too.
  const walk = (ns: Node[]) => {
    for (const n of ns) {
      if ((n.kind === "module" || n.kind === "heading") && n.key !== "") collapse(n, kids.get(n.key) ?? [], false)
      walk(n.children)
    }
  }
  walk(all)
  if (limit && all.length > maxTop) {
    const rest = all.slice(maxTop - 1)
    const ms = nodes.filter((m) =>
      rest.some((n) => m.path === n.key || m.path.startsWith(n.key.endsWith("/") ? n.key : `${n.key}/`)),
    )
    return [
      ...all.slice(0, maxTop - 1),
      { kind: "count", key: "+more", label: summary(ms.filter(counted), "+"), note: "", language: "", children: [] },
    ]
  }
  return all
}

/**
 * bridges are the lines under a tree: the links between languages (UniFFI, a Tauri or napi-rs pair's own half, maturin,
 * wasm-pack), the contracts a module generates from, the links the repository's scp.yaml declares, and a dependency between modules
 * of different languages; one line per module and what links it.
 */
export function bridges(nodes: Module[]): Bridge[] {
  const at = new Map(nodes.map((m) => [m.path, m]))
  const out: Bridge[] = []
  for (const m of nodes) {
    const shown = m.links.filter((l) => {
      const t = at.get(l.to)
      if (l.kind !== "build") return true
      return !!t && !!m.language && !!t.language && t.language !== m.language
    })
    // A pair's half is no module: it is named by its directory below the module.
    const label = (p: string) => at.get(p)?.label || (m.path && p.startsWith(`${m.path}/`) ? p.slice(m.path.length + 1) : p)
    const byVia = new Map<string, string[]>()
    for (const l of shown) {
      // A link the repository's scp.yaml declares says so; a bridge names its tool, a contract its file.
      const via = l.kind === "build" ? "" : l.kind === "declared" ? "declared" : l.via
      byVia.set(via, [...(byVia.get(via) ?? []), label(l.to)])
    }
    for (const [via, to] of byVia) out.push({ path: m.path, from: m.label || m.path, to, via })
  }
  return out
}
