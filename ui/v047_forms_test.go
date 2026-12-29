package ui_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func buttonNamed(t *testing.T, n dom.Node, text string) dom.Node {
	t.Helper()
	for _, b := range n.ByClass("sopro-btn") {
		if b.Text() == text {
			return b
		}
	}
	t.Fatalf("no button %q in %s", text, n.HTML())
	return dom.Node{}
}

func TestButtonBusyAndLabelOf(t *testing.T) {
	busy, off, text := reactive.NewSignal(false), reactive.NewSignal(false), reactive.NewSignal("Start")
	n := render(t, ui.Button("").LabelOf(text).Disabled(off).Busy(busy))
	if n.Text() != "Start" || n.BoolProp("disabled") {
		t.Fatal(n.HTML())
	}
	busy.Set(true)
	if !n.BoolProp("disabled") || n.Attr("aria-busy") != "true" || len(n.ByClass("sopro-spinner")) != 1 {
		t.Fatal("busy: " + n.HTML())
	}
	off.Set(true)
	busy.Set(false)
	if !n.BoolProp("disabled") || n.HasAttr("aria-busy") {
		t.Fatal("still disabled by the other value: " + n.HTML())
	}
	off.Set(false)
	text.Set("Stop")
	if n.BoolProp("disabled") || n.Text() != "Stop" {
		t.Fatal(n.HTML())
	}
}

func TestDialogTitleWidthAndPersistent(t *testing.T) {
	open, title := reactive.NewSignal(true), reactive.NewSignal("Restarting")
	n := render(t, ui.Dialog(open, "", ui.Text("Wait")).TitleOf(title).Width(ui.Px(640)).Persistent())
	title.Set("Almost there")
	if first(t, n, "sopro-dialog-title").Text() != "Almost there" || !strings.Contains(n.HTML(), "640px") {
		t.Fatal(n.HTML())
	}
	if len(n.ByClass("sopro-btn")) != 0 {
		t.Fatal("there is no button to close it")
	}
	prevented := false
	n.Dispatch("cancel", dom.Event{DefaultPrevented: &prevented})
	n.Click() // the backdrop
	if !prevented || !open.Get() {
		t.Fatal("Escape or the backdrop closed it")
	}
	n.CloseDialog() // a browser that insists
	if !open.Get() || !n.HasAttr("open") {
		t.Fatal("it did not come back")
	}
	open.Set(false)
	if n.HasAttr("open") {
		t.Fatal("the application closes it")
	}
}

func TestFormDialog(t *testing.T) {
	open := reactive.NewSignal(false)
	form := ui.NewForm()
	name := ui.NewField(form, "name", "", ui.Required[string]("A name is required"))
	var done func(error)
	sends := 0
	n := render(t, ui.FormDialog(open, "New customer", form, func(d func(error)) { sends++; done = d },
		ui.Input(name).Label("Name")).Labels("Create", "Back"))

	open.Set(true)
	field := first(t, n, "sopro-input")
	if a, _ := dom.ActiveElement(); !a.Equal(field) {
		t.Fatalf("the focus is on %s", a.HTML())
	}
	view := first(t, n, "sopro-form")
	if create := buttonNamed(t, n, "Create"); create.Attr("form") != view.Attr("id") || create.Attr("type") != "submit" {
		t.Fatal("the button is not of the form: " + create.HTML())
	}
	view.Dispatch("submit", dom.Event{})
	if sends != 0 {
		t.Fatal("an invalid form was sent")
	}
	typeIn(field, "Ana")
	view.Dispatch("submit", dom.Event{})
	if sends != 1 || !buttonNamed(t, n, "Create").BoolProp("disabled") || !buttonNamed(t, n, "Back").BoolProp("disabled") {
		t.Fatal("sending: " + n.HTML())
	}
	n.Click()
	if !open.Get() {
		t.Fatal("closed while it was sending")
	}
	done(fieldErrors{"name": "Taken"})
	if !open.Get() || first(t, n, "sopro-field-error").Text() != "Taken" {
		t.Fatal("a refusal: " + n.HTML())
	}
	view.Dispatch("submit", dom.Event{}) // the message of the server goes when the value changes
	typeIn(field, "Bia")
	view.Dispatch("submit", dom.Event{})
	done(nil)
	if open.Get() || name.Get() != "" || form.Dirty().Get() {
		t.Fatalf("after it: open=%v name=%q", open.Get(), name.Get())
	}

	// To edit, the values are given before opening; giving up brings them back.
	name.Init("Carla")
	open.Set(true)
	typeIn(first(t, n, "sopro-input"), "")
	form.SetError(errors.New("refused"))
	buttonNamed(t, n, "Back").Click()
	if name.Get() != "Carla" || form.Error().Get() != "" {
		t.Fatalf("after giving up: %q %q", name.Get(), form.Error().Get())
	}
}

