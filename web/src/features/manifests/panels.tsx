import { prefetch } from "@/lib/load"
import type { Panel } from "@/lib/page"
import { manifestsQuery } from "./api"
import { ModulesPanel } from "./modules"
import { Dependencies, TechnologyCard } from "./view"

type Params = { owner: string; name: string }

const prefetchManifests: Panel<Params>["prefetch"] = ({ api, qc, params: { owner, name } }) =>
  prefetch(qc, manifestsQuery(api, owner, name))

/** technologyPanel is the repository's technology and the catalogued repositories it uses and is used by. */
export const technologyPanel: Panel<Params> = {
  id: "technology",
  column: "side",
  prefetch: prefetchManifests,
  render: ({ owner, name }) => <TechnologyCard owner={owner} name={name} />,
}

/** modulesPanel is the tree of a repository of several modules (the repository's detail carries it). */
export const modulesPanel: Panel<Params> = {
  id: "modules",
  column: "main",
  prefetch: () => Promise.resolve(),
  render: ({ owner, name }) => <ModulesPanel owner={owner} name={name} />,
}

/** dependenciesPanel is the repository's declared dependencies per manifest. */
export const dependenciesPanel: Panel<Params> = {
  id: "dependencies",
  column: "main",
  prefetch: prefetchManifests,
  render: ({ owner, name }) => <Dependencies owner={owner} name={name} />,
}
