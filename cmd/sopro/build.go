package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"html"
	iofs "io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/soproui/sopro/bridge"
	"github.com/soproui/sopro/internal/cssbundle"
	"github.com/soproui/sopro/internal/toolchain"
	adminstyles "github.com/soproui/sopro/ui/admin/styles"
	"github.com/soproui/sopro/ui/styles"
)

// packageStyles maps a Sopro package to its stylesheet. A build considers
// only the stylesheets of the packages the application imports and, within
// each, ships the sections of the widgets the binary really uses; see
// package cssbundle.
var packageStyles = []struct {
	importPath string
	css        []byte
}{
	{"github.com/soproui/sopro/ui", styles.UI},
	{"github.com/soproui/sopro/ui/admin", adminstyles.Admin},
}

const indexTemplate = `<!doctype html>
<html lang="{{lang}}"{{base}}>
<head>
<meta charset="utf-8">
{{policy}}<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{title}}</title>
{{revision}}{{icon}}<link rel="preload" href="{{wasm}}" as="fetch" type="application/wasm" crossorigin>
{{splashlink}}{{styles}}<script defer src="{{runtime}}"></script>
<script defer src="{{bridge}}" data-wasm="{{wasm}}" data-wasm-size="{{size}}"{{worker}}></script>
</head>
<body>
<div id="app"></div>
{{splash}}</body>
</html>
`

