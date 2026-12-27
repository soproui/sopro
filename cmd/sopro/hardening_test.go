package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Two builds of the same files whose pages differ, in a title or in a
// policy, are two builds: a page of one must not be taken for the other.
func TestBuildOfAPWAIsItsPageToo(t *testing.T) {
	cfg := &pwaConfig{Name: "App"}
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "assets"), 0o755)
	os.WriteFile(filepath.Join(dir, "assets", "app.1234.wasm"), []byte("wasm"), 0o644)
	one, _ := cfg.build(dir, `<meta name="sopro-revision" content="v1">`, "index.html")
	two, _ := cfg.build(dir, `<meta name="sopro-revision" content="v2">`, "index.html")
	again, _ := cfg.build(dir, `<meta name="sopro-revision" content="v1">`, "index.html")
	if one == two || one != again {
		t.Fatalf("builds %q, %q and %q: the page is not part of what a build is", one, two, again)
	}
}
