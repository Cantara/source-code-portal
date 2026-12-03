// After `next build`: the screenshots of the portal's Guide (web/public/guide), which the landing page shows, copied
// into the built site as they are. They are WebP at twice the size already, so they get no copies at other widths.
import { cpSync } from 'node:fs'
import { join } from 'node:path'

const here = import.meta.dirname
cpSync(join(here, '..', 'web', 'public', 'guide'), join(here, 'out', 'guide'), { recursive: true })
