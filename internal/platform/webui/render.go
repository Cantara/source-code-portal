package webui

import (
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// RenderPrefix is where the diagram frame is served: the files of the bundle's render/ directory (web/render, built by Vite).
const RenderPrefix = "/_render/"

// RenderPolicy is the frame's own policy. The frame is sandboxed (scripts only, never allow-same-origin) by the page that embeds it and
// by this policy's sandbox directive, so it runs in an opaque origin even when opened alone; it is embedded only by the portal's pages.
// Its scripts and styles are its own, the inline styles diagram renderers write included; WebAssembly may compile (Graphviz); it
// fetches nothing but its own files.
const RenderPolicy = "default-src 'none'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data: blob:; font-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'self'; " +
	"sandbox allow-scripts"

const maxRenderAsset = 16 << 20

var renderTypes = map[string]string{ //nolint:gochecknoglobals // lookup table
	".html": "text/html; charset=utf-8",
	".js":   "text/javascript; charset=utf-8",
	".css":  "text/css; charset=utf-8",
	".json": "application/json",
	".wasm": "application/wasm",
}

// Render serves GET /_render/{file...} from dir's render/ directory: its regular files of the types above, never a listing, a dotfile
// or anything outside it (the directory is opened as a root). The frame's origin is opaque, so its module scripts are cross-origin
// requests: every answer allows any origin, which is safe for files that are the same for everyone and carry no credentials. The
// hashed files under assets/ are cached for good; frame.html is asked for again each time.
func Render(dir string) http.Handler {
	base := filepath.Join(dir, "render")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("file")
		mediaType, ok := renderTypes[strings.ToLower(path.Ext(name))]
		if !ok || !fs.ValidPath(name) || strings.HasPrefix(path.Base(name), ".") {
			http.NotFound(w, r)
			return
		}
		root, err := os.OpenRoot(base)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer func() { _ = root.Close() }()
		f, err := root.Open(name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer func() { _ = f.Close() }()
		info, err := f.Stat()
		if err != nil || !info.Mode().IsRegular() || info.Size() > maxRenderAsset {
			http.NotFound(w, r)
			return
		}
		h := w.Header()
		h.Set("Content-Type", mediaType)
		h.Set("Content-Security-Policy", RenderPolicy)
		h.Set("Access-Control-Allow-Origin", "*")
		h.Set("Cross-Origin-Resource-Policy", "cross-origin")
		if strings.HasPrefix(name, "assets/") {
			h.Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			h.Set("Cache-Control", "no-cache")
		}
		http.ServeContent(w, r, name, info.ModTime(), f)
	})
}
