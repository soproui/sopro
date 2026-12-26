//go:build js && wasm

package main

import (
	"slices"
	"strconv"
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/internal/num"
	"github.com/soproui/sopro/locale/ptbr"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
	"github.com/soproui/sopro/ui/icons"
)

// The playgrounds of the component pages. Each returns the first section
// of its page.

// ---- Overlays ----

type drawerState struct {
	side, width string
	footer      bool
}

type floatState struct{ side string }

func placement(name string) ui.Placement {
	switch name {
	case "Top":
		return ui.PlaceTop
	case "Start":
		return ui.PlaceStart
	case "End":
		return ui.PlaceEnd
	}
	return ui.PlaceBottom
}

func overlaysPlayground() ui.Component {
	open := reactive.NewSignal(false)
	k := newKnobs()
	side := k.pick("Edge", "End", "Start")
	width := k.pick("Width", "420", "320", "640")
	footer := k.flag("Footer", true)

	f := newKnobs()
	place := f.pick("Placement", "Bottom", "Top", "Start", "End")
	return section("Playground",
		prose("A drawer comes from either edge. Choose, then open it."),
		playground("drawer-demo", k,
			func() drawerState { return drawerState{side.Get(), width.Get(), footer.Get()} },
			func(s drawerState) ui.Component {
				px, _ := num.Atoi(s.width)
				d := ui.Drawer(open, "Edit customer",
					ui.Text("A form or the details of a record go here. The body scrolls; the title and the footer stay."),
				).Width(ui.Px(px))
				if s.side == "Start" {
					d.Start()
				}
				if s.footer {
					d.Footer(
						ui.Button("Cancel").OnClick(func() { open.Set(false) }),
						ui.Button("Save").Variant(ui.Primary).OnClick(func() { open.Set(false) }),
					)
				}
				return ui.Box(ui.Button("Open the drawer").Variant(ui.Primary).OnClick(func() { open.Set(true) }), d)
			},
			func(s drawerState) string {
				return lines(
					"open := reactive.NewSignal(false)",
					" ",
					`ui.Drawer(open, "Edit customer", body).`,
					when(s.side == "Start", "    Start().               // from the start edge"),
					"    Width(ui.Px("+s.width+"))"+when(s.footer, "."),
					when(s.footer, "    Footer(ui.Button(\"Cancel\").OnClick(cancel), ui.Button(\"Save\").Variant(ui.Primary).OnClick(save))"),
				)
			}),
		prose("A menu, a popover and a tooltip sit beside their control, move to the other side when there is no room, follow the page when it scrolls and are not cut by what is around them."),
		playground("float-demo", f,
			func() floatState { return floatState{place.Get()} },
			func(s floatState) ui.Component {
				return ui.HBox(
					ui.Popover(ui.Text("Filters"),
						ui.VBox(ui.Text("Show only").Bold(), ui.Button("Active customers").Size(ui.Small)).Gap(8),
					).Placement(placement(s.side)),
					ui.Tooltip("Removes the customer", ui.IconButton(icons.Trash()).Label("Delete")).Placement(placement(s.side)),
				).Gap(24).Align(ui.AlignCenter).Justify(ui.JustifyCenter).Padding(40)
			},
			func(s floatState) string {
				return lines(
					`ui.Popover(ui.Text("Filters"), filters).Placement(ui.Place`+s.side+")",
					" ",
					`ui.Tooltip("Removes the customer", deleteButton).Placement(ui.Place`+s.side+")",
				)
			}),
		props("Properties of the overlays",
			prop{"Drawer.Start()", "Comes from the start edge (the left, in a left-to-right language) instead of the end edge."},
			prop{"Drawer.Width(length)", "The width on a wide viewport. On a phone a drawer takes the whole width."},
			prop{"Dialog.Footer, Drawer.Footer", "A row of actions that stays visible while the body scrolls."},
			prop{"CloseLabel(text)", "The accessible name of the close button, for a language other than English."},
			prop{"Popover.Placement, Tooltip.Placement", "`ui.PlaceBottom`, `ui.PlaceTop`, `ui.PlaceStart` or `ui.PlaceEnd`: the preferred side."},
			prop{"Popover.Open(signal)", "Lets the application open and close the popover."},
			prop{"Dropdown.AlignEnd(), Up()", "Aligns the menu with the end of its button, or opens it upward. Where that does not fit, the menu goes to the other side."},
		),
	)
}

