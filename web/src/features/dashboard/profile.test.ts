import { act, renderHook } from "@testing-library/react"
import { afterEach, describe, expect, it } from "vitest"
import { useProfile } from "./profile"

describe("useProfile", () => {
  afterEach(() => {
    document.cookie = "scp-present-wall=; Max-Age=0; Path=/"
    window.history.replaceState(null, "", "/")
  })

  it("lets the tap bar's choice win over the address it was opened with", () => {
    window.history.replaceState(null, "", "/present?profile=auto")
    const { result } = renderHook(() => useProfile("desk", false, "auto"))
    act(() => result.current.setWall(true))
    expect(window.location.search).not.toContain("profile")
    expect(document.cookie).toContain("scp-present-wall=1")
    expect(document.documentElement.classList.contains("dark")).toBe(true)
  })
})
