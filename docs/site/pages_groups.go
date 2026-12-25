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

func groupsPage() ui.Component {
	k := newKnobs()
	container := k.pick("Container", "Fieldset", "FormSection")
	columns := k.pick("Columns", "1", "2")
	disabled := k.flag("Disabled (Fieldset)", false)
	aside := k.flag("Aside (FormSection)", false)
	inline := k.flag("Options in a row", true)
	return page("Form structure",
		"A caption for a set of controls, sections for a long form, a list of checkboxes and controls joined in one row.",
		section("Playground",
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
			props("Fieldset(legend, children...)",
				prop{"Help(text)", "A text under the caption, announced with the group."},
				prop{"Disabled(v)", "Disables every control inside and leaves their fields out of validation."},
				prop{"Columns(n)", "The controls in `n` columns from 640px of width; one column below."},
			),
			props("FormSection(title, children...)",
				prop{"Description(text)", "A text under the heading."},
				prop{"Level(n)", "The heading level; 2 by default."},
				prop{"Aside()", "Heading and description beside the controls from 768px of width."},
				prop{"Columns(n)", "As in `Fieldset`."},
			),
			props("CheckboxGroup(field, options...)",
				prop{"field", "A `*ui.Field[[]string]` created with `ui.NewListField`. It holds the values of the checked options, in the order of the options."},
				prop{"Inline()", "The options in a row that wraps. `RadioGroup` has it too."},
				prop{"Label, Help, Required, Disabled", "As in every control. `ui.NotEmpty` is the validator for \"at least one\"."},
			),
			props("InputGroup(children...)",
				prop{"Label(text), Help(text), Required()", "One label for the row. The controls inside take an `aria-label` each and no `Label`."},
				prop{"Columns(tracks...)", "The width of each control as grid tracks: `\"6em\"`, `\"1fr\"`, `\"auto\"`. Without it text controls share the row and buttons take what they need."},
			),
			prose("`Fieldset` is a `<fieldset>` with a `<legend>`: a screen reader says the caption with each control inside, so use it where the caption is part of the question (\"Delivery address: street\"). `FormSection` is a `<section>` with a heading, for the outline of a long form. `Prefix` and `Suffix` of a control are for text and icons that are not controls; `InputGroup` is for joining controls."),
		),
	)
}
