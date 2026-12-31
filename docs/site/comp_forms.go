//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/locale/ptbr"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

// The pages of the components of the category "forms": one for each
// constructor. Input, TextArea and Select are the same type, *ui.Control,
// so what is common to them is told once, in the page of Input.

func inputPage() ui.Component {
	form := ui.NewForm()
	company := ui.NewField(form, "company", "")
	name := ui.NewField(form, "name", "", ui.Required[string]("Enter a name"), ui.MinLen(3, "Use at least 3 characters"))
	plan := ui.NewField(form, "plan", "pro")
	channel := ui.NewField(form, "channel", "email")
	notes := ui.NewField(form, "notes", "")
	active := ui.NewField(form, "active", true)
	news := ui.NewField(form, "news", false)
	return component("Input",
		"A line of text bound to a field of a form, with its label, help and error. What it shares with the other controls is on this page.",
		section("Basic usage",
			example(
				ui.Box(ui.Input(company).Label("Company").Placeholder("Aurora Mills")).MaxWidth(ui.Px(380)),
				`
import "github.com/soproui/sopro/ui"

form := ui.NewForm()
company := ui.NewField(form, "company", "")

ui.Input(company).Label("Company").Placeholder("Aurora Mills")`),
		),
		controlsPlayground(),
		labelsPlayground(),
		masksPlayground(),
		section("All of them",
			prose("Input, text area, select, radio group, checkbox and switch. Each one is bound to a typed field and carries its label, help and error."),
			example(
				ui.VBox(
					ui.Input(name).Label("Name").Required().Placeholder("Ana Lima"),
					ui.Select(plan,
						ui.Option{Value: "free", Label: "Free"}, ui.Option{Value: "pro", Label: "Pro"},
					).Label("Plan").Help("It can be changed later."),
					ui.RadioGroup(channel,
						ui.Option{Value: "email", Label: "E-mail"}, ui.Option{Value: "phone", Label: "Phone"},
					).Label("Preferred contact"),
					ui.TextArea(notes).Label("Notes").Rows(3),
					ui.Switch(active).Label("Active"),
					ui.Checkbox(news).Label("Send the monthly newsletter"),
					ui.TextFunc(name, func(s string) string { return "name = " + strconv.Quote(s) }).Muted(),
				).Gap(16),
				`
form := ui.NewForm()
name := ui.NewField(form, "name", "", ui.Required[string]("Enter a name"))
plan := ui.NewField(form, "plan", "pro")
active := ui.NewField(form, "active", true)

ui.Input(name).Label("Name").Required().Placeholder("Ana Lima")
ui.Select(plan,
    ui.Option{Value: "free", Label: "Free"},
    ui.Option{Value: "pro", Label: "Pro"},
).Label("Plan").Help("It can be changed later.")
ui.RadioGroup(channel, options...).Label("Preferred contact")
ui.TextArea(notes).Label("Notes").Rows(3)
ui.Switch(active).Label("Active")
ui.Checkbox(news).Label("Send the monthly newsletter")`),
			prose("A field is a reactive value: `name.Get()` reads it, `name.Set` writes it, and it can be a dependency of an effect, as the last line of the example shows. Validators are functions from the value to a message: `Required`, `MinLen`, `MaxLen`, `Email`, or your own with `Check`."),
		),
		inputSections(),
		controlOnlySection(),
		section("Properties and methods",
			api("Input Control WithFields",
				prop{"Label(text)", "The visible label, tied to the control."},
				prop{"Help(text)", "A hint under the control, announced with it."},
				prop{"Required()", "Marks the control as required for assistive technology and shows the mark. The rule itself is a validator of the field, such as `ui.Required`."},
				prop{"Disabled(v)", "Follows a `reactive.Value[bool]`. A disabled field is not validated."},
				prop{"Placeholder(text), Type(t), Rows(n)", "For `Input` and `TextArea`. `Type` is the HTML input type: `email`, `password`, `tel`…"},
				prop{"Attr, Class", "Extra attributes and classes on the control itself."},
				prop{"LabelPosition(p)", "`ui.LabelAbove` (the default), `LabelBeside`, `LabelFloating` or `LabelInset`. Every control with a label has it; `Checkbox`, `Switch` and `RadioGroup` keep their own layout. The label stays a `<label>` tied to the control in every position."},
				prop{"WithFields(defaults, child)", "The position for every control inside `child`. With `LabelBeside`, the custom property `--sopro-label-width` sets the width of the label column."},
				prop{"Prefix(children...), Suffix(children...)", "Text or an icon joined to the control, before or after the text. `Input`, `TextArea`, `NumberInput` and `CurrencyInput`."},
				prop{"Clearable(), ClearLabel(text)", "A button that empties an `Input` or `TextArea`. It is shown only while there is something to clear and the control can be edited."},
				prop{"Counter(max)", "Limits the length and shows `12/200` under the control; the count is announced with the control."},
				prop{"ReadOnly(v)", "The value can be focused, read and copied, but not changed. A read-only field is still validated; a disabled one is not."},
				prop{"Loading(v)", "A spinner inside the control and `aria-busy`, for a value being checked or fetched."},
				prop{"Mask(m)", "Formats while the user types, pastes or deletes, and keeps the cursor where the user left it. The field holds the text without the literals. A mask made only of digits asks a phone for the numeric keyboard."},
			),
			api("NewMask MaskComplete Mask",
				prop{"NewMask(patterns...)", "`0` is a digit, `A` a letter, `*` either; `\\` makes the next character a literal and everything else is a literal already. With several patterns the first one that the text fits is used, so a phone number grows from eight to nine digits by itself."},
				prop{"Upper()", "Letters are converted to upper case as they are typed."},
				prop{"MaskComplete(m, message)", "A validator: empty passes, a partly filled mask does not."},
				prop{"Format(raw), Strip(text), Complete(raw)", "The same rules outside a control: to show a stored value in a table, or to clean one that came from elsewhere."},
				prop{"locale/ptbr", "`CPF()`, `CNPJ()` (letters and digits, the format in force since July 2026), `CPFOrCNPJ()`, `CEP()` and `Phone()`; `ValidCPF`, `ValidCNPJ` and the validators `CheckCPF`, `CheckCNPJ` and `CheckCPFOrCNPJ` verify the check digits."},
			),
		),
		section("Keyboard and accessibility",
			list(
				"The label is a `<label>` tied to the control in every position.",
				"Help, counter and error are announced with the control (`aria-describedby`); an invalid value is `aria-invalid`.",
				"The button of `Clearable` is reached with Tab, and clearing returns the focus to the control.",
			),
		),
		section("Related components", related("textarea", "select", "number-input", "fieldset", "checkbox")),
	)
}

