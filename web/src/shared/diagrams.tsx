"use client"

import { lazy, Suspense, useEffect, useRef, useState, type ReactNode } from "react"
import { createPortal } from "react-dom"
import { kindOf, maxSource } from "@/lib/diagram-protocol"
import type { Block } from "./diagram"

// The drawing's controls load only on a page that has a diagram.
const Diagram = lazy(() => import("./diagram"))

let keys = 0

/**
 * Diagrams draws the diagram code blocks of the server's HTML inside it (```mermaid): each in a sandboxed frame placed before its
 * block, which stays in the page as the source and as what readers see without JavaScript. The HTML itself is never changed but for
 * the block's hidden attribute.
 */
export function Diagrams({ children, className }: { children: ReactNode; className?: string }) {
  const ref = useRef<HTMLDivElement>(null)
  const [blocks, setBlocks] = useState<Block[]>([])

  useEffect(() => {
    const root = ref.current
    if (!root) return
    const scan = () => {
      const found: Block[] = []
      for (const code of root.querySelectorAll<HTMLElement>("pre > code[class*='language-']")) {
        const pre = code.parentElement
        const kind = kindOf(code.className)
        const source = code.textContent ?? ""
        if (!pre || !kind || pre.dataset.diagram !== undefined || source.trim() === "" || source.length > maxSource) continue
        pre.dataset.diagram = kind
        const host = document.createElement("div")
        pre.before(host)
        found.push({ key: ++keys, host, pre, kind, source })
      }
      setBlocks((now) => {
        const kept = now.filter((b) => b.host.isConnected)
        return found.length === 0 && kept.length === now.length ? now : [...kept, ...found]
      })
    }
    scan()
    const watch = new MutationObserver(scan)
    watch.observe(root, { childList: true, subtree: true })
    return () => watch.disconnect()
  }, [])

  return (
    <div ref={ref} className={className}>
      {children}
      {blocks.map((b) =>
        createPortal(
          <Suspense>
            <Diagram block={b} />
          </Suspense>,
          b.host,
          String(b.key),
        ),
      )}
    </div>
  )
}
