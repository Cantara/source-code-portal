import { resolveConfig } from '@krantho/config'
import { basePathOf } from '@krantho/static/base-path'
import { prepareImages } from '@krantho/static/images'
import { cpSync } from 'node:fs'
import type { NextConfig } from 'next'
import { PHASE_DEVELOPMENT_SERVER, PHASE_PRODUCTION_BUILD } from 'next/constants'
import kranthoConfig from './krantho.config'

// `next build` writes the site to out/ as static files. They are served under
// the path of site.baseUrl: /<repository> on a GitHub Pages project site, and
// none on a custom domain. Each page is a folder (about/index.html), which
// every static host serves at /about/.
export default async function config(phase: string): Promise<NextConfig> {
  // The images in public/ get AVIF and WebP copies at widths from phones to 2×
  // desktop screens, in public/_krantho/images; pages show them through
  // <picture>. Only new and changed images are encoded again.
  if (phase === PHASE_PRODUCTION_BUILD || phase === PHASE_DEVELOPMENT_SERVER) {
    // The pictures of the documentation are in docs/images, where GitHub finds them; a page's `images/x.png` is
    // served from public/images (ignored by git)
    cpSync('../docs/images', 'public/images', { recursive: true })
    // The Guide's screenshots, for the landing page while developing; a build copies them into out/ (copy-shots.mjs)
    if (phase === PHASE_DEVELOPMENT_SERVER) cpSync('../web/public/guide', 'public/guide', { recursive: true })
    await prepareImages({ config: kranthoConfig })
  }
  return {
    output: 'export',
    basePath: basePathOf(resolveConfig(kranthoConfig, process.env).site.baseUrl),
    trailingSlash: true,
    images: { unoptimized: true },
    // Loaded by Node at build, not bundled: they load optional packages on demand
    serverExternalPackages: ['@krantho/static', '@krantho/server'],
  }
}
