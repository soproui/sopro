//go:build js && wasm

// Command reference is Sopro's reference application: a small management
// system with sign-in, a dashboard, customers and their orders, a profile,
// notifications, a report and preferences, shown in three administrative
// layouts built from the same public components.
//
// It talks to the example API in examples/api (docs/reference-api.md):
//
//	sopro build -o dist/reference ./examples/reference
//	go run ./examples/api/serve -secured -dist dist/reference
//
// and signs in with ana@example.com / sopro-demo.
package main

import (
	"runtime"
	"strconv"
	"time"

	"github.com/soproui/sopro/client"
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/router"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
)

var (
	api    = client.New("/api")
	toasts = ui.NewToaster()
	app    *router.Router
)

func testID(id string) (string, string) { return "data-testid", id }

func navigate(href string) {
	drawer.Set(false)
	app.Navigate(href)
}

func main() {
	root, ok := dom.Query("#app")
	if !ok {
		panic("reference: #app not found")
	}
	loadPreferences()

	// The API refuses state-changing requests without this header, which a
	// page of another site cannot add to a request made with our cookie.
	api.OnRequest = func(req *dom.Request) {
		req.Headers = append(req.Headers, [2]string{"X-Requested-With", "sopro"})
	}
	api.OnError = sessionExpired
	api.Timeout = 20 * time.Second

	app = router.New(
		router.Route("/login", func(p router.Params) core.Component { return loginPage(p.Query("next")) }),
		router.Route("/", func(router.Params) core.Component { return dashboardPage() }),
		router.Route("/customers", func(router.Params) core.Component { return customersPage() }),
		router.Route("/customers/new", func(router.Params) core.Component { return customerPage(0) }),
		router.Route("/customers/:id(int)", func(p router.Params) core.Component {
			return withID(p, "/customers/", customerPage)
		}),
		router.Route("/orders", func(router.Params) core.Component { return ordersPage() }),
		router.Route("/orders/:id(int)", func(p router.Params) core.Component {
			return withID(p, "/orders/", orderPage)
		}),
		router.Route("/reports", func(router.Params) core.Component { return reportPage() }),
		router.Route("/files", func(router.Params) core.Component { return filesPage() }),
		router.Route("/notifications", func(router.Params) core.Component { return notificationsPage() }),
		// The two pages of the account share a layout, which stays while
		// the user goes from one to the other.
		router.Layout("", accountLayout,
			router.Route("/profile", func(router.Params) core.Component { return profilePage() }),
			router.Route("/preferences", func(router.Params) core.Component { return preferencesPage() }),
		),
		router.Redirect("/home", "/"),
		router.NotFound(func(p router.Params) core.Component { return notFound(p.Get("path")) }),
	)
	// What the interface shows follows the session. This is convenience,
	// not access control: the API authorizes every request on its own.
	app.Guard(func(to router.Location) string {
		switch {
		case auth.Get() == signedOut && to.Path != "/login":
			return "/login?next=" + router.Escape(to.String())
		case auth.Get() == signedIn && to.Path == "/login":
			return "/"
		}
		return ""
	})
	restoreSession()

	// A hidden control the browser tests click to read what is still alive.
	diag := reactive.NewSignal("")
	probe := ui.Button("").Attr(testID("diag")).Attr("hidden", "").OnClick(func() {
		// The heap after a collection is what the application holds on to.
		var mem runtime.MemStats
		runtime.GC()
		runtime.Gosched() // what was collected and has a finalizer is let go of by another goroutine
		runtime.GC()
		runtime.ReadMemStats(&mem)
		diag.Set("callbacks=" + strconv.Itoa(dom.LiveCallbacks()) + " fetches=" + strconv.Itoa(dom.PendingFetches()) +
			" heap=" + strconv.Itoa(int(mem.HeapAlloc)))
	})
	probe.Element().Add(ui.TextValue(diag))

	core.Mount(root, ui.Box(
		admin.SkipLink("Skip to content"),
		core.Switch(auth, func(state authState) ui.Component {
			switch state {
			case signedIn:
				return core.Switch(layout, shell)
			case signedOut:
				return app.Outlet() // the guard leaves only /login reachable
			}
			return splash()
		}),
		toasts.View(),
		probe,
	))
	select {} // keep the program alive to receive events
}

// withID renders a page for the ID of the route, which the pattern says
// is a number. IDs start at 1.
func withID(p router.Params, prefix string, page func(id int) ui.Component) ui.Component {
	if id := p.Number("id"); id > 0 {
		return page(id)
	}
	return notFound(prefix + p.Get("id"))
}

func splash() ui.Component {
	return ui.VBox(ui.Spinner("Loading the application")).
		Align(ui.AlignCenter).Justify(ui.JustifyCenter).MinHeight(ui.VH(100))
}

func notFound(path string) ui.Component {
	return ui.VBox(
		admin.PageHeader("Page not found"),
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

// loaded shows a spinner while res loads, the error with a way to retry
// when it fails, and view once there is data. view is built again after
// every load. When missing is not empty, a 404 shows the "not found" page
// for that path instead of an error to retry.
func loaded[T any](res *client.Resource[T], what, missing string, view func(data T) ui.Component) ui.Component {
	return core.Switch(res.State(), func(s client.State) ui.Component {
		switch {
		case s == client.Loading:
			return ui.Card(ui.HBox(ui.Spinner("Loading "+what), ui.Text("Loading…").Muted()).
				Gap(12).Align(ui.AlignCenter)).Attr(testID("loading"))
		case s == client.Failed && missing != "" && client.IsStatus(res.Err(), 404):
			return notFound(missing)
		case s == client.Failed:
			return errorBox(res.Err(), res.Reload)
		}
		return view(res.Data().Get())
	})
}

// statusBadge shows the status of an order with a color that is never the
// only cue: the word is always there.
func statusBadge(status string) ui.Component {
	b := ui.Badge(status)
	switch status {
	case "paid":
		b.Variant(ui.Info)
	case "shipped":
		b.Variant(ui.Success)
	case "open":
		b.Variant(ui.Warning)
	case "canceled":
		b.Variant(ui.Danger)
	}
	return b
}

// link returns a router link styled as text.
func link(href, label string) ui.Component {
	return app.Link(href, ui.Text(label)).Class("ref-link")
}
