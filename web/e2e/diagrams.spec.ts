import { test as bare } from "@playwright/test"
import { expect, test } from "./fixtures"

// Diagrams in documents (design/content.md, "Diagrams"): a ```mermaid block is drawn in a sandboxed frame from /_render/, its source
// kept beside it; a hostile label stays text, a click callback runs nothing and a link leaves the frame where it is; a broken
// diagram stays code with the error.
const page_ = "/repos/acme/whydah-core/docs/docs/architecture"

test("a mermaid block is drawn in a sandboxed frame", async ({ page }) => {
  page.on("dialog", () => {
    throw new Error("a dialog opened")
  })
  await page.goto(page_)
  const frame = page.locator("figure.diagram").first().locator("iframe")
  await expect(frame).toHaveAttribute("sandbox", "allow-scripts")
  await expect(frame).toHaveAttribute("src", "/_render/frame.html")
  await expect(frame).toHaveAttribute("title", "Mermaid diagram: Sign-in flow")
  const drawing = page.frameLocator('iframe[title="Mermaid diagram: Sign-in flow"]')
  await expect(drawing.locator("svg").first()).toBeVisible()
  await expect(drawing.locator("svg").first()).toContainText("Whydah SSO")
  const height = Number(await frame.getAttribute("height"))
  expect(height).toBeGreaterThan(40)

  // The first block's source is hidden while its drawing stands in; the button shows it.
  const source = page.locator("pre[data-diagram]").first()
  await expect(source).toBeHidden()
  await page.getByRole("button", { name: "Source" }).first().click()
  await expect(source).toBeVisible()
  await expect(frame).toBeHidden()
  await page.getByRole("button", { name: "Diagram" }).first().click()
  await expect(frame).toBeVisible()

  // The click callback in the diagram runs nothing.
  await drawing.getByText("Browser").click()
})

test("a broken diagram stays code with the error", async ({ page }) => {
  await page.goto(page_)
  const broken = page.locator("figure.diagram[data-state=failed]")
  await expect(broken).toContainText("could not be drawn")
  await expect(page.locator("pre[data-diagram]").nth(1)).toBeVisible()
})

test("the drawing follows the theme", async ({ page }) => {
  await page.addInitScript(() => {
    if (window.top === window) localStorage.setItem("scp-theme", "dark")
  })
  await page.goto(page_)
  const drawing = page.frameLocator('iframe[title="Mermaid diagram: Sign-in flow"]')
  await expect(drawing.locator("html.dark")).toHaveCount(1)
  await expect(drawing.locator("svg").first()).toBeVisible()
})

// A hostile diagram: what mermaid lets through stays inside the frame, where its policy blocks any handler; the page sees nothing of
// it. The fixtures' guard is left out here, since the frame's policy reporting what it blocked is the point.
bare("a hostile diagram runs nothing", async ({ page }) => {
  const problems: string[] = []
  page.on("dialog", (d) => {
    problems.push(`dialog: ${d.message()}`)
    void d.dismiss()
  })
  page.on("pageerror", (e) => problems.push(`page error: ${e.message}`))
  page.on("console", (m) => {
    if (m.type() === "error" && !/status of 404|Content Security Policy|script-src-attr/.test(m.text())) problems.push(m.text())
  })
  await page.goto("/repos/acme/whydah-core/docs/docs/hostile")
  const drawing = page.frameLocator('iframe[title^="Mermaid diagram"]')
  await expect(drawing.locator("svg").first()).toBeVisible()
  await expect(drawing.locator("#stage script")).toHaveCount(0)
  await expect(drawing.locator("#stage [onerror], #stage [onclick], #stage [onload]")).toHaveCount(0)
  await expect(drawing.locator('a[href^="javascript:"]')).toHaveCount(0)
  await drawing.locator("svg .node").first().click()
  expect(page.url()).toContain("/docs/docs/hostile")
  // A diagram's link does nothing: the frame keeps its own document.
  await drawing.getByText("Away").click()
  const frame = page.frames().find((f) => f !== page.mainFrame())
  await expect.poll(() => frame?.url()).toContain("/_render/frame.html")
  await expect(drawing.locator("svg").first()).toBeVisible()
  expect(problems).toEqual([])
})

test("the frame keeps its own policy and is sandboxed when opened alone", async ({ request }) => {
  const res = await request.get("/_render/frame.html")
  expect(res.status()).toBe(200)
  const csp = res.headers()["content-security-policy"] ?? ""
  expect(csp).toContain("sandbox allow-scripts")
  expect(csp).toContain("frame-ancestors 'self'")
  expect(res.headers()["access-control-allow-origin"]).toBe("*")
})

test("without JavaScript the source is the diagram", async ({ browser }) => {
  const context = await browser.newContext({ javaScriptEnabled: false })
  const page = await context.newPage()
  await page.goto(page_)
  await expect(page.locator("code.language-mermaid").first()).toContainText("flowchart LR")
  await expect(page.locator("iframe")).toHaveCount(0)
  await context.close()
})
