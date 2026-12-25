package static

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHandler(t *testing.T) {
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, "assets"), 0o755)
	os.WriteFile(filepath.Join(dir, "index.html"), []byte("<p>index</p>"), 0o644)
	os.WriteFile(filepath.Join(dir, "assets", "app.wasm"), []byte("\x00asm"), 0o644)
	os.WriteFile(filepath.Join(filepath.Dir(dir), "secret.txt"), []byte("secret"), 0o644)
	h := Handler(dir)

	tests := []struct {
		method, path string
		status       int
		body, ctype  string
		cache        string
	}{
		{"GET", "/", 200, "<p>index</p>", "text/html", "no-cache"},
		{"GET", "/clientes/42", 200, "<p>index</p>", "text/html", "no-cache"},
		{"GET", "/assets/app.wasm", 200, "\x00asm", "application/wasm", "public, max-age=31536000, immutable"},
		{"GET", "/assets/missing.js", 404, "", "", ""},
		{"GET", "/../secret.txt", 404, "", "", ""},
		{"POST", "/", 405, "", "", ""},
	}
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(tt.method, "http://example.test/", nil)
		req.URL.Path = tt.path
		h.ServeHTTP(rec, req)
		if rec.Code != tt.status {
			t.Errorf("%s %s: status %d, want %d", tt.method, tt.path, rec.Code, tt.status)
			continue
		}
		if tt.status != http.StatusOK {
			continue
		}
		if got := rec.Body.String(); got != tt.body {
			t.Errorf("%s: body %q, want %q", tt.path, got, tt.body)
		}
		if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, tt.ctype) {
			t.Errorf("%s: Content-Type %q, want prefix %q", tt.path, got, tt.ctype)
		}
		if got := rec.Header().Get("Cache-Control"); got != tt.cache {
			t.Errorf("%s: Cache-Control %q, want %q", tt.path, got, tt.cache)
		}
	}
}

func TestPrecompressed(t *testing.T) {
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, "assets"), 0o755)
	os.WriteFile(filepath.Join(dir, "index.html"), []byte("<p>index</p>"), 0o644)
	os.WriteFile(filepath.Join(dir, "assets", "app.wasm"), []byte("plain"), 0o644)
	os.WriteFile(filepath.Join(dir, "assets", "app.wasm.br"), []byte("BR"), 0o644)
	os.WriteFile(filepath.Join(dir, "assets", "app.wasm.gz"), []byte("GZ"), 0o644)
	os.WriteFile(filepath.Join(dir, "assets", "a.css"), []byte("css"), 0o644)
	os.WriteFile(filepath.Join(dir, "assets", "a.css.gz"), []byte("GZCSS"), 0o644)
	h := Handler(dir)

	for _, tt := range []struct{ path, accept, body, encoding, ctype string }{
		{"/assets/app.wasm", "gzip, deflate, br", "BR", "br", "application/wasm"},
		{"/assets/app.wasm", "gzip;q=1.0, br;q=0", "GZ", "gzip", "application/wasm"},
		{"/assets/app.wasm", "", "plain", "", "application/wasm"},
		{"/assets/app.wasm", "identity", "plain", "", "application/wasm"},
		{"/assets/a.css", "br, gzip", "GZCSS", "gzip", "text/css"},
		{"/", "br, gzip", "<p>index</p>", "", "text/html"},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "http://example.test"+tt.path, nil)
		req.Header.Set("Accept-Encoding", tt.accept)
		h.ServeHTTP(rec, req)
		if rec.Body.String() != tt.body || rec.Header().Get("Content-Encoding") != tt.encoding ||
			!strings.HasPrefix(rec.Header().Get("Content-Type"), tt.ctype) || rec.Header().Get("Vary") != "Accept-Encoding" {
			t.Errorf("%s with %q: body %q, encoding %q, type %q, vary %q", tt.path, tt.accept,
				rec.Body.String(), rec.Header().Get("Content-Encoding"), rec.Header().Get("Content-Type"), rec.Header().Get("Vary"))
		}
	}
	// The compressed copies are not addressable assets of their own type.
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "http://example.test/assets/app.wasm.br", nil))
	if rec.Header().Get("Content-Encoding") != "" {
		t.Errorf("a direct request for the .br copy must not claim an encoding")
	}
}
