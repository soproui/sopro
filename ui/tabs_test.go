package ui_test

import (
	"testing"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func TestTabs(t *testing.T) {
	selected := reactive.NewSignal("missing") // no such tab: the first is shown
	mounts := 0
	base := dom.LiveCallbacks()
	n := render(t, ui.Tabs(selected,
		ui.Tab{ID: "a", Label: "Details", Content: func() ui.Component { mounts++; return ui.Text("details body") }},
		ui.Tab{ID: "b", Label: "Orders", Content: func() ui.Component { mounts++; return ui.Button("Refresh") }},
		ui.Tab{ID: "c", Label: "Notes"},
	).Label("Customer").Class("mine"))

	list, panel := n.ChildNodes()[0], n.ChildNodes()[1]
	tabs := list.ChildNodes()
	state := func() string {
		s := ""
		for _, tab := range tabs {
			s += tab.Attr("aria-selected") + "/" + tab.Attr("tabindex") + " "
		}
		return s + panel.Text()
	}
	focused := func() string {
		a, _ := dom.ActiveElement()
		return a.Text()
	}

	if !n.HasClass("sopro-tabs") || !n.HasClass("mine") || list.Attr("role") != "tablist" ||
		list.Attr("aria-label") != "Customer" || panel.Attr("role") != "tabpanel" || panel.Attr("tabindex") != "0" {
		t.Fatalf("markup = %s", n.HTML())
	}
	if tabs[0].Attr("role") != "tab" || tabs[0].Attr("aria-controls") != panel.Attr("id") ||
		panel.Attr("aria-labelledby") != tabs[0].Attr("id") {
		t.Fatalf("tab and panel are not linked: %s", n.HTML())
	}
	if got := state(); got != "true/0 false/-1 false/-1 details body" {
		t.Fatalf("initial state = %q", got)
	}

	tabs[1].Click()
	if got := state(); got != "false/-1 true/0 false/-1 Refresh" || selected.Get() != "b" ||
		panel.Attr("aria-labelledby") != tabs[1].Attr("id") || !tabs[1].HasClass("is-active") {
		t.Fatalf("after click = %q, selected %q", got, selected.Get())
	}

	// Arrow keys select and move focus, wrapping at both ends.
	list.Key("ArrowRight")
	if selected.Get() != "c" || focused() != "Notes" || panel.Text() != "" {
		t.Fatalf("ArrowRight: selected %q, focus %q, panel %q", selected.Get(), focused(), panel.Text())
	}
	list.Key("ArrowRight")
	if selected.Get() != "a" || focused() != "Details" {
		t.Fatalf("wrap forward: selected %q, focus %q", selected.Get(), focused())
	}
	list.Key("ArrowLeft")
	if selected.Get() != "c" {
		t.Fatalf("wrap backward: selected %q", selected.Get())
	}
	list.Key("Home")
	list.Key("End")
	list.Key("x") // other keys are left alone
	if selected.Get() != "c" {
		t.Fatalf("Home/End: selected %q", selected.Get())
	}

	// The application can select from outside.
	selected.Set("a")
	if got := state(); got != "true/0 false/-1 false/-1 details body" {
		t.Fatalf("after Set = %q", got)
	}
	if mounts != 5 {
		t.Fatalf("content built %d times, want 5 (once per showing)", mounts)
	}
	if dom.LiveCallbacks() <= base {
		t.Fatal("tabs registered no listeners")
	}
}

func TestTabsWithoutTabsAndResponsiveHiding(t *testing.T) {
	n := render(t, ui.Box(
		ui.Tabs(reactive.NewSignal("")),
		ui.Box().HideBelow(ui.MD).HideFrom(ui.XL),
		ui.Box().HideBelow(ui.SM).HideFrom(ui.LG),
	))
	if panel := n.ByClass("sopro-tabpanel"); len(panel) != 1 || panel[0].Text() != "" {
		t.Fatalf("empty tabs = %s", n.HTML())
	}
	kids := n.ChildNodes()
	if !kids[1].HasClass("sopro-hide-below-md") || !kids[1].HasClass("sopro-hide-from-xl") ||
		!kids[2].HasClass("sopro-hide-below-sm") || !kids[2].HasClass("sopro-hide-from-lg") {
		t.Fatalf("hiding classes = %s", n.HTML())
	}
}
