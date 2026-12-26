package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/soproui/sopro/internal/static"
)

// devScript is loaded only by pages that `sopro dev` serves. It reloads the
// page when the server announces a new build. It is never part of a build,
// and it is a file of its own because the page's policy forbids inline
// scripts.
const devScript = `new EventSource("/__sopro/events").addEventListener("reload", () => location.reload());
`

const devScriptTag = `<script src="/__sopro/reload.js"></script>`

// cmdDev builds the application, serves it and, whenever a source file
// changes, rebuilds and reloads the page. The reload is a full one: state
// is not preserved.
func cmdDev(args []string) error {
	fl := flag.NewFlagSet("dev", flag.ExitOnError)
	addr := fl.String("addr", "127.0.0.1:8080", "listen address")
	compiler := fl.String("compiler", "tinygo", "compiler: tinygo or go (go builds faster, tinygo is what ships)")
	proxy := fl.String("proxy", "", "backend URL that receives the requests under -proxy-prefix, e.g. http://127.0.0.1:9000")
	prefix := fl.String("proxy-prefix", "/api/", "path prefix sent to -proxy")
	fl.Parse(args)
	pkg := "."
	if fl.NArg() > 0 {
		pkg = fl.Arg(0)
	}

	dist, err := os.MkdirTemp("", "sopro-dev-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dist)

	build := func() error {
		start := time.Now()
		if err := cmdBuild([]string{"-quiet", "-pwa", "none", "-compiler", *compiler, "-o", dist, pkg}); err != nil {
			return err
		}
		fmt.Printf("built in %s\n", time.Since(start).Round(10*time.Millisecond))
		return nil
	}
	if err := build(); err != nil {
		fmt.Fprintln(os.Stderr, "sopro:", err)
		fmt.Fprintln(os.Stderr, "sopro: waiting for changes")
	}

	events := &broadcaster{}
	go watch(pkg, func() {
		if err := build(); err != nil {
			fmt.Fprintln(os.Stderr, "sopro:", err) // keep serving the last good build
			return
		}
		events.send()
	})

	var backend http.Handler
	if *proxy != "" {
		target, err := url.Parse(*proxy)
		if err != nil || target.Host == "" {
			return fmt.Errorf("invalid -proxy %q", *proxy)
		}
		backend = httputil.NewSingleHostReverseProxy(target)
	}
	files := static.Handler(dist)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/__sopro/events":
			events.serve(w, r)
		case r.URL.Path == "/__sopro/reload.js":
			w.Header().Set("Content-Type", "text/javascript")
			w.Header().Set("Cache-Control", "no-store")
			io.WriteString(w, devScript)
		case backend != nil && strings.HasPrefix(r.URL.Path, *prefix):
			backend.ServeHTTP(w, r)
		case filepath.Ext(r.URL.Path) != "" && r.URL.Path != "/index.html":
			files.ServeHTTP(w, r)
		default: // the page itself, for any route: add the reload script
			index, err := os.ReadFile(filepath.Join(dist, "index.html"))
			if err != nil {
				http.Error(w, "the first build has not succeeded yet; see the terminal", http.StatusServiceUnavailable)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			w.Write(bytes.Replace(index, []byte("</body>"), []byte(devScriptTag+"\n</body>"), 1))
		}
	})
	fmt.Printf("serving at http://%s (reloads on change; Ctrl+C to stop)\n", *addr)
	return http.ListenAndServe(*addr, handler)
}

// broadcaster tells every open page that a new build is ready.
type broadcaster struct {
	mu      sync.Mutex
	clients map[chan struct{}]bool
}

func (b *broadcaster) send() {
	b.mu.Lock()
	defer b.mu.Unlock()
	for c := range b.clients {
		select {
		case c <- struct{}{}:
		default:
		}
	}
}

func (b *broadcaster) serve(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	c := make(chan struct{}, 1)
	b.mu.Lock()
	if b.clients == nil {
		b.clients = map[chan struct{}]bool{}
	}
	b.clients[c] = true
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		delete(b.clients, c)
		b.mu.Unlock()
	}()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()
	for {
		select {
		case <-c:
			fmt.Fprint(w, "event: reload\ndata: 1\n\n")
			flusher.Flush()
		case <-r.Context().Done():
			return
		}
	}
}

// watch calls changed after the source files of pkg or of its non-standard
// dependencies change. It polls modification times: no dependency, and the
// set of files is small.
func watch(pkg string, changed func()) {
	last := snapshot(pkg)
	for {
		time.Sleep(400 * time.Millisecond)
		now := snapshot(pkg)
		if now == last {
			continue
		}
		// Editors write in bursts; wait until the files are quiet.
		for {
			time.Sleep(150 * time.Millisecond)
			again := snapshot(pkg)
			if again == now {
				break
			}
			now = again
		}
		last = now
		changed()
	}
}

// snapshot summarizes the watched files as a string that changes when any
// of them is added, removed or modified.
func snapshot(pkg string) string {
	cmd := exec.Command("go", "list", "-deps", "-f", "{{if not .Standard}}{{.Dir}}{{end}}", pkg)
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	out, err := cmd.Output()
	dirs := strings.Fields(string(out))
	if err != nil || len(dirs) == 0 {
		// The package does not load (a syntax error, for instance): fall
		// back to the tree below the current directory.
		dirs = nil
		filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
			if err == nil && d.IsDir() {
				if name := d.Name(); p != "." && (strings.HasPrefix(name, ".") || name == "dist") {
					return filepath.SkipDir
				}
				dirs = append(dirs, p)
			}
			return nil
		})
	}
	var b strings.Builder
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			ext := filepath.Ext(e.Name())
			if e.IsDir() || (ext != ".go" && ext != ".css" && ext != ".js" && e.Name() != "go.mod") {
				continue
			}
			if info, err := e.Info(); err == nil {
				fmt.Fprintf(&b, "%s/%s %d %d\n", dir, e.Name(), info.ModTime().UnixNano(), info.Size())
			}
		}
	}
	return b.String()
}
