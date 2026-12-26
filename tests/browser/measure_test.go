//go:build browser

package browser

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	launcher "github.com/soproui/sopro/internal/browser"
)

// TestMeasure is not a test: it measures, and fails only when it cannot.
// It runs when SOPRO_MEASURE is set, to "start" (the time each application
// takes to start, over SOPRO_LOADS loads with and without what the browser
// keeps), to "heap" (what the tutor holds on to as its pages are opened) or
// to both, separated by a comma. With SOPRO_RESULTS_DIR set, what was
// measured is written there as JSON.
//
//	SOPRO_MEASURE=start,heap SOPRO_BROWSERS=chrome,safari \
//	  go test -tags browser ./tests/browser -run TestMeasure -v
func TestMeasure(t *testing.T) {
	what := list("SOPRO_MEASURE", "")
	if len(what) == 0 || what[0] == "" {
		t.Skip("set SOPRO_MEASURE to start, heap or both")
	}
	loads := 20
	if n, err := strconv.Atoi(os.Getenv("SOPRO_LOADS")); err == nil && n > 0 {
		loads = n
	}
	for _, kind := range what {
		switch kind {
		case "start":
			for _, name := range list("SOPRO_EXAMPLES", "counter,hello,layout,admin,crud,reference,site") {
				about := map[string]any{"loads": loads, "pwa": false}
				if name == "counter" {
					about["first"] = "count"
				}
				measure(t, "start-"+name, packages[name], "scenarios/start.js", []string{"-pwa", "none"},
					about, 60*time.Second+time.Duration(loads)*4*time.Second)
			}
			measure(t, "start-site-installed", packages["site"], "scenarios/start.js", nil,
				map[string]any{"loads": loads, "pwa": true}, 120*time.Second+time.Duration(loads)*6*time.Second)
		case "heap":
			// Safari allows 100 changes of address in 30 s, so the pages are
			// opened no faster than that.
			measure(t, "heap-site", packages["site"], "scenarios/heap.js", []string{"-pwa", "none", "-flags", "-tags=diag"},
				map[string]any{"cycles": 5, "pause": 320}, 10*time.Minute)
		default:
			t.Fatalf("unknown measure %q", kind)
		}
	}
}

// measure builds an application under /app/, serves it the way the scenario
// asks (cold: nothing may be kept; warm: files are kept for an hour;
// offline: nothing is answered) and logs what the scenario measured.
func measure(t *testing.T, name, pkg, scenarioFile string, options []string, about map[string]any, limit time.Duration) {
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
	dist := filepath.Join(t.TempDir(), name)
	build := exec.Command("go", append(append([]string{"run", "./cmd/sopro", "build", "-o", dist, "-base", "/app/"}, options...), pkg)...)
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build %s: %v\n%s", name, err, out)
	}
	about["base"] = "/app/"
	about["limit"] = int(limit.Seconds()) - 20
	described, _ := json.Marshal(about)
	for _, browser := range list("SOPRO_BROWSERS", "chrome") {
		t.Run(name+"-"+browser, func(t *testing.T) {
			var mu sync.Mutex
			mode := "warm"
			results := make(chan result, 1)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/":
					w.Header().Set("Content-Type", "text/html; charset=utf-8")
					io.WriteString(w, `<!doctype html><html lang="en"><title>measure</title><body><script src="/__harness.js"></script></body></html>`)
				case "/__harness.js":
					w.Header().Set("Content-Type", "text/javascript")
					w.Write(script)
				case "/__start":
					io.WriteString(w, "run")
				case "/__about":
					w.Header().Set("Content-Type", "application/json")
					w.Write(described)
				case "/__mode":
					mu.Lock()
					mode = r.URL.Query().Get("set")
					mu.Unlock()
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
					mu.Lock()
					now := mode
					mu.Unlock()
					rel := strings.TrimPrefix(r.URL.Path, "/app")
					if rel == "" || rel == "/" || path.Ext(rel) == "" {
						rel = "/index.html"
					}
					switch {
					case now == "offline":
						http.Error(w, "no network", http.StatusServiceUnavailable)
						return
					case now == "cold":
						w.Header().Set("Cache-Control", "no-store")
					case rel == "/index.html" || rel == "/sw.js":
						w.Header().Set("Cache-Control", "no-cache")
					default:
						w.Header().Set("Cache-Control", "max-age=3600")
					}
					http.ServeFile(w, r, filepath.Join(dist, filepath.FromSlash(path.Clean("/"+rel))))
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
				data, _ := json.Marshal(res.Metrics)
				t.Logf("%s", data)
				if dir := os.Getenv("SOPRO_RESULTS_DIR"); dir != "" {
					data, _ := json.MarshalIndent(res, "", "  ")
					if err := os.WriteFile(filepath.Join(dir, name+"-"+browser+".json"), append(data, '\n'), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			case <-time.After(limit):
				t.Fatalf("no result from %s within %s", browser, limit)
			}
		})
	}
}
