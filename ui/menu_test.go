package ui_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/ui"
)

// focusText returns the text of the element that has the focus.
func focusText() string {
	a, ok := dom.ActiveElement()
	if !ok {
		return ""
	}
	return a.Text()
}

// press sends a key to the element that has the focus.
func press(key string) {
	if a, ok := dom.ActiveElement(); ok {
		a.Key(key)
	}
}

func TestContextMenu(t *testing.T) {
	var picked []string
	n := render(t, ui.Box(
		ui.ContextMenu("File actions", ui.Button("report.pdf"),
			ui.MenuItem("Open").OnClick(func() { picked = append(picked, "open") }),
			ui.MenuSeparator(),
			ui.MenuItemKeys("Rename", "F2"),
			ui.MenuItem("Delete").OnClick(func() { picked = append(picked, "delete") }),
		),
		ui.Button("Elsewhere"),
	))
	wrap := first(t, n, "sopro-context")
	target := wrap.ChildNodes()[0]
	closed := dom.LiveCallbacks()
	menus := func() []dom.Node { return n.ByClass("sopro-context-menu") }
	if len(menus()) != 0 {
		t.Fatalf("the menu is there before it is asked for: %s", n.HTML())
	}

	// The secondary button opens it at the point, in the place of the
	// browser's menu, with the focus on its first item.
	target.Focus()
	prevented := false
	target.Dispatch("contextmenu", dom.Event{X: 120, Y: 80, DefaultPrevented: &prevented})
	if !prevented || len(menus()) != 1 {
		t.Fatalf("after the secondary button: prevented %v, %s", prevented, n.HTML())
	}
	menu := menus()[0]
	if menu.Attr("role") != "menu" || menu.Attr("aria-label") != "File actions" {
		t.Fatalf("menu = %s", menu.HTML())
	}
	// Where it goes from the point is the browser's work: see dom.AnchorAt.
	if menu.Attr("data-at") != "120,80" || menu.Attr("data-side") != "bottom-start" || menu.Attr("popover") != "manual" {
		t.Fatalf("the menu is at %s", menu.HTML())
	}
	if focusText() != "Open" {
		t.Fatalf("focus = %q", focusText())
	}
	sep := first(t, menu, "sopro-menu-separator")
	if sep.Attr("role") != "separator" {
		t.Fatalf("separator = %s", sep.HTML())
	}
	rename := menu.ChildNodes()[2]
	if rename.Attr("aria-keyshortcuts") != "F2" || first(t, rename, "sopro-menu-keys").Text() != "F2" {
		t.Fatalf("item with keys = %s", rename.HTML())
	}

	// The arrows go over the items, not the separator, and around.
	press("ArrowDown")
	press("ArrowDown")
	if focusText() != "Delete" {
		t.Fatalf("after two arrows: focus = %q", focusText())
	}
	press("ArrowDown")
	if focusText() != "Open" {
		t.Fatalf("after the last item: focus = %q", focusText())
	}
	press("End")
	press("r")
	if !strings.HasPrefix(focusText(), "Rename") {
		t.Fatalf("after a letter: focus = %q", focusText())
	}

	// Escape closes it and gives the focus back.
	press("Escape")
	if a, _ := dom.ActiveElement(); len(menus()) != 0 || !a.Equal(target) {
		t.Fatalf("after Escape: %s", n.HTML())
	}
	if got := dom.LiveCallbacks(); got != closed {
		t.Fatalf("%d callbacks after closing, %d before opening", got, closed)
	}

	// An item runs and closes the menu.
	target.Dispatch("contextmenu", dom.Event{X: 10, Y: 10})
	menus()[0].ChildNodes()[3].Click()
	if len(picked) != 1 || picked[0] != "delete" || len(menus()) != 0 {
		t.Fatalf("after an item: picked %v, %s", picked, n.HTML())
	}

	// Shift+F10 and the menu key open it under what has the focus.
	target.SetBox(40, 50, 100, 30)
	target.Focus()
	target.Dispatch("keydown", dom.Event{KeyName: "F10"})
	if len(menus()) != 0 {
		t.Fatal("F10 alone opened the menu")
	}
	target.Dispatch("keydown", dom.Event{KeyName: "F10", Shift: true})
	if len(menus()) != 1 || menus()[0].Attr("data-at") != "40,80" {
		t.Fatalf("after Shift+F10: %s", n.HTML())
	}
	// A press outside closes it, and the focus is left where it goes.
	n.ChildNodes()[1].Dispatch("pointerdown", dom.Event{})
	if len(menus()) != 0 {
		t.Fatal("a press outside did not close the menu")
	}
	target.Dispatch("keydown", dom.Event{KeyName: "ContextMenu"})
	if len(menus()) != 1 {
		t.Fatal("the menu key did not open the menu")
	}
	press("Tab")
	if len(menus()) != 0 {
		t.Fatal("Tab did not close the menu")
	}

	// A finger that stays down opens it; one that moves or leaves does not.
	target.Dispatch("pointerdown", dom.Event{X: 30, Y: 40})
	dom.Advance(1000)
	if len(menus()) != 0 {
		t.Fatal("a mouse held down opened the menu")
	}
	target.Dispatch("pointerdown", dom.Event{X: 30, Y: 40, Finger: true})
	target.Dispatch("pointermove", dom.Event{X: 60, Y: 40, Finger: true})
	dom.Advance(1000)
	target.Dispatch("pointerdown", dom.Event{X: 30, Y: 40, Finger: true})
	target.Dispatch("pointerup", dom.Event{X: 30, Y: 40, Finger: true})
	dom.Advance(1000)
	if len(menus()) != 0 {
		t.Fatal("a finger that moved or left opened the menu")
	}
	target.Dispatch("pointerdown", dom.Event{X: 30, Y: 40, Finger: true})
	target.Dispatch("pointermove", dom.Event{X: 33, Y: 41, Finger: true})
	dom.Advance(600)
	if len(menus()) != 1 || menus()[0].Attr("data-at") != "30,40" {
		t.Fatalf("after a long press: %s", n.HTML())
	}
	press("Escape")
}

