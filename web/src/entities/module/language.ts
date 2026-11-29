/**
 * dots are the languages' colours (GitHub's linguist colours), as classes: no inline style, the CSP forbids it. A language not
 * listed is drawn grey. Colour is the language only: a module has no health or activity of its own.
 */
const dots: Record<string, string> = {
  Go: "bg-[#00add8]",
  Java: "bg-[#b07219]",
  Kotlin: "bg-[#a97bff]",
  JavaScript: "bg-[#f1e05a]",
  TypeScript: "bg-[#3178c6]",
  Python: "bg-[#3572a5]",
  Rust: "bg-[#dea584]",
  Swift: "bg-[#f05138]",
  "C#": "bg-[#178600]",
  Ruby: "bg-[#701516]",
  PHP: "bg-[#4f5d95]",
}

/** dotOf is the class that colours a language's dot. */
export const dotOf = (language: string) => dots[language] ?? "bg-muted-foreground"
