// Package serve answers a browser with a built Sopro application, from a
// directory or from inside a Go program. It is for the server: it does not
// go into the application.
package serve

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
	"sync"
)

// FS returns a handler for what `sopro build` wrote, with index.html at the
// top of build. With the build embedded, the program needs no file beside
// it:
//
//	//go:embed all:dist
//	var files embed.FS
//
//	dist, _ := fs.Sub(files, "dist")
//	mux.Handle("/api/", api)
//	mux.Handle("/", serve.FS(dist))
//
// A path without a file extension that is not a file is a page of the
// application, and gets index.html, so that a reload keeps the user where
// they are. Files under /assets/ carry a hash of their content in the name
// and are kept by the browser for good; everything else is asked for again
// each time, and answered with 304 when it has not changed. A copy written
// by `sopro build -precompress` is sent to a browser that takes it.
//
// For a directory give os.DirFS("dist"). An application built with -base
// needs http.StripPrefix around the handler.
//
// It answers GET and HEAD, and any other method with 405: a call that was
// meant for the API and missed it should not get a page and a 200.
func FS(build fs.FS, options ...Option) http.Handler {
	h := &handler{files: build}
	for _, set := range options {
		set(h)
	}
	return h
}

// Option changes how FS answers.
type Option func(*handler)

// Missing sets what answers in the place of the application while build has
// no index.html, as in a program compiled before the interface: a page in the
// language of the product. Without it the answer is 503 and a line of text.
func Missing(page http.Handler) Option { return func(h *handler) { h.missing = page } }

type handler struct {
	files   fs.FS
	missing http.Handler
	tags    sync.Map // name of an embedded file -> its entity tag
}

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

func (h *handler) isFile(name string) bool {
	info, err := fs.Stat(h.files, name)
	return err == nil && !info.IsDir()
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if name == "" || !h.isFile(name) {
		if path.Ext(name) != "" {
			http.NotFound(w, r)
			return
		}
		name = "index.html"
		if !h.isFile(name) {
			if h.missing != nil {
				h.missing.ServeHTTP(w, r)
				return
			}
			http.Error(w, "the application was not built: there is no index.html", http.StatusServiceUnavailable)
			return
		}
	}
	if strings.HasPrefix(name, "assets/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	kind := contentType(path.Ext(name))
	if kind != "" {
		w.Header().Set("Content-Type", kind)
	}
	w.Header().Add("Vary", "Accept-Encoding")
	accepted := r.Header.Get("Accept-Encoding")
	for _, enc := range [][2]string{{"br", ".br"}, {"gzip", ".gz"}} {
		// Without its kind the browser would guess it from the packed bytes.
		if kind == "" || !accepts(accepted, enc[0]) || r.Header.Get("Range") != "" || !h.isFile(name+enc[1]) {
			continue
		}
		w.Header().Set("Content-Encoding", enc[0])
		h.send(w, r, name+enc[1])
		return
	}
	h.send(w, r, name)
}

// contentType is not left to the machine alone: a server without a table of
// types would send the application as something a browser refuses to run.
func contentType(ext string) string {
	switch ext {
	case ".html":
		return "text/html; charset=utf-8"
	case ".js":
		return "text/javascript; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".wasm":
		return "application/wasm"
	case ".webmanifest":
		return "application/manifest+json"
	case ".woff2":
		return "font/woff2"
	case ".ttf":
		return "font/ttf"
	case ".otf":
		return "font/otf"
	}
	return mime.TypeByExtension(ext)
}

func (h *handler) send(w http.ResponseWriter, r *http.Request, name string) {
	f, err := h.files.Open(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		http.Error(w, "the file cannot be read", http.StatusInternalServerError)
		return
	}
	content, ok := f.(io.ReadSeeker)
	if !ok {
		data, err := io.ReadAll(f)
		if err != nil {
			http.Error(w, "the file cannot be read", http.StatusInternalServerError)
			return
		}
		content = strings.NewReader(string(data))
	}
	if info.ModTime().IsZero() {
		// An embedded file has no time to be compared by.
		tag, known := h.tags.Load(name)
		if !known {
			sum := sha256.New()
			if _, err := io.Copy(sum, content); err == nil {
				tag = `"` + hex.EncodeToString(sum.Sum(nil)[:12]) + `"`
				h.tags.Store(name, tag)
			}
			if _, err := content.Seek(0, io.SeekStart); err != nil {
				http.Error(w, "the file cannot be read", http.StatusInternalServerError)
				return
			}
		}
		if tag, ok := tag.(string); ok {
			w.Header().Set("ETag", tag)
		}
	}
	http.ServeContent(w, r, "", info.ModTime(), content)
}
