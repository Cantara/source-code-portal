import { act, fireEvent, render, screen } from "@testing-library/react"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { TextFilter } from "./filters"

describe("TextFilter", () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => vi.useRealTimers())

  const field = () => screen.getByRole("searchbox") as HTMLInputElement

  it("keeps what was typed when the address catches up with its own pick", () => {
    const onPick = vi.fn()
    const { rerender } = render(<TextFilter name="q" label="Search" value="" onPick={onPick} />)
    fireEvent.change(field(), { target: { value: "fix " } })
    act(() => vi.advanceTimersByTime(500))
    expect(onPick).toHaveBeenCalledWith("fix")
    fireEvent.change(field(), { target: { value: "fix l" } }) // typed while the navigation was in flight
    rerender(<TextFilter name="q" label="Search" value="fix" onPick={onPick} />)
    expect(field().value).toBe("fix l")
  })

  it("follows the address when it changes elsewhere (Clear, back)", () => {
    const onPick = vi.fn()
    const { rerender } = render(<TextFilter name="q" label="Search" value="" onPick={onPick} />)
    fireEvent.change(field(), { target: { value: "x" } })
    act(() => vi.advanceTimersByTime(500))
    rerender(<TextFilter name="q" label="Search" value="x" onPick={onPick} />)
    rerender(<TextFilter name="q" label="Search" value="" onPick={onPick} />)
    expect(field().value).toBe("")
    rerender(<TextFilter name="q" label="Search" value="x" onPick={onPick} />) // back to the earlier address
    expect(field().value).toBe("x")
  })
})
