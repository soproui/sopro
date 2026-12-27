//go:build js && wasm

// Command admin is the M2 demonstration: one application shown in three
// administrative layouts that differ only in how the same public components
// are composed, with the theme changed at runtime through design tokens.
package main

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
	"github.com/soproui/sopro/ui/icons"
)

// Application state. It outlives the layouts: switching layout remounts the
// shell, not the data.
var (
	path      = reactive.NewSignal("/")
	layout    = reactive.NewSignal(1)
	collapsed = reactive.NewSignal(false)
	drawer    = reactive.NewSignal(false)
	unread    = reactive.NewSignal(3)
	dialog    = reactive.NewSignal(false)
	compact   = reactive.NewSignal(true) // layout 2 is always compact
)

var titles = map[string]string{
	"/":          "Dashboard",
	"/customers": "Customers",
	"/revenue":   "Revenue",
	"/expenses":  "Expenses",
	"/profile":   "Profile",
}

func navigate(href string) {
	reactive.Batch(func() {
		path.Set(href)
		drawer.Set(false)
	})
}

func testID(id string) (string, string) { return "data-testid", id }

// ---- Shared pieces, placed differently by each layout ----

func brand() ui.Component {
	return ui.HBox(
		ui.Box(ui.Text("S").Bold()).
			Style("display", "grid").Style("place-items", "center").
			Style("width", "var(--sopro-control-height)").Style("height", "var(--sopro-control-height)").
			Style("flex", "none").Style("border-radius", "var(--sopro-radius-md)").
			Style("background", "var(--sopro-primary)").Style("color", "var(--sopro-primary-foreground)"),
		ui.Text("Sopro Admin").Bold().Class("sopro-sidebar-hide"),
	).Gap(10).Align(ui.AlignCenter)
}

func navMenu() ui.Component {
	return admin.NavMenu(
		admin.NavItem("Dashboard", "/").Icon(icons.Home()),
		admin.NavItem("Customers", "/customers").Icon(icons.User()),
		admin.NavGroup("Finance",
			admin.NavItem("Revenue", "/revenue").Icon(icons.Chart()),
			admin.NavItem("Expenses", "/expenses"),
		).Icon(icons.Wallet()),
	).Current(path).OnNavigate(navigate)
}

func userMenu() *admin.UserMenuEl {
	return admin.UserMenu("Ana Lima",
		ui.MenuItem("Profile").Attr(testID("menu-profile")).OnClick(func() { navigate("/profile") }),
		ui.MenuItem("Sign out").Variant(ui.Danger).Attr(testID("menu-signout")).OnClick(func() { navigate("/") }),
	)
}

func bell() ui.Component {
	return admin.NotificationBell(unread).OnClick(func() { unread.Set(0) })
}

func menuButton() ui.Component {
	return ui.IconButton(icons.Menu()).Label("Toggle menu").Variant(ui.Ghost).
		Attr(testID("menu-button")).OnClick(admin.ToggleSidebar(collapsed, drawer))
}

func breadcrumb() ui.Component {
	return core.Switch(path, func(p string) ui.Component {
		if p == "/" {
			return admin.Breadcrumb(admin.Crumb("Dashboard", "/"))
		}
		return admin.Breadcrumb(admin.Crumb("Dashboard", "/"), admin.Crumb(titles[p], p)).OnNavigate(navigate)
	})
}

func content() ui.Component {
	return admin.Content(core.Switch(path, page))
}

// ---- The three layouts: same components, different composition ----

// Sidebar on the left, user menu at its bottom, bell in the top bar.
func layoutOne() ui.Component {
	return ui.HBox(
		admin.Sidebar(brand(), navMenu(), ui.Spacer(), userMenu().Up()).
			Collapsed(collapsed).MobileDrawer(drawer),
		ui.VBox(
			admin.AppBar(menuButton(), breadcrumb(), ui.Spacer(), bell()).Sticky(),
			content(),
		).Grow(1),
	).MinHeight(ui.VH(100))
}

// Compact sidebar; user menu and bell in the top bar.
func layoutTwo() ui.Component {
	return ui.HBox(
		admin.Sidebar(brand(), navMenu()).Collapsed(compact),
		ui.VBox(
			admin.AppBar(breadcrumb(), ui.Spacer(), bell(), userMenu().AlignEnd()).Sticky(),
			content(),
		).Grow(1),
	).MinHeight(ui.VH(100))
}

// Sidebar on the right, collapsible, and a drawer on mobile.
func layoutThree() ui.Component {
	return ui.HBox(
		ui.VBox(
			admin.AppBar(breadcrumb(), ui.Spacer(), bell(), userMenu().AlignEnd(), menuButton()).Sticky(),
			content(),
		).Grow(1),
		admin.Sidebar(brand(), navMenu()).Right().
			Collapsed(collapsed).MobileDrawer(drawer),
	).MinHeight(ui.VH(100))
}

// ---- Pages ----

func page(p string) ui.Component {
	heading := ui.Heading(titles[p]).Level(1).Attr(testID("page-title"))
	switch p {
	case "/":
		return ui.VBox(
			heading,
			ui.Alert(ui.Info, ui.Text("Every block on this page is a public Sopro component. Nothing here is JavaScript.")),
			ui.Grid(
				stat("Customers", "248", "+12", ui.Success),
				stat("Orders", "126", "+4", ui.Success),
				stat("Revenue", "$48k", "-2%", ui.Danger),
				stat("Open tickets", "7", "new", ui.Warning),
			).Columns(1).SM(ui.Columns(2)).LG(ui.Columns(4)).Gap(16),
			appearance(),
		).Gap(24)
	case "/customers":
		return ui.VBox(
			heading,
			ui.Grid(
				customer("Ana Lima", "Recife"), customer("Bruno Costa", "Porto"),
				customer("Carla Dias", "Lisboa"), customer("Davi Rocha", "Natal"),
			).Columns(1).MD(ui.Columns(2)).Gap(16),
		).Gap(24)
	}
	return ui.VBox(
		heading,
		ui.Card(ui.Text("This page is a placeholder for "+titles[p]+".").Muted()),
	).Gap(24)
}

