// Checks the built site (out/): every link from a page to another page of the site leads to a file that exists, and
// every #fragment to an element with that id. Run after `pnpm build`; a broken link fails with its page and target.
import { existsSync, readdirSync, readFileSync, statSync } from 'node:fs'
import { join, relative } from 'node:path'

const out = join(import.meta.dirname, 'out')
const pages = []
const walk = (dir) => {
  for (const name of readdirSync(dir)) {
    const path = join(dir, name)
    if (statSync(path).isDirectory()) walk(path)
    else if (name.endsWith('.html')) pages.push(path)
  }
}
walk(out)

// The path the site is served under (/source-code-portal on Pages, none locally): the prefix of the stylesheet's address
const first = readFileSync(join(out, 'index.html'), 'utf8')
const base = /href="([^"]*)\/_next\//.exec(first)?.[1] ?? ''

const idsOf = new Map()
const ids = (file) => {
  if (!idsOf.has(file)) {
    const html = readFileSync(file, 'utf8')
    idsOf.set(file, new Set([...html.matchAll(/\sid="([^"]+)"/g)].map((m) => m[1])))
  }
  return idsOf.get(file)
}

const broken = []
for (const page of pages) {
  const html = readFileSync(page, 'utf8')
  for (const [, href] of html.matchAll(/<a\b[^>]*\shref="([^"]+)"/g)) {
    const link = href.replace(/&amp;/g, '&')
    if (/^(https?:|mailto:)/.test(link)) continue
    const [path, fragment] = link.split('#')
    let target = page
    if (path) {
      if (!path.startsWith(`${base}/`)) {
        broken.push(`${relative(out, page)}: ${link} (not under the site's path, or relative)`)
        continue
      }
      const local = join(out, decodeURIComponent(path.slice(base.length)))
      target = existsSync(local) && statSync(local).isDirectory() ? join(local, 'index.html') : local
      if (!existsSync(target)) {
        broken.push(`${relative(out, page)}: ${link} (no such page)`)
        continue
      }
    }
    if (fragment && target.endsWith('.html') && !ids(target).has(decodeURIComponent(fragment))) {
      broken.push(`${relative(out, page)}: ${link} (no such heading)`)
    }
  }
}
if (broken.length) {
  console.error(`${broken.length} broken links:\n${[...new Set(broken)].join('\n')}`)
  process.exit(1)
}
console.log(`${pages.length} pages, every link leads somewhere`)