func TestConfirmDialogWaitAndTyped(t *testing.T) {
	open, name := reactive.NewSignal(true), reactive.NewSignal("example.com")
	var done func(error)
	sends := 0
	n := render(t, ui.ConfirmDialog(open, "Delete?", nil).Labels("Delete", "Cancel").
		Wait(func(d func(error)) { sends++; done = d }).TypedOf(name))
	field, del := first(t, n, "sopro-input"), buttonNamed(t, n, "Delete")
	if a, _ := dom.ActiveElement(); !a.Equal(field) || !del.BoolProp("disabled") {
		t.Fatal("the name is what is asked for first")
	}
	form := first(t, n, "sopro-confirm-typed")
	typeIn(field, "example")
	form.Dispatch("submit", dom.Event{})
	if sends != 0 {
		t.Fatal("confirmed with another name")
	}
	typeIn(field, " example.com ")
	form.Dispatch("submit", dom.Event{})
	del.Click()
	if sends != 1 || !del.BoolProp("disabled") {
		t.Fatalf("sends = %d", sends)
	}
	done(errors.New("In use"))
	if !open.Get() || first(t, n, "sopro-alert").Text() != "In use" || del.BoolProp("disabled") {
		t.Fatal("a refusal: " + n.HTML())
	}
	del.Click()
	done(nil)
	if open.Get() {
		t.Fatal("it stays open")
	}
	open.Set(true)
	if len(n.ByClass("sopro-alert")) != 0 || !buttonNamed(t, n, "Delete").BoolProp("disabled") {
		t.Fatal("it did not open clean: " + n.HTML())
	}
}

func TestDrawerDocked(t *testing.T) {
	dom.Reset()
	narrow := ui.MediaBelow(ui.XL)
	open := reactive.NewSignal(false)
	n := render(t, ui.Drawer(open, "Order", ui.Button("Inside")).Docked(ui.XL))
	open.Set(true)
	if a, ok := dom.ActiveElement(); !n.HasClass("sopro-drawer--docked") || !n.HasAttr("open") || ok && n.Contains(a) {
		t.Fatal("beside the page the focus stays: " + n.HTML())
	}
	n.Click()
	if !open.Get() {
		t.Fatal("a click inside closed it")
	}
	dom.SetMedia(narrow, true)
	if a, _ := dom.ActiveElement(); n.HasClass("sopro-drawer--docked") || !open.Get() || !n.Contains(a) {
		t.Fatal("over the page it is modal: " + n.HTML())
	}
	dom.SetMedia(narrow, false)
	if !n.HasClass("sopro-drawer--docked") || !open.Get() || !n.HasAttr("open") {
		t.Fatal("back beside the page: " + n.HTML())
	}
	first(t, n, "sopro-btn").Click()
	if open.Get() || n.HasAttr("open") {
		t.Fatal("the close button")
	}
}

func TestToastsOverADialog(t *testing.T) {
	toasts, open := ui.NewToaster(), reactive.NewSignal(false)
	n := render(t, ui.VBox(ui.Dialog(open, "Edit"), toasts.View()))
	region := first(t, n, "sopro-toasts")
	open.Set(true)
	if region.HasAttr("data-raised") {
		t.Fatal("there is nothing to show")
	}
	toasts.Error("Refused")
	if region.Attr("data-raised") != "1" {
		t.Fatal("a message is shown over what is open")
	}
	open.Set(false)
	open.Set(true)
	if region.Attr("data-raised") != "2" {
		t.Fatal("and over a dialog that opens after it")
	}
}

