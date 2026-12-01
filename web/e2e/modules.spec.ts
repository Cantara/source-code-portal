import AxeBuilder from "@axe-core/playwright"
import type { Page } from "@playwright/test"
import { expect, test } from "./fixtures"

// A repository of several modules (cmd/scp/e2e_test.go's acme/tool: a Cargo workspace, a Maven aggregator nested three deep with
// a folder name that needs escaping, a TypeScript site) on the card, the repository page and a module's own page.

const modulePage = "/repos/acme/tool/modules/server/services/auth%20server"

async function clean(page: Page) {
  const result = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"]).analyze()
  expect(result.violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.target.join(" ")).join(", ")}`)).toEqual([])
  expect(
    await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth),
  ).toBeLessThanOrEqual(0)
}

for (const width of [1280, 375]) {
  for (const scheme of ["light", "dark"] as const) {
    test(`the modules at ${width} px in the ${scheme} theme`, async ({ page }) => {
      await page.setViewportSize({ width, height: 900 })
      await page.emulateMedia({ colorScheme: scheme })

      // The card: the repository, its count and its tree, each module a link to its page.
      await page.goto("/")
      const tree = page.getByRole("region", { name: "Modules of tool" })
      await expect(tree).toBeVisible()
      await expect(tree).toContainText("4 modules · 3 languages")
      await expect(tree.getByRole("link", { name: "crates/" })).toHaveCount(0)
      await expect(tree.getByText("crates/")).toBeVisible()
      await expect(tree.getByRole("link", { name: "tool-auth" })).toHaveAttribute("href", modulePage)
      await expect(tree.getByRole("link", { name: "tool-server" })).toHaveAttribute("href", "/repos/acme/tool#modules-server")
      await clean(page)

      // The repository page's panel: the full tree, the nested aggregator a heading with its anchor.
      await page.goto("/repos/acme/tool")
      const panel = page.getByRole("region", { name: "Modules" })
      await expect(panel).toBeVisible()
      await expect(panel.locator("#modules-server-services")).toContainText("tool-services")
      await expect(panel.getByRole("link", { name: "tool-cli" })).toHaveAttribute("href", "/repos/acme/tool/modules/crates/cli")
      await expect(panel).toContainText("API: openapi.json")
      await expect(panel).toContainText("run with just")
      // The languages GitHub counts, each with its share; Shell, under 5% and without a module, left out.
      const tech = page.getByRole("region", { name: "Technology" })
      await expect(tech).toContainText("Rust 57%")
      await expect(tech).toContainText("Java 31%")
      await expect(tech).not.toContainText("Shell")
      await clean(page)

      // A module three levels deep: its trail through its parents, its README with its image, its build file.
      const res = await page.goto(modulePage)
      expect(res?.status()).toBe(200)
      await expect(page.getByRole("heading", { level: 1, name: "tool-auth", exact: true })).toBeVisible()
      const trail = page.getByRole("navigation", { name: "Breadcrumb" })
      await expect(trail.getByRole("link", { name: "tool-services" })).toHaveAttribute(
        "href",
        "/repos/acme/tool#modules-server-services",
      )
      await expect(page.getByRole("article", { name: "README of tool-auth" })).toContainText("Signs the tool's users in.")
      await expect(page.getByRole("img", { name: "Flow" })).toHaveJSProperty("complete", true)
      await expect(page.getByRole("region", { name: "Build file" })).toContainText("no.acme:tool-auth")
      await expect(page.locator('link[rel="canonical"]')).toHaveAttribute(
        "href",
        /\/repos\/acme\/tool\/modules\/server\/services\/auth%20server$/,
      )
      await clean(page)
    })
  }
}

test("a product shown as a card per module, chosen and kept across a reload", async ({ page, context }) => {
  await context.clearCookies({ name: "scp-module-cards" })
  await page.goto("/")
  await page.getByRole("group", { name: "Show Other as" }).getByRole("button", { name: "A card per module" }).click()
  const cards = page.getByRole("region", { name: "Module cards of tool" })
  await expect(cards).toContainText("the commits are the repository's, on every card")
  await expect(cards.getByRole("link", { name: "tool-auth" })).toHaveAttribute("href", modulePage)
  await expect(cards.getByRole("listitem")).toHaveCount(4)
  // Clean in both themes, and across the grid's width on a phone too. The theme is set before the page loads, as the other theme
  // checks do: switched on an open page, colours that transition would be measured halfway.
  for (const width of [1280, 375]) {
    await page.setViewportSize({ width, height: 900 })
    for (const scheme of ["light", "dark"] as const) {
      await page.emulateMedia({ colorScheme: scheme })
      await page.reload()
      await expect(page.getByRole("region", { name: "Module cards of tool" })).toBeVisible()
      await clean(page)
    }
  }
  await page.setViewportSize({ width: 1280, height: 900 })
  await page.emulateMedia({ colorScheme: "light" })

  // The server draws the reader's choice at once: no flash of the one card.
  await page.reload()
  await expect(page.getByRole("region", { name: "Module cards of tool" })).toBeVisible()
  await expect(page.getByRole("region", { name: "Modules of tool" })).toHaveCount(0)
  await page.getByRole("button", { name: "One card" }).click()
  await expect(page.getByRole("region", { name: "Modules of tool" })).toBeVisible()
})

test("a link the repository's scp.yaml declares shows on the tree, the module card and the module page", async ({
  page,
  context,
}) => {
  await context.clearCookies({ name: "scp-card" })
  await context.clearCookies({ name: "scp-module-cards" })
  await page.goto("/")
  // The tree's line: tool-site runs the command line, which no build file shows.
  await expect(page.getByRole("region", { name: "Modules of tool" })).toContainText("declared")
  await page.getByRole("group", { name: "Show Other as" }).getByRole("button", { name: "A card per module" }).click()
  const site = page.getByRole("region", { name: "Module cards of tool" }).getByRole("listitem").filter({ hasText: "tool-site" })
  await expect(site).toContainText("uses 1 module · declared")
  await page.getByRole("button", { name: "One card" }).click()

  await page.goto("/repos/acme/tool/modules/crates/cli")
  const place = page.getByRole("region", { name: "In the repository" })
  await expect(place.getByRole("listitem").filter({ hasText: "tool-site" })).toContainText("· declared")
  await clean(page)
})

test("a reader's card style in Settings draws every card that way, and the portal's default comes back", async ({
  page,
  context,
}) => {
  await context.clearCookies({ name: "scp-card" })
  await context.clearCookies({ name: "scp-module-cards" })
  await page.goto("/settings")
  await page.getByRole("radio", { name: /^Compact/ }).check()
  await page.goto("/")
  // Compact: the monorepo is one line linking to its Modules panel, no tree.
  await expect(page.getByRole("region", { name: "Modules of tool" })).toHaveCount(0)
  await expect(page.getByRole("link", { name: "tool", exact: true }).first()).toBeVisible()
  await expect(page.getByText("4 modules · 3 languages")).toBeVisible()
  await clean(page)

  await page.goto("/settings")
  await page.getByRole("radio", { name: /^As the portal's default/ }).check()
  await page.goto("/")
  await expect(page.getByRole("region", { name: "Modules of tool" })).toBeVisible()
})

test("the search finds a module by its label", async ({ page }) => {
  await page.goto("/search?q=tool-auth&in=module")
  await expect(page.getByRole("link", { name: /tool › tool-auth/ })).toHaveAttribute("href", modulePage)
})

test("a module page answers as Markdown, and an aggregator has none", async ({ request }) => {
  const md = await request.get(`${modulePage}.md`)
  expect(md.status()).toBe(200)
  expect(await md.text()).toContain("Signs the tool's users in.")
  expect((await request.get("/repos/acme/tool/modules/server/services")).status()).toBe(404)
})
