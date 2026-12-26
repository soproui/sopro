//go:build js && wasm

package main

import (
	"github.com/soproui/sopro"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func home() ui.Component {
	count := reactive.NewSignal(0)
	return page("Sopro UI",
		"Write the interface of a web application in Go. It compiles to WebAssembly, builds real HTML and CSS, and ships no JavaScript framework.",
		ui.HBox(
			button("Start now").Variant(ui.Primary).Attr("data-testid", "start-now").OnClick(func() { navigate("/learn/meet") }),
			button("Explore the components").OnClick(func() { navigate("/library") }),
			html.A(said("Source on GitHub")).Class("doc-out").Attr("href", "https://github.com/soproui/sopro").Attr("rel", "noopener"),
		).Gap(12).Align(ui.AlignCenter).Wrap(),
		ui.Alert(ui.Warning, html.Span(
			said("Sopro is a research project, at version"), html.Text(" "+sopro.Version+". "),
			said("Nothing here is stable yet, and it has not been tested with screen readers or on real mobile devices."))),
		section("What it looks like",
			prose("An interface is a tree of components described in Go. State lives in signals, and a change to a signal updates only the elements that show it. This counter is running on this page:"),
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
		section("What you get",
			list(
				"Components for administrative applications: forms with validation, data grids, menus, dialogs, an admin shell, a router and a client for a JSON API.",
				"A look that is yours: colors, corners, density and fonts are CSS custom properties, changed while the application runs.",
				"One command, written in Go, that creates, serves, builds, measures and audits an application. Node.js is not needed.",
				"Components tested with plain `go test`, on a DOM kept in memory.",
			),
		),
		section("What it weighs",
			prose("What a first visit downloads, compressed with Brotli, for the examples of the repository built with TinyGo. Measured at version 0.3.0; the method and the rest of the numbers are in `docs/benchmarks/v0.3-baseline.md`."),
			weights(),
		),
		section("The path",
			prose("Eleven short lessons, in order, each with code that runs on the page."),
			cards(lessons()),
		),
		section("Or go straight to",
			cards(byID("library", "recipe-registry", "cli", "tutorial")),
		),
	)
}

// weights is the table of what the examples of the repository weigh.
func weights() ui.Component {
	rows := [][2]string{
		{tr0("A counter"), "29 KB"},
		{tr0("A page with a few components"), "34 KB"},
		{tr0("An administrative shell with a menu and three layouts"), "77 KB"},
		{tr0("A CRUD with routes, a form and a paginated table"), "131 KB"},
		{tr0("The reference application: sign-in, customers, orders, reports, files"), "252 KB"},
	}
	body := html.Tbody()
	for _, r := range rows {
		body.Add(html.Tr(html.Th(said(r[0])).Attr("scope", "row"), html.Td(html.Text(r[1])).Class("doc-num")))
	}
	return html.Div(html.Table(
		html.El("caption", said("Size of a first visit")).Class("sopro-sr-only"),
		html.Thead(html.Tr(
			html.Th(said("Application")).Attr("scope", "col"),
			html.Th(said("First visit")).Attr("scope", "col").Class("doc-num"),
		)),
		body,
	).Class("sopro-table", "doc-props")).Class("sopro-table-wrap").Attr("data-testid", "weights")
}

// lessons is the pages of the path, in order.
func lessons() []entry {
	var out []entry
	for _, e := range pages {
		if p := partOf[e.path]; p != nil && p.id == "learn" {
			out = append(out, e)
		}
	}
	return out
}

// byID returns pages by their identifiers.
func byID(ids ...string) []entry {
	var out []entry
	for _, id := range ids {
		for _, e := range pages {
			if e.id == id {
				out = append(out, e)
			}
		}
	}
	return out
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
	)
}
