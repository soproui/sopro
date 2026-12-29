// Package static serves a built Sopro application from a directory.
package static

import (
	"net/http"
	"os"

	"github.com/soproui/sopro/serve"
)

// Handler serves the files in dir as serve.FS does.
func Handler(dir string) http.Handler { return serve.FS(os.DirFS(dir)) }
