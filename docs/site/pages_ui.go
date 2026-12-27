//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/locale/ptbr"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
	"github.com/soproui/sopro/ui/icons"
)

type buttonState struct {
	label, variant, size string
	icon, disabled       bool
}

func buttonPage() ui.Component {
	k := newKnobs()
	label := k.text("Label", "Save changes")
	variant := k.pick("Variant", "Default", "Primary", "Danger", "Ghost")
	size := k.pick("Size", "Medium", "Small", "Large")
	icon := k.flag("Icon", false)
	disabled := k.flag("Disabled", false)
	busy := reactive.NewSignal(false)
	return component("Button",
		"A native button with variants, sizes, an optional icon and a disabled state that follows a signal. Use it for what the user presses to make something happen; a link is for going somewhere.",
		section("Basic usage",
			example(
				ui.Button("Save changes").Variant(ui.Primary).OnClick(func() { toasts.Success("Saved") }),
				`
import "github.com/soproui/sopro/ui"

ui.Button("Save changes").
    Variant(ui.Primary).
    OnClick(func() { toasts.Success("Saved") }) // toasts is a ui.NewToaster()`),
		),
		section("Playground",
			playground("button-demo", k,
				func() buttonState {
					return buttonState{label.Get(), variant.Get(), size.Get(), icon.Get(), disabled.Get()}
				},
				func(s buttonState) ui.Component {
					b := ui.Button(s.label).OnClick(func() { toasts.Info("Clicked") })
					switch s.variant {
					case "Primary":
						b.Variant(ui.Primary)
					case "Danger":
						b.Variant(ui.Danger)
					case "Ghost":
						b.Variant(ui.Ghost)
					}
					switch s.size {
					case "Small":
						b.Size(ui.Small)
					case "Large":
						b.Size(ui.Large)
					}
					if s.icon {
						b.Icon(icons.Plus())
					}
					if s.disabled {
						b.Disabled(reactive.NewSignal(true))
					}
					return b
				},
				func(s buttonState) string {
					return `ui.Button("` + s.label + `")` +
						when(s.variant != "Default", ".Variant(ui."+s.variant+")") +
						when(s.size != "Medium", ".Size(ui."+s.size+")") +
						when(s.icon, ".Icon(icons.Plus())") +
						when(s.disabled, ".Disabled(saving)") +
						".\n    OnClick(save)"
				}),
		),
		section("Icon buttons and state",
			example(
				ui.HBox(
					ui.Button("New customer").Variant(ui.Primary).Icon(icons.Plus()),
					ui.IconButton(icons.Trash()).Label("Delete"),
					ui.Button("Save").Disabled(busy),
					ui.Button("Toggle disabled").Variant(ui.Ghost).OnClick(func() { busy.Set(!busy.Get()) }),
				).Gap(8).Wrap().Align(ui.AlignCenter),
				`
ui.Button("New customer").Variant(ui.Primary).Icon(icons.Plus())
ui.IconButton(icons.Trash()).Label("Delete") // Label is the accessible name
ui.Button("Save").Disabled(busy)             // busy is a reactive.Value[bool]`),
			prose("An icon button has no text, so `Label` is required: it becomes the accessible name and the tooltip."),
		),
		section("Properties and methods",
			api("Button IconButton ButtonEl",
				prop{"Variant(v)", "`ui.Primary` for the main action of a page, `ui.Danger` for what destroys something, `ui.Ghost` for actions that should not draw attention."},
				prop{"Size(s)", "`ui.Small` or `ui.Large`. The default follows the density of the theme."},
				prop{"Icon(icon)", "An icon before the label, from `ui/icons` or any component."},
				prop{"Disabled(v)", "Follows a `reactive.Value[bool]`, so a button can be disabled while a request is in flight."},
				prop{"Label(text)", "The accessible name. Required for `ui.IconButton`, which has no text."},
				prop{"Class, Attr", "Extra classes and attributes on the `<button>`."},
			),
		),
		section("Events",
			events("ButtonEl",
				prop{"OnClick(fn)", "Called on click, and on Enter and Space, as a native button is."},
			),
		),
	)
}

func displayPage() ui.Component {
	progress := reactive.NewSignal(40)
	return page("Display",
		"Small pieces for showing status and identity: card, badge, avatar, alert, spinner, progress, skeleton, divider and empty state.",
		displayPlayground(),
		section("Card, badge and avatar",
			example(
				ui.Card(
					ui.Avatar("Ana Lima"),
					ui.VBox(ui.Text("Ana Lima").Bold(), ui.Text("ana@example.com").Muted()),
					ui.Spacer(),
					ui.Badge("active").Variant(ui.Success),
					ui.Badge("pro"),
				).Class("sopro-h").Gap(12).Align(ui.AlignCenter),
				`
ui.Card(
    ui.Avatar("Ana Lima"),
    ui.VBox(ui.Text("Ana Lima").Bold(), ui.Text("ana@example.com").Muted()),
    ui.Spacer(),
    ui.Badge("active").Variant(ui.Success),
).Class("sopro-h").Gap(12).Align(ui.AlignCenter)`),
		),
		section("Alert and spinner",
			example(
				ui.VBox(
					ui.Alert(ui.Info, ui.Text("The report is being prepared.")),
					ui.Alert(ui.Danger, ui.Text("The report could not be generated.")),
					ui.HBox(ui.Spinner("Loading"), ui.Text("Loading…").Muted()).Gap(10).Align(ui.AlignCenter),
				).Gap(10),
				`
ui.Alert(ui.Info, ui.Text("The report is being prepared."))
ui.Alert(ui.Danger, ui.Text("The report could not be generated."))
ui.Spinner("Loading")`),
			prose("Danger and warning alerts use `role=\"alert\"` and interrupt a screen reader; the others use `role=\"status\"`. A spinner takes its accessible name as its argument."),
		),
		section("Empty state",
			example(
				ui.EmptyState("No invoices yet", "Invoices appear here after the first sale.", ui.Button("Create invoice").Variant(ui.Primary)),
				`
ui.EmptyState("No invoices yet", "Invoices appear here after the first sale.",
    ui.Button("Create invoice").Variant(ui.Primary))`),
		),
		section("Progress",
			example(
				ui.VBox(
					ui.ProgressBar(progress).Label("Importing customers"),
					ui.ProgressBar(nil).Label("Working"),
					ui.HBox(
						ui.Button("Advance").Size(ui.Small).OnClick(func() { progress.Set((progress.Get() + 20) % 120) }),
					),
				).Gap(12),
				`
done := reactive.NewSignal(40)

ui.ProgressBar(done).Label("Importing customers") // 0 to 100, or Max(n)
ui.ProgressBar(nil).Label("Working")              // length not known`),
			prose("Always give it a `Label`: it is what a screen reader announces with the value."),
		),
		section("Skeleton",
			example(
				ui.HBox(
					ui.Skeleton().Width(ui.Px(44)).Height(ui.Px(44)).Circle(),
					ui.Box(ui.SkeletonText(3)).Grow(1),
				).Gap(12).Align(ui.AlignCenter),
				`
ui.HBox(
    ui.Skeleton().Width(ui.Px(44)).Height(ui.Px(44)).Circle(),
    ui.Box(ui.SkeletonText(3)).Grow(1),
)`),
			prose("A placeholder with the shape of what is loading. It is hidden from screen readers; announce the loading once, with `aria-busy` on the region or a labelled `Spinner`."),
		),
	)
}