func TestFreeValues(t *testing.T) {
	form := ui.NewForm()
	dns := ui.NewField(form, "dns", "")
	n := render(t, ui.Combobox(dns, ui.Option{Value: "8.8.8.8", Label: "Google"}, ui.Option{Value: "1.1.1.1", Label: "Cloudflare"}).Free().Label("DNS"))
	field := first(t, n, "sopro-combo-input")
	typeIn(field, "10.0.0.1")
	field.Dispatch("blur", dom.Event{})
	if dns.Get() != "10.0.0.1" || field.Prop("value") != "10.0.0.1" {
		t.Fatalf("free: %q", dns.Get())
	}
	typeIn(field, "Google")
	field.Dispatch("blur", dom.Event{})
	if dns.Get() != "8.8.8.8" || field.Prop("value") != "Google" {
		t.Fatalf("the label of an option: %q %q", dns.Get(), field.Prop("value"))
	}
	field.Click()
	field.Dispatch("keydown", dom.Event{KeyName: "ArrowUp"})
	field.Dispatch("keydown", dom.Event{KeyName: "Enter"})
	if dns.Get() != "1.1.1.1" {
		t.Fatalf("the last suggestion: %q", dns.Get())
	}

	paths := ui.NewListField[string](form, "paths", nil)
	n = render(t, ui.MultiSelect(paths).Free().Label("Folders"))
	field = first(t, n, "sopro-combo-input")
	for _, p := range []string{"/a", " /b ", "/a"} {
		typeIn(field, p)
		prevented := false
		field.Dispatch("keydown", dom.Event{KeyName: "Enter", DefaultPrevented: &prevented})
		if !prevented {
			t.Fatal("Enter submitted the form")
		}
	}
	typeIn(field, "/c")
	field.Dispatch("blur", dom.Event{})
	if got := strings.Join(paths.Get(), ","); got != "/a,/b,/c" || field.Prop("value") != "" {
		t.Fatalf("folders = %q", got)
	}
	field.Dispatch("keydown", dom.Event{KeyName: "Enter", DefaultPrevented: new(bool)})
	if len(paths.Get()) != 3 {
		t.Fatal("an empty text was added")
	}
}

func TestOptionsThatChange(t *testing.T) {
	form := ui.NewForm()
	city := ui.NewField(form, "city", "sp")
	options := reactive.NewSignalFunc[[]ui.Option](nil, nil)
	n := render(t, ui.Select(city).Empty("Any").OptionsOf(options).Label("City"))
	sel := first(t, n, "sopro-select")
	options.Set([]ui.Option{{Value: "rj", Label: "Rio"}, {Value: "sp", Label: "São Paulo"}})
	if sel.Text() != "AnyRioSão Paulo" || sel.Prop("value") != "sp" {
		t.Fatalf("%q %s", sel.Prop("value"), sel.HTML())
	}
	n = render(t, ui.RadioGroup(city).OptionsOf(options).Extra("sp", ui.Text("beside")).Label("City").HideLabel())
	if len(n.ByClass("sopro-radio")) != 2 || !strings.HasSuffix(first(t, n, "sopro-check-row").Text(), "beside") ||
		!first(t, n, "sopro-label").HasClass("sopro-sr-only") {
		t.Fatal(n.HTML())
	}
	options.Set(nil)
	if len(n.ByClass("sopro-radio")) != 0 || city.Get() != "sp" {
		t.Fatal("the field keeps its value")
	}
	tags := ui.NewListField(form, "tags", []string{"sp"})
	n = render(t, ui.CheckboxGroup(tags).OptionsOf(options).Label("Tags"))
	options.Set([]ui.Option{{Value: "a", Label: "A"}, {Value: "sp", Label: "SP"}})
	first(t, n, "sopro-checkbox").Dispatch("change", dom.Event{TargetChecked: true})
	if strings.Join(tags.Get(), ",") != "a,sp" {
		t.Fatalf("tags = %v", tags.Get())
	}
}

