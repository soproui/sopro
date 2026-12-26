package admin_test

import (
	"strings"
	"testing"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
	"github.com/soproui/sopro/ui/icons"
)

const mobile = "(max-width: 767.98px)"

func render(t *testing.T, c core.Component) dom.Node {
	t.Helper()
	dom.Reset()
	before := dom.LiveCallbacks()
	root := dom.El("div")
	dom.Body().AppendChild(root)
	h := core.Mount(root, c)
	t.Cleanup(func() {
		h.Unmount()
		if got := dom.LiveCallbacks(); got != before {
			t.Errorf("after Unmount, LiveCallbacks = %d, want %d", got, before)
		}
	})
	return root
}

func TestNavMenuFollowsPathAndNavigates(t *testing.T) {
	path := reactive.NewSignal("/")
	var visited []string
	root := render(t, admin.NavMenu(
		admin.NavItem("Dashboard", "/").Icon(icons.Home()),
		admin.NavItem("Customers", "/customers"),
		admin.NavGroup("Finance",
			admin.NavItem("Revenue", "/revenue"),
		),
	).Current(path).OnNavigate(func(href string) { visited = append(visited, href); path.Set(href) }))

	nav := root.ChildNodes()[0]
	if nav.Tag() != "nav" || nav.Attr("aria-label") != "Main" {
		t.Fatalf("landmark = <%s aria-label=%q>", nav.Tag(), nav.Attr("aria-label"))
	}
	links := func() []dom.Node {
		var out []dom.Node
		for _, n := range root.ByClass("sopro-nav-item") {
			if n.Tag() == "a" {
				out = append(out, n)
			}
		}
		return out
	}
	active := func() string {
		out := ""
		for _, a := range links() {
			if a.HasClass("is-active") != (a.Attr("aria-current") == "page") {
				t.Fatalf("class and aria-current disagree on %s", a.HTML())
			}
			if a.HasClass("is-active") {
				out += a.Attr("href")
			}
		}
		return out
	}
	if len(links()) != 3 || active() != "/" {
		t.Fatalf("links = %d, active = %q", len(links()), active())
	}
	// Without an icon the slot shows the first letter of the label.
	if got := links()[1].ByClass("sopro-nav-icon")[0].Text(); got != "C" {
		t.Fatalf("icon fallback = %q, want C", got)
	}

	prevented := false
	links()[2].Dispatch("click", dom.Event{DefaultPrevented: &prevented})
	if !prevented || len(visited) != 1 || visited[0] != "/revenue" || active() != "/revenue" {
		t.Fatalf("click: prevented = %v, visited = %v, active = %q", prevented, visited, active())
	}

	// A modified click (new tab) is left to the browser.
	prevented = false
	links()[0].Dispatch("click", dom.Event{Shift: true, DefaultPrevented: &prevented})
	if prevented || len(visited) != 1 {
		t.Fatalf("modified click was intercepted: prevented = %v, visited = %v", prevented, visited)
	}

	// The group collapses and expands.
	group := root.ByClass("sopro-nav-group")[0]
	if group.Attr("aria-expanded") != "true" {
		t.Fatalf("group starts %q", group.Attr("aria-expanded"))
	}
	sub := root.ByClass("sopro-nav-sub")[0]
	group.Click()
	if group.Attr("aria-expanded") != "false" || !sub.HasClass("is-closed") {
		t.Fatalf("collapsed group: expanded = %q, items hidden = %v", group.Attr("aria-expanded"), sub.HasClass("is-closed"))
	}
	group.Click()
	if sub.HasClass("is-closed") || len(links()) != 3 || active() != "/revenue" {
		t.Fatalf("expanded group: links = %d, active = %q", len(links()), active())
	}
}

func TestNavItemOutsideMenuIsAPlainLink(t *testing.T) {
	root := render(t, admin.NavItem("Docs", "/docs"))
	a := root.ByClass("sopro-nav-item")[0]
	prevented := false
	a.Dispatch("click", dom.Event{DefaultPrevented: &prevented})
	if prevented || a.Attr("href") != "/docs" || a.HasAttr("aria-current") {
		t.Fatalf("plain link = %s (prevented = %v)", a.HTML(), prevented)
	}
}

