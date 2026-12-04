import { fileURLToPath } from "node:url"
import { defineConfig } from "vite"

// The diagram frame, built apart from the Next.js app into render-dist/ (scripts/bundle.ts copies it to bundle/render, which scp serves
// at /_render/ with a policy of its own). Relative addresses, so the frame works under any prefix; each renderer and diagram type is a
// chunk of its own, loaded when first needed.
export default defineConfig({
  root: fileURLToPath(new URL(".", import.meta.url)),
  base: "./",
  logLevel: "warn",
  build: {
    outDir: fileURLToPath(new URL("../render-dist", import.meta.url)),
    emptyOutDir: true,
    target: "es2022",
    chunkSizeWarningLimit: 4_000,
    modulePreload: { polyfill: false },
    rollupOptions: { input: fileURLToPath(new URL("./frame.html", import.meta.url)) },
  },
})