func TestSubMenu(t *testing.T) {
	picked := ""
	n := render(t, ui.Box(ui.Dropdown(ui.Text("File"),
		ui.MenuItem("New"),
		ui.SubMenu("Export",
			ui.MenuItem("PDF").OnClick(func() { picked = "pdf" }),
			ui.MenuItem("CSV"),
			ui.SubMenu("Image", ui.MenuItem("PNG"), ui.MenuItem("SVG")),
		),
		ui.MenuItem("Quit"),
	)))
	wrapper := n.ChildNodes()[0]
	trigger := wrapper.ChildNodes()[0]
	trigger.Click()
	sub := first(t, n, "sopro-submenu")
	item := sub.ChildNodes()[0]
	if sub.Attr("role") != "none" || item.Attr("role") != "menuitem" || item.Attr("aria-haspopup") != "menu" || item.Attr("aria-expanded") != "false" || item.Attr("tabindex") != "-1" {
		t.Fatalf("item of a menu inside a menu = %s", sub.HTML())
	}
	if len(n.ByClass("sopro-menu--sub")) != 0 {
		t.Fatal("the menu inside is there before it is opened")
	}

	// The arrow that points to it opens it at its first item.
	press("ArrowDown")
	if !strings.HasPrefix(focusText(), "Export") {
		t.Fatalf("focus = %q", focusText())
	}
	press("ArrowRight")
	inner := first(t, n, "sopro-menu--sub")
	if item.Attr("aria-expanded") != "true" || inner.Attr("role") != "menu" || inner.Attr("aria-label") != "Export" || focusText() != "PDF" {
		t.Fatalf("after the arrow: focus %q, %s", focusText(), sub.HTML())
	}
	// Its arrows stay in it, and around.
	press("ArrowDown")
	press("ArrowDown")
	press("ArrowDown")
	if focusText() != "PDF" {
		t.Fatalf("the arrows left the menu inside: focus = %q", focusText())
	}
	// A third level.
	press("End")
	press("ArrowRight")
	if focusText() != "PNG" {
		t.Fatalf("third level: focus = %q", focusText())
	}
	press("ArrowLeft")
	if !strings.HasPrefix(focusText(), "Image") || len(n.ByClass("sopro-menu--sub")) != 1 {
		t.Fatalf("after going back one level: focus = %q", focusText())
	}
	// Escape closes this level only.
	press("Escape")
	if !strings.HasPrefix(focusText(), "Export") || len(n.ByClass("sopro-menu--sub")) != 0 || len(n.ByClass("sopro-menu")) != 1 {
		t.Fatalf("after Escape: focus %q, %s", focusText(), n.HTML())
	}
	// A click opens it and leaves the menu around it open; an item of it
	// closes everything.
	item.Click()
	if len(n.ByClass("sopro-menu")) != 2 || focusText() != "PDF" {
		t.Fatalf("after a click: focus %q, %s", focusText(), n.HTML())
	}
	first(t, n, "sopro-menu--sub").ChildNodes()[0].Click()
	if picked != "pdf" || len(n.ByClass("sopro-menu")) != 0 {
		t.Fatalf("after an item: picked %q, %s", picked, n.HTML())
	}

	// The pointer opens it without taking the focus, and closes it.
	trigger.Click()
	sub = first(t, n, "sopro-submenu")
	sub.Dispatch("mouseenter", dom.Event{})
	if len(n.ByClass("sopro-menu--sub")) != 1 || focusText() != "New" {
		t.Fatalf("with the pointer over it: focus %q", focusText())
	}
	sub.Dispatch("mouseleave", dom.Event{})
	if len(n.ByClass("sopro-menu--sub")) != 0 {
		t.Fatal("the pointer left and the menu inside stayed")
	}

	// From right to left the arrows are the other way round.
	dom.Root().SetAttr("dir", "rtl")
	press("ArrowDown")
	press("ArrowRight")
	if len(n.ByClass("sopro-menu--sub")) != 0 {
		t.Fatal("the right arrow opened it from right to left")
	}
	press("ArrowLeft")
	if focusText() != "PDF" {
		t.Fatalf("from right to left: focus = %q", focusText())
	}
	press("ArrowRight")
	if !strings.HasPrefix(focusText(), "Export") {
		t.Fatalf("from right to left, back: focus = %q", focusText())
	}
}

