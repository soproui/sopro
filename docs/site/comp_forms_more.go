//go:build js && wasm

package main

import (
	"strconv"
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/locale/ptbr"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

// The capabilities of the controls of text and numbers, one section each.

// controlStates is the section that shows a control in each of its states.
func controlStates(ctor, help string, build func() *ui.Control) ui.Component {
	return section("Label, help and states",
		example(
			eachState(func(label string, s formState) ui.Component {
				return dress(build().Label(label), s, help)
			}),
			statesSource(ctor)),
	)
}

// controlFilled is a form field with a value, for the examples.
func controlFilled(value string) *ui.Field[string] { return ui.NewField(ui.NewForm(), "value", value) }

// controlFlags are two switches and the fields they follow, for the states
// that are a reactive value.
func controlFlags() (*ui.Field[bool], *ui.Field[bool]) {
	form := ui.NewForm()
	return ui.NewField(form, "readonly", true), ui.NewField(form, "loading", true)
}

// ---- Input ----

func inputSections() ui.Component {
	form := ui.NewForm()
	email := ui.NewField(form, "email", "", ui.Required[string]("Enter an e-mail"), ui.Email("This is not an e-mail address"))
	user := ui.NewField(form, "user", "", ui.MinLen(3, "Use at least 3 characters"), ui.MaxLen(12, "Use at most 12 characters"),
		ui.Check(func(v string) bool { return !strings.Contains(v, " ") }, "No spaces"))
	readOnly, loading := controlFlags()
	plate := ui.NewMask("AAA-0*00").Upper()
	phone := ptbr.Phone()
	stored := ui.NewField(form, "stored", "", ui.MaskComplete(plate, "Incomplete"))
	return sections(
		section("Types",
			prose("`Type` is the HTML type of the input. It chooses the keyboard of a phone and what the browser offers to fill in. It adds no validation."),
			example(
				ui.Grid(
					ui.Input(controlFilled("Ana Lima")).Label("Text"),
					ui.Input(controlFilled("ana@example.com")).Label("E-mail").Type("email"),
					ui.Input(controlFilled("secret123")).Label("Password").Type("password"),
					ui.Input(controlFilled("invoice")).Label("Search").Type("search"),
					ui.Input(controlFilled("+55 11 93333-4444")).Label("Phone").Type("tel"),
					ui.Input(controlFilled("https://example.com")).Label("Address").Type("url"),
					ui.Input(controlFilled("2026-03-21")).Label("Browser date").Type("date"),
				).Columns(1).MD(ui.Columns(2)).Gap(16),
				`
ui.Input(name).Label("Text")
ui.Input(email).Label("E-mail").Type("email")
ui.Input(password).Label("Password").Type("password")
ui.Input(query).Label("Search").Type("search")
ui.Input(phone).Label("Phone").Type("tel")
ui.Input(site).Label("Address").Type("url")
ui.Input(day).Label("Browser date").Type("date") // see DatePicker`),
		),
		controlStates("ui.Input(field)", "As it is written on the invoice.", func() *ui.Control { return ui.Input(controlFilled("")) }),
		section("Errors and validation",
			prose("The checks belong to the field. The message appears under the control once it was left or the form was validated."),
			example(
				narrow(
					ui.Input(email).Label("E-mail").Type("email").Required(),
					ui.Input(user).Label("User name").Help("3 to 12 characters, no spaces."),
					ui.HBox(
						ui.Button("Check").OnClick(func() { form.Validate() }),
						ui.Button("Start over").Variant(ui.Ghost).OnClick(form.Reset),
					).Gap(8),
				),
				`
email := ui.NewField(form, "email", "",
    ui.Required[string]("Enter an e-mail"), ui.Email("This is not an e-mail address"))
user := ui.NewField(form, "user", "",
    ui.MinLen(3, "Use at least 3 characters"),
    ui.MaxLen(12, "Use at most 12 characters"),
    ui.Check(func(v string) bool { return !strings.Contains(v, " ") }, "No spaces"))

ui.Button("Check").OnClick(func() { form.Validate() })`),
		),
		section("Prefix, suffix and clear button",
			example(
				narrow(
					ui.Input(controlFilled("aurora")).Label("Site").Prefix(ui.Text("https://")).Suffix(ui.Text(".example.com")),
					ui.Input(controlFilled("invoice 214")).Label("Search").Prefix(icons.Search()).Clearable().ClearLabel("Clear the search"),
				),
				`
ui.Input(site).Label("Site").Prefix(ui.Text("https://")).Suffix(ui.Text(".example.com"))
ui.Input(query).Label("Search").Prefix(icons.Search()).Clearable().ClearLabel("Clear the search")`),
		),
		section("Character counter",
			example(
				narrow(ui.Input(controlFilled("Aurora Mills")).Label("Trade name").Counter(30)),
				`
ui.Input(name).Label("Trade name").Counter(30) // no more than 30 are accepted`),
		),
		section("Read-only and loading",
			prose("A read-only value can be focused and copied, and is still validated. `Loading` is for a value that is being checked or fetched."),
			example(
				narrow(
					ui.Switch(readOnly).Label("Lock the number"),
					ui.Switch(loading).Label("Looking the number up"),
					ui.Input(controlFilled("2026-000214")).Label("Order number").ReadOnly(readOnly).Loading(loading),
				),
				`
ui.Input(number).Label("Order number").ReadOnly(locked).Loading(checking)`),
		),
		section("Masks",
			prose("`Mask` formats while the user types; the field holds the text without the literals. `MaskComplete` refuses a mask partly filled."),
			example(
				narrow(
					ui.Input(stored).Label("Plate").Mask(plate).Placeholder("ABC-1D23"),
					ui.Input(controlFilled("11933334444")).Label("Phone").Mask(phone),
					ui.Input(controlFilled("52998224725")).Label("CPF").Mask(ptbr.CPF()),
					ui.TextFunc(stored, func(v string) string { return "The field holds " + strconv.Quote(v) }).Muted(),
				),
				`
plate := ui.NewMask("AAA-0*00").Upper()
stored := ui.NewField(form, "plate", "", ui.MaskComplete(plate, "Incomplete"))

ui.Input(stored).Label("Plate").Mask(plate).Placeholder("ABC-1D23")
ui.Input(phone).Label("Phone").Mask(ptbr.Phone())
ui.Input(doc).Label("CPF").Mask(ptbr.CPF())`),
		),
		section("Masks outside a control",
			prose("The same rules serve a table or a value that came from elsewhere."),
			example(
				narrow(
					ui.Text("Format: "+phone.Format("11933334444")),
					ui.Text("Strip: "+phone.Strip("(11) 93333-4444")),
					ui.Text("Complete: "+strconv.FormatBool(phone.Complete("119333"))),
				),
				`
phone := ptbr.Phone()

phone.Format("11933334444")     // (11) 93333-4444
phone.Strip("(11) 93333-4444")  // 11933334444
phone.Complete("119333")        // false`),
		),
		section("Labels for a whole form",
			prose("`LabelPosition` sets one control; `WithFields` sets every control inside, and one that sets its own keeps it."),
			example(
				ui.Box(ui.WithFields(ui.FieldDefaults{Label: ui.LabelBeside}, ui.VBox(
					ui.Input(controlFilled("Aurora Mills")).Label("Company"),
					ui.Input(controlFilled("Recife")).Label("City"),
					ui.Input(controlFilled("")).Label("Notes").LabelPosition(ui.LabelAbove),
				).Gap(12))).MaxWidth(ui.Px(420)),
				`
ui.WithFields(ui.FieldDefaults{Label: ui.LabelBeside}, ui.VBox(
    ui.Input(company).Label("Company"),
    ui.Input(city).Label("City"),
    ui.Input(notes).Label("Notes").LabelPosition(ui.LabelAbove),
))`),
		),
		section("Placeholder, attributes and classes",
			prose("`Placeholder`, `Attr` and `Class` reach the control for what has no method of its own. A placeholder does not replace the label."),
			example(
				narrow(ui.Input(controlFilled("")).Label("Given name").Placeholder("Ana").
					Attr("autocomplete", "given-name").Class("doc-wide")),
				`
ui.Input(name).Label("Given name").Placeholder("Ana").
    Attr("autocomplete", "given-name").
    Class("doc-wide")`),
		),
		section("Methods of other kinds of control",
			prose("`Control` is one type for six constructors. `Rows` is for a `TextArea` and `Inline` for a `RadioGroup`: an `Input` ignores what they do."),
			example(
				narrow(ui.Input(controlFilled("One line")).Label("Still one line").Rows(4).Inline()),
				`
ui.Input(field).Label("Still one line").Rows(4).Inline()`),
		),
	)
}

// ---- TextArea ----

type textAreaState struct {
	rows                              string
	counter, clear, readOnly, loading bool
	f                                 formState
}

func textAreaSections() ui.Component {
	readOnly, loading := controlFlags()
	text := func() *ui.Field[string] { return controlFilled("Deliver at the back door.\nRing twice.") }
	k := newKnobs()
	rows := k.pick("Rows", "3", "2", "6")
	counter := k.flag("Counter", false)
	clearable := k.flag("Clearable", false)
	locked := k.flag("Read-only", false)
	busy := k.flag("Loading", false)
	common := fieldKnobs(k)
	notes := text()
	return sections(
		section("Height",
			prose("`Rows` is the visible height in lines. Longer text scrolls inside."),
			example(
				ui.Grid(
					ui.TextArea(text()).Label("Two rows").Rows(2),
					ui.TextArea(text()).Label("Five rows").Rows(5),
				).Columns(1).MD(ui.Columns(2)).Gap(16),
				`
ui.TextArea(notes).Label("Two rows").Rows(2)
ui.TextArea(notes).Label("Five rows").Rows(5)`),
		),
		controlStates("ui.TextArea(field)", "Read by the person who delivers.", func() *ui.Control { return ui.TextArea(controlFilled("")).Rows(2) }),
		section("Errors and validation",
			example(
				checked(func(f *ui.Field[string]) ui.Component { return ui.TextArea(f).Label("Reason").Required().Rows(3) }),
				`
reason := ui.NewField(form, "reason", "", ui.Required[string]("Fill this in"))
ui.TextArea(reason).Label("Reason").Required().Rows(3)
ui.Button("Check").OnClick(func() { form.Validate() })`),
		),
		section("Counter and clear button",
			example(
				narrow(ui.TextArea(text()).Label("Note on the invoice").Counter(140).Clearable().ClearLabel("Clear the note")),
				`
ui.TextArea(notes).Label("Note on the invoice").Counter(140).
    Clearable().ClearLabel("Clear the note")`),
		),
		section("Read-only and loading",
			example(
				narrow(
					ui.Switch(readOnly).Label("Lock the text"),
					ui.Switch(loading).Label("Fetching the text"),
					ui.TextArea(text()).Label("Terms").ReadOnly(readOnly).Loading(loading),
				),
				`
ui.TextArea(terms).Label("Terms").ReadOnly(locked).Loading(fetching)`),
		),
		section("Prefix and suffix",
			example(
				narrow(ui.TextArea(text()).Label("Message").Prefix(icons.File()).Suffix(ui.Text("SMS"))),
				`
ui.TextArea(message).Label("Message").Prefix(icons.File()).Suffix(ui.Text("SMS"))`),
		),
		section("Placeholder, attributes and classes",
			example(
				narrow(ui.TextArea(controlFilled("")).Label("Notes").Placeholder("Anything the driver should know").
					Attr("spellcheck", "false").Class("doc-wide")),
				`
ui.TextArea(notes).Label("Notes").Placeholder("Anything the driver should know").
    Attr("spellcheck", "false").
    Class("doc-wide")`),
		),
		section("Methods of other kinds of control",
			prose("`Control` is shared with other constructors. `Type`, `Mask` and `Inline` do not format or lay out a `TextArea`."),
			example(
				narrow(ui.TextArea(controlFilled("abc 123")).Label("Unchanged").Type("email").Mask(ui.NewMask("AAA")).Inline()),
				`
ui.TextArea(field).Label("Unchanged").Type("email").Mask(ui.NewMask("AAA")).Inline()`),
		),
		section("Playground",
			playground("textarea-demo", k,
				func() textAreaState {
					return textAreaState{rows.Get(), counter.Get(), clearable.Get(), locked.Get(), busy.Get(), common()}
				},
				func(s textAreaState) ui.Component {
					n, _ := strconv.Atoi(s.rows)
					c := ui.TextArea(notes).Label("Notes").Rows(n)
					if s.counter {
						c.Counter(140)
					}
					if s.clear {
						c.Clearable()
					}
					if s.readOnly {
						c.ReadOnly(reactive.NewSignal(true))
					}
					if s.loading {
						c.Loading(reactive.NewSignal(true))
					}
					return narrow(dress(c, s.f, "Read by the person who delivers."))
				},
				func(s textAreaState) string {
					return `ui.TextArea(notes).Label("Notes").Rows(` + s.rows + `)` +
						when(s.counter, ".Counter(140)") + when(s.clear, ".Clearable()") +
						when(s.readOnly, ".ReadOnly(locked)") + when(s.loading, ".Loading(fetching)") +
						s.f.source("Read by the person who delivers.")
				}),
		),
	)
}

// ---- Select ----

func selectDemoPlans() []ui.Option {
	return []ui.Option{{Value: "free", Label: "Free"}, {Value: "team", Label: "Team"}, {Value: "enterprise", Label: "Enterprise"}}
}

type selectState struct {
	empty bool
	f     formState
}

func selectSections() ui.Component {
	form := ui.NewForm()
	country := ui.NewField(form, "country", "br")
	city := ui.NewField(form, "city", "")
	cities := map[string][]ui.Option{
		"br": {{Value: "", Label: "Choose a city"}, {Value: "rec", Label: "Recife"}, {Value: "nat", Label: "Natal"}},
		"pt": {{Value: "", Label: "Choose a city"}, {Value: "lis", Label: "Lisbon"}, {Value: "opo", Label: "Porto"}},
	}
	k := newKnobs()
	empty := k.flag("Empty first option", true)
	common := fieldKnobs(k)
	plan := controlFilled("")
	return sections(
		section("An empty choice",
			prose("The select shows what the field holds. For a choice that must be made, give a first option with an empty value and require the field."),
			example(
				checked(func(f *ui.Field[string]) ui.Component {
					return ui.Select(f, append([]ui.Option{{Value: "", Label: "Choose a plan"}}, selectDemoPlans()...)...).Label("Plan").Required()
				}),
				`
plan := ui.NewField(form, "plan", "", ui.Required[string]("Fill this in"))

ui.Select(plan,
    ui.Option{Value: "", Label: "Choose a plan"},
    ui.Option{Value: "free", Label: "Free"},
    ui.Option{Value: "team", Label: "Team"},
).Label("Plan").Required()`),
		),
		section("Options that depend on another field",
			prose("The options are fixed when the control is made. When they change, build the control again."),
			example(
				narrow(
					ui.Select(country, ui.Option{Value: "br", Label: "Brazil"}, ui.Option{Value: "pt", Label: "Portugal"}).Label("Country"),
					core.Switch(country, func(code string) core.Component {
						return ui.Select(city, cities[code]...).Label("City")
					}),
					ui.Button("Clear the city").Variant(ui.Ghost).OnClick(func() { city.Set("") }),
				),
				`
ui.Select(country, countries...).Label("Country")

core.Switch(country, func(code string) core.Component {
    return ui.Select(city, citiesOf[code]...).Label("City")
})`),
		),
		controlStates("ui.Select(field, options...)", "It can be changed later.", func() *ui.Control {
			return ui.Select(controlFilled("team"), selectDemoPlans()...)
		}),
		section("Attributes and classes",
			example(
				narrow(ui.Select(controlFilled("team"), selectDemoPlans()...).Label("Plan").Attr("name", "plan").Class("doc-wide")),
				`
ui.Select(plan, options...).Label("Plan").Attr("name", "plan").Class("doc-wide")`),
		),
		section("Methods of other kinds of control",
			prose("`Control` is shared with text controls and others. A `Select` ignores these: it has no placeholder, mask, counter, prefix, read-only or loading state."),
			example(
				narrow(ui.Select(controlFilled("team"), selectDemoPlans()...).Label("Plan").
					Type("email").Rows(4).Inline().Placeholder("Choose").
					Clearable().ClearLabel("Clear").Counter(10).Mask(ui.NewMask("AAA")).
					Prefix(ui.Text("Plan")).Suffix(ui.Text("per month")).
					ReadOnly(reactive.NewSignal(true)).Loading(reactive.NewSignal(true))),
				`
ui.Select(plan, options...).Label("Plan").
    Type("email").Rows(4).Inline().Placeholder("Choose").
    Clearable().ClearLabel("Clear").Counter(10).Mask(ui.NewMask("AAA")).
    Prefix(ui.Text("Plan")).Suffix(ui.Text("per month")).
    ReadOnly(locked).Loading(fetching)`),
		),
		section("Playground",
			playground("select-demo", k,
				func() selectState { return selectState{empty.Get(), common()} },
				func(s selectState) ui.Component {
					options := selectDemoPlans()
					if s.empty {
						options = append([]ui.Option{{Value: "", Label: "Choose"}}, options...)
					}
					return narrow(dress(ui.Select(plan, options...).Label("Plan"), s.f, "It can be changed later."))
				},
				func(s selectState) string {
					return when(s.empty, "// The first option has the value \"\".\n") +
						`ui.Select(plan, options...).Label("Plan")` + s.f.source("It can be changed later.")
				}),
		),
	)
}

// ---- NumberInput ----

type numberDemoState struct {
	step                     string
	limits, suffix, readOnly bool
	f                        formState
}

func numberSections() ui.Component {
	num := func(v int) *ui.Field[int] { return ui.NewField(ui.NewForm(), "number", v) }
	form := ui.NewForm()
	age := ui.NewField(form, "age", 0, ui.Required[int]("Enter the age"),
		ui.Check(func(v int) bool { return v == 0 || v >= 18 }, "The holder must be 18 or older"))
	readOnly, loading := controlFlags()
	k := newKnobs()
	step := k.pick("Step", "1", "5", "10")
	limits := k.flag("Min 0 and Max 100", true)
	suffix := k.flag("Suffix", false)
	locked := k.flag("Read-only", false)
	common := fieldKnobs(k)
	quantity := num(10)
	return sections(
		section("Limits and step",
			prose("`Min` and `Max` are applied when the control is left. `Step` is what the arrow keys add; a typed number that is not a multiple of it is kept."),
			example(
				ui.Grid(
					ui.NumberInput(num(1)).Label("From 1 to 12").Min(1).Max(12),
					ui.NumberInput(num(50)).Label("In steps of 50").Step(50).Min(0),
					ui.NumberInput(num(-3)).Label("Without limits"),
				).Columns(1).MD(ui.Columns(3)).Gap(16),
				`
ui.NumberInput(month).Label("From 1 to 12").Min(1).Max(12)
ui.NumberInput(amount).Label("In steps of 50").Step(50).Min(0)
ui.NumberInput(balance).Label("Without limits")`),
		),
		section("Label, help and states",
			example(
				eachState(func(label string, s formState) ui.Component {
					return dress(ui.NumberInput(num(5)).Label(label), s, "Whole units.")
				}),
				statesSource("ui.NumberInput(field)")),
		),
		section("Errors and validation",
			prose("An empty control is the value 0, so `Required` refuses 0 too."),
			example(
				narrow(
					ui.NumberInput(age).Label("Age").Required(),
					ui.HBox(
						ui.Button("Check").OnClick(func() { form.Validate() }),
						ui.Button("Start over").Variant(ui.Ghost).OnClick(form.Reset),
					).Gap(8),
				),
				`
age := ui.NewField(form, "age", 0, ui.Required[int]("Enter the age"),
    ui.Check(func(v int) bool { return v == 0 || v >= 18 }, "The holder must be 18 or older"))

ui.NumberInput(age).Label("Age").Required()`),
		),
		section("Prefix and suffix",
			example(
				narrow(
					ui.NumberInput(num(5)).Label("Seats").Suffix(ui.Text("users")),
					ui.NumberInput(num(30)).Label("Discount").Prefix(icons.Wallet()).Suffix(ui.Text("%")),
				),
				`
ui.NumberInput(seats).Label("Seats").Suffix(ui.Text("users"))
ui.NumberInput(discount).Label("Discount").Prefix(icons.Wallet()).Suffix(ui.Text("%"))`),
		),
		section("Read-only and loading",
			example(
				narrow(
					ui.Switch(readOnly).Label("Lock the stock"),
					ui.Switch(loading).Label("Counting the stock"),
					ui.NumberInput(num(214)).Label("In stock").ReadOnly(readOnly).Loading(loading),
				),
				`
ui.NumberInput(stock).Label("In stock").ReadOnly(locked).Loading(counting)`),
		),
		section("Placeholder, attributes and classes",
			prose("The control writes the value of the field, 0 included, so a placeholder shows only after the user empties it."),
			example(
				narrow(ui.NumberInput(num(0)).Label("Floor").Placeholder("Ground floor is 0").
					Attr("data-field", "floor").Class("doc-wide")),
				`
ui.NumberInput(floor).Label("Floor").Placeholder("Ground floor is 0").
    Attr("data-field", "floor").
    Class("doc-wide")`),
		),
		section("Playground",
			playground("quantity-demo", k,
				func() numberDemoState {
					return numberDemoState{step.Get(), limits.Get(), suffix.Get(), locked.Get(), common()}
				},
				func(s numberDemoState) ui.Component {
					n, _ := strconv.Atoi(s.step)
					c := ui.NumberInput(quantity).Label("Quantity").Step(n)
					if s.limits {
						c.Min(0).Max(100)
					}
					if s.suffix {
						c.Suffix(ui.Text("boxes"))
					}
					if s.readOnly {
						c.ReadOnly(reactive.NewSignal(true))
					}
					return narrow(dress(c, s.f, "Whole units."))
				},
				func(s numberDemoState) string {
					return `ui.NumberInput(quantity).Label("Quantity").Step(` + s.step + `)` +
						when(s.limits, ".Min(0).Max(100)") + when(s.suffix, `.Suffix(ui.Text("boxes"))`) +
						when(s.readOnly, ".ReadOnly(locked)") + s.f.source("Whole units.")
				}),
		),
	)
}

// ---- CurrencyInput ----

type currencyState struct {
	format, symbol, decimals string
	readOnly                 bool
	f                        formState
}

func currencySections() ui.Component {
	money := func(v int64) *ui.Field[int64] { return ui.NewField(ui.NewForm(), "amount", v) }
	form := ui.NewForm()
	total := ui.NewField(form, "total", int64(0), ui.Required[int64]("Enter an amount"),
		ui.Check(func(v int64) bool { return v == 0 || v >= 1000 }, "The least is 10.00"))
	readOnly, loading := controlFlags()
	plain := ui.CurrencyInput(money(0)).Format(",", ".")
	return sections(
		section("Currencies and formats",
			prose("`Format` sets the separators, `Symbol` what is shown before the amount and `Decimals` how many digits the smallest unit has."),
			example(
				ui.Grid(
					ui.CurrencyInput(money(123456789)).Label("Real").Symbol("R$").Format(",", "."),
					ui.CurrencyInput(money(123456789)).Label("Euro").Symbol("€").Format(",", " "),
					ui.CurrencyInput(money(150000)).Label("Yen").Symbol("¥").Decimals(0),
					ui.CurrencyInput(money(1234567)).Label("Dinar").Symbol("BD").Decimals(3),
					ui.CurrencyInput(money(-4550)).Label("Adjustment").Symbol("$"),
					ui.CurrencyInput(money(9900)).Label("No symbol").Symbol(""),
				).Columns(1).MD(ui.Columns(2)).Gap(16),
				`
ui.CurrencyInput(a).Label("Real").Symbol("R$").Format(",", ".")
ui.CurrencyInput(b).Label("Euro").Symbol("€").Format(",", " ")
ui.CurrencyInput(c).Label("Yen").Symbol("¥").Decimals(0)
ui.CurrencyInput(d).Label("Dinar").Symbol("BD").Decimals(3)
ui.CurrencyInput(e).Label("Adjustment").Symbol("$") // may be negative
ui.CurrencyInput(f).Label("No symbol").Symbol("")`),
		),
		section("Writing and reading amounts",
			prose("The control has the functions it uses, for a table or a text that came from elsewhere."),
			example(
				narrow(
					ui.Text("FormatAmount: "+plain.FormatAmount(123450)),
					ui.Text("ParseAmount: "+strconv.FormatInt(plain.ParseAmount("R$ 1.234,5"), 10)),
				),
				`
c := ui.CurrencyInput(price).Format(",", ".")

c.FormatAmount(123450)        // 1.234,50
c.ParseAmount("R$ 1.234,5")   // 123450`),
		),
		section("Label, help and states",
			example(
				eachState(func(label string, s formState) ui.Component {
					return dress(ui.CurrencyInput(money(123450)).Label(label), s, "Without taxes.")
				}),
				statesSource("ui.CurrencyInput(field)")),
		),
		section("Errors and validation",
			prose("There is no `Min` or `Max`: a limit is a validator of the field."),
			example(
				narrow(
					ui.CurrencyInput(total).Label("Total").Required(),
					ui.HBox(
						ui.Button("Check").OnClick(func() { form.Validate() }),
						ui.Button("Start over").Variant(ui.Ghost).OnClick(form.Reset),
					).Gap(8),
				),
				`
total := ui.NewField(form, "total", int64(0), ui.Required[int64]("Enter an amount"),
    ui.Check(func(v int64) bool { return v == 0 || v >= 1000 }, "The least is 10.00"))

ui.CurrencyInput(total).Label("Total").Required()`),
		),
		section("Prefix and suffix",
			prose("`Prefix` takes the place of the symbol."),
			example(
				narrow(ui.CurrencyInput(money(4990)).Label("Fee").Prefix(icons.File()).Suffix(ui.Text("per month"))),
				`
ui.CurrencyInput(fee).Label("Fee").Prefix(icons.File()).Suffix(ui.Text("per month"))`),
		),
		section("Read-only and loading",
			example(
				narrow(
					ui.Switch(readOnly).Label("Lock the balance"),
					ui.Switch(loading).Label("Fetching the balance"),
					ui.CurrencyInput(money(8842010)).Label("Balance").ReadOnly(readOnly).Loading(loading),
				),
				`
ui.CurrencyInput(balance).Label("Balance").ReadOnly(locked).Loading(fetching)`),
		),
		section("Placeholder, attributes and classes",
			prose("The control writes the amount, zero included, so a placeholder shows only after the user empties it."),
			example(
				narrow(ui.CurrencyInput(money(0)).Label("Discount").Placeholder("No discount").
					Attr("data-field", "discount").Class("doc-wide")),
				`
ui.CurrencyInput(discount).Label("Discount").Placeholder("No discount").
    Attr("data-field", "discount").
    Class("doc-wide")`),
		),
	)
}

// currencyPlayground tries the format of an amount.
func currencyPlayground() ui.Component {
	k := newKnobs()
	format := k.pick("Amount format", "1,234.50", "1.234,50")
	symbol := k.text("Currency symbol", "$")
	decimals := k.pick("Decimals", "2", "0", "3")
	locked := k.flag("Read-only", false)
	common := fieldKnobs(k)
	return section("Playground",
		playground("number-demo", k,
			func() currencyState {
				return currencyState{format.Get(), symbol.Get(), decimals.Get(), locked.Get(), common()}
			},
			func(s currencyState) ui.Component {
				form := ui.NewForm()
				n, _ := strconv.Atoi(s.decimals)
				amount := ui.CurrencyInput(ui.NewField(form, "price", int64(123450))).Label("Price").Symbol(s.symbol).Decimals(n)
				if s.format == "1.234,50" {
					amount.Format(",", ".")
				}
				if s.readOnly {
					amount.ReadOnly(reactive.NewSignal(true))
				}
				return ui.Box(dress(amount, s.f, "Without taxes.")).MaxWidth(ui.Px(320))
			},
			func(s currencyState) string {
				return lines(
					`price := ui.NewField(form, "price", int64(123450)) // cents`,
					`ui.CurrencyInput(price).Label("Price").Symbol("`+s.symbol+`")`+
						when(s.decimals != "2", ".Decimals("+s.decimals+")")+
						when(s.format == "1.234,50", `.Format(",", ".")`)+
						when(s.readOnly, ".ReadOnly(locked)")+s.f.source("Without taxes."),
				)
			}),
	)
}

// ---- FormSection ----

type formSectionState struct {
	columns, level     string
	description, aside bool
}

func formSectionSections() ui.Component {
	input := func(label string) ui.Component { return ui.Input(controlFilled("")).Label(label) }
	k := newKnobs()
	columns := k.pick("Columns", "1", "2", "3")
	level := k.pick("Heading level", "2", "3", "4")
	description := k.flag("Description", true)
	aside := k.flag("Aside", false)
	form := ui.NewForm()
	street := ui.NewField(form, "street", "")
	city := ui.NewField(form, "city", "")
	return sections(
		section("Columns",
			prose("`Columns` applies from 640px of width; below it there is one column."),
			example(
				ui.FormSection("Address", input("Street"), input("City"), input("State"), input("Postal code")).Columns(2),
				`
ui.FormSection("Address", street, city, state, code).Columns(2)`),
		),
		section("Beside the controls",
			prose("`Aside` puts the heading and the description beside the controls from 768px of width."),
			example(
				ui.FormSection("Notifications", input("E-mail for invoices"), input("E-mail for alerts")).
					Description("Who is told when something happens.").Aside(),
				`
ui.FormSection("Notifications", invoices, alerts).
    Description("Who is told when something happens.").
    Aside()`),
		),
		section("Sections in a row",
			prose("Sections that follow one another are separated by a line. `Level` is the level of the heading, from 1 to 6; another number panics."),
			example(
				ui.VBox(
					ui.FormSection("Customer", input("Name")).Level(3),
					ui.FormSection("Billing", input("Payment terms")).Level(3).Class("doc-wide"),
				),
				`
ui.FormSection("Customer", name).Level(3)
ui.FormSection("Billing", terms).Level(3).Class("doc-wide")`),
		),
		section("Playground",
			playground("section-demo", k,
				func() formSectionState {
					return formSectionState{columns.Get(), level.Get(), description.Get(), aside.Get()}
				},
				func(s formSectionState) ui.Component {
					n, _ := strconv.Atoi(s.columns)
					l, _ := strconv.Atoi(s.level)
					sec := ui.FormSection("Delivery", ui.Input(street).Label("Street"), ui.Input(city).Label("City")).Columns(n).Level(l)
					if s.description {
						sec.Description("Where the order goes.")
					}
					if s.aside {
						sec.Aside()
					}
					return sec
				},
				func(s formSectionState) string {
					return `ui.FormSection("Delivery", streetInput, cityInput).Columns(` + s.columns + `).Level(` + s.level + `)` +
						when(s.description, `.Description("Where the order goes.")`) + when(s.aside, ".Aside()")
				}),
		),
	)
}

func formSectionKeys() ui.Component {
	return section("Keyboard and accessibility",
		list(
			"The section is a `<section>` named by its heading, so it is listed among the regions of the page.",
			"The caption is not repeated with each control. When it must be, use `Fieldset`.",
		),
	)
}

// ---- InputGroup ----

type inputGroupState struct {
	content                        string
	label, help, required, columns bool
}

func inputGroupSections() ui.Component {
	k := newKnobs()
	content := k.pick("Content", "Phone", "Search", "Value and unit")
	label := k.flag("Label", true)
	help := k.flag("Help text", false)
	required := k.flag("Required", false)
	columns := k.flag("Columns set", true)
	form := ui.NewForm()
	code := ui.NewField(form, "code", "+55")
	number := ui.NewField(form, "number", "")
	query := ui.NewField(form, "query", "")
	amount := ui.NewField(form, "amount", int64(1500))
	unit := ui.NewField(form, "unit", "kg")
	units := []ui.Option{{Value: "kg", Label: "kg"}, {Value: "t", Label: "t"}}
	bad := ui.NewForm()
	zip := ui.NewField(bad, "zip", "", ui.Required[string]("Enter the code"))
	return sections(
		section("Without column widths",
			prose("Without `Columns` the text controls share the row and buttons take what they need."),
			example(
				narrow(ui.InputGroup(
					ui.Input(controlFilled("")).Attr("aria-label", "Search text").Placeholder("Invoice number"),
					ui.Button("Search"),
				).Label("Find an invoice").Class("doc-wide")),
				`
ui.InputGroup(
    ui.Input(query).Attr("aria-label", "Search text").Placeholder("Invoice number"),
    ui.Button("Search"),
).Label("Find an invoice").Class("doc-wide")`),
		),
		section("Help, required and errors",
			prose("`Required` shows the mark beside the label. It does not mark the controls: say it on the one that is required, and give its field a validator. The message of each control is under it."),
			example(
				narrow(
					ui.InputGroup(
						ui.Input(zip).Attr("aria-label", "Postal code").Attr("aria-required", "true"),
						ui.Button("Look up").OnClick(func() { bad.Validate() }),
					).Label("Postal code").Help("Press the button with the field empty.").Required(),
				),
				`
zip := ui.NewField(form, "zip", "", ui.Required[string]("Enter the code"))

ui.InputGroup(
    ui.Input(zip).Attr("aria-label", "Postal code").Attr("aria-required", "true"),
    ui.Button("Look up").OnClick(func() { form.Validate() }),
).Label("Postal code").Help("Press the button with the field empty.").Required()`),
		),
		section("Playground",
			playground("join-demo", k,
				func() inputGroupState {
					return inputGroupState{content.Get(), label.Get(), help.Get(), required.Get(), columns.Get()}
				},
				func(s inputGroupState) ui.Component {
					var g *ui.InputGroupEl
					var tracks []string
					switch s.content {
					case "Search":
						g = ui.InputGroup(ui.Input(query).Attr("aria-label", "Search text"), ui.Button("Search"))
						tracks = []string{"1fr", "auto"}
					case "Value and unit":
						g = ui.InputGroup(ui.CurrencyInput(amount).Attr("aria-label", "Weight").Symbol(""),
							ui.Select(unit, units...).Attr("aria-label", "Unit"))
						tracks = []string{"1fr", "6em"}
					default:
						g = ui.InputGroup(ui.Select(code, ui.Option{Value: "+55", Label: "+55"}, ui.Option{Value: "+1", Label: "+1"}).Attr("aria-label", "Country code"),
							ui.Input(number).Attr("aria-label", "Number").Type("tel"), ui.Button("Call"))
						tracks = []string{"6em", "1fr", "auto"}
					}
					if s.label {
						g.Label(s.content)
					}
					if s.help {
						g.Help("Shown under the row.")
					}
					if s.required {
						g.Required()
					}
					if s.columns {
						g.Columns(tracks...)
					}
					return narrow(g)
				},
				func(s inputGroupState) string {
					inside, tracks := "countrySelect, numberInput, callButton", `"6em", "1fr", "auto"`
					switch s.content {
					case "Search":
						inside, tracks = "queryInput, searchButton", `"1fr", "auto"`
					case "Value and unit":
						inside, tracks = "weightInput, unitSelect", `"1fr", "6em"`
					}
					return "ui.InputGroup(" + inside + ")" + when(s.label, `.Label("`+s.content+`")`) +
						when(s.help, `.Help("Shown under the row.")`) + when(s.required, ".Required()") +
						when(s.columns, ".Columns("+tracks+")")
				}),
		),
	)
}

func inputGroupKeys() ui.Component {
	return section("Keyboard and accessibility",
		list(
			"The row has the role `group`, named by its label and described by its help.",
			"Each control inside takes an `aria-label` and no `Label`.",
			"Tab moves through the controls of the row one at a time.",
		),
	)
}
