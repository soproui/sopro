package api

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"strings"
	"testing"
)

func sendFile(t *testing.T, s *Server, name string, content []byte, kind string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	if kind != "" {
		form.WriteField("kind", kind)
	}
	part, _ := form.CreateFormFile("file", name)
	part.Write(content)
	form.Close()
	req := httptest.NewRequest("POST", "/api/files", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	return rec
}

func TestFiles(t *testing.T) {
	s := New()
	content := []byte{0, 0xFF, 0xFE, '\r', '\n', 0x80, 'a'} // not text: it must come back byte for byte
	rec := sendFile(t, s, `q "1".bin`, content, "contract")
	if rec.Code != 201 || !strings.Contains(rec.Body.String(), `"id":2`) || !strings.Contains(rec.Body.String(), `"size":7`) ||
		!strings.Contains(rec.Body.String(), `"kind":"contract"`) || strings.Contains(rec.Body.String(), "content") {
		t.Fatalf("upload = %d %s", rec.Code, rec.Body)
	}
	if _, list := call(t, s, "GET", "/api/files", ""); len(list["items"].([]any)) != 2 {
		t.Fatalf("list = %v", list)
	}

	got := httptest.NewRecorder()
	s.ServeHTTP(got, httptest.NewRequest("GET", "/api/files/2", nil))
	if got.Code != 200 || !bytes.Equal(got.Body.Bytes(), content) {
		t.Fatalf("download = %d %v", got.Code, got.Body.Bytes())
	}
	if h := got.Header(); h.Get("Content-Disposition") != `attachment; filename="q \"1\".bin"` ||
		h.Get("Content-Type") != "application/octet-stream" || h.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("headers = %v", h)
	}

	if rec = sendFile(t, s, "big.bin", make([]byte, MaxFileSize+1), ""); rec.Code != 413 || !strings.Contains(rec.Body.String(), "up to 2 MB") {
		t.Fatalf("too large = %d %s", rec.Code, rec.Body)
	}
	if rec = sendFile(t, s, "limit.bin", make([]byte, MaxFileSize), ""); rec.Code != 201 {
		t.Fatalf("at the limit = %d %s", rec.Code, rec.Body)
	}
	if code, _ := call(t, s, "POST", "/api/files", `{"name":"x"}`); code != 400 {
		t.Fatalf("not a form = %d", code)
	}
	if code, _ := call(t, s, "DELETE", "/api/files/2", ""); code != 204 {
		t.Fatalf("delete = %d", code)
	}
	if code, _ := call(t, s, "GET", "/api/files/2", ""); code != 404 {
		t.Fatalf("deleted = %d", code)
	}
	if _, stats := call(t, s, "POST", "/api/_test/reset", ""); stats["files"].(float64) != 1 {
		t.Fatalf("reset = %v", stats)
	}

	// Signed out, the secured server gives nothing.
	secured := NewSecured()
	if code, _ := call(t, secured, "GET", "/api/files/1", ""); code != 401 {
		t.Fatalf("signed out = %d", code)
	}
	if rec = sendFile(t, secured, "a.txt", []byte("a"), ""); rec.Code != 401 {
		t.Fatalf("signed out upload = %d", rec.Code)
	}
}
