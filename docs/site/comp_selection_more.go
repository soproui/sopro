//go:build js && wasm

package main

import (
	"strconv"
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

// The capabilities of the controls of choice, one section each.

// ---- Checkbox and Switch ----

type toggleState struct{ help, required, disabled bool }

// toggleSections is what Checkbox and Switch have in common: name is the
// constructor, build makes one.
func toggleSections(name, id string, build func(f *ui.Field[bool]) *ui.Control) []ui.Component {
	field := func(on bool) *ui.Field[bool] { return ui.NewField(ui.NewForm(), "flag", on) }
	form := ui.NewForm()
	accept := ui.NewField(form, "accept", false, ui.Required[bool]("This must be accepted"))
	value := field(false)
	k := newKnobs()
	help := k.flag("Help text", false)
	required := k.flag("Required", false)
	disabled := k.flag("Disabled", false)
	shown := field(true)
	return []ui.Component{
		section("Label, help and states",
			example(
				ui.Grid(
					build(field(false)).Label("Off"),
					build(field(true)).Label("On"),
					build(field(false)).Label("With help").Help("Shown under the control."),
					build(field(false)).Label("Required").Required(),
					build(field(false)).Label("Disabled, off").Disabled(reactive.NewSignal(true)),
					build(field(true)).Label("Disabled, on").Disabled(reactive.NewSignal(true)),
				).Columns(1).MD(ui.Columns(2)).Gap(16),
				strings.ReplaceAll(`
ui.NAME(off).Label("Off")
ui.NAME(on).Label("On")
ui.NAME(f).Label("With help").Help("Shown under the control.")
ui.NAME(f).Label("Required").Required()
ui.NAME(f).Label("Disabled, off").Disabled(reactive.NewSignal(true))
ui.NAME(f).Label("Disabled, on").Disabled(reactive.NewSignal(true))`, "NAME", name)),
		),
		section("Errors and validation",
			prose("`ui.Required[bool]` refuses a control that is off."),
			example(
				narrow(
					build(accept).Label("I accept the terms of the service, including the ones about the data of my customers").Required(),
					ui.HBox(
						ui.Button("Check").OnClick(func() { form.Validate() }),
						ui.Button("Start over").Variant(ui.Ghost).OnClick(form.Reset),
					).Gap(8),
				),
				strings.ReplaceAll(`
accept := ui.NewField(form, "accept", false, ui.Required[bool]("This must be accepted"))

ui.NAME(accept).Label("I accept the terms").Required()
ui.Button("Check").OnClick(func() { form.Validate() })`, "NAME", name)),
		),
		section("Reading and setting the value",
			example(
				narrow(
					build(value).Label("Send copies"),
					ui.TextFunc(value, func(on bool) string { return "value = " + strconv.FormatBool(on) }).Muted(),
					ui.Button("Turn on from the code").OnClick(func() { value.Set(true) }),
				),
				strings.ReplaceAll(`
ui.NAME(copies).Label("Send copies")

copies.Get()     // what the user chose
copies.Set(true) // the control follows`, "NAME", name)),
		),
		section("Attributes and classes",
			example(
				narrow(build(field(false)).Label("Named for the browser").Attr("name", "consent").Class("doc-wide")),
				strings.ReplaceAll(`
ui.NAME(f).Label("Named for the browser").Attr("name", "consent").Class("doc-wide")`, "NAME", name)),
		),
		section("Methods of other kinds of control",
			prose("`Control` is shared with text controls and others. These change nothing here: the label stays beside the control, and there is no read-only state."),
			example(
				narrow(build(field(true)).Label("Unchanged").
					LabelPosition(ui.LabelFloating).Placeholder("Choose").Type("email").Rows(4).Inline().
					Clearable().ClearLabel("Clear").Counter(10).Mask(ui.NewMask("AAA")).
					Prefix(ui.Text("Before")).Suffix(ui.Text("After")).
					ReadOnly(reactive.NewSignal(true)).Loading(reactive.NewSignal(true))),
				strings.ReplaceAll(`
ui.NAME(f).Label("Unchanged").
    LabelPosition(ui.LabelFloating).Placeholder("Choose").Type("email").Rows(4).Inline().
    Clearable().ClearLabel("Clear").Counter(10).Mask(ui.NewMask("AAA")).
    Prefix(ui.Text("Before")).Suffix(ui.Text("After")).
    ReadOnly(locked).Loading(saving)`, "NAME", name)),
		),
		section("Playground",
			playground(id, k,
				func() toggleState { return toggleState{help.Get(), required.Get(), disabled.Get()} },
				func(s toggleState) ui.Component {
					c := build(shown).Label("Active")
					if s.help {
						c.Help("Inactive records are left out of the lists.")
					}
					if s.required {
						c.Required()
					}
					if s.disabled {
						c.Disabled(reactive.NewSignal(true))
					}
					return c
				},
				func(s toggleState) string {
					return "ui." + name + `(active).Label("Active")` +
						when(s.help, `.Help("Inactive records are left out of the lists.")`) +
						when(s.required, ".Required()") + when(s.disabled, ".Disabled(locked)")
				}),
		),
	}
}

func checkboxSections() ui.Component {
	return sections(toggleSections("Checkbox", "checkbox-demo", ui.Checkbox)...)
}

func switchSections() ui.Component {
	saved := reactive.NewSignal("")
	busy := reactive.NewSignal(false)
	on := ui.NewField(ui.NewForm(), "alerts", false)
	list := toggleSections("Switch", "switch-demo", ui.Switch)
	return sections(append(list[:len(list):len(list)],
		section("Applied at once",
			prose("A switch is for a setting that takes effect as it is turned. Follow the field, and disable the switch while the change is saved."),
			example(
				core.Func(func(ctx *core.Context) ui.Component {
					var cancel func()
					ctx.OnCleanup(on.Subscribe(func() {
						if cancel != nil {
							cancel()
						}
						busy.Set(true)
						saved.Set("Saving…")
						cancel = dom.SetTimeout(900, func() {
							busy.Set(false)
							saved.Set("Saved")
						})
					}))
					return narrow(
						ui.Switch(on).Label("E-mail alerts").Disabled(busy),
						ui.TextValue[string](saved).Muted(),
					)
				}),
				`
ctx.OnCleanup(alerts.Subscribe(func() {
    saving.Set(true)
    save(alerts.Get(), func() { saving.Set(false) })
}))

ui.Switch(alerts).Label("E-mail alerts").Disabled(saving)`),
		))...)
}

// ---- RadioGroup ----

type radioState struct{ inline, help, required, disabled bool }

func radioOptions() []ui.Option {
	return []ui.Option{{Value: "email", Label: "E-mail"}, {Value: "phone", Label: "Phone"}, {Value: "post", Label: "Post"}}
}

func radioGroupSections() ui.Component {
	field := func(v string) *ui.Field[string] { return ui.NewField(ui.NewForm(), "channel", v) }
	k := newKnobs()
	inline := k.flag("Inline", false)
	help := k.flag("Help text", false)
	required := k.flag("Required", false)
	disabled := k.flag("Disabled", false)
	chosen := field("email")
	read := field("")
	return sections(
		section("In a row",
			prose("`Inline` lays the options in a row that wraps."),
			example(
				ui.RadioGroup(field("email"), radioOptions()...).Label("Send the invoice by").Inline(),
				`
ui.RadioGroup(channel, options...).Label("Send the invoice by").Inline()`),
		),
		section("Label, help and states",
			example(
				ui.Grid(
					ui.RadioGroup(field(""), radioOptions()...).Label("Nothing chosen"),
					ui.RadioGroup(field("phone"), radioOptions()...).Label("With help").Help("Used for delivery notices."),
					ui.RadioGroup(field(""), radioOptions()...).Label("Required").Required(),
					ui.RadioGroup(field("phone"), radioOptions()...).Label("Disabled").Disabled(reactive.NewSignal(true)),
				).Columns(1).MD(ui.Columns(2)).Gap(16),
				`
ui.RadioGroup(none, options...).Label("Nothing chosen")
ui.RadioGroup(f, options...).Label("With help").Help("Used for delivery notices.")
ui.RadioGroup(f, options...).Label("Required").Required()
ui.RadioGroup(f, options...).Label("Disabled").Disabled(reactive.NewSignal(true))`),
		),
		section("Errors and validation",
			example(
				checked(func(f *ui.Field[string]) ui.Component {
					return ui.RadioGroup(f, radioOptions()...).Label("Preferred contact").Required()
				}),
				`
channel := ui.NewField(form, "channel", "", ui.Required[string]("Fill this in"))

ui.RadioGroup(channel, options...).Label("Preferred contact").Required()
ui.Button("Check").OnClick(func() { form.Validate() })`),
		),
		section("Reading and setting the value",
			example(
				narrow(
					ui.RadioGroup(read, radioOptions()...).Label("Notify by").Inline(),
					ui.TextFunc(read, func(v string) string { return "value = " + strconv.Quote(v) }).Muted(),
					ui.HBox(
						ui.Button("Choose phone").OnClick(func() { read.Set("phone") }),
						ui.Button("Clear").Variant(ui.Ghost).OnClick(func() { read.Set("") }),
					).Gap(8),
				),
				`
ui.RadioGroup(channel, options...).Label("Notify by").Inline()

channel.Set("phone")
channel.Set("") // nothing chosen`),
		),
		section("Attributes and classes",
			prose("`Attr` goes to the `<fieldset>` of the group."),
			example(
				ui.RadioGroup(field("email"), radioOptions()...).Label("Channel").Attr("data-field", "channel").Class("doc-wide"),
				`
ui.RadioGroup(channel, options...).Label("Channel").Attr("data-field", "channel").Class("doc-wide")`),
		),
		section("Methods of other kinds of control",
			prose("`Control` is shared with other constructors. A `RadioGroup` ignores these: the label is always above the options."),
			example(
				ui.RadioGroup(field("email"), radioOptions()...).Label("Unchanged").
					LabelPosition(ui.LabelBeside).Placeholder("Choose").Type("email").Rows(4).
					Clearable().ClearLabel("Clear").Counter(10).Mask(ui.NewMask("AAA")).
					Prefix(ui.Text("Before")).Suffix(ui.Text("After")).
					ReadOnly(reactive.NewSignal(true)).Loading(reactive.NewSignal(true)),
				`
ui.RadioGroup(channel, options...).Label("Unchanged").
    LabelPosition(ui.LabelBeside).Placeholder("Choose").Type("email").Rows(4).
    Clearable().ClearLabel("Clear").Counter(10).Mask(ui.NewMask("AAA")).
    Prefix(ui.Text("Before")).Suffix(ui.Text("After")).
    ReadOnly(locked).Loading(saving)`),
		),
		section("Playground",
			playground("radio-demo", k,
				func() radioState { return radioState{inline.Get(), help.Get(), required.Get(), disabled.Get()} },
				func(s radioState) ui.Component {
					c := ui.RadioGroup(chosen, radioOptions()...).Label("Preferred contact")
					if s.inline {
						c.Inline()
					}
					if s.help {
						c.Help("Used for delivery notices.")
					}
					if s.required {
						c.Required()
					}
					if s.disabled {
						c.Disabled(reactive.NewSignal(true))
					}
					return narrow(c)
				},
				func(s radioState) string {
					return `ui.RadioGroup(channel, options...).Label("Preferred contact")` +
						when(s.inline, ".Inline()") + when(s.help, `.Help("Used for delivery notices.")`) +
						when(s.required, ".Required()") + when(s.disabled, ".Disabled(locked)")
				}),
		),
	)
}

func radioGroupKeys() ui.Component {
	return section("Keyboard and accessibility",
		list(
			"The group is a `<fieldset>` with the role `radiogroup`, named by its `<legend>`.",
			"Tab enters the group and the arrows move the choice, as the radio buttons of the browser do.",
		),
	)
}

// ---- CheckboxGroup ----

func weekOptions() []ui.Option {
	return []ui.Option{{Value: "mon", Label: "Monday"}, {Value: "tue", Label: "Tuesday"}, {Value: "wed", Label: "Wednesday"}, {Value: "thu", Label: "Thursday"}, {Value: "fri", Label: "Friday"}}
}

func checkboxGroupSections() ui.Component {
	field := func(v ...string) *ui.Field[[]string] { return ui.NewListField(ui.NewForm(), "days", v) }
	form := ui.NewForm()
	must := ui.NewListField(form, "days", []string{}, ui.NotEmpty[string]("Pick at least one day"))
	all := field("tue")
	k := newKnobs()
	inline := k.flag("Inline", true)
	help := k.flag("Help text", false)
	required := k.flag("Required", false)
	disabled := k.flag("Disabled", false)
	chosen := field("mon")
	return sections(
		section("Label, help and states",
			example(
				ui.Grid(
					ui.CheckboxGroup(field("mon"), weekOptions()...).Label("One per line"),
					ui.CheckboxGroup(field("mon"), weekOptions()...).Label("With help").Help("Days the truck passes."),
					ui.CheckboxGroup(field(), weekOptions()...).Label("Required").Required(),
					ui.CheckboxGroup(field("mon", "fri"), weekOptions()...).Label("Disabled").Disabled(reactive.NewSignal(true)),
				).Columns(1).MD(ui.Columns(2)).Gap(16),
				`
ui.CheckboxGroup(days, options...).Label("One per line")
ui.CheckboxGroup(days, options...).Label("With help").Help("Days the truck passes.")
ui.CheckboxGroup(days, options...).Label("Required").Required()
ui.CheckboxGroup(days, options...).Label("Disabled").Disabled(reactive.NewSignal(true))`),
		),
		section("Errors and validation",
			example(
				narrow(
					ui.CheckboxGroup(must, weekOptions()...).Label("Delivery days").Required().Inline(),
					ui.HBox(
						ui.Button("Check").OnClick(func() { form.Validate() }),
						ui.Button("Start over").Variant(ui.Ghost).OnClick(form.Reset),
					).Gap(8),
				),
				`
days := ui.NewListField(form, "days", []string{}, ui.NotEmpty[string]("Pick at least one day"))

ui.CheckboxGroup(days, options...).Label("Delivery days").Required().Inline()
ui.Button("Check").OnClick(func() { form.Validate() })`),
		),
		section("All and none",
			prose("The value is the list of the field, so buttons of the application can set it."),
			example(
				narrow(
					ui.CheckboxGroup(all, weekOptions()...).Label("Days").Inline(),
					ui.HBox(
						ui.Button("All").OnClick(func() { all.Set([]string{"mon", "tue", "wed", "thu", "fri"}) }),
						ui.Button("None").OnClick(func() { all.Set([]string{}) }),
					).Gap(8),
					ui.TextFunc(all, func(v []string) string { return "value = " + strings.Join(v, ", ") }).Muted(),
				),
				`
ui.CheckboxGroup(days, options...).Label("Days").Inline()
ui.Button("All").OnClick(func() { days.Set([]string{"mon", "tue", "wed", "thu", "fri"}) })
ui.Button("None").OnClick(func() { days.Set([]string{}) })`),
		),
		section("Attributes and classes",
			prose("`Attr` goes to the `<fieldset>` of the group. `LabelPosition` and `Placeholder` change nothing here."),
			example(
				ui.CheckboxGroup(field("wed"), weekOptions()...).Label("Route").Inline().
					Attr("data-field", "route").Class("doc-wide").LabelPosition(ui.LabelBeside).Placeholder("Choose"),
				`
ui.CheckboxGroup(days, options...).Label("Route").Inline().
    Attr("data-field", "route").Class("doc-wide").
    LabelPosition(ui.LabelBeside).Placeholder("Choose")`),
		),
		section("Playground",
			playground("checks-demo", k,
				func() radioState { return radioState{inline.Get(), help.Get(), required.Get(), disabled.Get()} },
				func(s radioState) ui.Component {
					c := ui.CheckboxGroup(chosen, weekOptions()...).Label("Delivery days")
					if s.inline {
						c.Inline()
					}
					if s.help {
						c.Help("Days the truck passes.")
					}
					if s.required {
						c.Required()
					}
					if s.disabled {
						c.Disabled(reactive.NewSignal(true))
					}
					return c
				},
				func(s radioState) string {
					return `ui.CheckboxGroup(days, options...).Label("Delivery days")` +
						when(s.inline, ".Inline()") + when(s.help, `.Help("Days the truck passes.")`) +
						when(s.required, ".Required()") + when(s.disabled, ".Disabled(locked)")
				}),
		),
	)
}

func checkboxGroupKeys() ui.Component {
	return section("Keyboard and accessibility",
		list(
			"The group is a `<fieldset>` named by its `<legend>`.",
			"Each box is reached with Tab and toggled with Space.",
		),
	)
}

// ---- Combobox ----

// comboSearch answers after a moment, the way a server would, and returns
// what abandons the question.
func comboSearch(q string, done func([]ui.Option)) (cancel func()) {
	return dom.SetTimeout(500, func() {
		var found []ui.Option
		for _, o := range cityOptions {
			if ui.ContainsFold(o.Label, q) {
				found = append(found, o)
			}
		}
		done(found)
	})
}

type comboState struct {
	placeholder, empty, search bool
	f                          formState
}

func comboboxSearchExample() ui.Component {
	city := ui.NewField(ui.NewForm(), "city", "")
	return example(
		narrow(
			ui.Combobox(city).Label("City on the server").Search(comboSearch).Help("Answers after half a second."),
			ui.TextFunc(city, func(v string) string { return "value = " + strconv.Quote(v) }).Muted(),
		),
		`
ui.Combobox(city).Label("City on the server").
    Search(func(q string, done func([]ui.Option)) (cancel func()) {
        // Ask the server, call done with the options,
        // and return what cancels the request.
        return dom.SetTimeout(500, func() { done(matching(q)) })
    })`)
}

func comboboxSections() ui.Component {
	field := func(v string) *ui.Field[string] { return ui.NewField(ui.NewForm(), "city", v) }
	linked := field("cust-42")
	known := reactive.NewSignalFunc[[]ui.Option](nil, nil)
	k := newKnobs()
	placeholder := k.flag("Placeholder", false)
	empty := k.flag("EmptyText", false)
	search := k.flag("Search from the server", false)
	common := fieldKnobs(k)
	chosen := field("")
	return sections(
		section("Known labels",
			prose("A value that is not among the options is shown as it is. `Known` gives the control its label when the application has it, for a value that came in a link or a saved record."),
			example(
				narrow(
					ui.Combobox(linked).Label("Customer").Search(comboSearch).Known(known),
					ui.Button("Load the label").OnClick(func() {
						known.Set([]ui.Option{{Value: "cust-42", Label: "Aurora Mills"}})
					}),
				),
				`
ui.Combobox(customer).Label("Customer").Search(findCustomers).Known(known)

// Later, when the record arrives:
known.Set([]ui.Option{{Value: "cust-42", Label: "Aurora Mills"}})`),
		),
		section("Nothing found",
			example(
				narrow(ui.Combobox(field(""), cityOptions...).Label("City of delivery").
					Placeholder("Type a city").EmptyText("No city by that name")),
				`
ui.Combobox(city, options...).Label("City of delivery").
    Placeholder("Type a city").
    EmptyText("No city by that name")`),
		),
		section("Label, help and states",
			example(
				eachState(func(label string, s formState) ui.Component {
					return dress(ui.Combobox(field("rec"), cityOptions...).Label(label), s, "Where the order goes.")
				}),
				statesSource("ui.Combobox(field, options...)")),
		),
		section("Errors and validation",
			example(
				checked(func(f *ui.Field[string]) ui.Component {
					return ui.Combobox(f, cityOptions...).Label("City").Required()
				}),
				`
city := ui.NewField(form, "city", "", ui.Required[string]("Fill this in"))

ui.Combobox(city, options...).Label("City").Required()
ui.Button("Check").OnClick(func() { form.Validate() })`),
		),
		section("Attributes and classes",
			prose("`Attr` reaches the input. `RemoveLabel` is for `MultiSelect` and changes nothing here."),
			example(
				narrow(ui.Combobox(field("lis"), cityOptions...).Label("Branch").
					Attr("data-field", "branch").Class("doc-wide").
					RemoveLabel(func(label string) string { return "Remove " + label })),
				`
ui.Combobox(branch, options...).Label("Branch").
    Attr("data-field", "branch").
    Class("doc-wide").
    RemoveLabel(func(label string) string { return "Remove " + label })`),
		),
		section("Playground",
			playground("combobox-demo", k,
				func() comboState { return comboState{placeholder.Get(), empty.Get(), search.Get(), common()} },
				func(s comboState) ui.Component {
					c := ui.Combobox(chosen, cityOptions...).Label("City")
					if s.placeholder {
						c.Placeholder("Type a city")
					}
					if s.empty {
						c.EmptyText("No city by that name")
					}
					if s.search {
						c.Search(comboSearch)
					}
					return narrow(dress(c, s.f, "Type to filter."))
				},
				func(s comboState) string {
					return `ui.Combobox(city, options...).Label("City")` +
						when(s.placeholder, `.Placeholder("Type a city")`) +
						when(s.empty, `.EmptyText("No city by that name")`) +
						when(s.search, ".Search(findCities)") + s.f.source("Type to filter.")
				}),
		),
	)
}

// ---- MultiSelect ----

type multiState struct {
	placeholder, empty, remove, search bool
	f                                  formState
}

func multiSelectSections() ui.Component {
	// The fields start empty: the chips appear as cities are picked.
	field := func() *ui.Field[[]string] { return ui.NewListField(ui.NewForm(), "cities", []string{}) }
	form := ui.NewForm()
	must := ui.NewListField(form, "cities", []string{}, ui.NotEmpty[string]("Pick at least one"))
	filled, server := field(), field()
	k := newKnobs()
	placeholder := k.flag("Placeholder", false)
	empty := k.flag("EmptyText", false)
	remove := k.flag("RemoveLabel", false)
	search := k.flag("Search from the server", false)
	common := fieldKnobs(k)
	chosen := field()
	takeOut := func(label string) string { return "Take " + label + " off the route" }
	return sections(
		section("Chips",
			prose("Picking a chosen option again takes it out, and so does the button of its chip."),
			example(
				narrow(
					ui.MultiSelect(filled, cityOptions...).Label("Stops").RemoveLabel(takeOut),
					ui.HBox(
						ui.Button("Pick every city").OnClick(func() { filled.Set([]string{"lis", "opo", "rec", "lua", "map", "pra"}) }),
						ui.Button("Pick none").Variant(ui.Ghost).OnClick(func() { filled.Set([]string{}) }),
					).Gap(8).Wrap(),
				),
				`
ui.MultiSelect(stops, options...).Label("Stops").
    RemoveLabel(func(label string) string { return "Take " + label + " off the route" })

stops.Set([]string{"lis", "opo", "rec"}) // the chips follow`),
		),
		section("Options from the server",
			example(
				narrow(ui.MultiSelect(server).Label("Branches on the server").Search(comboSearch).
					Known(reactive.NewSignalFunc[[]ui.Option](cityOptions, nil))),
				`
ui.MultiSelect(branches).Label("Branches on the server").
    Search(findBranches). // returns what cancels the request
    Known(knownBranches)  // labels for values already chosen`),
		),
		section("Label, help and states",
			example(
				eachState(func(label string, s formState) ui.Component {
					return dress(ui.MultiSelect(field(), cityOptions...).Label(label), s, "The order of picking is kept.")
				}),
				statesSource("ui.MultiSelect(field, options...)")),
		),
		section("Errors and validation",
			example(
				narrow(
					ui.MultiSelect(must, cityOptions...).Label("Cities served").Required(),
					ui.HBox(
						ui.Button("Check").OnClick(func() { form.Validate() }),
						ui.Button("Start over").Variant(ui.Ghost).OnClick(form.Reset),
					).Gap(8),
				),
				`
cities := ui.NewListField(form, "cities", []string{}, ui.NotEmpty[string]("Pick at least one"))

ui.MultiSelect(cities, options...).Label("Cities served").Required()
ui.Button("Check").OnClick(func() { form.Validate() })`),
		),
		section("Placeholder, attributes and classes",
			example(
				narrow(ui.MultiSelect(field(), cityOptions...).Label("Regions").
					Placeholder("Add a city").EmptyText("No city by that name").
					Attr("data-field", "regions").Class("doc-wide")),
				`
ui.MultiSelect(regions, options...).Label("Regions").
    Placeholder("Add a city").
    EmptyText("No city by that name").
    Attr("data-field", "regions").
    Class("doc-wide")`),
		),
		section("Playground",
			playground("multi-demo", k,
				func() multiState {
					return multiState{placeholder.Get(), empty.Get(), remove.Get(), search.Get(), common()}
				},
				func(s multiState) ui.Component {
					c := ui.MultiSelect(chosen, cityOptions...).Label("Cities")
					if s.placeholder {
						c.Placeholder("Add a city")
					}
					if s.empty {
						c.EmptyText("No city by that name")
					}
					if s.remove {
						c.RemoveLabel(takeOut)
					}
					if s.search {
						c.Search(comboSearch)
					}
					return narrow(dress(c, s.f, "The order of picking is kept."))
				},
				func(s multiState) string {
					return `ui.MultiSelect(cities, options...).Label("Cities")` +
						when(s.placeholder, `.Placeholder("Add a city")`) +
						when(s.empty, `.EmptyText("No city by that name")`) +
						when(s.remove, ".RemoveLabel(takeOut)") +
						when(s.search, ".Search(findCities)") + s.f.source("The order of picking is kept.")
				}),
		),
	)
}

func multiSelectKeys() ui.Component {
	return section("Keyboard and accessibility",
		list(
			"The down and up arrows open the list and move in it, Enter picks and leaves it open, Escape closes.",
			"Backspace in the empty control removes the last chip.",
			"Each chip has a button named after its option.",
		),
	)
}

// ---- ColorPicker, Fieldset and FileUpload ----

type colorState struct{ label, swatches, class bool }

func colorSections() ui.Component {
	tag := reactive.NewSignal("#7c3aed")
	plain := reactive.NewSignal("#15803d")
	k := newKnobs()
	label := k.flag("Label", true)
	swatches := k.flag("Swatches", true)
	class := k.flag("Class", false)
	chosen := reactive.NewSignal("#b91c1c")
	offered := []string{"#00726e", "#1d4ed8", "#b91c1c", "#334155"}
	return sections(
		section("Without offered colors",
			example(
				narrow(
					ui.ColorPicker(plain).Label("Chart color").Class("doc-wide"),
					ui.TextFunc(plain, func(c string) string {
						r, g, b, ok := ui.ParseColor(c)
						if !ok {
							return "Not a color"
						}
						return "ParseColor: " + strconv.Itoa(r) + ", " + strconv.Itoa(g) + ", " + strconv.Itoa(b) +
							". FormatColor: " + ui.FormatColor(r, g, b) + ". ReadableOn: " + ui.ReadableOn(c)
					}).Muted(),
				),
				`
ui.ColorPicker(color).Label("Chart color").Class("doc-wide")

r, g, b, ok := ui.ParseColor(color.Get()) // "#rrggbb" or "#rgb"
ui.FormatColor(r, g, b)                   // "#rrggbb"
ui.ReadableOn(color.Get())                // "#000000" or "#ffffff"`),
		),
		section("Behind a button",
			example(
				ui.HBox(
					ui.Popover(icons.Drop(), ui.ColorPicker(tag).Label("Tag color").Swatches(offered...)).Label("Choose the tag color"),
					ui.TextValue[string](tag),
				).Gap(12).Align(ui.AlignCenter),
				`
ui.Popover(icons.Drop(), ui.ColorPicker(tag).Label("Tag color").Swatches(colors...)).
    Label("Choose the tag color")`),
		),
		section("Playground",
			playground("color-play", k,
				func() colorState { return colorState{label.Get(), swatches.Get(), class.Get()} },
				func(s colorState) ui.Component {
					p := ui.ColorPicker(chosen)
					if s.label {
						p.Label("Status color")
					}
					if s.swatches {
						p.Swatches(offered...)
					}
					if s.class {
						p.Class("doc-wide")
					}
					return narrow(p, ui.TextValue[string](chosen).Muted())
				},
				func(s colorState) string {
					return "ui.ColorPicker(color)" + when(s.label, `.Label("Status color")`) +
						when(s.swatches, `.Swatches("`+strings.Join(offered, `", "`)+`")`) + when(s.class, `.Class("doc-wide")`)
				}),
		),
	)
}

func colorKeys() ui.Component {
	return section("Keyboard and accessibility",
		list(
			"The picker is a group named by `Label`. The area and the bar are sliders reached with Tab.",
			"Each offered color is a button named by its code, and says whether it is the one chosen.",
		),
	)
}

func fieldsetSections() ui.Component {
	field := func(v string) *ui.Field[string] { return ui.NewField(ui.NewForm(), "value", v) }
	locked := ui.NewField(ui.NewForm(), "locked", true)
	form := ui.NewForm()
	holder := ui.NewField(form, "holder", "", ui.Required[string]("Enter the holder"))
	iban := ui.NewField(form, "account", "", ui.Required[string]("Enter the account"))
	return sections(
		section("Columns",
			prose("`Columns` applies from 640px of width; below it there is one column."),
			example(
				ui.Fieldset("Address",
					ui.Input(field("")).Label("Street"), ui.Input(field("")).Label("Number"),
					ui.Input(field("")).Label("City"), ui.Input(field("")).Label("Postal code"),
				).Columns(2).Class("doc-wide"),
				`
ui.Fieldset("Address", street, number, city, code).Columns(2).Class("doc-wide")`),
		),
		section("Disabled as a whole",
			example(
				narrow(
					ui.Switch(locked).Label("Lock the billing data"),
					ui.Fieldset("Billing",
						ui.Input(field("Aurora Mills")).Label("Legal name"),
						ui.Select(field("team"), selectDemoPlans()...).Label("Plan"),
						ui.Checkbox(ui.NewField(ui.NewForm(), "auto", true)).Label("Charge automatically"),
					).Disabled(locked),
				),
				`
ui.Fieldset("Billing", legalName, plan, auto).Disabled(locked)`),
		),
		section("Errors and validation",
			prose("Each control shows its own message. The fieldset has no message of its own, and its fields are not validated while it is disabled."),
			example(
				narrow(
					ui.Fieldset("Bank account",
						ui.Input(holder).Label("Holder").Required(),
						ui.Input(iban).Label("Account").Required(),
					).Help("Both are needed to pay."),
					ui.Button("Check").OnClick(func() { form.Validate() }),
				),
				`
ui.Fieldset("Bank account",
    ui.Input(holder).Label("Holder").Required(),
    ui.Input(account).Label("Account").Required(),
).Help("Both are needed to pay.")`),
		),
	)
}

func fieldsetKeys() ui.Component {
	return section("Keyboard and accessibility",
		list(
			"The caption is a `<legend>`, announced with each control inside; the help describes the group.",
			"A disabled fieldset takes its controls out of the Tab order.",
		),
	)
}

func uploadSections() ui.Component {
	custom := ui.NewFiles()
	typed := ui.NewFiles()
	locked := ui.NewField(ui.NewForm(), "locked", false)
	own := ui.NewFiles()
	return sections(
		section("Prompt and help",
			example(
				ui.Box(ui.FileUpload(custom).Label("Photo of the delivery").Prompt("Take or choose a photo").
					Help("JPG or PNG").Accept(".jpg", ".jpeg", ".png").Previews().Class("doc-wide")).MaxWidth(ui.Px(420)),
				`
ui.FileUpload(files).Label("Photo of the delivery").
    Prompt("Take or choose a photo").
    Help("JPG or PNG").
    Accept(".jpg", ".jpeg", ".png").
    Previews().
    Class("doc-wide")`),
		),
		section("Types and sizes",
			prose("`Accept` takes extensions, MIME types and families. A file refused is named under the list."),
			example(
				ui.Box(ui.FileUpload(typed).Label("Invoices").Accept(".xml", "application/pdf").
					MaxSize(200<<10).Multiple().Help("XML or PDF, up to "+ui.FileSize(200<<10))).MaxWidth(ui.Px(420)),
				`
ui.FileUpload(files).Label("Invoices").
    Accept(".xml", "application/pdf").
    MaxSize(200 << 10).Multiple().
    Help("XML or PDF, up to " + ui.FileSize(200<<10))`),
		),
		section("Disabled and required",
			prose("`Disabled` follows a value, as while sending. A `FileUpload` is not bound to a field of a form and has no required mark: check the list before sending."),
			example(
				narrow(
					ui.Switch(locked).Label("Sending in progress"),
					ui.FileUpload(ui.NewFiles()).Label("Contract to sign").Disabled(locked),
				),
				`
ui.FileUpload(files).Label("Contract to sign").Disabled(sending)`),
		),
		section("Working with the list",
			prose("Choose some files, then use the buttons."),
			example(
				core.Func(func(ctx *core.Context) ui.Component {
					changes := reactive.NewSignal(0)
					ctx.OnCleanup(own.Subscribe(func() { changes.Set(changes.Get() + 1) }))
					summary := reactive.NewComputed(ctx.Scope(), func() string {
						var names []string
						for _, f := range own.Get() {
							names = append(names, f.Name()+" ("+ui.FileSize(f.Size())+")")
						}
						return strconv.Itoa(len(names)) + " file(s), " + strconv.Itoa(changes.Get()) + " change(s): " + strings.Join(names, ", ")
					}, own, changes)
					return narrow(
						ui.FileUpload(own).Label("Receipts").Multiple(),
						ui.TextValue[string](summary).Muted(),
						ui.HBox(
							ui.Button("Remove the first").OnClick(func() { own.Remove(0) }),
							ui.Button("Clear the list").Variant(ui.Ghost).OnClick(own.Clear),
						).Gap(8).Wrap(),
					)
				}),
				`
files := ui.NewFiles()
stop := files.Subscribe(func() { /* the list changed */ })

files.Get()     // []dom.File, in the order they were chosen
files.Remove(0) // what the button of a file does
files.Clear()   // as after they were sent`),
		),
		section("File sizes",
			example(
				narrow(
					ui.Text(ui.FileSize(512)),
					ui.Text(ui.FileSize(300<<10)),
					ui.Text(ui.FileSize(1536<<10)),
					ui.Text(ui.FileSize(3<<30)),
				),
				`
ui.FileSize(512)        // 512 B
ui.FileSize(300 << 10)  // 300 KB
ui.FileSize(1536 << 10) // 1.5 MB
ui.FileSize(3 << 30)    // 3 GB`),
		),
	)
}

func uploadKeys() ui.Component {
	return section("Keyboard and accessibility",
		list(
			"The file input takes the focus, and the area shows it. Enter or Space opens the chooser.",
			"Each remove button is named after its file, and removing returns the focus to the control.",
			"Refused files are announced with the role `alert`.",
		),
	)
}
