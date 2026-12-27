package main

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"image"
	_ "image/png" // the icons of an installed application are PNG
	iofs "io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// pwaFile is the file beside the main package of an application that asks
// to be installable and to work without a network, and says how it is
// presented when installed.
const pwaFile = "pwa.json"

// The files a build writes for it, at the root of the output: the scope of
// a service worker is the directory it is served from.
const (
	manifestFile = "manifest.webmanifest"
	workerFile   = "sw.js"
)

//go:embed sw.js
var workerJS string

// pwaConfig is the content of pwa.json.
type pwaConfig struct {
	// Name is the name of the installed application, and ShortName the one
	// under its icon.
	Name        string `json:"name"`
	ShortName   string `json:"short_name"`
	Description string `json:"description"`
	// ThemeColor colors the bars of the system around the application, and
	// BackgroundColor the screen the system shows while it opens.
	ThemeColor      string `json:"theme_color"`
	BackgroundColor string `json:"background_color"`
	// Display is how the application is shown: "standalone" by default.
	Display string `json:"display"`
	// Icons are PNG files of the application, under static/. One of 192
	// pixels and one of 512 are what the browsers ask for.
	Icons []pwaIcon `json:"icons"`
	// Skip lists files that are left out of what works without a network,
	// as patterns of paths under the output, such as "static/videos/*".
	Skip []string `json:"skip"`
}

type pwaIcon struct {
	Src string `json:"src"`
	// Purpose is "any" by default; "maskable" is for an icon drawn with
	// room around it, which the system may cut to its shape.
	Purpose string `json:"purpose"`
}