func TestSidebarCollapse(t *testing.T) {
	collapsed := reactive.NewSignal(false)
	root := render(t, admin.Sidebar(ui.Text("x")).Collapsed(collapsed).Right().Width(ui.Px(300)).Label("Navigation"))
	aside := root.ChildNodes()[0]
	if aside.Tag() != "aside" || aside.Attr("aria-label") != "Navigation" || !aside.HasClass("sopro-sidebar--right") {
		t.Fatalf("sidebar = %s", aside.HTML())
	}
	collapsed.Set(true)
	if !aside.HasClass("is-collapsed") {
		t.Fatal("sidebar did not collapse")
	}
}

func TestSidebarMobileDrawer(t *testing.T) {
	open := reactive.NewSignal(false)
	root := render(t, ui.HBox(
		ui.Button("Menu").OnClick(func() { open.Set(true) }),
		admin.Sidebar(ui.Button("First"), ui.Button("Last")).MobileDrawer(open),
	))
	dom.SetMedia(mobile, true)
	box := root.ChildNodes()[0]
	opener, backdrop, aside := box.ChildNodes()[0], box.ChildNodes()[1], box.ChildNodes()[2]
	focused := func() string {
		a, _ := dom.ActiveElement()
		return a.Text()
	}

	opener.Focus()
	opener.Click()
	if !aside.HasClass("is-open") || !backdrop.HasClass("is-open") || focused() != "First" {
		t.Fatalf("open drawer: aside open = %v, backdrop open = %v, focus = %q",
			aside.HasClass("is-open"), backdrop.HasClass("is-open"), focused())
	}

	// Tab wraps inside the drawer.
	last := aside.ChildNodes()[1]
	last.Focus()
	prevented := false
	last.Dispatch("keydown", dom.Event{KeyName: "Tab", DefaultPrevented: &prevented})
	if focused() != "First" || !prevented {
		t.Fatalf("Tab on the last element: focus = %q, prevented = %v", focused(), prevented)
	}
	first := aside.ChildNodes()[0]
	first.Dispatch("keydown", dom.Event{KeyName: "Tab", Shift: true})
	if focused() != "Last" {
		t.Fatalf("Shift+Tab on the first element: focus = %q", focused())
	}

	// Escape closes and returns focus to the opener.
	last.Key("Escape")
	if open.Get() || aside.HasClass("is-open") || focused() != "Menu" {
		t.Fatalf("after Escape: open = %v, focus = %q", open.Get(), focused())
	}

	// The backdrop closes too.
	opener.Click()
	backdrop.Click()
	if open.Get() {
		t.Fatal("backdrop click did not close the drawer")
	}

	// On a wide viewport the sidebar is not a drawer: keys are left alone.
	dom.SetMedia(mobile, false)
	open.Set(true)
	first.Key("Escape")
	if !open.Get() {
		t.Fatal("Escape acted on a sidebar that is not a drawer")
	}
}

func TestToggleSidebarFollowsViewport(t *testing.T) {
	dom.Reset()
	collapsed, drawer := reactive.NewSignal(false), reactive.NewSignal(false)
	toggle := admin.ToggleSidebar(collapsed, drawer)
	toggle()
	if !collapsed.Get() || drawer.Get() {
		t.Fatalf("wide viewport: collapsed = %v, drawer = %v", collapsed.Get(), drawer.Get())
	}
	dom.SetMedia(mobile, true)
	toggle()
	if !collapsed.Get() || !drawer.Get() {
		t.Fatalf("narrow viewport: collapsed = %v, drawer = %v", collapsed.Get(), drawer.Get())
	}
}

func TestNotificationBell(t *testing.T) {
	unread := reactive.NewSignal(0)
	clicks := 0
	root := render(t, admin.NotificationBell(unread).OnClick(func() { clicks++ }))
	bell := root.ChildNodes()[0]
	badge := func() string {
		if b := bell.ByClass("sopro-bell-count"); len(b) == 1 {
			return b[0].Text()
		}
		return ""
	}
	if bell.Attr("aria-label") != "Notifications" || badge() != "" {
		t.Fatalf("empty bell = %s", bell.HTML())
	}
	unread.Set(5)
	if bell.Attr("aria-label") != "Notifications, 5 unread" || badge() != "5" {
		t.Fatalf("bell with 5 = %s", bell.HTML())
	}
	unread.Set(250)
	if badge() != "99+" {
		t.Fatalf("badge = %q, want 99+", badge())
	}
	bell.Click()
	unread.Set(0)
	if clicks != 1 || badge() != "" {
		t.Fatalf("clicks = %d, badge = %q", clicks, badge())
	}
}

