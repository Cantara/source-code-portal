// The diagram frame (/_render/frame.html): draws one diagram a document page sends, inside a sandbox without allow-same-origin, so
// what the renderer makes of a repository's text never reaches the portal's page. It answers with its height and title, zooms and
// pans, fills the screen when the page asks, and exports SVG or PNG. design/content.md, "Diagrams".
import { parentMessage, type DiagramKind, type ExportFormat, type FrameMessage, type Theme } from "../src/lib/diagram-protocol"
import { colours, contrast, parsed, readableOn, type Colours } from "./colours"
import "./frame.css"

/** A renderer draws a source as SVG; plain asks for SVG text labels only (no HTML in foreignObject), which a canvas can paint. */
type Renderer = { draw: (source: string, c: Colours, plain?: boolean) => Promise<string> }

const renderers: Record<DiagramKind, () => Promise<Renderer>> = {
  mermaid: () => import("./mermaid"),
}

const root = document.documentElement
const view = document.getElementById("view") as HTMLDivElement
const stage = document.getElementById("stage") as HTMLDivElement
const zoomBar = document.querySelector(".zoom") as HTMLDivElement

let seq = 0
let shown: { kind: DiagramKind; source: string; c: Colours } | undefined
let full = false
const at = { scale: 1, x: 0, y: 0 }

function post(m: FrameMessage, transfer: Transferable[] = []) {
  parent.postMessage(m, "*", transfer)
}

function svg(): SVGSVGElement | null {
  return stage.querySelector("svg")
}

function reportHeight() {
  const s = svg()
  if (full || !s) return
  post({ scp: "rendered", height: stage.offsetHeight, title: s.querySelector("title")?.textContent?.trim().slice(0, 300) ?? "" })
}

async function render(kind: DiagramKind, source: string, theme: Theme) {
  const n = ++seq
  const c = colours(theme)
  root.classList.toggle("dark", c.dark)
  root.style.setProperty("--fg", c.foreground)
  root.style.setProperty("--bg", c.card)
  root.style.setProperty("--border", c.border)
  try {
    const out = await (await renderers[kind]()).draw(source, c)
    if (n !== seq) return
    stage.innerHTML = out
    shown = { kind, source, c }
    readable(stage)
    zoomBar.hidden = false
    fit()
    reportHeight()
  } catch (e) {
    if (n !== seq) return
    stage.replaceChildren()
    zoomBar.hidden = true
    post({ scp: "failed", message: (e instanceof Error ? e.message : String(e)).slice(0, 2_000) })
  }
}

const shapes = "rect, polygon, circle, ellipse, path"
const labels = "foreignObject span, foreignObject div, foreignObject p, text, tspan"

/**
 * readable gives a node's label an ink that reads on its fill when the diagram set a fill of its own (classDef, style) and kept the
 * theme's ink: a light fill in the dark theme, a dark one in the light theme.
 */
function readable(el: Element) {
  for (const node of el.querySelectorAll("g.node")) {
    const shape = node.querySelector(shapes)
    const fill = shape && parsed(getComputedStyle(shape).fill)
    if (!fill) continue
    for (const label of node.querySelectorAll<HTMLElement | SVGElement>(labels)) {
      const css = getComputedStyle(label)
      const ink = parsed(label instanceof SVGElement ? css.fill : css.color)
      if (!ink || contrast(fill, ink) >= 4.5) continue
      const better = readableOn(fill)
      label.style.setProperty(label instanceof SVGElement ? "fill" : "color", better, "important")
    }
  }
}

function apply() {
  stage.style.transform = at.scale === 1 && at.x === 0 && at.y === 0 ? "" : `translate(${at.x}px, ${at.y}px) scale(${at.scale})`
  root.classList.toggle("zoomed", at.scale !== 1)
}

function fit() {
  at.scale = 1
  at.x = 0
  at.y = 0
  apply()
}

function zoom(factor: number, px = view.clientWidth / 2, py = view.clientHeight / 2) {
  const scale = Math.min(Math.max(at.scale * factor, 0.25), 8)
  at.x = px - (px - at.x) * (scale / at.scale)
  at.y = py - (py - at.y) * (scale / at.scale)
  at.scale = scale
  apply()
}

zoomBar.addEventListener("click", (e) => {
  const b = (e.target as Element).closest<HTMLButtonElement>("button[data-zoom]")
  if (b?.dataset.zoom === "in") zoom(1.25)
  else if (b?.dataset.zoom === "out") zoom(0.8)
  else if (b?.dataset.zoom === "fit") fit()
})

// A wheel zooms with Ctrl or ⌘ (and a trackpad's pinch, which browsers send so), or in full screen; otherwise the page scrolls.
view.addEventListener(
  "wheel",
  (e) => {
    if (!full && !e.ctrlKey && !e.metaKey) return
    e.preventDefault()
    const r = view.getBoundingClientRect()
    zoom(Math.exp(-e.deltaY / 300), e.clientX - r.left, e.clientY - r.top)
  },
  { passive: false },
)

