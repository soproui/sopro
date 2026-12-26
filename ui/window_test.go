package ui_test

import (
	"strings"
	"testing"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func TestDrawerSides(t *testing.T) {
	open := reactive.NewSignal(true)
	n := render(t, ui.Box(
		ui.Drawer(open, "Filters", ui.Button("Apply")).Top().Height(ui.Px(240)),
		ui.Drawer(open, "Details", ui.Button("Edit")).Bottom(),
		ui.Drawer(open, "Menu", ui.Button("Home")),
	))
	drawers := n.ByClass("sopro-drawer")
	top, bottom, end := drawers[0], drawers[1], drawers[2]
	if !top.HasClass("sopro-drawer--block") || !top.HasClass("sopro-drawer--top") ||
		!strings.Contains(styleOf(top), "--sopro-panel-height: 240px") {
		t.Fatalf("top drawer: %s", top.HTML())
	}
	if !bottom.HasClass("sopro-drawer--block") || bottom.HasClass("sopro-drawer--top") || styleOf(bottom) != "" {
		t.Fatalf("bottom drawer: %s", bottom.HTML())
	}
	if end.HasClass("sopro-drawer--block") || end.HasClass("sopro-drawer--start") {
		t.Fatalf("a drawer comes from the end edge unless told otherwise: %s", end.HTML())
	}
}

func TestBottomSheet(t *testing.T) {
	open := reactive.NewSignal(false)
	n := render(t, ui.Box(ui.BottomSheet(open, "Share", ui.Button("Copy link")).Footer(ui.Button("Done"))))
	sheet := first(t, n, "sopro-sheet")
	if sheet.Tag() != "dialog" || !sheet.HasClass("sopro-dialog") || sheet.HasAttr("open") || sheet.Text() != "" {
		t.Fatalf("closed sheet: %s", n.HTML())
	}
	open.Set(true)
	grip := first(t, sheet, "sopro-sheet-grip")
	if !sheet.HasAttr("open") || grip.Attr("aria-hidden") != "true" || len(sheet.ByClass("sopro-dialog-body")) != 1 {
		t.Fatalf("open sheet: %s", n.HTML())
	}
	sheet.SetBox(0, 400, 600, 300)
	listening := dom.LiveCallbacks()

	// A short pull springs back.
	prevented := false
	grip.Dispatch("pointerdown", dom.Event{X: 300, Y: 410, DefaultPrevented: &prevented})
	dom.Root().Dispatch("pointermove", dom.Event{X: 300, Y: 470})
	if !prevented || !sheet.HasClass("is-dragging") || !strings.Contains(styleOf(sheet), "translateY(60px)") {
		t.Fatalf("while dragging: %s", sheet.HTML())
	}
	dom.Root().Dispatch("pointermove", dom.Event{X: 300, Y: 300}) // upwards: it does not leave the edge
	if !strings.Contains(styleOf(sheet), "translateY(0px)") {
		t.Fatalf("pulled upwards: %s", styleOf(sheet))
	}
	dom.Root().Dispatch("pointermove", dom.Event{X: 300, Y: 470})
	dom.Root().Dispatch("pointerup", dom.Event{})
	if !open.Get() || sheet.HasClass("is-dragging") || strings.Contains(styleOf(sheet), "translate") {
		t.Fatalf("a short pull must leave the sheet open and in place: %s", sheet.HTML())
	}
	if dom.LiveCallbacks() != listening {
		t.Fatalf("the drag left %d listeners", dom.LiveCallbacks()-listening)
	}

	// More than a third of the way closes it.
	grip.Dispatch("pointerdown", dom.Event{X: 300, Y: 410})
	dom.Root().Dispatch("pointermove", dom.Event{X: 300, Y: 530})
	dom.Root().Dispatch("pointerup", dom.Event{})
	if open.Get() || strings.Contains(styleOf(sheet), "translate") {
		t.Fatalf("a long pull must close the sheet: %s", sheet.HTML())
	}
}

func TestWindow(t *testing.T) {
	open := reactive.NewSignal(false)
	n := render(t, ui.Box(
		ui.Button("Notes").OnClick(func() { open.Set(true) }),
		ui.Window(open, "Notes", ui.Button("Save")).Size(400, 300).CloseLabel("Close notes"),
	))
	dom.Root().SetExtent(1000, 700)
	if len(n.ByClass("sopro-window")) != 0 {
		t.Fatalf("a closed window is not in the page: %s", n.HTML())
	}
	closed := dom.LiveCallbacks()
	opener := n.ChildNodes()[0]
	opener.Focus()
	opener.Click()

	win := first(t, n, "sopro-window")
	bar := first(t, win, "sopro-window-bar")
	title := first(t, win, "sopro-window-title")
	if win.Attr("role") != "dialog" || win.Attr("aria-labelledby") != title.Attr("id") || win.HasAttr("aria-modal") ||
		title.Text() != "Notes" || bar.Attr("tabindex") != "0" {
		t.Fatalf("window: %s", win.HTML())
	}
	if a, _ := dom.ActiveElement(); !a.Equal(win) {
		t.Fatal("opening moves focus to the window")
	}
	at := func(want string) {
		t.Helper()
		if got := styleOf(win); !strings.Contains(got, want) {
			t.Fatalf("style: got %q, want it to have %q", got, want)
		}
	}
	at("left: 300px; top: 200px; width: 400px; height: 300px") // centered

	// The title bar moves it, and it stays in the viewport.
	bar.Dispatch("pointerdown", dom.Event{X: 350, Y: 210})
	dom.Root().Dispatch("pointermove", dom.Event{X: 450, Y: 160})
	at("left: 400px; top: 150px")
	dom.Root().Dispatch("pointermove", dom.Event{X: 5000, Y: -5000})
	at("left: 600px; top: 0px")
	dom.Root().Dispatch("pointerup", dom.Event{})
	dom.Root().Dispatch("pointermove", dom.Event{X: 0, Y: 0})
	at("left: 600px; top: 0px")

	// The corner resizes it, between the smallest size and the edges.
	corner := first(t, win, "sopro-window-resize")
	corner.Dispatch("pointerdown", dom.Event{X: 1000, Y: 300})
	dom.Root().Dispatch("pointermove", dom.Event{X: 900, Y: 400})
	at("left: 600px; top: 0px; width: 300px; height: 400px")
	dom.Root().Dispatch("pointermove", dom.Event{X: 5000, Y: 5000})
	at("left: 600px; top: 0px; width: 400px; height: 700px")
	dom.Root().Dispatch("pointermove", dom.Event{X: 0, Y: 0})
	at("width: 200px; height: 120px")
	dom.Root().Dispatch("pointerup", dom.Event{})

	// The keyboard does both from the title bar.
	bar.Focus()
	prevented := false
	bar.Dispatch("keydown", dom.Event{KeyName: "ArrowLeft", DefaultPrevented: &prevented})
	bar.Key("ArrowDown")
	if !prevented {
		t.Fatal("an arrow on the title bar must not scroll the page")
	}
	at("left: 584px; top: 16px; width: 200px; height: 120px")
	bar.Dispatch("keydown", dom.Event{KeyName: "ArrowRight", Shift: true})
	bar.Dispatch("keydown", dom.Event{KeyName: "ArrowDown", Shift: true})
	at("left: 584px; top: 16px; width: 216px; height: 136px")
	bar.Dispatch("keydown", dom.Event{KeyName: "ArrowUp", Shift: true})
	bar.Dispatch("keydown", dom.Event{KeyName: "ArrowUp", Shift: true})
	at("height: 120px")

	// Escape closes it and focus goes back.
	win.Key("Escape")
	if open.Get() || len(n.ByClass("sopro-window")) != 0 {
		t.Fatalf("Escape must close the window: %s", n.HTML())
	}
	if a, _ := dom.ActiveElement(); !a.Equal(opener) {
		t.Fatal("closing returns focus to where it was")
	}
	if dom.LiveCallbacks() != closed {
		t.Fatalf("the window left %d listeners", dom.LiveCallbacks()-closed)
	}

	// It opens again where it was left.
	open.Set(true)
	win = first(t, n, "sopro-window")
	at("left: 584px; top: 16px; width: 216px; height: 120px")
	first(t, win, "sopro-btn").Click() // the close button
	if open.Get() {
		t.Fatal("the close button must close the window")
	}
}

func TestWindowsStack(t *testing.T) {
	a, b := reactive.NewSignal(true), reactive.NewSignal(true)
	n := render(t, ui.Box(
		ui.Window(a, "First", ui.Button("One")).At(10, 20).FixedSize(),
		ui.Window(b, "Second", ui.Button("Two")),
	))
	dom.Root().SetExtent(1000, 700)
	wins := n.ByClass("sopro-window")
	first, second := wins[0], wins[1]
	z := func(w dom.Node) string {
		_, rest, _ := strings.Cut(styleOf(w), "z-index: ")
		v, _, _ := strings.Cut(rest, ";")
		return v
	}
	if !strings.Contains(styleOf(first), "left: 10px; top: 20px") || len(first.ByClass("sopro-window-resize")) != 0 {
		t.Fatalf("a placed window of a fixed size: %s", first.HTML())
	}
	if z(first) >= z(second) {
		t.Fatalf("the last one opened is in front: %s, %s", z(first), z(second))
	}
	first.Dispatch("pointerdown", dom.Event{})
	if z(first) <= z(second) {
		t.Fatalf("touching a window brings it to the front: %s, %s", z(first), z(second))
	}
	second.Dispatch("focusin", dom.Event{})
	if z(first) >= z(second) {
		t.Fatalf("focus brings a window to the front: %s, %s", z(first), z(second))
	}
	// A fixed size ignores the keys that resize.
	bar := first.ByClass("sopro-window-bar")[0]
	bar.Dispatch("keydown", dom.Event{KeyName: "ArrowRight", Shift: true})
	if !strings.Contains(styleOf(first), "left: 10px; top: 20px; width: 420px; height: 320px") {
		t.Fatalf("fixed size: %s", styleOf(first))
	}
	// The viewport shrinks: both stay inside.
	dom.Root().SetExtent(300, 200)
	dom.Root().SetOverflow(false, false) // what tells the handlers of OnResize
	if !strings.Contains(styleOf(first), "left: 0px; top: 0px; width: 300px; height: 200px") {
		t.Fatalf("after the viewport shrank: %s", styleOf(first))
	}
	b.Set(false)
	a.Set(false)
}

// The browser reports a close after the fact. A dialog closed and opened
// again at once must stay open when that report arrives.
func TestDialogReopenedAtOnce(t *testing.T) {
	open := reactive.NewSignal(true)
	n := render(t, ui.Box(ui.Dialog(open, "Share", ui.Button("Copy"))))
	dialog := first(t, n, "sopro-dialog")
	open.Set(false)
	open.Set(true)
	dialog.Dispatch("close", dom.Event{}) // the report of the first close
	if !open.Get() || !dialog.HasAttr("open") {
		t.Fatalf("reopened dialog: %s", n.HTML())
	}
	dialog.CloseDialog() // Escape
	if open.Get() {
		t.Fatal("Escape must still close it")
	}
}