func textAreaPage() ui.Component {
	form := ui.NewForm()
	notes := ui.NewField(form, "notes", "")
	return component("TextArea",
		"Several lines of text bound to a field of a form.",
		section("Basic usage",
			example(
				ui.Box(ui.TextArea(notes).Label("Notes").Rows(3)).MaxWidth(ui.Px(380)),
				`
import "github.com/soproui/sopro/ui"

form := ui.NewForm()
notes := ui.NewField(form, "notes", "")

ui.TextArea(notes).Label("Notes").Rows(3)`),
		),
		textAreaSections(),
		controlOnlySection(),
		section("Properties and methods", api("TextArea Control")),
		section("Keyboard and accessibility",
			list(
				"Enter starts a new line and does not submit the form. Tab leaves the control.",
				"Help, counter and error are announced with the control.",
			),
		),
		section("Related components", related("input", "fieldset")),
	)
}

func selectPage() ui.Component {
	form := ui.NewForm()
	plan := ui.NewField(form, "plan", "pro")
	return component("Select",
		"One choice among a few options, in the select of the browser.",
		section("Basic usage",
			example(
				ui.Box(ui.Select(plan,
					ui.Option{Value: "free", Label: "Free"}, ui.Option{Value: "pro", Label: "Pro"},
				).Label("Plan").Help("It can be changed later.")).MaxWidth(ui.Px(380)),
				`
import "github.com/soproui/sopro/ui"

form := ui.NewForm()
plan := ui.NewField(form, "plan", "pro")

ui.Select(plan,
    ui.Option{Value: "free", Label: "Free"},
    ui.Option{Value: "pro", Label: "Pro"},
).Label("Plan").Help("It can be changed later.")`),
		),
		selectSections(),
		controlOnlySection(),
		section("Properties and methods", api("Select Control")),
		section("Keyboard and accessibility",
			list(
				"It is the `<select>` of the browser: arrows, typing the start of a label, Enter and Escape behave as the system does them.",
				"A phone shows its own picker.",
			),
		),
		section("Related components", related("combobox", "radio-group", "input")),
	)
}

