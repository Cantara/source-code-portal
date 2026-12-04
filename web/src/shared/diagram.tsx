"use client"

import { useCallback, useEffect, useRef, useState, useSyncExternalStore } from "react"
import { cn } from "@/lib/cn"
import {
  exportFormats,
  frameMessage,
  type DiagramKind,
  type ExportFormat,
  type ParentMessage,
  type Theme,
} from "@/lib/diagram-protocol"

/** The diagram frame: sandboxed, served by scp from the bundle's render/ (web/render). */
export const framePath = "/_render/frame.html"

/** Block is one diagram code block: the element the drawing is placed in, the block itself and its source. */
export type Block = { key: number; host: HTMLElement; pre: HTMLElement; kind: DiagramKind; source: string }

function subscribeDark(change: () => void) {
  const watch = new MutationObserver(change)
  watch.observe(document.documentElement, { attributes: true, attributeFilter: ["class", "style"] })
  return () => watch.disconnect()
}

/** useDark follows the page's theme: the dark class the theme toggle sets. */
function useDark(): boolean {
  return useSyncExternalStore(
    subscribeDark,
    () => document.documentElement.classList.contains("dark"),
    () => false,
  )
}

/** themeOf reads the colours and font the page draws with (a deployment's theme included). */
export function themeOf(el: Element, dark: boolean): Theme {
  const css = getComputedStyle(el)
  const v = (name: string) => css.getPropertyValue(name).trim().slice(0, 200)
  return {
    dark,
    font: css.fontFamily.slice(0, 200),
    background: v("--background"),
    foreground: v("--foreground"),
    muted: v("--muted"),
    mutedForeground: v("--muted-foreground"),
    border: v("--border"),
    primary: v("--primary"),
    card: v("--card"),
  }
}

/** What a block is called on the page (the frame's title and the toolbar's label), and in a sentence. */
const names: Record<DiagramKind, string> = {
  mermaid: "Mermaid diagram",
  graphviz: "Graphviz graph",
  geojson: "Map",
  topojson: "Map",
  stl: "3D model",
}
const nouns: Record<DiagramKind, string> = {
  mermaid: "diagram",
  graphviz: "graph",
  geojson: "map",
  topojson: "map",
  stl: "model",
}

/** answerTimeout is how long the frame has to draw (or refuse) a diagram after it is made. */
export const answerTimeout = 20_000

const tool =
  "rounded px-2 py-0.5 text-xs text-muted-foreground hover:bg-accent hover:text-accent-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"

