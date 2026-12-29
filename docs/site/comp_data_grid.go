//go:build js && wasm

package main

import (
	"strconv"
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

// The capabilities of DataGrid, one section each, after the first examples
// of its page.

func gridText(get func(account) string) func(account) ui.Component {
	return func(a account) ui.Component { return ui.Text(get(a)) }
}

func gridPlainColumns() []ui.GridColumn[account] {
	return []ui.GridColumn[account]{
		{ID: "name", Title: "Customer", Sort: "name", Cell: gridText(func(a account) string { return a.Name })},
		{ID: "city", Title: "City", Sort: "city", Cell: gridText(func(a account) string { return a.City })},
		{ID: "orders", Title: "Orders", Sort: "orders", End: true, Cell: gridText(func(a account) string { return strconv.Itoa(a.Orders) })},
	}
}

func gridCustomers() []account {
	names := []string{"Aurora Mills", "Brisa Logistics", "Cais Trading", "Duna Foods", "Ember Tools", "Fjord Marine"}
	cities := []string{"Lisbon", "Porto", "Recife"}
	plans := []string{"Team", "Free", "Enterprise"}
	out := make([]account, 12)
	for i := range out {
		out[i] = account{i + 1, names[i%len(names)] + " " + strconv.Itoa(i+1), plans[i%3], cities[(i/2)%3], "contact@example.com", (i*13)%50 + 1}
	}
	return out
}

func gridView() *ui.DataView[account] {
	return ui.NewDataView(nil, reactive.NewSignalFunc(gridCustomers(), nil)).
		Text("name", func(a account) string { return a.Name }).
		Text("city", func(a account) string { return a.City }).
		Number("orders", func(a account) int { return a.Orders })
}

// gridSelectionDemo selects rows from buttons, and follows the selection.
func gridSelectionDemo() ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		selected := ui.NewSelection[int]()
		summary := reactive.NewSignal("Nothing selected")
		ctx.OnCleanup(selected.Subscribe(func() {
			var ids []string
			for _, id := range selected.Keys() {
				ids = append(ids, strconv.Itoa(id))
			}
			if len(ids) == 0 {
				summary.Set("Nothing selected")
				return
			}
			summary.Set("Keys: " + strings.Join(ids, ", "))
		}))
		grid := ui.DataGrid(reactive.NewSignalFunc(tablePeople(), nil), tableKey, gridPlainColumns()...).
			Caption("Customers to select").Selection(selected).
			SelectionLabels("Select every customer", func(a account) string { return "Select " + a.Name })
		return ui.VBox(
			ui.HBox(
				ui.Button("Select 1 and 2").Size(ui.Small).OnClick(func() { selected.Set(true, 1, 2) }),
				ui.Button("Toggle 3").Size(ui.Small).OnClick(func() { selected.Toggle(3) }),
				ui.Button("Is 1 selected?").Size(ui.Small).OnClick(func() { toasts.Info("Selected: " + strconv.FormatBool(selected.Has(1))) }),
				ui.Button("Clear").Size(ui.Small).Variant(ui.Ghost).OnClick(selected.Clear),
			).Gap(8).Wrap(),
			ui.SelectionBar(selected, func(n int) string { return strconv.Itoa(n) + " selected" },
				ui.Button("Archive").Size(ui.Small).OnClick(func() { toasts.Info("Archived (not really)") })),
			grid,
			ui.HBox(ui.TextValue[string](summary).Muted(), ui.TextFunc(selected.Count(), func(n int) string { return "Count: " + strconv.Itoa(n) }).Muted()).Gap(12).Wrap(),
		).Gap(10)
	})
}

