//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
	"github.com/soproui/sopro/ui/icons"
)

// The pages of package ui/admin: one for each block of an administrative
// shell.

func sidebarPage() ui.Component {
	drawer := reactive.NewSignal(false)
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
						).Label("Basic example").Current(path).OnNavigate(func(p string) { path.Set(p); drawer.Set(false) }),
					).Label("Basic example").MobileDrawer(drawer).Width(ui.Px(210)),
					ui.VBox(ui.Box(ui.Button("Menu").Icon(icons.Menu()).OnClick(func() { drawer.Set(true) })).HideFrom(ui.MD),
						ui.TextFunc(path, func(p string) string { return "The page at " + p })).Gap(12).Padding(16).Grow(1),
				).Height(ui.Px(260)).Overflow(ui.OverflowHidden),
				`
import (
    "github.com/soproui/sopro/reactive"
    "github.com/soproui/sopro/ui"
    "github.com/soproui/sopro/ui/admin"
    "github.com/soproui/sopro/ui/icons"
)

drawer := reactive.NewSignal(false)
path := reactive.NewSignal("/customers") // in an application: app.Path() and app.Navigate

ui.HBox(
    admin.Sidebar(
        admin.NavMenu(
            admin.NavItem("Dashboard", "/").Icon(icons.Home()),
            admin.NavItem("Customers", "/customers").Icon(icons.Users()),
        ).Current(path).OnNavigate(func(p string) { path.Set(p); drawer.Set(false) }),
    ).MobileDrawer(drawer).Width(ui.Px(210)),
    ui.VBox(ui.Box(ui.Button("Menu").Icon(icons.Menu()).OnClick(func() { drawer.Set(true) })).HideFrom(ui.MD),
    ui.TextFunc(path, func(p string) string { return "The page at " + p })).Gap(12).Padding(16).Grow(1),
)`),
			list(
				"`Sidebar` can be collapsed to icons, placed on the right, and becomes a drawer below 768px.",
				"Collapsed, the sidebar shows the top of the menu only: give each `NavGroup` and each `NavItem` there an icon, or its first letter is shown there. The items of a group appear in a panel beside the sidebar while the pointer or the focus is on the group; on a touch screen, a touch on the group shows them.",
				"`Sidebar(...).MobileDrawer(open).DrawerOnly()` exists only as a drawer: use it when the wide layout has its navigation elsewhere.",
			),
		),
		section("Collapsed to icons",
			example(sidebarCollapsed(), `
collapsed := ui.NewField(ui.NewForm(), "collapsed", true) // any reactive bool

admin.Sidebar(menu).Collapsed(collapsed).Width(ui.Px(200))`),
			prose("Collapsed, an item shows its icon and keeps its name for a screen reader and as a tooltip. Give the pointer or the focus to a group to see its items."),
		),
		section("On the right",
			example(sidebarRight(), `
ui.HBox(content, admin.Sidebar(menu).Right().Label("Details"))`),
			prose("`Right` moves the border and the side the drawer slides from. Where the sidebar sits is decided by its place among its siblings."),
		),
		section("With the brand and the user",
			example(sidebarBrand(), `
admin.Sidebar(
    ui.Text("Acme").Bold().Class("sopro-sidebar-hide"),
    menu,
    ui.Spacer(),
    admin.UserMenu("Ana Lima", ui.MenuItem("Sign out")).Up(),
)`),
			prose("A sidebar takes any children. The class `sopro-sidebar-hide` hides one of them while it is collapsed."),
		),
		sidebarColors(),
		sidebarHover(),
		section("One button for wide and narrow screens",
			example(sidebarToggle(), `
collapsed, drawer := reactive.NewSignal(false), reactive.NewSignal(false)

ui.Button("Menu").Icon(icons.Menu()).OnClick(admin.ToggleSidebar(collapsed, drawer))
admin.Sidebar(menu).Collapsed(collapsed).MobileDrawer(drawer)`),
			prose("On a wide screen the button collapses the sidebar; below 768px the sidebar is a drawer and the button opens it."),
		),
		section("Only a drawer",
			example(sidebarDrawerOnly(), `
open := reactive.NewSignal(false)

ui.Box(ui.Button("Open the navigation").OnClick(func() { open.Set(true) })).HideFrom(ui.MD)
admin.Sidebar(menu).MobileDrawer(open).DrawerOnly()`),
			prose("For a wide layout with its navigation elsewhere. The button of this example is shown below 768px only: make the window narrow to try it."),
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
		section("Keyboard and accessibility",
			list(
				"The sidebar is a named `aside`: give each one a `Label` that says what it holds.",
				"As a drawer it is a modal dialog: the focus moves in, Tab stays there, Escape or the backdrop close it.",
			),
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
		section("With navigation and the user",
			example(appBarFull(), `
admin.AppBar(
    ui.Text("Acme").Bold(),
    admin.NavMenu(admin.NavItem("Orders", "/orders"), admin.NavItem("Stock", "/stock")).Horizontal(),
    ui.Spacer(),
    admin.NotificationBell(unread),
    admin.UserMenu("Ana Lima", ui.MenuItem("Sign out")).AlignEnd(),
).Wrap()`),
			prose("An app bar is a row with every property of a layout, such as `Gap`, `Wrap` or `HideBelow`."),
		),
		section("Sticky",
			example(appBarSticky(), `
admin.AppBar(ui.Text("Orders").Bold()).Sticky()`),
			prose("The bar stays at the top while what is under it scrolls. Scroll the box above."),
		),
		section("The regions of a page",
			example(appBarRegions(), `
ui.VBox(
    admin.AppBar(ui.Text("Acme").Bold()),
    ui.Box(page).Padding(16), // in an application: admin.Content(page)
    admin.Footer(ui.Text("Version 1.4").Muted(), ui.Spacer(), ui.Text("Help").Muted()),
)`),
			prose("`Content` is the `main` region, which a page has only once, so it is not used in the examples of this page:"),
			code(`
ui.VBox(
    admin.SkipLink("Skip to content"),
    admin.AppBar(brand).Sticky(),
    admin.Content(
        admin.PageHeader("Orders").Description("Open and paid."),
        app.Outlet(),
    ),
    admin.Footer(ui.Text("Version 1.4")),
).MinHeight(ui.VH(100))`),
		),
		appBarBusy(),
		appBarPlayground(),
		section("Properties and methods",
			api("AppBar AppBarEl Content Footer PageHeader PageHeaderEl SkipLink"),
		),
		section("Keyboard and accessibility",
			prose("The bar is a `header` and the footer a `footer`. `SkipLink` lets the keyboard go past them to the content."),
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
		section("Groups, open and closed",
			example(navMenuGroups(), `
admin.NavMenu(
    admin.NavGroup("Sales", admin.NavItem("Orders", "/orders")).Icon(icons.Chart()),
    admin.NavGroup("Settings", admin.NavItem("Users", "/users")).Closed(),
).Label("Groups").Current(path).OnNavigate(path.Set)`),
		),
		section("Opened by the application",
			example(navMenuOpen(), `
open := reactive.NewSignal(false)

ui.Button("Open or close Stock").OnClick(func() { open.Set(!open.Get()) })
admin.NavMenu(
    admin.NavGroup("Stock", admin.NavItem("Products", "/products")).Open(open),
).Label("Stock")`),
		),
		section("In a row",
			example(navMenuRow(), `
admin.NavMenu(
    admin.NavItem("Orders", "/orders").Icon(icons.Wallet()),
    admin.NavItem("Stock", "/stock").Icon(icons.Folder()),
).Horizontal().Label("Areas").Current(path).OnNavigate(path.Set)`),
			prose("`Horizontal` is for a flat list of items, in an app bar. An address under the one of an item, such as `/orders/3`, marks it as holding the current page."),
		),
		navSizes(),
		navBottom(),
		navMenuPlayground(),
		section("Properties and methods",
			api("NavMenu BottomNav NavMenuEl NavItem NavItemEl NavAction NavActionEl NavGroup NavGroupEl"),
		),
		section("Events",
			events("NavMenuEl"),
		),
		section("Keyboard and accessibility",
			list(
				"Each item is a link and each group a button: Tab goes through them, Enter follows or opens.",
				"The current page has `aria-current`, a group says whether it is open with `aria-expanded`, and `Label` names the landmark.",
			),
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
		section("A level with no page",
			example(breadcrumbNoPage(), `
admin.Breadcrumb(
    admin.Crumb("Registry", ""),
    admin.Crumb("Products", "/products"),
    admin.Crumb("Keyboard", "/products/7"),
).Label("Trail of the product").OnNavigate(app.Navigate)`),
		),
		section("A long trail",
			example(breadcrumbLong(), `
admin.Breadcrumb(crumbs...).Label("A long trail")`),
			prose("A trail that does not fit goes on in the next line. `Label` is the name of the landmark, \"Breadcrumb\" by default."),
		),
		breadcrumbPlayground(),
		section("Properties and methods",
			api("Breadcrumb BreadcrumbEl Crumb"),
		),
		section("Events",
			events("BreadcrumbEl"),
		),
		section("Keyboard and accessibility",
			prose("The trail is a named `nav` with an ordered list. Each step with an address is a link; the last one has `aria-current` and is not."),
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
		section("The count",
			example(bellCounts(), `
admin.NotificationBell(reactive.NewSignal(0))   // no badge
admin.NotificationBell(reactive.NewSignal(7))
admin.NotificationBell(reactive.NewSignal(42))
admin.NotificationBell(reactive.NewSignal(250)) // "99+"`),
		),
		section("The name in another language",
			example(bellLabel(), `
admin.NotificationBell(unread).Label(func(n int) string {
    return "Avisos: " + strconv.Itoa(n) + " não lidos"
})`),
			prose("The bell has no text: `Label` produces its accessible name and tooltip from the count."),
		),
		section("Opening the list of notifications",
			example(bellDrawer(), `
open := reactive.NewSignal(false)

admin.NotificationBell(unread).OnClick(func() { open.Set(true) })
ui.Drawer(open, "Notifications",
    ui.Text("The invoice 1042 was paid."),
).Footer(ui.Button("Mark all as read").OnClick(func() { unread.Set(0) }))`),
			prose("The bell only reports the click: the list is a drawer, a popover or a page of the application."),
		),
		bellPlayground(),
		section("Properties and methods",
			api("NotificationBell BellEl"),
		),
		section("Events",
			events("BellEl"),
		),
		section("Keyboard and accessibility",
			prose("It is a button whose name says how many are unread. The badge is hidden from a screen reader, and a change of the count is not announced by itself."),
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
		section("A picture",
			example(userMenuPicture(), `
admin.UserMenu("Ana Lima", ui.MenuItem("Sign out")).
    Image(photo) // the address of a picture; call it before the other options`),
			prose("The initials stay under the picture and show when it fails to load."),
		),
		section("Where the menu opens",
			example(userMenuPlaced(), `
admin.UserMenu("Ana Lima", items...).AlignEnd() // at the end of a bar
admin.UserMenu("Ana Lima", items...).Up()       // at the bottom of a sidebar`),
		),
		section("The name of the button and a class",
			example(userMenuNamed(), `
admin.UserMenu("Ana Lima", items...).Label("Account of Ana Lima").Class("account")

admin.UserMenu("Ana Lima", items...).Outlined()          // with a border
admin.UserMenu("Ana Lima", items...).Variant(ui.Primary) // as the main button`),
		),
		userMenuPlayground(),
		section("Properties and methods",
			api("UserMenu UserMenuEl"),
		),
		section("Keyboard and accessibility",
			prose("It behaves as a `Dropdown`: Enter or Space opens the menu, the arrows move and Escape closes it."),
		),
		section("Related components",
			related("dropdown", "app-bar", "notification-bell"),
		),
	)
}

// ---- Sidebar ----

// sidebarMenu is the menu of the examples of the sidebar, with the line
// that says which page it is at.
func sidebarMenu(label string) (*admin.NavMenuEl, ui.Component) {
	path := reactive.NewSignal("/orders")
	menu := admin.NavMenu(
		admin.NavItem("Orders", "/orders").Icon(icons.Wallet()),
		admin.NavGroup("Registry",
			admin.NavItem("Customers", "/customers"),
			admin.NavItem("Products", "/products"),
		).Icon(icons.Folder()),
	).Label(label).Current(path).OnNavigate(path.Set)
	return menu, ui.Box(ui.TextFunc(path, func(p string) string { return "The page at " + p })).Padding(16).Grow(1)
}

func sidebarCollapsed() ui.Component {
	collapsed := ui.NewField(ui.NewForm(), "collapsed", true)
	menu, content := sidebarMenu("Collapsed example")
	return ui.VBox(
		ui.Switch(collapsed).Label("Collapsed"),
		ui.HBox(
			admin.Sidebar(menu).Collapsed(collapsed).Width(ui.Px(200)).Label("Collapsed example"),
			content,
		).Class("doc-shell"),
	).Gap(12)
}

func sidebarRight() ui.Component {
	menu, content := sidebarMenu("Details example")
	return ui.HBox(content, admin.Sidebar(menu).Right().Label("Details").Width(ui.Px(200))).Class("doc-shell")
}

func sidebarBrand() ui.Component {
	menu, content := sidebarMenu("Brand example")
	return ui.HBox(
		admin.Sidebar(
			ui.Text("Acme").Bold().Class("sopro-sidebar-hide"),
			menu,
			ui.Spacer(),
			admin.UserMenu("Ana Lima", ui.MenuItem("Sign out")).Up(),
		).Label("Brand example").Width(ui.Px(200)),
		content,
	).Class("doc-shell")
}

func sidebarToggle() ui.Component {
	collapsed, drawer := reactive.NewSignal(false), reactive.NewSignal(false)
	menu, content := sidebarMenu("Toggled example")
	return ui.VBox(
		ui.Box(ui.Button("Menu").Icon(icons.Menu()).OnClick(admin.ToggleSidebar(collapsed, drawer))),
		// Not the class of the other examples: on a phone the sidebar is a
		// drawer over the whole window.
		ui.HBox(
			admin.Sidebar(menu).Collapsed(collapsed).MobileDrawer(drawer).Label("Toggled example").Width(ui.Px(200)),
			content,
		).Height(ui.Px(260)).Overflow(ui.OverflowHidden),
	).Gap(12)
}

func sidebarDrawerOnly() ui.Component {
	open := reactive.NewSignal(false)
	menu, _ := sidebarMenu("Drawer example")
	return ui.VBox(
		ui.Box(ui.Button("Open the navigation").OnClick(func() { open.Set(true) })).HideFrom(ui.MD),
		ui.Box(ui.Text("On a screen this wide there is nothing to open.").Muted()).HideBelow(ui.MD),
		admin.Sidebar(menu).MobileDrawer(open).DrawerOnly().Label("Drawer example"),
	).Gap(12)
}

// ---- AppBar ----

func appBarFull() ui.Component {
	path := reactive.NewSignal("/orders")
	return admin.AppBar(
		ui.Text("Acme").Bold(),
		admin.NavMenu(
			admin.NavItem("Orders", "/orders"),
			admin.NavItem("Stock", "/stock"),
		).Horizontal().Label("Areas of the example").Current(path).OnNavigate(path.Set),
		ui.Spacer(),
		admin.NotificationBell(reactive.NewSignal(2)),
		admin.UserMenu("Ana Lima", ui.MenuItem("Sign out")).AlignEnd(),
	).Wrap()
}

func appBarSticky() ui.Component {
	rows := []ui.Component{admin.AppBar(ui.Text("Orders").Bold()).Sticky()}
	for i := 1; i <= 15; i++ {
		rows = append(rows, ui.Box(ui.Text("Order "+strconv.Itoa(1000+i))).Padding(8))
	}
	// Its own stacking context: the bar stays under the one of this tutor.
	return ui.VBox(rows...).MaxHeight(ui.Px(220)).Overflow(ui.OverflowAuto).
		Style("position", "relative").Style("z-index", "0").Attr("tabindex", "0")
}

func appBarRegions() ui.Component {
	return ui.VBox(
		admin.AppBar(ui.Text("Acme").Bold()),
		ui.Box(ui.Text("The page.")).Padding(16),
		admin.Footer(ui.Text("Version 1.4").Muted(), ui.Spacer(), ui.Text("Help").Muted()),
	)
}

type appBarPlayState struct{ nav, bell, user, footer bool }

func appBarPlayground() ui.Component {
	k := newKnobs()
	nav := k.flag("Navigation", true)
	bell := k.flag("Bell", true)
	user := k.flag("User menu", true)
	footer := k.flag("Footer", false)
	path := reactive.NewSignal("/orders")
	return section("Playground",
		playground("app-bar-play", k,
			func() appBarPlayState { return appBarPlayState{nav.Get(), bell.Get(), user.Get(), footer.Get()} },
			func(s appBarPlayState) ui.Component {
				parts := []ui.Component{ui.Text("Acme").Bold()}
				if s.nav {
					parts = append(parts, admin.NavMenu(
						admin.NavItem("Orders", "/orders"),
						admin.NavItem("Stock", "/stock"),
					).Horizontal().Label("Playground areas").Current(path).OnNavigate(path.Set))
				}
				parts = append(parts, ui.Spacer())
				if s.bell {
					parts = append(parts, admin.NotificationBell(reactive.NewSignal(3)))
				}
				if s.user {
					parts = append(parts, admin.UserMenu("Ana Lima", ui.MenuItem("Sign out")).AlignEnd())
				}
				out := []ui.Component{admin.AppBar(parts...).Wrap(), ui.Box(ui.Text("The page.")).Padding(16)}
				if s.footer {
					out = append(out, admin.Footer(ui.Text("Version 1.4").Muted()))
				}
				return ui.VBox(out...)
			},
			func(s appBarPlayState) string {
				return lines(
					"admin.AppBar(",
					`    ui.Text("Acme").Bold(),`,
					when(s.nav, `    admin.NavMenu(items...).Horizontal(),`),
					"    ui.Spacer(),",
					when(s.bell, "    admin.NotificationBell(unread),"),
					when(s.user, `    admin.UserMenu("Ana Lima", ui.MenuItem("Sign out")).AlignEnd(),`),
					").Wrap()",
					when(s.footer, ` `+"\n"+`admin.Footer(ui.Text("Version 1.4").Muted())`),
				)
			}),
	)
}

// ---- NavMenu ----

func navMenuGroups() ui.Component {
	path := reactive.NewSignal("/orders")
	return ui.Box(admin.NavMenu(
		admin.NavGroup("Sales", admin.NavItem("Orders", "/orders")).Icon(icons.Chart()),
		admin.NavGroup("Settings", admin.NavItem("Users", "/users")).Closed(),
	).Label("Groups").Current(path).OnNavigate(path.Set)).MaxWidth(ui.Px(240))
}

func navMenuOpen() ui.Component {
	open := reactive.NewSignal(false)
	path := reactive.NewSignal("/")
	return ui.VBox(
		ui.Box(ui.Button("Open or close Stock").OnClick(func() { open.Set(!open.Get()) })),
		admin.NavMenu(
			admin.NavGroup("Stock", admin.NavItem("Products", "/products")).Open(open),
		).Label("Stock").Current(path).OnNavigate(path.Set),
	).Gap(8).MaxWidth(ui.Px(240))
}

func navMenuRow() ui.Component {
	path := reactive.NewSignal("/orders/3")
	return admin.NavMenu(
		admin.NavItem("Orders", "/orders").Icon(icons.Wallet()),
		admin.NavItem("Stock", "/stock").Icon(icons.Folder()),
	).Horizontal().Label("Areas").Current(path).OnNavigate(path.Set)
}

type navMenuPlayState struct {
	layout               string
	icons, group, closed bool
}

func navMenuPlayground() ui.Component {
	k := newKnobs()
	layout := k.pick("Layout", "Column", "Row")
	withIcons := k.flag("Icons", true)
	group := k.flag("A group", true)
	k.only(layout, "Column")
	closed := k.flag("Group closed", false)
	k.only(layout, "Column")
	path := reactive.NewSignal("/orders")
	return section("Playground",
		playground("nav-menu-play", k,
			func() navMenuPlayState {
				return navMenuPlayState{layout.Get(), withIcons.Get(), group.Get(), closed.Get()}
			},
			func(s navMenuPlayState) ui.Component {
				orders := admin.NavItem("Orders", "/orders")
				stock := admin.NavItem("Stock", "/stock")
				if s.icons {
					orders.Icon(icons.Wallet())
					stock.Icon(icons.Folder())
				}
				items := []ui.Component{orders, stock}
				if s.group && s.layout == "Column" {
					g := admin.NavGroup("Registry", admin.NavItem("Customers", "/customers"))
					if s.icons {
						g.Icon(icons.Users())
					}
					if s.closed {
						g.Closed()
					}
					items = append(items, g)
				}
				m := admin.NavMenu(items...).Label("Playground menu").Current(path).OnNavigate(path.Set)
				if s.layout == "Row" {
					return m.Horizontal()
				}
				return ui.Box(m).MaxWidth(ui.Px(240))
			},
			func(s navMenuPlayState) string {
				icon := func(name string) string { return when(s.icons, ".Icon(icons."+name+"())") }
				grouped := s.group && s.layout == "Column"
				return lines(
					"admin.NavMenu(",
					`    admin.NavItem("Orders", "/orders")`+icon("Wallet")+",",
					`    admin.NavItem("Stock", "/stock")`+icon("Folder")+",",
					when(grouped, `    admin.NavGroup("Registry", admin.NavItem("Customers", "/customers"))`+icon("Users")+when(s.closed, ".Closed()")+","),
					").Current(app.Path()).OnNavigate(app.Navigate)"+when(s.layout == "Row", ".Horizontal()"),
				)
			}),
	)
}

// ---- Breadcrumb ----

func breadcrumbNoPage() ui.Component {
	return admin.Breadcrumb(
		admin.Crumb("Registry", ""),
		admin.Crumb("Products", "/products"),
		admin.Crumb("Keyboard", "/products/7"),
	).Label("Trail of the product").OnNavigate(func(string) {})
}

func breadcrumbLong() ui.Component {
	return ui.Box(admin.Breadcrumb(
		admin.Crumb("Administration of the company", "/a"),
		admin.Crumb("Finance and accounting", "/a/b"),
		admin.Crumb("Accounts payable to suppliers", "/a/b/c"),
		admin.Crumb("Invoices waiting for approval", "/a/b/c/d"),
		admin.Crumb("Invoice 2026-000123", "/a/b/c/d/e"),
	).Label("A long trail").OnNavigate(func(string) {}))
}

type crumbPlayState struct {
	levels  string
	noFirst bool
}

func breadcrumbPlayground() ui.Component {
	k := newKnobs()
	levels := k.pick("Levels", "3", "2", "4")
	noFirst := k.flag("First level without a page", false)
	return section("Playground",
		playground("breadcrumb-play", k,
			func() crumbPlayState { return crumbPlayState{levels.Get(), noFirst.Get()} },
			func(s crumbPlayState) ui.Component {
				all := []admin.CrumbEl{
					admin.Crumb("Sales", "/sales"), admin.Crumb("Orders", "/sales/orders"),
					admin.Crumb("Order 1042", "/sales/orders/1042"), admin.Crumb("Items", "/sales/orders/1042/items"),
				}
				if s.noFirst {
					all[0] = admin.Crumb("Sales", "")
				}
				n := 3
				switch s.levels {
				case "2":
					n = 2
				case "4":
					n = 4
				}
				return admin.Breadcrumb(all[:n]...).Label("Playground trail").OnNavigate(func(string) {})
			},
			func(s crumbPlayState) string {
				first := `    admin.Crumb("Sales", "/sales"),`
				if s.noFirst {
					first = `    admin.Crumb("Sales", ""),`
				}
				return lines(
					"admin.Breadcrumb(",
					first,
					`    admin.Crumb("Orders", "/sales/orders"),`,
					when(s.levels != "2", `    admin.Crumb("Order 1042", "/sales/orders/1042"),`),
					when(s.levels == "4", `    admin.Crumb("Items", "/sales/orders/1042/items"),`),
					").OnNavigate(app.Navigate)",
				)
			}),
	)
}

// ---- NotificationBell ----

func bellCounts() ui.Component {
	return ui.HBox(
		admin.NotificationBell(reactive.NewSignal(0)),
		admin.NotificationBell(reactive.NewSignal(7)),
		admin.NotificationBell(reactive.NewSignal(42)),
		admin.NotificationBell(reactive.NewSignal(250)),
	).Gap(24).Padding(8)
}

func bellLabel() ui.Component {
	return ui.Box(admin.NotificationBell(reactive.NewSignal(4)).Label(func(n int) string {
		return "Avisos: " + strconv.Itoa(n) + " não lidos"
	})).Padding(8)
}

func bellDrawer() ui.Component {
	open := reactive.NewSignal(false)
	unread := reactive.NewSignal(2)
	return ui.Box(
		admin.NotificationBell(unread).OnClick(func() { open.Set(true) }),
		ui.Drawer(open, "Notifications",
			ui.Text("The invoice 1042 was paid."),
		).Footer(ui.Button("Mark all as read").OnClick(func() { unread.Set(0) })),
	).Padding(8)
}

type bellPlayState struct {
	count      string
	portuguese bool
}

func bellPlayground() ui.Component {
	k := newKnobs()
	count := k.pick("Unread", "3", "0", "42", "150")
	portuguese := k.flag("Name in Portuguese", false)
	return section("Playground",
		playground("bell-play", k,
			func() bellPlayState { return bellPlayState{count.Get(), portuguese.Get()} },
			func(s bellPlayState) ui.Component {
				n, _ := strconv.Atoi(s.count)
				b := admin.NotificationBell(reactive.NewSignal(n))
				if s.portuguese {
					b.Label(func(n int) string { return "Avisos: " + strconv.Itoa(n) + " não lidos" })
				}
				return ui.Box(b).Padding(8)
			},
			func(s bellPlayState) string {
				return lines(
					"unread := reactive.NewSignal("+s.count+")",
					" ",
					"admin.NotificationBell(unread)"+when(s.portuguese, ".Label(portugueseName)"),
				)
			}),
	)
}

// ---- UserMenu ----

// userPhoto is a picture drawn in the address itself.
const userPhoto = "data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 32 32'%3E%3Crect width='32' height='32' fill='%23334155'/%3E%3Ccircle cx='16' cy='12' r='6' fill='%23e2e8f0'/%3E%3Cpath d='M4 32a12 11 0 0 1 24 0z' fill='%23e2e8f0'/%3E%3C/svg%3E"

// userItems are the items of the menus of the examples.
func userItems() []ui.Component {
	return []ui.Component{
		ui.MenuItem("Profile").Icon(icons.User()),
		ui.MenuSeparator(),
		ui.MenuItem("Sign out"),
	}
}

func userMenuPicture() ui.Component {
	return ui.Box(admin.UserMenu("Ana Lima", ui.MenuItem("Sign out")).Image(userPhoto))
}

func userMenuPlaced() ui.Component {
	return ui.HBox(
		admin.UserMenu("Ana Lima", userItems()...).AlignEnd(),
		admin.UserMenu("Bruno Souza", userItems()...).Up(),
	).Gap(12).Wrap().Justify(ui.JustifyBetween)
}

func userMenuNamed() ui.Component {
	return ui.Box(admin.UserMenu("Ana Lima", userItems()...).Label("Account of Ana Lima").Class("doc-wide"))
}

type userMenuPlayState struct {
	name                 string
	picture, end, upward bool
}

func userMenuPlayground() ui.Component {
	k := newKnobs()
	name := k.text("Name", "Maria Fernanda de Albuquerque")
	picture := k.flag("Picture", false)
	end := k.flag("Align to the end", false)
	upward := k.flag("Open upward", false)
	return section("Playground",
		playground("user-menu-play", k,
			func() userMenuPlayState {
				return userMenuPlayState{name.Get(), picture.Get(), end.Get(), upward.Get()}
			},
			func(s userMenuPlayState) ui.Component {
				m := admin.UserMenu(s.name, userItems()...)
				if s.picture {
					m.Image(userPhoto)
				}
				if s.end {
					m.AlignEnd()
				}
				if s.upward {
					m.Up()
				}
				return ui.HBox(m).Justify(ui.JustifyCenter).Padding(24)
			},
			func(s userMenuPlayState) string {
				calls := when(s.picture, ".Image(photo)") + when(s.end, ".AlignEnd()") + when(s.upward, ".Up()")
				return `admin.UserMenu("` + s.name + `", items...)` + calls
			}),
	)
}
