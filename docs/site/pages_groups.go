//go:build js && wasm

package main

import (
	"strings"

	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

type groupState struct {
	container, columns      string
	disabled, aside, inline bool
}

func fieldsetPage() ui.Component {
	basic := ui.NewForm()
	street := ui.NewField(basic, "street", "")
	city := ui.NewField(basic, "city", "")
	k := newKnobs()
	container := k.pick("Container", "Fieldset", "FormSection")
	columns := k.pick("Columns", "1", "2")
	disabled := k.flag("Disabled (Fieldset)", false)
	k.only(container, "Fieldset")
	aside := k.flag("Aside (FormSection)", false)
	k.only(container, "FormSection")
	inline := k.flag("Options in a row", true)
	return component("Fieldset",
		"A set of controls under one caption, which is read with each of them.",
		section("Basic usage",
			example(
				ui.Fieldset("Delivery address",
					ui.Input(street).Label("Street"),
					ui.Input(city).Label("City"),
				).Help("Where the order goes."),
				`
import "github.com/soproui/sopro/ui"

form := ui.NewForm()
street := ui.NewField(form, "street", "")
city := ui.NewField(form, "city", "")

ui.Fieldset("Delivery address",
    ui.Input(street).Label("Street"),
    ui.Input(city).Label("City"),
).Help("Where the order goes.")`),
		),
		section("Playground",
			prose("A caption for a set of controls, sections for a long form, a list of checkboxes and controls joined in one row."),
			playground("group-demo", k,
				func() groupState {
					return groupState{container.Get(), columns.Get(), disabled.Get(), aside.Get(), inline.Get()}
				},
				func(s groupState) ui.Component {
					form := ui.NewForm()
					name := ui.NewField(form, "name", "", ui.Required[string]("Enter a name"))
					email := ui.NewField(form, "email", "")
					days := ui.NewListField(form, "days", []string{"mon", "wed"}, ui.NotEmpty[string]("Pick at least one day"))
					code := ui.NewField(form, "code", "+55")
					number := ui.NewField(form, "number", "")
					group := ui.CheckboxGroup(days,
						ui.Option{Value: "mon", Label: "Monday"}, ui.Option{Value: "wed", Label: "Wednesday"}, ui.Option{Value: "fri", Label: "Friday"},
					).Label("Delivery days").Required()
					if s.inline {
						group.Inline()
					}
					fields := []ui.Component{
						ui.Input(name).Label("Name").Required(),
						ui.Input(email).Label("E-mail").Type("email"),
						ui.InputGroup(
							ui.Select(code, ui.Option{Value: "+55", Label: "+55"}, ui.Option{Value: "+351", Label: "+351"}, ui.Option{Value: "+1", Label: "+1"}).
								Attr("aria-label", "Country code"),
							ui.Input(number).Attr("aria-label", "Number").Type("tel"),
							ui.Button("Call").Attr("id", "group-call"),
						).Label("Phone").Columns("6em", "1fr", "auto"),
						group,
					}
					valid := reactive.NewSignal("")
					check := ui.HBox(
						ui.Button("Validate").Attr("id", "group-validate").OnClick(func() {
							if form.Validate() {
								valid.Set("valid")
							} else {
								valid.Set("invalid")
							}
						}),
						ui.TextValue[string](valid).Muted(),
					).Gap(12).Align(ui.AlignCenter)
					cols := 1
					if s.columns == "2" {
						cols = 2
					}
					var box ui.Component
					if s.container == "Fieldset" {
						set := ui.Fieldset("Contact", fields...).Help("How we reach you about an order.").Columns(cols)
						if s.disabled {
							set.Disabled(reactive.NewSignal(true))
						}
						box = set
					} else {
						sec := ui.FormSection("Contact", fields...).Description("How we reach you about an order.").Columns(cols)
						if s.aside {
							sec.Aside()
						}
						box = sec
					}
					return ui.VBox(box, check).Gap(16)
				},
				func(s groupState) string {
					open := `ui.Fieldset("Contact",`
					end := `).Help("How we reach you about an order.")` + when(s.columns == "2", ".Columns(2)") + when(s.disabled, ".Disabled(locked)")
					if s.container == "FormSection" {
						open = `ui.FormSection("Contact",`
						end = `).Description("How we reach you about an order.")` + when(s.columns == "2", ".Columns(2)") + when(s.aside, ".Aside()")
					}
					return strings.Join([]string{
						open,
						"\t" + `ui.Input(name).Label("Name").Required(),`,
						"\t" + `ui.Input(email).Label("E-mail").Type("email"),`,
						"\t" + `ui.InputGroup(`,
						"\t\t" + `ui.Select(code, codes...).Attr("aria-label", "Country code"),`,
						"\t\t" + `ui.Input(number).Attr("aria-label", "Number").Type("tel"),`,
						"\t\t" + `ui.Button("Call"),`,
						"\t" + `).Label("Phone").Columns("6em", "1fr", "auto"),`,
						"\t" + `ui.CheckboxGroup(days, options...).Label("Delivery days").Required()` + when(s.inline, ".Inline()") + ",",
						end,
					}, "\n")
				}),
			prose("`Fieldset` is a `<fieldset>` with a `<legend>`: a screen reader says the caption with each control inside, so use it where the caption is part of the question (\"Delivery address: street\"). `FormSection` is a `<section>` with a heading, for the outline of a long form. `Prefix` and `Suffix` of a control are for text and icons that are not controls; `InputGroup` is for joining controls."),
		),
		fieldsetSections(),
		section("Properties and methods",
			api("Fieldset FieldsetEl",
				prop{"Help(text)", "A text under the caption, announced with the group."},
				prop{"Disabled(v)", "Disables every control inside and leaves their fields out of validation."},
				prop{"Columns(n)", "The controls in `n` columns from 640px of width; one column below."},
			),
		),
		fieldsetKeys(),
		section("Related components", related("form-section", "input-group", "checkbox-group", "input")),
	)
}
