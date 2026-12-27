package ui_test

import (
	"strings"
	"testing"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

func TestThemeWritesOnlyTokens(t *testing.T) {
	dom.Reset()
	ui.SetTheme(ui.NewTheme().Primary("#111").BorderRadius(6).Density(ui.Compact).FontSize(15))
	want := `style="--sopro-primary: #111; --sopro-radius-md: 6px; --sopro-density: 0.8889; --sopro-control-base: 36px; --sopro-font-size: 15px"`
	if got := dom.Root().HTML(); !strings.Contains(got, want) {
		t.Fatalf("root = %s\nwant it to contain %s", got, want)
	}
	// Replacing a theme removes the tokens the new one does not set.
	ui.SetTheme(ui.NewTheme().Primary("#222").Primary("#333"))
	if got := dom.Root().HTML(); !strings.Contains(got, `<html style="--sopro-primary: #333">`) {
		t.Fatalf("root after replace = %s", got)
	}
	ui.SetTheme(nil)
	ui.SetScheme(ui.Dark)
	if got := dom.Root().HTML(); !strings.HasPrefix(got, `<html data-sopro-scheme="dark">`) {
		t.Fatalf("root after reset = %s", got)
	}
}

func TestScopedThemeAndScheme(t *testing.T) {
	n := render(t, ui.Box().Theme(ui.NewTheme().Primary("#abc")).Scheme(ui.Dark))
	wantHTML(t, n, `<div class="sopro-box sopro-theme" data-sopro-scheme="dark" style="--sopro-primary: #abc"></div>`)
}

func TestWidgetMarkup(t *testing.T) {
	n := render(t, ui.Card(
		ui.Button("Save").Variant(ui.Primary).Size(ui.Small).BorderRadius(12),
		ui.IconButton(icons.Close()).Label("Close"),
		ui.Badge("3").Variant(ui.Danger),
		ui.Alert(ui.Danger, ui.Text("Failed")),
		ui.Alert(ui.Info, ui.Text("Saved")),
		ui.Spinner("Loading"),
		ui.Avatar("ana maria  lima"),
		ui.Avatar("Émile").Image("/e.png").Size(ui.Large),
		ui.Divider(),
	))
	c := n.ChildNodes()
	wantHTML(t, c[0], `<button class="sopro-btn sopro-btn--primary sopro-btn--sm" type="button" style="border-radius: 12px">Save</button>`)
	if c[1].Attr("aria-label") != "Close" || !c[1].HasClass("sopro-btn--icon") || len(c[1].ByClass("sopro-icon")) != 1 {
		t.Errorf("icon button = %s", c[1].HTML())
	}
	wantHTML(t, c[2], `<span class="sopro-badge sopro-badge--danger">3</span>`)
	if c[3].Attr("role") != "alert" || c[4].Attr("role") != "status" {
		t.Errorf("alert roles = %q, %q; want alert, status", c[3].Attr("role"), c[4].Attr("role"))
	}
	wantHTML(t, c[5], `<span class="sopro-spinner" role="status" aria-label="Loading"></span>`)
	wantHTML(t, c[6], `<span class="sopro-avatar" role="img" aria-label="ana maria  lima">al</span>`)
	if c[7].Text() != "É" || c[7].ChildNodes()[1].Attr("src") != "/e.png" || !c[7].HasClass("sopro-avatar--lg") {
		t.Errorf("avatar with image = %s", c[7].HTML())
	}
	// A broken image hides itself, leaving the initials.
	img := c[7].ChildNodes()[1]
	img.Dispatch("error", dom.Event{})
	if !strings.Contains(img.HTML(), "display: none") {
		t.Errorf("broken image still visible: %s", img.HTML())
	}
	if c[8].Tag() != "hr" {
		t.Errorf("divider tag = %s", c[8].Tag())
	}
}

func TestDropdown(t *testing.T) {
	var picked []string
	base := dom.LiveCallbacks()
	n := render(t, ui.Box(
		ui.Dropdown(ui.Text("Account"),
			ui.MenuItem("Profile").OnClick(func() { picked = append(picked, "profile") }),
			ui.MenuItem("Sign out").OnClick(func() { picked = append(picked, "signout") }),
		).AlignEnd(),
		ui.Button("Elsewhere"),
	))
	wrapper := n.ChildNodes()[0]
	trigger := wrapper.ChildNodes()[0]
	closedCallbacks := dom.LiveCallbacks()
	menu := func() []dom.Node { return wrapper.ByClass("sopro-menu") }
	focused := func() string {
		a, _ := dom.ActiveElement()
		return a.Text()
	}

	if trigger.Attr("aria-expanded") != "false" || trigger.Attr("aria-haspopup") != "menu" || len(menu()) != 0 {
		t.Fatalf("closed dropdown = %s", wrapper.HTML())
	}
	if !wrapper.HasClass("sopro-dropdown--end") {
		t.Fatal("AlignEnd class missing")
	}

	trigger.Click()
	if trigger.Attr("aria-expanded") != "true" || len(menu()) != 1 || menu()[0].Attr("role") != "menu" {
		t.Fatalf("open dropdown = %s", wrapper.HTML())
	}
	if focused() != "Profile" {
		t.Fatalf("focus after open = %q, want Profile", focused())
	}
	menu()[0].Key("ArrowDown")
	if focused() != "Sign out" {
		t.Fatalf("focus after ArrowDown = %q", focused())
	}
	menu()[0].Key("ArrowDown") // wraps
	menu()[0].Key("ArrowUp")
	if focused() != "Sign out" {
		t.Fatalf("focus after wrap = %q", focused())
	}

	// Escape closes and returns focus to the trigger.
	a, _ := dom.ActiveElement()
	a.Key("Escape")
	if len(menu()) != 0 || focused() != "Account" || dom.LiveCallbacks() != closedCallbacks {
		t.Fatalf("after Escape: menus = %d, focus = %q, callbacks = %d (want %d)",
			len(menu()), focused(), dom.LiveCallbacks(), closedCallbacks)
	}

	// Selecting an item runs its handler and closes the menu.
	trigger.Click()
	menu()[0].ChildNodes()[1].Click()
	if len(picked) != 1 || picked[0] != "signout" || len(menu()) != 0 {
		t.Fatalf("after select: picked = %v, menus = %d", picked, len(menu()))
	}

	// A click outside closes it.
	trigger.Click()
	n.ChildNodes()[1].Click()
	if len(menu()) != 0 {
		t.Fatal("outside click did not close the menu")
	}
	_ = base
}

func TestDialog(t *testing.T) {
	open := reactive.NewSignal(false)
	confirmed := false
	n := render(t, ui.Dialog(open, "Delete item", ui.Text("Sure?")).
		CloseLabel("Dismiss").
		Footer(ui.Button("Delete").OnClick(func() { confirmed = true; open.Set(false) })))

	if n.Tag() != "dialog" || n.HasAttr("open") || n.Text() != "" {
		t.Fatalf("closed dialog = %s", n.HTML())
	}

	open.Set(true)
	if !n.HasAttr("open") {
		t.Fatal("dialog did not open")
	}
	titles := n.ByClass("sopro-dialog-title")
	if len(titles) != 1 || titles[0].Text() != "Delete item" || titles[0].Attr("id") != n.Attr("aria-labelledby") {
		t.Fatalf("dialog is not labelled by its title: %s", n.HTML())
	}
	// The browser focuses the first focusable element: the close button.
	if a, _ := dom.ActiveElement(); a.Attr("aria-label") != "Dismiss" {
		t.Fatalf("focused element = %s", a.HTML())
	}

	// The close button.
	a, _ := dom.ActiveElement()
	a.Click()
	if open.Get() || n.HasAttr("open") || n.Text() != "" {
		t.Fatalf("after close button: open = %v, dialog = %s", open.Get(), n.HTML())
	}

	// A footer action.
	open.Set(true)
	buttons := n.ByClass("sopro-btn")
	buttons[len(buttons)-1].Click()
	if !confirmed || open.Get() {
		t.Fatal("footer action did not run or did not close")
	}

	// Escape: the browser closes the dialog and fires "close".
	open.Set(true)
	n.CloseDialog()
	if open.Get() {
		t.Fatal("native close did not update the signal")
	}

	// A click on the dialog element itself is a click on the backdrop.
	open.Set(true)
	titles = n.ByClass("sopro-dialog-title")
	titles[0].Click() // inside: stays open
	if !open.Get() {
		t.Fatal("click inside the dialog closed it")
	}
	n.Click()
	if open.Get() {
		t.Fatal("backdrop click did not close the dialog")
	}
}

func TestDialogInitiallyOpen(t *testing.T) {
	n := render(t, ui.Dialog(reactive.NewSignal(true), "Hello"))
	if !n.HasAttr("open") {
		t.Fatal("a dialog whose signal starts true must open on mount")
	}
}
