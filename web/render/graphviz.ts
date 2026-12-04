// Graphviz in the diagram frame (viz.js: Graphviz compiled to WebAssembly, run here, never on the server): a ```dot or ```graphviz
// block drawn as SVG in the page's colours. A graph's own colours and attributes win; its links do nothing (frame.ts); it has no
// files, so images it names are not drawn.
import { instance, type Viz } from "@viz-js/viz"
import type { Colours } from "./colours"

/** The longest graph drawn: layout time grows quickly with a graph's size. */
const maxGraph = 50_000

const font = "Helvetica,Arial,sans-serif"

let viz: Promise<Viz> | undefined

export async function draw(source: string, c: Colours): Promise<string> {
  if (source.length > maxGraph) throw new Error(`a graph over ${maxGraph.toLocaleString("en")} characters is not drawn`)
  viz ??= instance()
  const result = (await viz).render(source, {
    format: "svg",
    graphAttributes: { bgcolor: "transparent", fontname: font, fontcolor: c.foreground, color: c.border },
    nodeAttributes: { fontname: font, fontcolor: c.foreground, color: c.mutedForeground },
    edgeAttributes: { fontname: font, fontcolor: c.foreground, color: c.mutedForeground },
  })
  if (result.status !== "success") {
    throw new Error(result.errors.map((e) => e.message.trim()).join(" ") || "the graph could not be laid out")
  }
  return result.output.slice(Math.max(result.output.indexOf("<svg"), 0))
}
