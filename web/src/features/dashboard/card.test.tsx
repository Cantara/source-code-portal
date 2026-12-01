import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen, within } from "@testing-library/react"
import { describe, expect, it } from "vitest"
import type { Schemas } from "@/lib/api/client"
import type { CardStyle } from "@/lib/preferences"
import { activity, noPulls, product } from "@/test/server"
import { Products } from "./products"
import { partsOf, styles } from "./card"

const at = "2026-11-29T10:00:00Z"

const node = (path: string, language: string, parent?: string): Schemas["Module"] => ({
  path,
  name: path.split("/").pop() ?? path,
  label: path.split("/").pop() ?? path,
  kind: "module",
  ecosystems: [],
  language,
  buildTool: "",
  toolchains: [],
  version: "",
  members: [],
  links: [],
  readme: false,
  problems: [],
  ...(parent ? { parent } : {}),
})

/** dedupd is a product of one monorepo, a person and automation at work, a finding and two members. */
const dedupd: Schemas["DashboardGroup"] = {
  id: "dedupd",
  name: "Dedupd",
  description: "",
  defaultRepo: "acme/dedupd",
  repoCount: 2,
  modules: 3,
  monorepos: [
    {
      address: "acme/dedupd",
      owner: "acme",
      name: "dedupd",
      modules: 3,
      nodes: [node("crates/core", "Rust"), node("crates/cli", "Rust"), node("macos-app", "Swift")],
    },
  ],
  moreMonorepos: 0,
  lastActivity: at,
  health: { ...product, score: 86, level: "good" },
  activity: activity({
    hand: 3,
    ai: 38,
    automation: 9,
    authors: [{ name: "Ada", login: "ada" }],
    authorCount: 1,
    lastAuthoredAt: at,
    recent: [{ repo: "acme/dedupd", at }],
  }),
  members: [
    { address: "acme/dedupd", name: "dedupd", archived: false, lastAuthoredAt: at, level: "good", activity: "active" },
    { address: "acme/site", name: "site", archived: false, lastAuthoredAt: null, level: null, activity: "dormant" },
  ],
  summary: { license: "Apache-2.0", language: "Rust", released: 1 },
  pulls: noPulls,
}

function draw(card?: Schemas["CardLayout"], cardStyle?: CardStyle, group = dedupd) {
  render(
    <QueryClientProvider client={new QueryClient()}>
      <Products
        groups={[group]}
        repoCount={2}
        hiddenForks={0}
        view="cards"
        work={["hand", "ai"]}
        now={Date.parse(at)}
        card={card}
        cardStyle={cardStyle}
      />
    </QueryClientProvider>,
  )
  return screen.getByRole("link", { name: "Dedupd" }).closest("li") as HTMLElement
}

describe("the product card's style", () => {
  it("is the reader's style when they chose one, else the layout's with the admin's parts, else the full card", () => {
    expect(partsOf(undefined, undefined)).toEqual(styles.full)
    expect(partsOf({ style: "modules", parts: { recent: "list" } }, undefined)).toEqual({ ...styles.modules, recent: "list" })
    expect(partsOf({ style: "modules", parts: { recent: "list" } }, "compact")).toEqual(styles.compact)
  })

  it("draws the full card by default: the tree, the counts by kind, the people and the findings as a list", () => {
    const card = draw()
    expect(within(card).getByRole("region", { name: "Modules of dedupd" })).toBeInTheDocument()
    expect(within(card).getByText(/3 by hand/)).toBeInTheDocument()
    expect(within(card).getByRole("list", { name: /Changed last/ })).toBeInTheDocument()
    // The module switch sits in the header as two icon buttons, not a row of its own.
    expect(within(card).getByRole("group", { name: "Show Dedupd as" })).toContainElement(
      within(card).getByRole("button", { name: "A card per module" }),
    )
  })

  it("draws the modules style: the tree, no recent repositories and no findings", () => {
    const card = draw({ style: "modules" })
    expect(within(card).getByRole("region", { name: "Modules of dedupd" })).toBeInTheDocument()
    expect(within(card).queryByRole("list", { name: /Changed last/ })).not.toBeInTheDocument()
    expect(within(card).queryByText("No exceptions.")).not.toBeInTheDocument()
  })

  it("draws the distilled style: people against automation as a bar, the members and the monorepo as a line", () => {
    const card = draw({ style: "distilled" })
    expect(within(card).getByRole("img", { name: "82% of the commits in 30 days by people" })).toBeInTheDocument()
    expect(within(card).queryByRole("region", { name: "Modules of dedupd" })).not.toBeInTheDocument()
    const links = within(card)
      .getAllByRole("link", { name: "dedupd" })
      .map((l) => l.getAttribute("href"))
    expect(links).toContain("/repos/acme/dedupd#modules")
    expect(within(card).getByText("3 modules · 2 languages")).toBeInTheDocument()
  })

  it("lets the reader's compact style win over the admin's: one line of work, no people, no footer", () => {
    const card = draw({ style: "full", parts: { members: "shown" } }, "compact")
    expect(within(card).getByText(/commits · 30 days/)).toBeInTheDocument()
    expect(within(card).queryByText("Ada")).not.toBeInTheDocument()
    expect(within(card).queryByText(/2 repositories · 3 modules/)).not.toBeInTheDocument()
  })

  it("draws a part the admin changed over the style: the modules as a line on the full card", () => {
    const card = draw({ parts: { modules: "line" } })
    expect(within(card).queryByRole("region", { name: "Modules of dedupd" })).not.toBeInTheDocument()
    expect(within(card).getByText("3 modules · 2 languages")).toBeInTheDocument()
  })

  it("counts the findings a style does not draw: a hidden list leaves its count in the footer, chips end with +N", () => {
    const modules = draw({ style: "modules" })
    expect(within(modules).getByRole("link", { name: /^1 finding · 2 repositories/ })).toBeInTheDocument()
    modules.remove()
    const many = { ...dedupd, health: { ...product, score: 86, level: "good" as const, findingCount: 5 } }
    const compact = draw({ style: "compact" }, undefined, many)
    expect(within(compact).getByRole("link", { name: "+4 more findings of Dedupd" })).toHaveAttribute("href", "/groups/dedupd")
  })

  it("says the count in the header when the parts hide both the findings and the footer", () => {
    const card = draw({ parts: { exceptions: "hidden", footer: "hidden" } })
    expect(within(card).getByRole("link", { name: "1 finding of Dedupd" })).toHaveAttribute("href", "/groups/dedupd")
  })

  it("counts the findings past the list in the header when the footer is hidden", () => {
    const many = { ...dedupd, health: { ...product, score: 86, level: "good" as const, findingCount: 5 } }
    const card = draw({ parts: { exceptions: "list", footer: "hidden" } }, undefined, many)
    expect(within(card).getByRole("link", { name: "4 more findings of Dedupd" })).toHaveAttribute("href", "/groups/dedupd")
  })

  it("tells screen readers what the member tiles show", () => {
    const card = draw({ style: "distilled" })
    expect(within(card).getByText(/^Repositories: /)).toHaveClass("sr-only")
  })
})
