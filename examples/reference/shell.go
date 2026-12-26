//go:build js && wasm

package main

import (
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
	"github.com/soproui/sopro/ui/icons"
)

// State of the shell. It outlives the layouts: switching layout remounts
// the shell, not the application.
var (
	layout    = reactive.NewSignal(1)
	collapsed = reactive.NewSignal(false)
	drawer    = reactive.NewSignal(false)
	compact   = reactive.NewSignal(true) // layout 2 is always compact
)

// shell returns one of three layouts. They differ only in how the same
// public components are composed; none of them is a template of the kit.
func shell(n int) ui.Component {
	switch n {
	case 2:
		return layoutCompact()
	case 3:
		return layoutHorizontal()
	}
	return layoutSidebar()
}

// 1: sidebar on the left with the user menu at its bottom; bell in the bar.
func layoutSidebar() ui.Component {
	return ui.HBox(
		admin.Sidebar(brand(), sideMenu(), ui.Spacer(), userMenu().Up()).
			Collapsed(collapsed).MobileDrawer(drawer),
		ui.VBox(
			admin.AppBar(menuButton(), breadcrumb(), ui.Spacer(), bell()).Sticky(),
			admin.Content(app.Outlet()),
			footer(),
		).Grow(1).MinWidth(ui.Px(0)),
	).MinHeight(ui.VH(100)).Attr(testID("layout-1"))
}

// 2: compact sidebar, icons only; user menu and bell in the top bar.
func layoutCompact() ui.Component {
	return ui.HBox(
		admin.Sidebar(brand(), sideMenu()).Collapsed(compact),
		ui.VBox(
			admin.AppBar(breadcrumb(), ui.Spacer(), bell(), userMenu().AlignEnd()).Sticky(),
			admin.Content(app.Outlet()),
			footer(),
		).Grow(1).MinWidth(ui.Px(0)),
	).MinHeight(ui.VH(100)).Attr(testID("layout-2"))
}

// 3: horizontal navigation in the top bar. Below the md breakpoint the row
// of links gives way to a button that opens the same links in a drawer.
func layoutHorizontal() ui.Component {
	return ui.VBox(
		admin.AppBar(
			ui.Box(menuButton()).HideFrom(ui.MD),
			brand(),
			ui.Box(topMenu()).HideBelow(ui.MD),
			ui.Spacer(),
			bell(),
			userMenu().AlignEnd(),
		).Sticky(),
		admin.Sidebar(brand(), sideMenu().Label("Menu")).MobileDrawer(drawer).DrawerOnly(),
		admin.Content(ui.VBox(breadcrumb(), app.Outlet()).Gap(16)),
		footer(),
	).MinHeight(ui.VH(100)).Attr(testID("layout-3"))
}

// ---- Shared pieces, placed differently by each layout ----

func brandMark() ui.Component {
	return ui.Box(ui.Text("S").Bold()).Class("ref-brand-mark").Attr("aria-hidden", "true")
}

func brand() ui.Component {
	return ui.HBox(brandMark(), ui.Text("Sopro Reference").Bold().Class("sopro-sidebar-hide")).
		Gap(10).Align(ui.AlignCenter)
}

func sideMenu() *admin.NavMenuEl {
	return admin.NavMenu(
		admin.NavItem("Dashboard", "/").Icon(icons.Home()),
		admin.NavItem("Customers", "/customers").Icon(icons.Users()),
		admin.NavItem("Orders", "/orders").Icon(icons.Wallet()),
		admin.NavItem("Reports", "/reports").Icon(icons.Chart()),
		admin.NavItem("Files", "/files").Icon(icons.File()),
		admin.NavGroup("Account",
			admin.NavItem("Profile", "/profile"),
			admin.NavItem("Notifications", "/notifications"),
			admin.NavItem("Preferences", "/preferences"),
		).Icon(icons.User()),
	).Current(app.Path()).OnNavigate(navigate)
}

func topMenu() ui.Component {
	return admin.NavMenu(
		admin.NavItem("Dashboard", "/").Icon(icons.Home()),
		admin.NavItem("Customers", "/customers").Icon(icons.Users()),
		admin.NavItem("Orders", "/orders").Icon(icons.Wallet()),
		admin.NavItem("Reports", "/reports").Icon(icons.Chart()),
		admin.NavItem("Files", "/files").Icon(icons.File()),
	).Horizontal().Current(app.Path()).OnNavigate(navigate)
}

// userMenu is rebuilt when the profile changes, so the name and the
// initials always match the signed-in user.
func userMenu() *userMenuSlot { return &userMenuSlot{} }

type userMenuSlot struct{ up, end bool }

func (u *userMenuSlot) Up() *userMenuSlot       { u.up = true; return u }
func (u *userMenuSlot) AlignEnd() *userMenuSlot { u.end = true; return u }

//go:noinline
func (u *userMenuSlot) Mount(ctx *core.Context) dom.Node {
	return core.Switch(user, func(p Profile) ui.Component {
		m := admin.UserMenu(p.Name,
			ui.MenuItem("Profile").Attr(testID("menu-profile")).OnClick(func() { navigate("/profile") }),
			ui.MenuItem("Preferences").Attr(testID("menu-preferences")).OnClick(func() { navigate("/preferences") }),
			ui.MenuItem("Sign out").Variant(ui.Danger).Attr(testID("menu-signout")).OnClick(signOut),
		)
		if u.up {
			m.Up()
		}
		if u.end {
			m.AlignEnd()
		}
		return m
	}).Mount(ctx)
}

func bell() ui.Component {
	return admin.NotificationBell(unread).OnClick(func() { navigate("/notifications") })
}

func menuButton() ui.Component {
	return ui.IconButton(icons.Menu()).Label("Toggle menu").Variant(ui.Ghost).
		Attr(testID("menu-button")).OnClick(admin.ToggleSidebar(collapsed, drawer))
}

func footer() ui.Component {
	return admin.Footer(
		ui.Text("Sopro reference application"),
		ui.Spacer(),
		ui.TextFunc(user, func(p Profile) string { return "Signed in as " + p.Email }).Attr(testID("signed-in-as")),
	)
}

var sections = map[string]string{
	"customers": "Customers", "orders": "Orders", "reports": "Reports", "files": "Files",
	"notifications": "Notifications", "profile": "Profile", "preferences": "Preferences",
}

func breadcrumb() ui.Component {
	return core.Switch(app.Path(), func(path string) ui.Component {
		crumbs := []admin.CrumbEl{admin.Crumb("Dashboard", "/")}
		if path != "/" {
			section, rest, deeper := strings.Cut(strings.TrimPrefix(path, "/"), "/")
			name, known := sections[section]
			switch {
			case !known:
				crumbs = append(crumbs, admin.Crumb("Not found", path))
			case !deeper:
				crumbs = append(crumbs, admin.Crumb(name, path))
			case rest == "new":
				crumbs = append(crumbs, admin.Crumb(name, "/"+section), admin.Crumb("New", path))
			default:
				crumbs = append(crumbs, admin.Crumb(name, "/"+section), admin.Crumb("#"+rest, path))
			}
		}
		return admin.Breadcrumb(crumbs...).OnNavigate(navigate)
	})
}
