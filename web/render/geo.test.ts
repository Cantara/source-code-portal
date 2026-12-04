import { describe, expect, it } from "vitest"
import type { Colours } from "./colours"
import { geojson, topojson } from "./geo"

const c: Colours = {
  dark: false,
  font: "sans-serif",
  background: "#ffffff",
  foreground: "#111111",
  muted: "#eeeeee",
  mutedForeground: "#666666",
  border: "#dddddd",
  primary: "#1f6feb",
  card: "#ffffff",
}

const svg = async (draw: Promise<string>) => new DOMParser().parseFromString(await draw, "image/svg+xml").documentElement

const square = (ring: number[][]) => ({ type: "Polygon", coordinates: [ring] })
const ccw = [
  [10, 59],
  [11, 59],
  [11, 60],
  [10, 60],
  [10, 59],
]

describe("maps", () => {
  it("draws a polygon as its inside whichever way its ring turns", async () => {
    for (const ring of [ccw, [...ccw].reverse()]) {
      const doc = await svg(geojson.draw(JSON.stringify(square(ring)), c))
      const shape = [...doc.querySelectorAll("path")].at(-1)
      expect(shape?.getAttribute("fill")).toBe(c.primary)
      // a square is one ring; read as the rest of the globe it would be two, the globe's outline and the square as a hole
      expect(shape?.getAttribute("d")?.match(/M/g)).toHaveLength(1)
    }
  })

  it("takes a feature's colours and name, and refuses colours that are not hex", async () => {
    const doc = await svg(
      geojson.draw(
        JSON.stringify({
          type: "FeatureCollection",
          features: [
            {
              type: "Feature",
              properties: { name: "Office", "marker-color": "#dd3333" },
              geometry: { type: "Point", coordinates: [10.7, 59.9] },
            },
            { type: "Feature", properties: { title: "Area", fill: "url(#x)" }, geometry: square(ccw) },
          ],
        }),
        c,
      ),
    )
    const titled = [...doc.querySelectorAll("path")].filter((p) => p.querySelector("title"))
    expect(titled.map((p) => [p.querySelector("title")?.textContent, p.getAttribute("fill")])).toEqual([
      ["Area", c.primary],
      ["Office", "#dd3333"],
    ])
    expect(doc.querySelector(":scope > title")?.textContent).toBe("2 features")
  })

  it("says what is wrong with a block it cannot draw", async () => {
    await expect(geojson.draw("{", c)).rejects.toThrow(/^the block is not JSON/)
    await expect(geojson.draw('{"type":"Nope"}', c)).rejects.toThrow('a GeoJSON object of type "Nope" is not drawn')
    await expect(geojson.draw('{"type":"FeatureCollection","features":[]}', c)).rejects.toThrow("the map has no geometry")
    await expect(topojson.draw('{"type":"FeatureCollection"}', c)).rejects.toThrow("the block is not a TopoJSON topology")
  })

  it("draws shapes along one meridian, and one point, at a size of their own", async () => {
    for (const geometry of [
      {
        type: "LineString",
        coordinates: [
          [10, 59],
          [10, 60],
        ],
      },
      {
        type: "MultiPoint",
        coordinates: [
          [10, 59],
          [10, 61],
        ],
      },
      {
        type: "LineString",
        coordinates: [
          [10, 59],
          [12, 59],
        ],
      },
      { type: "Point", coordinates: [10, 59] },
    ]) {
      const doc = await svg(geojson.draw(JSON.stringify(geometry), c))
      expect(doc.getAttribute("viewBox"), JSON.stringify(geometry)).toMatch(/^0 0 720 \d+$/)
      expect([...doc.querySelectorAll("path")].at(-1)?.getAttribute("d")).not.toMatch(/NaN|Infinity/)
    }
  })

  it("reads a topology's objects", async () => {
    const topo = {
      type: "Topology",
      objects: {
        zone: { type: "GeometryCollection", geometries: [{ type: "Polygon", arcs: [[0]], properties: { name: "Zone" } }] },
      },
      arcs: [
        [
          [0, 0],
          [10, 0],
          [10, 10],
          [0, 10],
          [0, 0],
        ],
      ],
    }
    const doc = await svg(topojson.draw(JSON.stringify(topo), c))
    expect([...doc.querySelectorAll("path title")].map((t) => t.textContent)).toEqual(["Zone"])
  })
})
