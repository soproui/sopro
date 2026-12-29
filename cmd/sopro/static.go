package main

import (
	"fmt"
	iofs "io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// staticTypes are the kinds of file an application may ship next to the
// build: images, fonts, documents the browser shows or downloads and data
// the application reads, none of which runs. Scripts, pages, stylesheets
// and binaries are not among them, so that the output still holds no code
// Sopro did not generate.
var staticTypes = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".avif": true,
	".svg": true, ".ico": true, ".woff2": true, ".ttf": true, ".otf": true, ".txt": true, ".pdf": true, ".webmanifest": true, ".json": true,
}

// faviconNames are looked for, in this order, at the top of the static
// directory and then in its directory icons; the first one found becomes the
// page's icon.
var faviconNames = []string{
	"favicon.svg", "favicon.png", "favicon.ico",
	"icons/favicon.svg", "icons/favicon.png", "icons/favicon.ico",
}

// packageDir returns the directory of a main package.
func packageDir(pkg string) (string, error) {
	list := exec.Command("go", "list", "-f", "{{.Dir}}", pkg)
	list.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	out, err := list.Output()
	if err != nil {
		return "", fmt.Errorf("go list %s: %w", pkg, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// copyStatic copies the directory "static" of the application's package, when
// there is one, to out/static, and returns the URL of the favicon found in
// it, relative to index.html, or "". The copy replaces what a previous build
// left there. Names are kept: a static file is addressed by the application
// as dom.Href("/static/name").
func copyStatic(pkgDir, out string) (icon string, err error) {
	dst := filepath.Join(out, "static")
	if err := os.RemoveAll(dst); err != nil {
		return "", err
	}
	src := filepath.Join(pkgDir, "static")
	if info, err := os.Stat(src); err != nil || !info.IsDir() {
		return "", nil
	}
	err = filepath.WalkDir(src, func(p string, d iofs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		if strings.HasPrefix(d.Name(), ".") {
			return nil // editor and system files
		}
		if !staticTypes[strings.ToLower(filepath.Ext(p))] {
			return fmt.Errorf("static/%s: files of this type are not shipped (images, fonts, .txt, .pdf, .json and .webmanifest are)", filepath.ToSlash(rel))
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), data, 0o644)
	})
	if err != nil {
		return "", err
	}
	for _, name := range faviconNames {
		if _, err := os.Stat(filepath.Join(dst, name)); err == nil {
			return "static/" + name, nil
		}
	}
	return "", nil
}
