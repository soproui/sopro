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

func ledgerColumns() []ui.GridColumn[ledgerEntry] {
	return []ui.GridColumn[ledgerEntry]{
		{ID: "entry", Title: "Entry", Width: "90px", Cell: func(e ledgerEntry) ui.Component { return ui.Text("#" + strconv.Itoa(e.ID)) }},
		{ID: "account", Title: "Account", Sort: "account", Cell: func(e ledgerEntry) ui.Component { return ui.Text(e.Account) }},
		{ID: "city", Title: "City", Sort: "city", Width: "170px", Cell: func(e ledgerEntry) ui.Component { return ui.Text(e.City) }},
		{ID: "amount", Title: "Amount", Sort: "amount", Width: "150px", End: true, Cell: func(e ledgerEntry) ui.Component { return ui.Text(strconv.Itoa(e.Amount)) }},
	}
}

// ledgerParts returns the filters and the totals of a grid of the ledger.
func ledgerParts(v *ui.DataView[ledgerEntry]) (filters, footers ui.ColumnParts) {
	sum := reactive.NewComputed(nil, func() string {
		total := 0
		for _, e := range v.Filtered().Get() {
			total += e.Amount
		}
		return strconv.Itoa(total)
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
	per := reactive.NewSignal("8")
	per.Subscribe(func() {
		n, _ := strconv.Atoi(per.Get())
		paged.PageSize().Set(n)
	})
	filters, footers := ledgerParts(paged)
	grid := ui.DataGrid(paged.Rows(), func(e ledgerEntry) int { return e.ID }, ledgerColumns()...).
		Caption("Ledger").Cards().Empty(ui.Text("No entry passes the filters.").Muted())
	ui.ColumnFilters(grid, filters)
	ui.ColumnFooters(grid, footers)
	ui.SortMany(grid, paged.Sorts())

	// Virtual rows.
	long := ledgerView(reactive.NewSignalFunc(ledger(20000), never))
	longFilters, longFooters := ledgerParts(long)
	longGrid := ui.DataGrid(long.Filtered(), func(e ledgerEntry) int { return e.ID }, ledgerColumns()...).Caption("Long ledger")
	ui.ColumnFilters(longGrid, longFilters)
	ui.ColumnFooters(longGrid, longFooters)
	ui.SortMany(longGrid, long.Sorts())
	ui.ResizeColumns(longGrid, nil)
	ui.ReorderColumns(longGrid, nil)

	return page("Filters and totals",
		"A DataView filters, sorts and pages the rows an application already has, and the grid shows the filters under its titles and the totals under its rows.",
		section("Filters, several orders, pages and totals",
			example(
				ui.VBox(
					ui.HBox(
						ui.Box(ui.FilterText(paged.Search(), "Search account or city")).Width(ui.Px(240)),
						ui.Box(ui.FilterSelect(per, "Rows a page", "Every row",
							ui.Option{Value: "8", Label: "8 a page"}, ui.Option{Value: "25", Label: "25 a page"})).Width(ui.Px(130)),
						ui.Button("Clear").Size(ui.Small).OnClick(paged.ClearFilters),
						ui.Spacer(),
						ui.Pagination(paged.Page(), paged.Pages()),
					).Gap(8).Align(ui.AlignCenter).Wrap(),
					grid,
				).Gap(10).Attr("data-testid", "dataview-demo"),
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

ui.VBox(
    ui.HBox(ui.FilterText(view.Search(), "Search"), ui.Pagination(view.Page(), view.Pages())),
    grid,
)`),
			prose("The view is described once, a field at a time, and then driven by signals: `Filter(field)` is the text of a filter, `Search()` the text looked for in every field of text, `Sorts()` the order and `Page()` the page. `Rows()` is the page to show; `Filtered()` is every row that passes the filters, which is what a total is computed from."),
			list(
				"A click on a title sorts by that column alone. A click with Shift adds the column to the order, or reverses it, and each title then shows its place.",
				"A filter of text keeps what contains the text, whatever the case and the accents. A filter of a number takes `120`, `>100`, `>=100`, `<50`, `<=50` or `100..200`.",
				"A new filter, search or order goes back to the first page.",
				"When the rows are on a server, the server filters: bind the same controls to signals of your own and load with them. A DataView is for rows that are all in memory.",
			),
			props("DataView",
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
			props("Functions for a grid",
				prop{"ui.ColumnFilters(grid, parts)", "A row of filters under the titles: a control for each column, by the ID of the column."},
				prop{"ui.ColumnFooters(grid, parts)", "A row under the rows, for totals, by the ID of the column."},
				prop{"ui.SortMany(grid, sorts)", "Sorting by several columns, with Shift."},
				prop{"ui.FilterText(value, label)", "A small search box bound to a signal."},
				prop{"ui.FilterSelect(value, label, all, options...)", "A small select bound to a signal; its first option does not filter."},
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
	)
}
