import { describe, expect, it } from "vitest"
import { frameMessage, kindOf, maxHeight, maxSource, parentMessage } from "./diagram-protocol"

const theme = {
  dark: false,
  font: "system-ui",
  background: "oklch(1 0 0)",
  foreground: "#111",
  muted: "#eee",
  mutedForeground: "#666",
  border: "#ddd",
  primary: "#246",
  card: "#fff",
}

describe("diagram protocol", () => {
  it("names the diagram kinds by their code class", () => {
    expect(kindOf("language-mermaid")).toBe("mermaid")
    expect(kindOf("chroma language-Mermaid")).toBe("mermaid")
    expect(kindOf("language-go")).toBeUndefined()
    expect(kindOf("language-constructor")).toBeUndefined()
    expect(kindOf("")).toBeUndefined()
  })

  it("reads only well-formed messages from the page", () => {
    expect(parentMessage({ scp: "render", kind: "mermaid", source: "flowchart LR", theme })).toEqual({
      scp: "render",
      kind: "mermaid",
      source: "flowchart LR",
      theme,
    })
    expect(parentMessage({ scp: "render", kind: "mermaid", source: "x".repeat(maxSource + 1), theme })).toBeUndefined()
    expect(parentMessage({ scp: "render", kind: "toString", source: "x", theme })).toBeUndefined()
    expect(parentMessage({ scp: "render", kind: "mermaid", source: "x", theme: { ...theme, dark: "yes" } })).toBeUndefined()
    expect(parentMessage({ scp: "export", format: "svg" })).toEqual({ scp: "export", format: "svg" })
    expect(parentMessage({ scp: "export", format: "pdf" })).toBeUndefined()
    expect(parentMessage({ scp: "mode", full: true })).toEqual({ scp: "mode", full: true })
    for (const bad of [null, "render", [], 1, { scp: "eval" }]) expect(parentMessage(bad)).toBeUndefined()
  })

  it("reads only well-formed messages from the frame, its height bounded", () => {
    expect(frameMessage({ scp: "ready" })).toEqual({ scp: "ready" })
    expect(frameMessage({ scp: "full", extra: "<x>" })).toEqual({ scp: "full" })
    expect(frameMessage({ scp: "rendered", height: 1e9, title: "t" })).toEqual({ scp: "rendered", height: maxHeight, title: "t" })
    expect(frameMessage({ scp: "rendered", height: Number.NaN, title: "t" })).toBeUndefined()
    expect(frameMessage({ scp: "rendered", height: 10, title: "t".repeat(301) })).toBeUndefined()
    expect(frameMessage({ scp: "failed", message: "Parse error" })).toEqual({ scp: "failed", message: "Parse error" })
    const data = new ArrayBuffer(4)
    expect(frameMessage({ scp: "exported", format: "png", data })).toEqual({ scp: "exported", format: "png", data })
    expect(frameMessage({ scp: "exported", format: "png", data: "AAAA" })).toBeUndefined()
    expect(frameMessage({ scp: "navigate", to: "https://evil.example" })).toBeUndefined()
  })
})