// ---- Display ----

type displayState struct {
	variant, message, value string
	indeterminate           bool
}

func variant(name string) ui.Variant {
	switch name {
	case "Success":
		return ui.Success
	case "Warning":
		return ui.Warning
	case "Danger":
		return ui.Danger
	}
	return ui.Info
}

func displayPlayground() ui.Component {
	k := newKnobs()
	kind := k.pick("Variant", "Info", "Success", "Warning", "Danger")
	message := k.text("Message", "The report is being prepared.")
	value := k.pick("Progress", "40", "0", "75", "100")
	indeterminate := k.flag("Indeterminate progress", false)
	return section("Playground",
		playground("display-demo", k,
			func() displayState {
				return displayState{kind.Get(), message.Get(), value.Get(), indeterminate.Get()}
			},
			func(s displayState) ui.Component {
				var progress reactive.Value[int]
				if !s.indeterminate {
					n, _ := num.Atoi(s.value)
					progress = reactive.NewSignal(n)
				}
				return ui.VBox(
					ui.Alert(variant(s.variant), ui.Text(s.message)),
					ui.HBox(ui.Badge(s.variant).Variant(variant(s.variant)), ui.Badge("neutral")).Gap(8),
					ui.ProgressBar(progress).Label("Preparing the report"),
				).Gap(16)
			},
			func(s displayState) string {
				return lines(
					"ui.Alert(ui."+s.variant+`, ui.Text("`+s.message+`"))`,
					" ",
					`ui.Badge("`+s.variant+`").Variant(ui.`+s.variant+")",
					" ",
					when(s.indeterminate, `ui.ProgressBar(nil).Label("Preparing the report") // no value: indeterminate`),
					when(!s.indeterminate, `ui.ProgressBar(done).Label("Preparing the report")  // done is a reactive.Value[int], now `+s.value),
				)
			}),
		props("Properties",
			prop{"Alert(variant, children...)", "`ui.Info`, `ui.Success`, `ui.Warning` or `ui.Danger`. Warnings and errors are announced at once (`role=\"alert\"`); the others politely."},
			prop{"Badge(text).Variant(v)", "A short status. Without a variant it is neutral."},
			prop{"ProgressBar(value)", "Follows a `reactive.Value[int]` from 0 to `Max` (100 by default). With `nil` it shows that work is going on without saying how much."},
			prop{"ProgressBar.Label(text)", "The accessible name: what is progressing."},
			prop{"Avatar(name).Size(s), Image(src)", "Initials on a color derived from the name, or a picture."},
			prop{"Skeleton().Width, Height, Circle", "A placeholder with the shape of content that is loading. `SkeletonText(n)` is n lines."},
		),
	)
}

// ---- Layout ----

type layoutState struct {
	kind, gap, align, justify, columns string
	wrap                               bool
}

