package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteSplash(t *testing.T) {
	pkg, out := t.TempDir(), t.TempDir()
	os.MkdirAll(filepath.Join(out, "assets"), 0o755)
	os.MkdirAll(filepath.Join(out, "static"), 0o755)
	os.WriteFile(filepath.Join(out, "static", "logo.svg"), []byte("<svg/>"), 0o644)
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(pkg, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// No file: no splash, and nothing written.
	link, markup, err := writeSplash(pkg, out, "/")
	if err != nil || link != "" || markup != "" {
		t.Fatalf("without splash.json: %q %q %v", link, markup, err)
	}
	if files, _ := filepath.Glob(filepath.Join(out, "assets", "*")); len(files) != 0 {
		t.Fatalf("files written for no splash: %v", files)
	}

	write("splash.json", `{"variant": "circular", "title": "Acme", "logo": "static/logo.svg", "styles": "extra.css"}`)
	write("extra.css", ".sopro-splash-title{letter-spacing:1px}")
	link, markup, err = writeSplash(pkg, out, "/app/")
	if err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(out, "assets", "splash.*.css"))
	if len(files) != 1 || !strings.Contains(link, `href="/app/assets/`+filepath.Base(files[0])+`"`) {
		t.Fatalf("link %q for %v", link, files)
	}
	css, _ := os.ReadFile(files[0])
	if !strings.Contains(string(css), "conic-gradient") || !strings.HasSuffix(string(css), "letter-spacing:1px}") {
		t.Errorf("the styles of the variant, then those of the application: %s", css)
	}
	if !strings.Contains(markup, `sopro-splash--circular`) || !strings.Contains(markup, `src="/app/static/logo.svg"`) || !strings.Contains(markup, ">Acme<") {
		t.Errorf("markup: %s", markup)
	}

	// What is wrong is said in the words of who wrote the file.
	for content, want := range map[string]string{
		`{"variant": "round"}`:              "variant",
		`{"colour": "#fff"}`:                "colour",
		`{"logo": "static/missing.svg"}`:    "static/missing.svg",
		`{"template": "../other.html"}`:     "beside",
		`{"template": "missing.html"}`:      "missing.html",
		`{"accent": "red;}body{color:red"}`: "color",
		`{`:                                 "splash.json",
	} {
		write("splash.json", content)
		if _, _, err := writeSplash(pkg, out, "/"); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want an error about %q", content, err, want)
		}
	}
}