func cmdBuild(args []string) error {
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	compiler := fs.String("compiler", "tinygo", "compiler: tinygo or go")
	out := fs.String("o", "dist", "output directory")
	title := fs.String("title", "Sopro", "document title")
	lang := fs.String("lang", "en", "document language (the html lang attribute)")
	extra := fs.String("flags", "", "extra flags passed to the compiler")
	base := fs.String("base", "/", "URL path the application is served from, such as /docs/")
	fallback := fs.String("fallback", "", "also write index.html under this name, such as 404.html, for hosts that\nserve that file for unknown paths (GitHub Pages)")
	precompress := fs.Bool("precompress", false, "also write .gz (and .br when the brotli tool is installed) next to each file")
	revision := fs.String("revision", "", "text that identifies this build, such as a commit; the page carries it in\n<meta name=\"sopro-revision\"> for the application to show")
	routes := fs.String("routes", "path", "where the address of a page is kept: \"path\", which needs a host that\nanswers every path with index.html, or \"hash\", after a #, which works on any host")
	connect := fs.String("connect", "", "other origins the application may call, separated by spaces, such as\nhttps://api.example.com; the page's policy allows only its own otherwise")
	policy := fs.String("policy", "", "Content Security Policy written in the page instead of Sopro's; \"none\"\nwrites no policy, for a host that sends its own in a header")
	splashMode := fs.String("splash", "auto", "the screen shown while the application loads: \"auto\" writes the one\ndescribed by splash.json beside the main package, when there is one;\n\"none\" writes none")
	pwaMode := fs.String("pwa", "auto", "an application that can be installed and works without a network:\n\"auto\" writes the manifest and the service worker described by pwa.json\nbeside the main package, when there is one; \"none\" writes neither")
	quiet := fs.Bool("quiet", false, "do not print the summary line")
	fs.Parse(args)
	pkg := "."
	if fs.NArg() > 0 {
		pkg = fs.Arg(0)
	}

	assets := filepath.Join(*out, "assets")
	// Only remove what this command generates; never the whole output dir.
	if err := os.RemoveAll(assets); err != nil {
		return err
	}
	if err := os.MkdirAll(assets, 0o755); err != nil {
		return err
	}
	for _, stale := range []string{"index.html.gz", "index.html.br", manifestFile, workerFile, manifestFile + ".gz", manifestFile + ".br", workerFile + ".gz", workerFile + ".br"} {
		os.Remove(filepath.Join(*out, stale))
	}
	tmp := filepath.Join(assets, "app.wasm")

	var cmd *exec.Cmd
	var runtimeJS string
	switch *compiler {
	case "tinygo":
		bin, err := toolchain.FindTinyGo(".")
		if err != nil {
			return err
		}
		if v, _ := toolchain.Output(bin, "version"); !strings.Contains(v, "version "+toolchain.TinyGoVersion+" ") {
			fmt.Fprintf(os.Stderr, "sopro: warning: expected TinyGo %s, found %q\n", toolchain.TinyGoVersion, v)
		}
		root, err := toolchain.Output(bin, "env", "TINYGOROOT")
		if err != nil {
			return fmt.Errorf("tinygo env TINYGOROOT: %w", err)
		}
		runtimeJS = filepath.Join(root, "targets", "wasm_exec.js")
		// TinyGo runs every event callback on a goroutine whose stack has a
		// fixed size, 64 KB by default for this target. Mounting a page is
		// recursive, one level per nested component, and a real screen
		// overflows that (docs/adr/0006, docs/adr/0008). -flags can still
		// override it.
		a := []string{"build", "-target", "wasm", "-opt", "z", "-no-debug", "-stack-size=" + tinygoStackSize}
		a = append(a, strings.Fields(*extra)...)
		cmd = exec.Command(bin, append(a, "-o", tmp, pkg)...)
		if opt := toolchain.FindWasmOpt("."); opt != "" {
			cmd.Env = append(os.Environ(), "WASMOPT="+opt)
		}
	case "go":
		root, err := toolchain.Output("go", "env", "GOROOT")
		if err != nil {
			return fmt.Errorf("go env GOROOT: %w", err)
		}
		runtimeJS = filepath.Join(root, "lib", "wasm", "wasm_exec.js")
		a := []string{"build", "-trimpath", "-ldflags", "-s -w"}
		a = append(a, strings.Fields(*extra)...)
		cmd = exec.Command("go", append(a, "-o", tmp, pkg)...)
		cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	default:
		return fmt.Errorf("unknown compiler %q (want tinygo or go)", *compiler)
	}
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s build failed: %w", *compiler, err)
	}

	wasm, err := os.ReadFile(tmp)
	if err != nil {
		return err
	}
	if err := os.Remove(tmp); err != nil {
		return err
	}
	runtime, err := os.ReadFile(runtimeJS)
	if err != nil {
		return fmt.Errorf("compiler JS support file: %w", err)
	}

	// Asset URLs are absolute so that they also resolve on a deep link such
	// as /customers/3, where a relative "assets/..." would not.
	prefix := "/" + strings.Trim(*base, "/")
	if prefix != "/" {
		prefix += "/"
	}
	// The application learns where it is served from when that is not the
	// root: the router leaves the base out of its paths.
	baseAttr := ""
	if prefix != "/" {
		baseAttr = ` data-sopro-base="` + html.EscapeString(prefix) + `"`
	}
	switch *routes {
	case "path":
	case "hash":
		baseAttr += ` data-sopro-routes="hash"`
	default:
		return fmt.Errorf("-routes takes path or hash, not %q", *routes)
	}
	wasmURL, err := writeHashed(*out, "app", ".wasm", wasm)
	if err != nil {
		return err
	}
	runtimeURL, err := writeHashed(*out, "runtime", ".js", runtime)
	if err != nil {
		return err
	}
	pkgDir, err := packageDir(pkg)
	if err != nil {
		return err
	}
	if !*quiet {
		warnVersion(pkgDir)
	}
	var pwa *pwaConfig
	switch *pwaMode {
	case "auto":
		if pwa, err = readPWA(pkgDir); err != nil {
			return err
		}
	case "none":
	default:
		return fmt.Errorf("-pwa takes auto or none, not %q", *pwaMode)
	}
	// The part of the bridge that registers the service worker is for the
	// applications that have one.
	var parts []string
	workerAttr := ""
	if pwa != nil {
		parts = append(parts, "soproWorker")
		workerAttr = ` data-sw="` + html.EscapeString(prefix+workerFile) + `"`
	}
	bridgeURL, err := writeHashed(*out, "bridge", ".js", bridge.For(wasm, parts...))
	if err != nil {
		return err
	}
	css, err := selectStyles(pkg, wasm)
	if err != nil {
		return err
	}
	stylesTag := ""
	if len(css) > 0 {
		stylesURL, err := writeHashed(*out, "styles", ".css", css)
		if err != nil {
			return err
		}
		stylesTag = `<link rel="stylesheet" href="` + html.EscapeString(prefix+stylesURL) + `">` + "\n"
	}
	iconURL, err := copyStatic(pkgDir, *out)
	if err != nil {
		return err
	}
	iconTag := ""
	if iconURL != "" {
		iconTag = `<link rel="icon" href="` + html.EscapeString(prefix+iconURL) + `">` + "\n"
	}
	splashLink, splashMarkup := "", ""
	switch *splashMode {
	case "auto":
		if splashLink, splashMarkup, err = writeSplash(pkgDir, *out, prefix); err != nil {
			return err
		}
	case "none":
	default:
		return fmt.Errorf("-splash takes auto or none, not %q", *splashMode)
	}
	// The page is written last: it says which build it is of, which is
	// every other file.
	pwaHead, pwaBuild := "", ""
	pageFiles := []string{"index.html"}
	if *fallback != "" {
		pageFiles = append(pageFiles, *fallback)
	}
	if pwa != nil {
		if pwaHead, err = pwa.head(*out, prefix); err != nil {
			return err
		}
		if err := pwa.writeManifest(*out, prefix, *lang); err != nil {
			return err
		}
		workerAttr += ` data-build="{{build}}"`
	}
	revisionTag := ""
	if *revision != "" {
		revisionTag = `<meta name="sopro-revision" content="` + html.EscapeString(*revision) + `">` + "\n"
	}
	policyTag, err := policyMeta(*policy, *connect)
	if err != nil {
		return err
	}
	index := strings.NewReplacer(
		"{{policy}}", policyTag,
		"{{revision}}", revisionTag,
		"{{title}}", html.EscapeString(*title),
		"{{icon}}", iconTag+pwaHead,
		"{{lang}}", html.EscapeString(*lang),
		"{{base}}", baseAttr,
		"{{styles}}", stylesTag,
		"{{splashlink}}", splashLink,
		"{{splash}}", splashMarkup,
		"{{size}}", strconv.Itoa(len(wasm)),
		"{{worker}}", workerAttr,
		"{{wasm}}", html.EscapeString(prefix+wasmURL),
		"{{runtime}}", html.EscapeString(prefix+runtimeURL),
		"{{bridge}}", html.EscapeString(prefix+bridgeURL),
	).Replace(indexTemplate)
	if pwa != nil {
		// The page says which build it is of, and the build is every file
		// and the page itself, as it is before it says so: two pages that
		// differ only in a title or in a policy are two builds.
		if pwaBuild, err = pwa.build(*out, index, pageFiles...); err != nil {
			return err
		}
		index = strings.Replace(index, "{{build}}", pwaBuild, 1)
	}
	if err := os.WriteFile(filepath.Join(*out, "index.html"), []byte(index), 0o644); err != nil {
		return err
	}
	if *fallback != "" {
		if filepath.Base(*fallback) != *fallback || filepath.Ext(*fallback) != ".html" {
			return fmt.Errorf("-fallback takes the name of an .html file, such as 404.html")
		}
		if err := os.WriteFile(filepath.Join(*out, *fallback), []byte(index), 0o644); err != nil {
			return err
		}
	}
	if pwa != nil {
		// The page under another name is a copy for the host, not a file
		// of the application.
		if err := pwa.writeWorker(*out, prefix, pwaBuild, pageFiles[1:]...); err != nil {
			return err
		}
	}
	if *precompress {
		if err := precompressDir(*out); err != nil {
			return err
		}
	}
	if !*quiet {
		fmt.Printf("built %s with %s into %s\n", pkg, *compiler, *out)
	}
	return nil
}