func layoutPlayground() ui.Component {
	k := newKnobs()
	kind := k.pick("Container", "HBox", "VBox", "Grid")
	gap := k.pick("Gap", "12", "0", "4", "24")
	align := k.pick("Align", "Stretch", "Start", "Center", "End")
	justify := k.pick("Justify", "Start", "Center", "End", "Between")
	columns := k.pick("Grid columns", "3", "2", "4")
	wrap := k.flag("Wrap", false)
	aligns := map[string]ui.Align{"Stretch": ui.AlignStretch, "Start": ui.AlignStart, "Center": ui.AlignCenter, "End": ui.AlignEnd}
	justifies := map[string]ui.Justify{"Start": ui.JustifyStart, "Center": ui.JustifyCenter, "End": ui.JustifyEnd, "Between": ui.JustifyBetween}
	return section("Playground",
		playground("layout-demo", k,
			func() layoutState {
				return layoutState{kind.Get(), gap.Get(), align.Get(), justify.Get(), columns.Get(), wrap.Get()}
			},
			func(s layoutState) ui.Component {
				var items []ui.Component
				for i, h := range []int{40, 64, 48, 56, 40} {
					items = append(items, ui.Box(ui.Text("Item "+strconv.Itoa(i+1))).Class("doc-swatch").MinHeight(ui.Px(h)).Padding(8))
				}
				gapPx, _ := num.Atoi(s.gap)
				var box *ui.Layout
				switch s.kind {
				case "VBox":
					box = ui.VBox(items...)
				case "Grid":
					n, _ := num.Atoi(s.columns)
					return ui.Grid(items...).Columns(n).Gap(gapPx)
				default:
					box = ui.HBox(items...)
				}
				box.Gap(gapPx).Align(aligns[s.align]).Justify(justifies[s.justify]).MinHeight(ui.Px(140))
				if s.wrap {
					box.Wrap()
				}
				return box
			},
			func(s layoutState) string {
				if s.kind == "Grid" {
					return "ui.Grid(items...).Columns(" + s.columns + ").Gap(" + s.gap + ")\n\n" +
						"// fewer columns on a phone:\nui.Grid(items...).Columns(1).MD(ui.Columns(" + s.columns + ")).Gap(" + s.gap + ")"
				}
				return "ui." + s.kind + "(items...).Gap(" + s.gap + ")" +
					when(s.align != "Stretch", ".Align(ui.Align"+s.align+")") +
					when(s.justify != "Start", ".Justify(ui.Justify"+s.justify+")") +
					when(s.wrap, ".Wrap()")
			}),
		props("Properties of the containers",
			prop{"Gap(px), Padding(px)", "Space between children and around them."},
			prop{"Align(a)", "Across the direction of the container: `ui.AlignStart`, `AlignCenter`, `AlignEnd`, `AlignStretch`, `AlignBaseline`."},
			prop{"Justify(j)", "Along the direction: `ui.JustifyStart`, `JustifyCenter`, `JustifyEnd`, `JustifyBetween`, `JustifyAround`, `JustifyEvenly`."},
			prop{"Wrap()", "Children that do not fit go to the next line."},
			prop{"Grow(n), Shrink(n)", "How a child takes or gives up free space. `ui.Spacer()` is a child that grows."},
			prop{"Columns(n), Span(n)", "The columns of a `Grid`, and how many a child takes."},
			prop{"SM, MD, LG, XL", "The same properties from a breakpoint up, such as `.MD(ui.Columns(3))`."},
			prop{"Width, MinWidth, MaxWidth, Height…", "Sizes, as `ui.Px(n)`, `ui.Pct(n)`, `ui.VH(n)` or `ui.VW(n)`."},
		),
	)
}

// ---- Form controls ----

type inputState struct {
	control, label                 string
	help, required, disabled, fail bool
}

func inputsPlayground() ui.Component {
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
		props("Properties of every control",
			prop{"Label(text)", "The visible label, tied to the control."},
			prop{"Help(text)", "A hint under the control, announced with it."},
			prop{"Required()", "Marks the control as required for assistive technology and shows the mark. The rule itself is a validator of the field, such as `ui.Required`."},
			prop{"Disabled(v)", "Follows a `reactive.Value[bool]`. A disabled field is not validated."},
			prop{"Placeholder(text), Type(t), Rows(n)", "For `Input` and `TextArea`. `Type` is the HTML input type: `email`, `password`, `tel`…"},
			prop{"Attr, Class", "Extra attributes and classes on the control itself."},
		),
	)
}

// ---- Pickers ----

type pickerState struct {
	locale, format, symbol string
	limit                  bool
}

