// The messages between a document page and the diagram frame (/_render/frame.html, web/render/). The frame is sandboxed without
// allow-same-origin, so its origin is opaque: each side checks the sender's window, and every message is read through these guards,
// never trusted as sent. design/content.md, "Diagrams".

/**
 * The fenced code languages drawn in the frame, by the frame's renderer for each (internal/feature/docs leaves them unhighlighted,
 * TestDiagramLanguages).
 */
export const diagramKinds = {
  mermaid: "mermaid",
  dot: "graphviz",
  graphviz: "graphviz",
  geojson: "geojson",
  topojson: "topojson",
  stl: "stl",
} as const satisfies Record<string, string>

export type DiagramKind = (typeof diagramKinds)[keyof typeof diagramKinds]

/** The longest source sent to the frame; a longer block stays code (Mermaid's and Graphviz's own limit is 50,000 characters). */
export const maxSource = 200_000

export type ExportFormat = "svg" | "png"

/** The files a drawing is saved as, by kind: a 3D model as a picture of its view. */
export const exportFormats: Record<DiagramKind, readonly ExportFormat[]> = {
  mermaid: ["svg", "png"],
  graphviz: ["svg", "png"],
  geojson: ["svg", "png"],
  topojson: ["svg", "png"],
  stl: ["png"],
}

/** The tallest a frame grows to on the page, in CSS pixels; a taller diagram is seen whole expanded. */
export const maxHeight = 4_000

/** The colours and font the page draws with, as CSS values (the frame turns each into sRGB). */
export type Theme = {
  dark: boolean
  font: string
  background: string
  foreground: string
  muted: string
  mutedForeground: string
  border: string
  primary: string
  card: string
}

export type ParentMessage =
  | { scp: "render"; kind: DiagramKind; source: string; theme: Theme }
  | { scp: "export"; format: ExportFormat }
  | { scp: "mode"; full: boolean }

export type FrameMessage =
  | { scp: "ready" }
  | { scp: "rendered"; height: number; title: string }
  | { scp: "failed"; message: string }
  | { scp: "exported"; format: ExportFormat; data: ArrayBuffer }
  | { scp: "unexported"; format: ExportFormat }
  | { scp: "full" } // the reader pressed the frame's expand button (or Esc while expanded): the page opens or closes the dialog

/** kindOf returns the diagram kind of a code element's class (language-<name>), or undefined. */
export function kindOf(className: string): DiagramKind | undefined {
  const m = /(?:^|\s)language-([A-Za-z0-9_+#.-]{1,32})(?:\s|$)/.exec(className)
  const name = m?.[1]?.toLowerCase()
  return name !== undefined && Object.hasOwn(diagramKinds, name) ? diagramKinds[name as keyof typeof diagramKinds] : undefined
}

type Bag = Record<string, unknown>

const isBag = (v: unknown): v is Bag => typeof v === "object" && v !== null && !Array.isArray(v)
const text = (v: unknown, max: number): v is string => typeof v === "string" && v.length <= max
const format = (v: unknown): v is ExportFormat => v === "svg" || v === "png"

function theme(v: unknown): Theme | undefined {
  if (!isBag(v) || typeof v.dark !== "boolean") return undefined
  const keys = ["font", "background", "foreground", "muted", "mutedForeground", "border", "primary", "card"] as const
  if (!keys.every((k) => text(v[k], 200))) return undefined
  return v as Theme
}

/** parentMessage reads a message the frame received, or returns undefined for anything else. */
export function parentMessage(data: unknown): ParentMessage | undefined {
  if (!isBag(data)) return undefined
  switch (data.scp) {
    case "render": {
      const t = theme(data.theme)
      const kind = typeof data.kind === "string" ? kindOf(`language-${data.kind}`) : undefined
      return kind && t && text(data.source, maxSource) ? { scp: "render", kind, source: data.source, theme: t } : undefined
    }
    case "export":
      return format(data.format) ? { scp: "export", format: data.format } : undefined
    case "mode":
      return typeof data.full === "boolean" ? { scp: "mode", full: data.full } : undefined
  }
  return undefined
}

/** frameMessage reads a message the page received from a diagram frame, or returns undefined for anything else. */
export function frameMessage(data: unknown): FrameMessage | undefined {
  if (!isBag(data)) return undefined
  switch (data.scp) {
    case "ready":
      return { scp: "ready" }
    case "full":
      return { scp: "full" }
    case "rendered":
      return typeof data.height === "number" && Number.isFinite(data.height) && text(data.title, 300)
        ? { scp: "rendered", height: Math.min(Math.max(Math.ceil(data.height), 1), maxHeight), title: data.title }
        : undefined
    case "failed":
      return text(data.message, 2_000) ? { scp: "failed", message: data.message } : undefined
    case "exported":
      return format(data.format) && data.data instanceof ArrayBuffer && data.data.byteLength <= 32 << 20
        ? { scp: "exported", format: data.format, data: data.data }
        : undefined
    case "unexported":
      return format(data.format) ? { scp: "unexported", format: data.format } : undefined
  }
  return undefined
}