// readPWA returns what pwa.json beside the main package says, or nil when
// the application has none.
func readPWA(pkgDir string) (*pwaConfig, error) {
	data, err := os.ReadFile(filepath.Join(pkgDir, pwaFile))
	if errors.Is(err, iofs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	cfg := &pwaConfig{Display: "standalone"}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(cfg); err != nil {
		return nil, fmt.Errorf("%s: %w", pwaFile, err)
	}
	if cfg.Name == "" {
		return nil, fmt.Errorf("%s: name is required", pwaFile)
	}
	if cfg.ShortName == "" {
		cfg.ShortName = cfg.Name
	}
	if !slices.Contains([]string{"standalone", "fullscreen", "minimal-ui", "browser"}, cfg.Display) {
		return nil, fmt.Errorf("%s: display takes standalone, fullscreen, minimal-ui or browser, not %q", pwaFile, cfg.Display)
	}
	for _, c := range []struct{ field, value string }{{"theme_color", cfg.ThemeColor}, {"background_color", cfg.BackgroundColor}} {
		if c.value != "" && !isHexColor(c.value) {
			return nil, fmt.Errorf("%s: %s takes a color such as #0f766e, not %q", pwaFile, c.field, c.value)
		}
	}
	for _, pattern := range cfg.Skip {
		if _, err := filepath.Match(pattern, ""); err != nil {
			return nil, fmt.Errorf("%s: skip %q: %w", pwaFile, pattern, err)
		}
	}
	return cfg, nil
}

func isHexColor(s string) bool {
	if len(s) != 4 && len(s) != 7 || s[0] != '#' {
		return false
	}
	_, err := strconv.ParseUint(s[1:], 16, 32)
	return err == nil
}

// head returns what the page of an installable application carries: where
// its manifest is, the color of the bars around it and the icon iOS uses.
func (cfg *pwaConfig) head(out, prefix string) (string, error) {
	var b strings.Builder
	b.WriteString(`<link rel="manifest" href="` + html.EscapeString(prefix+manifestFile) + `">` + "\n")
	if cfg.ThemeColor != "" {
		b.WriteString(`<meta name="theme-color" content="` + html.EscapeString(cfg.ThemeColor) + `">` + "\n")
	}
	// iOS takes the icon of the home screen from the page: the largest one
	// that is not maskable.
	best, size := "", 0
	for _, icon := range cfg.Icons {
		w, err := iconSize(out, icon.Src)
		if err != nil {
			return "", err
		}
		if icon.Purpose != "maskable" && w > size {
			best, size = icon.Src, w
		}
	}
	if best != "" {
		b.WriteString(`<link rel="apple-touch-icon" href="` + html.EscapeString(prefix+best) + `">` + "\n")
	}
	return b.String(), nil
}

// iconSize returns the side of an icon of the application, which must be a
// square PNG among the files the build wrote.
func iconSize(out, src string) (int, error) {
	if src == "" || strings.Contains(src, "..") || strings.HasPrefix(src, "/") {
		return 0, fmt.Errorf("%s: icon %q: give the path of a file under static/", pwaFile, src)
	}
	f, err := os.Open(filepath.Join(out, filepath.FromSlash(src)))
	if err != nil {
		return 0, fmt.Errorf("%s: icon %q is not a file of the application: put it under static/", pwaFile, src)
	}
	defer f.Close()
	c, format, err := image.DecodeConfig(f)
	if err != nil || format != "png" {
		return 0, fmt.Errorf("%s: icon %q is not a PNG image", pwaFile, src)
	}
	if c.Width != c.Height {
		return 0, fmt.Errorf("%s: icon %q is %d by %d: an icon is square", pwaFile, src, c.Width, c.Height)
	}
	return c.Width, nil
}

// writeManifest writes the manifest of the application into out.
func (cfg *pwaConfig) writeManifest(out, prefix, lang string) error {
	type icon struct {
		Src     string `json:"src"`
		Sizes   string `json:"sizes"`
		Type    string `json:"type"`
		Purpose string `json:"purpose"`
	}
	manifest := struct {
		ID              string `json:"id"`
		Name            string `json:"name"`
		ShortName       string `json:"short_name"`
		Description     string `json:"description,omitempty"`
		Lang            string `json:"lang,omitempty"`
		StartURL        string `json:"start_url"`
		Scope           string `json:"scope"`
		Display         string `json:"display"`
		ThemeColor      string `json:"theme_color,omitempty"`
		BackgroundColor string `json:"background_color,omitempty"`
		Icons           []icon `json:"icons"`
	}{
		ID: prefix, Name: cfg.Name, ShortName: cfg.ShortName, Description: cfg.Description, Lang: lang,
		StartURL: prefix, Scope: prefix, Display: cfg.Display,
		ThemeColor: cfg.ThemeColor, BackgroundColor: cfg.BackgroundColor, Icons: []icon{},
	}
	sizes := map[int]bool{}
	for _, i := range cfg.Icons {
		side, err := iconSize(out, i.Src)
		if err != nil {
			return err
		}
		purpose := i.Purpose
		switch purpose {
		case "":
			purpose = "any"
			sizes[side] = true
		case "any":
			sizes[side] = true
		case "maskable":
		default:
			return fmt.Errorf("%s: icon %q: purpose takes any or maskable, not %q", pwaFile, i.Src, i.Purpose)
		}
		px := strconv.Itoa(side)
		manifest.Icons = append(manifest.Icons, icon{prefix + i.Src, px + "x" + px, "image/png", purpose})
	}
	if !sizes[192] || !sizes[512] {
		fmt.Fprintf(os.Stderr, "sopro: warning: %s: browsers ask for an icon of 192 pixels and one of 512 before they offer to install\n", pwaFile)
	}
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(out, manifestFile), append(data, '\n'), 0o644)
}

