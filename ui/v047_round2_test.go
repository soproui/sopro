package ui_test

import (
	"strings"
	"testing"
	"time"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/locale/ptbr"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
	"github.com/soproui/sopro/ui/icons"
)

func enter(n dom.Node, text string) {
	n.Dispatch("input", dom.Event{TargetValue: text})
}

func TestConfirmDialogParts(t *testing.T) {
	open, off, act := reactive.NewSignal(true), reactive.NewSignal(true), reactive.NewSignal("Turn on")
	did := 0
	n := render(t, ui.ConfirmDialog(open, "Service", func() { did++ }).LabelsOf(act, "Not now").
		Variant(ui.Warning).Disabled(off).Icon(icons.Info()).CloseLabel("Put away").
		TypedOf(reactive.NewSignal("SRV01")).IgnoreCase().TypedLabel(func(name string) string { return "Write " + name }))
	yes := buttonNamed(t, n, "Turn on")
	if !yes.HasClass("sopro-btn--warning") || len(n.ByClass("sopro-dialog-icon")) != 1 || !strings.Contains(n.HTML(), "Put away") ||
		first(t, n, "sopro-label").Text() != "Write SRV01" {
		t.Fatal(n.HTML())
	}
	enter(first(t, n, "sopro-input"), "srv01")
	form := first(t, n, "sopro-confirm-typed")
	if !yes.BoolProp("disabled") {
		t.Fatal("the condition of the application still holds it")
	}
	form.Dispatch("submit", dom.Event{})
	if did != 0 {
		t.Fatal("Enter went past the condition")
	}
	off.Set(false)
	act.Set("Turn off")
	if yes.BoolProp("disabled") || yes.Text() != "Turn off" {
		t.Fatal(yes.HTML())
	}
	yes.Click()
	if did != 1 || open.Get() {
		t.Fatal("not confirmed")
	}
}

func TestDialogsStayOpenInSilence(t *testing.T) {
	open := reactive.NewSignal(true)
	var answer func(error)
	n := render(t, ui.ConfirmDialog(open, "Go?", nil).Labels("Go", "No").Wait(func(done func(error)) { answer = done }))
	buttonNamed(t, n, "Go").Click()
	answer(ui.ErrKeepOpen)
	if !open.Get() || len(n.ByClass("sopro-alert")) != 0 || buttonNamed(t, n, "Go").BoolProp("disabled") {
		t.Fatal(n.HTML())
	}

	opened, form := reactive.NewSignal(true), ui.NewForm()
	name := ui.NewField(form, "name", "Ana")
	d := render(t, ui.FormDialog(opened, "New", form, func(done func(error)) { done(ui.ErrKeepOpen) }, ui.Input(name).Label("Name")).Labels("Save", "No"))
	first(t, d, "sopro-form").Dispatch("submit", dom.Event{})
	if !opened.Get() || !first(t, d, "sopro-form-error").HasAttr("hidden") {
		t.Fatal(d.HTML())
	}
}

func TestFormDialogParts(t *testing.T) {
	open, off, label := reactive.NewSignal(true), reactive.NewSignal(true), reactive.NewSignal("Create")
	form := ui.NewForm()
	name := ui.NewField(form, "name", "", ui.Required[string]("Say it"))
	n := render(t, ui.FormDialog(open, "Import", form, func(done func(error)) { done(nil) }, ui.Input(name).Label("Name")).
		LabelsOf(label, "No").Disabled(off).Variant(ui.Warning).CloseLabel("Put away"))
	send := buttonNamed(t, n, "Create")
	label.Set("Create 12")
	if send.Text() != "Create 12" || !send.BoolProp("disabled") || !send.HasClass("sopro-btn--warning") || !strings.Contains(n.HTML(), "Put away") {
		t.Fatal(n.HTML())
	}
	off.Set(false)
	if send.BoolProp("disabled") {
		t.Fatal("still held")
	}
	// The room of a message stays once it was shown.
	message := first(t, n, "sopro-field-error")
	if message.HasClass("was-shown") {
		t.Fatal("not shown yet")
	}
	first(t, n, "sopro-form").Dispatch("submit", dom.Event{})
	enter(first(t, n, "sopro-input"), "Ana")
	if message.Text() != "" || !message.HasClass("was-shown") {
		t.Fatal(message.HTML())
	}
}