func TestMenuBar(t *testing.T) {
	picked := ""
	n := render(t, ui.Box(
		ui.MenuBar(
			ui.Menu("File", ui.MenuItem("New"), ui.MenuItem("Open"), ui.SubMenu("Recent", ui.MenuItem("a.txt")),
				ui.MenuItem("Quit").OnClick(func() { picked = "quit" })),
			ui.Menu("Edit", ui.MenuItem("Undo"), ui.MenuItem("Redo")),
			ui.Menu("View", ui.MenuItem("Zoom in")),
		).Label("Application"),
		ui.Button("Elsewhere"),
	))
	bar := first(t, n, "sopro-menubar")
	titles := n.ByClass("sopro-menubar-item")
	menus := func() []dom.Node { return n.ByClass("sopro-menu") }
	if bar.Attr("role") != "menubar" || bar.Attr("aria-label") != "Application" || len(titles) != 3 {
		t.Fatalf("bar = %s", bar.HTML())
	}
	for i, title := range titles {
		want := "-1"
		if i == 0 {
			want = "0"
		}
		if title.Attr("role") != "menuitem" || title.Attr("aria-haspopup") != "menu" || title.Attr("aria-expanded") != "false" || title.Attr("tabindex") != want {
			t.Fatalf("title %d = %s", i, title.HTML())
		}
	}

	// With every menu closed the arrows move between the titles, and Tab
	// stops at the one they left.
	titles[0].Focus()
	press("ArrowRight")
	if focusText() != "Edit" || len(menus()) != 0 || titles[1].Attr("tabindex") != "0" || titles[0].Attr("tabindex") != "-1" {
		t.Fatalf("after the right arrow: focus %q, %s", focusText(), bar.HTML())
	}
	press("ArrowLeft")
	press("ArrowLeft")
	if focusText() != "View" {
		t.Fatalf("around: focus = %q", focusText())
	}
	press("Home")
	if focusText() != "File" {
		t.Fatalf("Home: focus = %q", focusText())
	}

	// The down arrow opens a menu at its first item and the up arrow at
	// its last.
	press("ArrowUp")
	if len(menus()) != 1 || focusText() != "Quit" || titles[0].Attr("aria-expanded") != "true" || menus()[0].Attr("aria-label") != "File" {
		t.Fatalf("after the up arrow: focus %q, %s", focusText(), bar.HTML())
	}
	press("Escape")
	if len(menus()) != 0 || focusText() != "File" {
		t.Fatalf("after Escape: focus %q", focusText())
	}
	press("ArrowDown")
	if focusText() != "New" {
		t.Fatalf("after the down arrow: focus = %q", focusText())
	}
	// Inside the menu the arrows go up and down, and sideways to the next
	// menu, which opens.
	press("ArrowDown")
	if focusText() != "Open" {
		t.Fatalf("down inside: focus = %q", focusText())
	}
	press("ArrowRight")
	if len(menus()) != 1 || focusText() != "Undo" || titles[1].Attr("aria-expanded") != "true" || titles[0].Attr("aria-expanded") != "false" {
		t.Fatalf("to the next menu: focus %q, %s", focusText(), bar.HTML())
	}
	press("ArrowLeft")
	if focusText() != "New" {
		t.Fatalf("to the menu before: focus = %q", focusText())
	}
	// On an item that opens a menu, the arrow opens it instead; from an
	// item of that one it goes on to the next menu of the bar.
	press("ArrowDown")
	press("ArrowDown")
	press("ArrowRight")
	if focusText() != "a.txt" || len(menus()) != 2 {
		t.Fatalf("menu inside a menu of the bar: focus %q", focusText())
	}
	press("ArrowLeft")
	if !strings.HasPrefix(focusText(), "Recent") || len(menus()) != 1 {
		t.Fatalf("back from it: focus %q", focusText())
	}

	// An item runs, closes the menu and gives the focus to its title.
	press("End")
	a, _ := dom.ActiveElement()
	a.Click()
	if picked != "quit" || len(menus()) != 0 || focusText() != "File" {
		t.Fatalf("after an item: picked %q, focus %q", picked, focusText())
	}

	// A click opens and closes; with a menu open the pointer over another
	// title opens that one; a press outside closes.
	titles[1].Click()
	if len(menus()) != 1 || focusText() != "Undo" {
		t.Fatalf("after a click: focus = %q", focusText())
	}
	titles[2].Dispatch("mouseenter", dom.Event{})
	if len(menus()) != 1 || focusText() != "Zoom in" {
		t.Fatalf("with the pointer over another title: focus = %q", focusText())
	}
	titles[2].Click()
	if len(menus()) != 0 {
		t.Fatal("a click on the title of the open menu did not close it")
	}
	titles[2].Dispatch("mouseenter", dom.Event{})
	titles[0].Dispatch("mouseenter", dom.Event{})
	if len(menus()) != 0 {
		t.Fatal("the pointer opened a menu with none open")
	}
	titles[0].Click()
	n.ChildNodes()[1].Dispatch("pointerdown", dom.Event{})
	if len(menus()) != 0 {
		t.Fatal("a press outside did not close the menu")
	}
	titles[0].Click()
	press("Tab")
	if len(menus()) != 0 {
		t.Fatal("Tab did not close the menu")
	}
}