func pickersPlayground() ui.Component {
	k := newKnobs()
	locale := k.pick("Date format", "2026-03-21 (English)", "21/03/2026 (locale/ptbr)")
	limit := k.flag("Only March 2026", false)
	format := k.pick("Amount format", "1,234.50", "1.234,50")
	symbol := k.text("Currency symbol", "$")
	return section("Playground",
		playground("picker-demo", k,
			func() pickerState { return pickerState{locale.Get(), format.Get(), symbol.Get(), limit.Get()} },
			func(s pickerState) ui.Component {
				form := ui.NewForm()
				date := ui.DatePicker(ui.NewField(form, "due", "2026-03-21")).Label("Due date")
				if s.locale != "2026-03-21 (English)" {
					date.Locale(ptbr.Locale.Date)
				}
				if s.limit {
					date.Min("2026-03-01").Max("2026-03-31")
				}
				amount := ui.CurrencyInput(ui.NewField(form, "price", int64(123450))).Label("Price").Symbol(s.symbol)
				if s.format == "1.234,50" {
					amount.Format(",", ".")
				}
				return ui.HBox(ui.Box(date).Width(ui.Px(220)), ui.Box(amount).Width(ui.Px(220))).Gap(16).Wrap()
			},
			func(s pickerState) string {
				return lines(
					`due := ui.NewField(form, "due", "2026-03-21") // always ISO, whatever is shown`,
					`ui.DatePicker(due).Label("Due date")`+
						when(s.locale != "2026-03-21 (English)", ".Locale(ptbr.Locale.Date)")+
						when(s.limit, `.Min("2026-03-01").Max("2026-03-31")`),
					" ",
					`price := ui.NewField(form, "price", int64(123450)) // cents`,
					`ui.CurrencyInput(price).Label("Price").Symbol("`+s.symbol+`")`+
						when(s.format == "1.234,50", `.Format(",", ".")`),
				)
			}),
		props("Properties",
			prop{"DatePicker.Locale(l)", "The format and the names of months and days: the one of the application's locale, `ptbr.Locale.Date` or a `ui.DateLocale` of your own. The field always holds `YYYY-MM-DD`."},
			prop{"DatePicker.Min(iso), Max(iso)", "The range that can be picked or typed."},
			prop{"CurrencyInput.Format(decimal, group)", "The separators, when they differ from those of the application's locale. The field holds an `int64` of the smallest unit (cents)."},
			prop{"CurrencyInput.Decimals(n), Symbol(text)", "Digits after the separator (2 by default) and the symbol shown before the amount."},
			prop{"NumberInput.Min, Max, Step", "Limits and the step of the arrow keys and buttons."},
			prop{"Combobox.Search(fn)", "Options that come from the server as the user types. `fn` returns a function that cancels the request."},
			prop{"Combobox.Known(options)", "Labels for values that are not among the current options, such as one that arrived in a link."},
			prop{"EmptyText(text), RemoveLabel(fn)", "The text shown when nothing matches, and the name of the button that removes a chip of `MultiSelect`."},
		),
	)
}

// ---- Tabs and accordion ----

type tabsState struct {
	position, look, panels              string
	fill, extras, manual, many, scrolls bool
}

