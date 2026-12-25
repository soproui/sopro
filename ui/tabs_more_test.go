package ui_test

import (
	"strings"
	"testing"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

// tabsOf returns the tabs of the row and a function that reads which one
// is selected, with the labels of all of them.
func tabsOf(n dom.Node) func() string {
	return func() string {
		var out []string
		for _, tab := range n.ByClass("sopro-tab") {
			text := tab.Text()
			if tab.Attr("aria-selected") == "true" {
				text = "[" + text + "]"
			}
			out = append(out, text)
		}
		return strings.Join(out, " ")
	}
}

func tabNamed(t *testing.T, n dom.Node, label string) dom.Node {
	t.Helper()
	for _, tab := range n.ByClass("sopro-tab") {
		if tab.Text() == label {
			return tab
		}
	}
	t.Fatalf("no tab %q in %s", label, n.HTML())
	return dom.Node{}
}

func TestTabsPositionVariantAndParts(t *testing.T) {
	selected := reactive.NewSignal("b")
	text := func(s string) func() ui.Component { return func() ui.Component { return ui.Text(s) } }
	n := render(t, ui.Tabs(selected,
		ui.Tab{ID: "a", Label: "Details", Content: text("details")},
		ui.Tab{ID: "b", Label: "Orders", Badge: "3", Icon: ui.Text("*"), Content: text("orders")},
		ui.Tab{ID: "c", Label: "Audit", Disabled: true, Content: text("audit")},
		ui.Tab{ID: "d", Label: "Notes", Content: text("notes")},
	).Position(ui.TabsEnd).Variant(ui.TabsPills).Fill())

	for _, class := range []string{"sopro-tabs--end", "sopro-tabs--pills", "sopro-tabs--fill"} {
		if !n.HasClass(class) {
			t.Errorf("no class %s: %s", class, n.HTML())
		}
	}
	kids := n.ChildNodes()
	if kids[0].Attr("role") != "tabpanel" || kids[1].Attr("role") != "tablist" {
		t.Fatalf("at the end the tabs come after the panel: %s", n.HTML())
	}
	list := kids[1]
	if list.Attr("aria-orientation") != "vertical" {
		t.Error("tabs on a side are a vertical list")
	}
	orders := list.ChildNodes()[1]
	if got := orders.ByClass("sopro-tab-badge"); len(got) != 1 || got[0].Text() != "3" {
		t.Errorf("badge = %s", orders.HTML())
	}
	if got := orders.ByClass("sopro-tab-label"); len(got) != 1 || got[0].Text() != "Orders" || !strings.HasPrefix(orders.Text(), "*") {
		t.Errorf("icon and label = %s", orders.HTML())
	}
	audit := list.ChildNodes()[2]
	if !audit.HasAttr("disabled") || audit.Attr("aria-disabled") != "true" {
		t.Errorf("a disabled tab = %s", audit.HTML())
	}

	// The arrows skip the disabled tab; on a side, up and down work too.
	orders.Focus()
	orders.Dispatch("keydown", dom.Event{KeyName: "ArrowDown"})
	if selected.Get() != "d" {
		t.Errorf("down from Orders selects %q, want d: Audit is disabled", selected.Get())
	}
	active, _ := dom.ActiveElement()
	active.Dispatch("keydown", dom.Event{KeyName: "ArrowUp"})
	if selected.Get() != "b" {
		t.Errorf("up selects %q, want b", selected.Get())
	}
	active, _ = dom.ActiveElement()
	active.Dispatch("keydown", dom.Event{KeyName: "End"})
	active, _ = dom.ActiveElement()
	active.Dispatch("keydown", dom.Event{KeyName: "ArrowRight"})
	if selected.Get() != "a" {
		t.Errorf("after the last comes the first, got %q", selected.Get())
	}

	// At the top, up and down are left to the page.
	selected.Set("a")
	n = render(t, ui.Tabs(selected, ui.Tab{ID: "a", Label: "A"}, ui.Tab{ID: "b", Label: "B"}))
	first(t, n, "sopro-tab").Dispatch("keydown", dom.Event{KeyName: "ArrowDown"})
	if selected.Get() != "a" || n.ChildNodes()[0].HasAttr("aria-orientation") {
		t.Error("tabs at the top do not take the down arrow")
	}
}

func TestTabsKeepAliveAndEager(t *testing.T) {
	mounts := map[string]int{}
	tab := func(id string) ui.Tab {
		return ui.Tab{ID: id, Label: strings.ToUpper(id), Content: func() ui.Component {
			mounts[id]++
			return ui.Text("panel " + id)
		}}
	}
	selected := reactive.NewSignal("a")
	n := render(t, ui.Tabs(selected, tab("a"), tab("b"), tab("c")).KeepAlive())
	panels := func() string {
		var out []string
		for _, p := range n.ByClass("sopro-tabpanel") {
			s := p.Text()
			if p.HasAttr("hidden") {
				s = "(" + s + ")"
			}
			out = append(out, s)
		}
		return strings.Join(out, " ")
	}
	if panels() != "panel a () ()" {
		t.Fatalf("at first only the panel shown is built: %q", panels())
	}
	selected.Set("b")
	selected.Set("a")
	selected.Set("b")
	if panels() != "(panel a) panel b ()" || mounts["a"] != 1 || mounts["b"] != 1 || mounts["c"] != 0 {
		t.Fatalf("a visited panel is kept and built once: %q %v", panels(), mounts)
	}
	for i, p := range n.ByClass("sopro-tabpanel") {
		tab := n.ByClass("sopro-tab")[i]
		if p.Attr("aria-labelledby") != tab.Attr("id") || tab.Attr("aria-controls") != p.Attr("id") {
			t.Errorf("panel %d and its tab do not name each other", i)
		}
	}

	clear(mounts)
	selected.Set("a")
	n = render(t, ui.Tabs(selected, tab("a"), tab("b"), tab("c")).Eager())
	if panels() != "panel a (panel b) (panel c)" || mounts["c"] != 1 {
		t.Fatalf("eager builds every panel: %q %v", panels(), mounts)
	}
}

func TestTabsOfOpenAndClose(t *testing.T) {
	mounts := map[string]int{}
	tab := func(id string) ui.Tab {
		return ui.Tab{ID: id, Label: "Tab " + id, Closable: id != "home", Content: func() ui.Component {
			mounts[id]++
			return ui.Text("panel " + id)
		}}
	}
	list := ui.NewTabList(tab("home"), tab("1"), tab("2"), tab("3"))
	selected := reactive.NewSignal("2")
	var asked []string
	n := render(t, ui.TabsOf(selected, list).KeepAlive().OnClose(func(id string) {
		asked = append(asked, id)
		ui.CloseTab(list, selected, id)
	}))
	row := tabsOf(n)
	if row() != "Tab home Tab 1 [Tab 2] Tab 3" {
		t.Fatalf("row = %q", row())
	}
	closes := n.ByClass("sopro-tab-close")
	if len(closes) != 3 || closes[0].Attr("aria-label") != "Close Tab 1" || closes[0].Attr("tabindex") != "-1" {
		t.Fatalf("close buttons = %s", n.HTML())
	}
	if wrap, _ := closes[0].Parent(); wrap.Attr("role") != "presentation" {
		t.Error("the wrapper of a closable tab is not presentation")
	}

	// A tab that stays keeps its element and its panel.
	two := tabNamed(t, n, "Tab 2")
	selected.Set("1")
	selected.Set("2")
	closes[0].Dispatch("click", dom.Event{})
	if row() != "Tab home [Tab 2] Tab 3" || !tabNamed(t, n, "Tab 2").Equal(two) {
		t.Fatalf("closing another tab leaves the rest alone: %q", row())
	}
	if mounts["2"] != 1 || mounts["1"] != 1 || len(n.ByClass("sopro-tabpanel")) != 3 {
		t.Fatalf("panels after closing = %v, %d panels", mounts, len(n.ByClass("sopro-tabpanel")))
	}

	// Delete closes the tab with focus, and focus goes to the one selected.
	two.Focus()
	two.Dispatch("keydown", dom.Event{KeyName: "Delete"})
	active, _ := dom.ActiveElement()
	if row() != "Tab home [Tab 3]" || active.Text() != "Tab 3" {
		t.Fatalf("after Delete: %q, focus on %q", row(), active.Text())
	}
	active.Dispatch("keydown", dom.Event{KeyName: "Delete"})
	if row() != "[Tab home]" || selected.Get() != "home" {
		t.Fatalf("closing the last selects the one before: %q", row())
	}
	active, _ = dom.ActiveElement()
	active.Dispatch("keydown", dom.Event{KeyName: "Delete"})
	if row() != "[Tab home]" || strings.Join(asked, ",") != "1,2,3" {
		t.Fatalf("a tab that is not closable stays: %q, asked %v", row(), asked)
	}

	// Opening: the new tab appears, and a changed label is redrawn.
	list.Set(append(list.Get(), tab("4")))
	selected.Set("4")
	if row() != "Tab home [Tab 4]" || mounts["4"] != 1 {
		t.Fatalf("after opening: %q", row())
	}
	renamed := tab("4")
	renamed.Label = "Invoice 4"
	list.Set([]ui.Tab{tab("home"), renamed})
	if row() != "Tab home [Invoice 4]" || mounts["4"] != 1 {
		t.Fatalf("after renaming: %q, mounts %v", row(), mounts)
	}

	// Without kept panels the one panel follows the list too.
	list.Set([]ui.Tab{tab("home"), tab("1")})
	selected.Set("1")
	n = render(t, ui.TabsOf(selected, list))
	list.Set([]ui.Tab{tab("home")})
	if got := first(t, n, "sopro-tabpanel"); got.Text() != "panel home" || got.Attr("aria-labelledby") != first(t, n, "sopro-tab").Attr("id") {
		t.Fatalf("the panel after its tab is gone = %s", got.HTML())
	}
}

func TestTabsScrollButtons(t *testing.T) {
	selected := reactive.NewSignal("a")
	n := render(t, ui.Tabs(selected, ui.Tab{ID: "a", Label: "A"}, ui.Tab{ID: "b", Label: "B"}).ScrollButtons())
	bar := n.ChildNodes()[0]
	if !bar.HasClass("sopro-tabs-bar") {
		t.Fatalf("no bar: %s", n.HTML())
	}
	arrows := bar.ByClass("sopro-tabs-scroll")
	list := first(t, bar, "sopro-tablist")
	shown := func() string {
		s := ""
		for _, a := range arrows {
			if a.HasAttr("hidden") {
				s += "-"
			} else {
				s += "+"
			}
		}
		return s
	}
	if len(arrows) != 2 || shown() != "--" || arrows[0].Attr("aria-hidden") != "true" || arrows[0].Attr("tabindex") != "-1" {
		t.Fatalf("arrows at first = %s", bar.HTML())
	}
	list.SetOverflow(false, true)
	if shown() != "-+" {
		t.Fatalf("tabs hidden after: %q", shown())
	}
	arrows[1].Dispatch("click", dom.Event{})
	if list.Attr("data-fake-scrolled") != "1" {
		t.Fatal("the button after did not scroll forward")
	}
	list.SetOverflow(true, false)
	if shown() != "+-" {
		t.Fatalf("tabs hidden before: %q", shown())
	}
	arrows[0].Dispatch("click", dom.Event{})
	if list.Attr("data-fake-scrolled") != "-1" {
		t.Fatal("the button before did not scroll back")
	}

	// Tabs on a side have no bar.
	n = render(t, ui.Tabs(selected, ui.Tab{ID: "a", Label: "A"}).Position(ui.TabsStart).ScrollButtons())
	if len(n.ByClass("sopro-tabs-bar")) != 0 {
		t.Fatal("a column of tabs got scroll buttons")
	}
}