// OnOpen decides whether the menu opens, and sees what asked for it.
func TestContextMenuOnOpen(t *testing.T) {
	var asked []string
	n := render(t, ui.ContextMenu("Row actions",
		ui.VBox(ui.Button("first"), ui.Button("second"), ui.Text("not a row")),
		ui.MenuItem("Open"),
	).OnOpen(func(e dom.Event) bool {
		for _, b := range dom.Body().Focusables() {
			if e.TargetWithin(b) {
				asked = append(asked, b.Text())
				return true
			}
		}
		return false
	}))
	rows := n.ChildNodes()[0].ChildNodes()
	menus := func() int { return len(n.ByClass("sopro-context-menu")) }

	prevented := false
	rows[2].Dispatch("contextmenu", dom.Event{DefaultPrevented: &prevented})
	if prevented || menus() != 0 {
		t.Fatal("the menu opened, or the browser's was canceled, where OnOpen said no")
	}
	rows[1].Dispatch("contextmenu", dom.Event{DefaultPrevented: &prevented})
	if !prevented || menus() != 1 || len(asked) != 1 || asked[0] != "second" {
		t.Fatalf("where OnOpen said yes: prevented %v, %d menus, asked %v", prevented, menus(), asked)
	}
	press("Escape")
	rows[0].Focus()
	rows[0].Dispatch("keydown", dom.Event{KeyName: "F10", Shift: true})
	if menus() != 1 || asked[len(asked)-1] != "first" {
		t.Fatalf("with the keyboard: %d menus, asked %v", menus(), asked)
	}
	press("Escape")
	rows[2].Dispatch("pointerdown", dom.Event{Finger: true})
	dom.Advance(1000)
	if menus() != 0 {
		t.Fatal("a long press opened the menu where OnOpen said no")
	}
}

