import { renderHook } from "@testing-library/react"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

let newer = false
vi.mock("@/lib/build", () => ({ useNewVersion: () => newer }))
vi.mock("@/lib/connection", () => ({ useConnectionFailing: () => false }))

const { useWall } = await import("./wall")

const reload = vi.fn()
const original = window.location

describe("useWall", () => {
  beforeEach(() => {
    vi.useFakeTimers()
    reload.mockReset()
    newer = false
    Object.defineProperty(window, "location", { value: { ...window.location, reload }, writable: true })
  })
  afterEach(() => {
    vi.useRealTimers()
    Object.defineProperty(window, "location", { value: original, writable: true })
  })

  it("never reloads while the design mode is open, and reloads once it closes", () => {
    const { rerender } = renderHook(({ paused }) => useWall(paused), { initialProps: { paused: true } })
    vi.advanceTimersByTime(61 * 60_000)
    expect(reload).not.toHaveBeenCalled()
    rerender({ paused: false })
    vi.advanceTimersByTime(60_000)
    expect(reload).toHaveBeenCalled()
  })

  it("holds a new release's reload while the design mode is open", () => {
    newer = true
    const { rerender } = renderHook(({ paused }) => useWall(paused), { initialProps: { paused: true } })
    expect(reload).not.toHaveBeenCalled()
    rerender({ paused: false })
    expect(reload).toHaveBeenCalledTimes(1)
  })
})
