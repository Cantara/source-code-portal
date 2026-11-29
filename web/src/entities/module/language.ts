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
  "Objective-C": "bg-[#438eff]",
  "C#": "bg-[#178600]",
  "F#": "bg-[#b845fc]",
  "Visual Basic": "bg-[#945db7]",
  Scala: "bg-[#c22d40]",
  Groovy: "bg-[#4298b8]",
  Ruby: "bg-[#701516]",
  PHP: "bg-[#4f5d95]",
  Dart: "bg-[#00b4ab]",
  Elixir: "bg-[#6e4a7e]",
  "C++": "bg-[#f34b7d]",
  C: "bg-[#555555]",
  Haskell: "bg-[#5e5086]",
  Julia: "bg-[#a270ba]",
  R: "bg-[#198ce7]",
  Crystal: "bg-[#000100]",
  Zig: "bg-[#ec915c]",
  Nim: "bg-[#ffc200]",
  Clojure: "bg-[#db5855]",
  Erlang: "bg-[#b83998]",
}

/** dotOf is the class that colours a language's dot. */
export const dotOf = (language: string) => dots[language] ?? "bg-muted-foreground"

/** languagesText is "Rust 55% · Swift 40% · TypeScript": a repository's languages, each with its share when GitHub counts one. */
export const languagesText = (ls: { name: string; percent: number }[]) =>
  ls.map((l) => (l.percent > 0 ? `${l.name} ${l.percent}%` : l.name)).join(" · ")
