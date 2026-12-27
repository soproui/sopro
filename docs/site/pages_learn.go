//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

// The path: eleven short lessons, in order, from what Sopro is to an
// application on a server. Each one says what it is for, shows code that
// runs, and points at the pages that go deeper. The task list of the
// tutorial is the practice between them.

// lesson lays out one lesson of the path.
func lesson(n int, title, goal string, body ...ui.Component) ui.Component {
	return pageOf([]core.Component{html.Text(strconv.Itoa(n) + ". "), said(title)}, goal, body...)
}

// further closes a lesson with the pages that go deeper into it.
func further(ids ...string) ui.Component {
	return section("Go further", cards(byID(ids...)))
}

// tile is a box with a word in it, for the examples of layout.
func tile(text string) ui.Component {
	return ui.Box(ui.Text(text)).Class("doc-tile")
}

func lessonMeet() ui.Component {
	count := reactive.NewSignal(0)
	return lesson(1, "Meet Sopro",
		"What Sopro is, where your code runs, and what the browser receives.",
		section("An interface written in Go",
			prose("A Sopro application is a Go program. You describe the screen as a tree of components, keep what changes in signals, and the page follows. There is no template language and no JavaScript to write."),
			example(
				ui.HBox(
					ui.Button("Add one").Variant(ui.Primary).OnClick(func() { count.Set(count.Get() + 1) }),
					ui.Button("Start over").OnClick(func() { count.Set(0) }),
					ui.TextValue(count).Attr("data-testid", "meet-count"),
				).Gap(12).Align(ui.AlignCenter),
				`
count := reactive.NewSignal(0)

ui.HBox(
    ui.Button("Add one").Variant(ui.Primary).OnClick(func() { count.Set(count.Get() + 1) }),
    ui.Button("Start over").OnClick(func() { count.Set(0) }),
    ui.TextValue(count),
).Gap(12).Align(ui.AlignCenter)`),
			prose("The two buttons above are running on this page, from that code."),
		),
		section("Where it runs",
			list(
				"The Go compiler, TinyGo by default, turns the program into WebAssembly: one `.wasm` file the browser downloads and runs.",
				"The program runs in the browser, not on a server. It builds real HTML elements, styled by real CSS: what you inspect in the browser's tools is a `<button>`, not a drawing on a canvas.",
				"The only JavaScript sent is the support file of the compiler and a small loader, written by hand and checked by `sopro audit`. No framework, no Node.js, no bundler.",
				"The server can be anything that answers HTTP: the application asks it for data, as JSON.",
			),
		),
		section("What it weighs",
			prose("What a first visit downloads, compressed with Brotli, for the examples of the repository built with TinyGo. Measured at version 0.3.0; the method and the rest of the numbers are in `docs/benchmarks/v0.3-baseline.md`."),
			weights(),
		),
		section("What it is for, and what it is not",
			list(
				"It is made for administrative applications: lists, forms, dashboards, back offices. The library grows in that direction.",
				"It is a research project. No part of it is stable yet, and it has not been tried with a screen reader or on a real phone.",
				"WebAssembly is not secrecy: anyone can read what the browser downloads. Rules that matter, and every permission, belong to the server.",
			),
		),
		further("reactivity", "components", "library"),
	)
}

func lessonEnvironment() ui.Component {
	return lesson(2, "Your environment",
		"Install the tools, create an application and see it in the browser.",
		section("What you need",
			list(
				"Go 1.27.",
				"TinyGo 0.45.0, on `PATH` or with its path in `SOPRO_TINYGO`. Inside a checkout of the repository, `scripts/install-toolchain.sh` installs it and Binaryen 133 into `.tools/`, verified by checksum, without touching the system.",
				"A browser. Node.js is not needed.",
			),
		),
		section("Install the command and create an application",
			code(`
go install github.com/soproui/sopro/cmd/sopro@v0.4.5

sopro new hello
cd hello
sopro dev`),
			prose("`sopro dev` builds the application, serves it at `http://127.0.0.1:8080` and builds and reloads the page whenever a source file changes. `sopro version` says which release the command is and which compiler it found."),
			prose("To build against a checkout of the repository instead of a release, pass it to `sopro new -sopro <dir>`."),
		),
		section("What was created",
			code(`
hello/
  go.mod       the module of the application, which requires Sopro
  main.go      the program
  static/      images, fonts and the page icon, copied to the build as they are`),
			prose("That is all. A stylesheet of your own is any `.css` file next to `main.go`: the build puts it after Sopro's, so it can change anything."),
		),
		further("cli", "build"),
	)
}

