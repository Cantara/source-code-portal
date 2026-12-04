// What a renderer of the diagram frame is: one that draws a source as SVG markup (Mermaid, Graphviz, maps), or one that builds a
// live scene in the frame (a 3D model), which the frame sizes, saves as a picture and takes down.
import type { Colours } from "./colours"

/** Drawing draws a source as SVG; plain asks for SVG text labels only (no HTML in foreignObject), which a canvas can paint. */
export type Drawing = { draw: (source: string, c: Colours, plain?: boolean) => Promise<string> }

/** Scene is a live view the frame holds: its name for screen readers, its size, its colours, a PNG of its view, and its end. */
export type Scene = {
  title: string
  resize: (width: number, height: number) => void
  recolour: (c: Colours) => void
  png: () => Promise<ArrayBuffer>
  dispose: () => void
}

/** Model builds a scene in the host element. */
export type Model = { scene: (host: HTMLElement, source: string, c: Colours) => Promise<Scene> }

export type Renderer = Drawing | Model