// Every menu is put beside what opens it by the same code, which also
// moves it to the other side when there is no room: here, only that each
// asks for the right place.
func TestMenusAskForTheirPlace(t *testing.T) {
	side := func(n dom.Node) string {
		menu := first(t, n, "sopro-menu")
		if menu.Attr("popover") != "manual" {
			t.Fatalf("not in the top layer: %s", menu.HTML())
		}
		return menu.Attr("data-side") + " gap " + menu.Attr("data-gap")
	}
	item := func() ui.Component { return ui.MenuItem("One") }
	for want, c := range map[string]ui.Component{
		"bottom-start gap 4": ui.Dropdown(ui.Text("More"), item()),
		"bottom-end gap 4":   ui.Dropdown(ui.Text("More"), item()).AlignEnd(),
		"top-start gap 4":    ui.Dropdown(ui.Text("More"), item()).Up(),
		"top-end gap 4":      ui.Dropdown(ui.Text("More"), item()).Up().AlignEnd(),
	} {
		n := render(t, c)
		first(t, n, "sopro-dropdown-trigger").Click()
		if got := side(n); got != want {
			t.Errorf("dropdown: %q, want %q", got, want)
		}
	}

	n := render(t, ui.MenuBar(ui.Menu("File", ui.SubMenu("Export", item()))))
	first(t, n, "sopro-menubar-item").Click()
	if got := side(n); got != "bottom-start gap 4" {
		t.Errorf("menu of a menu bar: %q", got)
	}
	first(t, n, "sopro-submenu-trigger").Click()
	if sub := first(t, n, "sopro-menu--sub"); sub.Attr("data-side") != "end-start" || sub.Attr("data-gap") != "0" || sub.Attr("popover") != "manual" {
		t.Errorf("menu inside a menu: %s", sub.HTML())
	}
}

// Items are asked at each opening and depend on what asked.
func TestContextMenuItems(t *testing.T) {
	calls := 0
	n := render(t, ui.ContextMenu("Actions",
		ui.VBox(ui.Button("first"), ui.Text("nothing here")),
		ui.MenuItem("Fixed"),
	).Items(func(e dom.Event) []ui.Component {
		for _, b := range dom.Body().Focusables() {
			if e.TargetWithin(b) {
				calls++
				return []ui.Component{ui.MenuItem(b.Text() + " " + strconv.Itoa(calls))}
			}
		}
		return nil
	}))
	rows := n.ChildNodes()[0].ChildNodes()
	menu := func() string {
		var out []string
		for _, m := range n.ByClass("sopro-context-menu") {
			out = append(out, m.Text())
		}
		return strings.Join(out, "|")
	}
	prevented := false
	rows[1].Dispatch("contextmenu", dom.Event{DefaultPrevented: &prevented})
	if prevented || menu() != "" {
		t.Fatalf("no items: %v %q", prevented, menu())
	}
	rows[0].Dispatch("contextmenu", dom.Event{DefaultPrevented: &prevented})
	if menu() != "first 1" {
		t.Fatalf("items of the click: %q", menu())
	}
	rows[0].Dispatch("contextmenu", dom.Event{DefaultPrevented: &prevented})
	if menu() != "first 2" {
		t.Fatalf("asked again: %q", menu())
	}
}
