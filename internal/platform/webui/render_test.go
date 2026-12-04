package webui

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRender serves the diagram frame's files with its own sandboxed policy and CORS, caches only the hashed assets, and serves nothing
// else: no other type, dotfile, listing or path out of render/.
func TestRender(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("render/frame.html", "<!doctype html><title>Diagram</title>")
	write("render/assets/frame-abc.js", "export {}")
	write("render/assets/.hidden.js", "x")
	write("render/notes.txt", "x")
	write("server.js", "secret")
	mux := http.NewServeMux()
	mux.Handle("GET "+RenderPrefix+"{file...}", Render(dir))

	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec
	}
	page := get("/_render/frame.html")
	if page.Code != http.StatusOK || !strings.HasPrefix(page.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("frame.html: %d %q", page.Code, page.Header().Get("Content-Type"))
	}
	h := page.Header()
	if h.Get("Content-Security-Policy") != RenderPolicy || !strings.Contains(RenderPolicy, "sandbox allow-scripts") ||
		strings.Contains(RenderPolicy, "allow-same-origin") || !strings.Contains(RenderPolicy, "frame-ancestors 'self'") {
		t.Errorf("policy %q", h.Get("Content-Security-Policy"))
	}
	if h.Get("Access-Control-Allow-Origin") != "*" || h.Get("Cache-Control") != "no-cache" {
		t.Errorf("frame.html headers: %v", h)
	}
	js := get("/_render/assets/frame-abc.js")
	if js.Code != http.StatusOK || !strings.HasPrefix(js.Header().Get("Content-Type"), "text/javascript") ||
		!strings.Contains(js.Header().Get("Cache-Control"), "immutable") {
		t.Errorf("asset: %d %v", js.Code, js.Header())
	}
	for _, p := range []string{"/_render/assets/.hidden.js", "/_render/notes.txt", "/_render/../server.js", "/_render/%2e%2e/server.js",
		"/_render/", "/_render/assets/", "/_render/missing.js"} {
		if rec := get(p); rec.Code == http.StatusOK {
			t.Errorf("%s: %d, want not found", p, rec.Code)
		}
	}
}
