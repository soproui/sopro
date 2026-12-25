package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/soproui/sopro/internal/static"
)

func cmdServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := fs.String("addr", "127.0.0.1:8080", "listen address")
	base := fs.String("base", "/", "URL path to serve the build under; the one it was built with")
	fs.Parse(args)
	dir := "dist"
	if fs.NArg() > 0 {
		dir = fs.Arg(0)
	}
	if _, err := os.Stat(filepath.Join(dir, "index.html")); err != nil {
		return fmt.Errorf("%s has no index.html; run `sopro build` first", dir)
	}
	prefix := "/" + strings.Trim(*base, "/")
	handler := static.Handler(dir)
	if prefix != "/" {
		mux := http.NewServeMux()
		mux.Handle(prefix+"/", http.StripPrefix(prefix, handler))
		mux.Handle("/", http.RedirectHandler(prefix+"/", http.StatusFound))
		handler = mux
		prefix += "/"
	}
	fmt.Printf("serving %s at http://%s%s\n", dir, *addr, prefix)
	return http.ListenAndServe(*addr, handler)
}