func stat(label, value, delta string, tone ui.Variant) ui.Component {
	return ui.Card(
		ui.HBox(ui.Text(label).Muted(), ui.Spacer(), ui.Badge(delta).Variant(tone)).Align(ui.AlignCenter),
		ui.Heading(value).Level(2),
	).Class("sopro-v").Gap(8).Attr(testID("stat"))
}

func customer(name, city string) ui.Component {
	return ui.Card(
		ui.Avatar(name),
		ui.VBox(ui.Text(name).Bold(), ui.Text(city).Muted()),
	).Class("sopro-h").Gap(12).Align(ui.AlignCenter)
}

// ---- Appearance controls: everything below only writes CSS tokens ----

// One theme, changed and applied again by every choice below.
var theme = ui.NewTheme()

func applyTheme(change func(*ui.Theme)) func() {
	return func() {
		change(theme)
		ui.SetTheme(theme)
	}
}

func option(id, label string, fn func()) ui.Component {
	return ui.Button(label).Size(ui.Small).Attr(testID(id)).OnClick(fn)
}

func row(label string, options ...ui.Component) ui.Component {
	return ui.HBox(
		ui.Box(ui.Text(label).Muted()).Width(ui.Px(72)),
		ui.HBox(options...).Gap(8).Wrap(),
	).Gap(12).Align(ui.AlignCenter)
}

func appearance() ui.Component {
	setLayout := func(n int) func() {
		return func() {
			reactive.Batch(func() {
				layout.Set(n)
				drawer.Set(false)
			})
		}
	}
	setPrimary := func(c string) func() {
		return applyTheme(func(t *ui.Theme) {
			if c == "" {
				t.Unset("primary")
			} else {
				t.Primary(c)
			}
		})
	}
	setRadius := func(r int) func() {
		return applyTheme(func(t *ui.Theme) {
			if r < 0 {
				t.Unset("radius-md")
			} else {
				t.BorderRadius(r)
			}
		})
	}
	setDensity := func(d ui.Density) func() { return applyTheme(func(t *ui.Theme) { t.Density(d) }) }
	setScheme := func(s ui.Scheme) func() { return func() { ui.SetScheme(s) } }

	return ui.Card(
		ui.Heading("Appearance").Level(2),
		row("Layout",
			option("layout-1", "Left sidebar", setLayout(1)),
			option("layout-2", "Compact", setLayout(2)),
			option("layout-3", "Right sidebar", setLayout(3)),
		),
		row("Scheme",
			option("scheme-light", "Light", setScheme(ui.Light)),
			option("scheme-dark", "Dark", setScheme(ui.Dark)),
			option("scheme-system", "System", setScheme(ui.System)),
		),
		row("Primary",
			option("primary-default", "Teal", setPrimary("")),
			option("primary-indigo", "Indigo", setPrimary("#4f46e5")),
			option("primary-rose", "Rose", setPrimary("#be123c")),
		),
		row("Corners",
			option("radius-0", "Square", setRadius(0)),
			option("radius-default", "Default", setRadius(-1)),
			option("radius-16", "Round", setRadius(16)),
		),
		row("Density",
			option("density-auto", "Automatic", setDensity(ui.AutoDensity)),
			option("density-compact", "Compact", setDensity(ui.Compact)),
			option("density-standard", "Standard", setDensity(ui.Standard)),
			option("density-comfortable", "Comfortable", setDensity(ui.Comfortable)),
		),
		ui.Divider(),
		ui.HBox(
			ui.Button("Open dialog").Variant(ui.Primary).Attr(testID("open-dialog")).
				OnClick(func() { dialog.Set(true) }),
			ui.Button("Add notification").Attr(testID("notify")).
				OnClick(func() { unread.Set(unread.Get() + 1) }),
			ui.Spinner("Loading").Size(ui.Small),
		).Gap(8).Align(ui.AlignCenter).Wrap(),
	).Class("sopro-v").Gap(14).Attr(testID("appearance"))
}

func confirmDialog() ui.Component {
	closeDialog := func() { dialog.Set(false) }
	return ui.Dialog(dialog, "Confirm action",
		ui.Text("Focus is kept inside this dialog. Escape, the backdrop or a button closes it."),
	).Footer(
		ui.Button("Cancel").Attr(testID("dialog-cancel")).OnClick(closeDialog),
		ui.Button("Confirm").Variant(ui.Primary).Attr(testID("dialog-confirm")).OnClick(closeDialog),
	)
}

func main() {
	root, ok := dom.Query("#app")
	if !ok {
		panic("admin: #app not found")
	}
	// A hidden control the browser tests click to read the number of live
	// event listeners.
	diag := reactive.NewSignal("")
	probe := ui.Button("").Attr(testID("diag")).Attr("hidden", "").
		OnClick(func() { diag.Set("callbacks=" + strconv.Itoa(dom.LiveCallbacks())) })
	probe.Element().Add(ui.TextValue(diag))

	core.Mount(root, ui.Box(
		core.Switch(layout, func(n int) ui.Component {
			switch n {
			case 2:
				return layoutTwo()
			case 3:
				return layoutThree()
			}
			return layoutOne()
		}),
		confirmDialog(),
		probe,
	))
	select {} // keep the program alive to receive events
}