func TestTreeOfKeepsWhatWasOpen(t *testing.T) {
	leaf := func(id string) ui.TreeNode { return ui.TreeNode{ID: id, Label: id} }
	nodes := reactive.NewSignalFunc([]ui.TreeNode{{ID: "a", Label: "a", Children: []ui.TreeNode{leaf("a1")}}, leaf("b")}, nil)
	n := render(t, ui.VBox(ui.TreeOf(nodes).Label("Folders")))
	items := func() []dom.Node { return n.ByRole("treeitem") }
	items()[0].Focus()
	items()[0].Dispatch("keydown", dom.Event{KeyName: "ArrowRight"})
	if len(items()) != 3 {
		t.Fatalf("open: %d", len(items()))
	}
	nodes.Set([]ui.TreeNode{leaf("0"), {ID: "a", Label: "a", Children: []ui.TreeNode{leaf("a1"), leaf("a2")}}, leaf("b")})
	if len(items()) != 5 {
		t.Fatalf("it closed: %d items", len(items()))
	}
	if a, _ := dom.ActiveElement(); a.Attr("data-id") != "a" || !n.Contains(a) {
		t.Fatalf("the focus went to %s", a.HTML())
	}
}

func TestFieldTexts(t *testing.T) {
	form := ui.NewForm()
	pass, limit, on := ui.NewField(form, "pass", ""), ui.NewField(form, "limit", 0), ui.NewField(form, "on", true)
	label, hint := reactive.NewSignal("Name"), reactive.NewSignal("ana")
	entered := 0
	n := render(t, ui.VBox(
		ui.Input(pass).LabelOf(label).PlaceholderOf(hint).Autofocus().OnEnter(func() { entered++ }),
	))
	field := first(t, n, "sopro-input")
	label.Set("Folder")
	hint.Set("docs")
	if a, _ := dom.ActiveElement(); !a.Equal(field) || first(t, n, "sopro-label").Text() != "Folder" || field.Attr("placeholder") != "docs" {
		t.Fatal(n.HTML())
	}
	field.Dispatch("keydown", dom.Event{KeyName: "Enter", IsComposing: true})
	field.Dispatch("keydown", dom.Event{KeyName: "Enter"})
	if entered != 1 {
		t.Fatalf("entered = %d", entered)
	}

	n = render(t, ui.PasswordInput(pass).Label("Password"))
	field, eye := first(t, n, "sopro-input"), first(t, n, "sopro-input-clear")
	eye.Click()
	if field.Attr("type") != "text" || eye.Attr("aria-pressed") != "true" || eye.Attr("aria-label") != "Show password" {
		t.Fatal(n.HTML())
	}
	eye.Click()
	if field.Attr("type") != "password" {
		t.Fatal(n.HTML())
	}

	n = render(t, ui.NumberInput(limit).EmptyAt(0).Min(5).Label("Limit"))
	field = first(t, n, "sopro-input")
	if field.Prop("value") != "" {
		t.Fatalf("shown = %q", field.Prop("value"))
	}
	typeIn(field, "3")
	field.Dispatch("blur", dom.Event{})
	if limit.Get() != 5 {
		t.Fatalf("limit = %d", limit.Get())
	}
	typeIn(field, "")
	field.Dispatch("blur", dom.Event{})
	if limit.Get() != 0 || field.Prop("value") != "" {
		t.Fatalf("empty = %d %q", limit.Get(), field.Prop("value"))
	}

	n = render(t, ui.Switch(on).Variant(ui.Warning).Attr("aria-label", "Public"))
	if !first(t, n, "sopro-switch").HasClass("sopro-switch--warning") || len(n.ByClass("sopro-check")[0].ChildNodes()) != 1 {
		t.Fatal("a switch without a label draws no place for one: " + n.HTML())
	}
}
