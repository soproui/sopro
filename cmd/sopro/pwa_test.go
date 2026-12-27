package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/soproui/sopro/bridge"
)

func TestWritePWA(t *testing.T) {
	pkg, out := t.TempDir(), t.TempDir()
	put := func(dir, name string, content []byte) {
		t.Helper()
		path := filepath.Join(dir, filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(path), 0o755)
		if err := os.WriteFile(path, content, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	icon := func(w, h int) []byte {
		var b bytes.Buffer
		png.Encode(&b, image.NewNRGBA(image.Rect(0, 0, w, h)))
		return b.Bytes()
	}
	put(out, "index.html", []byte("<!doctype html>"))
	put(out, "404.html", []byte("<!doctype html>"))
	put(out, "assets/app.abc.wasm", []byte("\x00asm"))
	put(out, "assets/app.abc.wasm.gz", []byte("gz"))
	put(out, "static/icon-192.png", icon(192, 192))
	put(out, "static/icon-512.png", icon(512, 512))
	put(out, "static/mask.png", icon(512, 512))
	put(out, "static/wide.png", icon(20, 10))
	put(out, "static/big/film.json", []byte("{}"))
	put(out, "sw.js", []byte("the worker of another build"))

	// No file: not an installable application.
	if cfg, err := readPWA(pkg); cfg != nil || err != nil {
		t.Fatalf("without pwa.json: %v %v", cfg, err)
	}

	put(pkg, "pwa.json", []byte(`{"name": "Acme Orders", "short_name": "Orders", "theme_color": "#123456",
		"icons": [{"src": "static/icon-192.png"}, {"src": "static/icon-512.png"}, {"src": "static/mask.png", "purpose": "maskable"}],
		"skip": ["static/big/*"]}`))
	cfg, err := readPWA(pkg)
	if err != nil {
		t.Fatal(err)
	}
	head, err := cfg.head(out, "/app/")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`<link rel="manifest" href="/app/manifest.webmanifest">`, `<meta name="theme-color" content="#123456">`, `<link rel="apple-touch-icon" href="/app/static/icon-512.png">`} {
		if !strings.Contains(head, want) {
			t.Errorf("the page lacks %s:\n%s", want, head)
		}
	}
	if err := cfg.writeManifest(out, "/app/", "pt-BR"); err != nil {
		t.Fatal(err)
	}
	build, err := cfg.build(out, "", "index.html", "404.html")
	if err != nil || len(build) != 16 {
		t.Fatalf("build %q: %v", build, err)
	}
	if err := cfg.writeWorker(out, "/app/", build, "404.html"); err != nil {
		t.Fatal(err)
	}

	// The manifest stays inside the path the application is served from.
	var manifest struct {
		ID, Name, Lang, Scope, Display string
		ShortName                      string `json:"short_name"`
		StartURL                       string `json:"start_url"`
		Icons                          []struct{ Src, Sizes, Type, Purpose string }
	}
	data, _ := os.ReadFile(filepath.Join(out, manifestFile))
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.ID != "/app/" || manifest.StartURL != "/app/" || manifest.Scope != "/app/" || manifest.Display != "standalone" ||
		manifest.Name != "Acme Orders" || manifest.ShortName != "Orders" || manifest.Lang != "pt-BR" {
		t.Errorf("manifest: %+v", manifest)
	}
	if len(manifest.Icons) != 3 || manifest.Icons[0].Src != "/app/static/icon-192.png" || manifest.Icons[0].Sizes != "192x192" ||
		manifest.Icons[0].Purpose != "any" || manifest.Icons[2].Purpose != "maskable" || manifest.Icons[1].Type != "image/png" {
		t.Errorf("icons: %+v", manifest.Icons)
	}

	// The worker lists what the build wrote, each file with its hash.
	worker, _ := os.ReadFile(filepath.Join(out, workerFile))
	if !bytes.Contains(worker, []byte(`const BASE = "/app/";`)) || !bytes.Contains(worker, []byte(`const BUILD = "`+build+`";`)) || bytes.Contains(worker, []byte("{{")) {
		t.Fatalf("the worker was not filled in:\n%.300s", worker)
	}
	list := regexp.MustCompile(`const FILES = (\[.*\]);`).FindSubmatch(worker)
	if list == nil {
		t.Fatal("no list of files in the worker")
	}
	var files [][2]string
	if err := json.Unmarshal(list[1], &files); err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range files {
		names = append(names, f[0])
	}
	if got := strings.Join(names, " "); got != "assets/app.abc.wasm index.html manifest.webmanifest static/icon-192.png static/icon-512.png static/mask.png static/wide.png" {
		t.Errorf("files kept for use without a network: %s", got)
	}
	sum := sha256.Sum256([]byte("\x00asm"))
	if files[0][1] != hex.EncodeToString(sum[:]) {
		t.Errorf("the hash of a file is that of its content: %s", files[0][1])
	}

	// The audit takes the worker for Sopro's, and tells when it is not, or
	// when a file is not the one it was written for.
	if problems := auditWorker(out, worker); len(problems) != 0 {
		t.Errorf("the audit of the worker the build wrote: %v", problems)
	}
	if problems := auditWorker(out, append(bytes.Clone(worker), "\nfetch('https://elsewhere.example/')"...)); len(problems) != 1 || !strings.Contains(problems[0], "differs") {
		t.Errorf("a worker with something added: %v", problems)
	}
	put(out, "static/wide.png", icon(30, 15))
	if problems := auditWorker(out, worker); len(problems) != 1 || !strings.Contains(problems[0], "static/wide.png is not the file") {
		t.Errorf("a file changed after the build: %v", problems)
	}
	put(out, "static/wide.png", icon(20, 10))

	// The same files are the same version; a file that changes is another.
	version := func() string {
		t.Helper()
		data, _ := os.ReadFile(filepath.Join(out, workerFile))
		m := regexp.MustCompile(`const VERSION = "([0-9a-f]{16})";`).FindSubmatch(data)
		if m == nil {
			t.Fatalf("no version in the worker")
		}
		return string(m[1])
	}
	first := version()
	if err := cfg.writeWorker(out, "/app/", build, "404.html"); err != nil || version() != first {
		t.Errorf("building the same files again changed the version: %s, %s (%v)", first, version(), err)
	}
	put(out, "index.html", []byte("<!doctype html><title>new</title>"))
	if err := cfg.writeWorker(out, "/app/", build, "404.html"); err != nil || version() == first {
		t.Errorf("a file changed and the version did not (%v)", err)
	}
	second := version()
	// The page is not part of what tells one build from another: it is
	// what carries that.
	if again, _ := cfg.build(out, "", "index.html", "404.html"); again != build {
		t.Errorf("the page changed and the build it names did too: %s, %s", build, again)
	}
	put(out, "assets/app.abc.wasm", []byte("\x00asm2"))
	if other, _ := cfg.build(out, "", "index.html", "404.html"); other == build {
		t.Error("another application file is another build")
	}
	if err := cfg.writeWorker(out, "/other/", build, "404.html"); err != nil || version() == second {
		t.Errorf("another path is another application (%v)", err)
	}

	// What is wrong is said in the words of who wrote the file.
	for content, want := range map[string]string{
		`{}`:                                   "name is required",
		`{"name": "A", "colour": "#fff"}`:      "colour",
		`{"name": "A", "display": "big"}`:      "display",
		`{"name": "A", "theme_color": "teal"}`: "theme_color",
		`{"name": "A", "skip": ["[" ]}`:        "skip",
		`{`:                                    "pwa.json",
	} {
		put(pkg, "pwa.json", []byte(content))
		if _, err := readPWA(pkg); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error %v, want one about %q", content, err, want)
		}
	}
	for src, want := range map[string]string{
		"static/missing.png": "not a file of the application",
		"static/wide.png":    "square",
		"index.html":         "not a PNG",
		"../secret.png":      "under static/",
	} {
		bad := &pwaConfig{Name: "A", Display: "standalone", Icons: []pwaIcon{{Src: src}}}
		if err := bad.writeManifest(out, "/", "en"); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("icon %s: error %v, want one about %q", src, err, want)
		}
	}
}

// The part of the bridge that registers the worker is only in the
// applications that have one.
func TestBridgeRegistersTheWorkerWhenAsked(t *testing.T) {
	plain := bridge.For([]byte("\x00asm"))
	with := bridge.For([]byte("\x00asm"), "soproWorker")
	if bytes.Contains(plain, []byte("serviceWorker")) {
		t.Error("an application without pwa.json carries the registration")
	}
	if !bytes.Contains(with, []byte(".register(script.dataset.sw")) || bytes.Contains(with, []byte("soproPWA")) {
		t.Error("the registration alone, for an application that does not ask about its versions")
	}
	if !bytes.Contains(bridge.For([]byte("soproPWA")), []byte("globalThis.soproPWA =")) {
		t.Error("the application that asks gets the answers")
	}
}
