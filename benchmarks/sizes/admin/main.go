//go:build js && wasm

// Command admin is a size probe: the smallest program that uses one family
// of Sopro's API. scripts/measure-sizes.sh builds every probe and reports
// what each family adds to the empty program.
package main

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
)

func main() {
	root, _ := dom.Query("#app")
	core.Mount(root, ui.HBox(admin.Sidebar(admin.NavMenu(admin.NavItem("a", "/"), admin.NavGroup("g", admin.NavItem("b", "/b"))).Current(reactive.NewSignal("/"))).Collapsed(reactive.NewSignal(false)).MobileDrawer(reactive.NewSignal(false)), ui.VBox(admin.AppBar(admin.Breadcrumb(admin.Crumb("a", "/")), admin.NotificationBell(reactive.NewSignal(1)), admin.UserMenu("Ana")), admin.Content())))
	select {}
}