func TestUserMenuBreadcrumbAndShellLandmarks(t *testing.T) {
	var visited []string
	root := render(t, ui.HBox(
		admin.Sidebar(admin.UserMenu("Ana Lima", ui.MenuItem("Profile")).Image("/a.png").Up()),
		ui.VBox(
			admin.AppBar(
				admin.Breadcrumb(admin.Crumb("Home", "/"), admin.Crumb("Customers", "/customers")).
					OnNavigate(func(href string) { visited = append(visited, href) }),
			).Sticky(),
			admin.Content(ui.Text("body")).Padding(8),
		),
	))

	menu := root.ByClass("sopro-user-menu")[0]
	if !menu.HasClass("sopro-dropdown--up") || menu.ByClass("sopro-user-name")[0].Text() != "Ana Lima" ||
		menu.ByClass("sopro-avatar")[0].Attr("aria-label") != "Ana Lima" {
		t.Fatalf("user menu = %s", menu.HTML())
	}

	bar := root.ByClass("sopro-appbar")[0]
	if bar.Tag() != "header" || !bar.HasClass("sopro-appbar--sticky") {
		t.Fatalf("app bar = <%s class=%q>", bar.Tag(), bar.Attr("class"))
	}
	main := root.ByClass("sopro-content")[0]
	if main.Tag() != "main" || main.Text() != "body" {
		t.Fatalf("content = %s", main.HTML())
	}

	crumbs := root.ByClass("sopro-breadcrumb")[0]
	items := crumbs.ChildNodes()[0].ChildNodes()
	home, current := items[0].ChildNodes()[0], items[1].ChildNodes()[0]
	if crumbs.Attr("aria-label") != "Breadcrumb" || home.Tag() != "a" || current.Tag() != "span" ||
		current.Attr("aria-current") != "page" {
		t.Fatalf("breadcrumb = %s", crumbs.HTML())
	}
	home.Click()
	if len(visited) != 1 || visited[0] != "/" {
		t.Fatalf("visited = %v", visited)
	}
}

func TestNavItemFollowsSubPaths(t *testing.T) {
	path := reactive.NewSignal("/customers/3")
	n := render(t, admin.NavMenu(
		admin.NavItem("Home", "/"),
		admin.NavItem("Customers", "/customers"),
		admin.NavItem("Custom", "/custom"),
	).Current(path))
	links := n.ByClass("sopro-nav-item")
	state := func() string {
		out := ""
		for _, a := range links {
			out += "[" + a.Attr("aria-current") + "]"
			if a.HasClass("is-active") != a.HasAttr("aria-current") {
				t.Fatalf("class and aria-current disagree on %s", a.HTML())
			}
		}
		return out
	}
	if got := state(); got != "[][true][]" {
		t.Fatalf("at a sub-path: %s", got)
	}
	path.Set("/customers")
	if got := state(); got != "[][page][]" {
		t.Fatalf("at the item: %s", got)
	}
	path.Set("/")
	if got := state(); got != "[page][][]" {
		t.Fatalf("at the root: %s", got)
	}
}

func TestSkipLinkFocusesTheContent(t *testing.T) {
	n := render(t, ui.Box(admin.SkipLink("Skip to content"), admin.Content(ui.Text("page"))))
	link, main := n.ByClass("sopro-skip-link")[0], n.ByClass("sopro-content")[0]
	if link.Tag() != "a" || link.Attr("href") != "#"+main.Attr("id") || main.Tag() != "main" || main.Attr("tabindex") != "-1" {
		t.Fatalf("markup = %s", n.HTML())
	}
	prevented := false
	link.Dispatch("click", dom.Event{DefaultPrevented: &prevented})
	active, ok := dom.ActiveElement()
	if !prevented || !ok || !active.Equal(main) {
		t.Fatal("activating the skip link must focus the main region without navigating")
	}
}