func tabsPlayground() ui.Component {
	selected := reactive.NewSignal("details")
	k := newKnobs()
	position := k.pick("Position", "Top", "Bottom", "Start", "End")
	look := k.pick("Look", "Line", "Pills", "Enclosed")
	panels := k.pick("Panels", "Only the selected", "Keep the visited", "All from the start")
	fill := k.flag("Fill the width", false)
	extras := k.flag("Icon, badge and a disabled tab", false)
	many := k.flag("Many tabs", false)
	scrolls := k.flag("Scroll buttons", false)
	manual := k.flag("Manual activation", false)
	// A panel with something to lose: the count goes back to zero when the
	// panel is built again.
	tab := func(id, label, text string) ui.Tab {
		return ui.Tab{ID: id, Label: label, Content: func() ui.Component {
			count := reactive.NewSignal(0)
			return ui.VBox(
				ui.Text(text),
				ui.HBox(
					ui.Button("Add one").Size(ui.Small).OnClick(func() { count.Set(count.Get() + 1) }),
					ui.TextFunc[int](count, func(n int) string { return label + ": " + strconv.Itoa(n) }).Muted(),
				).Gap(10).Align(ui.AlignCenter),
			).Gap(10)
		}}
	}
	return section("Playground",
		prose("Focus a tab and use the arrow keys. Press “Add one” in a panel, go to another tab and come back: with the panels kept the count is still there."),
		playground("tabs-demo", k,
			func() tabsState {
				return tabsState{position.Get(), look.Get(), panels.Get(), fill.Get(), extras.Get(), manual.Get(), many.Get(), scrolls.Get()}
			},
			func(s tabsState) ui.Component {
				tabs := []ui.Tab{
					tab("details", "Details", "Ana Lima, on the Pro plan since March."),
					tab("orders", "Orders", "Three orders, one of them open."),
					tab("notes", "Notes", "Prefers to be contacted by e-mail."),
				}
				if s.extras {
					tabs[0].Icon = icons.User()
					tabs[1].Badge = "3"
					tabs = append(tabs, ui.Tab{ID: "audit", Label: "Audit", Disabled: true})
				}
				if s.many {
					for _, name := range []string{"Invoices", "Payments", "Contracts", "Addresses", "Contacts", "Documents", "Tickets", "Preferences", "History"} {
						tabs = append(tabs, tab(strings.ToLower(name), name, name+" of the customer."))
					}
				}
				t := ui.Tabs(selected, tabs...).Label("Customer")
				switch s.position {
				case "Bottom":
					t.Position(ui.TabsBottom)
				case "Start":
					t.Position(ui.TabsStart)
				case "End":
					t.Position(ui.TabsEnd)
				}
				switch s.look {
				case "Pills":
					t.Variant(ui.TabsPills)
				case "Enclosed":
					t.Variant(ui.TabsEnclosed)
				}
				switch s.panels {
				case "Keep the visited":
					t.KeepAlive()
				case "All from the start":
					t.Eager()
				}
				if s.fill {
					t.Fill()
				}
				if s.scrolls {
					t.ScrollButtons()
				}
				if s.manual {
					t.Manual()
				}
				return t
			},
			func(s tabsState) string {
				calls := `.Label("Customer")`
				if s.position != "Top" {
					calls += ".Position(ui.Tabs" + s.position + ")"
				}
				if s.look != "Line" {
					calls += ".Variant(ui.Tabs" + s.look + ")"
				}
				switch s.panels {
				case "Keep the visited":
					calls += ".KeepAlive()"
				case "All from the start":
					calls += ".Eager()"
				}
				calls += when(s.fill, ".Fill()") + when(s.scrolls, ".ScrollButtons()") + when(s.manual, ".Manual()")
				return lines(
					`selected := reactive.NewSignal("details") // put it in the URL to make tabs linkable`,
					" ",
					"ui.Tabs(selected,",
					`    ui.Tab{ID: "details", Label: "Details", Content: details`+when(s.extras, ", Icon: icons.User()")+`},`,
					`    ui.Tab{ID: "orders", Label: "Orders", Content: orders`+when(s.extras, `, Badge: "3"`)+`},`,
					`    ui.Tab{ID: "notes", Label: "Notes", Content: notes},`,
					when(s.extras, `    ui.Tab{ID: "audit", Label: "Audit", Disabled: true},`),
					when(s.many, `    // ... and nine more`),
					`)`+calls,
				)
			}),
		props("Tabs",
			prop{"Position(p)", "`TabsTop`, `TabsBottom`, `TabsStart` or `TabsEnd`. On a side the tabs are a column; on a phone they are a row again."},
			prop{"Variant(v)", "`TabsLine`, `TabsPills` or `TabsEnclosed`. Enclosed is drawn for tabs at the top."},
			prop{"KeepAlive()", "Keeps the panel of a tab once it has been shown. Panels never opened are not built."},
			prop{"Eager()", "Builds every panel at once and keeps them: a form spread over tabs has all its controls from the start."},
			prop{"Fill()", "The tabs share the whole width in equal parts."},
			prop{"ScrollButtons()", "A button at each end of the row while tabs are hidden on that side. Without it the row still scrolls."},
			prop{"Manual()", "The arrows only move focus; Enter, Space or a click selects."},
			prop{"OnClose(fn)", "Called with the ID of a closable tab when its button or Delete is pressed."},
			prop{"Label(text)", "The accessible name of the row of tabs."},
		),
		props("Tab",
			prop{"ID, Label, Content", "The value of the selection, the text of the tab and what its panel shows."},
			prop{"Icon", "A component drawn before the label."},
			prop{"Badge", "A short text after the label, such as a count."},
			prop{"Disabled", "The tab stays in the row, out of reach of pointer and keyboard."},
			prop{"Closable", "Adds the button that closes the tab."},
		),
	)
}

