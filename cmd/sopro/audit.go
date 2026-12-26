package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"html"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/soproui/sopro/bridge"
	"github.com/soproui/sopro/internal/toolchain"
)

var (
	assetName  = regexp.MustCompile(`^assets/(app\.[0-9a-f]{8}\.wasm|runtime\.[0-9a-f]{8}\.js|bridge\.[0-9a-f]{8}\.js|(styles|splash)\.[0-9a-f]{8}\.css)$`)
	scriptTag  = regexp.MustCompile(`(?is)<script\b([^>]*)>(.*?)</script>`)
	srcAttr    = regexp.MustCompile(`(?i)\bsrc="([^"]*)"`)
	externalRe = regexp.MustCompile(`(?i)(src|href)="(https?:)?//`)
	inlineJS   = regexp.MustCompile(`(?i)\son[a-z]+\s*=|javascript:`)
	svgActive  = regexp.MustCompile(`(?i)<script|<foreignObject|\son[a-z]+\s*=|javascript:`)
	policyRe   = regexp.MustCompile(`<meta http-equiv="Content-Security-Policy" content="([^"]*)">`)
	cssRemote  = regexp.MustCompile(`(?i)@import|url\(\s*["']?(https?:)?//`)
)

// frameworkMarks are strings that JavaScript frameworks and libraries leave
// in their builds. The check is a backstop: the main guarantee is that the
// only two scripts are byte-identical to known files.
var frameworkMarks = []string{
	"react.production", "__REACT_DEVTOOLS", "react-dom", "__vue__", "__VUE__", "ng-version",
	"__svelte", "jQuery", "htmx", "Alpine", "inertia", "preact", "lit-html", "__NEXT_DATA__",
	"webpackChunk", "__webpack_require__", "Blazor", "emscripten",
}

// manifestRemote finds a value of a manifest that is an address of another
// origin: an icon, a start address or a scope that leaves the application.
var manifestRemote = regexp.MustCompile(`"\s*:\s*"(?i:https?:)?//`)

