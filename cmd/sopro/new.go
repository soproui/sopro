package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/soproui/sopro/internal/toolchain"
)

const newMain = `//go:build js && wasm

// Command {{name}} is a Sopro application.
package main

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

// App is the root component. State is held in signals; only the text that
// shows the count is updated when it changes.
func App() ui.Component {
	count := reactive.NewSignal(0)
	return ui.VBox(
		ui.Heading("{{name}}").Level(1),
		ui.Text("Edit main.go and save: the page reloads."),
		ui.HBox(
			ui.Button("Increment").Variant(ui.Primary).OnClick(func() {
				count.Set(count.Get() + 1)
			}),
			ui.TextValue(count),
		).Gap(12).Align(ui.AlignCenter),
	).Gap(16).Padding(24)
}

func main() {
	root, ok := dom.Query("#app")
	if !ok {
		panic("#app not found")
	}
	core.Mount(root, App())
	select {} // keep the program alive to receive events
}
`

const newReadme = `# {{name}}

A [Sopro UI](https://github.com/soproui/sopro) application: Go compiled to
WebAssembly, with no JavaScript framework.

` + "```sh" + `
sopro dev      # build, serve at http://127.0.0.1:8080 and reload on save
sopro build    # production build into dist/
sopro size     # what the browser downloads
sopro audit    # check that dist/ holds nothing unexpected
` + "```" + `
`

var moduleName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._~/-]*$`)

func cmdNew(args []string) error {
	fs := flag.NewFlagSet("new", flag.ExitOnError)
	module := fs.String("module", "", "Go module path (default: the directory name)")
	local := fs.String("sopro", "", "path to a local Sopro checkout to build against")
	fs.Parse(args)
	if fs.NArg() != 1 {
		return errors.New("usage: sopro new [-module path] [-sopro dir] <directory>")
	}
	dir := fs.Arg(0)
	name := filepath.Base(filepath.Clean(dir))
	if *module == "" {
		*module = name
	}
	if !moduleName.MatchString(*module) {
		return fmt.Errorf("%q is not a valid module path; use -module", *module)
	}
	if entries, err := os.ReadDir(dir); err == nil && len(entries) > 0 {
		return fmt.Errorf("%s exists and is not empty", dir)
	}

	// The application is built against a checkout (the one given, or the one
	// this command is run from) or, when this binary was installed from a
	// release, against that release.
	if *local == "" {
		*local = toolchain.ModuleDir(".")
	}
	require := ""
	switch release := releaseVersion(); {
	case *local != "":
		abs, err := filepath.Abs(*local)
		if err != nil {
			return err
		}
		if _, err := os.Stat(filepath.Join(abs, "go.mod")); err != nil {
			return fmt.Errorf("%s is not a Sopro checkout: %w", abs, err)
		}
		require = "require github.com/soproui/sopro v0.0.0\n\n" +
			"replace github.com/soproui/sopro => " + filepath.ToSlash(abs) + "\n"
	case release != "":
		require = "require github.com/soproui/sopro " + release + "\n"
	default:
		return errors.New("this sopro was not installed from a release: run it inside a Sopro checkout or pass -sopro <dir>")
	}
	goVersion, err := toolchain.Output("go", "env", "GOVERSION")
	if err != nil {
		return fmt.Errorf("go env GOVERSION: %w", err)
	}
	goVersion = strings.TrimPrefix(goVersion, "go")
	if parts := strings.SplitN(goVersion, ".", 3); len(parts) >= 2 {
		goVersion = parts[0] + "." + parts[1]
	}

	files := map[string]string{
		"main.go":   strings.ReplaceAll(newMain, "{{name}}", name),
		"README.md": strings.ReplaceAll(newReadme, "{{name}}", name),
		"go.mod": "module " + *module + "\n\ngo " + goVersion + "\n\n" +
			require,
		".gitignore": "dist/\n.sopro/\n",
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			return err
		}
	}
	// Resolve the dependency now, so that the first build needs nothing else.
	tidy := exec.Command("go", "mod", "tidy")
	tidy.Dir = dir
	if out, err := tidy.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "sopro: go mod tidy failed; run it in %s before building\n%s", dir, out)
	}
	fmt.Printf("created %s\n\n  cd %s\n  sopro dev\n", dir, dir)
	return nil
}