// tabsWorkspace shows tabs that are opened and closed.
func tabsWorkspace() ui.Component {
	return core.Func(func(*core.Context) ui.Component {
		next := 3
		order := func(n int) ui.Tab {
			id := strconv.Itoa(n)
			return ui.Tab{ID: id, Label: "Order " + id, Closable: true, Content: func() ui.Component {
				note := ui.NewField(ui.NewForm(), "note", "")
				return ui.VBox(
					ui.Text("Order "+id+", waiting for payment."),
					ui.Input(note).Label("Note for order "+id),
				).Gap(10).MaxWidth(ui.Px(320))
			}}
		}
		home := ui.Tab{ID: "home", Label: "All orders", Icon: icons.Home(), Content: func() ui.Component {
			return ui.Text("The list of orders. It cannot be closed.")
		}}
		tabs := ui.NewTabList(home, order(1), order(2))
		selected := reactive.NewSignal("1")
		return ui.VBox(
			ui.HBox(ui.Button("Open an order").Variant(ui.Primary).Size(ui.Small).OnClick(func() {
				tab := order(next)
				next++
				tabs.Set(append(slices.Clone(tabs.Get()), tab))
				selected.Set(tab.ID)
			})),
			ui.TabsOf(selected, tabs).Label("Open orders").Variant(ui.TabsEnclosed).KeepAlive().ScrollButtons().
				OnClose(func(id string) { ui.CloseTab(tabs, selected, id) }),
		).Gap(12).Attr("data-testid", "tabs-open")
	})
}

type accordionState struct {
	single bool
	level  string
}

func accordionPlayground() ui.Component {
	k := newKnobs()
	single := k.flag("One section at a time", false)
	level := k.pick("Heading level", "3", "2", "4")
	item := func(title, text string, open bool) ui.AccordionItem {
		return ui.AccordionItem{Title: title, Open: open, Content: func() ui.Component { return ui.Text(text) }}
	}
	return section("Playground",
		playground("accordion-demo", k,
			func() accordionState { return accordionState{single.Get(), level.Get()} },
			func(s accordionState) ui.Component {
				n, _ := num.Atoi(s.level)
				a := ui.Accordion(
					item("Billing", "Invoices are issued on the first day of the month.", true),
					item("Shipping", "Orders leave the warehouse within two working days.", false),
					item("Returns", "A return can be requested up to thirty days after delivery.", false),
				).Level(n)
				if s.single {
					a.Single()
				}
				return a
			},
			func(s accordionState) string {
				return lines(
					"ui.Accordion(",
					`    ui.AccordionItem{Title: "Billing", Open: true, Content: billing},`,
					`    ui.AccordionItem{Title: "Shipping", Content: shipping},`,
					`    ui.AccordionItem{Title: "Returns", Content: returns},`,
					").Level("+s.level+")"+when(s.single, ".Single()"),
				)
			}),
		props("Properties of Accordion",
			prop{"Single()", "Opening a section closes the others."},
			prop{"Level(n)", "The heading level of the titles, so that they fit the outline of the page."},
			prop{"AccordionItem.Open", "The section starts open. Content is built when a section is first opened."},
		),
	)
}

// ---- Toast and confirm ----

type toastState struct {
	variant, message string
	danger           bool
}