func lessonFirst() ui.Component {
	name := reactive.NewSignal("hello")
	return lesson(3, "A first interface",
		"Read the program that was created, change it, and watch the page follow.",
		section("The program",
			codeFile("main.go", `
package main

import (
    "github.com/soproui/sopro/core"
    "github.com/soproui/sopro/dom"
    "github.com/soproui/sopro/reactive"
    "github.com/soproui/sopro/ui"
)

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
			list(
				"`App` returns a component: a value that describes a piece of the screen. `VBox` stacks its children, `HBox` puts them in a row.",
				"`core.Mount` builds the elements once, inside the element with the id `app` of the page.",
				"`main` then waits. A WebAssembly program that returns can no longer receive a click.",
			),
		),
		section("Change it",
			prose("With `sopro dev` running, change the text of the heading and save. The page reloads with the change. Try it here: each button stands for a save with another text."),
			example(
				ui.VBox(
					ui.TextFunc(name, func(n string) string { return n }).Attr("data-testid", "first-heading"),
					ui.HBox(
						ui.Button(`ui.Heading("hello")`).Size(ui.Small).OnClick(func() { name.Set("hello") }),
						ui.Button(`ui.Heading("My first application")`).Size(ui.Small).OnClick(func() { name.Set("My first application") }),
					).Gap(8).Wrap(),
				).Gap(12),
				`
ui.Heading("My first application").Level(1)`),
			prose("A component is configured by the methods after it: `Level(1)` makes the heading an `<h1>`, `Variant(ui.Primary)` gives the button the color of the application, `Gap(12)` puts 12 pixels between the children."),
		),
		further("components", "button"),
	)
}

func lessonLayout() ui.Component {
	return lesson(4, "Layout",
		"Put things in rows, columns and grids that fit a phone and a wide screen.",
		section("Rows and columns",
			example(
				ui.VBox(
					ui.HBox(tile("Logo"), ui.Spacer(), tile("Search"), tile("User")).Gap(8).Align(ui.AlignCenter),
					ui.HBox(tile("Menu"), ui.Box(tile("Content")).Grow(1)).Gap(8),
				).Gap(8),
				`
ui.VBox(
    ui.HBox(logo, ui.Spacer(), search, user).Gap(8).Align(ui.AlignCenter),
    ui.HBox(menu, ui.Box(content).Grow(1)).Gap(8),
).Gap(8)`),
			list(
				"`VBox` and `HBox` are a column and a row. `Gap` is the space between the children.",
				"`Spacer` takes the room that is left, and so pushes what comes after it to the far end.",
				"`Grow(1)` lets a child take the room that is left; `Align` and `Justify` place the children across and along the container.",
			),
		),
		section("A grid that changes with the screen",
			example(
				ui.Grid(tile("1"), tile("2"), tile("3"), tile("4")).Columns(1).SM(ui.Columns(2)).LG(ui.Columns(4)).Gap(8),
				`
ui.Grid(a, b, c, d).
    Columns(1).           // phones
    SM(ui.Columns(2)).    // from 640px
    LG(ui.Columns(4)).    // from 1024px
    Gap(8)`),
			prose("Narrow the window to see the four boxes go from one row to two and then to a column. The properties with a size in their name apply from that width up: `SM` 640, `MD` 768, `LG` 1024 and `XL` 1280 pixels."),
		),
		section("Containers are components",
			prose("A row is a value like any other: it can be kept in a variable, returned from a function, and put inside another. A screen is built by nesting them, as far down as it needs."),
		),
		further("layout", "sidebar"),
	)
}

func lessonReactivity() ui.Component {
	return lesson(5, "State that the page follows",
		"Keep what changes in a signal, derive values from it, and show or hide by it.",
		section("A signal and a value derived from it",
			example(
				core.Func(func(ctx *core.Context) ui.Component {
					price := reactive.NewSignal(40)
					total := reactive.NewComputed(ctx.Scope(), func() int { return price.Get() * 3 }, price)
					return ui.HBox(
						ui.Button("Price + 10").OnClick(func() { price.Set(price.Get() + 10) }),
						ui.TextFunc(price, func(p int) string { return "Price: " + strconv.Itoa(p) }),
						ui.TextFunc(total, func(t int) string { return "Three of them: " + strconv.Itoa(t) }).Attr("data-testid", "react-total"),
					).Gap(16).Align(ui.AlignCenter).Wrap()
				}),
				`
price := reactive.NewSignal(40)
total := reactive.NewComputed(ctx.Scope(), func() int { return price.Get() * 3 }, price)

ui.Button("Price + 10").OnClick(func() { price.Set(price.Get() + 10) })
ui.TextFunc(total, func(t int) string { return "Three of them: " + strconv.Itoa(t) })`),
			list(
				"A signal holds a value. `Set` changes it, and only the elements that show it are updated: nothing else on the page is built again.",
				"A computed value is worked out from other values, named after the function: here `price`. It is worked out again when one of them changes.",
				"An effect, `reactive.NewEffect`, runs a function when what it names changes: to save, to log, to call something outside the page.",
			),
		),
		section("Show, hide and repeat",
			example(
				core.Func(func(ctx *core.Context) ui.Component {
					open := reactive.NewSignal(false)
					return ui.VBox(
						ui.Button("Show or hide the details").OnClick(func() { open.Set(!open.Get()) }),
						core.If(open, ui.Text("These details exist only while they are shown.").Attr("data-testid", "react-details"), nil),
					).Gap(8)
				}),
				`
open := reactive.NewSignal(false)

core.If(open, Details(), nil)

core.For(tasks, func(t Task) int { return t.ID }, func(t Task) ui.Component {
    return TaskRow(t)
})`),
			list(
				"`core.If` builds one of two components by a signal, and removes it when the signal changes.",
				"`core.For` shows a list. The second argument is the key of an item: by it, a row that stays is kept as it is, with its state, when the list changes.",
				"What a component starts, such as a timer or a request, it stops in `ctx.OnCleanup`, which runs when the component leaves the page.",
			),
		),
		further("reactivity", "components", "tutorial"),
	)
}

func lessonForms() ui.Component {
	form := ui.NewForm()
	name := ui.NewField(form, "name", "", ui.Required[string]("Say who you are"))
	return lesson(6, "Forms",
		"A field, a control that shows it, a check, and a submission that waits for its answer.",
		section("A form",
			example(
				form.View(func(done func(error)) {
					toasts.Success("Welcome, " + name.Get())
					done(nil)
				},
					ui.Input(name).Label("Name").Required().Help("Leave it empty and press the button to see the check."),
					ui.HBox(ui.SubmitButton(form, "Enter")),
				),
				`
form := ui.NewForm()
name := ui.NewField(form, "name", "", ui.Required[string]("Say who you are"))

form.View(func(done func(error)) {
    api.Do("POST", "/visitors", payload(), done) // done(err) ends the submission
},
    ui.Input(name).Label("Name").Required(),
    ui.SubmitButton(form, "Enter"),
)`),
			list(
				"A field holds a value and its checks; a control shows a field. The label, the message of an error and what a screen reader needs come with the control.",
				"A message appears when the user leaves the field or tries to submit, not at the first key.",
				"While the answer is awaited the button is disabled and a second submission is ignored. `done(err)` ends it; an error with messages by field puts each one at its control.",
				"The checks in the page are a convenience. The server checks again: it is the only one that can be trusted.",
			),
		),
		further("forms", "input", "combobox", "tutorial"),
	)
}

func lessonNavigation() ui.Component {
	return lesson(7, "Pages and navigation",
		"Give each screen an address, read what is in it, and keep a frame around several screens.",
		section("Routes",
			code(`
app := router.New(
    router.Route("/", func(router.Params) core.Component { return Home() }),
    router.Route("/customers", func(router.Params) core.Component { return Customers() }),
    router.Route("/customers/:id(int)", func(p router.Params) core.Component {
        return Customer(p.Number("id"))
    }),
    router.NotFound(func(p router.Params) core.Component { return Missing(p.Get("path")) }),
)

core.Mount(root, ui.VBox(Menu(app), app.Outlet()))`),
			list(
				"A route is a pattern and the screen it shows. `:id(int)` is a part of the address that must be a number, read with `p.Number`.",
				"`app.Outlet()` is where the screen of the moment goes. What is around it, the menu here, stays.",
				"`app.Navigate(\"/customers/7\")` goes to an address from code. The back and forward buttons of the browser work, and a page can be opened by its address.",
			),
		),
		section("A frame shared by several screens",
			code(`
router.Layout("/customers/:id(int)", func(p router.Params, outlet core.Component) core.Component {
    return ui.VBox(CustomerHeader(p.Number("id")), outlet)
},
    router.Route("/", customerOverview),       // /customers/7
    router.Route("/orders", customerOrders),   // /customers/7/orders
)`),
			prose("The header of the customer is built once and stays, with its state, while the user goes from one of its screens to another. This tutor is made the same way: the menu and the bar stay, and only the page changes."),
		),
		further("routing", "sidebar", "workspace"),
	)
}

func lessonAPIs() ui.Component {
	return lesson(8, "Talking to a server",
		"Ask a server for data, show that it is loading, deal with failure, and give up what is no longer wanted.",
		section("A request",
			code(`
api := client.New("/api")

cancel := client.Get(api, "/customers/3", func(c Customer, err error) {
    // called once, with the customer or the error, unless cancel() ran first
})`),
			prose("A request takes a function that receives the answer, and returns a function that gives the request up. Nothing waits: the page goes on responding while the server works."),
		),
		section("Loading, failure and giving up",
			code(`
customer := client.NewResource(ctx.Scope(), func(done func(Customer, error)) func() {
    return client.Get(api, "/customers/3", done)
})

core.Switch(customer.State(), func(s client.State) core.Component {
    switch s {
    case client.Loading:
        return ui.Skeleton()
    case client.Failed:
        return ui.Alert(ui.Danger, ui.Text("Could not load the customer."))
    }
    return CustomerCard(customer.Data().Get())
})`),
			list(
				"A resource turns a load into signals: whether it is loading, what came, and the error. `Reload` asks again.",
				"It belongs to a scope: when the component leaves the page, a request still on its way is given up, so a late answer never reaches a screen that is gone.",
				"Errors have types: one for an answer that is not a success, one for a network that failed, one for an answer that took too long, one for a body that could not be read.",
			),
		),
		section("What is the server's",
			list(
				"`api.OnRequest` adds what every request carries, such as the header of a session.",
				"Who the user is and what they may do is decided by the server, on every request. What the page hides can still be asked for by hand.",
				"The server can be written in anything. Sopro asks for JSON over HTTP and needs nothing else from it.",
			),
			note(ui.Info, "This tutor has no server behind it, so the code of this lesson is not running here. The reference application in the repository does all of it against an example API."),
		),
		further("data", "remote", "upload"),
	)
}

func lessonLooks() ui.Component {
	return lesson(9, "Looks",
		"Change colors, corners, density and fonts for the whole application, a part of it, or one component.",
		section("A theme",
			prose("The look is a set of CSS custom properties whose names start with `--sopro-`. A theme writes them, and can be changed while the application runs. These buttons change this whole tutor:"),
			example(
				ui.HBox(
					ui.Button("Default").Size(ui.Small).OnClick(func() { applyTheme("default") }),
					ui.Button("Rounded").Size(ui.Small).Attr("data-testid", "looks-rounded").OnClick(func() { applyTheme("rounded") }),
					ui.Button("Dense").Size(ui.Small).OnClick(func() { applyTheme("dense") }),
					ui.Button("High contrast").Size(ui.Small).OnClick(func() { applyTheme("contrast") }),
				).Gap(8).Wrap(),
				`
ui.SetTheme(ui.NewTheme().
    Primary("#4f46e5").
    BorderRadius(6).
    Density(ui.Compact).
    FontFamily("Inter, system-ui, sans-serif"))

ui.SetTheme(themes.Rounded()) // one of the ready-made themes of package ui/themes
ui.SetScheme(ui.Dark)         // or ui.Light, ui.System`),
		),
		section("From CSS",
			codeFile("app.css", `
:root {
    --sopro-primary: #4f46e5;
    --sopro-radius-md: 6px;
}

.invoice-total { font-size: 1.4em; font-weight: 600; }`),
			prose("A `.css` file next to `main.go` goes into the build after Sopro's own. In it you can set the same properties, and write the rules of your own classes, which a component takes with `Class(\"invoice-total\")`. One component can also be given a property directly, with `Style`."),
			prose("Nothing imposes how an application looks: the properties are the interface, and the names of Sopro's own classes may change."),
		),
		further("theming", "layout", "card"),
	)
}

func lessonFurther() ui.Component {
	return lesson(10, "Going further",
		"What an application meets after its first screens: other languages, data kept in the browser, and working without a network.",
		section("The language of the application",
			code(`
ui.SetLocale(&ptbr.Locale) // before the application is mounted`),
			prose("A locale holds what the components say (the texts of a calendar, of a pagination, of an empty list) and how dates, numbers and money are written. Portuguese of Brazil comes in package `locale/ptbr`, with its masks and the checks of its documents, and Spanish in `locale/es`; another language is a `ui.Locale` of your own."),
			code(`
i18n.T("actions.save")                        // "Salvar", from static/i18n/pt-BR.json
i18n.Text("cart.items", i18n.Args{"count": 3}) // follows i18n.Set("es", nil)`),
			prose("The texts of the application itself are in package `i18n`: a JSON file for each language, loaded when the language is chosen, with values put in the texts, plurals, and a change of language while the application runs."),
		),
		section("What is being written",
			prose("The rest of this lesson is the work of version 0.4, and is not in a release yet. Each part gets its page here when it exists:"),
			list(
				"A splash screen shown while the application downloads, with the real progress.",
				"Whether there is a network, and data kept in the browser: preferences, and records in IndexedDB.",
				"An application that installs and opens without a network. This tutor will be the first.",
			),
		),
		further("localization", "translations", "accessibility"),
	)
}

func lessonPublish() ui.Component {
	return lesson(11, "Publishing",
		"Build what goes to a server, see what it weighs, and host it.",
		section("Build and measure",
			code(`
sopro build -precompress   # dist/ with hashed assets, plus .br and .gz copies
sopro size -budget-kb 100  # fails when the download exceeds the budget
sopro audit                # fails when dist/ holds anything unexpected`),
			list(
				"`dist/` is the whole application: a page, the program, two small scripts and a stylesheet with only the styles of what the program uses.",
				"The names of the files carry a hash of their content, so they can be cached for good: a new build has new names.",
				"`sopro size` gives the size of each file as it is, in Gzip and in Brotli. Put the budget in your continuous integration and a change that makes the application heavier is seen when it is made.",
			),
		),
		section("Host it",
			prose("`dist/` is static: any server can host it, over HTTPS. One rule, for an application with routes: an address that is not a file answers with `index.html`."),
			code(`
sopro build -base /docs/ -fallback 404.html   # under a path, as on GitHub Pages
sopro build -routes hash                      # for a host that cannot answer every address
sopro serve dist                              # try the build locally`),
			prose("GitHub Pages serves `404.html` for an address that is not a file; `-fallback 404.html` writes the application under that name too, so a deep link opens the right page."),
		),
		further("build", "cli", "routing"),
	)
}

// buildPage is what a build holds and how it is hosted.
func buildPage() ui.Component {
	return page("Build and hosting",
		"What a build holds, and what to tell the build about where the application will live.",
		section("What a build contains",
			code(`
dist/
  index.html
  assets/app.<hash>.wasm      your program
  assets/runtime.<hash>.js    the compiler's support file, unmodified
  assets/bridge.<hash>.js     the loader
  assets/styles.<hash>.css    only the styles of the widgets you use
  static/                     your images and fonts, as they are`),
			prose("The stylesheet is assembled per application. The build looks at the compiled binary: a widget the program never calls is removed by the compiler, and its styles are left out with it. A `.css` file next to your `main.go` is appended, so it can override anything."),
		),
		section("Under a path, and on GitHub Pages",
			code(`
sopro build -base /docs/ -fallback 404.html
sopro serve -base /docs/   # try it locally at http://127.0.0.1:8080/docs/`),
			list(
				"`-base` is where the application will live. Its routes do not change: `/customers` is shown at `/docs/customers`, and links made with the router or the admin kit point there.",
				"`-fallback 404.html` writes `index.html` again under that name. GitHub Pages serves `404.html` for a path that is not a file, so a deep link or a reload shows the application, which then shows the right page.",
				"A link written by hand with `html.A` needs `dom.Href(\"/customers\")` for its `href`.",
				"`-routes hash` keeps the address of a page after a `#`, for a host that answers only for the files it has.",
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
				"Images, fonts (`.woff2`), `.txt`, `.pdf`, `.json` and `.webmanifest` are accepted. A script, a page or a stylesheet in `static` stops the build: the output holds no code Sopro did not generate, and `sopro audit` checks it.",
				"The names are not hashed. `sopro serve` asks the browser to check them again on each visit; behind another server, give them a short cache time.",
			),
		),
	)
}