/** Diagram draws one block in the frame, with its controls: source, copy, SVG, PNG and full screen. */
export default function Diagram({ block }: { block: Block }) {
  const { pre, kind, source } = block
  const box = useRef<HTMLElement>(null)
  const frame = useRef<HTMLIFrameElement>(null)
  const dark = useDark()
  const [near, setNear] = useState(false)
  const [ready, setReady] = useState(false)
  const [state, setState] = useState<"drawing" | "drawn" | "failed">("drawing")
  const [error, setError] = useState("")
  const [height, setHeight] = useState(160)
  const [title, setTitle] = useState("")
  const [showSource, setShowSource] = useState(false)
  const [full, setFull] = useState(false)
  const [note, setNote] = useState("")

  const asked = useRef<ExportFormat | null>(null)

  const send = useCallback((m: ParentMessage) => {
    if (m.scp === "export") asked.current = m.format
    frame.current?.contentWindow?.postMessage(m, "*")
  }, [])

  // A frame that never answers (its script failed, the bundle has no render/, a proxy changed its policy) gives the source back.
  useEffect(() => {
    if (!near || state !== "drawing") return
    const t = setTimeout(() => {
      setError("the drawing frame did not answer")
      setState("failed")
    }, answerTimeout)
    return () => clearTimeout(t)
  }, [near, state])

  // The frame is made when the block comes near the screen.
  useEffect(() => {
    const el = box.current
    if (!el || near) return
    const io = new IntersectionObserver((es) => es.some((e) => e.isIntersecting) && setNear(true), { rootMargin: "600px" })
    io.observe(el)
    return () => io.disconnect()
  }, [near])

  // The source block is hidden while the drawing stands in for it.
  useEffect(() => {
    pre.toggleAttribute("hidden", state !== "failed" && !showSource)
    return () => {
      pre.toggleAttribute("hidden", false)
    }
  }, [pre, state, showSource])

  // Full screen holds the figure, so the toolbar stays; the frame's own button asks for it with the reader's click, which counts
  // as a click on this page too (user activation reaches a frame's ancestors).
  const toggleFull = useCallback(() => {
    const ask = document.fullscreenElement === box.current ? document.exitFullscreen() : box.current?.requestFullscreen()
    void ask?.catch(() => setNote("Full screen is not available here."))
  }, [])

  useEffect(() => {
    const on = (e: MessageEvent) => {
      if (!frame.current || e.source !== frame.current.contentWindow) return
      const m = frameMessage(e.data)
      if (!m) return
      switch (m.scp) {
        case "ready":
          setReady(true)
          break
        case "rendered":
          setHeight(m.height)
          setTitle(m.title)
          setState("drawn")
          break
        case "failed":
          setError(m.message)
          setState("failed")
          break
        case "exported":
          // Only the download the reader asked for.
          if (m.format === asked.current) save(m.format, m.data)
          asked.current = null
          break
        case "unexported":
          setNote(`This diagram cannot be saved as ${m.format.toUpperCase()}.`)
          break
        case "full":
          toggleFull()
          break
      }
    }
    addEventListener("message", on)
    return () => removeEventListener("message", on)
  }, [toggleFull])

  // Drawn on the frame's first word, and again when the theme changes.
  useEffect(() => {
    if (ready && box.current) send({ scp: "render", kind, source, theme: themeOf(box.current, dark) })
  }, [ready, dark, kind, source, send])

  useEffect(() => {
    const on = () => {
      const now = document.fullscreenElement === box.current
      setFull(now)
      send({ scp: "mode", full: now })
    }
    document.addEventListener("fullscreenchange", on)
    return () => document.removeEventListener("fullscreenchange", on)
  }, [send])

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(source)
      setNote("Source copied.")
    } catch {
      setNote("The clipboard is not available.")
    }
  }

  const label = title ? `${names[kind]}: ${title}` : names[kind]
  return (
    <figure ref={box} className={cn("diagram mb-4", state === "failed" && "mb-1")} data-state={state}>
      <div className="flex flex-wrap items-center justify-end gap-1" role="toolbar" aria-label={`${names[kind]} actions`}>
        {state !== "failed" && (
          <button type="button" className={tool} aria-pressed={showSource} onClick={() => setShowSource((s) => !s)}>
            {showSource ? "Diagram" : "Source"}
          </button>
        )}
        <button type="button" className={tool} onClick={() => void copy()}>
          Copy
        </button>
        {state === "drawn" && !showSource && (
          <>
            {exportFormats[kind].map((format) => (
              <button key={format} type="button" className={tool} onClick={() => send({ scp: "export", format })}>
                {format.toUpperCase()}
              </button>
            ))}
            <button type="button" className={tool} aria-pressed={full} onClick={toggleFull}>
              {full ? "Exit full screen" : "Full screen"}
            </button>
          </>
        )}
        <span className="text-xs text-muted-foreground" role="status">
          {note}
        </span>
      </div>
      {near && state !== "failed" && (
        <iframe
          ref={frame}
          src={framePath}
          sandbox="allow-scripts"
          referrerPolicy="no-referrer"
          title={label}
          height={height}
          hidden={showSource}
          className={cn("block w-full rounded-md border border-border bg-card", state === "drawing" && "animate-pulse")}
        />
      )}
      {!near && <div className="h-40 w-full rounded-md border border-border bg-card" aria-hidden="true" />}
      {state === "failed" && (
        <figcaption className="text-xs text-muted-foreground" role="note">
          This {nouns[kind]} could not be drawn: {error}
        </figcaption>
      )}
    </figure>
  )
}

const types: Record<ExportFormat, string> = { svg: "image/svg+xml", png: "image/png" }

/** save hands the frame's export to the browser as a download; the file is never shown in the page. */
function save(format: ExportFormat, data: ArrayBuffer) {
  const url = URL.createObjectURL(new Blob([data], { type: types[format] }))
  const a = document.createElement("a")
  a.href = url
  a.download = `diagram.${format}`
  a.click()
  setTimeout(() => URL.revokeObjectURL(url), 10_000)
}
