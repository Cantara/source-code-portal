import { describe, expect, it } from "vitest"
import type { Schemas } from "@/lib/api/client"
import { bridges, build, counted, noteOf, type Links, type Node } from "./tree"

type Module = Schemas["Module"]

const mod = (path: string, o: Partial<Module> = {}): Module => ({
  path,
  name: "",
  label: path.split("/").at(-1) || "root",
  kind: "module",
  ecosystems: [],
  language: "Rust",
  buildTool: "Cargo",
  toolchains: [],
  version: "",
  members: [],
  links: [],
  readme: false,
  problems: [],
  ...o,
})

const links: Links = { module: (p) => `/m/${p}`, repo: "/r", panel: (p) => `/r#modules-${p}` }
/** tree is build's answer, which the test expects to be a tree. */
function tree(ns: Module[]): Node[] {
  const t = build(ns, links)
  if (!t) throw new Error("no tree")
  return t
}
const labels = (ns: Node[]): unknown => ns.map((n) => (n.children.length ? [n.label, labels(n.children)] : n.label))

describe("the card's tree", () => {
  it("is no tree for a repository that is not a monorepo", () => {
    expect(build([mod("")], links)).toBeNull()
    expect(build([], links)).toBeNull()
  })

  it("makes a folder of two or more modules a branch of its own", () => {
    const t = tree([mod("crates/a"), mod("crates/b"), mod("site", { language: "TypeScript" })])
    expect(labels(t)).toEqual([["crates/", ["a", "b"]], "site"])
    expect(t[0]?.kind).toBe("folder")
  })

  it("keeps a folder of one module as the module itself", () => {
    expect(labels(tree([mod("crates/a"), mod("site")]))).toEqual(["a", "site"])
  })

  it("lets a declared parent give the branch instead of its folder", () => {
    const t = tree([mod("p", { kind: "aggregator" }), mod("p/x/a", { parent: "p" }), mod("p/x/b", { parent: "p" })])
    expect(labels(t)).toEqual([["p", [["x/", ["a", "b"]]]]])
  })

  it("collapses more than 8 children to N · language", () => {
    const crates = Array.from({ length: 9 }, (_, i) => mod(`crates/c${i}`))
    const t = tree([...crates, mod("py", { language: "Python" })])
    expect(t[0]).toMatchObject({ kind: "folder", label: "crates/", note: "9 · Rust", children: [] })
    const agg = [
      mod("agg", { kind: "aggregator" }),
      ...Array.from({ length: 9 }, (_, i) => mod(`m${i}`, { parent: "agg", language: i < 5 ? "Java" : "Kotlin" })),
    ]
    expect(tree(agg)[0]?.children).toMatchObject([{ kind: "count", label: "9 · Java, Kotlin" }])
  })

  it("collapses what is past three levels into +N deeper", () => {
    const t = tree([
      mod("a", { kind: "aggregator" }),
      mod("a/b", { kind: "aggregator", parent: "a" }),
      mod("a/b/c", { kind: "aggregator", parent: "a/b" }),
      mod("a/b/c/d", { parent: "a/b/c" }),
      mod("a/b/c/e", { parent: "a/b/c" }),
    ])
    expect(labels(t)).toEqual([["a", [["b", [["c", ["+2 deeper"]]]]]]])
  })

  it("draws a nested aggregator as a heading that links to its group in the Modules panel", () => {
    const t = tree([
      mod("core"),
      mod("samples", { kind: "aggregator" }),
      mod("samples/w1", { parent: "samples" }),
      mod("samples/w2", { parent: "samples" }),
    ])
    expect(t[1]).toMatchObject({ kind: "heading", label: "samples", href: "/r#modules-samples", note: "aggregator · 2" })
  })

  it("draws modules listed from a sibling directory under their lister, without a folder", () => {
    const t = tree([
      mod("core"),
      mod("build", { kind: "aggregator" }),
      mod("modules/alpha", { parent: "build" }),
      mod("modules/beta", { parent: "build" }),
      mod("modules/gamma", { parent: "build" }),
    ])
    const labels: string[] = []
    const walk = (ns: Node[]) => ns.forEach((n) => (labels.push(n.label), walk(n.children)))
    walk(t)
    expect(labels).not.toContain("s/")
    expect(labels).toEqual(expect.arrayContaining(["alpha", "beta", "gamma"]))
  })

  it("links every module node to its module page, and the root module to the repository", () => {
    const t = tree([mod("", { label: "root" }), mod("crates/a"), mod("crates/b"), mod("x/y")])
    const hrefs: string[] = []
    const walk = (ns: Node[]) => ns.forEach((n) => (n.kind === "module" && hrefs.push(n.href ?? ""), walk(n.children)))
    walk(t)
    expect(hrefs).toEqual(["/r", "/m/crates/a", "/m/crates/b", "/m/x/y"])
  })

  it("draws the links between languages as a line under the tree", () => {
    const ns = [
      mod("macos-app", {
        language: "Swift",
        links: [
          { to: "crates/client", kind: "bridge", via: "UniFFI" },
          { to: "crates/api", kind: "bridge", via: "UniFFI" },
        ],
      }),
      mod("crates/client", { links: [{ to: "crates/api", kind: "build", via: "api" }] }),
      mod("crates/api"),
    ]
    expect(bridges(ns)).toEqual([{ path: "macos-app", from: "macos-app", to: ["client", "api"], via: "UniFFI" }])
  })

  it("tells the links of two modules with one label apart by path", () => {
    const ns = [
      mod("server/api", { label: "api", language: "Kotlin", links: [{ to: "shared", kind: "build", via: "" }] }),
      mod("client/api", { label: "api", language: "Java", links: [{ to: "native", kind: "bridge", via: "UniFFI" }] }),
      mod("shared", { language: "Java" }),
      mod("native"),
    ]
    const got = bridges(ns)
    expect(got.filter((b) => b.path === "server/api")).toEqual([{ path: "server/api", from: "api", to: ["shared"], via: "" }])
    expect(new Set(got.map((b) => `${b.path} ${b.via}`)).size).toBe(got.length)
  })

  it("names a pair's half by its folder and a contract by its file", () => {
    const ns = [
      mod("ui/control-plane", {
        language: "TypeScript",
        links: [{ to: "ui/control-plane/src-tauri", kind: "bridge", via: "Tauri" }],
      }),
      mod("web", { language: "TypeScript", links: [{ to: "crates/api-server", kind: "contract", via: "openapi.json" }] }),
      mod("crates/api-server"),
    ]
    expect(bridges(ns)).toEqual([
      { path: "ui/control-plane", from: "control-plane", to: ["src-tauri"], via: "Tauri" },
      { path: "web", from: "web", to: ["api-server"], via: "openapi.json" },
    ])
  })

  it("draws the links scp.yaml declares as declared, and a bridge client as a module that counts", () => {
    const ns = [
      mod("rawdata-bridge", { language: "Java", buildTool: "Maven" }),
      ...["go", "rust"].map((l) =>
        mod(`clients/${l}`, { role: "bridge-client", links: [{ to: "rawdata-bridge", kind: "declared", via: "scp.yaml" }] }),
      ),
    ]
    expect(bridges(ns)).toEqual([
      { path: "clients/go", from: "go", to: ["rawdata-bridge"], via: "declared" },
      { path: "clients/rust", from: "rust", to: ["rawdata-bridge"], via: "declared" },
    ])
    const client = ns[1] as Module
    expect(counted(client)).toBe(true)
    expect(noteOf(client)).toBe("bridge client")
    expect(counted(mod("tests/it", { role: "test" }))).toBe(false)
  })
})