// precompressDir writes a .gz, and a .br when the brotli tool is installed,
// next to every file under dir. `sopro serve` and most static servers send
// them to browsers that accept the encoding.
func precompressDir(dir string) error {
	brotli, _ := exec.LookPath("brotli")
	if brotli == "" {
		fmt.Fprintln(os.Stderr, "sopro: brotli tool not found; writing .gz only")
	}
	return filepath.WalkDir(dir, func(p string, d iofs.DirEntry, err error) error {
		if err == nil && p != dir && strings.HasPrefix(d.Name(), ".") {
			// Not of the build: a .gitkeep, a .git, what an editor leaves.
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if err != nil || d.IsDir() || strings.HasSuffix(p, ".gz") || strings.HasSuffix(p, ".br") {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		var buf bytes.Buffer
		zw, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
		zw.Write(data)
		zw.Close()
		if err := os.WriteFile(p+".gz", buf.Bytes(), 0o644); err != nil {
			return err
		}
		if brotli != "" {
			out, err := exec.Command(brotli, "-q", "11", "-c", p).Output()
			if err != nil {
				return fmt.Errorf("brotli %s: %w", p, err)
			}
			if err := os.WriteFile(p+".br", out, 0o644); err != nil {
				return err
			}
		}
		return nil
	})
}

// selectStyles returns the CSS shipped with pkg: the sections its binary
// uses from the stylesheets of the Sopro packages it imports, followed by
// the .css files of the application itself.
// tinygoStackSize is the goroutine stack size of TinyGo builds.
const tinygoStackSize = "320kb"

func selectStyles(pkg string, wasm []byte) ([]byte, error) {
	cmd := exec.Command("go", "list", "-deps", pkg)
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list -deps %s: %w", pkg, err)
	}
	deps := strings.Fields(string(out))
	var css strings.Builder
	for _, ps := range packageStyles {
		if slices.Contains(deps, ps.importPath) {
			kept, _ := cssbundle.Select(string(ps.css), wasm)
			css.WriteString(kept)
		}
	}
	// The application's own stylesheets: every .css file next to its main
	// package, in name order, after Sopro's so that they can override it.
	list := exec.Command("go", "list", "-f", "{{.Dir}}", pkg)
	list.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	dirOut, err := list.Output()
	if err != nil {
		return nil, fmt.Errorf("go list %s: %w", pkg, err)
	}
	dir := strings.TrimSpace(string(dirOut))
	own, _ := filepath.Glob(filepath.Join(dir, "*.css"))
	slices.Sort(own)
	for _, file := range own {
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		css.Write(data)
		css.WriteByte('\n')
	}
	return []byte(cssbundle.Compact(css.String())), nil
}

// writeHashed writes data as assets/<name>.<hash><ext> under out and returns
// the URL relative to index.html.
func writeHashed(out, name, ext string, data []byte) (string, error) {
	sum := sha256.Sum256(data)
	rel := "assets/" + name + "." + hex.EncodeToString(sum[:4]) + ext
	return rel, os.WriteFile(filepath.Join(out, filepath.FromSlash(rel)), data, 0o644)
}
