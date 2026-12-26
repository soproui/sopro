// Package static serves a built Sopro application from a directory.
package static

import (
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// accepts reports whether an Accept-Encoding header lists the encoding.
func accepts(header, encoding string) bool {
	for _, part := range strings.Split(header, ",") {
		name, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		if strings.TrimSpace(name) == encoding && strings.ReplaceAll(params, " ", "") != "q=0" {
			return true
		}
	}
	return false
}

// Handler serves the files in dir. Unknown paths without a file extension
// fall back to index.html so client-side routes survive a reload. Hashed
// files under /assets/ are cached as immutable; everything else is
// revalidated. When a .br or .gz copy of a file exists and the browser
// accepts the encoding, the copy is sent instead.
func Handler(dir string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		clean := path.Clean("/" + r.URL.Path)
		file := filepath.Join(dir, filepath.FromSlash(clean))
		if info, err := os.Stat(file); err != nil || info.IsDir() {
			if path.Ext(clean) != "" {
				http.NotFound(w, r)
				return
			}
			clean, file = "/index.html", filepath.Join(dir, "index.html")
		}
		if strings.HasPrefix(clean, "/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		ctype := mime.TypeByExtension(path.Ext(clean))
		switch path.Ext(clean) {
		case ".wasm":
			ctype = "application/wasm"
		case ".webmanifest":
			ctype = "application/manifest+json"
		}
		if ctype != "" {
			w.Header().Set("Content-Type", ctype)
		}
		// Precompressed copies written by `sopro build -precompress`.
		w.Header().Add("Vary", "Accept-Encoding")
		accepted := r.Header.Get("Accept-Encoding")
		for _, enc := range [][2]string{{"br", ".br"}, {"gzip", ".gz"}} {
			if !accepts(accepted, enc[0]) || r.Header.Get("Range") != "" {
				continue
			}
			if f, err := os.Open(file + enc[1]); err == nil {
				defer f.Close()
				if info, err := f.Stat(); err == nil && ctype != "" {
					w.Header().Set("Content-Encoding", enc[0])
					http.ServeContent(w, r, "", info.ModTime(), f)
					return
				}
			}
		}
		http.ServeFile(w, r, file)
	})
}
