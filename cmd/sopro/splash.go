package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	iofs "io/fs"
	"os"
	"path/filepath"

	"github.com/soproui/sopro/splash"
)

// splashFile is the file beside the main package of an application that
// asks for a splash screen and says how it looks.
const splashFile = "splash.json"

// writeSplash writes the splash screen of the application in pkgDir, when
// it asks for one: its stylesheet goes among the assets, and what is
// returned goes into the page, a link for the head and the markup for the
// body. Both are empty for an application with no splash.json.
func writeSplash(pkgDir, out, prefix string) (link, markup string, err error) {
	data, err := os.ReadFile(filepath.Join(pkgDir, splashFile))
	if errors.Is(err, iofs.ErrNotExist) {
		return "", "", nil
	}
	if err != nil {
		return "", "", err
	}
	var cfg splash.Config
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return "", "", fmt.Errorf("%s: %w", splashFile, err)
	}
	if problem := cfg.Check(); problem != "" {
		return "", "", fmt.Errorf("%s: %s", splashFile, problem)
	}
	// A file the screen names is one of the application: beside splash.json
	// for a template and its styles, under static for an image.
	beside := func(field, name string) ([]byte, error) {
		if name == "" {
			return nil, nil
		}
		if filepath.Base(name) != name {
			return nil, fmt.Errorf("%s: %s takes the name of a file beside it, not %q", splashFile, field, name)
		}
		content, err := os.ReadFile(filepath.Join(pkgDir, name))
		if err != nil {
			return nil, fmt.Errorf("%s: %s: %w", splashFile, field, err)
		}
		return content, nil
	}
	template, err := beside("template", cfg.Template)
	if err != nil {
		return "", "", err
	}
	styles, err := beside("styles", cfg.Styles)
	if err != nil {
		return "", "", err
	}
	for _, logo := range []string{cfg.Logo, cfg.Dark.Logo} {
		if logo == "" {
			continue
		}
		if _, err := os.Stat(filepath.Join(out, filepath.FromSlash(logo))); err != nil {
			return "", "", fmt.Errorf("%s: logo %q is not a file of the application: put it under static/", splashFile, logo)
		}
	}
	url, err := writeHashed(out, "splash", ".css", append([]byte(cfg.CSS()), styles...))
	if err != nil {
		return "", "", err
	}
	link = `<link rel="stylesheet" href="` + html.EscapeString(prefix+url) + `">` + "\n"
	return link, cfg.HTML(prefix, string(template)) + "\n", nil
}
