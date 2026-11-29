import { queryOptions } from "@tanstack/react-query"
import { unwrap, type Api } from "@/lib/api/client"
import { keys } from "@/lib/api/queries"

/** moduleQuery is one module of a repository of several, its path percent-encoded into one segment as the contract has it. */
export const moduleQuery = (api: Api, owner: string, name: string, path: string) =>
  queryOptions({
    queryKey: keys.module(owner, name, path),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET("/repos/{owner}/{name}/modules/{modulePath}", { params: { path: { owner, name, modulePath: path } }, signal }),
      ),
  })

export const manifestsQuery = (api: Api, owner: string, name: string) =>
  queryOptions({
    queryKey: keys.manifests(owner, name),
    queryFn: ({ signal }) => unwrap(api.GET("/repos/{owner}/{name}/manifests", { params: { path: { owner, name } }, signal })),
  })
