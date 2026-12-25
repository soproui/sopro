package admin_test

import (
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
	group.Click()
	if group.Attr("aria-expanded") != "false" || len(links()) != 2 {
		t.Fatalf("collapsed group: expanded = %q, links = %d", group.Attr("aria-expanded"), len(links()))
	}
	group.Click()
	if len(links()) != 3 || active() != "/revenue" {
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
