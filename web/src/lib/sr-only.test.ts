import { readdirSync, readFileSync } from "node:fs"
import { join } from "node:path"
import { describe, expect, it } from "vitest"

/** sources are the web UI's own files, tests left out. */
function sources(dir: string): string[] {
  return readdirSync(dir, { withFileTypes: true }).flatMap((e) => {
    const p = join(dir, e.name)
    if (e.isDirectory()) return sources(p)
    return /\.tsx$/.test(e.name) && !/\.test\.tsx$/.test(e.name) ? [p] : []
  })
}

/**
 * leading finds a hidden label that starts with a space. An sr-only span is taken out of the flow, so the space is dropped and the
 * name runs together ("+4more findings"); the space goes before the span: {" "}<span className="sr-only">more findings</span>. It
 * catches sr-only among other classes and a string expression too; a line break after the tag is not a space JSX keeps.
 */
const leading = /className="[^"]*\bsr-only\b[^"]*">( |\{" |\{` )/

describe("text for screen readers", () => {
  it("knows the ways a hidden label can start with a space", () => {
    expect(leading.test(`<span className="sr-only"> of`)).toBe(true)
    expect(leading.test(`<span className="sr-only text-xs"> of`)).toBe(true)
    expect(leading.test(`<span className="sr-only">{" of"}`)).toBe(true)
    expect(leading.test(`{" "}<span className="sr-only">of`)).toBe(false)
    expect(leading.test(`<span className="sr-only">\n  of`)).toBe(false)
  })

  it("never starts a hidden label with a space", () => {
    const root = join(__dirname, "..")
    const offenders = sources(root).filter((f) => leading.test(readFileSync(f, "utf8")))
    expect(offenders.map((f) => f.slice(root.length + 1))).toEqual([])
  })
})