// gridEditDemo edits whole rows, with its own buttons beside the ones of
// each row.
func gridEditDemo() ui.Component {
	rows := reactive.NewSignalFunc(tablePeople(), nil)
	grid := ui.DataGrid(rows, tableKey, gridPlainColumns()...).Caption("Customers edited by the row").MinWidth(ui.Px(520))
	required := func(v string) string {
		if v == "" {
			return "Fill this in"
		}
		return ""
	}
	editor := ui.EditRows(grid, map[string]ui.RowField[account]{
		"name": {Value: func(a account) string { return a.Name }, Check: required},
		"city": {Value: func(a account) string { return a.City }, Options: []ui.Option{
			{Value: "Lisbon", Label: "Lisbon"}, {Value: "Porto", Label: "Porto"}, {Value: "Recife", Label: "Recife"}}},
		"orders": {Value: func(a account) string { return strconv.Itoa(a.Orders) }, Type: "number", Check: func(v string) string {
			if _, err := strconv.Atoi(v); err != nil {
				return "A whole number"
			}
			return ""
		}},
	}, func(a account, values map[string]string, done func(string)) {
		if values["name"] == "Error" {
			done("The server refused this name.")
			return
		}
		n, _ := strconv.Atoi(values["orders"])
		next := append([]account(nil), rows.Get()...)
		if a.ID == 0 {
			a.ID = len(next) + 1
			next = append(next, a)
		}
		for i := range next {
			if next[i].ID == a.ID {
				next[i].Name, next[i].City, next[i].Orders = values["name"], values["city"], n
			}
		}
		rows.Set(next)
		done("")
	})
	grid.Toolbar(
		ui.Button("New customer").Size(ui.Small).OnClick(func() { editor.Add(account{City: "Porto"}) }),
		ui.Button("Edit the first").Size(ui.Small).OnClick(func() { editor.Edit(rows.Get()[0]) }),
		ui.Button("Save").Size(ui.Small).OnClick(editor.Save),
		ui.Button("Cancel").Size(ui.Small).Variant(ui.Ghost).OnClick(editor.Cancel),
		ui.Button("Editing?").Size(ui.Small).Variant(ui.Ghost).OnClick(func() { toasts.Info("Editing: " + strconv.FormatBool(editor.Editing())) }),
	)
	return grid
}

// gridEndlessDemo asks for more rows as its end is reached.
func gridEndlessDemo() ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		feed := ui.NewRemoteView(ctx.Scope(), ledgerServer(ledger(200), reactive.NewSignal(0))).PageSize(20).Endless()
		return ui.EndlessRows(
			ui.DataGrid(feed.Rows(), func(e ledgerEntry) int { return e.ID }, ledgerColumns()...).
				Caption("Ledger that grows").Busy(feed.Loading()).Class("doc-rows-fill"),
			feed, ui.Px(320))
	})
}

