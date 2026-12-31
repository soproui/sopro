//go:build browser

// Package browser runs the examples in real browsers.
//
//	go test -tags browser ./tests/browser -v
//
// Environment:
//
//	SOPRO_BROWSERS     comma-separated: chrome (headless, default), safari
//	SOPRO_COMPILERS    comma-separated: tinygo,go (default both)
//	SOPRO_EXAMPLES     comma-separated: counter,hello,layout,admin,crud,site,reference,console (default all)
//	SOPRO_BUILD_FLAGS  extra compiler flags, to try size-reducing variants
//	SOPRO_RESULTS_DIR  when set, each run is written there as JSON
//
// Safari has no headless mode: the test opens a visible tab and closes it at
// the end, which needs the permission to control Safari.
package browser

import (
	"bytes"
	"embed"
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/soproui/sopro/examples/api"
	launcher "github.com/soproui/sopro/internal/browser"
	"github.com/soproui/sopro/internal/static"
)

//go:embed harness.js scenarios/*.js
var scripts embed.FS

type result struct {
	OK        bool               `json:"ok"`
	Error     string             `json:"error,omitempty"`
	UserAgent string             `json:"userAgent"`
	Metrics   map[string]float64 `json:"metrics"`
}

// packages maps the name of a scenario to the application it drives.
var packages = map[string]string{
	"counter": "./examples/counter", "hello": "./examples/hello", "layout": "./examples/layout",
	"admin": "./examples/admin", "crud": "./examples/crud", "site": "./docs/site",
	"reference": "./examples/reference", "console": "./examples/console",
	"platform": "./tests/browser/platform", "forms": "./tests/browser/forms", "display": "./tests/browser/display", "shell": "./tests/browser/shell", "panels": "./tests/browser/panels",
	// Scenarios that are not the walk through an example: the findings of
	// the audit of the identity, and the two that need a coarse pointer.
	"homolog": "./docs/site", "touchsite": "./docs/site", "touchadmin": "./examples/admin",
}

func list(env, def string) []string {
	v := os.Getenv(env)
	if v == "" {
		v = def
	}
	return strings.Split(v, ",")
}

func TestExamples(t *testing.T) {
	runExamples(t, list("SOPRO_EXAMPLES", "counter,hello,layout,admin,crud,site,reference,console"),
		list("SOPRO_COMPILERS", "tinygo,go"), os.Getenv("SOPRO_BUILD_FLAGS"))
}

// TestPlatform checks what the client and the DOM layer do only in a
// browser: see scenarios/platform.js.
func TestPlatform(t *testing.T) {
	runExamples(t, []string{"platform"}, list("SOPRO_COMPILERS", "tinygo,go"), os.Getenv("SOPRO_BUILD_FLAGS"))
}

// TestForms checks the dialogs and the fields whose behavior is the browser's:
// see scenarios/forms.js.
func TestForms(t *testing.T) {
	runExamples(t, []string{"forms"}, list("SOPRO_COMPILERS", "tinygo,go"), os.Getenv("SOPRO_BUILD_FLAGS"))
}

// TestDisplay checks the measures and the keys of cards, lists and small
// parts, on a wide and on a narrow window: see scenarios/display.js.
func TestDisplay(t *testing.T) {
	runExamples(t, []string{"display"}, list("SOPRO_COMPILERS", "tinygo,go"), os.Getenv("SOPRO_BUILD_FLAGS"))
}

// TestShell runs the frame of an administrative application and the rows,
// logs and lists under a pointer and a scroll: see scenarios/shell.js.
func TestShell(t *testing.T) {
	runExamples(t, []string{"shell"}, list("SOPRO_COMPILERS", "tinygo,go"), os.Getenv("SOPRO_BUILD_FLAGS"))
}

// TestPanels checks what stays in reach and what does not move: a form in a
// dialog, a list over its buttons, a drawer beside the page, a message, the
// cards of a grid.
func TestPanels(t *testing.T) {
	runExamples(t, []string{"panels"}, list("SOPRO_COMPILERS", "tinygo,go"), os.Getenv("SOPRO_BUILD_FLAGS"))
}

