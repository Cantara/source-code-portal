// Mermaid in the diagram frame: strict security (labels escaped, no click handlers or links run), the page's colours and font through
// the base theme, and every diagram type of the pinned release, each loaded when a diagram of its type first appears.
import mermaid from "mermaid"
import { mix, type Colours } from "./colours"

let n = 0

export async function draw(source: string, c: Colours, plain = false): Promise<string> {
  const node = mix(c.card, c.primary, c.dark ? 0.22 : 0.1)
  const edge = mix(c.border, c.primary, 0.55)
  mermaid.initialize({
    startOnLoad: false,
    securityLevel: "strict",
    suppressErrorRendering: true,
    deterministicIds: true,
    maxTextSize: 50_000,
    htmlLabels: !plain,
    theme: "base",
    fontFamily: c.font,
    themeVariables: {
      darkMode: c.dark,
      background: c.card,
      fontFamily: c.font,
      fontSize: "14px",
      primaryColor: node,
      primaryTextColor: c.foreground,
      primaryBorderColor: edge,
      secondaryColor: mix(c.card, c.primary, c.dark ? 0.12 : 0.05),
      secondaryTextColor: c.foreground,
      secondaryBorderColor: c.border,
      tertiaryColor: c.muted,
      tertiaryTextColor: c.foreground,
      tertiaryBorderColor: c.border,
      lineColor: c.mutedForeground,
      textColor: c.foreground,
      titleColor: c.foreground,
      mainBkg: node,
      nodeBorder: edge,
      clusterBkg: c.muted,
      clusterBorder: c.border,
      edgeLabelBackground: c.card,
      noteBkgColor: mix(c.card, "#e8b931", c.dark ? 0.25 : 0.2),
      noteTextColor: c.foreground,
      noteBorderColor: mix(c.border, "#e8b931", 0.5),
    },
  })
  const { svg } = await mermaid.render(`scp-diagram-${++n}`, source)
  return svg
}