// cmdAudit checks that a build output contains only what Sopro generates:
// one HTML file, the application binary, the compiler's support script, the
// Sopro bootstrap script and one stylesheet, plus the application's static
// files (images, fonts and documents, which run nothing), with nothing
// loaded from elsewhere and no JavaScript framework or library.
func cmdAudit(args []string) error {
	fl := flag.NewFlagSet("audit", flag.ExitOnError)
	fl.Parse(args)
	dir := "dist"
	if fl.NArg() > 0 {
		dir = fl.Arg(0)
	}

	var problems, notes []string
	fail := func(format string, a ...any) { problems = append(problems, fmt.Sprintf(format, a...)) }

	// The compiler support scripts this machine can vouch for.
	known := map[string][]byte{}
	if bin, err := toolchain.FindTinyGo("."); err == nil {
		if root, err := toolchain.Output(bin, "env", "TINYGOROOT"); err == nil {
			if data, err := os.ReadFile(filepath.Join(root, "targets", "wasm_exec.js")); err == nil {
				known["TinyGo wasm_exec.js"] = data
			}
		}
	}
	if root, err := toolchain.Output("go", "env", "GOROOT"); err == nil {
		if data, err := os.ReadFile(filepath.Join(root, "lib", "wasm", "wasm_exec.js")); err == nil {
			known["Go wasm_exec.js"] = data
		}
	}

	counts := map[string]int{}
	var wasmData, bridgeData, workerData []byte
	var scripts []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		original := strings.TrimSuffix(strings.TrimSuffix(rel, ".br"), ".gz")
		if original != rel { // a precompressed copy: it must sit next to its source
			if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(original))); err != nil {
				fail("%s: compressed copy without its original", rel)
			}
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		switch {
		case rel == "index.html":
			counts["html"]++
			auditHTML(string(data), fail, &scripts)
			if !policyRe.Match(data) {
				notes = append(notes, "index.html carries no Content Security Policy: the host has to send one")
			}
		case !strings.Contains(rel, "/") && strings.HasSuffix(rel, ".html"):
			// `sopro build -fallback` writes index.html again under another
			// name; anything else is not ours.
			if index, err := os.ReadFile(filepath.Join(dir, "index.html")); err != nil || !bytes.Equal(data, index) {
				fail("%s: not a copy of index.html", rel)
			}
		case strings.HasPrefix(rel, "static/"):
			// The application's own images, fonts and documents.
			ext := strings.ToLower(filepath.Ext(rel))
			switch {
			case !staticTypes[ext]:
				fail("%s: not a type of file an application may ship", rel)
			case ext == ".svg" && (svgActive.Match(data) || externalRe.Match(data)):
				fail("%s: an image with a script, an event handler or a reference to another origin", rel)
			default:
				counts["static"]++
			}
		case rel == manifestFile:
			// What a browser reads to install the application: data, which
			// must not send anyone elsewhere.
			counts["manifest"]++
			if !json.Valid(data) || manifestRemote.Match(data) {
				fail("%s: not the manifest Sopro writes, or it names another origin", rel)
			}
		case rel == workerFile:
			counts["worker"]++
			workerData = data
		case !assetName.MatchString(rel):
			fail("%s: not a file Sopro generates", rel)
		case strings.HasSuffix(rel, ".wasm"):
			counts["wasm"]++
			wasmData = data
			if !bytes.HasPrefix(data, []byte("\x00asm")) {
				fail("%s: not a WebAssembly binary", rel)
			}
		case strings.HasPrefix(rel, "assets/bridge."):
			counts["bridge"]++
			bridgeData = data
		case strings.HasPrefix(rel, "assets/runtime."):
			counts["runtime"]++
			match := ""
			for name, want := range known {
				if bytes.Equal(data, want) {
					match = name
				}
			}
			switch {
			case match != "":
				notes = append(notes, rel+" is the "+match+" of this machine's toolchain")
			case len(known) == 0:
				notes = append(notes, rel+" could not be compared: no compiler found")
			default:
				fail("%s: differs from the compiler support scripts of this machine's toolchains", rel)
			}
			for _, mark := range frameworkMarks {
				if bytes.Contains(data, []byte(mark)) {
					fail("%s: contains %q", rel, mark)
				}
			}
		case strings.HasSuffix(rel, ".css"):
			// The styles of the application, and those of its splash screen
			// when it has one.
			if strings.HasPrefix(rel, "assets/splash.") {
				counts["splash"]++
			} else {
				counts["css"]++
			}
			if cssRemote.Match(data) {
				fail("%s: loads something from another origin or uses @import", rel)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	// The bootstrap script is the one Sopro writes for this binary: nothing
	// added, and none of the parts the binary uses left out.
	// An application with a service worker has the part that registers it,
	// and the worker is Sopro's, for the files that are there.
	var parts []string
	if workerData != nil {
		parts = append(parts, "soproWorker")
		for _, problem := range auditWorker(dir, workerData) {
			fail("%s", problem)
		}
		if counts["manifest"] != 1 {
			fail("a service worker without the manifest of its application")
		}
	}
	if bridgeData != nil && wasmData != nil && !bytes.Equal(bridgeData, bridge.For(wasmData, parts...)) {
		fail("the bootstrap script differs from the one Sopro writes for this application")
	}
	for _, kind := range []string{"html", "wasm", "bridge", "runtime"} {
		if counts[kind] != 1 {
			fail("expected exactly one %s file, found %d", kind, counts[kind])
		}
	}
	if counts["css"] > 1 || counts["splash"] > 1 {
		fail("expected at most one stylesheet and one of a splash screen, found %d and %d", counts["css"], counts["splash"])
	}
	if len(scripts) != 2 {
		fail("index.html loads %d scripts, expected the runtime and the bridge", len(scripts))
	}

	for _, n := range notes {
		fmt.Println("note:", n)
	}
	if len(problems) > 0 {
		for _, p := range problems {
			fmt.Println("FAIL:", p)
		}
		return fmt.Errorf("audit of %s failed with %d problem(s)", dir, len(problems))
	}
	if counts["static"] > 0 {
		fmt.Printf("note: %d static file(s) of the application (images, fonts, documents, data)\n", counts["static"])
	}
	fmt.Printf("ok: %s holds only Sopro's output: no JavaScript framework or library, nothing loaded from another origin\n", dir)
	return nil
}

func auditHTML(doc string, fail func(string, ...any), scripts *[]string) {
	if externalRe.MatchString(doc) {
		fail("index.html: references another origin")
	}
	if inlineJS.MatchString(doc) {
		fail("index.html: has an inline event handler or a javascript: URL")
	}
	// A policy that allows inline code or eval protects nothing.
	if m := policyRe.FindStringSubmatch(doc); m != nil {
		policy := html.UnescapeString(m[1])
		if strings.Contains(policy, "'unsafe-inline'") || strings.Contains(policy, "'unsafe-eval'") {
			fail("index.html: its Content Security Policy allows inline code or eval")
		}
	}
	for _, m := range scriptTag.FindAllStringSubmatch(doc, -1) {
		src := srcAttr.FindStringSubmatch(m[1])
		if src == nil || strings.TrimSpace(m[2]) != "" {
			fail("index.html: has an inline script")
			continue
		}
		name := src[1][strings.LastIndex(src[1], "/")+1:]
		if !strings.HasPrefix(name, "runtime.") && !strings.HasPrefix(name, "bridge.") {
			fail("index.html: loads an unexpected script %s", src[1])
		}
		*scripts = append(*scripts, src[1])
	}
}
