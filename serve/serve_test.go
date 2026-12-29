package serve

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestEmbeddedBuild(t *testing.T) {
	h := FS(fstest.MapFS{
		"index.html":         {Data: []byte("<p>page</p>")},
		"assets/app.wasm":    {Data: []byte("plain")},
		"assets/app.wasm.br": {Data: []byte("BR")},
		"static/logo.svg":    {Data: []byte("<svg/>")},
	})
	get := func(path string, headers ...string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		for i := 0; i+1 < len(headers); i += 2 {
			r.Header.Set(headers[i], headers[i+1])
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := get("/orders/7"); w.Code != 200 || w.Body.String() != "<p>page</p>" {
		t.Fatalf("a page: %d %q", w.Code, w.Body)
	}
	if w := get("/static"); w.Body.String() != "<p>page</p>" {
		t.Fatal("a directory is not listed")
	}
	if w := get("/missing.png"); w.Code != 404 {
		t.Fatalf("a file that is not there: %d", w.Code)
	}
	w := get("/assets/app.wasm", "Accept-Encoding", "br")
	if w.Body.String() != "BR" || w.Header().Get("Content-Type") != "application/wasm" || w.Header().Get("Content-Encoding") != "br" {
		t.Fatalf("packed: %q %v", w.Body, w.Header())
	}
	// An embedded file has no time: its content says whether it changed.
	tag := get("/static/logo.svg").Header().Get("ETag")
	if tag == "" {
		t.Fatal("no entity tag")
	}
	if w := get("/static/logo.svg", "If-None-Match", tag); w.Code != http.StatusNotModified {
		t.Fatalf("the same file again: %d", w.Code)
	}
	if packed := w.Header().Get("ETag"); packed == get("/assets/app.wasm").Header().Get("ETag") {
		t.Fatal("two encodings share a tag")
	}
	h = FS(fstest.MapFS{".gitkeep": {}})
	if w := get("/"); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("nothing was built: %d", w.Code)
	}
}

func TestMissing(t *testing.T) {
	page := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte("a interface nao foi incluida"))
	})
	for _, c := range []struct {
		build  fstest.MapFS
		method string
		code   int
		body   string
	}{
		{fstest.MapFS{}, "GET", 503, "a interface nao foi incluida"},
		{fstest.MapFS{}, "POST", 405, "method not allowed\n"},
		{fstest.MapFS{"index.html": {Data: []byte("page")}}, "GET", 200, "page"},
	} {
		w := httptest.NewRecorder()
		FS(c.build, Missing(page)).ServeHTTP(w, httptest.NewRequest(c.method, "/", nil))
		if w.Code != c.code || w.Body.String() != c.body {
			t.Errorf("%s: %d %q", c.method, w.Code, w.Body)
		}
	}
}
