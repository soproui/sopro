//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
	"github.com/soproui/sopro/ui/icons"
)

// The pages of package ui/admin: one for each block of an administrative
// shell.

func sidebarPage() ui.Component {
	path := reactive.NewSignal("/customers")
	return component("Sidebar",
		"A vertical region for the navigation of an application, which collapses to icons and becomes a drawer on a phone.",
		section("Basic usage",
			example(
				ui.HBox(
					admin.Sidebar(
						admin.NavMenu(
							admin.NavItem("Dashboard", "/").Icon(icons.Home()),
							admin.NavItem("Customers", "/customers").Icon(icons.Users()),
						).Label("Basic example").Current(path).OnNavigate(path.Set),
					).Label("Basic example").Width(ui.Px(190)),
					ui.Box(ui.TextFunc(path, func(p string) string { return "The page at " + p })).Padding(16).Grow(1),
				).Class("doc-shell"),
				`
import (
    "github.com/soproui/sopro/reactive"
    "github.com/soproui/sopro/ui"
    "github.com/soproui/sopro/ui/admin"
    "github.com/soproui/sopro/ui/icons"
)

path := reactive.NewSignal("/customers") // in an application: app.Path() and app.Navigate

ui.HBox(
    admin.Sidebar(
        admin.NavMenu(
            admin.NavItem("Dashboard", "/").Icon(icons.Home()),
            admin.NavItem("Customers", "/customers").Icon(icons.Users()),
        ).Current(path).OnNavigate(path.Set),
    ).Width(ui.Px(190)),
    ui.Box(ui.TextFunc(path, func(p string) string { return "The page at " + p })).Padding(16).Grow(1),
)`),
			list(
				"`Sidebar` can be collapsed to icons, placed on the right, and becomes a drawer below 768px.",
				"Collapsed, the sidebar shows the top of the menu only: give each `NavGroup` and each `NavItem` there an icon, or its first letter is shown. The items of a group appear in a panel beside the sidebar while the pointer or the focus is on the group; on a touch screen, a touch on the group shows them.",
				"`Sidebar(...).MobileDrawer(open).DrawerOnly()` exists only as a drawer: use it when the wide layout has its navigation elsewhere.",
			),
		),
		adminPlayground(),
		section("Composition, not a template",
			prose("There is no layout component to configure. A shell is assembled with the same `HBox` and `VBox` used everywhere else, so moving the sidebar to the right or the user menu to the top bar is a matter of moving a line. This site's own shell is:"),
			code(`
ui.Box(
    admin.SkipLink("Skip to content"),
    ui.HBox(
        admin.Sidebar(brand, admin.NavMenu(items...).Current(app.Path()).OnNavigate(navigate)).
            Collapsed(collapsed).MobileDrawer(drawer),
        ui.VBox(
            admin.AppBar(menuButton, ui.Spacer(), schemeButton).Sticky(),
            admin.Content(app.Outlet()),
        ).Grow(1),
    ).MinHeight(ui.VH(100)),
)`),
			prose("To swap one arrangement for another by viewport width, any container takes `HideBelow(ui.MD)` or `HideFrom(ui.MD)`. It is CSS only: nothing runs when the window is resized. The reference application in `examples/reference` uses these pieces to offer three layouts of the same pages."),
		),
		section("Properties and methods",
			api("Sidebar SidebarEl ToggleSidebar"),
		),
		section("Related components",
			prose("Independent blocks for administrative shells: sidebar, app bar, navigation, breadcrumb, user menu and notification bell."),
			related("app-bar", "nav-menu", "breadcrumb", "user-menu", "notification-bell", "workspace"),
		),
	)
}

func appBarPage() ui.Component {
	return component("AppBar",
		"A horizontal bar for the top of an application: the brand, the navigation or the title, and what belongs to the user.",
		section("Basic usage",
			example(
				admin.AppBar(ui.Text("Acme").Bold(), ui.Spacer(), ui.Avatar("Ana Lima").Size(ui.Small)),
				`
import (
    "github.com/soproui/sopro/ui"
    "github.com/soproui/sopro/ui/admin"
)

admin.AppBar(ui.Text("Acme").Bold(), ui.Spacer(), ui.Avatar("Ana Lima").Size(ui.Small))`),
			list(
				"`PageHeader(title, actions...)` is the level-1 heading of a page with its actions; `Footer` is a row for the end of the page.",
			),
		),
		section("Properties and methods",
			api("AppBar AppBarEl Content Footer PageHeader PageHeaderEl SkipLink"),
		),
		section("Related components",
			related("sidebar", "nav-menu", "user-menu", "notification-bell"),
		),
	)
}