func numberInputPage() ui.Component {
	form := ui.NewForm()
	seats := ui.NewField(form, "seats", 5)
	quantity := ui.NewField(form, "quantity", 3)
	price := ui.NewField(form, "price", int64(123450))
	return component("NumberInput",
		"A whole number, typed or changed with the arrow keys, inside limits.",
		section("Basic usage",
			example(
				ui.Box(ui.NumberInput(seats).Label("Seats").Min(1).Max(99)).Width(ui.Px(220)),
				`
import "github.com/soproui/sopro/ui"

form := ui.NewForm()
seats := ui.NewField(form, "seats", 5)

ui.NumberInput(seats).Label("Seats").Min(1).Max(99)`),
		),
		section("Number and currency",
			prose("A quantity and an amount of money. Both are held as whole numbers, and shown in the format of the application's locale or in one of their own."),
			example(
				ui.HBox(
					ui.NumberInput(quantity).Label("Quantity").Min(1).Max(99),
					ui.CurrencyInput(price).Label("Price").Format(",", ".").Symbol("R$"),
				).Gap(12).Wrap().Align(ui.AlignStart),
				`
quantity := ui.NewField(form, "quantity", 3)
price := ui.NewField(form, "price", int64(123450)) // cents

ui.NumberInput(quantity).Label("Quantity").Min(1).Max(99)
ui.CurrencyInput(price).Label("Price").Format(",", ".").Symbol("R$")`),
			prose("Both fields are whole numbers. Money is held in the smallest unit of the currency, never as a float, and is formatted when the user leaves the control. The amount is an `int64`: in WebAssembly `int` has 32 bits, which would stop near 21 million."),
		),
		numberSections(),
		numberEmpty(),
		section("Properties and methods",
			api("NumberInput NumberEl",
				prop{"Min, Max, Step", "Limits and the step of the arrow keys and buttons."},
			),
		),
		section("Keyboard and accessibility",
			list(
				"The control is a number input of the browser: the up and down arrows change the value by `Step`, inside `Min` and `Max`.",
				"The wheel of the mouse scrolls the page and never changes the number.",
				"A phone shows its numeric keyboard.",
				"The label is tied to the control; help and error are announced with it.",
			),
		),
		section("Related components", related("currency-input", "input")),
	)
}

func currencyInputPage() ui.Component {
	form := ui.NewForm()
	price := ui.NewField(form, "amount", int64(123450))
	return component("CurrencyInput",
		"An amount of money, held as a whole number of the smallest unit of the currency.",
		section("Basic usage",
			example(
				ui.Box(ui.CurrencyInput(price).Label("Price")).Width(ui.Px(220)),
				`
import "github.com/soproui/sopro/ui"

form := ui.NewForm()
price := ui.NewField(form, "price", int64(123450)) // cents

ui.CurrencyInput(price).Label("Price")`),
		),
		currencySections(),
		currencyPlayground(),
		section("Properties and methods",
			api("CurrencyInput CurrencyEl",
				prop{"Format(decimal, group)", "The separators, when they differ from those of the application's locale. The field holds an `int64` of the smallest unit (cents)."},
				prop{"Decimals(n), Symbol(text)", "Digits after the separator (2 by default) and the symbol shown before the amount."},
			),
		),
		section("Keyboard and accessibility",
			list(
				"A phone shows a keyboard with the decimal mark.",
				"The symbol is hidden from assistive technology: say the currency in the label when it matters.",
				"The text is formatted when the control is left.",
			),
		),
		section("Related components", related("number-input", "input")),
	)
}

