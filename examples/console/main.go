//go:build js && wasm

// Command console is an administrative application for an invented
// directory and file server: a dashboard, a directory with its tree and
// properties, files and permissions, shares and the server with its log.
// The data is in memory, so there is no API to run:
//
//	sopro dev ./examples/console
package main

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/router"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
	"github.com/soproui/sopro/ui/icons"
)

var (
	app       *router.Router
	toasts    = ui.NewToaster()
	collapsed = reactive.NewSignal(false)
	drawer    = reactive.NewSignal(false)
	palette   = reactive.NewSignal(false)
	dark      = reactive.NewSignal(false)
	// restarting asks before the server is restarted, from its screen or
	// from the palette.
	restarting = reactive.NewSignal(false)
)

func testID(id string) (string, string) { return "data-testid", id }

// pages are the screens, in the order of the menu.
var pages = []struct {
	path, title string
	icon        func() ui.Component
}{
	{"/", "Dashboard", func() ui.Component { return icons.Home() }},
	{"/directory", "Directory", func() ui.Component { return icons.Users() }},
	{"/files", "Files", func() ui.Component { return icons.File() }},
	{"/shares", "Shares", func() ui.Component { return icons.Folder() }},
	{"/server", "Server", func() ui.Component { return icons.Grid() }},
}

func title(path string) string {
	for _, p := range pages {
		if p.path == path {
			return p.title
		}
	}
	return "Not found"
}

func navigate(href string) {
	drawer.Set(false)
	app.Navigate(href)
}

func navItem(i int) core.Component {
	p := pages[i]
	return admin.NavItem(p.title, p.path).Icon(p.icon())
}

func sidebar() ui.Component {
	brand := ui.HBox(icons.Drop(), ui.Text("Sopro Console").Bold().Class("sopro-sidebar-hide")).
		Gap(10).Align(ui.AlignCenter)
	menu := admin.NavMenu(
		navItem(0),
		admin.NavGroup("Domain", navItem(1)).Icon(icons.Users()),
		admin.NavGroup("Storage", navItem(2), navItem(3)).Icon(icons.Folder()),
		admin.NavGroup("System", navItem(4)).Icon(icons.Grid()),
	).Current(app.Path()).OnNavigate(navigate)
	return admin.Sidebar(brand, menu).Collapsed(collapsed).MobileDrawer(drawer)
}

func topBar() ui.Component {
	scheme := func() {
		dark.Set(!dark.Get())
		if dark.Get() {
			ui.SetScheme(ui.Dark)
		} else {
			ui.SetScheme(ui.Light)
		}
	}
	return admin.AppBar(
		ui.IconButton(icons.Menu()).Label("Toggle menu").Variant(ui.Ghost).Attr(testID("menu-button")).
			OnClick(admin.ToggleSidebar(collapsed, drawer)),
		core.Switch(app.Path(), func(path string) ui.Component {
			return admin.Breadcrumb(admin.Crumb("directory.example", "/"), admin.Crumb(title(path), path)).OnNavigate(navigate)
		}),
		ui.Spacer(),
		ui.IconButton(icons.Search()).Label("Search or run a command").Variant(ui.Ghost).Attr(testID("search")).
			OnClick(func() { palette.Set(true) }),
		ui.IconButton(core.Switch(dark, func(on bool) ui.Component {
			if on {
				return icons.Sun()
			}
			return icons.Moon()
		})).Label("Switch the color scheme").Variant(ui.Ghost).OnClick(scheme),
		admin.UserMenu("Sam Reyes",
			ui.MenuItem("Sign out").Icon(icons.Close()).OnClick(func() { toasts.Info("There is no session to end here") }),
		).AlignEnd(),
	).Sticky()
}

func commands() []ui.Command {
	out := make([]ui.Command, 0, len(pages)+1)
	for _, p := range pages {
		out = append(out, ui.Command{Label: p.title, Group: "Go to", Icon: p.icon(), Run: func() { navigate(p.path) }})
	}
	return append(out, ui.Command{Label: "Restart the server…", Group: "Run", Icon: icons.Clock(), Run: func() {
		navigate("/server")
		restarting.Set(true)
	}})
}

func shell() ui.Component {
	return ui.Box(
		admin.SkipLink("Skip to content"),
		ui.HBox(
			sidebar(),
			ui.VBox(topBar(), admin.Content(app.Outlet())).Grow(1).MinWidth(ui.Px(0)),
		).MinHeight(ui.VH(100)),
		ui.CommandPalette(palette, "Search or run a command", commands()...),
		ui.Shortcut("Mod+K", func() { palette.Set(true) }),
		toasts.View(),
	)
}

// heading is the title of a screen, with what goes on its right.
func heading(text string, actions ...ui.Component) ui.Component {
	row := []ui.Component{ui.Heading(text).Level(1).Attr(testID("page-title")), ui.Spacer()}
	return ui.HBox(append(row, actions...)...).Gap(8).Wrap().Align(ui.AlignCenter)
}

func itoa(n int) string { return strconv.Itoa(n) }

func main() {
	root, ok := dom.Query("#app")
	if !ok {
		panic("console: #app not found")
	}
	page := func(c func() ui.Component) func(router.Params) core.Component {
		return func(router.Params) core.Component { return c() }
	}
	app = router.New(
		router.Route("/", page(dashboardPage)),
		router.Route("/directory", page(directoryPage)),
		router.Route("/files", page(filesPage)),
		router.Route("/shares", page(sharesPage)),
		router.Route("/server", page(serverPage)),
		router.NotFound(page(func() ui.Component {
			return ui.VBox(heading("Not found"), ui.EmptyState("No such screen", "Choose one in the menu.")).Gap(16)
		})),
	)
	start(reactive.NewScope())
	core.Mount(root, shell())
	select {} // keep the program alive to receive events
}