func overlaysPage() ui.Component {
	open := reactive.NewSignal(false)
	drawer := reactive.NewSignal(false)
	last := reactive.NewSignal("nothing yet")
	return page("Overlays",
		"Dialog, drawer, menu, popover and tooltip, built on what the browser provides, so focus and the keyboard behave as users expect.",
		overlaysPlayground(),
		section("Dialog",
			example(
				ui.Box(
					ui.Button("Open dialog").Variant(ui.Primary).Attr("data-testid", "open-dialog").OnClick(func() { open.Set(true) }),
					ui.Dialog(open, "Share report",
						ui.Text("Anyone with the link will be able to read this report."),
					).Footer(
						ui.Button("Cancel").OnClick(func() { open.Set(false) }),
						ui.Button("Copy link").Variant(ui.Primary).OnClick(func() { open.Set(false) }),
					),
				),
				`
open := reactive.NewSignal(false)

ui.Button("Open dialog").OnClick(func() { open.Set(true) })
ui.Dialog(open, "Share report",
    ui.Text("Anyone with the link will be able to read this report."),
).Footer(
    ui.Button("Cancel").OnClick(func() { open.Set(false) }),
    ui.Button("Copy link").Variant(ui.Primary).OnClick(func() { open.Set(false) }),
)`),
			prose("It is a native modal `dialog`: focus moves into it, the page behind is inert, Escape or the backdrop closes it and focus returns to the button. The body is mounted only while it is open."),
		),
		section("Dropdown menu",
			example(
				ui.HBox(
					ui.Dropdown(ui.Text("Actions"),
						ui.MenuItem("Duplicate").OnClick(func() { last.Set("Duplicate") }),
						ui.MenuItem("Archive").OnClick(func() { last.Set("Archive") }),
						ui.MenuItem("Delete").Variant(ui.Danger).OnClick(func() { last.Set("Delete") }),
					),
					ui.TextFunc(last, func(s string) string { return "Last action: " + s }).Muted(),
				).Gap(12).Align(ui.AlignCenter),
				`
ui.Dropdown(ui.Text("Actions"),
    ui.MenuItem("Duplicate").OnClick(duplicate),
    ui.MenuItem("Archive").OnClick(archive),
    ui.MenuItem("Delete").Variant(ui.Danger).OnClick(remove),
)`),
			prose("Enter or Space opens the menu and focuses the first item; the arrow keys, Home, End or a letter move; Escape closes and returns focus; Tab closes and moves on."),
		),
		section("Drawer",
			example(
				ui.Box(
					ui.Button("Edit customer").Attr("data-testid", "open-drawer").OnClick(func() { drawer.Set(true) }),
					ui.Drawer(drawer, "Edit customer",
						ui.Text("A form or the details of a record go here. The body scrolls; the title and the footer stay."),
					).Footer(
						ui.Button("Cancel").OnClick(func() { drawer.Set(false) }),
						ui.Button("Save").Variant(ui.Primary).OnClick(func() { drawer.Set(false) }),
					),
				),
				`
ui.Drawer(open, "Edit customer", form.View(save, fields...)).
    Width(ui.Px(480)).
    Footer(ui.Button("Cancel").OnClick(cancel), ui.SubmitButton(form, "Save"))

ui.Drawer(open, "Filters", filters).Start() // from the start edge`),
			prose("A drawer is a `Dialog` attached to the edge of the viewport: the same focus handling, the same ways of closing. It comes from the end edge, or from the start edge with `Start()`; the top and the bottom edge, the bottom sheet and the floating window are on the page Sheets and windows."),
		),
		section("Popover",
			example(
				ui.Popover(ui.Text("Filters"),
					ui.VBox(
						ui.Text("Show only").Bold(),
						ui.Button("Active customers").Size(ui.Small),
						ui.Button("With open orders").Size(ui.Small),
					).Gap(8),
				),
				`
ui.Popover(ui.Text("Filters"), filterForm).Placement(ui.PlaceBottom)

ui.Popover(icons.Search(), searchBox).Label("Search") // a trigger without text`),
			prose("For content richer than a menu. The panel floats above everything, including dialogs, flips to the other side when there is no room and stays inside the viewport. Escape, the button or a click outside closes it; `Open(signal)` lets the application close it too."),
		),
		section("Tooltip",
			example(
				ui.HBox(
					ui.Tooltip("Copies the address to the clipboard", ui.Button("Copy link")),
					ui.Tooltip("Shown below", ui.Button("Below")).Placement(ui.PlaceBottom),
				).Gap(12),
				`
ui.Tooltip("Copies the address to the clipboard", ui.Button("Copy link"))`),
			prose("Shown on hover and on keyboard focus, hidden by Escape. Touch users never see a tooltip: it may explain, but nothing needed to use the page can live only there."),
		),
	)
}

