import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { site } from '../lib/krantho'

// A picture of the portal: one of the screenshots the portal's own Guide shows, taken of a made-up catalogue in both
// themes (web/public/guide, with their sizes in web/src/features/guide/shots.json). next.config.ts copies them to
// public/guide; the stylesheet shows the one of the theme the reader picked (`.shot` in globals.css).
const sizes = (
  JSON.parse(readFileSync(join(process.cwd(), '..', 'web', 'src', 'features', 'guide', 'shots.json'), 'utf8')) as {
    sizes: Record<string, { width: number; height: number }>
  }
).sizes

export function Shot({ name, alt }: { name: string; alt: string }): React.ReactElement {
  const size = sizes[name]
  if (!size) throw new Error(`shot: no picture named ${name} in the Guide's shots.json`)
  const picture = (theme: 'light' | 'dark'): React.ReactElement => (
    <img
      className={`shot-${theme}`}
      src={`${site.basePath}/guide/${name}-${theme}.webp`}
      width={size.width}
      height={size.height}
      alt={alt}
      loading="lazy"
      decoding="async"
    />
  )
  return (
    <figure className="shot">
      {picture('light')}
      {picture('dark')}
    </figure>
  )
}
