// Maps in the diagram frame: a ```geojson or ```topojson block drawn as SVG with d3-geo, its shapes on a plain outline of the land
// (world-atlas, bundled), without map tiles, so drawing a map asks no server for anything. Shapes take GitHub's simplestyle colours
// (stroke, fill, marker-color, as hex) and name themselves from their properties for a pointer's hover.
import { geoBounds, geoEqualEarth, geoGraticule10, geoMercator, geoPath, type GeoPermissibleObjects } from "d3-geo"
import type { Feature, FeatureCollection, Geometry, Position } from "geojson"
import { feature } from "topojson-client"
import type { Topology } from "topojson-specification"
import land from "world-atlas/land-110m.json"
import type { Colours } from "./colours"
import type { Drawing } from "./renderer"

const width = 720
const pad = 16
const ns = "http://www.w3.org/2000/svg"

type Bag = Record<string, unknown>
const isBag = (v: unknown): v is Bag => typeof v === "object" && v !== null && !Array.isArray(v)

const geometries = new Set([
  "Point",
  "MultiPoint",
  "LineString",
  "MultiLineString",
  "Polygon",
  "MultiPolygon",
  "GeometryCollection",
])

/** features reads GeoJSON (RFC 7946) as a list of features; anything else is an error in words a reader can act on. */
function features(v: unknown): Feature[] {
  if (!isBag(v)) throw new Error("the block is not a GeoJSON object")
  if (v.type === "FeatureCollection") {
    if (!Array.isArray(v.features)) throw new Error("a FeatureCollection needs a features array")
    return v.features.flatMap(features)
  }
  if (v.type === "Feature") return [v as unknown as Feature]
  if (typeof v.type === "string" && geometries.has(v.type)) {
    return [{ type: "Feature", properties: {}, geometry: v as unknown as Geometry }]
  }
  throw new Error(`a GeoJSON object of type ${JSON.stringify(String(v.type).slice(0, 40))} is not drawn`)
}

/** topology reads TopoJSON as the features of all its objects. */
function topology(v: unknown): Feature[] {
  if (!isBag(v) || v.type !== "Topology" || !isBag(v.objects)) throw new Error("the block is not a TopoJSON topology")
  const topo = v as unknown as Topology
  return Object.values(topo.objects).flatMap((o) => {
    const f = feature(topo, o) as Feature | FeatureCollection
    return f.type === "FeatureCollection" ? f.features : [f]
  })
}

/**
 * wound turns a geometry's rings the way d3-geo reads them (outer rings clockwise), from GeoJSON's right-hand rule (outer rings
 * counterclockwise), so a polygon is its inside and not the rest of the globe. Planar, which holds for shapes under a hemisphere.
 */
function wound(g: Geometry | null): Geometry | null {
  if (!g) return g
  const ring = (r: Position[], outer: boolean) => {
    let sum = 0
    for (let i = 0; i + 1 < r.length; i++)
      sum += ((r[i + 1]?.[0] ?? 0) - (r[i]?.[0] ?? 0)) * ((r[i + 1]?.[1] ?? 0) + (r[i]?.[1] ?? 0))
    return sum > 0 === outer ? r : [...r].reverse()
  }
  const polygon = (p: Position[][]) => p.map((r, i) => ring(r, i === 0))
  switch (g.type) {
    case "Polygon":
      return { ...g, coordinates: polygon(g.coordinates) }
    case "MultiPolygon":
      return { ...g, coordinates: g.coordinates.map(polygon) }
    case "GeometryCollection":
      return { ...g, geometries: g.geometries.map((x) => wound(x)).filter((x): x is Geometry => x !== null) }
    default:
      return g
  }
}

const hexColour = (v: unknown): string | undefined =>
  typeof v === "string" && /^#(?:[0-9a-f]{3}|[0-9a-f]{6})$/i.test(v) ? v : undefined
const fraction = (v: unknown, fallback: number) =>
  typeof v === "number" && Number.isFinite(v) ? Math.min(Math.max(v, 0), 1) : fallback

/** label names a feature from its properties: name, title or id, else its first few properties. */
function label(f: Feature): string {
  const p: Bag = isBag(f.properties) ? f.properties : {}
  for (const k of ["name", "title", "id"]) {
    const v = p[k] ?? (k === "id" ? f.id : undefined)
    if (typeof v === "string" || typeof v === "number") return String(v).slice(0, 300)
  }
  return Object.entries(p)
    .slice(0, 4)
    .map(([k, v]) => `${k}: ${typeof v === "object" ? JSON.stringify(v) : String(v)}`)
    .join(", ")
    .slice(0, 300)
}

