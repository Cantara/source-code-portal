// Assembles web/bundle, the directory `scp serve` runs (web.dir): the standalone server of `next build` with its static files and
// public/, the diagram frame (render-dist, which scp serves at /_render/), and BUILD with the build id. Fails when the static files
// outgrow their budget (gzip): JavaScript 460 KB, CSS 25 KB, and no fonts. The frame is apart from it: a page loads it only for a
// diagram, and each renderer and diagram type only when one is drawn; its entry, the part every diagram loads, has 20 KB.
import { cpSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs"
import { join } from "node:path"
import { gzipSync } from "node:zlib"

const web = new URL("..", import.meta.url).pathname
const out = join(web, "bundle")
rmSync(out, { recursive: true, force: true })
cpSync(join(web, ".next/standalone"), out, { recursive: true, verbatimSymlinks: true })
cpSync(join(web, ".next/static"), join(out, ".next/static"), { recursive: true })
cpSync(join(web, "public"), join(out, "public"), { recursive: true })
cpSync(join(web, "render-dist"), join(out, "render"), { recursive: true })
// The build the pages know (NEXT_PUBLIC_BUILD_ID), written last: scp sends the running bundle's as X-SCP-Build, and restarts the web
// UI server when the file is rewritten.
writeFileSync(join(out, "BUILD"), `${process.env.BUILD_ID ?? "dev"}\n`)

const kb = 1000
const files = readdirSync(join(web, ".next/static"), { recursive: true, encoding: "utf8" })
const gz = (f: string) => gzipSync(readFileSync(join(web, ".next/static", f))).length
const sum = (ext: string) => files.filter((f) => f.endsWith(ext)).reduce((n, f) => n + gz(f), 0)
const js = sum(".js")
const css = sum(".css")
const failures: string[] = []
if (js > 460 * kb) failures.push(`JavaScript ${js} B > 460 KB`)
if (css > 25 * kb) failures.push(`CSS ${css} B > 25 KB`)
for (const f of files) if (/\.(woff2?|ttf|otf)$/.test(f)) failures.push(`font ${f}: the UI uses the system font stack`)
const frame = readFileSync(join(web, "render-dist/frame.html"), "utf8")
const entry = [...frame.matchAll(/(?:src|href)="\.\/(assets\/[^"]+)"/g)].reduce(
  (n, m) => n + gzipSync(readFileSync(join(web, "render-dist", m[1] ?? ""))).length,
  0,
)
if (entry > 20 * kb) failures.push(`diagram frame entry ${entry} B > 20 KB`)
console.log(`bundle: ${out}; JavaScript ${js} B, CSS ${css} B, diagram frame entry ${entry} B (gzip)`)
if (failures.length > 0) {
  console.error(failures.join("\n"))
  process.exit(1)
}
