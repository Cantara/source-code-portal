import { repoQuery } from "@/lib/api/queries"
import { crumbs } from "@/lib/crumbs"
import { load, loadRepo, peek } from "@/lib/load"
import type { Route } from "@/lib/page"
import { modulePath } from "@/lib/paths"
import { ld } from "@/lib/seo"
import { moduleQuery } from "./api"
import { ModuleView } from "./modules"
import { trail } from "./trail"

type Params = { owner: string; name: string; path: string[] }

/** pathOf is the module's directory from the page's segments, decoded once when Next.js hands them over still encoded. */
const pathOf = (path: string[]) =>
  path
    .map((s) => {
      try {
        return decodeURIComponent(s)
      } catch {
        return s
      }
    })
    .join("/")

/** moduleRoute is `/repos/{owner}/{name}/modules/{path...}`: one module of a repository of several, at its repository's current address. */
export const moduleRoute: Route<Params> = {
  async load({ api, qc, params: { owner, name, path } }) {
    const p = pathOf(path)
    // The repository first: a renamed one redirects before its module is asked for.
    await loadRepo(api, qc, owner, name, (o, n) => modulePath(o, n, p))
    await load(qc, moduleQuery(api, owner, name, p))
  },
  async metadata({ api, qc, params: { owner, name, path } }) {
    const p = pathOf(path)
    const [repo, mod] = await Promise.all([peek(qc, repoQuery(api, owner, name)), peek(qc, moduleQuery(api, owner, name, p))])
    const o = repo?.repo.owner ?? owner
    const n = repo?.repo.name ?? name
    const label = mod?.module.label || p
    const facts = [mod?.module.language, mod?.module.buildTool].filter(Boolean).join(", ")
    return {
      title: `${label} · ${o}/${n}`,
      description: mod?.readme?.description || `The module ${p} of ${o}/${n}${facts ? `: ${facts}` : ""}.`,
      alternates: { canonical: modulePath(o, n, p) },
    }
  },
  async structured({ api, qc, params: { owner, name, path } }, base) {
    const p = pathOf(path)
    const [repo, mod] = await Promise.all([peek(qc, repoQuery(api, owner, name)), peek(qc, moduleQuery(api, owner, name, p))])
    if (!repo || !mod) return []
    const { owner: o, name: n } = repo.repo
    const label = mod.module.label || p
    return [
      ld.page(base, modulePath(o, n, p), label),
      ld.module(base, modulePath(o, n, p), repo, mod),
      ld.breadcrumbs(base, crumbs.module(o, n, repo.group, trail(o, n, repo.modules?.nodes ?? [], p), p, label)),
    ]
  },
  render: ({ params: { owner, name, path } }) => <ModuleView owner={owner} name={name} path={pathOf(path)} />,
}