func tabsPage() ui.Component {
	selected := reactive.NewSignal("details")
	return page("Tabs",
		"A row of tabs and the panel of the selected one, on any side of it, in three looks. Panels can be built when shown, kept once visited or all built at once, and tabs can be opened and closed.",
		tabsPlayground(),
		section("Example",
			example(
				ui.Tabs(selected,
					ui.Tab{ID: "details", Label: "Details", Content: func() ui.Component {
						return ui.Text("Ana Lima, on the Pro plan since March.")
					}},
					ui.Tab{ID: "orders", Label: "Orders", Content: func() ui.Component {
						return ui.Text("Three orders, one of them open.")
					}},
					ui.Tab{ID: "notes", Label: "Notes", Content: func() ui.Component {
						return ui.Text("Prefers to be contacted by e-mail.").Muted()
					}},
				).Label("Customer"),
				`
selected := reactive.NewSignal("details")

ui.Tabs(selected,
    ui.Tab{ID: "details", Label: "Details", Content: details},
    ui.Tab{ID: "orders", Label: "Orders", Content: orders},
    ui.Tab{ID: "notes", Label: "Notes", Content: notes},
).Label("Customer")`),
			prose("The selected tab lives in a signal of the application, so it can come from the URL, from a preference or from nowhere. `Content` runs when its tab is shown, and what it returns is unmounted when another tab is chosen: a tab that loads data loads it when opened, and cancels the request when left."),
		),
		section("Tabs that open and close",
			example(tabsWorkspace(), `
tabs := ui.NewTabList(home, order(1), order(2))
selected := reactive.NewSignal("1")

open := func(n int) {
    tabs.Set(append(slices.Clone(tabs.Get()), order(n)))
    selected.Set(strconv.Itoa(n))
}

ui.TabsOf(selected, tabs).Label("Open orders").
    Variant(ui.TabsEnclosed).KeepAlive().ScrollButtons().
    OnClose(func(id string) { ui.CloseTab(tabs, selected, id) })

// order returns ui.Tab{ID: ..., Label: ..., Closable: true, Content: ...}`),
			prose("`TabsOf` follows a list. A tab that stays in the list keeps its place, its focus and, with `KeepAlive`, its panel: what was typed in one order is there after others are opened and closed. `OnClose` only reports the request, so the application can ask about unsaved work before it calls `CloseTab`, which removes the tab and selects its neighbour."),
		),
		section("Keyboard and accessibility",
			list(
				"The selected tab is the only one in the Tab order; from it, Tab goes to the panel.",
				"The left and right arrows move between tabs and select as they go; Home and End go to the first and the last. Tabs on a side also take the up and down arrows. Disabled tabs are skipped.",
				"Delete closes a closable tab, and focus goes to the tab selected next. The close button is for the pointer and is not in the Tab order.",
				"The scroll buttons are for the pointer too: the arrows reach every tab, and a tab that receives focus is brought into view.",
				"The markup follows the tabs pattern: `tablist`, `tab` with `aria-selected` and `aria-controls`, and a `tabpanel` labelled by its tab.",
			),
		),
	)
}

func accordionPage() ui.Component {
	return page("Accordion",
		"Sections that open and close under their headings, for content the user reads a part at a time.",
		accordionPlayground(),
		section("Example",
			example(
				ui.Accordion(
					ui.AccordionItem{Title: "Billing", Open: true, Content: func() ui.Component {
						return ui.Text("Invoices are issued on the first day of the month.")
					}},
					ui.AccordionItem{Title: "Shipping", Content: func() ui.Component {
						return ui.Text("Orders leave the warehouse within two working days.")
					}},
					ui.AccordionItem{Title: "Returns", Content: func() ui.Component {
						return ui.Text("A return can be requested up to thirty days after delivery.")
					}},
				).Single(),
				`
ui.Accordion(
    ui.AccordionItem{Title: "Billing", Open: true, Content: billing},
    ui.AccordionItem{Title: "Shipping", Content: shipping},
    ui.AccordionItem{Title: "Returns", Content: returns},
).Single()`),
			prose("Each title is a button inside a heading, so screen reader users find the sections by heading and toggle them with Enter or Space. `Level` sets the heading level; `Single` keeps one section open at a time. The content of a section is mounted only while it is open."),
		),
	)
}

