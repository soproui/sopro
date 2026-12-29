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

func TestSidebarDressAndHover(t *testing.T) {
	collapsed := reactive.NewSignal(true)
	root := render(t, admin.Sidebar(admin.NavMenu(admin.NavItem("Orders", "/orders"))).
		Collapsed(collapsed).ExpandOnHover().Class("brand").Attr("data-part", "menu").
		Scheme(ui.Dark).Theme(ui.NewTheme().Background("#0b2545")))
	aside := root.ByClass("sopro-sidebar")[0]
	if !aside.HasClass("brand") || aside.Attr("data-part") != "menu" || aside.Attr("data-sopro-scheme") != "dark" ||
		!strings.Contains(aside.HTML(), "--sopro-background: #0b2545") || !aside.HasClass("sopro-theme") {
		t.Fatal(aside.HTML())
	}
	state := func(isCollapsed, peeking bool) {
		t.Helper()
		if aside.HasClass("is-collapsed") != isCollapsed || aside.HasClass("is-peeking") != peeking {
			t.Fatal(aside.HTML())
		}
	}
	state(true, false)
	aside.Dispatch("mouseenter", dom.Event{})
	state(false, true)
	aside.Dispatch("mouseleave", dom.Event{})
	state(true, false)
	aside.ByClass("sopro-nav-item")[0].Focus()
	aside.Dispatch("focusin", dom.Event{})
	state(false, true)
	aside.Dispatch("focusout", dom.Event{})
	dom.Advance(1)
	state(false, true) // the focus is still inside
	collapsed.Set(false)
	state(false, false)
}

func TestSidebarRemember(t *testing.T) {
	collapsed := reactive.NewSignal(false)
	render(t, admin.Sidebar().Collapsed(collapsed).Remember("menu"))
	collapsed.Set(true)
	if kept, _ := dom.StorageGet("menu"); kept != "collapsed" {
		t.Fatal(kept)
	}
}

func TestSidebarStartsAsItWasLeft(t *testing.T) {
	collapsed := reactive.NewSignal(true)
	first := admin.Sidebar().Collapsed(collapsed).Remember("menu")
	root := render(t, ui.VBox(remembered{}, first))
	if collapsed.Get() || root.ByClass("sopro-sidebar")[0].HasClass("is-collapsed") {
		t.Fatal("it did not start as it was left")
	}
}

func TestBottomNav(t *testing.T) {
	path := reactive.NewSignal("/orders")
	went, opened := "", false
	root := render(t, admin.BottomNav(
		admin.NavItem("Orders", "/orders").Icon(icons.Cart()),
		admin.NavItem("Home", "/").Icon(icons.Home()),
		admin.NavAction("Menu", func() { opened = true }).Icon(icons.Menu()),
	).Current(path).OnNavigate(func(href string) { went = href }).Size(ui.Large))
	nav := root.ByClass("sopro-bottom-nav")[0]
	items := nav.ByClass("sopro-nav-item")
	if nav.Tag() != "nav" || !nav.HasClass("sopro-nav--lg") || items[0].Attr("aria-current") != "page" || items[2].Tag() != "button" {
		t.Fatal(root.HTML())
	}
	items[1].Click()
	items[2].Click()
	if went != "/" || !opened {
		t.Fatal(went, opened)
	}
}

func TestAppBarBusy(t *testing.T) {
	busy := reactive.NewSignal(false)
	root := render(t, admin.AppBar(ui.Text("Sopro")).Busy(busy).Sticky())
	bar := root.ByClass("sopro-appbar-busy")[0]
	if !bar.BoolProp("hidden") {
		t.Fatal("shown with nothing to wait for")
	}
	busy.Set(true)
	if bar.BoolProp("hidden") {
		t.Fatal("not shown")
	}
}

// remembered writes what an earlier visit left, before the sidebar mounts:
// render empties the storage.
type remembered struct{}

func (remembered) Mount(*core.Context) dom.Node {
	dom.StorageSet("menu", "expanded")
	return dom.TextNode("")
}