func TestCardAlertAndListParts(t *testing.T) {
	text, open := reactive.NewSignal("one"), reactive.NewSignal(true)
	alert := render(t, ui.Alert(ui.Success, ui.Text("Detail")).TitleOf(text))
	card := render(t, ui.Card(ui.Text("Body")).Title("Filters").SubtitleOf(text).Open(open).Collapsible(ui.MD))
	dom.SetMedia(ui.MediaBelow(ui.MD), true)
	text.Set("two")
	if first(t, card, "sopro-card-subtitle").Text() != "two" || first(t, alert, "sopro-alert-title").Text() != "two" {
		t.Fatal(card.HTML(), alert.HTML())
	}
	if card.HasClass("sopro-card--closed") {
		t.Fatal("it starts open")
	}
	open.Set(false)
	if !card.HasClass("sopro-card--closed") {
		t.Fatal("closed from outside")
	}
	first(t, card, "sopro-card-toggle").Click()
	if !open.Get() {
		t.Fatal("its button writes the signal")
	}

	item := render(t, ui.ListItem("Created a user").Beside(ui.Text("· ana").Muted()).
		Under(ui.Text("Today"), ui.Text(" · failed")).End(ui.Text("14:30").Caption()).OnClick(func() {}))
	face := first(t, item, "sopro-list-face")
	if face.Text() != "Created a user· anaToday · failed14:30" || face.Tag() != "button" {
		t.Fatal(item.HTML())
	}
}

func TestFragmentAsAndPlaces(t *testing.T) {
	on := reactive.NewSignal(false)
	stack := render(t, ui.VBox(core.If(on, ui.Fragment(ui.Text("a"), ui.Text("b")), nil)).Gap(8).As("section"))
	on.Set(true)
	if stack.Tag() != "section" || stack.Text() != "ab" || !strings.Contains(stack.HTML(), "contents") {
		t.Fatal(stack.HTML())
	}
	form := ui.NewForm()
	row := render(t, ui.HBox(
		ui.Select(ui.NewField(form, "drive", "S"), ui.Option{Value: "S", Label: "S:"}).Label("Drive").Width(ui.Px(96)),
		ui.Input(ui.NewField(form, "share", "")).Label("Share").Grow(2)))
	fields := row.ByClass("sopro-field")
	if fields[0].Style("width") != "96px" || fields[1].Style("flex") != "2 1 0" {
		t.Fatal(row.HTML())
	}
	if !render(t, ui.Button("New").Icon(icons.Plus()).IconBelow(ui.SM)).HasClass("sopro-btn--bare-sm") {
		t.Fatal("no class")
	}
}

