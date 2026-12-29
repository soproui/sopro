//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

// ledgerView describes the ledger to a DataView.
func ledgerView(rows reactive.Value[[]ledgerEntry]) *ui.DataView[ledgerEntry] {
	return ui.NewDataView(nil, rows).
		Text("account", func(e ledgerEntry) string { return e.Account }).
		Text("city", func(e ledgerEntry) string { return e.City }).
		Number("amount", func(e ledgerEntry) int { return e.Amount })
}

// The sample ledger stores whole reais. Keep sorting and filters numeric.
func ledgerAmount(reais int) string {
	br := ui.Locale{Decimal: ",", Group: "."}
	return "R$ " + br.FormatAmount(int64(reais)*100, 2)
}

func ledgerColumns() []ui.GridColumn[ledgerEntry] {
	return ledgerColumnsWith(strconv.Itoa)
}

func ledgerColumnsWith(format func(int) string) []ui.GridColumn[ledgerEntry] {
	return []ui.GridColumn[ledgerEntry]{
		{ID: "entry", Title: "Entry", Width: "90px", Cell: func(e ledgerEntry) ui.Component { return ui.Text("#" + strconv.Itoa(e.ID)) }},
		{ID: "account", Title: "Account", Sort: "account", Cell: func(e ledgerEntry) ui.Component { return ui.Text(e.Account) }},
		{ID: "city", Title: "City", Sort: "city", Width: "170px", Cell: func(e ledgerEntry) ui.Component { return ui.Text(e.City) }},
		{ID: "amount", Title: "Amount", Sort: "amount", Width: "150px", End: true, Cell: func(e ledgerEntry) ui.Component { return ui.Text(format(e.Amount)) }},
	}
}

// ledgerParts returns the filters and the totals of a grid of the ledger.
func ledgerParts(v *ui.DataView[ledgerEntry]) (filters, footers ui.ColumnParts) {
	return ledgerPartsWith(v, strconv.Itoa)
}

func ledgerPartsWith(v *ui.DataView[ledgerEntry], format func(int) string) (filters, footers ui.ColumnParts) {
	sum := reactive.NewComputed(nil, func() string {
		total := 0
		for _, e := range v.Filtered().Get() {
			total += e.Amount
		}
		return format(total)
	}, v.Filtered())
	filters = ui.ColumnParts{
		"account": ui.FilterText(v.Filter("account"), "Filter the account"),
		"city": ui.FilterSelect(v.Filter("city"), "Filter the city", "Every city",
			ui.Option{Value: "Lisbon", Label: "Lisbon"}, ui.Option{Value: "Porto", Label: "Porto"},
			ui.Option{Value: "Recife", Label: "Recife"}, ui.Option{Value: "Curitiba", Label: "Curitiba"},
			ui.Option{Value: "Manaus", Label: "Manaus"}),
		"amount": ui.FilterText(v.Filter("amount"), ">1000, 100..500"),
	}
	footers = ui.ColumnParts{
		"account": ui.TextFunc[int](v.Count(), func(n int) string { return strconv.Itoa(n) + " entries" }),
		"amount":  ui.TextValue[string](sum),
	}
	return filters, footers
}

