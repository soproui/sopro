package ui_test

import (
	"testing"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

// pressTakesFocus gives n the press of a mouse button and says whether the browser
// would then move the focus.
func pressTakesFocus(n dom.Node) (movesFocus bool) {
	prevented := false
	n.Dispatch("mousedown", dom.Event{DefaultPrevented: &prevented})
	return !prevented
}

// The number is not changed by the wheel: the control is read-only for the
// moment in which the browser decides what the wheel does.
func TestNumberInputLeavesTheWheelToThePage(t *testing.T) {
	days := ui.NewField(ui.NewForm(), "days", 90)
	input := first(t, render(t, ui.NumberInput(days).Label("Days").Min(1)), "sopro-input")
	prevented := false
	input.Dispatch("wheel", dom.Event{DefaultPrevented: &prevented})
	if !input.BoolProp("readOnly") || prevented {
		t.Fatalf("under the wheel: read-only %v, page held %v", input.BoolProp("readOnly"), prevented)
	}
	input.Dispatch("wheel", dom.Event{}) // a wheel gives many
	dom.Advance(1)
	if input.BoolProp("readOnly") || days.Get() != 90 {
		t.Fatalf("after it: read-only %v, %d", input.BoolProp("readOnly"), days.Get())
	}

	fixed := first(t, render(t, ui.NumberInput(days).Label("Days").ReadOnly(reactive.NewSignal(true))), "sopro-input")
	fixed.Dispatch("wheel", dom.Event{})
	dom.Advance(1)
	if !fixed.BoolProp("readOnly") {
		t.Fatal("the wheel made a read-only control writable")
	}
}

// Pressing a button of a form does not take the focus from the field before
// the click: the message that comes or goes then would move the button.
func TestButtonsOfAFormStayUnderThePointer(t *testing.T) {
	open := reactive.NewSignal(false)
	form := ui.NewForm()
	name := ui.NewField(form, "name", "", ui.Required[string]("Say the name"))
	n := render(t, ui.FormDialog(open, "New", form, func(done func(error)) { done(nil) },
		ui.Input(name).Label("Name")).Labels("Create", "Back"))
	open.Set(true)
	field := first(t, n, "sopro-input")
	for label, b := range map[string]dom.Node{
		"cancel": buttonNamed(t, n, "Back"), "submit": buttonNamed(t, n, "Create"), "close": first(t, n, "sopro-dialog-head").ByClass("sopro-btn")[0],
	} {
		if pressTakesFocus(b) {
			t.Errorf("%s takes the focus when pressed", label)
		}
		if a, _ := dom.ActiveElement(); !a.Equal(field) {
			t.Errorf("%s: the focus left the field", label)
		}
	}
	// The one that sends has it once released, so that the field is left first.
	create := buttonNamed(t, n, "Create")
	create.Dispatch("mouseup", dom.Event{})
	if a, _ := dom.ActiveElement(); !a.Equal(create) {
		t.Fatal("the button that sends does not have the focus")
	}
	field.Dispatch("blur", dom.Event{})
	buttonNamed(t, n, "Back").Click()
	open.Set(true)
	if first(t, n, "sopro-field-error").Text() != "" {
		t.Fatal("opened again with the message of before: " + n.HTML())
	}

	if pressTakesFocus(render(t, ui.SubmitButton(ui.NewForm(), "Send"))) {
		t.Fatal("the button of a form in a page takes the focus when pressed")
	}
}

func TestSourceView(t *testing.T) {
	config := reactive.NewSignal("[global]\n\tworkgroup = LAB\n")
	var told []bool
	n := render(t, ui.SourceView(config).Label("smb.conf").Height(ui.Px(420)).Class("mine").OnCopy(func(ok bool) { told = append(told, ok) }))
	text := first(t, n, "sopro-source-text")
	if text.Prop("defaultValue") != config.Get() || text.Attr("aria-label") != "smb.conf" || !text.HasAttr("readonly") || text.Attr("wrap") != "off" || text.Style("height") != "420px" {
		t.Fatal("the text: " + n.HTML())
	}
	said := func() string { return first(t, n, "sopro-source-copied").Text() }
	button := buttonNamed(t, n, "Copy")
	button.Click()
	if dom.Clipboard() != config.Get() || said() != "Copied" || len(told) != 1 || !told[0] {
		t.Fatalf("copied %q, said %q, told %v", dom.Clipboard(), said(), told)
	}
	dom.Advance(2000)
	if said() != "" {
		t.Fatal("still says it was copied")
	}
	dom.RefuseClipboard()
	button.Click()
	if said() != "" || len(told) != 2 || told[1] {
		t.Fatalf("refused: said %q, told %v", said(), told)
	}
	config.Set("")
	if !button.BoolProp("disabled") || text.Prop("defaultValue") != "" {
		t.Fatal("nothing to copy: " + n.HTML())
	}
}
