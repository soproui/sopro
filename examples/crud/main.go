//go:build js && wasm

// Command crud is the M3 demonstration: a customer registry inside the
// admin shell, talking to the example API in examples/api. It has routes
// that survive a reload, a paginated and searchable list, a validated form,
// deletion with confirmation and visible loading and error states.
//
//	sopro build -o dist/crud ./examples/crud
//	go run ./examples/api/serve -dist dist/crud
package main

import (
	"strconv"

	"github.com/soproui/sopro/client"
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/router"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
	"github.com/soproui/sopro/ui/icons"
)

var (
	api    = client.New("/api")
	toasts = ui.NewToaster()
	app    *router.Router

	collapsed = reactive.NewSignal(false)
	drawer    = reactive.NewSignal(false)
)

func testID(id string) (string, string) { return "data-testid", id }

func navigate(href string) {
	drawer.Set(false)
	app.Navigate(href)
}

func main() {
	root, ok := dom.Query("#app")
	if !ok {
		panic("crud: #app not found")
	}
	app = router.New(
		router.Route("/", func(router.Params) core.Component { return dashboard() }),
		router.Route("/customers", func(router.Params) core.Component { return customerList() }),
		router.Route("/customers/new", func(router.Params) core.Component { return customerForm(0) }),
		router.Route("/customers/:id", func(p router.Params) core.Component {
			id, ok := p.Int("id")
			if !ok || id < 1 {
				return notFound("/customers/" + p.Get("id"))
			}
			return customerForm(id)
		}),
		router.Redirect("/home", "/"),
		router.NotFound(func(p router.Params) core.Component { return notFound(p.Get("path")) }),
	)

	// A hidden control the browser tests click to read what is still alive.
	diag := reactive.NewSignal("")
	probe := ui.Button("").Attr(testID("diag")).Attr("hidden", "").OnClick(func() {
		diag.Set("callbacks=" + strconv.Itoa(dom.LiveCallbacks()) + " fetches=" + strconv.Itoa(dom.PendingFetches()))
	})
	probe.Element().Add(ui.TextValue(diag))

	core.Mount(root, ui.Box(admin.SkipLink("Skip to content"), shell(), toasts.View(), probe))
	select {} // keep the program alive to receive events
}

// ---- Shell: the M2 admin layout, now driven by the URL ----

func shell() ui.Component {
	menu := admin.NavMenu(
		admin.NavItem("Dashboard", "/").Icon(icons.Home()),
		admin.NavItem("Customers", "/customers").Icon(icons.Users()),
	).Current(app.Path()).OnNavigate(navigate)

	return ui.HBox(
		admin.Sidebar(brand(), menu).Collapsed(collapsed).MobileDrawer(drawer),
		ui.VBox(
			admin.AppBar(
				ui.IconButton(icons.Menu()).Label("Toggle menu").Variant(ui.Ghost).
					OnClick(admin.ToggleSidebar(collapsed, drawer)),
				core.Switch(app.Path(), breadcrumb),
			).Sticky(),
			admin.Content(app.Outlet()),
		).Grow(1).MinWidth(ui.Px(0)),
	).MinHeight(ui.VH(100))
}

func brand() ui.Component {
	return ui.HBox(
		ui.Box(ui.Text("S").Bold()).
			Style("display", "grid").Style("place-items", "center").
			Style("width", "var(--sopro-control-height)").Style("height", "var(--sopro-control-height)").
			Style("flex", "none").Style("border-radius", "var(--sopro-radius-md)").
			Style("background", "var(--sopro-primary)").Style("color", "var(--sopro-primary-foreground)"),
		ui.Text("Sopro CRUD").Bold().Class("sopro-sidebar-hide"),
	).Gap(10).Align(ui.AlignCenter)
}

func breadcrumb(path string) ui.Component {
	crumbs := []admin.CrumbEl{admin.Crumb("Dashboard", "/")}
	switch {
	case path == "/":
	case path == "/customers":
		crumbs = append(crumbs, admin.Crumb("Customers", "/customers"))
	case path == "/customers/new":
		crumbs = append(crumbs, admin.Crumb("Customers", "/customers"), admin.Crumb("New", path))
	case len(path) > len("/customers/") && path[:len("/customers/")] == "/customers/":
		crumbs = append(crumbs, admin.Crumb("Customers", "/customers"), admin.Crumb("Edit", path))
	default:
		crumbs = append(crumbs, admin.Crumb("Not found", path))
	}
	return admin.Breadcrumb(crumbs...).OnNavigate(navigate)
}

func title(text string) ui.Component {
	return ui.Heading(text).Level(1).Attr(testID("page-title"))
}

// ---- Pages ----

func dashboard() ui.Component {
	return ui.VBox(
		title("Dashboard"),
		ui.Card(
			ui.Text("This application is written in Go and compiled to WebAssembly. "+
				"The customer registry talks to a JSON API with pagination, search and validation."),
			ui.HBox(
				ui.Button("Open customers").Variant(ui.Primary).Icon(icons.Users()).
					OnClick(func() { navigate("/customers") }),
			),
		).Class("sopro-v").Gap(16),
	).Gap(24)
}

func notFound(path string) ui.Component {
	return ui.VBox(
		title("Page not found"),
		ui.Card(ui.EmptyState("There is nothing at "+path, "The address may be wrong or the page may have moved.",
			ui.Button("Go to the dashboard").Variant(ui.Primary).OnClick(func() { navigate("/") }),
		)),
	).Gap(24)
}

// errorBox shows a failed load with a way to try again.
func errorBox(err error, retry func()) ui.Component {
	return ui.Alert(ui.Danger,
		ui.HBox(
			ui.Text("Could not load: "+err.Error()),
			ui.Spacer(),
			ui.Button("Try again").Size(ui.Small).Attr(testID("retry")).OnClick(retry),
		).Gap(12).Align(ui.AlignCenter).Wrap(),
	).Attr(testID("load-error"))
}