// platformAPI is the server of the scenario of TestPlatform.
func platformAPI() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/live", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-From") != "platform" || r.Header.Get("Accept") != "text/event-stream" {
			http.Error(w, "without the headers of the client", http.StatusBadRequest)
			return
		}
		if r.Header.Get("Last-Event-ID") == "7" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		for _, piece := range []string{": hello\r", "\nretry: 100\r\ndata: ol\xc3", "\xa1\r\n\r", "\nid: 7\nevent: tick\ndata: one\nda",
			"ta:two\n\n", "data: after\n\ndata: cut before its end\n"} {
			io.WriteString(w, piece)
			w.(http.Flusher).Flush()
			time.Sleep(30 * time.Millisecond)
		}
	})
	mux.HandleFunc("POST /api/refused", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Left", "3")
		w.WriteHeader(http.StatusUnprocessableEntity)
		io.WriteString(w, `{"message":"invalid","errors":{"email":["already taken","and long"]}}`)
	})
	return mux
}

// TestSmallStack runs the deepest applications with less than the goroutine
// stack `sopro build` gives them: the reference application with a quarter of
// it, and the tutor, which links every component, with 112 KB (docs/adr/0008).
// Under TinyGo a stack has a fixed size and an overflow stops the program
// without a message (docs/adr/0007), so the margin is checked here instead of
// being found by a user.
func TestSmallStack(t *testing.T) {
	if !slices.Contains(list("SOPRO_COMPILERS", "tinygo,go"), "tinygo") {
		t.Skip("only TinyGo has fixed stacks")
	}
	runExamples(t, []string{"site"}, []string{"tinygo"}, "-stack-size=112kb")
	runExamples(t, []string{"reference"}, []string{"tinygo"}, "-stack-size=80kb")
}

// TestHomologation keeps the findings of the audit of the visual identity
// of v0.4 from coming back: see scenarios/homolog.js.
func TestHomologation(t *testing.T) {
	runExamples(t, []string{"homolog"}, list("SOPRO_COMPILERS", "tinygo,go"), os.Getenv("SOPRO_BUILD_FLAGS"))
}

// TestTouch runs the tutor and the admin example with a coarse pointer, as
// on a phone: controls of 44px with no density chosen, areas of touch of
// that size around what is drawn small, and a density chosen by the
// application winning. Only Chrome can be started with a pointer that is
// not the one of the machine.
func TestTouch(t *testing.T) {
	if !slices.Contains(list("SOPRO_BROWSERS", "chrome"), "chrome") {
		t.Skip("only Chrome can be started with a coarse pointer")
	}
	t.Setenv("SOPRO_BROWSERS", "chrome")
	t.Setenv("SOPRO_CHROME_FLAGS", strings.TrimSpace(os.Getenv("SOPRO_CHROME_FLAGS")+
		" --blink-settings=primaryPointerType=2,availablePointerTypes=2,primaryHoverType=1,availableHoverTypes=1"))
	runExamples(t, []string{"touchsite", "touchadmin"}, []string{"tinygo"}, os.Getenv("SOPRO_BUILD_FLAGS"))
}

func runExamples(t *testing.T, examples, compilers []string, flags string) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	harness, err := scripts.ReadFile("harness.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, example := range examples {
		if packages[example] == "" {
			t.Fatalf("unknown example %q", example)
		}
		scenario, err := scripts.ReadFile("scenarios/" + example + ".js")
		if err != nil {
			t.Fatalf("no scenario for example %q: %v", example, err)
		}
		script := append(append(bytes.Clone(harness), '\n'), scenario...)
		for _, compiler := range compilers {
			dist := filepath.Join(t.TempDir(), example+"-"+compiler)
			build := exec.Command("go", "run", "./cmd/sopro", "build",
				"-compiler", compiler, "-o", dist, "-flags", flags, packages[example])
			build.Dir = root
			if out, err := build.CombinedOutput(); err != nil {
				t.Fatalf("build %s with %s: %v\n%s", example, compiler, err, out)
			}
			for _, browser := range list("SOPRO_BROWSERS", "chrome") {
				name := example + "-" + compiler + "-" + browser
				t.Run(name, func(t *testing.T) {
					res := runInBrowser(t, dist, script, browser, example)
					if !res.OK {
						t.Fatalf("browser reported failure: %s", res.Error)
					}
					t.Logf("%v", res.Metrics)
					if dir := os.Getenv("SOPRO_RESULTS_DIR"); dir != "" {
						data, _ := json.MarshalIndent(res, "", "  ")
						if err := os.WriteFile(filepath.Join(dir, name+".json"), append(data, '\n'), 0o644); err != nil {
							t.Fatal(err)
						}
					}
				})
			}
		}
	}
}

