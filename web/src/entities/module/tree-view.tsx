import Link from "next/link"
import { cn } from "@/lib/cn"
import { dotOf } from "./language"
import type { Bridge, Node } from "./tree"

/** Tree draws a tree of modules as nested lists joined by lines: each row a dot in its language, its name and its note. */
export function Tree({ nodes, className }: { nodes: Node[]; className?: string }) {
  return (
    <ul className={cn("min-w-0 pl-[7px]", className)}>
      {nodes.map((n) => (
        <li
          key={n.key}
          className="relative min-w-0 pl-[18px] leading-6 before:absolute before:top-0 before:bottom-0 before:left-0 before:border-l-[1.5px] before:border-muted-foreground/60 after:absolute after:top-3 after:left-0 after:w-3 after:border-t-[1.5px] after:border-muted-foreground/60 last:before:bottom-auto last:before:h-3"
        >
          <Row n={n} />
          {n.children.length > 0 && <Tree nodes={n.children} />}
        </li>
      ))}
    </ul>
  )
}

function Row({ n }: { n: Node }) {
  const label = (
    <span className={cn("truncate", n.kind === "folder" && "font-mono", n.kind === "heading" && "font-semibold")}>{n.label}</span>
  )
  return (
    <div className="flex min-w-0 items-center gap-1.5">
      {n.kind === "module" && <span aria-hidden="true" className={cn("size-2 flex-none rounded-full", dotOf(n.language))} />}
      {n.href ? (
        <Link
          prefetch={false}
          href={n.href}
          className="flex min-w-0 hover:text-primary hover:underline"
          title={[n.label, n.note].filter(Boolean).join(" · ")}
        >
          {label}
        </Link>
      ) : (
        <span className={cn("flex min-w-0", n.kind === "count" && "text-muted-foreground")}>{label}</span>
      )}
      {n.note && <span className="ml-auto flex-none pl-2 text-[11px] text-muted-foreground">{n.note}</span>}
    </div>
  )
}

/** Bridges are the links between languages, a line each under a tree. */
export function Bridges({ bridges }: { bridges: Bridge[] }) {
  if (bridges.length === 0) return null
  return (
    <ul aria-label="Links between languages" className="flex flex-col gap-0.5 text-xs text-muted-foreground">
      {bridges.map((b) => (
        <li key={`${b.path} ${b.via}`} className="flex min-w-0 items-center gap-1.5">
          <svg viewBox="0 0 24 24" aria-hidden="true" className="size-3.5 flex-none fill-none stroke-current stroke-2">
            <path d="M10 13a5 5 0 0 0 7.5.5l3-3a5 5 0 0 0-7-7l-1.7 1.7" />
            <path d="M14 11a5 5 0 0 0-7.5-.5l-3 3a5 5 0 0 0 7 7l1.7-1.7" />
          </svg>
          <span className="min-w-0 truncate">
            {b.from} → {b.to.join(", ")}
            {b.via && ` · ${b.via}`}
          </span>
        </li>
      ))}
    </ul>
  )
}
