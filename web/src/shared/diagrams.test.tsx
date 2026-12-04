import { render, screen, waitFor } from "@testing-library/react"
import { beforeEach, describe, expect, it, vi } from "vitest"
import { Diagrams } from "./diagrams"
import { SafeHtml } from "./safe-html"

const html =
  '<p>Intro</p><pre class="chroma"><code class="language-mermaid">flowchart LR\n  A --> B</code></pre>' +
  '<pre class="chroma"><code class="language-go">package main</code></pre>'

describe("Diagrams", () => {
  beforeEach(() => {
    // jsdom has no IntersectionObserver: every block is near the screen at once.
    vi.stubGlobal(
      "IntersectionObserver",
      class {
        constructor(private cb: IntersectionObserverCallback) {}
        observe() {
          this.cb([{ isIntersecting: true } as IntersectionObserverEntry], this as unknown as IntersectionObserver)
        }
        disconnect() {}
      },
    )
  })

  it("puts a sandboxed frame before a mermaid block and leaves other code alone", async () => {
    const { container } = render(
      <Diagrams>
        <SafeHtml html={html} className="doc" />
      </Diagrams>,
    )
    const frame = await waitFor(() => {
      const f = container.querySelector("iframe")
      expect(f).not.toBeNull()
      return f as HTMLIFrameElement
    })
    expect(frame.getAttribute("sandbox")).toBe("allow-scripts")
    expect(frame.getAttribute("src")).toBe("/_render/frame.html")
    expect(frame.title).toBe("Mermaid diagram")
    const pres = container.querySelectorAll("pre")
    expect(pres[0]?.dataset.diagram).toBe("mermaid")
    expect(pres[0]?.hidden).toBe(true)
    expect(pres[1]?.dataset.diagram).toBeUndefined()
    expect(container.querySelectorAll("iframe")).toHaveLength(1)
    expect(screen.getByRole("button", { name: "Source" })).toBeInTheDocument()
  })

  it("ignores a message that is not from its frame", async () => {
    const { container } = render(
      <Diagrams>
        <SafeHtml html={html} className="doc" />
      </Diagrams>,
    )
    await waitFor(() => expect(container.querySelector("iframe")).not.toBeNull())
    window.dispatchEvent(new MessageEvent("message", { data: { scp: "failed", message: "forged" }, source: window }))
    await new Promise((r) => setTimeout(r, 20))
    expect(container.querySelector("figure")?.getAttribute("data-state")).toBe("drawing")
    expect(container.textContent).not.toContain("forged")
  })
})
