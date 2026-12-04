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

test("expand opens the drawing as a dialog over the page, for a graph and for a model, with full screen inside it", async ({
  page,
}) => {
  await page.goto(page_)
  for (const title of ["Graphviz graph", "3D model: 4 triangles"]) {
    const figure = page.locator("figure.diagram", { has: page.locator(`iframe[title="${title}"]`) })
    await figure.scrollIntoViewIfNeeded()
    const frame = page.frameLocator(`iframe[title="${title}"]`)
    await frame.locator("body").hover()
    await frame.getByRole("button", { name: "Expand" }).click()
    const dialog = page.getByRole("dialog", { name: title })
    await expect(dialog).toBeVisible()
    await expect(dialog.getByRole("button", { name: "Close" })).toBeFocused()
    await expect(frame.getByRole("button", { name: "Close" })).toBeVisible()
    const box = await dialog.boundingBox()
    const size = page.viewportSize()
    expect(box && size && box.width > size.width - 60 && box.height > size.height - 60).toBe(true)
    expect((await page.locator(`iframe[title="${title}"]`).boundingBox())?.height).toBeGreaterThan((size?.height ?? 0) - 160)
    await expect(page.locator("header").first()).toHaveAttribute("inert", "") // the page behind is out of reach

    // full screen, where the browser has it, holds the dialog
    await dialog.getByRole("button", { name: "Full screen" }).click()
    await expect.poll(() => page.evaluate(() => document.fullscreenElement?.tagName)).toBe("FIGURE")
    await dialog.getByRole("button", { name: "Exit full screen" }).click()
    await expect.poll(() => page.evaluate(() => document.fullscreenElement)).toBeNull()
    await expect(dialog).toBeVisible()

    await page.keyboard.press("Escape")
    await expect(page.getByRole("dialog")).toHaveCount(0)
    await expect(page.locator("header").first()).not.toHaveAttribute("inert", "")
  }
  // Esc inside the frame closes it too
  const graph = page.frameLocator('iframe[title="Graphviz graph"]')
  await page.locator('iframe[title="Graphviz graph"]').scrollIntoViewIfNeeded()
  await graph.locator("body").hover()
  await graph.getByRole("button", { name: "Expand" }).click()
  await expect(page.getByRole("dialog")).toBeVisible()
  await graph.getByRole("button", { name: "Close" }).focus()
  await page.keyboard.press("Escape")
  await expect(page.getByRole("dialog")).toHaveCount(0)
})

test("on a phone without full screen, expand fills the screen as a dialog", async ({ page }) => {
  // an iPhone's Safari fills the screen with video only: the browser says so, and the dialog is all there is
  await page.addInitScript(() => Object.defineProperty(Document.prototype, "fullscreenEnabled", { get: () => false }))
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto(page_)
  const figure = page.locator("figure.diagram", { has: page.locator('iframe[title="Graphviz graph"]') })
  await figure.scrollIntoViewIfNeeded()
  await figure.getByRole("button", { name: "Expand" }).click()
  const dialog = page.getByRole("dialog", { name: "Graphviz graph" })
  await expect(dialog).toBeVisible()
  expect(await dialog.boundingBox()).toEqual({ x: 0, y: 0, width: 390, height: 844 })
  await expect(dialog.getByRole("button", { name: "Full screen" })).toHaveCount(0)
  await expect(page.frameLocator('iframe[title="Graphviz graph"]').locator("svg").first()).toBeInViewport()
  await dialog.getByRole("button", { name: "Close" }).click()
  await expect(page.getByRole("dialog")).toHaveCount(0)
  await expect(figure.getByRole("button", { name: "Expand" })).toBeFocused()
})

test("reset zoom shows only once zoomed", async ({ page }) => {
  await page.goto(page_)
  await page.locator('iframe[title="Graphviz graph"]').scrollIntoViewIfNeeded()
  const graph = page.frameLocator('iframe[title="Graphviz graph"]')
  await graph.locator("body").hover()
  await expect(graph.getByRole("button", { name: "Reset zoom" })).toBeHidden()
  await graph.getByRole("button", { name: "Zoom in" }).click()
  await expect(graph.getByRole("button", { name: "Reset zoom" })).toBeVisible()
  await graph.getByRole("button", { name: "Reset zoom" }).click()
  await expect(graph.getByRole("button", { name: "Reset zoom" })).toBeHidden()
})

test("expand covers the screen from inside a panel too: a graph in release notes on /releases", async ({ page }) => {
  // a .panel's backdrop blur would otherwise hold the fixed dialog inside the list
  await page.goto("/releases")
  const notes = page.getByRole("list", { name: "Releases" }).locator(":scope > li").first().locator("details")
  await notes.getByText("Release notes", { exact: true }).click()
  const figure = notes.locator("figure.diagram")
  await figure.scrollIntoViewIfNeeded()
  await expect(page.frameLocator('iframe[title="Graphviz graph"]').locator("svg").first()).toContainText("core")
  await figure.getByRole("button", { name: "Expand" }).click()
  const dialog = page.getByRole("dialog", { name: "Graphviz graph" })
  await expect(dialog).toBeVisible()
  const box = await dialog.boundingBox()
  const size = page.viewportSize()
  expect(box && size && box.x <= 24 && box.y <= 24 && box.width >= size.width - 48 && box.height >= size.height - 48).toBe(true)
  await expect(dialog).toBeInViewport({ ratio: 1 })
  expect(await page.evaluate(() => document.elementFromPoint(innerWidth / 2, 40)?.closest("figure.diagram-modal") !== null)).toBe(
    true,
  ) // over the header
  await page.keyboard.press("Escape")
  await expect(page.getByRole("dialog")).toHaveCount(0)
})