func TestFormatsOfTimeAndNumber(t *testing.T) {
	at := time.Date(2026, 3, 2, 14, 5, 9, 0, time.Local).Unix() // a Monday
	for got, want := range map[string]string{
		ui.FormatTime(at):                 "14:05",
		ui.FormatTimeSeconds(at):          "14:05:09",
		ui.FormatDateTimeSeconds(at):      "2026-03-02 14:05:09",
		ui.FormatWeekday(at):              "Monday",
		ui.FormatNumberUpTo(1, 1):         "1",
		ui.FormatNumberUpTo(1.5, 1) + "!": "1.5!",
		ui.FormatNumberUpTo(1200, 2):      "1,200",
		ui.FormatNumberUpTo(100, 0):       "100",
	} {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	if ui.FormatTime(0)+ui.FormatTimeSeconds(0)+ui.FormatDateTimeSeconds(0)+ui.FormatWeekday(0) != "" {
		t.Error("zero is no date")
	}
	ui.SetLocale(&ptbr.Locale)
	defer ui.SetLocale(nil)
	if ui.FormatWeekday(at) != "segunda-feira" || ui.FormatNumberUpTo(1.5, 2) != "1,5" {
		t.Error(ui.FormatWeekday(at), ui.FormatNumberUpTo(1.5, 2))
	}
}

func TestComboboxOptionsOf(t *testing.T) {
	options := reactive.NewSignalFunc([]ui.Option(nil), nil)
	form := ui.NewForm()
	city := ui.NewField(form, "city", "2")
	n := render(t, ui.Combobox(city).Label("City").OptionsOf(options))
	input := first(t, n, "sopro-combo-input")
	if input.Prop("value") != "2" {
		t.Fatal("a value without its label: " + input.Prop("value"))
	}
	options.Set([]ui.Option{{Value: "1", Label: "Recife"}, {Value: "2", Label: "Natal"}})
	if input.Prop("value") != "Natal" {
		t.Fatal(input.Prop("value"))
	}
	input.Click()
	options.Set([]ui.Option{{Value: "3", Label: "Belém"}})
	if got := n.ByRole("option"); len(got) != 1 || got[0].Text() != "Belém" || city.Get() != "2" {
		t.Fatal(n.HTML())
	}

	groups := ui.NewListField[string](form, "groups", nil)
	m := render(t, ui.MultiSelect(groups).Label("Groups").OptionsOf(options))
	box := first(t, m, "sopro-combo-input")
	box.Click()
	m.ByRole("option")[0].Click()
	if box.Attr("aria-expanded") != "true" || first(t, m, "sopro-chip").Text() != "Belém" {
		t.Fatal(m.HTML())
	}
	box.Click()
	if box.Attr("aria-expanded") != "false" {
		t.Fatal("a second press puts the list away")
	}
}

func TestGridRowsOnlySomePressed(t *testing.T) {
	rows := reactive.NewSignalFunc([]line{{1, "folder"}, {2, "file"}}, nil)
	pressed := ""
	g := lineGrid(rows).OnRowClickIf(func(l line) bool { return l.ID == 1 }, func(l line) { pressed = l.Name }).Cards().CardsSkipEmpty()
	n := render(t, g)
	trs := n.ByClass("sopro-datagrid-row")
	a, b := trs[0].ChildNodes()[0], trs[1].ChildNodes()[0]
	if !a.HasClass("sopro-datagrid-press") || b.HasClass("sopro-datagrid-press") || b.HasAttr("tabindex") {
		t.Fatal(n.HTML())
	}
	a.Click()
	b.Click()
	if pressed != "folder" || !strings.Contains(n.HTML(), "sopro-datagrid--skip") {
		t.Fatal(pressed)
	}
}

func TestDrawerSticky(t *testing.T) {
	n := render(t, ui.Drawer(reactive.NewSignal(true), "Order").Docked(ui.LG).Sticky(ui.Px(72)).Class("mine").Start())
	if !n.HasClass("sopro-drawer--sticky") || !n.HasClass("mine") || !n.HasClass("sopro-drawer--start") || n.Style("--sopro-panel-top") != "72px" {
		t.Fatal(n.HTML())
	}
}

func TestThemeOfAPartWithItsScheme(t *testing.T) {
	t.Cleanup(func() { ui.SetTheme(nil); ui.SetScheme(ui.Light); dom.SetComputed("--sopro-surface", "") })
	dom.SetComputed("--sopro-surface", "#ffffff")
	ui.SetThemes(ui.NewTheme().Primary("#0b5cad").Surface("#FFF"), ui.NewTheme().Primary("#5aa9f5").Background("#001122").FontMono("Code"))
	if got := dom.Root().Style("--sopro-surface"); got != "" {
		t.Fatal("a color the document already has was written: " + got)
	}
	n := render(t, admin.Sidebar().Theme(ui.NewTheme().Background("#0b2545")).Scheme(ui.Dark))
	if n.Style("--sopro-primary") != "#5aa9f5" || n.Style("--sopro-background") != "#0b2545" || n.Style("--sopro-font-mono") != "Code" {
		t.Fatal(n.HTML())
	}
	ui.SetScheme(ui.Dark)
	ui.SetThemes(nil, ui.NewTheme().Primary("#ff0000"))
	if n.Style("--sopro-primary") != "#ff0000" || n.Style("--sopro-font-mono") != "" || n.Style("--sopro-background") != "#0b2545" {
		t.Fatal(n.HTML())
	}
	ui.SetTheme(nil)
	if n.Style("--sopro-primary") != "" {
		t.Fatal("what SetThemes wrote stayed: " + n.HTML())
	}
}