func formSectionPage() ui.Component {
	form := ui.NewForm()
	name := ui.NewField(form, "name", "")
	email := ui.NewField(form, "email", "", ui.Required[string]("Enter the billing email"))
	sent := reactive.NewSignal("")
	return component("FormSection",
		"A part of a long form, under a heading.",
		section("Basic usage",
			example(
				form.View(func(done func(error)) { sent.Set("Confirmed for " + email.Get()); done(nil) },
					ui.VBox(ui.FormSection("Billing contact",
						ui.Input(name).Label("Name"),
						ui.Input(email).Label("E-mail").Type("email").Required(),
					).Description("How we reach you about an order."),
						ui.HBox(ui.Text("Order #1042").Bold(), ui.TextFunc(email, func(v string) string {
							if v == "" {
								return "Awaiting billing email"
							}
							return "Invoice to: " + v
						})).Gap(12).Wrap(),
						ui.HBox(ui.SubmitButton(form, "Confirm order"), ui.TextValue[string](sent).Muted()).Gap(12).Wrap().Align(ui.AlignCenter),
					).Gap(12)),
				`
import "github.com/soproui/sopro/ui"

form := ui.NewForm()
name := ui.NewField(form, "name", "")
email := ui.NewField(form, "email", "", ui.Required[string]("Enter the billing email"))

form.View(confirm, ui.VBox(ui.FormSection("Billing contact",
    ui.Input(name).Label("Name"),
    ui.Input(email).Label("E-mail").Type("email").Required(),
).Description("How we reach you about an order."),
    ui.TextFunc(email, func(v string) string { if v == "" { return "Awaiting billing email" }; return "Invoice to: " + v }),
    ui.SubmitButton(form, "Confirm order"),
).Gap(12))`),
		),
		formSectionSections(),
		section("Properties and methods",
			api("FormSection FormSectionEl",
				prop{"Description(text)", "A text under the heading."},
				prop{"Level(n)", "The heading level; 2 by default."},
				prop{"Aside()", "Heading and description beside the controls from 768px of width."},
				prop{"Columns(n)", "As in `Fieldset`."},
			),
		),
		formSectionKeys(),
		section("Related components", related("fieldset", "input-group")),
	)
}

func inputGroupPage() ui.Component {
	form := ui.NewForm()
	code := ui.NewField(form, "code", "+55")
	number := ui.NewField(form, "number", "")
	return component("InputGroup",
		"Controls joined in one row, under one label.",
		section("Basic usage",
			example(
				ui.Box(ui.InputGroup(
					ui.Select(code, ui.Option{Value: "+55", Label: "+55"}, ui.Option{Value: "+351", Label: "+351"}, ui.Option{Value: "+1", Label: "+1"}).
						Attr("aria-label", "Country code"),
					ui.Input(number).Attr("aria-label", "Number").Type("tel"),
					ui.Button("Call"),
				).Label("Phone").Columns("6em", "1fr", "auto")).MaxWidth(ui.Px(420)),
				`
import "github.com/soproui/sopro/ui"

form := ui.NewForm()
code := ui.NewField(form, "code", "+55")
number := ui.NewField(form, "number", "")

ui.InputGroup(
    ui.Select(code, codes...).Attr("aria-label", "Country code"),
    ui.Input(number).Attr("aria-label", "Number").Type("tel"),
    ui.Button("Call"),
).Label("Phone").Columns("6em", "1fr", "auto")`),
		),
		inputGroupSections(),
		section("Properties and methods",
			api("InputGroup InputGroupEl",
				prop{"Label(text), Help(text), Required()", "One label for the row. The controls inside take an `aria-label` each and no `Label`."},
				prop{"Columns(tracks...)", "The width of each control as grid tracks: `\"6em\"`, `\"1fr\"`, `\"auto\"`. Without it text controls share the row and buttons take what they need."},
			),
		),
		inputGroupKeys(),
		section("Related components", related("fieldset", "form-section", "input")),
	)
}

