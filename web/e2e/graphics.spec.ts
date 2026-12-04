import { expect, test } from "./fixtures"

// The frame's other renderers (design/content.md, "Diagrams"): a Graphviz graph, maps from GeoJSON and TopoJSON on the land's outline,
// a 3D model, and a map that cannot be drawn, which stays code with the reason.
const page_ = "/repos/acme/whydah-core/docs/docs/graphics"

test("a graph, two maps and a model are drawn in the frame, and a broken map stays code", async ({ page }) => {
  await page.goto(page_)
  for (const figure of await page.locator("figure.diagram").all()) await figure.scrollIntoViewIfNeeded()

  const graph = page.frameLocator('iframe[title="Graphviz graph"]')
  await expect(graph.locator("svg").first()).toContainText("release")

  const map = page.frameLocator('iframe[title="Map: 3 features"]')
  await expect(map.locator("svg path").first()).toBeAttached()
  await expect(map.locator("svg circle, svg path title", { hasText: "Office" })).toHaveCount(1)

  await expect(page.frameLocator('iframe[title="Map: 1 feature"]').locator("svg title", { hasText: "Zone" })).toHaveCount(1)

  const model = page.locator("figure.diagram", { has: page.locator('iframe[title="3D model: 4 triangles"]') })
  await expect(model.locator("iframe")).toBeVisible()
  await expect(page.frameLocator('iframe[title="3D model: 4 triangles"]').locator("canvas")).toBeVisible()
  await expect(model.getByRole("button", { name: "PNG" })).toBeVisible()
  await expect(model.getByRole("button", { name: "SVG" })).toHaveCount(0)

  // another theme recolours the model where it stands: the same canvas, so the reader's view of it is kept
  const canvas = page.frameLocator('iframe[title="3D model: 4 triangles"]').locator("canvas")
  await canvas.evaluate((el) => el.setAttribute("data-kept", ""))
  await page.getByRole("button", { name: /^Theme:/ }).click()
  await page.getByRole("menuitemradio", { name: "Dark" }).click()
  await expect(page.locator("html")).toHaveClass(/dark/)
  await expect(page.frameLocator('iframe[title="3D model: 4 triangles"]').locator("canvas[data-kept]")).toHaveCount(1)

  await page.locator("figure.diagram").last().scrollIntoViewIfNeeded() // the drawings above it have grown since
  const broken = page.locator("figure.diagram[data-state=failed]")
  await expect(broken).toHaveCount(1)
  await expect(broken).toContainText('This map could not be drawn: a GeoJSON object of type "Nope" is not drawn')
})

test("the frame's own full-screen button fills the screen, for a graph and for a model", async ({ page }) => {
  await page.goto(page_)
  for (const title of ["Graphviz graph", "3D model: 4 triangles"]) {
    const figure = page.locator("figure.diagram", { has: page.locator(`iframe[title="${title}"]`) })
    await figure.scrollIntoViewIfNeeded()
    const frame = page.frameLocator(`iframe[title="${title}"]`)
    await frame.locator("body").hover()
    await frame.getByRole("button", { name: "Full screen" }).click()
    await expect.poll(() => page.evaluate(() => document.fullscreenElement?.tagName)).toBe("FIGURE")
    await expect(figure.getByRole("button", { name: "Exit full screen" })).toBeVisible()
    await expect(frame.getByRole("button", { name: "Exit full screen" })).toBeVisible()
    await frame.getByRole("button", { name: "Exit full screen" }).click()
    await expect.poll(() => page.evaluate(() => document.fullscreenElement)).toBeNull()
  }
  // reset zoom shows only once zoomed
  await page.locator('iframe[title="Graphviz graph"]').scrollIntoViewIfNeeded()
  const graph = page.frameLocator('iframe[title="Graphviz graph"]')
  await graph.locator("body").hover()
  await expect(graph.getByRole("button", { name: "Reset zoom" })).toBeHidden()
  await graph.getByRole("button", { name: "Zoom in" }).click()
  await expect(graph.getByRole("button", { name: "Reset zoom" })).toBeVisible()
  await graph.getByRole("button", { name: "Reset zoom" }).click()
  await expect(graph.getByRole("button", { name: "Reset zoom" })).toBeHidden()
})