func gridSections() ui.Component {
	rows := reactive.NewSignalFunc(tablePeople(), nil)
	all := reactive.NewSignalFunc(gridCustomers(), nil)

	// Toolbar and footer.
	listed := gridView()
	listed.PageSize().Set(4)
	whole := ui.DataGrid(listed.Rows(), tableKey, gridPlainColumns()...).Caption("Customers with a toolbar").
		Sort(listed.Sort()).Empty(ui.Text("No customer passes the search.").Muted()).
		Toolbar(ui.Box(ui.FilterText(listed.Search(), "Search customers")).Width(ui.Px(200)), ui.Spacer(), ui.Button("New").Size(ui.Small)).
		Footer(ui.Pager(listed.Page(), listed.Pages()).Items(listed.Count(), listed.PageSize()))

	// Scrolling under the titles.
	busy := reactive.NewSignal(false)
	tall := ui.DataGrid(all, tableKey, gridPlainColumns()...).Caption("Customers in a low box").
		MaxHeight(ui.Px(240)).MinWidth(ui.Px(420)).Striped().Lines().Busy(busy).Class("doc-wide").
		Toolbar(ui.Button("Busy on and off").Size(ui.Small).OnClick(func() { busy.Set(!busy.Get()) }))
	ui.ColumnFooters(tall, ui.ColumnParts{"name": ui.Text("12 customers")})

	// Hidden columns.
	cols := gridPlainColumns()
	cols[0].Locked = true
	cols[1].Hidden = true
	hiding := ui.DataGrid(rows, tableKey, cols...).Caption("Customers with a hidden column")
	hiding.Toolbar(
		hiding.ColumnChooser("Choose columns"),
		ui.Button("Show all").Size(ui.Small).OnClick(func() { hiding.HiddenColumns().Set("") }),
		ui.TextFunc[string](hiding.HiddenColumns(), func(s string) string { return "Hidden: " + s }).Muted(),
	)

	// Filters and menus in the titles.
	titled := gridView()
	titled.PageSize().Set(5)
	titles := ui.DataGrid(titled.Rows(), tableKey, gridPlainColumns()...).Caption("Customers filtered from the titles").
		Sort(titled.Sort()).MinWidth(ui.Px(560)).
		Footer(ui.Pager(titled.Page(), titled.Pages()))
	ui.HeaderFilters(titles, map[string]ui.HeaderFilter{
		"name": ui.FilterByText(titled.Filter("name")),
		"city": ui.FilterByChoice(titled.Filter("city"), ui.Option{Value: "Lisbon", Label: "Lisbon"},
			ui.Option{Value: "Porto", Label: "Porto"}, ui.Option{Value: "Recife", Label: "Recife"}),
		"orders": ui.FilterByNumber(titled.Filter("orders")),
	})
	ui.ColumnMenu(titles)

	// Filters under the titles, totals and several orders.
	under := gridView()
	below := ui.DataGrid(under.Filtered(), tableKey, gridPlainColumns()...).Caption("Customers with totals").
		MaxHeight(ui.Px(300)).MinWidth(ui.Px(520))
	ui.ColumnFilters(below, ui.ColumnParts{
		"name":   ui.FilterText(under.Filter("name"), "Filter the customer"),
		"orders": ui.FilterText(under.Filter("orders"), ">10"),
	})
	ui.ColumnFooters(below, ui.ColumnParts{"name": ui.TextFunc(under.Count(), func(n int) string { return strconv.Itoa(n) + " customers" })})
	ui.SortMany(below, under.Sorts())

	// Groups.
	grouped := ui.DataGrid(all, tableKey, gridPlainColumns()...).Caption("Customers by city").
		MaxHeight(ui.Px(360)).MinWidth(ui.Px(480))
	ui.GroupRows(grouped, reactive.NewSignal("city"), map[string]func(account) string{
		"city": func(a account) string { return a.City },
	})
	ui.GroupTotals(grouped, func(in []account) ui.ColumnParts {
		total := 0
		for _, a := range in {
			total += a.Orders
		}
		return ui.ColumnParts{"orders": ui.Text(strconv.Itoa(total))}
	})
	ui.ColumnMenu(grouped)

	return sections(
		section("What fits in a row",
			example(
				ui.Box(ui.DataGrid(rows, tableKey, tableGridColumns()...).Caption("Customers with actions")).Attr("data-testid", "grid-row"),
				imported(tableRowSource+`
ui.DataGrid(customers, key,
    ui.GridColumn[Customer]{ID: "name", Title: "Customer", Cell: name},
    ui.GridColumn[Customer]{ID: "plan", Title: "Plan", Cell: plan},
    ui.GridColumn[Customer]{ID: "actions", Title: "Actions", End: true, Cell: actions},
).Caption("Customers with actions")`, "ui", "ui/icons")),
		),
		section("Toolbar, footer and nothing found",
			example(whole,
				`
grid := ui.DataGrid(view.Rows(), key, columns...).Caption("Customers with a toolbar").
    Sort(view.Sort()).
    Empty(ui.Text("No customer passes the search.")).
    Toolbar(ui.FilterText(view.Search(), "Search customers"), ui.Spacer(), ui.Button("New")).
    Footer(ui.Pager(view.Page(), view.Pages()).Items(view.Count(), view.PageSize()))`),
		),
		section("Lines, stripes and rows that scroll under the titles",
			example(tall,
				`
grid := ui.DataGrid(customers, key, columns...).Caption("Customers in a low box").
    MaxHeight(ui.Px(240)). // the rows scroll, titles and totals stay
    MinWidth(ui.Px(420)).  // scrolls sideways instead of squeezing
    Striped().
    Lines().
    Busy(loading).
    Class("doc-wide")
ui.ColumnFooters(grid, ui.ColumnParts{"name": ui.Text("12 customers")})`),
		),
		section("Cards",
			example(
				ui.Box(ui.DataGrid(rows, tableKey, tableGridColumns()...).Caption("Customers as cards").CardsAlways()).MaxWidth(ui.Px(360)),
				`
ui.DataGrid(customers, key, columns...).CardsAlways() // at every width
ui.DataGrid(customers, key, columns...).Cards()       // only below 768px`),
		),
		section("Rows that expand",
			example(
				ui.DataGrid(rows, tableKey, gridPlainColumns()...).Caption("Customers with details").
					Detail(func(a account) ui.Component {
						return ui.VBox(ui.Text(a.Contact), ui.Badge(a.Plan)).Gap(4)
					}).DetailLabel("Show the contact"),
				`
ui.DataGrid(customers, key, columns...).Caption("Customers with details").
    Detail(func(c Customer) ui.Component { // built when the row opens
        return ui.VBox(ui.Text(c.Contact), ui.Badge(c.Plan))
    }).
    DetailLabel("Show the contact")`),
		),
		section("Rows with lists in them",
			code(`
// User has a slice, so == does not compile. The function says whether a row
// is what it was; one that is not is drawn again.
ui.DataGridFunc(users, userID, func(a, b User) bool {
    return a.Name == b.Name && slices.Equal(a.Groups, b.Groups)
}, columns...)`),
			prose("Everything else works as in `DataGrid`. `TableFunc`, `VirtualListFunc`, `core.ForFunc` and `core.SwitchFunc` do the same for the others."),
		),
		section("Selection from code",
			example(gridSelectionDemo(),
				`
selected := ui.NewSelection[int]()
ctx.OnCleanup(selected.Subscribe(func() { show(selected.Keys()) }))

grid := ui.DataGrid(customers, key, columns...).Selection(selected).
    SelectionLabels("Select every customer", func(c Customer) string { return "Select " + c.Name })

selected.Set(true, 1, 2)
selected.Toggle(3)
selected.Has(1)
selected.Clear()

ui.SelectionBar(selected, countLabel, ui.Button("Archive").OnClick(archive))
ui.TextFunc(selected.Count(), countText)`),
		),
		section("Hidden columns",
			example(hiding,
				`
columns[0].Locked = true // cannot be hidden
columns[1].Hidden = true // starts hidden
grid := ui.DataGrid(customers, key, columns...)

grid.Toolbar(
    grid.ColumnChooser("Choose columns"),
    ui.Button("Show all").OnClick(func() { grid.HiddenColumns().Set("") }),
)`),
		),
		section("Filters and menus in the titles",
			example(titles,
				`
grid := ui.DataGrid(view.Rows(), key, columns...).Sort(view.Sort())

ui.HeaderFilters(grid, map[string]ui.HeaderFilter{
    "name":   ui.FilterByText(view.Filter("name")),
    "city":   ui.FilterByChoice(view.Filter("city"), cities...),
    "orders": ui.FilterByNumber(view.Filter("orders")),
})
ui.ColumnMenu(grid) // sort, pin and hide`),
		),
		section("Filters under the titles, totals and several orders",
			example(below,
				`
grid := ui.DataGrid(view.Filtered(), key, columns...)

ui.ColumnFilters(grid, ui.ColumnParts{
    "name":   ui.FilterText(view.Filter("name"), "Filter the customer"),
    "orders": ui.FilterText(view.Filter("orders"), ">10"),
})
ui.ColumnFooters(grid, ui.ColumnParts{"name": ui.TextFunc(view.Count(), customersText)})
ui.SortMany(grid, view.Sorts()) // Shift and click adds a column to the order`),
		),
		section("Groups and their totals",
			example(grouped,
				`
grid := ui.DataGrid(customers, key, columns...)

ui.GroupRows(grid, reactive.NewSignal("city"), map[string]func(Customer) string{
    "city": func(c Customer) string { return c.City },
})
ui.GroupTotals(grid, func(rows []Customer) ui.ColumnParts {
    return ui.ColumnParts{"orders": ui.Text(sum(rows))}
})
ui.ColumnMenu(grid)`),
		),
		section("Editing a whole row",
			example(gridEditDemo(),
				`
editor := ui.EditRows(grid, map[string]ui.RowField[Customer]{
    "name":   {Value: name, Check: required},
    "city":   {Value: city, Options: cities},
    "orders": {Value: orders, Type: "number", Check: wholeNumber},
}, func(c Customer, values map[string]string, done func(problem string)) {
    done(store(c, values)) // "" ends the editing; a text is shown under the row
})

grid.Toolbar(
    ui.Button("New customer").OnClick(func() { editor.Add(Customer{}) }),
    ui.Button("Edit the first").OnClick(func() { editor.Edit(first) }),
    ui.Button("Save").OnClick(func() { editor.Save() }),
    ui.Button("Cancel").OnClick(func() { editor.Cancel() }),
    ui.Button("Editing?").OnClick(func() { say(editor.Editing()) }),
)`),
			prose("Type `Error` as the name to see what the server refuses."),
		),
		section("Thousands of rows",
			example(
				ui.VirtualRows(ui.DataGrid(reactive.NewSignalFunc(ledger(5000), nil), func(e ledgerEntry) int { return e.ID }, ledgerColumns()...).Caption("Ledger of 5,000 entries"), 40, ui.Px(280)),
				`
ui.VirtualRows(ui.DataGrid(entries, key, columns...), 40, ui.Px(280)) // only the rows in view exist`),
			example(gridEndlessDemo(),
				`
feed := ui.NewRemoteView(ctx.Scope(), load).PageSize(20).Endless()

ui.EndlessRows(ui.DataGrid(feed.Rows(), key, columns...).Busy(feed.Loading()), feed, ui.Px(320))`),
		),
	)
}