func navMenuPage() ui.Component {
	path := reactive.NewSignal("/customers")
	return component("NavMenu",
		"The navigation of an application: links and groups of links, with the one of the current page marked.",
		section("Basic usage",
			example(
				ui.HBox(
					admin.Sidebar(
						admin.NavMenu(
							admin.NavItem("Dashboard", "/").Icon(icons.Home()),
							admin.NavGroup("Sales",
								admin.NavItem("Customers", "/customers"),
								admin.NavItem("Reports", "/reports"),
							).Icon(icons.Chart()),
						).Label("Basic example").Current(path).OnNavigate(path.Set),
					).Label("Basic example").Width(ui.Px(190)),
					ui.Box(ui.TextFunc(path, func(p string) string { return "The page at " + p })).Padding(16).Grow(1),
				).Class("doc-shell"),
				`
import (
    "github.com/soproui/sopro/reactive"
    "github.com/soproui/sopro/ui"
    "github.com/soproui/sopro/ui/admin"
    "github.com/soproui/sopro/ui/icons"
)

path := reactive.NewSignal("/customers") // in an application: app.Path() and app.Navigate

ui.HBox(
    admin.Sidebar(
        admin.NavMenu(
            admin.NavItem("Dashboard", "/").Icon(icons.Home()),
            admin.NavGroup("Sales",
                admin.NavItem("Customers", "/customers"),
                admin.NavItem("Reports", "/reports"),
            ).Icon(icons.Chart()),
        ).Current(path).OnNavigate(path.Set),
    ).Width(ui.Px(190)),
    ui.Box(ui.TextFunc(path, func(p string) string { return "The page at " + p })).Padding(16).Grow(1),
)`),
			list(
				"`NavMenu` marks the current page with `aria-current`, following a reactive path such as the router's.",
				"`NavGroup` is a collapsible section; `UserMenu` is an avatar that opens a menu.",
				"`NavGroup(...).Open(signal)` keeps whether the group is open in a signal of yours: to open the group of the current page, or to remember what the user opened. The menu of this site does both.",
				"`NavMenu(...).Horizontal()` lays a flat list of items in a row, for navigation in the app bar.",
			),
		),
		section("Properties and methods",
			api("NavMenu NavMenuEl NavItem NavItemEl NavGroup NavGroupEl"),
		),
		section("Events",
			events("NavMenuEl"),
		),
		section("Related components",
			related("sidebar", "app-bar", "breadcrumb"),
		),
	)
}

func breadcrumbPage() ui.Component {
	return component("Breadcrumb",
		"The trail of pages that leads to the current one.",
		section("Basic usage",
			example(
				admin.Breadcrumb(admin.Crumb("Dashboard", "/"), admin.Crumb("Customers", "/customers"), admin.Crumb("Ana Lima", "/customers/1")).
					Label("Example trail").OnNavigate(func(string) {}),
				`
import "github.com/soproui/sopro/ui/admin"

admin.Breadcrumb(
    admin.Crumb("Dashboard", "/"),
    admin.Crumb("Customers", "/customers"),
    admin.Crumb("Ana Lima", "/customers/1"),
).OnNavigate(app.Navigate) // app is the router.Router of the application`),
			list(
				"A step of a `Breadcrumb` with no address, `admin.Crumb(\"Data\", \"\")`, is shown as text: a level that has no page.",
			),
		),
		section("Properties and methods",
			api("Breadcrumb BreadcrumbEl Crumb"),
		),
		section("Events",
			events("BreadcrumbEl"),
		),
		section("Related components",
			related("nav-menu", "app-bar"),
		),
	)
}

func notificationBellPage() ui.Component {
	unread := reactive.NewSignal(3)
	return component("NotificationBell",
		"A bell with the number of unread notifications, hidden at zero.",
		section("Basic usage",
			example(
				ui.HBox(
					admin.NotificationBell(unread).OnClick(func() { unread.Set(0) }),
					ui.Button("Add notification").Size(ui.Small).OnClick(func() { unread.Set(unread.Get() + 1) }),
				).Gap(12).Align(ui.AlignCenter),
				`
import (
    "github.com/soproui/sopro/reactive"
    "github.com/soproui/sopro/ui"
    "github.com/soproui/sopro/ui/admin"
)

unread := reactive.NewSignal(3)

admin.NotificationBell(unread).OnClick(func() { unread.Set(0) })
ui.Button("Add notification").Size(ui.Small).OnClick(func() { unread.Set(unread.Get() + 1) })`),
		),
		section("Properties and methods",
			api("NotificationBell BellEl"),
		),
		section("Events",
			events("BellEl"),
		),
		section("Related components",
			related("app-bar", "user-menu"),
		),
	)
}

func userMenuPage() ui.Component {
	last := reactive.NewSignal("nothing yet")
	return component("UserMenu",
		"The avatar and the name of the user, as a button that opens a menu.",
		section("Basic usage",
			example(
				ui.HBox(
					admin.UserMenu("Ana Lima",
						ui.MenuItem("Profile").OnClick(func() { last.Set("Profile") }),
						ui.MenuItem("Sign out").OnClick(func() { last.Set("Sign out") }),
					),
					ui.TextFunc(last, func(s string) string { return "Last action: " + s }).Muted(),
				).Gap(12).Align(ui.AlignCenter),
				`
import (
    "github.com/soproui/sopro/reactive"
    "github.com/soproui/sopro/ui"
    "github.com/soproui/sopro/ui/admin"
)

last := reactive.NewSignal("nothing yet")

admin.UserMenu("Ana Lima",
    ui.MenuItem("Profile").OnClick(func() { last.Set("Profile") }),
    ui.MenuItem("Sign out").OnClick(func() { last.Set("Sign out") }),
)
ui.TextFunc(last, func(s string) string { return "Last action: " + s }).Muted()`),
		),
		section("Properties and methods",
			api("UserMenu UserMenuEl"),
		),
		section("Related components",
			related("dropdown", "app-bar", "notification-bell"),
		),
	)
}
