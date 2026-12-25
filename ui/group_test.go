package ui_test

import (
	"strings"
	"testing"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func TestFieldsetDisablesAndSkipsValidation(t *testing.T) {
	form := ui.NewForm()
	off := reactive.NewSignal(false)
	name := ui.NewField(form, "name", "", ui.Required[string]("Enter a name"))
	n := render(t, ui.Fieldset("Company", ui.Input(name).Label("Name")).Help("Only for companies.").Disabled(off).Columns(2))
	set := n // the root
	if !strings.HasPrefix(set.Text(), "Company") {
		t.Fatalf("the caption comes first: %q", set.Text())
	}
	if id := set.Attr("aria-describedby"); id == "" || first(t, n, "sopro-help").Attr("id") != id {
		t.Fatal("the help text must describe the group")
	}
	if first(t, n, "sopro-fieldset-body").Attr("style") == "" && len(n.ByClass("sopro-fieldset-body--columns")) != 1 {
		t.Fatal("Columns must reach the body")
	}
	if form.Validate() {
		t.Fatal("an empty required field must fail while the group is enabled")
	}
	off.Set(true)
	if !set.BoolProp("disabled") {
		t.Fatal("the fieldset must be disabled")
	}
	if !form.Validate() {
		t.Fatal("fields of a disabled group are left out of validation")
	}
}

func TestFormSection(t *testing.T) {
	n := render(t, ui.FormSection("Address", ui.Text("fields")).Description("Where invoices go.").Level(3).Aside())
	sec := n // the root
	title := first(t, n, "sopro-form-section-title")
	if sec.Attr("aria-labelledby") != title.Attr("id") || title.Attr("id") == "" {
		t.Fatal("the section must be named by its heading")
	}
	if !strings.Contains(sec.Attr("class"), "sopro-form-section--aside") || !strings.Contains(sec.Text(), "Where invoices go.") {
		t.Fatal("aside and description")
	}
}

func TestCheckboxGroup(t *testing.T) {
	form := ui.NewForm()
	days := ui.NewListField(form, "days", []string{"wed"}, ui.NotEmpty[string]("Pick a day"))
	n := render(t, ui.CheckboxGroup(days,
		ui.Option{Value: "mon", Label: "Monday"}, ui.Option{Value: "wed", Label: "Wednesday"}, ui.Option{Value: "fri", Label: "Friday"},
	).Label("Days").Inline())
	boxes := n.ByClass("sopro-checkbox")
	if len(boxes) != 3 || boxes[0].BoolProp("checked") || !boxes[1].BoolProp("checked") {
		t.Fatal("the boxes must follow the field")
	}
	// Checked out of order: the value follows the order of the options.
	boxes[2].Dispatch("change", dom.Event{TargetChecked: true})
	boxes[0].Dispatch("change", dom.Event{TargetChecked: true})
	if got := strings.Join(days.Get(), ","); got != "mon,wed,fri" {
		t.Fatalf("value = %q", got)
	}
	days.Set(nil)
	if boxes[0].BoolProp("checked") || boxes[1].BoolProp("checked") {
		t.Fatal("a value set by the program must reach the boxes")
	}
	days.Touch()
	if first(t, n, "sopro-field-error").Text() != "Pick a day" || boxes[0].Attr("aria-invalid") != "true" {
		t.Fatal("the error must be shown and each box marked invalid")
	}
	if len(n.ByClass("sopro-radio-group--inline")) != 1 {
		t.Fatal("Inline")
	}
}

func TestInputGroup(t *testing.T) {
	form := ui.NewForm()
	n := render(t, ui.InputGroup(
		ui.Input(ui.NewField(form, "code", "")).Attr("aria-label", "Area code"),
		ui.Input(ui.NewField(form, "number", "")).Attr("aria-label", "Number"),
		ui.Button("Call"),
	).Label("Phone").Help("With the area code.").Columns("5em", "1fr", "auto"))
	group := n // the root
	if group.Attr("role") != "group" || group.Attr("aria-labelledby") == "" || group.Attr("aria-describedby") == "" {
		t.Fatal("the group must be named and described")
	}
	if len(n.ByClass("sopro-label")) != 1 {
		t.Fatalf("only the group has a label element, found %d", len(n.ByClass("sopro-label")))
	}
	if len(n.ByClass("sopro-control-row--grid")) != 1 {
		t.Fatal("Columns must make the row a grid")
	}
}
