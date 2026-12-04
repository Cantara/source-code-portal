import AxeBuilder from "@axe-core/playwright"
import { expect, test } from "./fixtures"

// Formulas in documents (design/content.md, "Formulas"): $…$, $$…$$ and ```math are MathML from the server; a price stays text and
// a formula that cannot be read stays its source.
const page_ = "/repos/acme/whydah-core/docs/docs/architecture"

test("formulas are MathML, a price is text, a broken formula its source, and the page passes axe in both themes", async ({
  page,
}) => {
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme })
    await page.goto(page_)
    const doc = page.locator(".doc")
    await expect(doc.locator("math")).toHaveCount(3)
    await expect(doc.locator("p math").first()).toContainText("log")
    await expect(doc.locator('math[display="block"]')).toHaveCount(2)
    await expect(doc.locator('math[display="block"]').first().locator("mfrac")).toHaveCount(1)
    await expect(doc).toContainText("at $5 a month")
    await expect(doc.locator("code.md-math-error")).toHaveText("$\\frac{1}{$")
    const box = await doc.locator('math[display="block"]').first().boundingBox()
    expect(box?.height ?? 0).toBeGreaterThan(20) // drawn as MathML, not as a line of text
    const result = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"]).analyze()
    expect(result.violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.target.join(" ")).join(", ")}`)).toEqual([])
  }
})
