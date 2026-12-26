//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func home() ui.Component {
	count := reactive.NewSignal(0)
	return page("Sopro UI",
		"A declarative UI framework for Go, compiled to WebAssembly with TinyGo. No JavaScript framework, no Node.js toolchain.",
		ui.Alert(ui.Warning, ui.Text("Sopro is a research project. Nothing here is stable yet, and it has not been tested with screen readers or on real mobile devices.")),
		section("What it looks like",
			prose("An interface is a tree of components described in Go. State lives in signals, and a change to a signal updates only the DOM nodes that read it. This counter is running on this page:"),
			example(
				ui.HBox(
					ui.Button("Increment").Variant(ui.Primary).OnClick(func() { count.Set(count.Get() + 1) }),
					ui.TextValue(count),
				).Gap(12).Align(ui.AlignCenter),
				`
func Counter() ui.Component {
    count := reactive.NewSignal(0)
    return ui.HBox(
        ui.Button("Increment").Variant(ui.Primary).OnClick(func() {
            count.Set(count.Get() + 1)
        }),
        ui.TextValue(count),
    ).Gap(12).Align(ui.AlignCenter)
}`),
		),
		section("What it is for",
			prose("Administrative applications: dashboards, registries, back offices. The catalog grows toward that use: layout, a token-based theme, an admin shell, routing, forms, tables and requests to a JSON API."),
			list(
				"The only JavaScript shipped is the compiler's support file and a 40-line loader. `sopro audit` checks it.",
				"A CRUD application with routes, a validated form and a paginated table transfers about 120 KB with Brotli.",
				"The look is CSS custom properties. Colors, corners, density and fonts change at runtime without recompiling.",
				"Components are tested with plain `go test`, on an in-memory DOM.",
			),
		),
		section("This site",
			prose("These pages are a Sopro application. Every example is the real component, mounted next to the code that creates it, and the component pages let you change its properties and watch both follow. The source is in `docs/site`."),
		),
		tableOfContents(),
	)
}

func gettingStarted() ui.Component {
	return page("Getting started",
		"From an empty directory to a page that reloads when you save.",
		section("Requirements",
			list(
				"Go 1.27.",
				"TinyGo 0.45.0, on `PATH` or with its path in `SOPRO_TINYGO`. Inside a checkout of the repository, `scripts/install-toolchain.sh` installs it and Binaryen 133 into `.tools/`, verified by checksum, without touching the system.",
				"A browser. Node.js is not needed.",
			),
		),
		section("Create an application",
			prose("Install the command line and let it create the application:"),
			code(`
go install github.com/soproui/sopro/cmd/sopro@v0.3.0

sopro new hello
cd hello
sopro dev`),
			prose("To build against a checkout of the repository instead of a release, pass it to `sopro new -sopro <dir>`."),
			prose("`sopro dev` builds the application, serves it at `http://127.0.0.1:8080` and rebuilds and reloads the page whenever a source file changes."),
		),
		section("The generated program",
			code(`
func App() ui.Component {
    count := reactive.NewSignal(0)
    return ui.VBox(
        ui.Heading("hello").Level(1),
        ui.HBox(
            ui.Button("Increment").Variant(ui.Primary).OnClick(func() {
                count.Set(count.Get() + 1)
            }),
            ui.TextValue(count),
        ).Gap(12).Align(ui.AlignCenter),
    ).Gap(16).Padding(24)
}

func main() {
    root, _ := dom.Query("#app")
    core.Mount(root, App())
    select {} // keep the program alive to receive events
}`),
			prose("`main` mounts one component and then waits: a WebAssembly program that returns can no longer receive events."),
		),
		section("Ship it",
			code(`
sopro build -precompress   # dist/ with hashed assets, plus .br and .gz copies
sopro size -budget-kb 100  # fails when the download exceeds the budget
sopro audit                # fails when dist/ holds anything unexpected`),
			prose("`dist/` is static. Any server can host it, with one rule for applications that use the router: a path that is not a file answers with `index.html`."),
		),
		section("Under a path, and on GitHub Pages",
			code(`
sopro build -base /docs/ -fallback 404.html
sopro serve -base /docs/   # try it locally at http://127.0.0.1:8080/docs/`),
			list(
				"`-base` is where the application will live. Its routes do not change: `/customers` is shown at `/docs/customers`, and links made with the router or the admin kit point there.",
				"`-fallback 404.html` writes `index.html` again under that name. GitHub Pages serves `404.html` for a path that is not a file, so a deep link or a reload shows the application, which then shows the right page.",
				"A link written by hand with `html.A` needs `dom.Href(\"/customers\")` for its `href`.",
			),
		),
		section("The policy of the page",
			prose("The page carries a Content Security Policy: everything comes from its own origin, and no inline script, `eval` or style attribute is accepted. It is in `index.html`, so it holds on any host."),
			code(`
sopro build -connect "https://api.example.com"   # an API on another origin
sopro build -policy none                         # the host sends its own`),
			list(
				"`-connect` names the other origins the application may call, separated by spaces. Without it, only its own.",
				"`-policy \"<text>\"` writes another policy, for what the default refuses, such as images from another origin. Keep `'wasm-unsafe-eval'` in `script-src`: it is what lets the application start.",
				"To forbid other sites from showing the application in a frame, the host sends `Content-Security-Policy: frame-ancestors 'none'` in a header; browsers ignore that part in a page.",
			),
		),
		section("Images, fonts and the page icon",
			prose("Put them in a directory named `static` next to `main.go`. The build copies it to `dist/static/` with the same names."),
			code(`
myapp/
  main.go
  static/
    favicon.png        # or favicon.svg, favicon.ico: becomes the page icon
    logo.png`),
			code(`html.Img(dom.Href("/static/logo.png"), "My company")`),
			list(
				"`dom.Href` adds the base path, so the address is right under `-base` too.",
				"Images, fonts (`.woff2`), `.txt`, `.pdf` and `.webmanifest` are accepted. A script, a page or a stylesheet in `static` stops the build: the output holds no code Sopro did not generate, and `sopro audit` checks it.",
				"The names are not hashed. `sopro serve` asks the browser to check them again on each visit; behind another server, give them a short cache time.",
			),
		),
	)
}

