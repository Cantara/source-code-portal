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

describe("text for screen readers", () => {
  // An sr-only span is taken out of the flow, so a space at its start is dropped and the name runs together ("+4more findings").
  // The space goes before the span: {" "}<span className="sr-only">more findings</span>.
  it("never starts a hidden label with a space", () => {
    const root = join(__dirname, "..")
    const offenders = sources(root).filter((f) => /className="sr-only"> /.test(readFileSync(f, "utf8")))
    expect(offenders.map((f) => f.slice(root.length + 1))).toEqual([])
  })
})
