package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCopyStatic(t *testing.T) {
	pkg, out := t.TempDir(), t.TempDir()
	if icon, err := copyStatic(pkg, out); err != nil || icon != "" {
		t.Fatalf("no static directory: icon = %q, err = %v", icon, err)
	}

	write(t, filepath.Join(pkg, "static", "favicon.png"), "png")
	write(t, filepath.Join(pkg, "static", "favicon.ico"), "ico")
	write(t, filepath.Join(pkg, "static", "img", "logo.svg"), "<svg/>")
	write(t, filepath.Join(pkg, "static", "data", "cities.json"), "[]")
	write(t, filepath.Join(pkg, "static", ".DS_Store"), "x")
	write(t, filepath.Join(out, "static", "stale.png"), "old")

	icon, err := copyStatic(pkg, out)
	if err != nil {
		t.Fatal(err)
	}
	if icon != "static/favicon.png" {
		t.Fatalf("icon = %q, want the .png, which comes before the .ico", icon)
	}
	for name, want := range map[string]bool{"favicon.png": true, "img/logo.svg": true, "data/cities.json": true, ".DS_Store": false, "stale.png": false} {
		_, err := os.Stat(filepath.Join(out, "static", filepath.FromSlash(name)))
		if (err == nil) != want {
			t.Errorf("static/%s present = %v, want %v", name, err == nil, want)
		}
	}

	write(t, filepath.Join(pkg, "static", "lib.js"), "alert(1)")
	if _, err := copyStatic(pkg, out); err == nil || !strings.Contains(err.Error(), "static/lib.js") {
		t.Fatalf("a script in static must stop the build, got %v", err)
	}
}

func TestSVGWithCodeIsNotStatic(t *testing.T) {
	for doc, active := range map[string]bool{
		`<svg xmlns="http://www.w3.org/2000/svg"><path d="M0 0"/></svg>`: false,
		`<svg><script>alert(1)</script></svg>`:                           true,
		`<svg onload="alert(1)"></svg>`:                                  true,
		`<svg><a href="javascript:alert(1)"/></svg>`:                     true,
		`<svg><foreignObject/></svg>`:                                    true,
	} {
		if got := svgActive.MatchString(doc); got != active {
			t.Errorf("svgActive(%s) = %v, want %v", doc, got, active)
		}
	}
}
