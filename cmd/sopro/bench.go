package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/soproui/sopro/internal/browser"
	"github.com/soproui/sopro/internal/static"
)

//go:embed benchcommon.js
var benchCommon []byte

//go:embed benchdriver.js
var benchEngine []byte

//go:embed benchwidgets.js
var benchWidgets []byte

// benchSuites maps a suite to the application it drives and its driver.
var benchSuites = map[string]struct {
	pkg    string
	driver []byte
	cycle  string // what one repetition of the growth check does
}{
	"engine":  {"./benchmarks/app", benchEngine, "create/clear/mount/unmount"},
	"widgets": {"./benchmarks/widgets", benchWidgets, "form/grid/form/empty"},
}

type benchRun struct {
	OK        bool                 `json:"ok"`
	Error     string               `json:"error,omitempty"`
	UserAgent string               `json:"userAgent"`
	Samples   map[string][]float64 `json:"samples"`
	Growth    map[string]float64   `json:"growth"`
	AtRest    map[string]float64   `json:"atRest"`
	Counts    map[string]benchLive `json:"counts,omitempty"`
}

// benchLive is what a screen keeps alive while it is shown.
type benchLive struct {
	Nodes     float64 `json:"nodes"`
	Callbacks float64 `json:"callbacks"`
	HeapKB    float64 `json:"heapKB"`
}

type benchStat struct {
	Median float64 `json:"median_ms"`
	P95    float64 `json:"p95_ms"`
	Min    float64 `json:"min_ms"`
	Max    float64 `json:"max_ms"`
	N      int     `json:"samples"`
}

type benchResult struct {
	Suite     string               `json:"suite"`
	Compiler  string               `json:"compiler"`
	Browser   string               `json:"browser"`
	UserAgent string               `json:"userAgent"`
	Loads     int                  `json:"page_loads"`
	Scenarios map[string]benchStat `json:"scenarios"`
	Growth    map[string]float64   `json:"growth_last_load"`
	AtRest    map[string]float64   `json:"at_rest_last_load"`
	Counts    map[string]benchLive `json:"alive_while_shown,omitempty"`
}

// cmdBench builds the benchmark application with each compiler, runs its
// scenarios in a real browser and reports the median and the 95th
// percentile of every scenario.
func cmdBench(args []string) error {
	fl := flag.NewFlagSet("bench", flag.ExitOnError)
	compilers := fl.String("compilers", "tinygo,go", "comma-separated compilers to compare")
	name := fl.String("browser", "chrome", "chrome (headless) or safari")
	runs := fl.Int("runs", 5, "page loads per compiler; each runs every scenario 10 times")
	out := fl.String("o", "", "also write the results to this JSON file")
	suiteName := fl.String("suite", "engine", "engine (a keyed list on the bare engine) or widgets (forms and grids of the ui package)")
	fl.Parse(args)
	suite, ok := benchSuites[*suiteName]
	if !ok {
		return fmt.Errorf("unknown suite %q (want engine or widgets)", *suiteName)
	}
	pkg := suite.pkg
	if fl.NArg() > 0 {
		pkg = fl.Arg(0)
	}
	if strings.HasPrefix(pkg, ".") {
		if _, err := os.Stat(pkg); err != nil {
			return fmt.Errorf("%s not found: run inside a Sopro checkout or pass the benchmark package", pkg)
		}
	}

	var results []benchResult
	for _, compiler := range strings.Split(*compilers, ",") {
		dist, err := os.MkdirTemp("", "sopro-bench-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dist)
		if err := cmdBuild([]string{"-quiet", "-pwa", "none", "-compiler", compiler, "-o", dist, pkg}); err != nil {
			return err
		}
		res := benchResult{Suite: *suiteName, Compiler: compiler, Browser: *name, Loads: *runs, Scenarios: map[string]benchStat{}}
		samples := map[string][]float64{}
		for i := range *runs {
			fmt.Fprintf(os.Stderr, "\r%s: page load %d of %d", compiler, i+1, *runs)
			run, err := benchOnce(dist, *name, suite.driver)
			if err != nil {
				fmt.Fprintln(os.Stderr)
				return err
			}
			for k, v := range run.Samples {
				samples[k] = append(samples[k], v...)
			}
			res.UserAgent, res.Growth, res.AtRest, res.Counts = run.UserAgent, run.Growth, run.AtRest, run.Counts
		}
		fmt.Fprintln(os.Stderr)
		for k, v := range samples {
			res.Scenarios[k] = summarize(v)
		}
		results = append(results, res)
	}

	printBench(results, suite.cycle)
	if *out != "" {
		data, err := json.MarshalIndent(results, "", "  ")
		if err != nil {
			return err
		}
		return os.WriteFile(*out, append(data, '\n'), 0o644)
	}
	return nil
}

func benchOnce(dist, name string, driver []byte) (benchRun, error) {
	index, err := os.ReadFile(filepath.Join(dist, "index.html"))
	if err != nil {
		return benchRun{}, err
	}
	// A classic script in the head runs before the deferred application.
	index = bytes.Replace(index, []byte("<script defer"), []byte(`<script src="/__driver.js"></script>`+"\n<script defer"), 1)
	got := make(chan benchRun, 1)
	files := static.Handler(dist)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(index)
		case "/__driver.js":
			w.Header().Set("Content-Type", "text/javascript")
			w.Write(benchCommon)
			w.Write(driver)
		case "/__result":
			body, _ := io.ReadAll(r.Body)
			var run benchRun
			if err := json.Unmarshal(body, &run); err != nil {
				run = benchRun{Error: "bad result payload: " + err.Error()}
			}
			select {
			case got <- run:
			default:
			}
		default:
			files.ServeHTTP(w, r)
		}
	}))
	defer srv.Close()
	stop, err := browser.Start(name, srv.URL+"/")
	if err != nil {
		return benchRun{}, err
	}
	defer stop()
	select {
	case run := <-got:
		if !run.OK {
			return run, errors.New("benchmark failed in the browser: " + run.Error)
		}
		return run, nil
	case <-time.After(120 * time.Second):
		return benchRun{}, fmt.Errorf("no result from %s within 120 s", name)
	}
}