// files lists what the build wrote into out, each file with the hash of its
// content: every file but the worker itself, the copies made for servers
// (compressed, or under another name) and what was asked out.
func (cfg *pwaConfig) files(out string, leaveOut ...string) ([][2]string, error) {
	var files [][2]string
	err := filepath.WalkDir(out, func(path string, d iofs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(out, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == workerFile || slices.Contains(leaveOut, rel) || strings.HasSuffix(rel, ".gz") || strings.HasSuffix(rel, ".br") || strings.HasPrefix(filepath.Base(rel), ".") {
			return nil
		}
		for _, pattern := range cfg.Skip {
			if ok, _ := filepath.Match(pattern, rel); ok {
				return nil
			}
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(content)
		files = append(files, [2]string{rel, hex.EncodeToString(sum[:])})
		return nil
	})
	if err != nil {
		return nil, err
	}
	slices.SortFunc(files, func(a, b [2]string) int { return strings.Compare(a[0], b[0]) })
	return files, nil
}

// build identifies a build by every file of it and by its page, given as
// it is before it carries this: it is how a page tells the worker which
// build it belongs to. leaveOut names the page and its copies.
func (cfg *pwaConfig) build(out, page string, leaveOut ...string) (string, error) {
	files, err := cfg.files(out, leaveOut...)
	if err != nil {
		return "", err
	}
	list, _ := json.Marshal(files)
	sum := sha256.Sum256(append(list, page...))
	return hex.EncodeToString(sum[:8]), nil
}

// writeWorker writes the service worker of the application into out, after
// everything else of the build is there: it lists every file with the hash
// of its content, and its version is the hash of that list, so that two
// builds of the same files are the same version. build is what the page
// carries, and leaveOut names the copies of the page.
func (cfg *pwaConfig) writeWorker(out, prefix, build string, leaveOut ...string) error {
	files, err := cfg.files(out, leaveOut...)
	if err != nil {
		return err
	}
	list, err := json.Marshal(files)
	if err != nil {
		return err
	}
	version := sha256.Sum256(append([]byte(prefix+"\n"+workerJS+"\n"), list...))
	worker := renderWorker(prefix, hex.EncodeToString(version[:8]), build, string(list))
	return os.WriteFile(filepath.Join(out, workerFile), []byte(worker), 0o644)
}

// renderWorker is the service worker of one build: the script Sopro ships,
// with what is the build's own.
func renderWorker(prefix, version, build, files string) string {
	return strings.NewReplacer(
		`"{{base}}"`, strconv.Quote(prefix),
		"{{version}}", version,
		"{{build}}", build,
		"{{files}}", files,
	).Replace(workerJS)
}

var workerParts = regexp.MustCompile(`(?m)^const BASE = (".*");\n(?:.*\n)*?const VERSION = "([0-9a-f]*)";\n(?:.*\n)*?const BUILD = "([0-9a-f]*)";\n(?:.*\n)*?const FILES = (\[.*\]);$`)

// auditWorker checks that a service worker found in dir is the one Sopro
// writes, with nothing added, and that the files it lists are the ones
// that are there. It returns the problems it found.
func auditWorker(dir string, worker []byte) []string {
	m := workerParts.FindSubmatch(worker)
	if m == nil {
		return []string{workerFile + ": not the service worker Sopro writes"}
	}
	prefix, err := strconv.Unquote(string(m[1]))
	if err != nil || renderWorker(prefix, string(m[2]), string(m[3]), string(m[4])) != string(worker) {
		return []string{workerFile + ": differs from the service worker Sopro writes"}
	}
	var files [][2]string
	if err := json.Unmarshal(m[4], &files); err != nil {
		return []string{workerFile + ": its list of files cannot be read"}
	}
	var problems []string
	for _, f := range files {
		content, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(f[0])))
		sum := sha256.Sum256(content)
		switch {
		case strings.Contains(f[0], "..") || strings.HasPrefix(f[0], "/") || strings.Contains(f[0], ":"):
			problems = append(problems, fmt.Sprintf("%s: lists %q, which is not a file of the build", workerFile, f[0]))
		case err != nil:
			problems = append(problems, fmt.Sprintf("%s: lists %s, which is not there", workerFile, f[0]))
		case hex.EncodeToString(sum[:]) != f[1]:
			problems = append(problems, fmt.Sprintf("%s: %s is not the file the worker was written for", workerFile, f[0]))
		}
	}
	return problems
}