func feedbackPlayground() ui.Component {
	asking := reactive.NewSignal(false)
	k := newKnobs()
	kind := k.pick("Toast", "Success", "Error", "Info")
	message := k.text("Message", "Changes saved")
	danger := k.flag("Dangerous confirmation", true)
	return section("Playground",
		playground("feedback-demo", k,
			func() toastState { return toastState{kind.Get(), message.Get(), danger.Get()} },
			func(s toastState) ui.Component {
				confirm := ui.ConfirmDialog(asking, "Delete the customer?", func() { toasts.Success("Deleted (not really)") },
					ui.Text("This cannot be undone.")).Labels("Delete", "Cancel")
				if s.danger {
					confirm.Danger()
				}
				return ui.HBox(
					ui.Button("Show the toast").Variant(ui.Primary).OnClick(func() {
						switch s.variant {
						case "Error":
							toasts.Error(s.message)
						case "Info":
							toasts.Info(s.message)
						default:
							toasts.Success(s.message)
						}
					}),
					ui.Button("Ask for confirmation").OnClick(func() { asking.Set(true) }),
					confirm,
				).Gap(8).Wrap()
			},
			func(s toastState) string {
				return lines(
					"toasts := ui.NewToaster() // one for the application; mount toasts.View() once",
					" ",
					"toasts."+s.variant+`("`+s.message+`")`,
					" ",
					`ui.ConfirmDialog(asking, "Delete the customer?", remove, ui.Text("This cannot be undone.")).`,
					`    Labels("Delete", "Cancel")`+when(s.danger, ".\n    Danger() // the confirming button is red, and focus starts on Cancel"),
				)
			}),
	)
}

// ---- Admin kit ----

type shellState struct {
	side, nav string
	collapsed bool
}

func adminPlayground() ui.Component {
	path := reactive.NewSignal("/customers")
	k := newKnobs()
	nav := k.pick("Navigation", "Sidebar", "App bar")
	side := k.pick("Sidebar side", "Start", "End")
	collapsed := k.flag("Collapsed to icons", false)
	items := func() *admin.NavMenuEl {
		return admin.NavMenu(
			admin.NavItem("Dashboard", "/").Icon(icons.Home()),
			admin.NavItem("Customers", "/customers").Icon(icons.Users()),
			admin.NavItem("Reports", "/reports").Icon(icons.Chart()),
		).Label("Example").Current(path).OnNavigate(path.Set)
	}
	return section("Playground",
		prose("A shell is a composition. These three properties only move the blocks around; the code shows where each one ends up."),
		playground("shell-demo", k,
			func() shellState { return shellState{side.Get(), nav.Get(), collapsed.Get()} },
			func(s shellState) ui.Component {
				// A real shell puts the page in admin.Content, the <main> of the
				// document. This page already has one, so the miniature uses a box.
				content := ui.Box(ui.TextFunc(path, func(p string) string { return "The page at " + p })).Padding(16).Grow(1)
				if s.nav == "App bar" {
					return ui.VBox(
						admin.AppBar(ui.Text("Acme").Bold(), items().Horizontal(), ui.Spacer(), ui.Avatar("Ana Lima").Size(ui.Small)),
						content,
					).Class("doc-shell")
				}
				bar := admin.Sidebar(ui.Box(ui.Text("Acme").Bold().Class("sopro-sidebar-hide")).Padding(8), items()).
					Collapsed(reactive.NewSignal(s.collapsed)).Width(ui.Px(190))
				main := ui.VBox(admin.AppBar(ui.Text("Customers").Muted(), ui.Spacer(), ui.Avatar("Ana Lima").Size(ui.Small)), content).Grow(1).MinWidth(ui.Px(0))
				if s.side == "End" {
					return ui.HBox(main, bar.Right()).Class("doc-shell")
				}
				return ui.HBox(bar, main).Class("doc-shell")
			},
			func(s shellState) string {
				if s.nav == "App bar" {
					return lines(
						"ui.VBox(",
						"    admin.AppBar(brand, admin.NavMenu(items...).Horizontal().Current(app.Path()).OnNavigate(app.Navigate), ui.Spacer(), userMenu),",
						"    admin.Content(app.Outlet()),",
						").MinHeight(ui.VH(100))",
					)
				}
				bar := "admin.Sidebar(brand, admin.NavMenu(items...).Current(app.Path()).OnNavigate(app.Navigate))." +
					"\n        Collapsed(collapsed)" + when(s.side == "End", ".Right()") + ","
				main := "    ui.VBox(admin.AppBar(title, ui.Spacer(), userMenu), admin.Content(app.Outlet())).Grow(1),"
				if s.side == "End" {
					return lines("collapsed := reactive.NewSignal("+strconv.FormatBool(s.collapsed)+")", " ", "ui.HBox(", main, "    "+bar, ").MinHeight(ui.VH(100))")
				}
				return lines("collapsed := reactive.NewSignal("+strconv.FormatBool(s.collapsed)+")", " ", "ui.HBox(", "    "+bar, main, ").MinHeight(ui.VH(100))")
			}),
	)
}

