//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/ui"
)

// The pages of the components of the category "selection": what is chosen
// among options, or turned on and off. Checkbox, Switch and RadioGroup are
// a *ui.Control, as Input is; what every control shares is in its page.

func checkboxPage() ui.Component {
	form := ui.NewForm()
	news := ui.NewField(form, "news", false)
	return component("Checkbox",
		"A yes or a no, bound to a field of a form that holds a `bool`.",
		section("Basic usage",
			example(
				ui.Checkbox(news).Label("Send the monthly newsletter"),
				`
import "github.com/soproui/sopro/ui"

form := ui.NewForm()
news := ui.NewField(form, "news", false)

ui.Checkbox(news).Label("Send the monthly newsletter")`),
		),
		section("Properties and methods", api("Checkbox Control")),
		section("Related components", related("checkbox-group", "switch", "input")),
	)
}

func switchPage() ui.Component {
	form := ui.NewForm()
	active := ui.NewField(form, "active", true)
	return component("Switch",
		"Something turned on or off, bound to a field of a form that holds a `bool`.",
		section("Basic usage",
			example(
				ui.Switch(active).Label("Active"),
				`
import "github.com/soproui/sopro/ui"

form := ui.NewForm()
active := ui.NewField(form, "active", true)

ui.Switch(active).Label("Active")`),
		),
		section("Properties and methods", api("Switch Control")),
		section("Related components", related("checkbox", "input")),
	)
}

func radioGroupPage() ui.Component {
	form := ui.NewForm()
	channel := ui.NewField(form, "channel", "email")
	return component("RadioGroup",
		"One choice among a few options, all of them in view.",
		section("Basic usage",
			example(
				ui.RadioGroup(channel,
					ui.Option{Value: "email", Label: "E-mail"}, ui.Option{Value: "phone", Label: "Phone"},
				).Label("Preferred contact"),
				`
import "github.com/soproui/sopro/ui"

form := ui.NewForm()
channel := ui.NewField(form, "channel", "email")

ui.RadioGroup(channel,
    ui.Option{Value: "email", Label: "E-mail"},
    ui.Option{Value: "phone", Label: "Phone"},
).Label("Preferred contact")`),
		),
		section("Properties and methods", api("RadioGroup Control")),
		section("Related components", related("select", "checkbox-group", "input")),
	)
}

func checkboxGroupPage() ui.Component {
	form := ui.NewForm()
	days := ui.NewListField(form, "days", []string{"mon", "wed"}, ui.NotEmpty[string]("Pick at least one day"))
	return component("CheckboxGroup",
		"Several choices among a few options, held as a list.",
		section("Basic usage",
			example(
				ui.CheckboxGroup(days,
					ui.Option{Value: "mon", Label: "Monday"}, ui.Option{Value: "wed", Label: "Wednesday"}, ui.Option{Value: "fri", Label: "Friday"},
				).Label("Delivery days").Required().Inline(),
				`
import "github.com/soproui/sopro/ui"

form := ui.NewForm()
days := ui.NewListField(form, "days", []string{"mon", "wed"},
    ui.NotEmpty[string]("Pick at least one day"))

ui.CheckboxGroup(days,
    ui.Option{Value: "mon", Label: "Monday"},
    ui.Option{Value: "wed", Label: "Wednesday"},
    ui.Option{Value: "fri", Label: "Friday"},
).Label("Delivery days").Required().Inline()`),
		),
		section("Properties and methods",
			api("CheckboxGroup CheckGroupEl",
				prop{"field", "A `*ui.Field[[]string]` created with `ui.NewListField`. It holds the values of the checked options, in the order of the options."},
				prop{"Inline()", "The options in a row that wraps. `RadioGroup` has it too."},
				prop{"Label, Help, Required, Disabled", "As in every control. `ui.NotEmpty` is the validator for \"at least one\"."},
			),
		),
		section("Related components", related("checkbox", "multi-select", "fieldset")),
	)
}

// cityOptions are the options of the examples of Combobox and MultiSelect.
var cityOptions = []ui.Option{
	{Value: "lis", Label: "Lisbon"}, {Value: "opo", Label: "Porto"}, {Value: "rec", Label: "Recife"},
	{Value: "lua", Label: "Luanda"}, {Value: "map", Label: "Maputo"}, {Value: "pra", Label: "Praia"},
}

func comboboxPage() ui.Component {
	form := ui.NewForm()
	city := ui.NewField(form, "city", "opo")
	return component("Combobox",
		"One choice among many, typed to filter or picked from a list.",
		section("Basic usage",
			example(
				ui.VBox(
					ui.Combobox(city, cityOptions...).Label("City").Help("Type to filter."),
					ui.TextFunc(city, func(v string) string { return "Field value: " + v }).Muted().Attr("data-testid", "city-value"),
				).Gap(8).MaxWidth(ui.Px(360)),
				`
import "github.com/soproui/sopro/ui"

form := ui.NewForm()
city := ui.NewField(form, "city", "opo")

ui.Combobox(city,
    ui.Option{Value: "lis", Label: "Lisbon"},
    ui.Option{Value: "opo", Label: "Porto"},
).Label("City").Help("Type to filter.")`),
			prose("One choice among many, or several, typed or picked from a list. They are form controls like the others: a field, a label, validation."),
			prose("The field holds the `Value` of the option; the control shows its `Label`. The arrows open the list and move in it, Enter picks, Escape closes. `Search` waits for a pause in the typing and cancels the request a newer one replaces. Filtering ignores the case of unaccented letters only."),
		),
		section("Options from the server",
			code(`
// Autocomplete: the options come from the server.
ui.Combobox(customer).Label("Customer").Search(func(q string, done func([]ui.Option)) func() {
    return api.Get("/customers/options?q="+router.Escape(q), optionsCodec, func(found []ui.Option, err error) {
        done(found)
    })
})`),
		),
		section("Properties and methods",
			api("Combobox ComboEl",
				prop{"Search(fn)", "Options that come from the server as the user types. `fn` returns a function that cancels the request."},
				prop{"Known(options)", "Labels for values that are not among the current options, such as one that arrived in a link."},
				prop{"EmptyText(text), RemoveLabel(fn)", "The text shown when nothing matches, and the name of the button that removes a chip of `MultiSelect`."},
			),
		),
		section("Related components", related("multi-select", "select", "input")),
	)
}

func multiSelectPage() ui.Component {
	form := ui.NewForm()
	routes := ui.NewListField(form, "routes", []string{"lis"}, ui.NotEmpty[string]("Pick at least one"))
	return component("MultiSelect",
		"Several choices among many, each shown as a chip.",
		section("Basic usage",
			example(
				ui.Box(ui.MultiSelect(routes, cityOptions...).Label("Delivery routes")).MaxWidth(ui.Px(360)),
				`
import "github.com/soproui/sopro/ui"

form := ui.NewForm()
routes := ui.NewListField(form, "routes", []string{"lis"}, ui.NotEmpty[string]("Pick at least one"))

ui.MultiSelect(routes, options...).Label("Delivery routes")`),
			prose("The field is a list, created with `NewListField`. Each choice is a chip with a button to remove it; Backspace in the empty control removes the last one."),
		),
		section("Properties and methods",
			api("MultiSelect ComboEl",
				prop{"EmptyText(text), RemoveLabel(fn)", "The text shown when nothing matches, and the name of the button that removes a chip of `MultiSelect`."},
			),
		),
		section("Related components", related("combobox", "checkbox-group")),
	)
}