func TestPageHeaderFooterHorizontalMenuAndDrawerOnly(t *testing.T) {
	drawer := reactive.NewSignal(false)
	root := render(t, ui.VBox(
		admin.AppBar(admin.NavMenu(admin.NavItem("Home", "/")).Horizontal()),
		admin.Sidebar(ui.Text("menu")).MobileDrawer(drawer).DrawerOnly(),
		admin.PageHeader("Customers", ui.Button("New")).Description("Everyone who bought something."),
		admin.PageHeader("Plain"),
		admin.Footer(ui.Text("v0.1")),
	))

	if nav := root.ByClass("sopro-nav")[0]; !nav.HasClass("sopro-nav--horizontal") {
		t.Fatalf("horizontal menu = %s", nav.HTML())
	}
	side := root.ByClass("sopro-sidebar")[0]
	if !side.HasClass("sopro-sidebar--drawer-only") || !side.HasClass("sopro-sidebar--drawer") {
		t.Fatalf("drawer-only sidebar class = %q", side.Attr("class"))
	}

	headers := root.ByClass("sopro-page-header")
	title := headers[0].ByClass("sopro-page-title")[0]
	if title.Tag() != "h1" || title.Text() != "Customers" ||
		headers[0].ByClass("sopro-page-description")[0].Text() != "Everyone who bought something." ||
		headers[0].ByClass("sopro-page-actions")[0].Text() != "New" {
		t.Fatalf("page header = %s", headers[0].HTML())
	}
	if len(headers[1].ByClass("sopro-page-description")) != 0 || len(headers[1].ByClass("sopro-page-actions")) != 0 {
		t.Fatalf("plain page header = %s", headers[1].HTML())
	}

	footer := root.ByClass("sopro-footer")[0]
	if footer.Tag() != "footer" || footer.Text() != "v0.1" {
		t.Fatalf("footer = %s", footer.HTML())
	}
}

func TestDrawerIsModalWhileOpen(t *testing.T) {
	dom.Reset()
	dom.SetMedia(mobile, true)
	before := dom.LiveCallbacks()
	open := reactive.NewSignal(true) // starts open
	root := dom.El("div")
	dom.Body().AppendChild(root)
	h := core.Mount(root, ui.HBox(
		ui.Button("Menu"),
		admin.Sidebar(ui.Button("First")).MobileDrawer(open),
		ui.Box(ui.Button("Page")),
	))
	t.Cleanup(func() {
		h.Unmount()
		if got := dom.LiveCallbacks(); got != before {
			t.Errorf("after Unmount, LiveCallbacks = %d, want %d", got, before)
		}
	})
	box := root.ChildNodes()[0]
	opener, backdrop, aside, page := box.ChildNodes()[0], box.ChildNodes()[1], box.ChildNodes()[2], box.ChildNodes()[3]
	if a, _ := dom.ActiveElement(); a.Text() != "First" {
		t.Fatalf("a drawer that starts open takes focus; focus = %q", a.Text())
	}
	if aside.Attr("role") != "dialog" || aside.Attr("aria-modal") != "true" ||
		!opener.HasAttr("inert") || !page.HasAttr("inert") || backdrop.HasAttr("inert") || aside.HasAttr("inert") {
		t.Fatalf("open drawer must isolate the page: %s", root.HTML())
	}

	open.Set(false)
	if aside.HasAttr("role") || opener.HasAttr("inert") || page.HasAttr("inert") {
		t.Fatalf("closing must release the page: %s", root.HTML())
	}

	// Growing past the breakpoint closes the drawer and releases the page.
	open.Set(true)
	dom.SetMedia(mobile, false)
	if open.Get() || page.HasAttr("inert") {
		t.Fatalf("wide viewport: open = %v, page inert = %v", open.Get(), page.HasAttr("inert"))
	}
}

