import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it } from "vitest"
import type { Schemas } from "@/lib/api/client"
import { activity, fresh, http, noPulls, product, server } from "@/test/server"
import { moduleCardsOf } from "@/lib/preferences"
import { Elements } from "./elements"
import { Products } from "./products"
import { linksLine } from "./modules"

const at = "2026-11-29T10:00:00Z"

/** node is a module of the rawdata repository, a Java module unless over says otherwise. */
const node = (path: string, over: Partial<Schemas["Module"]> = {}): Schemas["Module"] => ({
  path,
  name: path.split("/").pop() ?? path,
  label: path.split("/").pop() ?? path,
  kind: "module",
  ecosystems: ["maven"],
  language: "Java",
  buildTool: "Maven",
  toolchains: [],
  version: "2.1.0",
  members: [],
  links: [],
  readme: false,
  problems: [],
  ...over,
})

const card = (m: Schemas["Module"], over: Partial<Schemas["ModuleCard"]> = {}): Schemas["ModuleCard"] => ({
  module: m,
  package: null,
  uses: 0,
  usedBy: 0,
  ...over,
})

/** group is a product of one repository of modules, rawdata. */
const group: Schemas["DashboardGroup"] = {
  id: "rawdata",
  name: "Rawdata",
  description: "",
  defaultRepo: "acme/rawdata",
  repoCount: 1,
  modules: 3,
  monorepos: [],
  moreMonorepos: 0,
  lastActivity: at,
  health: product,
  activity: activity({ hand: 4, authorCount: 1, authors: [{ name: "Ada", login: "ada" }], lastAuthoredAt: at }),
  members: [],
  summary: { license: "Apache-2.0", language: "Java", released: 1 },
  pulls: noPulls,
}

const api = card(node("rawdata-client-api"), { usedBy: 2 })
const rust = card(node("clients/rust", { label: "rawdata-client", language: "Rust", buildTool: "Cargo", version: "0.3.0" }), {
  package: {
    ecosystem: "cargo",
    name: "rawdata-client",
    version: "0.3.0",
    publishedAt: at,
    url: "https://crates.io/crates/rawdata-client",
    registry: "crates.io",
  },
})
const app = card(node("macos-app", { language: "Swift", links: [{ to: "crates/ffi", kind: "bridge", via: "UniFFI" }] }), {
  uses: 1,
})

const cards: Schemas["ModuleCards"] = {
  group: "rawdata",
  repos: [
    {
      address: "acme/rawdata",
      owner: "acme",
      name: "rawdata",
      activity: activity({ hand: 4, ai: 2, lastAuthoredAt: at }),
      freshness: fresh,
      modules: [api, rust, app],
    },
  ],
}

const wrap = (ui: React.ReactNode) =>
  render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>{ui}</QueryClientProvider>,
  )

afterEach(() => {
  document.cookie = "scp-module-cards=; Path=/; Max-Age=0"
})

