package ui_test

import (
	"strings"
	"testing"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func TestPlainInputHasNoExtraElements(t *testing.T) {
	form := ui.NewForm()
	n := render(t, ui.Input(ui.NewField(form, "name", "")).Label("Name"))
	if len(n.ByClass("sopro-input-group"))+len(n.ByClass("sopro-input-wrap"))+len(n.ByClass("sopro-counter")) != 0 {
		t.Fatal("a control without adornments must be the label, the input and the message only")
	}
	in := first(t, n, "sopro-input")
	label := first(t, n, "sopro-label")
	if label.Attr("for") != in.Attr("id") || in.Attr("id") == "" {
		t.Fatal("the label must point to the control")
	}
}

func TestPrefixSuffixAndLoading(t *testing.T) {
	form := ui.NewForm()
	busy := reactive.NewSignal(false)
	n := render(t, ui.Input(ui.NewField(form, "site", "aurora")).Label("Site").
		Prefix(ui.Text("https://")).Suffix(ui.Text(".com")).Loading(busy))
	group := first(t, n, "sopro-input-group")
	if text := group.Text(); !strings.HasPrefix(text, "https://") || !strings.HasSuffix(text, ".com") {
		t.Fatalf("group text = %q", text)
	}
	in := first(t, n, "sopro-input")
	if in.HasAttr("aria-busy") || len(n.ByClass("sopro-spinner")) != 0 {
		t.Fatal("not busy yet")
	}
	busy.Set(true)
	if in.Attr("aria-busy") != "true" || len(n.ByClass("sopro-spinner")) != 1 {
		t.Fatal("Loading must show a spinner and mark the control busy")
	}
	busy.Set(false)
	if in.HasAttr("aria-busy") || len(n.ByClass("sopro-spinner")) != 0 {
		t.Fatal("the spinner must go away")
	}
}

func TestClearable(t *testing.T) {
	form := ui.NewForm()
	f := ui.NewField(form, "q", "")
	locked := reactive.NewSignal(false)
	n := render(t, ui.Input(f).Label("Search").Clearable().ReadOnly(locked))
	in := first(t, n, "sopro-input")
	clear := first(t, n, "sopro-input-clear")
	if clear.Attr("aria-label") != "Clear" || clear.Attr("type") != "button" {
		t.Fatalf("clear button: label %q type %q", clear.Attr("aria-label"), clear.Attr("type"))
	}
	if !clear.BoolProp("hidden") {
		t.Fatal("nothing to clear: the button must be hidden")
	}
	f.Set("abc")
	if clear.BoolProp("hidden") {
		t.Fatal("the button must show when there is a value")
	}
	locked.Set(true)
	if !clear.BoolProp("hidden") || !in.BoolProp("readOnly") {
		t.Fatal("a read-only control cannot be cleared")
	}
	locked.Set(false)
	clear.Click()
	if f.Get() != "" || in.Prop("value") != "" {
		t.Fatalf("after clearing: field %q, control %q", f.Get(), in.Prop("value"))
	}
	if active, ok := dom.ActiveElement(); !ok || !active.Equal(in) {
		t.Fatal("focus must go back to the control")
	}
	if !clear.BoolProp("hidden") {
		t.Fatal("the button hides again")
	}

	other := render(t, ui.Input(ui.NewField(form, "x", "v")).Label("X").Clearable().ClearLabel("Empty"))
	if first(t, other, "sopro-input-clear").Attr("aria-label") != "Empty" {
		t.Fatal("ClearLabel")
	}
}

func TestCounter(t *testing.T) {
	form := ui.NewForm()
	f := ui.NewField(form, "bio", "olá")
	n := render(t, ui.TextArea(f).Label("Bio").Counter(10).Help("Short"))
	in := first(t, n, "sopro-input")
	count := first(t, n, "sopro-counter")
	if count.Text() != "3/10" {
		t.Fatalf("counter = %q, want 3/10 (characters, not bytes)", count.Text())
	}
	if in.Attr("maxlength") != "10" {
		t.Fatal("maxlength")
	}
	described := in.Attr("aria-describedby")
	if !strings.Contains(described, count.Attr("id")) || !strings.Contains(described, "-help") || !strings.Contains(described, "-error") {
		t.Fatalf("aria-describedby = %q", described)
	}
	f.Set("olá mundo")
	if count.Text() != "9/10" {
		t.Fatalf("counter = %q", count.Text())
	}
}

func TestLabelPositions(t *testing.T) {
	form := ui.NewForm()
	field := func() *ui.Field[string] { return ui.NewField(form, ui.NewID("f"), "") }
	class := func(c ui.Component) dom.Node { return render(t, c) } // the field is the root

	if n := class(ui.Input(field()).Label("A")); n.HasClass("sopro-field--beside") || n.HasClass("sopro-field--edge") {
		t.Fatal("the default is above")
	}
	if !class(ui.Input(field()).Label("A").LabelPosition(ui.LabelBeside)).HasClass("sopro-field--beside") {
		t.Fatal("beside")
	}
	if n := class(ui.Input(field()).Label("A").LabelPosition(ui.LabelInset)); !n.HasClass("sopro-field--edge") || n.HasClass("sopro-field--floating") {
		t.Fatal("inset")
	}
	floating := render(t, ui.Input(field()).Label("A").LabelPosition(ui.LabelFloating))
	if !floating.HasClass("sopro-field--floating") {
		t.Fatal("floating")
	}
	if first(t, floating, "sopro-input").Attr("placeholder") != " " {
		t.Fatal("a floating label needs a placeholder to tell an empty control")
	}
	kept := render(t, ui.Input(field()).Label("A").Placeholder("hint").LabelPosition(ui.LabelFloating))
	if first(t, kept, "sopro-input").Attr("placeholder") != "hint" {
		t.Fatal("the application's placeholder is kept")
	}

	// A form states it once; a control can still differ; every kind follows.
	all := render(t, ui.WithFields(ui.FieldDefaults{Label: ui.LabelBeside}, ui.VBox(
		ui.Input(field()).Label("A"),
		ui.Select(field(), ui.Option{Value: "", Label: "x"}).Label("B"),
		ui.NumberInput(ui.NewField(form, "n", 0)).Label("C"),
		ui.DatePicker(field()).Label("D"),
		ui.Input(field()).Label("E").LabelPosition(ui.LabelAbove),
		ui.Checkbox(ui.NewField(form, "ok", false)).Label("F"),
	)))
	if got := len(all.ByClass("sopro-field--beside")); got != 4 {
		t.Fatalf("%d fields beside, want 4: the one that chose its position and the checkbox keep theirs", got)
	}
}

func TestCurrencySymbolIsAPrefix(t *testing.T) {
	form := ui.NewForm()
	n := render(t, ui.CurrencyInput(ui.NewField[int64](form, "v", 100)).Label("Price").Symbol("R$"))
	if got := first(t, n, "sopro-input-prefix").Text(); got != "R$" {
		t.Fatalf("symbol = %q", got)
	}
	m := render(t, ui.CurrencyInput(ui.NewField[int64](form, "w", 100)).Label("Price").Symbol("R$").Prefix(ui.Text("USD")))
	if got := first(t, m, "sopro-input-prefix").Text(); got != "USD" {
		t.Fatalf("Prefix must replace the symbol, got %q", got)
	}
}

func TestMaskedInput(t *testing.T) {
	form := ui.NewForm()
	cep := ui.NewMask("00000-000")
	f := ui.NewField(form, "cep", "01310100", ui.MaskComplete(cep, "Incomplete"))
	n := render(t, ui.Input(f).Label("Postal code").Mask(cep))
	in := first(t, n, "sopro-input")
	if in.Prop("value") != "01310-100" || in.Attr("inputmode") != "numeric" {
		t.Fatalf("value %q, inputmode %q", in.Prop("value"), in.Attr("inputmode"))
	}
	// The user selects everything and types: the field gets the digits, the
	// control the formatted text and the cursor after what was typed.
	in.SetProp("value", "123456")
	in.SetCaret(6)
	in.Dispatch("input", dom.Event{TargetValue: "123456", Input: "insertText"})
	if f.Get() != "123456" || in.Prop("value") != "12345-6" || in.Caret() != 7 {
		t.Fatalf("field %q, shown %q, caret %d", f.Get(), in.Prop("value"), in.Caret())
	}
	// Backspace right after the hyphen removes the digit before it.
	in.SetProp("value", "123456")
	in.SetCaret(5)
	in.Dispatch("input", dom.Event{TargetValue: "123456", Input: "deleteContentBackward"})
	if f.Get() != "12346" || in.Prop("value") != "12346" {
		t.Fatalf("after backspace: field %q, shown %q", f.Get(), in.Prop("value"))
	}
	// A value set by the program is formatted.
	f.Set("99999000")
	if in.Prop("value") != "99999-000" {
		t.Fatalf("after Set: %q", in.Prop("value"))
	}
	f.Set("123")
	f.Touch()
	if first(t, n, "sopro-field-error").Text() != "Incomplete" {
		t.Fatal("an incomplete value must fail MaskComplete")
	}
}