let drag: { id: number; x: number; y: number } | undefined
view.addEventListener("pointerdown", (e) => {
  if (at.scale === 1 && !full) return
  drag = { id: e.pointerId, x: e.clientX - at.x, y: e.clientY - at.y }
  view.setPointerCapture(e.pointerId)
  root.classList.add("panning")
})
view.addEventListener("pointermove", (e) => {
  if (drag?.id !== e.pointerId) return
  at.x = e.clientX - drag.x
  at.y = e.clientY - drag.y
  apply()
})
const endDrag = () => {
  drag = undefined
  root.classList.remove("panning")
}
view.addEventListener("pointerup", endDrag)
view.addEventListener("pointercancel", endDrag)

addEventListener("keydown", (e) => {
  if (e.key === "+" || e.key === "=") zoom(1.25)
  else if (e.key === "-") zoom(0.8)
  else if (e.key === "0") fit()
})

new ResizeObserver(reportHeight).observe(stage)

// A diagram's links (Mermaid's click … href) do nothing: the frame's document stays this one.
stage.addEventListener(
  "click",
  (e) => {
    if (e.target instanceof Element && e.target.closest("a")) e.preventDefault()
  },
  true,
)

/** exported returns the drawing as a standalone SVG document. */
function exported(s: SVGSVGElement): string {
  const copy = s.cloneNode(true) as SVGSVGElement
  copy.setAttribute("xmlns", "http://www.w3.org/2000/svg")
  const box = s.viewBox.baseVal
  if (box && box.width > 0) {
    copy.setAttribute("width", String(Math.ceil(box.width)))
    copy.setAttribute("height", String(Math.ceil(box.height)))
    copy.style.removeProperty("max-width")
  }
  return new XMLSerializer().serializeToString(copy)
}

async function png(text: string): Promise<ArrayBuffer> {
  const doc = new DOMParser().parseFromString(text, "image/svg+xml").documentElement
  const box = (doc as unknown as SVGSVGElement).viewBox?.baseVal
  const w = Math.ceil(box?.width || Number.parseFloat(doc.getAttribute("width") ?? "") || 800)
  const h = Math.ceil(box?.height || Number.parseFloat(doc.getAttribute("height") ?? "") || 600)
  const ratio = Math.min(2, 16_000 / Math.max(w, h))
  const url = URL.createObjectURL(new Blob([text], { type: "image/svg+xml" }))
  try {
    const img = new Image()
    img.src = url
    await img.decode()
    const canvas = document.createElement("canvas")
    canvas.width = Math.ceil(w * ratio)
    canvas.height = Math.ceil(h * ratio)
    const ctx = canvas.getContext("2d")
    if (!ctx) throw new Error("no canvas")
    ctx.fillStyle = shown?.c.card ?? "#ffffff"
    ctx.fillRect(0, 0, canvas.width, canvas.height)
    ctx.drawImage(img, 0, 0, canvas.width, canvas.height)
    const blob = await new Promise<Blob | null>((ok) => canvas.toBlob(ok, "image/png"))
    if (!blob) throw new Error("no PNG")
    return await blob.arrayBuffer()
  } finally {
    URL.revokeObjectURL(url)
  }
}

/** plainCopy draws the diagram again with SVG text labels, off screen, and returns it as a standalone document for a canvas. */
async function plainCopy(): Promise<string> {
  if (!shown) throw new Error("nothing drawn")
  const out = await (await renderers[shown.kind]()).draw(shown.source, shown.c, true)
  const host = document.createElement("div")
  host.className = "offscreen"
  host.innerHTML = out
  document.body.append(host)
  try {
    const s = host.querySelector("svg")
    if (!s) throw new Error("nothing drawn")
    readable(host)
    return exported(s)
  } finally {
    host.remove()
  }
}

async function exportAs(format: ExportFormat) {
  const s = svg()
  try {
    if (!s) throw new Error("nothing drawn")
    const data = format === "svg" ? new TextEncoder().encode(exported(s)).buffer : await png(await plainCopy())
    post({ scp: "exported", format, data }, [data])
  } catch {
    post({ scp: "unexported", format })
  }
}

addEventListener("message", (e: MessageEvent) => {
  if (e.source !== parent) return
  const m = parentMessage(e.data)
  if (!m) return
  if (m.scp === "render") void render(m.kind, m.source, m.theme)
  else if (m.scp === "export") void exportAs(m.format)
  else {
    full = m.full
    root.classList.toggle("full", full)
    fit()
    if (!full) reportHeight()
  }
})

post({ scp: "ready" })