func summarize(v []float64) benchStat {
	s := slices.Clone(v)
	sort.Float64s(s)
	at := func(p float64) float64 { // nearest-rank percentile
		i := int(p*float64(len(s))+0.999999) - 1
		return s[min(max(i, 0), len(s)-1)]
	}
	median := s[len(s)/2]
	if len(s)%2 == 0 {
		median = (s[len(s)/2-1] + s[len(s)/2]) / 2
	}
	return benchStat{Median: median, P95: at(0.95), Min: s[0], Max: s[len(s)-1], N: len(s)}
}

func printBench(results []benchResult, cycle string) {
	if len(results) == 0 {
		return
	}
	var names []string
	for k := range results[0].Scenarios {
		names = append(names, k)
	}
	sort.Strings(names)
	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprint(tw, "scenario (ms)\t")
	for _, r := range results {
		fmt.Fprintf(tw, "%s median\t%s p95\t", r.Compiler, r.Compiler)
	}
	fmt.Fprintln(tw)
	for _, n := range names {
		fmt.Fprintf(tw, "%s\t", n)
		for _, r := range results {
			fmt.Fprintf(tw, "%.3f\t%.3f\t", r.Scenarios[n].Median, r.Scenarios[n].P95)
		}
		fmt.Fprintln(tw)
	}
	tw.Flush()
	for _, r := range results {
		g := r.Growth
		if len(r.Counts) > 0 {
			var views []string
			for v := range r.Counts {
				views = append(views, v)
			}
			sort.Strings(views)
			fmt.Printf("\n%s, alive while shown:\n", r.Compiler)
			for _, v := range views {
				c := r.Counts[v]
				fmt.Printf("  %-10s %6.0f elements  %6.0f callbacks  %6.0f KB of heap\n", v, c.Nodes, c.Callbacks, c.HeapKB)
			}
		}
		fmt.Printf("\n%s after 50 more %s cycles: callbacks %v -> %v, runtime memory %.0f -> %.0f KB, heap in use %.0f -> %.0f KB\n",
			r.Compiler, cycle, g["callbacksBefore"], g["callbacksAfter"], g["sysBefore"]/1024, g["sysAfter"]/1024, g["heapBefore"]/1024, g["heapAfter"]/1024)
		fmt.Printf("%s at rest for 1 s: %v timers, %v animation frames requested\n", r.Compiler, r.AtRest["timers"], r.AtRest["frames"])
	}
	fmt.Printf("\n%s\n", results[0].UserAgent)
}