func TestWorkspace(t *testing.T) {
	ws := admin.NewWorkspace()
	built := map[string]int{}
	screen := func(name string) func() core.Component {
		return func() core.Component { built[name]++; return ui.Text("screen of " + name) }
	}
	ids := func() string {
		out := ""
		for _, tab := range ws.Tabs().Get() {
			out += tab.ID + " "
		}
		return out
	}
	if ws.Current().Get() != "" || ids() != "" {
		t.Fatalf("a new workspace has %q open", ids())
	}
	ws.Pin("home", "Home", screen("home"))
	ws.Open("customers", "Customers", screen("customers"))
	ws.Open("orders", "Orders", screen("orders"))
	ws.Open("customers", "Customers", screen("customers")) // already open: shown, not opened again
	if ids() != "home customers orders " || ws.Current().Get() != "customers" || !ws.IsOpen("orders") || ws.IsOpen("reports") {
		t.Fatalf("open = %q, current = %q", ids(), ws.Current().Get())
	}
	ws.Select("reports")
	if ws.Current().Get() != "customers" {
		t.Fatal("a screen that is not open was shown")
	}
	ws.Close("home")
	if ids() != "home customers orders " {
		t.Fatal("a pinned screen was closed")
	}
	ws.Close("customers")
	if ids() != "home orders " || ws.Current().Get() != "orders" {
		t.Fatalf("after closing the one shown: %q, current %q", ids(), ws.Current().Get())
	}
	ws.Open("reports", "Reports", screen("reports"))
	ws.Open("stock", "Stock", screen("stock"))
	ws.CloseOthers("reports")
	if ids() != "home reports " || ws.Current().Get() != "reports" {
		t.Fatalf("after closing the others: %q, current %q", ids(), ws.Current().Get())
	}
	ws.CloseAll()
	if ids() != "home " || ws.Current().Get() != "home" {
		t.Fatalf("after closing all: %q, current %q", ids(), ws.Current().Get())
	}
	if len(built) != 0 {
		t.Fatalf("screens were built with nothing on the page: %v", built)
	}
}

func TestWorkspaceTabs(t *testing.T) {
	ws := admin.NewWorkspace()
	built := map[string]int{}
	screen := func(name string) func() core.Component {
		return func() core.Component { built[name]++; return ui.Text("screen of " + name) }
	}
	n := render(t, admin.WorkspaceTabs(ws).Label("Open screens").Empty(ui.Text("Nothing open")))
	root := n.ChildNodes()[0]
	tab := func(id string) dom.Node {
		t.Helper()
		for _, b := range root.ByRole("tab") {
			if b.Attr("data-tab") == id {
				return b
			}
		}
		t.Fatalf("no tab %q in %s", id, root.HTML())
		return dom.Node{}
	}
	tabs := func() string {
		out := ""
		for _, b := range root.ByRole("tab") {
			out += b.Attr("data-tab") + " "
		}
		return out
	}
	menu := func() []dom.Node { return root.ByClass("sopro-context-menu") }
	item := func(text string) dom.Node {
		t.Helper()
		for _, i := range menu()[0].ChildNodes() {
			if i.Text() == text {
				return i
			}
		}
		t.Fatalf("no item %q in %s", text, menu()[0].HTML())
		return dom.Node{}
	}

	if !root.HasClass("sopro-workspace") || root.Text() != "Nothing open" || len(root.ByRole("tab")) != 0 {
		t.Fatalf("an empty workspace = %s", root.HTML())
	}

	ws.Pin("home", "Home", screen("home"))
	ws.Open("customers", "Customers", screen("customers"))
	ws.Open("orders", "Orders", screen("orders"))
	if tabs() != "home customers orders " || len(root.ByClass("sopro-workspace-empty")) != 0 {
		t.Fatalf("tabs = %q", tabs())
	}
	if list := root.ByRole("tablist"); len(list) != 1 || list[0].Attr("aria-label") != "Open screens" {
		t.Fatalf("row of tabs: %s", root.HTML())
	}
	if tab("orders").Attr("aria-selected") != "true" || tab("home").HasAttr("data-closable") || !tab("orders").HasAttr("data-closable") {
		t.Fatalf("tabs: %s", root.HTML())
	}
	// A screen is built when it is first shown, and kept after that.
	if built["home"] != 1 || built["customers"] != 1 || built["orders"] != 1 {
		t.Fatalf("built = %v", built)
	}
	tab("customers").Click()
	tab("home").Click()
	tab("orders").Click()
	if built["home"] != 1 || built["customers"] != 1 || built["orders"] != 1 {
		t.Fatalf("screens were built again: %v", built)
	}
	// The button of a tab closes it.
	root.ByClass("sopro-tab-close")[0].Click()
	if tabs() != "home orders " || ws.IsOpen("customers") {
		t.Fatalf("after the button of a tab: %q", tabs())
	}

	// The menu of a tab: on the tab clicked, not on the one shown.
	ws.Open("reports", "Reports", screen("reports"))
	ws.Open("stock", "Stock", screen("stock"))
	prevented := false
	tab("orders").Dispatch("contextmenu", dom.Event{X: 10, Y: 10, DefaultPrevented: &prevented})
	if !prevented || len(menu()) != 1 || menu()[0].Attr("aria-label") != "Open screens" {
		t.Fatalf("the menu of a tab: prevented %v, %s", prevented, root.HTML())
	}
	if item("Close").BoolProp("disabled") || item("Close others").BoolProp("disabled") || item("Close all").BoolProp("disabled") {
		t.Fatalf("items = %s", menu()[0].HTML())
	}
	item("Close").Click()
	if tabs() != "home reports stock " || ws.Current().Get() != "stock" || len(menu()) != 0 {
		t.Fatalf("after Close on another tab: %q, current %q", tabs(), ws.Current().Get())
	}
	dom.Advance(1)
	if a, _ := dom.ActiveElement(); !a.Equal(tab("stock")) {
		t.Fatalf("the focus is not on the tab shown: %s", a.HTML())
	}
	// A pinned tab cannot be closed from the menu; the others can.
	tab("home").Dispatch("contextmenu", dom.Event{})
	if !item("Close").BoolProp("disabled") || item("Close others").BoolProp("disabled") {
		t.Fatalf("items for a pinned tab = %s", menu()[0].HTML())
	}
	item("Close others").Click()
	if tabs() != "home " || ws.Current().Get() != "home" {
		t.Fatalf("after Close others: %q", tabs())
	}
	tab("home").Dispatch("contextmenu", dom.Event{})
	if !item("Close others").BoolProp("disabled") || !item("Close all").BoolProp("disabled") {
		t.Fatalf("items with nothing to close = %s", menu()[0].HTML())
	}
	n.ChildNodes()[0].Dispatch("pointerdown", dom.Event{})
	dom.Body().Dispatch("pointerdown", dom.Event{})

	// The screens keep the browser's own menu.
	prevented = false
	for _, p := range root.ByRole("tabpanel") {
		p.Dispatch("contextmenu", dom.Event{DefaultPrevented: &prevented})
	}
	if prevented || len(menu()) != 0 {
		t.Fatal("the menu of the tabs opened over a screen")
	}
	// The keyboard opens it on the tab that has the focus.
	ws.Open("orders", "Orders", screen("orders"))
	tab("orders").Focus()
	tab("orders").Dispatch("keydown", dom.Event{KeyName: "F10", Shift: true})
	if len(menu()) != 1 {
		t.Fatal("Shift+F10 on a tab did not open its menu")
	}
	item("Close all").Click()
	dom.Advance(1)
	if tabs() != "home " {
		t.Fatalf("after Close all: %q", tabs())
	}
}