func inputsPage() ui.Component {
	form := ui.NewForm()
	name := ui.NewField(form, "name", "", ui.Required[string]("Enter a name"), ui.MinLen(3, "Use at least 3 characters"))
	plan := ui.NewField(form, "plan", "pro")
	channel := ui.NewField(form, "channel", "email")
	notes := ui.NewField(form, "notes", "")
	active := ui.NewField(form, "active", true)
	news := ui.NewField(form, "news", false)
	return page("Form controls",
		"Input, text area, select, radio group, checkbox and switch. Each one is bound to a typed field and carries its label, help and error.",
		inputsPlayground(),
		fieldPlayground(),
		maskPlayground(),
		section("All of them",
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
	)
}

type product struct {
	ID    int
	Name  string
	Stock int
}

func tablePage() ui.Component {
	all := []product{{1, "Anchor bolt", 320}, {2, "Bracket", 14}, {3, "Cable tie", 0}, {4, "Drill bit", 58}, {5, "End cap", 7}}
	sort := reactive.NewSignal(ui.SortBy{})
	pageNo := reactive.NewSignal(1)
	const size = 3
	rows := reactive.NewComputedFunc(nil, func() []product {
		list := append([]product(nil), all...)
		if s := sort.Get(); s.Field == "stock" {
			for i := 1; i < len(list); i++ {
				for j := i; j > 0 && (list[j].Stock < list[j-1].Stock) != s.Desc; j-- {
					list[j], list[j-1] = list[j-1], list[j]
				}
			}
		}
		start := min((pageNo.Get()-1)*size, len(list))
		return list[start:min(start+size, len(list))]
	}, nil, sort, pageNo)
	pages := reactive.NewSignal((len(all) + size - 1) / size)
	return page("Table",
		"A data table with keyed rows, sortable headers, a busy state and an empty state. Paging is a separate component.",
		section("Example",
			example(
				ui.VBox(
					ui.Table(rows, func(p product) int { return p.ID },
						ui.Column[product]{Title: "Product", Cell: func(p product) ui.Component { return ui.Text(p.Name) }},
						ui.Column[product]{Title: "Stock", Sort: "stock", End: true, Cell: func(p product) ui.Component {
							if p.Stock == 0 {
								return ui.Badge("out").Variant(ui.Danger)
							}
							return ui.Text(strconv.Itoa(p.Stock))
						}},
					).Caption("Products").Sort(sort),
					ui.HBox(ui.Spacer(), ui.Pagination(pageNo, pages)),
				).Gap(12),
				`
ui.Table(rows, func(p Product) int { return p.ID },
    ui.Column[Product]{Title: "Product", Cell: func(p Product) ui.Component {
        return ui.Text(p.Name)
    }},
    ui.Column[Product]{Title: "Stock", Sort: "stock", End: true, Cell: stockCell},
).Caption("Products").Sort(sort).Busy(loading).Empty(ui.EmptyState("No products", ""))

ui.Pagination(page, pages)

// What a long list asks for: the pages as numbers, the first and the last, the size of a page and what it shows.
ui.Pager(page, pages).Sizes(size, 10, 20, 50).Items(count, size)`),
			list(
				"`ui.Pager` shows the pages as numbers to go to, the first, the last and the ones around the page shown, between the buttons of the first, the previous, the next and the last page.",
				"`Sizes(size, options...)` adds the choice of how many items a page holds, bound to a signal. Choosing one goes back to the first page.",
				"`Items(count, size)` says which items the page shows and how many there are: “1 - 15 of 77 items”.",
				"Inside a grid, give it to `Footer`, and it closes the frame of the grid. `Pagination` is lighter: prefer it for a short list.",
			),
			list(
				"`rows` is a reactive slice holding the page to show. The table does not page, sort or filter: whoever provides the rows does, normally the server.",
				"The key function lets rows that stay keep their DOM nodes.",
				"`Sort` connects the headers to a `ui.SortBy` signal; `aria-sort` follows it.",
				"`Busy` dims the rows and sets `aria-busy`; `Empty` is shown only when a load ends with nothing.",
			),
		),
	)
}

func choicesPage() ui.Component {
	form := ui.NewForm()
	cityOptions := []ui.Option{
		{Value: "lis", Label: "Lisbon"}, {Value: "opo", Label: "Porto"}, {Value: "rec", Label: "Recife"},
		{Value: "lua", Label: "Luanda"}, {Value: "map", Label: "Maputo"}, {Value: "pra", Label: "Praia"},
	}
	city := ui.NewField(form, "city", "opo")
	routes := ui.NewListField(form, "routes", []string{"lis"})
	return page("Combobox and multi-select",
		"One choice among many, or several, typed or picked from a list. They are form controls like the others: a field, a label, validation.",
		section("Combobox",
			example(
				ui.VBox(
					ui.Combobox(city, cityOptions...).Label("City").Help("Type to filter."),
					ui.TextFunc(city, func(v string) string { return "Field value: " + v }).Muted().Attr("data-testid", "city-value"),
				).Gap(8).MaxWidth(ui.Px(360)),
				`
city := ui.NewField(form, "city", "opo")

ui.Combobox(city,
    ui.Option{Value: "lis", Label: "Lisbon"},
    ui.Option{Value: "opo", Label: "Porto"},
).Label("City")

// Autocomplete: the options come from the server.
ui.Combobox(customer).Label("Customer").Search(func(q string, done func([]ui.Option)) func() {
    return api.Get("/customers/options?q="+router.Escape(q), optionsCodec, func(found []ui.Option, err error) {
        done(found)
    })
})`),
			prose("The field holds the `Value` of the option; the control shows its `Label`. The arrows open the list and move in it, Enter picks, Escape closes. `Search` waits for a pause in the typing and cancels the request a newer one replaces. Filtering ignores the case of unaccented letters only."),
		),
		section("Multi-select",
			example(
				ui.Box(ui.MultiSelect(routes, cityOptions...).Label("Delivery routes")).MaxWidth(ui.Px(360)),
				`
routes := ui.NewListField(form, "routes", []string{"lis"}, ui.NotEmpty[string]("Pick at least one"))

ui.MultiSelect(routes, options...).Label("Delivery routes")`),
			prose("The field is a list, created with `NewListField`. Each choice is a chip with a button to remove it; Backspace in the empty control removes the last one."),
		),
		props("Properties",
			prop{"Combobox.Search(fn)", "Options that come from the server as the user types. `fn` returns a function that cancels the request."},
			prop{"Combobox.Known(options)", "Labels for values that are not among the current options, such as one that arrived in a link."},
			prop{"EmptyText(text), RemoveLabel(fn)", "The text shown when nothing matches, and the name of the button that removes a chip of `MultiSelect`."},
		),
	)
}

func numbersPage() ui.Component {
	form := ui.NewForm()
	quantity := ui.NewField(form, "quantity", 3)
	price := ui.NewField(form, "price", int64(123450))
	return page("Numbers and currency",
		"A quantity and an amount of money. Both are held as whole numbers, and shown in the format of the application's locale or in one of their own.",
		numbersPlayground(),
		section("Number and currency",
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
	)
}

// dateInForm is the date picker beside the value its field holds.
func dateInForm() ui.Component {
	form := ui.NewForm()
	due := ui.NewField(form, "due", "2026-03-21")
	return section("A date in a form",
		example(
			ui.VBox(
				ui.DatePicker(due).Label("Due date").Locale(ptbr.Locale.Date).Min("2026-01-01"),
				ui.TextFunc(due, func(v string) string { return "Field value: " + v }).Muted().Attr("data-testid", "due-value"),
			).Gap(8).MaxWidth(ui.Px(260)),
			`
due := ui.NewField(form, "due", "2026-03-21") // always YYYY-MM-DD

ui.DatePicker(due).Label("Due date").Locale(ptbr.Locale.Date).Min("2026-01-01")`),
		prose("The date can be typed or picked in the calendar. Whatever the format shown, the field holds `YYYY-MM-DD`, which sorts and travels well. `DateEN` and `DatePT` are ready; a `DateLocale` of your own sets the names, the order of the parts and the first day of the week."),
	)
}

func treePage() ui.Component {
	// What must survive a change of property lives outside the playground.
	selected := reactive.NewSignal("invoices")
	last := reactive.NewSignal("none yet")
	folder := func() ui.Component { return icons.Folder() }
	file := func() ui.Component { return icons.File() }

	k := newKnobs()
	menu := k.flag("Context menu", true)

	render := func(withMenu bool) ui.Component {
		var tree ui.Component = ui.Tree(
			ui.TreeNode{ID: "finance", Label: "Finance", Icon: folder, Open: true, Children: []ui.TreeNode{
				{ID: "invoices", Label: "Invoices", Icon: file},
				{ID: "taxes", Label: "Taxes", Icon: folder, Children: []ui.TreeNode{
					{ID: "2025", Label: "2025", Icon: file},
					{ID: "2026", Label: "2026", Icon: file},
				}},
			}},
			ui.TreeNode{ID: "people", Label: "People", Icon: folder, Children: []ui.TreeNode{
				{ID: "contracts", Label: "Contracts", Icon: file},
			}},
			ui.TreeNode{ID: "readme", Label: "Read me", Icon: file},
		).Selected(selected).Label("Documents")
		if withMenu {
			// The item under the pointer, or the one with the focus when the
			// menu is opened from the keyboard.
			var root html.Ref
			target := ""
			act := func(what string) func() { return func() { last.Set(what + " " + target) } }
			tree = html.Div(ui.ContextMenu("Actions on the item", tree,
				ui.MenuItem("Open").OnClick(func() { selected.Set(target) }),
				ui.MenuItemKeys("Rename", "F2").OnClick(act("Rename")),
				ui.MenuItem("Duplicate").OnClick(act("Duplicate")),
				ui.MenuSeparator(),
				ui.MenuItem("Delete").Variant(ui.Danger).OnClick(act("Delete")),
			).OnOpen(func(e dom.Event) bool {
				n, _ := root.Node()
				items := n.ByRole("treeitem")
				for i := len(items) - 1; i >= 0; i-- { // the innermost first
					if e.TargetWithin(items[i]) {
						target = items[i].Attr("data-id")
						return true
					}
				}
				return false
			})).Ref(&root)
		}
		box := ui.VBox(
			tree,
			ui.TextFunc(selected, func(v string) string { return "Selected: " + v }).Muted().Attr("data-testid", "tree-value"),
		).Gap(8).MaxWidth(ui.Px(320))
		if withMenu {
			box.Element().Add(ui.TextFunc(last, func(v string) string { return "Last action: " + v }).
				Muted().Attr("data-testid", "tree-action"))
		}
		return box
	}
	source := func(withMenu bool) string {
		tree := `ui.Tree(
    ui.TreeNode{ID: "finance", Label: "Finance", Open: true, Children: []ui.TreeNode{
        {ID: "invoices", Label: "Invoices"},
        {ID: "taxes", Label: "Taxes", Children: taxYears},
    }},
    ui.TreeNode{ID: "readme", Label: "Read me"},
).Selected(selected).Label("Documents")`
		if !withMenu {
			return "selected := reactive.NewSignal(\"invoices\")\n\n" + tree
		}
		return "selected := reactive.NewSignal(\"invoices\")\n\ntree := " + tree + `

// The same items for every node; OnOpen says which one they act on.
ui.ContextMenu("Actions on the item", tree,
    ui.MenuItem("Open").OnClick(func() { selected.Set(target) }),
    ui.MenuItemKeys("Rename", "F2").OnClick(rename),
    ui.MenuSeparator(),
    ui.MenuItem("Delete").Variant(ui.Danger).OnClick(remove),
).OnOpen(func(e dom.Event) bool {
    for _, item := range innermostFirst(treeItems()) {
        if e.TargetWithin(item) {
            target = item.Attr("data-id") // the ID of the TreeNode
            return true
        }
    }
    return false // not over an item: the browser's own menu
})`
	}

	return page("Tree",
		"A hierarchy of items that expand and collapse.",
		section("Example",
			playground("tree-demo", k, menu.Get, render, source),
			prose("The tree is one stop in the Tab order. The up and down arrows move between the visible items, the right arrow expands or goes to the first child, the left arrow collapses or goes to the parent, Enter or Space selects. The children of a collapsed item are not mounted."),
			prose("A tree has no menu of its own: wrap it in a `ContextMenu`. Each item carries the ID of its node in `data-id`, which is how `OnOpen` learns what was clicked with the secondary button, or which item has the focus when the menu is opened with Shift+F10."),
		),
	)
}

type account struct {
	ID                        int
	Name, Plan, City, Contact string
	Orders                    int
}

type gridState struct {
	layout, actions                                  string
	pinName, selection, detail, sortable, busy, rows bool
	striped, lines                                   bool
}

func gridPage() ui.Component {
	all := []account{
		{1, "Aurora Mills", "Enterprise", "Lisbon", "ana@aurora.example", 42},
		{2, "Brisa Logistics", "Team", "Porto", "rui@brisa.example", 17},
		{3, "Cais Trading", "Free", "Recife", "lia@cais.example", 3},
		{4, "Duna Foods", "Team", "Luanda", "tom@duna.example", 28},
	}
	// What must survive a change of property lives outside the playground.
	selected := ui.NewSelection[int]()
	sort := reactive.NewSignal(ui.SortBy{})

	k := newKnobs()
	layout := k.pick("Rows as cards", "On a phone", "Always", "Never")
	pinName := k.flag("Pin the first column", true)
	actions := k.pick("Actions column", "Pinned at the end", "Pinned at the start", "Not pinned", "None")
	selection := k.flag("Row selection", true)
	detail := k.flag("Expandable rows", true)
	sortable := k.flag("Sortable headers", false)
	busy := k.flag("Busy", false)
	rows := k.flag("With rows", true)
	striped := k.flag("Striped rows", true)
	ruled := k.flag("Lines between columns", false)

	text := func(get func(account) string) func(account) ui.Component {
		return func(a account) ui.Component { return ui.Text(get(a)) }
	}
	render := func(s gridState) ui.Component {
		return core.Func(func(ctx *core.Context) ui.Component {
			data := reactive.NewComputedFunc(ctx.Scope(), func() []account {
				if !s.rows {
					return nil
				}
				out := append([]account(nil), all...)
				by := sort.Get()
				for i := 1; i < len(out); i++ { // four rows: an insertion sort will do
					for j := i; j > 0; j-- {
						less := out[j].Name < out[j-1].Name
						if by.Field == "orders" {
							less = out[j].Orders < out[j-1].Orders
						}
						if by.Field == "" || less == by.Desc {
							break
						}
						out[j], out[j-1] = out[j-1], out[j]
					}
				}
				return out
			}, nil, sort)

			name := ui.GridColumn[account]{ID: "name", Title: "Customer", Width: "180px", Locked: true,
				Cell: text(func(a account) string { return a.Name })}
			orders := ui.GridColumn[account]{ID: "orders", Title: "Orders", End: true, Width: "110px",
				Cell: text(func(a account) string { return strconv.Itoa(a.Orders) })}
			if s.pinName {
				name.Pin = ui.PinStart
			}
			if s.sortable {
				name.Sort, orders.Sort = "name", "orders"
			}
			cols := []ui.GridColumn[account]{
				name,
				{ID: "plan", Title: "Plan", Width: "140px", Cell: func(a account) ui.Component { return ui.Badge(a.Plan) }},
				{ID: "city", Title: "City", Width: "160px", Cell: text(func(a account) string { return a.City })},
				{ID: "contact", Title: "Contact", Width: "240px", Cell: text(func(a account) string { return a.Contact })},
				orders,
			}
			if s.actions != "None" {
				act := ui.GridColumn[account]{ID: "actions", Title: "Actions", Width: "100px", Locked: true,
					Cell: func(a account) ui.Component {
						return ui.Button("Open").Size(ui.Small).OnClick(func() { toasts.Info("Open " + a.Name) })
					}}
				switch s.actions {
				case "Pinned at the end":
					act.Pin = ui.PinEnd
				case "Pinned at the start":
					act.Pin = ui.PinStart
				}
				cols = append(cols, act)
			}
			grid := ui.DataGrid(data, func(a account) int { return a.ID }, cols...).
				Caption("Customers").MinWidth(ui.Px(980)).
				Empty(ui.EmptyState("No customers", "There is nothing to show yet."))
			switch s.layout {
			case "On a phone":
				grid.Cards()
			case "Always":
				grid.CardsAlways()
			}
			if s.sortable {
				grid.Sort(sort)
			}
			if s.busy {
				grid.Busy(reactive.NewSignal(true))
			}
			if s.striped {
				grid.Striped()
			}
			if s.lines {
				grid.Lines()
			}
			if s.selection {
				grid.Selection(selected).
					SelectionLabels("Select all customers", func(a account) string { return "Select " + a.Name })
				grid.Toolbar(
					ui.SelectionBar(selected, func(n int) string { return strconv.Itoa(n) + " selected" },
						ui.Button("Archive").Size(ui.Small).OnClick(func() { toasts.Info("Archived (not really)"); selected.Clear() }),
					),
					ui.Spacer(),
					grid.ColumnChooser("Columns"),
				)
			} else {
				grid.Toolbar(ui.Spacer(), grid.ColumnChooser("Columns"))
			}
			if s.detail {
				grid.Detail(func(a account) ui.Component {
					items := reactive.NewSignalFunc([]product{{a.ID*10 + 1, "Anchor bolt", 12}, {a.ID*10 + 2, "Bracket", 4}}, nil)
					return ui.DataGrid(items, func(p product) int { return p.ID },
						ui.GridColumn[product]{Title: "Item", Cell: func(p product) ui.Component { return ui.Text(p.Name) }},
						ui.GridColumn[product]{Title: "Quantity", End: true, Cell: func(p product) ui.Component { return ui.Text(strconv.Itoa(p.Stock)) }},
					).Caption("Last order of " + a.Name)
				}).DetailLabel("Show the last order")
			}
			return grid
		})
	}
	source := func(s gridState) string {
		pin := map[string]string{"Pinned at the end": "Pin: ui.PinEnd, ", "Pinned at the start": "Pin: ui.PinStart, "}
		return lines(
			when(s.selection, "selected := ui.NewSelection[int]()"),
			when(s.sortable, "sort := reactive.NewSignal(ui.SortBy{})"),
			when(s.selection || s.sortable, " "),
			"grid := ui.DataGrid(customers, func(c Customer) int { return c.ID },",
			`    ui.GridColumn[Customer]{ID: "name", Title: "Customer", `+when(s.pinName, "Pin: ui.PinStart, ")+
				`Width: "180px", Locked: true, `+when(s.sortable, `Sort: "name", `)+"Cell: name},",
			`    ui.GridColumn[Customer]{ID: "plan", Title: "Plan", Cell: plan},`,
			`    ui.GridColumn[Customer]{ID: "city", Title: "City", Cell: city},`,
			`    ui.GridColumn[Customer]{ID: "contact", Title: "Contact", Cell: contact},`,
			`    ui.GridColumn[Customer]{ID: "orders", Title: "Orders", End: true, `+when(s.sortable, `Sort: "orders", `)+"Cell: orders},",
			when(s.actions != "None", `    ui.GridColumn[Customer]{ID: "actions", Title: "Actions", `+pin[s.actions]+`Width: "100px", Locked: true, Cell: actions},`),
			")."+"\n    Caption(\"Customers\").",
			"    MinWidth(ui.Px(980))."+"   // scrolls sideways instead of squeezing",
			when(s.layout == "On a phone", "    Cards().               // one card per row below 768px"),
			when(s.layout == "Always", "    CardsAlways().         // one card per row at every width"),
			when(s.sortable, "    Sort(sort).            // you sort the rows; the grid shows the arrows"),
			when(s.busy, "    Busy(loading).         // a reactive.Value[bool]"),
			when(s.striped, "    Striped().             // every other row tinted"),
			when(s.lines, "    Lines().               // a line between the columns"),
			when(s.selection, "    Selection(selected).   // a checkbox column; the selection is yours"),
			when(s.detail, "    Detail(lastOrders).    // expandable rows; may return another DataGrid"),
			"    Empty(ui.EmptyState(\"No customers\", \"There is nothing to show yet.\"))",
			" ",
			"grid.Toolbar(             // above the titles, inside the frame",
			when(s.selection, `    ui.SelectionBar(selected, countLabel, ui.Button("Archive").OnClick(archive)),`),
			"    ui.Spacer(),",
			`    grid.ColumnChooser("Columns"),`,
			")",
		)
	}
	return page("Data grid",
		"A table with what administrative lists need: pinned columns, columns the user can hide, row selection with bulk actions, rows that expand and a card layout for phones. Each feature is opt-in.",
		section("Playground",
			prose("Change a property and the grid is built again with it; the code below is what produces the grid you see. The selection and the sort order are kept, because the page owns them."),
			playground("grid-demo", k,
				func() gridState {
					return gridState{layout.Get(), actions.Get(), pinName.Get(), selection.Get(), detail.Get(), sortable.Get(), busy.Get(), rows.Get(), striped.Get(), ruled.Get()}
				}, render, source),
		),
		columnsSection(),
		section("Properties",
			props("Methods of DataGrid",
				prop{"MinWidth(length)", "The grid scrolls sideways below this width instead of squeezing its columns."},
				prop{"Cards()", "Stacks the cells of each row, with the column titles as labels, below 768px. The header row is not shown there: offer another control if sorting matters on a phone."},
				prop{"CardsAlways()", "The same layout at every width, for a grid inside a narrow panel."},
				prop{"Selection(sel)", "Adds the checkbox column, bound to a `ui.Selection`: a set of row keys owned by the application. It survives paging, and `ui.SelectionBar` shows the bulk actions while it is not empty."},
				prop{"SelectionLabels(all, row)", "The accessible names of the checkboxes."},
				prop{"Detail(render)", "Rows expand; `render` is called when a row is expanded, can load its own data and can return another grid. `DetailLabel` names the button."},
				prop{"Sort(signal)", "Columns with `Sort` become buttons that set the signal. The grid does not sort: sort the rows, or ask the server to."},
				prop{"Busy(v)", "Marks the grid as loading (`aria-busy`): a veil covers the rows and a ring turns over them."},
				prop{"Toolbar(components...)", "What works on the list, above the titles and inside the frame: a search, the buttons that add or export, the chooser of columns."},
				prop{"Footer(components...)", "What closes the list, under the rows and inside the frame: the pages, most of the time."},
				prop{"Striped()", "Tints every other row, which helps the eye follow a wide one."},
				prop{"Lines()", "Draws a line between the columns of the rows, as the titles have."},
				prop{"MaxHeight(length)", "Past this height the rows scroll under the titles, which stay in place, as the totals do."},
				prop{"Empty(component)", "Shown in place of the rows when there are none and the grid is not busy."},
				prop{"ColumnChooser(label)", "Returns the button with the list of columns. `HiddenColumns()` is a signal with the hidden IDs, to remember the choice."},
				prop{"Caption(text)", "The accessible name of the table."},
			),
			props("Fields of GridColumn",
				prop{"ID, Title", "`ID` identifies the column in the chooser and in `HiddenColumns`; it defaults to the title."},
				prop{"Cell", "Renders the column for one row."},
				prop{"Pin", "`ui.PinStart` or `ui.PinEnd` keeps the column in view while the grid scrolls sideways. That is how an actions column is put on either side. Pinned columns need a `Width`."},
				prop{"Width", "A CSS width such as `180px`."},
				prop{"End", "Aligns the column to the end edge, for numbers and actions."},
				prop{"Sort", "The field name given to the sort signal when the header is clicked."},
				prop{"Hidden, Locked", "`Hidden` columns start hidden; `Locked` ones cannot be hidden."},
			),
			props("Functions that take a grid",
				prop{"ui.ResizeColumns(grid, widths)", "A bar at the end of each title changes the width of its column. `widths` is a signal with what the user chose, to remember it; nil for a grid that does not."},
				prop{"ui.ReorderColumns(grid, order)", "Titles are dragged onto one another, or moved with Alt and the arrows. `order` is a signal with the IDs in order; nil for a grid that does not remember."},
				prop{"ui.HeaderFilters(grid, filters)", "A funnel in the title of a column opens its filter, with conditions by the kind of value: see “Filters and totals”."},
				prop{"ui.ColumnMenu(grid)", "A menu in each title: sort, pin to a side and hide: see “Filters and totals”."},
				prop{"ui.GroupRows(grid, by, values)", "A band over the titles where a title is dropped to group the rows by its column, with groups that open and close: see “Filters and totals”."},
				prop{"ui.GroupTotals(grid, totals)", "A row of totals under each group."},
				prop{"ui.EditRows(grid, fields, save)", "A whole row edited in place, with buttons that save and cancel, and new rows from the toolbar: see “Filters and totals”."},
				prop{"ui.ColumnFilters, ui.ColumnFooters, ui.SortMany", "Filters under the titles, totals under the rows and sorting by several columns: see “Filters and totals”."},
				prop{"ui.VirtualRows(grid, rowHeight, height)", "Only the rows in view are built: see “Long lists”."},
			),
			prose("Like `Table`, the grid shows the page of rows it is given. Prefer `Table` when none of this is needed: it is lighter. What not every grid needs is a function that takes the grid and not a method, so that a grid without it does not carry its code."),
		),
	)
}

func feedbackPage() ui.Component {
	confirming := reactive.NewSignal(false)
	return page("Toast and confirm",
		"Short messages that go away on their own, and a dialog that asks before something irreversible.",
		feedbackPlayground(),
		section("Toast",
			example(
				ui.HBox(
					ui.Button("Success").Attr("data-testid", "toast-success").OnClick(func() { toasts.Success("Changes saved") }),
					ui.Button("Error").OnClick(func() { toasts.Error("Could not save the changes") }),
					ui.Button("Info").OnClick(func() { toasts.Info("A new version is available") }),
				).Gap(8).Wrap(),
				`
var toasts = ui.NewToaster() // one for the application

core.Mount(root, ui.Box(App(), toasts.View())) // mounted once

toasts.Success("Changes saved")
toasts.Error("Could not save the changes")`),
			prose("A message stays for five seconds (`Duration` changes it) and can be dismissed. Do not put in a toast anything the user must read or act on."),
		),
		section("Confirm",
			example(
				ui.Box(
					ui.Button("Delete account").Variant(ui.Danger).OnClick(func() { confirming.Set(true) }),
					ui.ConfirmDialog(confirming, "Delete this account?", func() { toasts.Info("Deleted (not really)") },
						ui.Text("All of its data will be removed. This cannot be undone."),
					).Labels("Delete", "Keep").Danger(),
				),
				`
ui.ConfirmDialog(confirming, "Delete this account?", remove,
    ui.Text("All of its data will be removed. This cannot be undone."),
).Labels("Delete", "Keep").Danger()`),
			prose("Focus starts on the cancel button. Name the action in the confirm button: \"Delete\", not \"OK\"."),
		),
	)
}

func adminPage() ui.Component {
	unread := reactive.NewSignal(3)
	return page("Admin kit",
		"Independent blocks for administrative shells: sidebar, app bar, navigation, breadcrumb, user menu and notification bell.",
		adminPlayground(),
		section("Composition, not a template",
			prose("There is no layout component to configure. A shell is assembled with the same `HBox` and `VBox` used everywhere else, so moving the sidebar to the right or the user menu to the top bar is a matter of moving a line. This site's own shell is:"),
			code(`
ui.Box(
    admin.SkipLink("Skip to content"),
    ui.HBox(
        admin.Sidebar(brand, admin.NavMenu(items...).Current(app.Path()).OnNavigate(navigate)).
            Collapsed(collapsed).MobileDrawer(drawer),
        ui.VBox(
            admin.AppBar(menuButton, ui.Spacer(), schemeButton).Sticky(),
            admin.Content(app.Outlet()),
        ).Grow(1),
    ).MinHeight(ui.VH(100)),
)`),
		),
		section("Blocks",
			example(
				ui.VBox(
					admin.Breadcrumb(admin.Crumb("Dashboard", "/"), admin.Crumb("Customers", "/customers"), admin.Crumb("Ana Lima", "/customers/1")).
						Label("Example trail").OnNavigate(func(string) {}),
					ui.HBox(
						admin.NotificationBell(unread).OnClick(func() { unread.Set(0) }),
						ui.Button("Add notification").Size(ui.Small).OnClick(func() { unread.Set(unread.Get() + 1) }),
					).Gap(12).Align(ui.AlignCenter),
				).Gap(16),
				`
admin.Breadcrumb(
    admin.Crumb("Dashboard", "/"),
    admin.Crumb("Customers", "/customers"),
    admin.Crumb("Ana Lima", "/customers/1"),
).OnNavigate(app.Navigate)

admin.NotificationBell(unread).OnClick(openInbox)`),
			list(
				"`Sidebar` can be collapsed to icons, placed on the right, and becomes a drawer below 768px.",
				"Collapsed, the sidebar shows the top of the menu only: give each `NavGroup` and each `NavItem` there an icon, or its first letter is shown. The items of a group appear in a panel beside the sidebar while the pointer or the focus is on the group; on a touch screen, a touch on the group shows them.",
				"`NavMenu` marks the current page with `aria-current`, following a reactive path such as the router's.",
				"`NavGroup` is a collapsible section; `UserMenu` is an avatar that opens a menu.",
				"`NavGroup(...).Open(signal)` keeps whether the group is open in a signal of yours: to open the group of the current page, or to remember what the user opened. The menu of this site does both.",
				"A step of a `Breadcrumb` with no address, `admin.Crumb(\"Data\", \"\")`, is shown as text: a level that has no page.",
				"`NavMenu(...).Horizontal()` lays a flat list of items in a row, for navigation in the app bar.",
				"`Sidebar(...).MobileDrawer(open).DrawerOnly()` exists only as a drawer: use it when the wide layout has its navigation elsewhere.",
				"`PageHeader(title, actions...)` is the level-1 heading of a page with its actions; `Footer` is a row for the end of the page.",
			),
			prose("To swap one arrangement for another by viewport width, any container takes `HideBelow(ui.MD)` or `HideFrom(ui.MD)`. It is CSS only: nothing runs when the window is resized. The reference application in `examples/reference` uses these pieces to offer three layouts of the same pages."),
		),
	)
}