// controlsPlayground tries the controls that are a *ui.Control.
func controlsPlayground() ui.Component {
	k := newKnobs()
	control := k.pick("Control", "Input", "TextArea", "Select", "RadioGroup", "Checkbox", "Switch")
	label := k.text("Label", "Company")
	help := k.flag("Help text", true)
	required := k.flag("Required", false)
	disabled := k.flag("Disabled", false)
	fail := k.flag("Show an error", false)
	options := []ui.Option{{Value: "free", Label: "Free"}, {Value: "team", Label: "Team"}, {Value: "enterprise", Label: "Enterprise"}}
	return section("Playground",
		playground("input-demo", k,
			func() inputState {
				return inputState{control.Get(), label.Get(), help.Get(), required.Get(), disabled.Get(), fail.Get()}
			},
			func(s inputState) ui.Component {
				form := ui.NewForm()
				reject := func(string) string { return "" }
				if s.fail {
					reject = func(string) string { return "This value was not accepted" }
				}
				text := ui.NewField(form, "value", "", reject)
				flag := ui.NewField(form, "flag", false, func(bool) string {
					if s.fail {
						return "This must be accepted"
					}
					return ""
				})
				var c *ui.Control
				switch s.control {
				case "TextArea":
					c = ui.TextArea(text).Rows(3)
				case "Select":
					c = ui.Select(text, append([]ui.Option{{Value: "", Label: "Choose"}}, options...)...)
				case "RadioGroup":
					c = ui.RadioGroup(text, options...)
				case "Checkbox":
					c = ui.Checkbox(flag)
				case "Switch":
					c = ui.Switch(flag)
				default:
					c = ui.Input(text).Placeholder("Aurora Mills")
				}
				c.Label(s.label)
				if s.help {
					c.Help("Shown under the control, and read with it.")
				}
				if s.required {
					c.Required()
				}
				if s.disabled {
					c.Disabled(reactive.NewSignal(true))
				}
				if s.fail {
					text.Touch()
					flag.Touch()
				}
				return ui.Box(c).MaxWidth(ui.Px(380))
			},
			func(s inputState) string {
				field, arg := `ui.NewField(form, "value", ""`, "value"
				if s.control == "Checkbox" || s.control == "Switch" {
					field = `ui.NewField(form, "value", false`
				}
				call := "ui." + s.control + "(" + arg
				if s.control == "Select" || s.control == "RadioGroup" {
					call += ", options..."
				}
				return lines(
					"form := ui.NewForm()",
					"value := "+field+when(s.fail, ", validate")+")"+when(s.fail, " // validate returns the message, or \"\""),
					" ",
					call+`).Label("`+s.label+`")`+
						when(s.help, `.Help("Shown under the control, and read with it.")`)+
						when(s.required, ".Required()")+
						when(s.disabled, ".Disabled(saving)"),
				)
			}),
	)
}

// labelsPlayground tries where a label goes and what is joined to a control.
func labelsPlayground() ui.Component {
	k := newKnobs()
	label := k.pick("Label position", "Above", "Beside", "Floating", "Inset")
	prefix := k.pick("Prefix", "None", "Text", "Icon")
	suffix := k.pick("Suffix", "None", ".example.com")
	clear := k.flag("Clearable", true)
	counter := k.flag("Counter", false)
	readOnly := k.flag("Read-only", false)
	loading := k.flag("Loading", false)
	all := k.flag("Same position for a whole form", false)
	positions := map[string]ui.LabelPosition{
		"Above": ui.LabelAbove, "Beside": ui.LabelBeside, "Floating": ui.LabelFloating, "Inset": ui.LabelInset,
	}
	return section("Playground: label and adornments",
		playground("field-demo", k,
			func() fieldState {
				return fieldState{label.Get(), prefix.Get(), suffix.Get(), clear.Get(), counter.Get(), readOnly.Get(), loading.Get(), all.Get()}
			},
			func(s fieldState) ui.Component {
				form := ui.NewForm()
				site := ui.Input(ui.NewField(form, "site", "aurora")).Label("Site")
				switch s.prefix {
				case "Text":
					site.Prefix(ui.Text("https://"))
				case "Icon":
					site.Prefix(icons.Search())
				}
				if s.suffix != "None" {
					site.Suffix(ui.Text(s.suffix))
				}
				if s.clear {
					site.Clearable()
				}
				if s.counter {
					site.Counter(20)
				}
				if s.readOnly {
					site.ReadOnly(reactive.NewSignal(true))
				}
				if s.loading {
					site.Loading(reactive.NewSignal(true))
				}
				if !s.all {
					return ui.Box(site.LabelPosition(positions[s.label])).MaxWidth(ui.Px(420))
				}
				return ui.WithFields(ui.FieldDefaults{Label: positions[s.label]}, ui.VBox(
					site,
					ui.Select(ui.NewField(form, "plan", "team"),
						ui.Option{Value: "free", Label: "Free"}, ui.Option{Value: "team", Label: "Team"}).Label("Plan"),
					ui.NumberInput(ui.NewField(form, "seats", 5)).Label("Seats").Suffix(ui.Text("users")),
					ui.DatePicker(ui.NewField(form, "since", "")).Label("Customer since"),
					ui.TextArea(ui.NewField(form, "notes", "")).Label("Notes").Rows(2),
				).Gap(14).MaxWidth(ui.Px(420)))
			},
			func(s fieldState) string {
				position := when(!s.all && s.label != "Above", ".\n\tLabelPosition(ui.Label"+s.label+")")
				input := `ui.Input(site).Label("Site")` + position +
					when(s.prefix == "Text", `.Prefix(ui.Text("https://"))`) +
					when(s.prefix == "Icon", `.Prefix(icons.Search())`) +
					when(s.suffix != "None", `.Suffix(ui.Text("`+s.suffix+`"))`) +
					when(s.clear, ".Clearable()") +
					when(s.counter, ".Counter(20)") +
					when(s.readOnly, ".ReadOnly(locked)") +
					when(s.loading, ".Loading(checking)")
				if !s.all {
					return input
				}
				return lines(
					"// Every control inside follows; one that sets LabelPosition keeps its own.",
					"ui.WithFields(ui.FieldDefaults{Label: ui.Label"+s.label+"}, ui.VBox(",
					"\t"+input+",",
					"\t"+`ui.Select(plan, options...).Label("Plan"),`,
					"\t"+`ui.NumberInput(seats).Label("Seats").Suffix(ui.Text("users")),`,
					"\t"+`ui.DatePicker(since).Label("Customer since"),`,
					"\t"+`ui.TextArea(notes).Label("Notes").Rows(2),`,
					"))",
				)
			}),
		prose("A floating label needs the control to be empty to sit inside it, so a control with a prefix, a `Select` and a control that already has a value show it on the edge. In `LabelFloating` the placeholder appears only while the control has focus."),
	)
}

