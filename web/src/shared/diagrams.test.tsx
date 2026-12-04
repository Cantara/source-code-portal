import { act, fireEvent, render, screen, waitFor } from "@testing-library/react"
import { afterEach, beforeEach, describe, expect, it, onTestFinished, vi } from "vitest"
import { answerTimeout } from "./diagram"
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
  afterEach(() => {
    vi.useRealTimers()
    vi.unstubAllGlobals()
  })

  const drawn = async () => {
    const view = render(
      <Diagrams>
        <SafeHtml html={html} className="doc" />
      </Diagrams>,
    )
    const frame = await waitFor(() => {
      const f = view.container.querySelector("iframe")
      expect(f).not.toBeNull()
      return f as HTMLIFrameElement
    })
    return { ...view, frame, from: (data: unknown) => new MessageEvent("message", { data, source: frame.contentWindow }) }
  }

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

  it("gives the source back when the frame never answers", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    const { container } = await drawn()
    await act(() => vi.advanceTimersByTimeAsync(answerTimeout))
    expect(container.querySelector("figure")?.getAttribute("data-state")).toBe("failed")
    expect(container.textContent).toContain("did not answer")
    expect(container.querySelector("pre")?.hidden).toBe(false)
  })

  it("names each kind's frame and offers the downloads it has", async () => {
    const blocks = ["dot", "graphviz", "geojson", "topojson", "stl"]
      .map((lang) => `<pre class="chroma"><code class="language-${lang}">x</code></pre>`)
      .join("")
    const { container } = render(
      <Diagrams>
        <SafeHtml html={blocks} className="doc" />
      </Diagrams>,
    )
    await waitFor(() => expect(container.querySelectorAll("iframe")).toHaveLength(5))
    expect([...container.querySelectorAll("iframe")].map((f) => f.title)).toEqual([
      "Graphviz graph",
      "Graphviz graph",
      "Map",
      "Map",
      "3D model",
    ])
    const frame = container.querySelectorAll("iframe")[4] as HTMLIFrameElement
    act(
      () =>
        void window.dispatchEvent(
          new MessageEvent("message", {
            data: { scp: "rendered", height: 420, title: "4 triangles" },
            source: frame.contentWindow,
          }),
        ),
    )
    expect(frame.title).toBe("3D model: 4 triangles")
    const model = container.querySelectorAll("figure")[4] as HTMLElement
    expect([...model.querySelectorAll("button")].map((b) => b.textContent)).not.toContain("SVG")
    expect([...model.querySelectorAll("button")].map((b) => b.textContent)).toContain("PNG")
  })

  it("expands to a dialog over the page when the frame's own button asks, and Esc closes it", async () => {
    const { container, from } = await drawn()
    act(() => void window.dispatchEvent(from({ scp: "rendered", height: 200, title: "" })))
    const figure = container.querySelector("figure") as HTMLElement
    act(() => void window.dispatchEvent(new MessageEvent("message", { data: { scp: "full" }, source: window })))
    expect(figure.getAttribute("role")).toBeNull()
    act(() => void window.dispatchEvent(from({ scp: "full" })))
    expect(figure.getAttribute("role")).toBe("dialog")
    expect(figure.getAttribute("aria-modal")).toBe("true")
    expect(figure.classList).toContain("diagram-modal")
    expect(document.documentElement.classList).toContain("diagram-open")
    expect(container.querySelector("p")?.hasAttribute("inert")).toBe(true) // the page behind is out of reach
    expect(figure.hasAttribute("inert")).toBe(false)
    expect(document.activeElement).toBe(screen.getByRole("button", { name: "Close" }))
    expect(screen.queryByRole("button", { name: "Source" })).toBeNull()
    expect(screen.queryByRole("button", { name: "Full screen" })).toBeNull() // jsdom, as an iPhone: no full screen to offer

    fireEvent.keyDown(document, { key: "Escape" })
    expect(figure.getAttribute("role")).toBeNull()
    expect(document.documentElement.classList).not.toContain("diagram-open")
    expect(container.querySelector("[inert]")).toBeNull()
    expect(screen.getByRole("button", { name: "Expand" })).toBeTruthy()
  })

  it("offers full screen inside the dialog where the browser has it", async () => {
    // jsdom has no full screen: the request is what is counted.
    const asked = vi.fn(() => Promise.resolve())
    Object.assign(HTMLElement.prototype, { requestFullscreen: asked })
    Object.defineProperty(document, "fullscreenEnabled", { value: true, configurable: true })
    onTestFinished(() => {
      Reflect.deleteProperty(HTMLElement.prototype, "requestFullscreen")
      Reflect.deleteProperty(document, "fullscreenEnabled")
    })
    const { container, from } = await drawn()
    act(() => void window.dispatchEvent(from({ scp: "rendered", height: 200, title: "" })))
    expect(screen.queryByRole("button", { name: "Full screen" })).toBeNull()
    fireEvent.click(screen.getByRole("button", { name: "Expand" }))
    fireEvent.click(screen.getByRole("button", { name: "Full screen" }))
    expect(asked).toHaveBeenCalledTimes(1)
    expect(asked.mock.contexts[0]).toBe(container.querySelector("figure"))
    fireEvent.click(screen.getByRole("button", { name: "Close" }))
    expect(container.querySelector("figure")?.getAttribute("role")).toBeNull()
  })

  it("saves only the download the reader asked for", async () => {
    // jsdom has no object URLs: the download's start is what is counted.
    const made = vi.fn(() => "blob:x")
    Object.assign(URL, { createObjectURL: made, revokeObjectURL: vi.fn() })
    onTestFinished(() => {
      Reflect.deleteProperty(URL, "createObjectURL")
      Reflect.deleteProperty(URL, "revokeObjectURL")
    })
    const { from } = await drawn()
    act(() => void window.dispatchEvent(from({ scp: "rendered", height: 100, title: "" })))
    act(() => void window.dispatchEvent(from({ scp: "exported", format: "svg", data: new ArrayBuffer(4) })))
    expect(made).not.toHaveBeenCalled()
    fireEvent.click(screen.getByRole("button", { name: "PNG" }))
    act(() => void window.dispatchEvent(from({ scp: "exported", format: "svg", data: new ArrayBuffer(4) })))
    expect(made).not.toHaveBeenCalled()
    fireEvent.click(screen.getByRole("button", { name: "SVG" }))
    act(() => void window.dispatchEvent(from({ scp: "exported", format: "svg", data: new ArrayBuffer(4) })))
    expect(made).toHaveBeenCalledTimes(1)
  })
})
