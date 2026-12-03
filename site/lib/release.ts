import { readFileSync } from 'node:fs'
import { join } from 'node:path'

/** The newest release: the first version heading of the repository's CHANGELOG.md */
export const release: string = (() => {
  const log = readFileSync(join(process.cwd(), '..', 'CHANGELOG.md'), 'utf8')
  const version = /^## \[?(\d+\.\d+\.\d+)/m.exec(log)?.[1]
  if (!version) throw new Error('CHANGELOG.md: no version heading (## x.y.z)')
  return version
})()