func TestWorkspaceLimit(t *testing.T) {
	full := 0
	ws := admin.NewWorkspace().Limit(2).OnFull(func() { full++ })
	screen := func() core.Component { return ui.Text("screen") }
	ws.Pin("home", "Home", screen)
	ws.Open("a", "A", screen)
	ws.Open("b", "B", screen)
	if ws.IsOpen("b") || full != 1 || ws.Current().Get() != "a" {
		t.Fatalf("past the limit: open %v, told %d times, current %q", ws.IsOpen("b"), full, ws.Current().Get())
	}
	ws.Open("home", "Home", screen) // open already: shown, whatever the limit
	if full != 1 || ws.Current().Get() != "home" {
		t.Fatalf("showing an open screen at the limit: told %d times, current %q", full, ws.Current().Get())
	}
	ws.Close("a")
	ws.Open("b", "B", screen)
	if !ws.IsOpen("b") || full != 1 {
		t.Fatal("a screen did not open after one was closed")
	}
}

func TestWorkspaceUnsaved(t *testing.T) {
	ws := admin.NewWorkspace()
	dirty := map[string]*reactive.Signal[bool]{}
	screen := func(id string) func() core.Component {
		return func() core.Component {
			dirty[id] = reactive.NewSignal(false)
			ws.Unsaved(id, dirty[id])
			return ui.Text("screen of " + id)
		}
	}
	n := render(t, admin.WorkspaceTabs(ws).Label("Open screens"))
	root := n.ChildNodes()[0]
	tab := func(id string) dom.Node {
		t.Helper()
		for _, b := range root.ByRole("tab") {
			if b.Attr("data-tab") == id {
				return b
			}
		}
		t.Fatalf("no tab %q in %s", id, root.HTML())
		return dom.Node{}
	}
	ids := func() string {
		out := ""
		for _, tab := range ws.Tabs().Get() {
			out += tab.ID + " "
		}
		return out
	}
	dialog := func() dom.Node { return root.ByClass("sopro-dialog")[0] }
	asked := func() bool { return dialog().HasAttr("open") }
	button := func(text string) dom.Node {
		t.Helper()
		for _, b := range dialog().ByClass("sopro-btn") {
			if b.Text() == text {
				return b
			}
		}
		t.Fatalf("no button %q in %s", text, dialog().HTML())
		return dom.Node{}
	}
	ws.Pin("home", "Home", screen("home"))
	ws.Open("a", "Customers", screen("a"))
	ws.Open("b", "Orders", screen("b"))
	ws.Open("c", "Reports", screen("c"))

	// The mark follows the value.
	if len(root.ByClass("sopro-tab-unsaved")) != 0 || ws.HasUnsaved() || dom.Unload() {
		t.Fatalf("marks with nothing unsaved: %s", root.HTML())
	}
	dirty["a"].Set(true)
	if marks := tab("a").ByClass("sopro-tab-unsaved"); len(marks) != 1 || marks[0].Text() != "unsaved" || !ws.HasUnsaved() {
		t.Fatalf("the tab of a screen with unsaved work: %s", tab("a").HTML())
	}
	if !dom.Unload() {
		t.Fatal("the page can be left without a question")
	}
	if !strings.Contains(root.Text(), "screen of a") || ws.Current().Get() != "c" {
		t.Fatal("marking a tab touched its screen or the one shown")
	}

	// Closing it asks; canceling keeps it.
	root.ByClass("sopro-tab-close")[0].Click()
	if !asked() || !ws.IsOpen("a") || !strings.Contains(dialog().Text(), "Close without saving?") ||
		!strings.Contains(dialog().Text(), "Customers has changes that were not saved.") {
		t.Fatalf("closing a tab with unsaved work: asked %v, %s", asked(), dialog().HTML())
	}
	button("Cancel").Click()
	if asked() || !ws.IsOpen("a") {
		t.Fatal("canceling closed the tab")
	}
	// A tab with nothing unsaved closes at once.
	ws.Close("b")
	if asked() || ws.IsOpen("b") {
		t.Fatal("a tab with nothing unsaved asked")
	}
	// Several: one question, with how many.
	dirty["c"].Set(true)
	ws.CloseAll()
	if !asked() || ids() != "home a c " || !strings.Contains(dialog().Text(), "2 screens have changes that were not saved.") {
		t.Fatalf("closing all: asked %v, open %q, %s", asked(), ids(), dialog().Text())
	}
	button("Close").Click()
	dom.Advance(1)
	if a, _ := dom.ActiveElement(); !a.Equal(tab("home")) {
		t.Fatalf("after confirming, the focus is not on the tab shown: %s", a.HTML())
	}
	if asked() || ids() != "home " || ws.Current().Get() != "home" || ws.HasUnsaved() {
		t.Fatalf("after confirming: open %q, current %q", ids(), ws.Current().Get())
	}
	// A closed screen is no longer followed.
	if dirty["a"].Observers() != 0 || dirty["c"].Observers() != 0 {
		t.Fatalf("closed screens are still followed: %d, %d", dirty["a"].Observers(), dirty["c"].Observers())
	}
	// Saved work: the mark goes, and so does the question. Discard never asks.
	ws.Open("a", "Customers", screen("a"))
	dirty["a"].Set(true)
	dirty["a"].Set(false)
	if len(root.ByClass("sopro-tab-unsaved")) != 0 {
		t.Fatal("the mark stayed after the work was saved")
	}
	dirty["a"].Set(true)
	ws.Discard("a")
	if asked() || ws.IsOpen("a") || dom.Unload() {
		t.Fatal("Discard asked, or left the tab")
	}
	// Other texts.
	other := admin.NewWorkspace().Texts(admin.WorkspaceTexts{Unsaved: "não salvo"})
	other.Open("x", "X", func() core.Component { return ui.Text("x") })
	other.Unsaved("x", reactive.NewSignal(true))
	if other.Tabs().Get()[0].Unsaved != "não salvo" {
		t.Fatalf("texts of the application: %q", other.Tabs().Get()[0].Unsaved)
	}
}