func commandLine() ui.Component {
	return page("Command line",
		"One Go binary. It drives the compiler and writes the output; it does not need Node.js.",
		section("Commands",
			list(
				"`sopro new <dir>` creates an application.",
				"`sopro dev [package]` builds, serves and reloads on change. `-proxy http://127.0.0.1:9000` sends requests under `/api/` to a backend. `-compiler go` builds faster while you work; TinyGo is what ships.",
				"`sopro build [package]` writes `dist/`. `-compiler`, `-o`, `-title`, `-lang`, `-base`, `-fallback`, `-routes`, `-connect`, `-policy` and `-precompress` adjust it. `-revision <text>` puts the text in `<meta name=\"sopro-revision\">`, for the application to show which build it is: this tutor shows it under its logo.",
				"`sopro serve [dir]` serves a build, with the cache headers and the route fallback a production server needs. `-base` serves it under a path.",
				"`sopro version` says which release the command is.",
				"`sopro size [dir]` reports raw, Gzip and Brotli sizes per file. `-budget-kb` turns it into a check.",
				"`sopro audit [dir]` verifies that the output holds only what Sopro generates.",
				"`sopro generate codec [package]` writes the JSON codecs of the types marked with `//sopro:json`. `-check` writes nothing and fails when they are out of date.",
				"`sopro test` runs the native tests.",
				"`sopro bench` runs the benchmark scenarios in a real browser.",
			),
		),
		section("What a build contains",
			code(`
dist/
  index.html
  assets/app.<hash>.wasm      your program
  assets/runtime.<hash>.js    the compiler's support file, unmodified
  assets/bridge.<hash>.js     the loader
  assets/styles.<hash>.css    only the styles of the widgets you use`),
			prose("The stylesheet is assembled per application. The build looks at the compiled binary: a widget the program never calls is removed by the compiler, and its styles are left out with it. A `.css` file next to your `main.go` is appended, so it can override anything."),
		),
	)
}

// tableOfContents shows every page as a card, by group.
func tableOfContents() ui.Component {
	var groups []ui.Component
	for _, g := range toc {
		cards := html.Div().Class("doc-cards")
		for _, e := range g.entries {
			if e.path == "/" {
				continue
			}
			cards.Add(pageLink(e.path,
				html.Span(html.Text(e.title)).Class("doc-card-title"),
				html.Span(html.Text(e.summary)).Class("doc-card-text"),
			).Class("doc-card"))
		}
		groups = append(groups, section(g.title, prose(g.summary), cards))
	}
	return ui.VBox(groups...).Gap(20).Attr("data-testid", "contents")
}
