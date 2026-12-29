//go:build js && wasm

package main

import (
	"strconv"
	"strings"

	"github.com/soproui/sopro/client"
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func reactivity() ui.Component {
	price := reactive.NewSignal(40)
	qty := reactive.NewSignal(2)
	total := reactive.NewComputed(nil, func() int { return price.Get() * qty.Get() }, price, qty)
	return page("Reactivity",
		"Signals hold state. Computed values derive from them. Effects run when they change. There is no virtual DOM and no re-render.",
		section("Signals and computed values",
			example(
				ui.HBox(
					ui.Button("−").Size(ui.Small).Element().Attr("aria-label", "One less").OnClick(func() { qty.Set(max(qty.Get()-1, 0)) }),
					ui.TextFunc(qty, func(n int) string { return strconv.Itoa(n) + " × $40" }),
					ui.Button("+").Size(ui.Small).Element().Attr("aria-label", "One more").OnClick(func() { qty.Set(qty.Get() + 1) }),
					ui.TextFunc(total, func(n int) string { return "= $" + strconv.Itoa(n) }).Bold(),
				).Gap(12).Align(ui.AlignCenter),
				`
price := reactive.NewSignal(40)
qty := reactive.NewSignal(2)
total := reactive.NewComputed(scope, func() int {
    return price.Get() * qty.Get()
}, price, qty)

ui.TextFunc(total, func(n int) string { return "= $" + strconv.Itoa(n) })`),
			prose("Dependencies are explicit: `NewComputed` and `NewEffect` list the sources they follow. Reading a signal inside the function does not subscribe to it. This keeps the engine small and makes what triggers what visible in the code."),
		),
		section("Effects, batches and scopes",
			code(`
reactive.NewEffect(scope, func() {
    title.SetText(name.Get())
}, name)

reactive.Batch(func() { // effects run once, after both changes
    first.Set("Ana")
    last.Set("Lima")
})`),
			list(
				"A signal that is set to the value it already has notifies nobody.",
				"A scope owns effects, listeners and timers. Unmounting a component disposes its scope, so nothing is left subscribed.",
				"The engine is single-threaded, like the browser's main thread. Do not write to signals from other goroutines.",
			),
		),
	)
}

func componentsPage() ui.Component {
	on := reactive.NewSignal(true)
	items := reactive.NewSignalFunc([]string{"alpha", "beta"}, nil)
	n := 2
	return page("Components",
		"A component is anything with a Mount method. In practice it is a function that returns other components.",
		section("Writing one",
			code(`
func MetricCard(label, value string) ui.Component {
    return ui.Card(
        ui.Text(label).Muted(),
        ui.Heading(value).Level(3),
    ).Class("sopro-v").Gap(8)
}`),
			prose("There is no base class and no registration. A component that needs its own state or cleanup uses `core.Func`, which receives the context of the mounted instance:"),
			code(`
func Clock() ui.Component {
    return core.Func(func(ctx *core.Context) ui.Component {
        now := reactive.NewSignal(time.Now().Format("15:04:05"))
        var tick func()
        tick = func() {
            now.Set(time.Now().Format("15:04:05"))
            ctx.OnCleanup(dom.SetTimeout(1000, tick))
        }
        ctx.OnCleanup(dom.SetTimeout(1000, tick))
        return ui.TextValue(now)
    })
}`),
		),
		section("Conditions and lists",
			example(
				ui.VBox(
					ui.HBox(
						ui.Button("Toggle").OnClick(func() { on.Set(!on.Get()) }),
						ui.Button("Add item").OnClick(func() {
							n++
							items.Set(append(append([]string(nil), items.Get()...), "item "+strconv.Itoa(n)))
						}),
					).Gap(8),
					core.If(on, ui.Badge("shown").Variant(ui.Success), ui.Badge("hidden")),
					html.Ul(core.For(items, func(s string) string { return s }, func(s string) core.Component {
						return html.Li(html.Text(s))
					})).Class("doc-list"),
				).Gap(12),
				`
core.If(on, ui.Badge("shown").Variant(ui.Success), ui.Badge("hidden"))

core.For(items, func(s string) string { return s }, func(s string) core.Component {
    return html.Li(html.Text(s))
})`),
			prose("`core.For` is keyed. Items that stay keep their DOM node, focus and state; reordering moves the fewest nodes possible. `core.Switch` chooses a component from a value, and is what the router's outlet is made of."),
		),
		section("Lower levels",
			prose("Package `html` has the semantic elements, with `Attr`, `Class`, `On` and reactive bindings such as `BindClass` and `BindAttr`. Package `ui` is built on it, and its widgets expose `Element()` as an escape hatch."),
			prose("A type of your own can be a component by having the method `Mount(*core.Context) dom.Node`. Put `//go:noinline` on the line before it: without that mark TinyGo merges every `Mount` of the program into one function, and each level of nesting then reserves the stack of all of them. Components written as functions need nothing."),
			code(`
type Gauge struct{ value reactive.Value[int] }

//go:noinline
func (g *Gauge) Mount(ctx *core.Context) dom.Node {
    return core.MountChild(ctx, ui.ProgressBar(g.value))
}`),
		),
	)
}

func layoutPage() ui.Component {
	box := func(label string) ui.Component { return ui.Box(ui.Text(label)).Class("doc-swatch") }
	body := []ui.Component{
		layoutPlayground(),
		section("Rows, columns and grids",
			example(
				ui.Grid(box("1"), box("2"), box("3"), box("4")).Columns(1).SM(ui.Columns(2)).LG(ui.Columns(4)).Gap(12),
				`
ui.Grid(a, b, c, d).
    Columns(1).           // phones
    SM(ui.Columns(2)).    // from 640px
    LG(ui.Columns(4)).    // from 1024px
    Gap(12)`),
			prose("`HBox` and `VBox` lay children in a row or a column; `Spacer` pushes what follows to the far end; `Grow`, `Wrap`, `Align` and `Justify` do what their names say. Breakpoints are `SM` 640, `MD` 768, `LG` 1024 and `XL` 1280 pixels, and they are media queries: resizing the window runs no Go code."),
		),
	}
	body = append(body, layoutSections()...)
	body = append(body, section("Containers are ordinary components",
		prose("A layout is a value. Three administrative layouts of the same application differ only in how the same blocks are nested, which is the point of the admin kit."),
	))
	return page("Layout",
		"Containers with gap, alignment and responsive properties, a spacing scale, and boxes that center, keep a proportion, scroll and split. They are flexbox and grid underneath.",
		body...)
}

func theming() ui.Component {
	swatch := func(name string) ui.Component {
		return ui.Box(ui.Text(name)).Class("doc-swatch").
			Style("background", "var(--sopro-"+name+")").Style("color", "var(--sopro-"+name+"-foreground, var(--sopro-foreground))")
	}
	choice := func(id, label string) ui.Component {
		return ui.Button(label).Size(ui.Small).Attr("data-testid", "theme-"+id).OnClick(func() { applyTheme(id) })
	}
	return page("Theming",
		"The look is a set of CSS custom properties named --sopro-*. A theme only writes them.",
		section("Try it",
			prose("These buttons change this whole site. Nothing is recompiled and no component is rendered again:"),
			ui.HBox(
				choice("default", "Default"), choice("business", "Business"), choice("contrast", "High contrast"),
				choice("square", "Square"), choice("rounded", "Rounded"), choice("dense", "Dense"),
			).Gap(8).Wrap(),
			ui.Grid(swatch("primary"), swatch("surface"), swatch("subtle"), swatch("background")).
				Columns(2).MD(ui.Columns(4)).Gap(12),
		),
		section("From Go",
			code(`
ui.SetTheme(ui.NewTheme().
    Primary("#4f46e5").
    BorderRadius(6).
    Density(ui.Compact).
    FontFamily("Inter, system-ui, sans-serif").
    FontMono("JetBrains Mono, monospace"))

ui.SetTheme(themes.HighContrast()) // package ui/themes
ui.SetScheme(ui.Dark)              // or ui.Light, ui.System`),
			prose("Package `ui/themes` has themes ready to use: `Business`, for the screens of a company system, and `HighContrast`, each with a `Dark` one for the dark scheme, and `Square`, `Rounded` and `Dense`, which change the shape and leave the colors."),
			code(`
// The colors of a brand, one theme for the light and another for the dark.
// They change with SetScheme and, in ui.System, with the user's device.
ui.SetThemes(
    ui.NewTheme().Primary("#0b5cad"),
    ui.NewTheme().Primary("#2f81f7"),
)`),
			prose("`Layout.Theme` and `Layout.Scheme` apply the same to one region instead of the whole page. A region with a scheme of its own has the theme `SetThemes` gave to that scheme, and its `Theme` changes only what it says."),
			prose("A font that is not in the device is declared in a stylesheet of the application, with `@font-face`; the theme only names it."),
			prose("A density is the height of a control of one line: `ui.Compact` is 32 pixels, for a screen of intensive work, `ui.Standard` 36, for a desktop, and `ui.Comfortable` 44, for a finger. An application that chooses none gets 36 with a mouse and 44 on a screen that is touched, and the space between things stays the same."),
			prose("A color a theme sets brings its shades with it: `Primary` alone gives the color under the pointer, the pressed one, the tint of what is selected and the color of links and of the focus ring."),
		),
		section("From CSS",
			code(`
:root {
    --sopro-primary: #4f46e5;
    --sopro-radius-md: 6px;
    --sopro-density: 0.85;
    --sopro-font-family: Inter, system-ui, sans-serif;
}`),
			prose("The tokens are the stable styling interface: colors (`primary`, `surface`, `foreground`, `muted`, `border`, `danger`, `success`, `warning`, `info`), type (`font-family`, `font-size`, `font-weight-medium`, `font-weight-bold`), shape (`radius-md`, `border-width`), `density`, shadows and `duration`. Class names are internal and may change."),
			prose("Each color has shades with names of their own: `primary-hover`, `primary-active`, `primary-subtle`, `primary-selected`, `primary-border` and `primary-text`; `surface-hover`, `border-muted` and `border-strong`; and a `-subtle` and a `-border` for each status. A stylesheet that changes `--sopro-primary` sets beside it the shades it wants different; a theme set from Go has them computed."),
		),
	)
}

func routing() ui.Component {
	return page("Routing",
		"Client-side routes over the History API. The URL is a signal; the outlet shows the page that matches it.",
		section("Declaring routes",
			code(`
app := router.New(
    router.Route("/", func(router.Params) core.Component { return Home() }),
    router.Route("/customers/:id", func(p router.Params) core.Component {
        return Customer(p.Get("id"), p.Query("tab"))
    }),
    router.Redirect("/home", "/"),
    router.NotFound(func(p router.Params) core.Component { return Missing(p.Get("path")) }),
)

ui.VBox(
    admin.NavMenu(...).Current(app.Path()).OnNavigate(app.Navigate),
    app.Outlet(),
)`),
			list(
				"Routes are tried in order, so `/customers/new` goes before `/customers/:id`.",
				"A change of query alone does not remount the page. Read `app.Location()` to react to it.",
				"`app.Link(href, ...)` is an anchor that navigates without loading; a click with a modifier key is left to the browser, so opening in a new tab works.",
				"The server must answer unknown paths with `index.html`. `sopro serve` does. For a host that cannot, see the last section.",
			),
		),
		section("What is open, in the address",
			code(`
core.Func(func(ctx *core.Context) core.Component {
    file := app.Query(ctx.Scope(), "file")     // ?file=report
    app.SetQuery("type", "A", "page", "")      // several at once; an empty one goes out
    app.PushQuery("folder", path)              // the same, and the back button undoes it
    open := app.QueryList(ctx.Scope(), "open") // &open=src&open=docs
    return ui.Tree(nodes...).Label("Files").Selected(file).Opened(open)
})`),
			list(
				"`Query` is a parameter of the query as a signal, both ways: it follows the address, also with the back button, and setting it writes the address.",
				"Setting replaces the history entry, so that the back button does not go through every value. Use `PushQuery` where it should.",
				"The other parameters are kept and an empty value takes the parameter out. `QueryList` writes a list as the parameter repeated.",
				"When a `Guard` or a `Block` does not let the change through, the signal goes back to what the address says.",
			),
		),
		section("Numbers and the rest of a path",
			code(`
router.Route("/customers/new", newCustomer),
router.Route("/customers/:id(int)", func(p router.Params) core.Component {
    return Customer(p.Number("id")) // a whole number, always
}),
router.Route("/files/*path", func(p router.Params) core.Component {
    return File(p.Get("path")) // "reports/2026/march.pdf"
}),`),
			list(
				"`:id(int)` matches only a whole number. `/customers/abc` does not reach the page: it goes on to the next route, and to `NotFound` when there is none.",
				"`p.Number(name)` reads such a segment. `p.Int(name)` also says whether the segment was a number, for a pattern that does not.",
				"A last segment starting with `*` takes the rest of the path, slashes included.",
			),
		),
		section("Layouts",
			code(`
router.Layout("/customers/:id(int)", func(p router.Params, outlet core.Component) core.Component {
    return ui.VBox(
        CustomerHeader(p.Number("id")), // loaded once for the three pages
        CustomerTabs(p.Number("id")),
        outlet,                         // the page of the moment
    )
},
    router.Route("/", customerOverview),      // /customers/7
    router.Route("/orders", customerOrders),  // /customers/7/orders
    router.Route("/notes", customerNotes),    // /customers/7/notes
),`),
			prose("`Layout` puts routes inside what they share. It receives the outlet, the component that shows the route of the moment, and returns what goes around it. The layout stays mounted, with its state, while the user moves between its routes; it is built again when a parameter of its prefix changes, as from one customer to another."),
			list(
				"The patterns of the routes come after the prefix. The layout receives the parameters of the prefix, and each route all of them.",
				"A layout can be inside another. A prefix can be `\"\"`, for routes that share a layout and no path.",
				"`Redirect` works inside a layout, and `NotFound` inside one is the page for whatever else is under its prefix; it receives the rest of the path as `path`.",
				"The Profile and Preferences pages of the reference application share a layout.",
			),
		),
		section("Guards",
			code(`
app.Guard(func(to router.Location) string {
    if !signedIn.Get() && to.Path != "/login" {
        return "/login?next=" + router.Escape(to.Path)
    }
    return ""
})`),
			note(ui.Warning, "A guard decides what the interface shows. It is not access control: anything in a browser can be changed by its user, so the server must authorize every request."),
		),
		section("A host that cannot answer every path",
			code(`
sopro build -routes hash   # https://example.com/app/#/customers/7`),
			prose("With `-routes hash` the address of a page is kept after a `#`, which the browser never sends to the host: the host is only ever asked for `index.html` and the files beside it. Nothing changes in the application: the routes, `app.Link`, the menus of the admin kit and `dom.Href` write and read the address in the new place."),
			list(
				"A link written by hand needs `dom.Href(\"/customers\")` for its `href`, as under a base path.",
				"Files of the directory `static` keep their addresses.",
				"The price is the look of the address, and that the part after the `#` is not sent to the server, so a server cannot answer differently for each page.",
			),
		),
	)
}

func dataPage() ui.Component {
	return page("Data and JSON",
		"Requests take a callback and return a function that cancels them. Resource turns a load into signals.",
		section("Requests",
			code(`
api := client.New("/api")

cancel := client.Get(api, "/customers/3", func(c Customer, err error) {
    // called once, unless cancel() ran first
})`),
			prose("Errors are typed: `*client.StatusError` for a response outside 2xx, `*client.NetworkError` when the request did not complete, `*client.TimeoutError` when it took longer than the client allows, `*client.DecodeError` when the body is not the expected JSON."),
			code(`
api.Timeout = 30 * time.Second // of every request; none when not set

api.OnRequest = func(req *dom.Request) { /* add a header to every request */ }
api.OnError = func(err error) { /* seen first, for what is common: a 401 goes to the login */ }
api.OnResponse = func(status int, h client.Headers) { /* the headers of every answer */ }

// A token the server gives in a cookie and wants back in a header.
api.OnRequest = func(req *dom.Request) {
    if token, ok := dom.Cookie("XSRF-TOKEN"); ok {
        req.Headers = append(req.Headers, [2]string{"X-XSRF-TOKEN", token})
    }
}`),
			prose("`api.Busy()` is a value that is true while a request is on its way, for a bar at the top of the page."),
			prose("The messages for each field of a refused form are read from `fields`, with a text for each, or from `errors`, with a list for each, which is how several server frameworks answer."),
		),
		section("What the server sends on its own",
			code(`
progress := reactive.NewSignal(0)

stream := client.Events(api, "/scans/7", func(e client.Event) {
    var p Progress
    if json.Unmarshal(e.Data, &p) == nil {
        progress.Set(p.Percent)
    }
})
ctx.OnCleanup(stream.Close) // leaving the page ends it

stream.State() // Connecting, Open or Ended, as a reactive value
stream.Err()   // why the server refused it`),
			list(
				"These are server-sent events: one request that stays open, and a line of text whenever there is news. It takes the headers of `OnRequest`, as any other request.",
				"A connection that falls is opened again by itself, and the server is told the last event that arrived.",
				"The server ends it with status 204, or refuses it with any status outside 2xx except 502, 503 and 504.",
				"Over HTTP/1.1 a browser opens six connections to a server, and each stream holds one.",
			),
		),
		section("Every method, and forms",
			code(`
client.Get(api, "/customers/3", done)                // GET, decoded into a Customer
client.Send(api, "PUT", "/customers/3", c, done)     // any method with a JSON body, and a decoded answer
api.Do("DELETE", "/customers/3", nil, func(err error) { })  // any method, the answer ignored

api.Do("POST", "/token", client.Form{{"user", name}, {"password", word}}, done)

api.Head("/reports/sales.pdf", func(h client.Headers, err error) {
    size := h.Get("Content-Length") // the headers, without the body
})
api.Options("/customers", func(h client.Headers, err error) { h.Get("Allow") })`),
			example(
				core.Func(func(ctx *core.Context) ui.Component {
					files := client.New(strings.TrimSuffix(dom.Href("/static/x"), "/x"))
					answer := reactive.NewSignal("")
					return ui.HBox(
						button("Ask for the headers of the logo").Size(ui.Small).Attr("data-testid", "head-ask").OnClick(func() {
							files.Head("/logo.png", func(h client.Headers, err error) {
								if err != nil {
									answer.Set(err.Error())
									return
								}
								answer.Set(h.Get("Content-Type") + ", " + h.Get("Content-Length") + " bytes")
							})
						}),
						html.Code(html.TextOf(answer)).Class("doc-inline").Attr("data-testid", "head-answer"),
					).Gap(10).Align(ui.AlignCenter).Wrap()
				}),
				`files := client.New("/static")

files.Head("/logo.png", func(h client.Headers, err error) {
    answer.Set(h.Get("Content-Type") + ", " + h.Get("Content-Length") + " bytes")
})`),
			list(
				"A body is sent as JSON. A `client.Form` is sent as an HTML form sends its fields, `application/x-www-form-urlencoded`, for the APIs that take that; a file goes with `client.Upload`, below.",
				"`Head` and `Options` answer with the headers the page may see: all of them from the origin of the page, and from another origin the ones it exposes.",
				"What every request needs, as an `Authorization` header, is added in `OnRequest`.",
			),
		),
		section("Trying again",
			code(`
api.Retry = client.Retry{Times: 2, Wait: time.Second} // then two seconds, doubling`),
			prose("With `Retry` set, a request that got no answer is sent again: the network failed, the `Timeout` passed, or the server said 502, 503 or 504. The callback is called once, with the answer that came or with the last error."),
			list(
				"Only a request that does the same when sent twice is repeated: `GET`, `HEAD`, `OPTIONS`, `PUT` and `DELETE`.",
				"A `POST` or a `PATCH` is never sent again, since the first one may have been done before the answer was lost. Neither is a file.",
				"Any other answer of the server, a 404 or a 422, is an answer: it is given at once.",
				"Canceling the request cancels the wait for the next try too.",
			),
			note(ui.Warning, "To repeat a `POST` safely the server has to recognize the repetition, usually by a key the application sends with it. That is a decision of each API, and belongs in the code that calls it."),
		),
		section("Files",
			prose("`ui.FileUpload` gives the files the user chose, each a `dom.File` (see File upload). `client.Upload` sends one as a form and tells how much has gone:"),
			code(`
file := files.Get()[0] // files := ui.NewFiles(), filled by ui.FileUpload(files)

up := client.Upload(api, "/customers/7/files", file, func(err error) {
    // called once, unless up.Cancel() ran first
}).Field("kind", "contract")

ui.ProgressBar(up.Progress()).Label("Sending the contract")
ui.Button("Cancel").OnClick(up.Cancel)`),
			list(
				"The file goes in the field `file` of a `multipart/form-data` request, method POST, after the values added with `Field`.",
				"`client.UploadTo` decodes a JSON answer, as `client.Send` does.",
				"The timeout of the client is the longest silence allowed, not the time for the whole file: it starts again whenever a part goes.",
				"`Progress` counts what left the browser. The file is with the server when the callback is called without an error.",
			),
			prose("`client.Download` is for a file that needs what the client adds to a request, such as an `Authorization` header. It makes the request and hands the answer to the browser to save:"),
			code(`
client.Download(api, "/reports/sales.pdf", "sales.pdf", func(err error) {
    // a refusal arrives here as a *client.StatusError, and nothing is saved
})`),
			note(ui.Info, "The whole download passes through the memory of the page. A large file, or one anyone may fetch, is better served by a plain link, which the browser streams to disk."),
			prose("The Files page of the reference application (`examples/reference`) uses all of it against the example API."),
		),
		section("Resource",
			code(`
list := client.NewResource(ctx.Scope(), func(done func(client.Page[Customer], error)) func() {
    return client.Get(api, "/customers?"+query.Get().Encode(), done)
}, query)

list.State() // Loading, Ready or Failed, as a reactive value
list.Data()  // the last good value; kept while reloading
list.Err()

list.Refresh()    // loads again and stays Ready: nothing flickers
list.Refreshing() // true meanwhile, as a reactive value
list.LastError()  // Err, as a reactive value

list.RefreshThen(func(err error) { busy.Set(false) }) // told when it ends

client.NewResource(sc, load, folder).
    Quiet().                                             // a new folder does not empty the screen
    OnRefreshError(func(err error) { toasts.Error(err.Error()) })`),
			list(
				"It loads at once, when a dependency changes and on `Reload`.",
				"`Refresh` is for a screen that asks from time to time, with `ui.Every`. When it fails, what is shown stays and `Err` says why.",
				"Starting a load cancels the one in flight, and a late answer to an old load is discarded, so results never land out of order.",
				"Disposing the scope cancels the request: leaving a page aborts what the page asked for.",
			),
		),
		section("JSON without reflection",
			prose("The standard `encoding/json` adds about 260 KB of compressed WebAssembly under TinyGo, so Sopro has its own small codec, with no reflection: each type has a method that reads it and one that writes it. `sopro generate codec` writes them for the types that ask:"),
			code(`
//go:generate sopro generate codec

//sopro:json
type Customer struct {
    ID          int    `+"`json:\",decode\"`"+`  // read, never sent
    Name, Email string
    TotalCents  int                       // "total_cents" in JSON
    Orders      []Order `+"`json:\"recent_orders\"`"+`
}`),
			list(
				"`//sopro:json` above a struct asks for both methods; `//sopro:json decode` or `encode` for one.",
				"A field is named in JSON after its Go name, in snake case: `CustomerID` is `customer_id`. A `json` tag gives another name, and `json:\"-\"` leaves the field out.",
				"After the name, `decode` is for a field that is only read, `encode` for one that is only sent, `omitempty` leaves an empty value out of what is sent, and `null` sends a nil slice or map as `null` where it would be an empty one.",
				"Strings, booleans, numbers and types named after them, structs with codecs, pointers (`null`), slices and maps with text keys of all of these are written. The fields of an embedded struct are members of the same object.",
				"The command writes `name_json.go` beside `name.go`; keep it in the repository. `sopro generate codec -check` fails when it is out of date, for a pipeline.",
			),
			prose("A date or anything else the generator refuses is written by hand, in a type without the mark. This is what the generator writes, and what one would write:"),
			code(`
func (c *Customer) DecodeJSON(d *json.Decoder) {
    d.Object(func(key string) {
        switch key {
        case "id":
            c.ID = d.Int()
        case "name":
            c.Name = d.String()
        }
    })
}

func (c Customer) EncodeJSON(e *json.Encoder) {
    e.Object(func() {
        e.Key("name").String(c.Name)
    })
}`),
			prose("Unread keys are skipped, and the first error stops the decoder, so codecs carry no error handling."),
		),
	)
}

func formsPage() ui.Component {
	form := ui.NewForm()
	email := ui.NewField(form, "email", "", ui.Required[string]("Enter an e-mail address"), ui.Email("This does not look like an e-mail address"))
	body := []ui.Component{
		section("A field, a control, a submit",
			example(
				form.View(func(done func(error)) {
					toasts.Success("Subscribed " + email.Get())
					done(nil)
				},
					ui.Input(email).Label("E-mail").Type("email").Required().Help("Leave the field to see the validation."),
					ui.HBox(ui.SubmitButton(form, "Subscribe")),
				),
				`
form := ui.NewForm()
email := ui.NewField(form, "email", "",
    ui.Required[string]("Enter an e-mail address"),
    ui.Email("This does not look like an e-mail address"))

form.View(func(done func(error)) {
    api.Do("POST", "/subscribers", payload(), done)
},
    ui.Input(email).Label("E-mail").Type("email").Required(),
    ui.SubmitButton(form, "Subscribe"),
)`),
		),
		section("What happens",
			list(
				"A message appears after the user leaves a field or tries to submit, not on the first keystroke.",
				"Submitting an invalid form sends nothing and moves focus to the first invalid control.",
				"While the request is in flight the submit button is disabled and a second submission is ignored.",
				"If the error has `FieldErrors() map[string]string`, as `client.StatusError` does for a 422 response, each message goes to the field with that name and focus follows. The rest is shown above the form.",
				"Every control is rendered with its label, `aria-describedby` for help and error, and `aria-invalid`.",
			),
			prose("The checks in the interface are a convenience. The server must validate again."),
		),
	}
	return page("Forms",
		"Form state is created once and shown by controls. Validation messages, focus and server errors are handled for you.",
		append(body, formEngineSections()...)...)
}

func accessibility() ui.Component {
	return page("Accessibility",
		"What the components do for you, what is checked automatically, and what has not been verified.",
		section("Built in",
			list(
				"Native elements wherever one exists: `button`, `a`, `input`, `select`, `dialog`, `nav`, `main`, `table`. Keyboard activation comes from the browser.",
				"Labels are part of the API: a form control takes `Label`, an icon button takes `Label`, a table takes `Caption`.",
				"Dialogs are modal `dialog` elements: focus moves in, the page behind is inert, Escape closes and focus returns.",
				"Menus open with Enter or Space, move with the arrow keys and close with Escape.",
				"`admin.SkipLink` jumps past the navigation. Press Tab on this page to see it.",
				"Animations honor `prefers-reduced-motion`. `themes.HighContrast` reaches 7:1.",
			),
		),
		section("Checked on every test run",
			prose("The browser tests audit the example applications, in Chrome and Safari, in the light and dark schemes: accessible names of controls, label and ARIA references, unique ids, landmarks, heading order, table headers, described errors, and the contrast of every visible text against what is painted behind it (4.5:1, or 3:1 for large text)."),
		),
		section("Not verified",
			note(ui.Warning, "No screen reader has been used on these components, and no test presses real keys: keyboard behavior is exercised with synthetic events. Treat the points above as intent backed by structural checks, not as a conformance claim."),
		),
	)
}
