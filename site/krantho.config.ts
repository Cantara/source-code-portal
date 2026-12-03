import { defineKranthoConfig } from '@krantho/config'

/**
 * The site: a landing page (content/landing/home.md) and the documentation, whose pages are the markdown files in
 * ../docs, the same files GitHub and the portal itself show. The Pages workflow sets KRANTHO_SITE_BASE_URL to the
 * address Pages serves the site at; its path is the path every page is served under.
 */
export default defineKranthoConfig({
  site: {
    domain: 'localhost',
    name: 'Source Code Portal',
    description:
      'A dashboard of an organisation on GitHub: its repositories grouped into products, with their health, activity, releases, documentation and open work. One binary, read-only towards GitHub.',
    language: 'en',
    baseUrl: 'http://localhost:3000',
  },
  // The folder whose git history dates each documentation page
  paths: { contentDir: '../docs' },
  // The markdown files are the content: no database, every page written at build
  persistence: { provider: 'filesystem' },
  cache: { pages: 'none' },
  // The docs hold text such as @claude and @types/node: no @field substitution
  content: { atNotation: false },
  // The structured data each page carries
  seo: {
    identity: 'WebSite',
    collections: { docs: ['TechArticle'], landing: ['WebPage'] },
  },
})