func dataViewPage() ui.Component {
	never := func(a, b []ledgerEntry) bool { return false }

	// Pages.
	paged := ledgerView(reactive.NewSignalFunc(ledger(500), never))
	paged.PageSize().Set(8)
	filters, footers := ledgerPartsWith(paged, ledgerAmount)
	grid := ui.DataGrid(paged.Rows(), func(e ledgerEntry) int { return e.ID }, ledgerColumnsWith(ledgerAmount)...).
		Caption("Ledger").Cards().Striped().Empty(ui.Text("No entry passes the filters.").Muted()).
		Toolbar(
			ui.Box(ui.FilterText(paged.Search(), "Search account or city")).Width(ui.Px(240)),
			ui.Button("Clear").Size(ui.Small).OnClick(paged.ClearFilters),
		).
		Footer(ui.Pager(paged.Page(), paged.Pages()).
			Sizes(paged.PageSize(), 8, 25, 100).Items(paged.Count(), paged.PageSize()))
	ui.ColumnFilters(grid, filters)
	ui.ColumnFooters(grid, footers)
	ui.SortMany(grid, paged.Sorts())

	// Filters and a menu in the titles.
	titled := ledgerView(reactive.NewSignalFunc(ledger(500), never))
	titled.PageSize().Set(8)
	titledGrid := ui.DataGrid(titled.Rows(), func(e ledgerEntry) int { return e.ID }, ledgerColumnsWith(ledgerAmount)...).
		Caption("Ledger with filters in its titles").Sort(titled.Sort()).Striped().Lines().MinWidth(ui.Px(720)).
		Empty(ui.Text("No entry passes the filters.").Muted()).
		Footer(ui.Pager(titled.Page(), titled.Pages()).Items(titled.Count(), titled.PageSize()))
	ui.HeaderFilters(titledGrid, map[string]ui.HeaderFilter{
		"account": ui.FilterByText(titled.Filter("account")),
		"city": ui.FilterByChoice(titled.Filter("city"),
			ui.Option{Value: "Lisbon", Label: "Lisbon"}, ui.Option{Value: "Porto", Label: "Porto"},
			ui.Option{Value: "Recife", Label: "Recife"}, ui.Option{Value: "Curitiba", Label: "Curitiba"},
			ui.Option{Value: "Manaus", Label: "Manaus"}),
		"amount": ui.FilterByNumber(titled.Filter("amount")),
	})
	ui.ColumnMenu(titledGrid)

	// Rows in groups.
	grouped := ledgerView(reactive.NewSignalFunc(ledger(500), never))
	grouped.PageSize().Set(25)
	groupedGrid := ui.DataGrid(grouped.Rows(), func(e ledgerEntry) int { return e.ID }, ledgerColumnsWith(ledgerAmount)...).
		Caption("Ledger in groups").Sort(grouped.Sort()).Striped().MinWidth(ui.Px(720)).MaxHeight(ui.Px(420)).
		Footer(ui.Pager(grouped.Page(), grouped.Pages()).Items(grouped.Count(), grouped.PageSize()))
	ui.GroupRows(groupedGrid, reactive.NewSignal("city"), map[string]func(ledgerEntry) string{
		"account": func(e ledgerEntry) string { return e.Account },
		"city":    func(e ledgerEntry) string { return e.City },
	})
	ui.GroupTotals(groupedGrid, func(rows []ledgerEntry) ui.ColumnParts {
		total := 0
		for _, e := range rows {
			total += e.Amount
		}
		return ui.ColumnParts{"amount": ui.Text(ledgerAmount(total))}
	})
	ui.ColumnMenu(groupedGrid)

	// Virtual rows.
	long := ledgerView(reactive.NewSignalFunc(ledger(20000), never))
	longFilters, longFooters := ledgerPartsWith(long, ledgerAmount)
	longGrid := ui.DataGrid(long.Filtered(), func(e ledgerEntry) int { return e.ID }, ledgerColumnsWith(ledgerAmount)...).Caption("Long ledger")
	ui.ColumnFilters(longGrid, longFilters)
	ui.ColumnFooters(longGrid, longFooters)
	ui.SortMany(longGrid, long.Sorts())
	ui.ResizeColumns(longGrid, nil)
	ui.ReorderColumns(longGrid, nil)

	// The least: a search over a few rows, shown by a table.
	small := ledgerView(reactive.NewSignalFunc(ledger(6), never))

	return component("DataView",
		"A DataView filters, sorts and pages the rows an application already has, and the grid shows the filters under its titles and the totals under its rows.",
		section("Basic usage",
			example(
				ui.VBox(
					ui.Box(ui.FilterText(small.Search(), "Search account or city")).Width(ui.Px(240)),
					ui.Table(small.Rows(), func(e ledgerEntry) int { return e.ID },
						ui.Column[ledgerEntry]{Title: "Account", Cell: func(e ledgerEntry) ui.Component { return ui.Text(e.Account) }},
						ui.Column[ledgerEntry]{Title: "City", Cell: func(e ledgerEntry) ui.Component { return ui.Text(e.City) }},
						ui.Column[ledgerEntry]{Title: "Amount", End: true, Cell: func(e ledgerEntry) ui.Component { return ui.Text(ledgerAmount(e.Amount)) }},
					).Caption("Ledger, searched").Empty(ui.Text("No entry passes the filters.").Muted()),
				).Gap(10).Attr("data-testid", "dataview-basic"),
				`
package main

import (
    "github.com/soproui/sopro/core"
    "github.com/soproui/sopro/reactive"
    "github.com/soproui/sopro/ui"
)

type Entry struct {
    ID            int
    Account, City string
    Amount        int
}

func ledgerAmount(reais int) string {
    br := ui.Locale{Decimal: ",", Group: "."}
    return "R$ " + br.FormatAmount(int64(reais)*100, 2)
}

func Ledger(entries reactive.Value[[]Entry]) ui.Component {
    return core.Func(func(ctx *core.Context) ui.Component {
        view := ui.NewDataView(ctx.Scope(), entries). // every entry, in memory
            Text("account", func(e Entry) string { return e.Account }).
            Text("city", func(e Entry) string { return e.City }).
            Number("amount", func(e Entry) int { return e.Amount })
        return ui.VBox(
            ui.FilterText(view.Search(), "Search account or city"),
            ui.Table(view.Rows(), func(e Entry) int { return e.ID },
                ui.Column[Entry]{Title: "Account", Cell: func(e Entry) ui.Component { return ui.Text(e.Account) }},
                ui.Column[Entry]{Title: "City", Cell: func(e Entry) ui.Component { return ui.Text(e.City) }},
                ui.Column[Entry]{Title: "Amount", End: true, Cell: func(e Entry) ui.Component {
                    return ui.Text(ledgerAmount(e.Amount))
                }},
            ).Caption("Ledger, searched").Empty(ui.Text("No entry passes the filters.").Muted()),
        ).Gap(10)
    })
}`),
		),
		section("Filters, several orders, pages and totals",
			example(
				ui.Box(grid).Attr("data-testid", "dataview-demo"),
				`
view := ui.NewDataView(ctx.Scope(), entries). // every entry, in memory
    Text("account", func(e Entry) string { return e.Account }).
    Text("city", func(e Entry) string { return e.City }).
    Number("amount", func(e Entry) int { return e.Amount })
view.PageSize().Set(8)

grid := ui.DataGrid(view.Rows(), key,
    ui.GridColumn[Entry]{ID: "account", Title: "Account", Sort: "account", Cell: account},
    ui.GridColumn[Entry]{ID: "city", Title: "City", Sort: "city", Cell: city},
    ui.GridColumn[Entry]{ID: "amount", Title: "Amount", Sort: "amount", End: true, Cell: amount},
)
ui.ColumnFilters(grid, ui.ColumnParts{
    "account": ui.FilterText(view.Filter("account"), "Filter the account"),
    "city":    ui.FilterSelect(view.Filter("city"), "Filter the city", "Every city", cities...),
    "amount":  ui.FilterText(view.Filter("amount"), ">1000, 100..500"),
})
ui.ColumnFooters(grid, ui.ColumnParts{
    "account": ui.TextFunc(view.Count(), entries),
    "amount":  ui.TextValue(sum), // computed from view.Filtered()
})
ui.SortMany(grid, view.Sorts())

grid.Striped().
    Toolbar(ui.FilterText(view.Search(), "Search"), ui.Button("Clear").OnClick(view.ClearFilters)).
    Footer(ui.Pager(view.Page(), view.Pages()).
        Sizes(view.PageSize(), 8, 25, 100).Items(view.Count(), view.PageSize()))`),
			code(`
// An int has 32 bits in the browser: a size or a time needs 64.
view.Int64("size", func(f File) int64 { return f.Bytes }).
    Int64("changed", func(f File) int64 { return f.Unix }).
    Decimal("used", func(f File) float64 { return f.Percent })`),
			prose("The view is described once, a field at a time, and then driven by signals: `Filter(field)` is the text of a filter, `Search()` the text looked for in every field of text, `Sorts()` the order and `Page()` the page. `Rows()` is the page to show; `Filtered()` is every row that passes the filters, which is what a total is computed from."),
			list(
				"A click on a title sorts by that column alone. A click with Shift adds the column to the order, or reverses it, and each title then shows its place.",
				"A filter of text keeps what contains the text, whatever the case and the accents. A filter of a number takes `120`, `>100`, `>=100`, `<50`, `<=50` or `100..200`.",
				"A new filter, search or order goes back to the first page.",
				"When the rows are on a server, the server filters: bind the same controls to signals of your own and load with them. A DataView is for rows that are all in memory.",
			),
		),
		section("Filters and a menu in the titles",
			example(
				ui.Box(titledGrid).Attr("data-testid", "titles-demo"),
				`
grid := ui.DataGrid(view.Rows(), key, columns...).Sort(view.Sort())

ui.HeaderFilters(grid, map[string]ui.HeaderFilter{
    "account": ui.FilterByText(view.Filter("account")),          // contains, starts with, is equal to...
    "city":    ui.FilterByChoice(view.Filter("city"), cities...), // one of a few values
    "amount":  ui.FilterByNumber(view.Filter("amount")),         // at least, less than, between...
})
ui.ColumnMenu(grid) // sort, pin to a side, hide`),
			prose("`ui.HeaderFilters` puts a funnel in the title of each column that has a filter. It opens the condition, the value and the buttons that apply and clear it, and stays marked while the filter is in use. The row of filters of `ui.ColumnFilters` is the other way: controls that are always in sight. A grid can have either."),
			list(
				"`ui.FilterByText` offers contains, starts with, ends with, is equal to and does not contain. The condition is written before the text, as `^ana`, `$son`, `=Ana Souza` or `!test`, which is what a `Text` field of a DataView reads; `ui.MatchText` is the same rule for a filter of your own.",
				"`ui.FilterByNumber` offers is equal to, at least, greater than, at most, less than and between, written as a `Number` field reads them: `120`, `>=100`, `100..200`.",
				"`ui.FilterByChoice` keeps one of the values given.",
				"The filter is a signal of text, as the others are: on a server, send it as it is and let the server read the condition.",
			),
			prose("`ui.ColumnMenu` adds to each title a menu of what can be done with the column: sort it one way or the other, when the grid has `Sort` and the column sorts; keep it in view at the start or at the end while the grid scrolls sideways, or let it go; and hide it, unless it is `Locked`. A column pinned by the user takes the width it has on screen. Give the grid a `ColumnChooser` too, so that a hidden column can come back."),
		),
		section("Rows in groups",
			example(
				ui.Box(groupedGrid).Attr("data-testid", "groups-demo"),
				`
grid := ui.DataGrid(view.Rows(), key, columns...).Sort(view.Sort())

by := reactive.NewSignal("city") // starts grouped by the city
ui.GroupRows(grid, by, map[string]func(Entry) string{
    "account": func(e Entry) string { return e.Account },
    "city":    func(e Entry) string { return e.City },
})
ui.GroupTotals(grid, func(rows []Entry) ui.ColumnParts {
    return ui.ColumnParts{"amount": ui.Text(sum(rows))}
})
ui.ColumnMenu(grid) // its menu groups too, without dragging`),
			prose("`ui.GroupRows` gives the grid a band over its titles. A title dragged there groups the rows by its column, and a second one groups them again inside each group. Each group has a row with its value and how many rows it holds, which opens and closes it; the band shows what the rows are grouped by, and takes a column out. With `ui.ColumnMenu`, the menu of a column groups and stops grouping, for the keyboard and for a screen that is touched."),
			list(
				"The map says which columns can group, by the ID of the column, and the text their rows are gathered by.",
				"The signal holds the IDs of the columns in use, separated by commas: read it to remember the grouping, set it to choose one. `nil` is for a grid that does not remember.",
				"`ui.GroupTotals` adds a row under each group, with what each column shows for the rows of that group. It stays in view while the group is closed, so closing every group leaves a summary.",
				"The rows grouped are the ones the grid has: with pages, those of the page. Groups come in the order of their first rows, so sorting by the column sorts the groups.",
			),
		),
		section("With virtual rows",
			example(
				ui.Box(ui.VirtualRows(longGrid, 40, ui.Px(360))).Attr("data-testid", "dataview-virtual"),
				`
grid := ui.DataGrid(view.Filtered(), key, columns...) // 20,000 rows, no pages
ui.ColumnFilters(grid, filters)
ui.ColumnFooters(grid, totals)
ui.SortMany(grid, view.Sorts())
ui.ResizeColumns(grid, nil) // the columns of this one can also be resized
ui.ReorderColumns(grid, nil) // and moved

ui.VirtualRows(grid, 40, ui.Px(360))`),
			prose("A grid with virtual rows takes `Filtered()` instead of `Rows()`: there are no pages, the titles and the filters stay at the top and the totals at the bottom while the rows scroll. Twenty thousand rows are filtered and sorted as you type."),
		),
		editingSection(),
		rowEditingSection(),
		dataViewSections(),
		filterTextParts(),
		section("Properties and methods",
			api("NewDataView DataView MatchText",
				prop{"Text(field, get)", "A field of text: alphabetical order, a filter that looks for what was typed, and part of the search."},
				prop{"Number(field, get)", "A field with a whole number: order by value, and a filter with comparisons and ranges."},
				prop{"Compare(field, less)", "An order of your own for a field: a date, a status."},
				prop{"Match(field, match)", "A filter of your own for a field."},
				prop{"Filter(field)", "The signal with the text of the filter of a field."},
				prop{"Search()", "The signal with the text looked for in every field of text."},
				prop{"Sort() / Sorts()", "The order by one field, for `Sort`, and by several, for `SortMany`. They follow each other."},
				prop{"Page() / PageSize() / Pages()", "The page shown, how many rows a page has (0 is all of them) and how many pages there are."},
				prop{"Rows() / Filtered() / Count()", "The rows of the page, every row that passes the filters, and how many those are."},
				prop{"ClearFilters()", "Empties every filter and the search."},
			),
			api("ColumnFilters ColumnFooters SortMany FilterText FilterEl FilterSelect",
				prop{"ColumnFilters(grid, parts)", "A row of filters under the titles: a control for each column, by the ID of the column."},
				prop{"ColumnFooters(grid, parts)", "A row under the rows, for totals, by the ID of the column."},
				prop{"SortMany(grid, sorts)", "Sorting by several columns, with Shift."},
				prop{"FilterText(value, label)", "A small search box bound to a signal."},
				prop{"FilterSelect(value, label, all, options...)", "A small select bound to a signal; its first option does not filter."},
			),
		),
		section("Keyboard and accessibility",
			prose("A DataView has no screen of its own: what is reached with the keyboard are the controls bound to it, such as the filters, the titles that sort and the pager."),
		),
		section("Related components", related("grid", "remote", "virtual", "pagination")),
	)
}