// masksPlayground tries the masks of an Input.
func masksPlayground() ui.Component {
	k := newKnobs()
	which := k.pick("Mask", "Postal code (CEP)", "CPF", "CNPJ", "CPF or CNPJ", "Phone", "Custom: AAA-0*00")
	type preset struct {
		label, source, check, hint string
		mask                       ui.Mask
		valid                      func(string) string
	}
	presets := map[string]preset{
		"Postal code (CEP)": {"CEP", "ptbr.CEP()", "", "01310-100", ptbr.CEP(), nil},
		"CPF":               {"CPF", "ptbr.CPF()", `ptbr.CheckCPF("This is not a valid CPF")`, "529.982.247-25", ptbr.CPF(), ptbr.CheckCPF("This is not a valid CPF")},
		"CNPJ":              {"CNPJ", "ptbr.CNPJ()", `ptbr.CheckCNPJ("This is not a valid CNPJ")`, "12.ABC.345/01DE-35", ptbr.CNPJ(), ptbr.CheckCNPJ("This is not a valid CNPJ")},
		"CPF or CNPJ":       {"CPF or CNPJ", "ptbr.CPFOrCNPJ()", `ptbr.CheckCPFOrCNPJ("This is not a valid document")`, "", ptbr.CPFOrCNPJ(), ptbr.CheckCPFOrCNPJ("This is not a valid document")},
		"Phone":             {"Phone", "ptbr.Phone()", "", "(11) 93333-4444", ptbr.Phone(), nil},
		"Custom: AAA-0*00":  {"Plate", `ui.NewMask("AAA-0*00").Upper()`, "", "ABC-1D23", ui.NewMask("AAA-0*00").Upper(), nil},
	}
	return section("Playground: masks",
		playground("mask-demo", k,
			func() string { return which.Get() },
			func(name string) ui.Component {
				p := presets[name]
				form := ui.NewForm()
				checks := []func(string) string{ui.MaskComplete(p.mask, "Incomplete")}
				if p.valid != nil {
					checks = append(checks, p.valid)
				}
				f := ui.NewField(form, "masked", "", checks...)
				input := ui.Input(f).Label(p.label).Mask(p.mask)
				if p.hint != "" {
					input.Placeholder(p.hint)
				}
				return ui.VBox(
					input,
					ui.TextFunc(f, func(v string) string { return "The field holds " + strconv.Quote(v) }).Muted(),
				).Gap(12).MaxWidth(ui.Px(320))
			},
			func(name string) string {
				p := presets[name]
				return lines(
					"mask := "+p.source,
					`doc := ui.NewField(form, "doc", "",`,
					"	"+`ui.MaskComplete(mask, "Incomplete"),`+when(p.check != "", "\n\t"+p.check+","),
					")",
					`ui.Input(doc).Label("`+p.label+`").Mask(mask)`,
				)
			}),
		prose("The mask decides what can be typed, not whether the value exists: a CPF with correct check digits may still belong to nobody. Letters are the 26 of ASCII."),
	)
}
