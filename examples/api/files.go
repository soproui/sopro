package api

import (
	"io"
	"mime"
	"net/http"
	"slices"
	"strconv"
)

// MaxFileSize is the largest file /api/files accepts.
const MaxFileSize = 2 << 20

// Document is a file kept by /api/files. A real backend keeps the content
// in storage made for it and checks what the file really is; this one keeps
// everything in memory and believes the browser.
type Document struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Size int    `json:"size"`
	Kind string `json:"kind"`

	mime    string
	content []byte
}

// filesRoute implements:
//
//	GET    /api/files       the list, without the contents
//	POST   /api/files       a form (multipart/form-data) with the file in
//	                        "file" and, optionally, a "kind"
//	GET    /api/files/{id}  the content, as an attachment
//	DELETE /api/files/{id}
func (s *Server) filesRoute(w http.ResponseWriter, r *http.Request, rest []string) {
	switch {
	case len(rest) == 0 && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"items": s.files})
	case len(rest) == 0 && r.Method == http.MethodPost:
		s.receiveFile(w, r)
	case len(rest) == 1 && (r.Method == http.MethodGet || r.Method == http.MethodDelete):
		id, _ := strconv.Atoi(rest[0])
		i := slices.IndexFunc(s.files, func(d Document) bool { return d.ID == id })
		if i < 0 {
			writeError(w, http.StatusNotFound, "File not found", nil)
			return
		}
		if r.Method == http.MethodDelete {
			s.files = slices.Delete(s.files, i, i+1)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		d := s.files[i]
		w.Header().Set("Content-Type", d.mime)
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": d.Name}))
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(d.content)
	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
	}
}

func (s *Server) receiveFile(w http.ResponseWriter, r *http.Request) {
	// The whole request is read before it is judged: a browser that is cut
	// off while sending reports a failed connection, not the answer.
	r.Body = http.MaxBytesReader(w, r.Body, 16*MaxFileSize)
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "Send the file in the field \"file\" of a form", nil)
		return
	}
	defer file.Close()
	if header.Size > MaxFileSize {
		writeError(w, http.StatusRequestEntityTooLarge, "Files can have up to 2 MB", nil)
		return
	}
	content, err := io.ReadAll(file)
	if err != nil {
		writeError(w, http.StatusBadRequest, "The file did not arrive whole", nil)
		return
	}
	kind := r.FormValue("kind")
	if kind == "" {
		kind = "other"
	}
	// The type is the one a browser may show as it is; anything else is
	// served as bytes to save.
	typ := "application/octet-stream"
	if sent := header.Header.Get("Content-Type"); sent == "application/pdf" || sent == "image/png" || sent == "image/jpeg" {
		typ = sent
	}
	s.nextFile++
	d := Document{ID: s.nextFile, Name: header.Filename, Size: len(content), Kind: kind, mime: typ, content: content}
	s.files = append(s.files, d)
	writeJSON(w, http.StatusCreated, d)
}

func (s *Server) resetFiles() {
	guide := []byte("Sopro reference application\n\nThis file came from the example API.\n")
	s.files = []Document{{ID: 1, Name: "welcome.txt", Size: len(guide), Kind: "other", mime: "application/octet-stream", content: guide}}
	s.nextFile = 1
}