func TestWorkspaceRemember(t *testing.T) {
	screen := func() core.Component { return ui.Text("screen") }
	titles := map[string]string{"a": "Customers", "b": "Orders", "c": "Reports"}
	screens := func(id string) (ui.Tab, bool) {
		title, ok := titles[id]
		return ui.Tab{ID: id, Label: title, Content: screen, Closable: true}, ok
	}
	ids := func(ws *admin.Workspace) string {
		out := ""
		for _, tab := range ws.Tabs().Get() {
			out += tab.ID + ":" + tab.Label + " "
		}
		return out
	}
	open := func() *admin.Workspace {
		ws := admin.NewWorkspace().Screens(screens)
		ws.Pin("home", "Home", screen)
		return ws.Remember("test-workspace")
	}
	ws := open()
	if ids(ws) != "home:Home " || ws.Current().Get() != "home" {
		t.Fatalf("nothing kept yet: %q", ids(ws))
	}
	ws.OpenTab(mustTab(screens("b")))
	ws.OpenTab(mustTab(screens("a")))
	ws.Select("b")
	if kept, _ := dom.StorageGet("test-workspace"); kept != "b\nhome\nb\na" {
		t.Fatalf("kept = %q", kept)
	}
	// After a reload: the same tabs, in order, and the one that was shown.
	again := open()
	if ids(again) != "home:Home b:Orders a:Customers " || again.Current().Get() != "b" {
		t.Fatalf("restored = %q, current %q", ids(again), again.Current().Get())
	}
	// A screen the application no longer has is left out; so is what was shown.
	delete(titles, "b")
	again = open()
	if ids(again) != "home:Home a:Customers " || again.Current().Get() != "home" {
		t.Fatalf("restored without a screen = %q, current %q", ids(again), again.Current().Get())
	}
	// The limit holds for what comes back, and Restore works without the storage.
	ws = admin.NewWorkspace().Screens(screens).Limit(2)
	ws.Restore([]string{"a", "c", "a", "zz"}, "c")
	if ids(ws) != "a:Customers c:Reports " || ws.Current().Get() != "c" {
		t.Fatalf("Restore = %q, current %q", ids(ws), ws.Current().Get())
	}
}

