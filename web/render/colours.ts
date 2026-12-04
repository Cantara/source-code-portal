// The page's colours, which come as any CSS colour (the theme uses oklch), turned into sRGB hex, the form diagram renderers read.
import type { Theme } from "../src/lib/diagram-protocol"

export type Colours = {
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

type RGB = [number, number, number]

const ctx = (() => {
  const c = document.createElement("canvas")
  c.width = 1
  c.height = 1
  return c.getContext("2d", { willReadFrequently: true }) as CanvasRenderingContext2D
})()

/** rgb paints one pixel with the colour and reads it back: every CSS colour the browser knows, oklch included, as sRGB. */
function rgb(css: string, fallback: RGB): RGB {
  ctx.clearRect(0, 0, 1, 1)
  ctx.fillStyle = "#000"
  ctx.fillStyle = css
  ctx.fillRect(0, 0, 1, 1)
  const [r = 0, g = 0, b = 0, a = 0] = ctx.getImageData(0, 0, 1, 1).data
  return a === 0 ? fallback : [r, g, b]
}

export const hex = ([r, g, b]: RGB) => `#${[r, g, b].map((v) => Math.round(v).toString(16).padStart(2, "0")).join("")}`

/** mix returns a with t of b in it. */
export function mix(a: string, b: string, t: number): string {
  const x = rgb(a, [0, 0, 0])
  const y = rgb(b, [0, 0, 0])
  return hex([x[0] + (y[0] - x[0]) * t, x[1] + (y[1] - x[1]) * t, x[2] + (y[2] - x[2]) * t])
}

export function colours(t: Theme): Colours {
  const light = !t.dark
  const c = (css: string, l: RGB, d: RGB) => hex(rgb(css, light ? l : d))
  return {
    dark: t.dark,
    font: t.font.replace(/[^\w\s,'"-]/g, "") || "system-ui, sans-serif",
    background: c(t.background, [250, 250, 252], [20, 22, 30]),
    foreground: c(t.foreground, [31, 35, 48], [230, 232, 238]),
    muted: c(t.muted, [240, 242, 246], [38, 42, 54]),
    mutedForeground: c(t.mutedForeground, [96, 104, 120], [160, 168, 184]),
    border: c(t.border, [217, 222, 231], [56, 62, 78]),
    primary: c(t.primary, [36, 104, 160], [110, 170, 230]),
    card: c(t.card, [255, 255, 255], [26, 29, 38]),
  }
}

/** parsed reads a computed colour ("rgb(1, 2, 3)" or "rgba(…)"), or undefined for none, a gradient or a transparent one. */
export function parsed(css: string): RGB | undefined {
  const m = /^rgba?\(\s*([\d.]+)[,\s]+([\d.]+)[,\s]+([\d.]+)(?:[,\s/]+([\d.]+%?))?\s*\)$/.exec(css.trim())
  if (!m) return undefined
  const a = m[4] === undefined ? 1 : m[4].endsWith("%") ? Number.parseFloat(m[4]) / 100 : Number(m[4])
  return a < 0.5 ? undefined : [Number(m[1]), Number(m[2]), Number(m[3])]
}

const channel = (v: number) => {
  const s = v / 255
  return s <= 0.04045 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4
}
const luminance = ([r, g, b]: RGB) => 0.2126 * channel(r) + 0.7152 * channel(g) + 0.0722 * channel(b)

/** contrast is the WCAG contrast ratio of two colours. */
export function contrast(a: RGB, b: RGB): number {
  const [x, y] = [luminance(a), luminance(b)].sort((p, q) => q - p) as [number, number]
  return (x + 0.05) / (y + 0.05)
}

/** readableOn returns the darker or the lighter ink, whichever reads better on the fill. */
export function readableOn(fill: RGB): string {
  return contrast(fill, [24, 27, 38]) >= contrast(fill, [245, 246, 248]) ? "#181b26" : "#f5f6f8"
}