describe("module cards", () => {
  it("draws a product of modules as a card per module once chosen, with the repository's activity, and remembers it", async () => {
    const user = userEvent.setup()
    const asked: string[] = []
    server.use(
      http.get("/groups/{group}/modules", ({ params, query, response }) => {
        asked.push(`${params.group}:${query.getAll("work").join(",")}`)
        return response(200).json(cards)
      }),
    )
    wrap(<Products groups={[group]} repoCount={1} hiddenForks={0} view="cards" work={["hand", "ai"]} now={Date.parse(at)} />)
    expect(screen.queryByText("rawdata-client-api")).not.toBeInTheDocument()
    await user.click(screen.getByRole("button", { name: "A card per module" }))

    const crate = (await screen.findByRole("link", { name: "rawdata-client" })).closest("li") as HTMLElement
    expect(within(crate).getByRole("link", { name: "rawdata-client" })).toHaveAttribute(
      "href",
      "/repos/acme/rawdata/modules/clients/rust",
    )
    expect(within(crate).getByText("Rust")).toBeInTheDocument()
    expect(within(crate).getByRole("link", { name: "0.3.0" })).toHaveAttribute("href", "https://crates.io/crates/rawdata-client")
    // Every card carries its repository's six commits, and the heading says whose they are.
    expect(screen.getAllByText("6")).toHaveLength(3)
    expect(screen.getByText(/the commits are the repository's, on every card/)).toBeInTheDocument()
    expect(asked).toEqual(["rawdata:hand,ai"])
    expect(moduleCardsOf(document.cookie.match(/scp-module-cards=([^;]*)/)?.[1])).toEqual(["rawdata"])

    await user.click(screen.getByRole("button", { name: "One card" }))
    expect(screen.queryByText("rawdata-client-api")).not.toBeInTheDocument()
    expect(document.cookie).not.toMatch(/scp-module-cards=rawdata/)
  })

  it("starts as module cards for the products the cookie names, and offers no switch without modules", async () => {
    server.use(http.get("/groups/{group}/modules", ({ response }) => response(200).json(cards)))
    const plain = { ...group, id: "plain", name: "Plain", modules: 0 }
    wrap(
      <Products
        groups={[group, plain]}
        repoCount={2}
        hiddenForks={0}
        view="cards"
        work={["hand", "ai"]}
        now={Date.parse(at)}
        moduleCards={["rawdata", "plain"]}
      />,
    )
    expect(await screen.findByRole("link", { name: "rawdata-client-api" })).toBeInTheDocument()
    expect(screen.getAllByRole("group", { name: /^Show (Rawdata|Plain) as$/ })).toHaveLength(1)
    expect(screen.getByRole("link", { name: "Plain" })).toBeInTheDocument()
  })

  it("keeps every products element's choice: two elements share one list of module cards", async () => {
    const user = userEvent.setup()
    server.use(
      http.get("/groups/{group}/modules", ({ params, response }) => response(200).json({ ...cards, group: params.group })),
    )
    const other = { ...group, id: "other", name: "Other" }
    const data = { groups: [group, other], repoCount: 2, hiddenForks: 0, work: ["hand", "ai"] } as unknown as Schemas["Dashboard"]
    wrap(
      <Elements
        layout={[
          { kind: "products", groups: ["rawdata"] },
          { kind: "products", groups: ["other"] },
        ]}
        data={data}
        moduleCards={[]}
      />,
    )
    const [first, second] = screen.getAllByRole("button", { name: "A card per module" })
    if (!first || !second) throw new Error("two switches")
    await user.click(first)
    await user.click(second)
    const kept = decodeURIComponent(document.cookie.match(/scp-module-cards=([^;]*)/)?.[1] ?? "")
    expect(moduleCardsOf(kept)).toEqual(["rawdata", "other"])
  })

  it("keeps the focus on the switch as the card turns into module cards and back", async () => {
    const user = userEvent.setup()
    server.use(http.get("/groups/{group}/modules", ({ response }) => response(200).json(cards)))
    wrap(<Products groups={[group]} repoCount={1} hiddenForks={0} view="cards" work={["hand", "ai"]} now={Date.parse(at)} />)
    screen.getByRole("button", { name: "A card per module" }).focus()
    await user.keyboard("{Enter}")
    expect(document.activeElement).toBe(screen.getByRole("button", { name: "A card per module" }))
    await user.keyboard("{Enter}")
    expect(document.activeElement?.closest("[role=group]")).toHaveAccessibleName("Show Rawdata as")
  })

  it("says how a module links: the modules it uses, the ones using it and the bridges", () => {
    expect(linksLine(api)).toBe("used by 2")
    expect(linksLine(app)).toBe("uses 1 module · UniFFI")
    expect(linksLine(rust)).toBe("no links")
    const shared = card(node("server", { links: [{ to: "client", kind: "contract", via: "openapi.yaml" }] }), { uses: 1 })
    expect(linksLine(shared)).toBe("uses 1 module · contract")
    const client = card(
      node("clients/go", { role: "bridge-client", links: [{ to: "rawdata-bridge", kind: "declared", via: "scp.yaml" }] }),
      {
        uses: 1,
      },
    )
    expect(linksLine(client)).toBe("uses 1 module · declared")
  })

  it("links a module at the repository's root to the repository, as the tree does", async () => {
    const root = card(node("", { label: "rawdata" }))
    server.use(
      http.get("/groups/{group}/modules", ({ response }) =>
        response(200).json({ ...cards, repos: cards.repos.map((r) => ({ ...r, modules: [root, api] })) }),
      ),
    )
    wrap(
      <Products
        groups={[group]}
        repoCount={1}
        hiddenForks={0}
        view="cards"
        work={["hand", "ai"]}
        now={Date.parse(at)}
        moduleCards={["rawdata"]}
      />,
    )
    // The root's card names no path; its link is the repository's, as the repository line above the cards is.
    const top = (await screen.findByText("(root)")).closest("li") as HTMLElement
    expect(within(top).getByRole("link", { name: "rawdata" })).toHaveAttribute("href", "/repos/acme/rawdata")
  })

  it("keeps the newest 50 products in the cookie, the newest choice last", () => {
    const ids = Array.from({ length: 60 }, (_, i) => `p${i}`)
    expect(moduleCardsOf(ids.join(","))).toEqual(ids.slice(10))
  })
})
