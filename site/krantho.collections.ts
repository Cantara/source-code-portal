import { join } from 'node:path'
import { defineCollection, defineDocumentArchetype } from '@krantho/schema'
import { z } from 'zod'

// The fields of every documentation page, in each markdown file's frontmatter
const fields = z.object({
  title: z.string(),
  description: z.string(),
  group: z.string().describe('The sidebar group the page is listed under').optional(),
  order: z.number().describe("The page's place in the documentation; the groups follow their first page").optional(),
})

// The documentation is the markdown in the repository's docs/ folder, the same files GitHub and the portal show.
// docs/README.md is the documentation's home page (/docs/), and every other file is served at /docs/<file name>/.
// Each path ends in a slash: every page is a folder in the static output. Links between the files (github.md,
// configuration.md#keys) resolve to the pages.
const docs = defineCollection({
  name: 'docs',
  source: 'filesystem',
  directory: join(process.cwd(), '..', 'docs'),
  indexFile: 'README.md',
  path: '/docs/:slug/',
  archetype: defineDocumentArchetype({ id: 'site/docs', label: 'Docs', fields }),
})

// The landing page, one document (home), rendered at /: its fields are the hero, and the `##` sections of its body
// the rows below it, in the order of the section contract. The `###` headings of a section are its columns.
const landing = defineCollection({
  name: 'landing',
  source: 'filesystem',
  directory: join(process.cwd(), 'content', 'landing'),
  path: '/',
  sections: [
    'What it reads',
    'How it works',
    'Products and their cards',
    'The origin of a commit',
    'Health rules',
    'Access and security',
    'Interfaces',
    'Configuration',
    'Modes',
    'Run it',
  ],
  archetype: defineDocumentArchetype({
    id: 'site/landing',
    label: 'Landing',
    fields: z.object({
      title: z.string(),
      description: z.string(),
      eyebrow: z.string(),
      headline: z.string(),
      subline: z.string(),
      'primary-label': z.string(),
      'primary-href': z.string(),
      'secondary-label': z.string(),
      'secondary-href': z.string(),
    }),
  }),
})

export const collections = { docs, landing }
