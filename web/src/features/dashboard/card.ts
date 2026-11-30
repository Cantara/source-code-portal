import type { Schemas } from "@/lib/api/client"
import type { CardStyle } from "@/lib/preferences"

/** Parts are how each part of a product card is drawn, every one decided (design/layout.md, CL1). */
export type Parts = Required<Schemas["CardParts"]>

/** styles are the parts each card style draws. */
export const styles: Record<CardStyle, Parts> = {
  full: {
    header: "ring",
    work: "bars",
    people: "shown",
    recent: "inline",
    members: "hidden",
    modules: "tree",
    exceptions: "list",
    footer: "shown",
  },
  modules: {
    header: "pill",
    work: "bars",
    people: "shown",
    recent: "hidden",
    members: "hidden",
    modules: "tree",
    exceptions: "hidden",
    footer: "shown",
  },
  distilled: {
    header: "pill",
    work: "ratio",
    people: "hidden",
    recent: "list",
    members: "shown",
    modules: "line",
    exceptions: "chips",
    footer: "shown",
  },
  compact: {
    header: "pill",
    work: "line",
    people: "hidden",
    recent: "hidden",
    members: "hidden",
    modules: "line",
    exceptions: "chips",
    footer: "hidden",
  },
}

/**
 * partsOf is how the cards are drawn: the reader's style when they chose one (it replaces the portal's), else the layout's style
 * with the parts the admin set over it, else the full card.
 */
export function partsOf(card: Schemas["CardLayout"] | undefined, reader: CardStyle | undefined): Parts {
  if (reader) return styles[reader]
  const base = styles[card?.style ?? "full"]
  const set = Object.fromEntries(Object.entries(card?.parts ?? {}).filter(([, v]) => v !== undefined))
  return { ...base, ...set }
}