// TestBasePath builds the tutor to be served under a path, serves it the
// way GitHub Pages serves a project (files under the path, 404.html with
// status 404 for anything else) and checks links, navigation and deep links.
func TestBasePath(t *testing.T) {
	served(t, "scenarios/base.js", []string{"-base", "/sopro/", "-fallback", "404.html", "-revision", "test-revision"}, func(dist string) http.HandlerFunc {
		notFound, err := os.ReadFile(filepath.Join(dist, "404.html"))
		if err != nil {
			t.Fatal(err)
		}
		return func(w http.ResponseWriter, r *http.Request) {
			rel := strings.TrimPrefix(r.URL.Path, "/sopro")
			if rel == "/" {
				rel = "/index.html"
			}
			file := filepath.Join(dist, filepath.FromSlash(path.Clean("/"+rel)))
			if info, err := os.Stat(file); rel == r.URL.Path || err != nil || info.IsDir() {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.WriteHeader(http.StatusNotFound)
				w.Write(notFound)
				return
			}
			http.ServeFile(w, r, file)
		}
	})
}

// TestHashRoutes runs the tutor built with -routes hash on a host that
// answers only for the files it has, under a path.
func TestHashRoutes(t *testing.T) {
	served(t, "scenarios/hash.js", []string{"-base", "/app/", "-routes", "hash"}, func(dist string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			rel := strings.TrimPrefix(r.URL.Path, "/app")
			if rel == "/" {
				rel = "/index.html"
			}
			file := filepath.Join(dist, filepath.FromSlash(path.Clean("/"+rel)))
			if info, err := os.Stat(file); rel == r.URL.Path || err != nil || info.IsDir() {
				http.NotFound(w, r)
				return
			}
			http.ServeFile(w, r, file)
		}
	})
}

// TestBoot checks the start of an application as its user sees it: the
// tutor, with its splash screen and without one, on a host that can be
// told to send the application slowly, to refuse it, to send it as the
// wrong type or to send something else in its place.
func TestBoot(t *testing.T) {
	host := func(dist string) http.HandlerFunc {
		var mu sync.Mutex
		mode, asked := "ok", 0
		return func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/__mode" {
				mu.Lock()
				defer mu.Unlock()
				if m := r.URL.Query().Get("set"); m != "" {
					mode, asked = m, 0
				}
				io.WriteString(w, strconv.Itoa(asked))
				return
			}
			rel := strings.TrimPrefix(r.URL.Path, "/app")
			if rel == "/" || path.Ext(rel) == "" {
				rel = "/index.html"
			}
			file := filepath.Join(dist, filepath.FromSlash(path.Clean("/"+rel)))
			if path.Ext(rel) != ".wasm" {
				http.ServeFile(w, r, file)
				return
			}
			mu.Lock()
			now := mode
			asked++
			mu.Unlock()
			data, err := os.ReadFile(file)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Cache-Control", "no-store")
			switch now {
			case "refuse":
				http.Error(w, "not now", http.StatusServiceUnavailable)
			case "garbage":
				w.Header().Set("Content-Type", "application/wasm")
				io.WriteString(w, "this is not an application")
			case "plain":
				w.Header().Set("Content-Type", "text/plain")
				w.Write(data)
			case "slow":
				// In twelve parts, with time to see each arrive.
				w.Header().Set("Content-Type", "application/wasm")
				w.Header().Set("Content-Length", strconv.Itoa(len(data)))
				part := len(data)/12 + 1
				for len(data) > 0 {
					n := min(part, len(data))
					w.Write(data[:n])
					data = data[n:]
					if f, ok := w.(http.Flusher); ok {
						f.Flush()
					}
					time.Sleep(120 * time.Millisecond)
				}
			default:
				w.Header().Set("Content-Type", "application/wasm")
				w.Write(data)
			}
		}
	}
	// Without a service worker, which would answer for the application
	// whatever the host does: that is TestPWA.
	served(t, "scenarios/boot.js", []string{"-base", "/app/", "-pwa", "none"}, host)
	served(t, "scenarios/bootplain.js", []string{"-base", "/app/", "-splash", "none", "-pwa", "none"}, host)
}