func mustTab(tab ui.Tab, ok bool) ui.Tab {
	if !ok {
		panic("no such screen")
	}
	return tab
}

func TestNavGroupOpenFollowsASignal(t *testing.T) {
	open := reactive.NewSignal(false)
	root := render(t, admin.NavMenu(
		admin.NavGroup("Finance", admin.NavItem("Revenue", "/revenue")).Open(open),
	))
	toggle := root.ByClass("sopro-nav-group")[0]
	// The items of a closed group are there, hidden: a collapsed sidebar
	// shows them beside it.
	items := func() int {
		sub := root.ByClass("sopro-nav-sub")
		if len(sub) != 1 || sub[0].Attr("data-label") != "Finance" || len(sub[0].ByClass("sopro-nav-item")) != 1 {
			t.Fatalf("the items of the group: %s", root.HTML())
		}
		if sub[0].HasClass("is-closed") {
			return 0
		}
		return 1
	}
	if toggle.Attr("aria-expanded") != "false" || items() != 0 {
		t.Fatalf("a group over a false signal starts closed: %s", root.HTML())
	}
	open.Set(true)
	if toggle.Attr("aria-expanded") != "true" || items() != 1 {
		t.Fatalf("the signal opens the group: %s", root.HTML())
	}
	toggle.Click()
	if open.Get() || items() != 0 {
		t.Fatalf("the button changes the signal: open=%v %s", open.Get(), root.HTML())
	}
}

func TestBreadcrumbStepWithoutAddressIsText(t *testing.T) {
	root := render(t, admin.Breadcrumb(admin.Crumb("Library", "/ui"), admin.Crumb("Data", ""), admin.Crumb("Data grid", "/ui/grid")))
	items := root.ByClass("sopro-breadcrumb")[0].ChildNodes()[0].ChildNodes()
	link, text, current := items[0].ChildNodes()[0], items[1].ChildNodes()[0], items[2].ChildNodes()[0]
	if link.Tag() != "a" || text.Tag() != "span" || text.HasAttr("aria-current") || text.Text() != "Data" ||
		current.Attr("aria-current") != "page" {
		t.Fatalf("breadcrumb = %s", root.HTML())
	}
}
