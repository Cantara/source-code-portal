import { createStaticSite } from '@krantho/static'
import { initServerLoader } from '@krantho/ui-react/server'
import config from '../krantho.config'
import { collections } from '../krantho.collections'

// Pages read the markdown in ../docs through the site's loader. A link to another file of docs/
// (configuration.md#keys) becomes that page's address, under the path the site is served under, so the files read
// the same on GitHub and on the site.
export const site = createStaticSite({ config, collections })
initServerLoader(site.loader, site.rendering)

/** A docs page as the sidebar and the pager list it */
export interface DocLink {
  slug: string
  title: string
  href: string
  group: string
}

/** The address of a docs page: docs/README.md is the documentation's home page */
export function docHref(slug: string): string {
  return slug === 'index' ? '/docs/' : `/docs/${slug}/`
}

const orderOf = (fields: Record<string, unknown>): number =>
  typeof fields.order === 'number' ? fields.order : Number.MAX_SAFE_INTEGER

/**
 * Every documentation page in reading order: by `order`, so the groups follow their first page; the introduction
 * (docs/README.md) is first in the first group
 */
export async function docLinks(): Promise<DocLink[]> {
  const pages = await site.loader.listPublishedSummaries('docs')
  const links = [...pages]
    .sort(
      (a, b) =>
        orderOf(a.fields) - orderOf(b.fields) || String(a.fields.title).localeCompare(String(b.fields.title)),
    )
    .map((page) => ({
      slug: page.slug,
      // The documentation's home page, titled for the browser tab, is the introduction
      title: page.slug === 'index' ? 'Introduction' : String(page.fields.title),
      href: docHref(page.slug),
      group: typeof page.fields.group === 'string' ? page.fields.group : 'Start',
    }))
  const rest = links.filter((link) => link.slug !== 'index')
  const home = links.filter((link) => link.slug === 'index').map((link) => ({ ...link, group: rest[0]?.group ?? link.group }))
  const groups: string[] = []
  for (const link of rest) {
    if (!groups.includes(link.group)) groups.push(link.group)
  }
  return [...home, ...groups.flatMap((group) => rest.filter((link) => link.group === group))]
}
