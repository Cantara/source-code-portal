import { expect, test } from "./fixtures"

// A picture per theme (design/content.md, "Pictures and emoji"): a <picture> with a dark source is two images, each shown in its
// theme only; emoji shortcodes are the characters.
const page_ = "/repos/acme/whydah-core/docs/docs/architecture"

test("a picture shows the one for the page's theme, and an emoji shortcode is its character", async ({ page }) => {
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme })
    await page.goto(page_)
    const doc = page.locator(".doc")
    const [shown, hidden] = scheme === "dark" ? ["md-dark-only", "md-light-only"] : ["md-light-only", "md-dark-only"]
    await expect(doc.locator(`img.${shown}[alt="Themed logo"]`)).toBeVisible()
    await expect(doc.locator(`img.${hidden}[alt="Themed logo"]`)).toBeHidden()
    await expect(doc.locator("picture, source")).toHaveCount(0)
    await expect(doc).toContainText("Shipped 🚀")
  }
})

test("the portal's theme wins over the system's", async ({ page }) => {
  await page.emulateMedia({ colorScheme: "light" })
  await page.goto(page_)
  await page.getByRole("button", { name: /^Theme:/ }).click()
  await page.getByRole("menuitemradio", { name: "Dark" }).click()
  const doc = page.locator(".doc")
  await expect(doc.locator('img.md-dark-only[alt="Themed logo"]')).toBeVisible()
  await expect(doc.locator('img.md-light-only[alt="Themed logo"]')).toBeHidden()
})
