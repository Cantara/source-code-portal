import { describe, expect, it } from "vitest"
import { licence } from "./licence"

describe("licence", () => {
  it("names a licence GitHub could not name as other, as the badge does, with no SPDX page", () => {
    expect(licence("NOASSERTION")).toEqual({ short: "other", spdx: "NOASSERTION", url: "" })
    expect(licence("OTHER")?.short).toBe("other")
  })
  it("is none without a licence, and short with a known one", () => {
    expect(licence("")).toBeUndefined()
    expect(licence("Apache-2.0")).toEqual({ short: "APL2", spdx: "Apache-2.0", url: "https://spdx.org/licenses/Apache-2.0.html" })
  })
})
