package ui_test

import (
	"testing"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func TestSubmitCommitsWhatWasSentNotLaterEdits(t *testing.T) {
	form := ui.NewForm()
	name := ui.NewField(form, "name", "Ana")
	var done func(error)
	name.Set("Ana Maria")
	form.Submit(func(d func(error)) { done = d })
	name.Set("Ana Clara") // edited while the request is in flight
	done(nil)
	if !form.Dirty().Get() {
		t.Fatal("an edit made during the request must stay dirty")
	}
	name.Set("Ana Maria")
	if form.Dirty().Get() {
		t.Fatal("the value that was sent must be the new initial one")
	}
}

func TestValidateRunsEachValidatorOnce(t *testing.T) {
	form := ui.NewForm()
	calls := 0
	ui.NewField(form, "name", "", func(string) string { calls++; return "bad" })
	if form.Validate() {
		t.Fatal("the form must be invalid")
	}
	if calls != 1 {
		t.Fatalf("validator ran %d times, want 1", calls)
	}
}

func TestRemovedAndDisabledFieldsDoNotBlockTheForm(t *testing.T) {
	form := ui.NewForm()
	gone := ui.NewField(form, "gone", "", ui.Required[string]("required"))
	off := ui.NewField(form, "off", "", ui.Required[string]("required"))
	disabled := reactive.NewSignal(true)
	n := render(t, form.View(func(func(error)) {}, ui.Input(off).Label("Off").Disabled(disabled)))

	gone.Set("x")
	if !form.Dirty().Get() {
		t.Fatal("the form must be dirty")
	}
	gone.Set("")
	if form.Validate() {
		t.Fatal("a required empty field must fail")
	}
	gone.Set("x")
	gone.Remove()
	if form.Dirty().Get() {
		t.Fatal("a removed field must not keep the form dirty")
	}
	if !form.Validate() {
		t.Fatalf("a disabled field must not be validated: %s", n.HTML())
	}
	disabled.Set(false)
	if form.Validate() {
		t.Fatal("once enabled the field is validated again")
	}
}

func TestPaginationClampsAPagePastTheEnd(t *testing.T) {
	page, pages := reactive.NewSignal(10), reactive.NewSignal(10)
	n := render(t, ui.Pagination(page, pages))
	pages.Set(3)
	status := first(t, n, "sopro-pagination-status").Text()
	buttons := n.ByClass("sopro-btn")
	if status != "Page 3 of 3" || !buttons[1].BoolProp("disabled") {
		t.Fatalf("status = %q, next disabled = %v", status, buttons[1].BoolProp("disabled"))
	}
	buttons[0].Click()
	if page.Get() != 2 {
		t.Fatalf("previous from a page past the end = %d, want 2", page.Get())
	}
}

func TestTabsWithDuplicateIDsAndManualActivation(t *testing.T) {
	selected := reactive.NewSignal("a")
	builds := 0
	content := func() core.Component { builds++; return ui.Text("panel") }
	n := render(t, ui.Tabs(selected,
		ui.Tab{ID: "a", Label: "A", Content: content},
		ui.Tab{ID: "a", Label: "Again", Content: content},
		ui.Tab{ID: "b", Label: "B", Content: content},
	).Manual())
	tabs := n.ByClass("sopro-tab")
	seen := map[string]bool{}
	for _, tab := range tabs {
		if id := tab.Attr("id"); seen[id] {
			t.Fatalf("duplicate DOM id %q", id)
		} else {
			seen[id] = true
		}
	}
	if got := first(t, n, "sopro-tabpanel").Attr("aria-labelledby"); got != tabs[0].Attr("id") {
		t.Fatalf("panel labelled by %q, want %q", got, tabs[0].Attr("id"))
	}

	tabs[0].Focus()
	list := first(t, n, "sopro-tablist")
	list.Key("ArrowRight")
	list.Key("ArrowRight")
	active, _ := dom.ActiveElement()
	if !active.Equal(tabs[2]) || selected.Get() != "a" || builds != 1 {
		t.Fatalf("manual arrows: focus on B = %v, selected = %q, builds = %d", active.Equal(tabs[2]), selected.Get(), builds)
	}
	tabs[2].Click()
	if selected.Get() != "b" || builds != 2 {
		t.Fatalf("click: selected = %q, builds = %d", selected.Get(), builds)
	}
}

func TestDropdownMenuPattern(t *testing.T) {
	n := render(t, ui.Box(ui.Dropdown(ui.Text("Account"),
		ui.MenuItem("Profile"), ui.MenuItem("Preferences"), ui.MenuItem("Sign out"))))
	wrapper := n.ChildNodes()[0]
	trigger := wrapper.ChildNodes()[0]
	focused := func() string {
		a, _ := dom.ActiveElement()
		return a.Text()
	}
	trigger.Click()
	menu := first(t, wrapper, "sopro-menu")
	if menu.Attr("aria-labelledby") == "" || menu.Attr("aria-labelledby") != trigger.Attr("id") {
		t.Fatalf("menu is not named by its button: %s", wrapper.HTML())
	}
	for _, item := range menu.ChildNodes() {
		if item.Attr("tabindex") != "-1" {
			t.Fatalf("menu items must be out of the Tab order: %s", menu.HTML())
		}
	}
	menu.Key("End")
	if focused() != "Sign out" {
		t.Fatalf("End: focus = %q", focused())
	}
	menu.Key("Home")
	menu.Key("p") // from Profile, the next item starting with p
	if focused() != "Preferences" {
		t.Fatalf("type-ahead: focus = %q", focused())
	}
	menu.Key("s")
	if focused() != "Sign out" {
		t.Fatalf("type-ahead s: focus = %q", focused())
	}
	menu.Key("Tab")
	if len(wrapper.ByClass("sopro-menu")) != 0 || trigger.Attr("aria-expanded") != "false" {
		t.Fatal("Tab must close the menu")
	}

	labelled := render(t, ui.Box(ui.Dropdown(ui.Text(""), ui.MenuItem("One")).Label("More actions")))
	labelled.ChildNodes()[0].ChildNodes()[0].Click()
	if first(t, labelled, "sopro-menu").Attr("aria-label") != "More actions" {
		t.Fatal("a labelled dropdown names its menu with the label")
	}
}

func TestToastStaysWhileFocusedOrHovered(t *testing.T) {
	toasts := ui.NewToaster()
	n := render(t, toasts.View())
	toasts.Info("Saved")
	item := first(t, n, "sopro-toast")
	dom.Advance(4000)
	item.Dispatch("focusin", dom.Event{})
	dom.Advance(60000)
	if len(n.ByClass("sopro-toast")) != 1 {
		t.Fatal("a toast with focus inside must stay")
	}
	item.Dispatch("focusout", dom.Event{})
	dom.Advance(4999)
	if len(n.ByClass("sopro-toast")) != 1 {
		t.Fatal("the time starts again when focus leaves")
	}
	dom.Advance(1)
	if len(n.ByClass("sopro-toast")) != 0 {
		t.Fatal("the toast must expire after focus leaves")
	}
}

func TestFocusSkipsHiddenAndInertSubtrees(t *testing.T) {
	n := render(t, ui.Box(
		ui.Box(ui.Button("Hidden")).Attr("hidden", ""),
		ui.Box(ui.Button("Inert")).Attr("inert", ""),
		ui.Button("Shown"),
	))
	if !ui.FocusFirst(n) {
		t.Fatal("there is a focusable button")
	}
	if a, _ := dom.ActiveElement(); a.Text() != "Shown" {
		t.Fatalf("focus went to %q", a.Text())
	}
}