// ---- Input: label position and what goes around the text ----

type fieldState struct {
	label, prefix, suffix                  string
	clear, counter, readOnly, loading, all bool
}

func fieldPlayground() ui.Component {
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
		props("Label position and adornments",
			prop{"LabelPosition(p)", "`ui.LabelAbove` (the default), `LabelBeside`, `LabelFloating` or `LabelInset`. Every control with a label has it; `Checkbox`, `Switch` and `RadioGroup` keep their own layout. The label stays a `<label>` tied to the control in every position."},
			prop{"ui.WithFields(defaults, child)", "The position for every control inside `child`. With `LabelBeside`, the custom property `--sopro-label-width` sets the width of the label column."},
			prop{"Prefix(children...), Suffix(children...)", "Text or an icon joined to the control, before or after the text. `Input`, `TextArea`, `NumberInput` and `CurrencyInput`."},
			prop{"Clearable(), ClearLabel(text)", "A button that empties an `Input` or `TextArea`. It is shown only while there is something to clear and the control can be edited."},
			prop{"Counter(max)", "Limits the length and shows `12/200` under the control; the count is announced with the control."},
			prop{"ReadOnly(v)", "The value can be focused, read and copied, but not changed. A read-only field is still validated; a disabled one is not."},
			prop{"Loading(v)", "A spinner inside the control and `aria-busy`, for a value being checked or fetched."},
		),
		prose("A floating label needs the control to be empty to sit inside it, so a control with a prefix, a `Select` and a control that already has a value show it on the edge. In `LabelFloating` the placeholder appears only while the control has focus."),
	)
}

func maskPlayground() ui.Component {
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
		props("Masks",
			prop{"ui.NewMask(patterns...)", "`0` is a digit, `A` a letter, `*` either; `\\` makes the next character a literal and everything else is a literal already. With several patterns the first one that the text fits is used, so a phone number grows from eight to nine digits by itself."},
			prop{"Mask.Upper()", "Letters are converted to upper case as they are typed."},
			prop{"Input(f).Mask(m)", "Formats while the user types, pastes or deletes, and keeps the cursor where the user left it. The field holds the text without the literals. A mask made only of digits asks a phone for the numeric keyboard."},
			prop{"ui.MaskComplete(m, message)", "A validator: empty passes, a partly filled mask does not."},
			prop{"Mask.Format(raw), Strip(text), Complete(raw)", "The same rules outside a control: to show a stored value in a table, or to clean one that came from elsewhere."},
			prop{"locale/ptbr", "`CPF()`, `CNPJ()` (letters and digits, the format in force since July 2026), `CPFOrCNPJ()`, `CEP()` and `Phone()`; `ValidCPF`, `ValidCNPJ` and the validators `CheckCPF`, `CheckCNPJ` and `CheckCPFOrCNPJ` verify the check digits."},
		),
		prose("The mask decides what can be typed, not whether the value exists: a CPF with correct check digits may still belong to nobody. Letters are the 26 of ASCII."),
	)
}