// TestPWA runs the tutor as an application that is installed: kept whole
// by its service worker, opened without a network, and replaced by a newer
// build without a page ever reading files of two builds.
func TestPWA(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	options := []string{"-base", "/app/", "-pwa", "auto"}
	host := func(first string) http.HandlerFunc {
		// The same tutor published again, with its page and its files changed.
		second := filepath.Join(t.TempDir(), "site")
		build := exec.Command("go", append(append([]string{"run", "./cmd/sopro", "build", "-o", second, "-revision", "two", "-splash", "none"}, options...), "./docs/site")...)
		build.Dir = root
		if out, err := build.CombinedOutput(); err != nil {
			t.Fatalf("second build: %v\n%s", err, out)
		}
		var mu sync.Mutex
		mode, asked := "one", 0
		return func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			if r.URL.Path == "/__mode" {
				defer mu.Unlock()
				if m := r.URL.Query().Get("set"); m != "" {
					mode, asked = m, 0
				}
				io.WriteString(w, strconv.Itoa(asked))
				return
			}
			now := mode
			rel := strings.TrimPrefix(r.URL.Path, "/app")
			if rel != "/sw.js" {
				asked++
			}
			mu.Unlock()
			if rel == "/" || path.Ext(rel) == "" {
				rel = "/index.html"
			}
			w.Header().Set("Cache-Control", "no-cache")
			dist := first
			switch now {
			case "offline":
				http.Error(w, "no network", http.StatusServiceUnavailable)
				return
			case "held":
				// The files of the new build take long to arrive.
				dist = second
				for rel != "/sw.js" && r.Context().Err() == nil {
					mu.Lock()
					held := mode == "held"
					mu.Unlock()
					if !held {
						break
					}
					time.Sleep(20 * time.Millisecond)
				}
			case "two":
				dist = second
			case "mixed":
				// A publication caught half way: the new worker, and the
				// page of the old build.
				if rel == "/sw.js" {
					dist = second
				}
			}
			http.ServeFile(w, r, filepath.Join(dist, filepath.FromSlash(path.Clean("/"+rel))))
		}
	}
	served(t, "scenarios/pwa.js", append([]string{"-revision", "one"}, options...), host)
}

// TestDevRemovesTheWorker puts `sopro dev` at the address where a build with
// a service worker was: see scenarios/devworker.js.
func TestDevRemovesTheWorker(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	command := filepath.Join(t.TempDir(), "sopro")
	build := exec.Command("go", "build", "-o", command, "./cmd/sopro")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	free, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := free.Addr().String()
	free.Close()
	dev := exec.Command(command, "dev", "-addr", addr, "./examples/hello")
	dev.Dir = root
	if err := dev.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		dev.Process.Kill() // a test in the background of a shell would ignore an interrupt
		dev.Wait()
	}()
	for start := time.Now(); ; time.Sleep(200 * time.Millisecond) {
		if res, err := http.Get("http://" + addr + "/"); err == nil {
			res.Body.Close()
			break
		}
		if time.Since(start) > 90*time.Second {
			t.Fatal("sopro dev did not start")
		}
	}
	served(t, "scenarios/devworker.js", []string{"-pwa", "auto", "-revision", "one"}, func(dist string) http.HandlerFunc {
		var developing atomic.Bool
		files := static.Handler(dist)
		proxy := httputil.NewSingleHostReverseProxy(&url.URL{Scheme: "http", Host: addr})
		proxy.ErrorLog = log.New(io.Discard, "", 0) // the page closes its connection
		return func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.URL.Path == "/__mode":
				developing.Store(true)
			case developing.Load():
				proxy.ServeHTTP(w, r)
			default:
				files.ServeHTTP(w, r)
			}
		}
	})
}