const kindOf = (g: Geometry | null): "area" | "line" | "point" => {
  switch (g?.type) {
    case "Polygon":
    case "MultiPolygon":
      return "area"
    case "LineString":
    case "MultiLineString":
      return "line"
    case "GeometryCollection":
      return g.geometries.some((x) => kindOf(x) === "area") ? "area" : "line"
    default:
      return "point"
  }
}

function element(name: string, attrs: Record<string, string | number>): SVGElement {
  const el = document.createElementNS(ns, name)
  for (const [k, v] of Object.entries(attrs)) el.setAttribute(k, String(v))
  return el
}

/** outline is the land the shapes are drawn on (world-atlas, 1:110m). */
const outline: GeoPermissibleObjects = (() => {
  const topo = land as unknown as Topology
  const o = topo.objects.land
  return o ? feature(topo, o) : { type: "FeatureCollection", features: [] }
})()

/** map draws the features as an SVG document's markup. */
function map(all: Feature[], c: Colours): string {
  const fs = all.filter((f) => isBag(f) && isBag(f.geometry)).map((f) => ({ ...f, geometry: wound(f.geometry) }) as Feature)
  if (fs.length === 0) throw new Error("the map has no geometry")
  const collection: FeatureCollection = { type: "FeatureCollection", features: fs }
  const [[x0, y0], [x1, y1]] = geoBounds(collection)
  const span = x1 >= x0 ? x1 - x0 : x1 + 360 - x0
  const projection = span > 90 ? geoEqualEarth() : geoMercator()
  const path = geoPath(projection).pointRadius(5)
  let height = 320
  if (span < 1e-3 && Math.abs(y1 - y0) < 1e-3) {
    projection
      .center([x0, y0])
      .scale(1_200)
      .translate([width / 2, height / 2])
  } else {
    projection.fitWidth(width - 2 * pad, collection)
    const [[, top], [, bottom]] = path.bounds(collection)
    height = Math.round(Math.min(Math.max(bottom - top + 2 * pad, 160), 640))
    projection.fitExtent(
      [
        [pad, pad],
        [width - pad, height - pad],
      ],
      collection,
    )
  }
  const svg = element("svg", { xmlns: ns, viewBox: `0 0 ${width} ${height}`, width, height, role: "img" })
  svg.style.maxWidth = "100%"
  const title = element("title", {})
  title.textContent = `${fs.length} ${fs.length === 1 ? "feature" : "features"}`
  svg.append(title)
  const draw = (o: GeoPermissibleObjects, attrs: Record<string, string | number>) => {
    const d = path(o)
    if (!d) return undefined
    const el = element("path", { d, ...attrs })
    svg.append(el)
    return el
  }
  draw(geoGraticule10(), { fill: "none", stroke: c.border, "stroke-width": 0.5, "stroke-opacity": 0.6 })
  draw(outline, {
    fill: c.mutedForeground,
    "fill-opacity": c.dark ? 0.18 : 0.12,
    stroke: c.border,
    "stroke-width": 0.75,
  })
  const order = { area: 0, line: 1, point: 2 }
  for (const f of [...fs].sort((a, b) => order[kindOf(a.geometry)] - order[kindOf(b.geometry)])) {
    const p: Bag = isBag(f.properties) ? f.properties : {}
    const kind = kindOf(f.geometry)
    const stroke = hexColour(p.stroke) ?? (kind === "point" ? c.card : c.primary)
    const fill = kind === "line" ? "none" : (hexColour(kind === "point" ? p["marker-color"] : p.fill) ?? c.primary)
    const el = draw(f, {
      fill,
      "fill-opacity": kind === "area" ? fraction(p["fill-opacity"], 0.25) : 1,
      stroke,
      "stroke-opacity": fraction(p["stroke-opacity"], 1),
      "stroke-width": kind === "point" ? 1.5 : Math.min(Math.max(Number(p["stroke-width"]) || 2, 0.5), 10),
      "stroke-linejoin": "round",
      "stroke-linecap": "round",
    })
    const name = label(f)
    if (el && name) {
      const t = element("title", {})
      t.textContent = name
      el.append(t)
    }
  }
  return svg.outerHTML
}

function parse(source: string): unknown {
  try {
    return JSON.parse(source)
  } catch (e) {
    throw new Error(`the block is not JSON: ${e instanceof Error ? e.message : String(e)}`, { cause: e })
  }
}

export const geojson: Drawing = { draw: async (source, c) => map(features(parse(source)), c) }

export const topojson: Drawing = { draw: async (source, c) => map(topology(parse(source)), c) }