// served builds the tutor with the given options, serves it with what
// host returns and runs a scenario from a page of its own, outside the
// application.
func served(t *testing.T, scenarioFile string, options []string, host func(dist string) http.HandlerFunc) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	harness, _ := scripts.ReadFile("harness.js")
	scenario, err := scripts.ReadFile(scenarioFile)
	if err != nil {
		t.Fatal(err)
	}
	script := append(append(bytes.Clone(harness), '\n'), scenario...)
	dist := filepath.Join(t.TempDir(), "site")
	build := exec.Command("go", append(append([]string{"run", "./cmd/sopro", "build", "-o", dist}, options...), "./docs/site")...)
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	pages := host(dist)
	for _, browser := range list("SOPRO_BROWSERS", "chrome") {
		t.Run(browser, func(t *testing.T) {
			results := make(chan result, 1)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/":
					w.Header().Set("Content-Type", "text/html; charset=utf-8")
					io.WriteString(w, `<!doctype html><html lang="en"><title>base</title><body><script src="/__harness.js"></script></body></html>`)
				case "/__harness.js":
					w.Header().Set("Content-Type", "text/javascript")
					w.Write(script)
				case "/__result":
					body, _ := io.ReadAll(r.Body)
					var res result
					if err := json.Unmarshal(body, &res); err != nil {
						res = result{Error: "bad result payload: " + err.Error()}
					}
					select {
					case results <- res:
					default:
					}
				default:
					pages(w, r)
				}
			}))
			defer srv.Close()
			stop, err := launcher.Start(browser, srv.URL+"/")
			if err != nil {
				t.Fatal(err)
			}
			defer stop()
			select {
			case res := <-results:
				if !res.OK {
					t.Fatalf("browser reported failure: %s", res.Error)
				}
			case <-time.After(120 * time.Second):
				t.Fatalf("no result from %s within 120 s", browser)
			}
		})
	}
}

func runInBrowser(t *testing.T, dist string, script []byte, browser, example string) result {
	t.Helper()
	index, err := os.ReadFile(filepath.Join(dist, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	index = bytes.Replace(index, []byte("</body>"), []byte(`<script src="/__harness.js"></script></body>`), 1)

	results := make(chan result, 1)
	var started atomic.Bool
	files := static.Handler(dist)
	var backend http.Handler = api.New() // the example API, with fresh data for every run
	switch example {
	case "reference":
		backend = api.NewSecured()
	case "platform":
		backend = platformAPI()
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			backend.ServeHTTP(w, r)
			return
		}
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(index)
		case "/__harness.js":
			w.Header().Set("Content-Type", "text/javascript")
			w.Write(script)
		case "/__start":
			if started.CompareAndSwap(false, true) {
				io.WriteString(w, "run")
			} else {
				t.Logf("%s loaded the page again; that load does not run the scenario", browser)
				io.WriteString(w, "skip")
			}
		case "/__result":
			body, _ := io.ReadAll(r.Body)
			var res result
			if err := json.Unmarshal(body, &res); err != nil {
				res = result{Error: "bad result payload: " + err.Error()}
			}
			select {
			case results <- res:
			default: // keep the first report
			}
		default:
			files.ServeHTTP(w, r)
		}
	}))
	defer srv.Close()

	stop, err := launcher.Start(browser, srv.URL+"/")
	if err != nil {
		t.Fatal(err)
	}
	defer stop()

	select {
	case res := <-results:
		return res
	case <-time.After(120 * time.Second):
		t.Fatalf("no result from %s within 120 s", browser)
		return result{}
	}
}
