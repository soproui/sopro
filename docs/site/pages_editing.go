//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

// editingSection shows a grid whose cells are edited in place and whose
// rows are exported as CSV.
func editingSection() ui.Component {
	entries := reactive.NewSignalFunc(ledger(12), func(a, b []ledgerEntry) bool { return false })
	view := ledgerView(entries)
	exported := reactive.NewSignal("")

	// change stores one entry with a field changed.
	change := func(id int, set func(e *ledgerEntry)) {
		next := append([]ledgerEntry(nil), entries.Get()...)
		for i := range next {
			if next[i].ID == id {
				set(&next[i])
			}
		}
		entries.Set(next)
	}
	cities := []ui.Option{{Value: "Lisbon", Label: "Lisbon"}, {Value: "Porto", Label: "Porto"},
		{Value: "Recife", Label: "Recife"}, {Value: "Curitiba", Label: "Curitiba"}, {Value: "Manaus", Label: "Manaus"}}
	of := func(what string, e ledgerEntry) string { return what + " of entry " + strconv.Itoa(e.ID) }

	cols := ledgerColumns()
	cols[1].Cell = func(e ledgerEntry) ui.Component {
		return ui.EditCell(e.Account, func(v string) string {
			if v == "" {
				return "An account is required"
			}
			change(e.ID, func(e *ledgerEntry) { e.Account = v })
			return ""
		}).Label(of("Account", e))
	}
	cols[2].Cell = func(e ledgerEntry) ui.Component {
		return ui.EditCell(e.City, func(v string) string {
			change(e.ID, func(e *ledgerEntry) { e.City = v })
			return ""
		}).Options(cities...).Label(of("City", e))
	}
	cols[3].Cell = func(e ledgerEntry) ui.Component {
		return ui.EditCell(strconv.Itoa(e.Amount), func(v string) string {
			n, err := strconv.Atoi(v)
			if err != nil || n < 0 {
				return "A whole number, zero or more"
			}
			change(e.ID, func(e *ledgerEntry) { e.Amount = n })
			return ""
		}).Type("number").End().Label(of("Amount", e))
	}
	filters, footers := ledgerParts(view)
	grid := ui.DataGrid(view.Filtered(), func(e ledgerEntry) int { return e.ID }, cols...).Caption("Editable ledger")
	ui.ColumnFilters(grid, filters)
	ui.ColumnFooters(grid, footers)
	ui.SortMany(grid, view.Sorts())

	export := func() {
		rows := view.Filtered().Get()
		ui.DownloadCSV("ledger.csv", ui.CSV(rows,
			ui.CSVColumn[ledgerEntry]{Title: "Entry", Value: func(e ledgerEntry) string { return strconv.Itoa(e.ID) }},
			ui.CSVColumn[ledgerEntry]{Title: "Account", Value: func(e ledgerEntry) string { return e.Account }},
			ui.CSVColumn[ledgerEntry]{Title: "City", Value: func(e ledgerEntry) string { return e.City }},
			ui.CSVColumn[ledgerEntry]{Title: "Amount", Value: func(e ledgerEntry) string { return strconv.Itoa(e.Amount) }},
		))
		exported.Set("Exported " + strconv.Itoa(len(rows)) + " rows to ledger.csv")
	}

	return section("Editing cells and exporting",
		example(
			ui.VBox(
				ui.HBox(
					ui.Button("Export CSV").Size(ui.Small).OnClick(export),
					ui.TextValue[string](exported).Muted().Attr("data-testid", "editing-exported"),
				).Gap(12).Align(ui.AlignCenter).Wrap(),
				grid,
			).Gap(10).Attr("data-testid", "editing-demo"),
			`
amount := func(e Entry) ui.Component {
    return ui.EditCell(strconv.Itoa(e.Amount), func(v string) string {
        n, err := strconv.Atoi(v)
        if err != nil || n < 0 {
            return "A whole number, zero or more" // shown under the field
        }
        store(e.ID, n) // changes the rows the grid shows
        return ""
    }).Type("number").End().Label("Amount of entry " + strconv.Itoa(e.ID))
}
grid := ui.DataGrid(view.Filtered(), key,
    ui.GridColumn[Entry]{ID: "amount", Title: "Amount", End: true, Cell: amount}, ...)

ui.Button("Export CSV").OnClick(func() {
    ui.DownloadCSV("ledger.csv", ui.CSV(view.Filtered().Get(), // every row that passes the filters
        ui.CSVColumn[Entry]{Title: "Account", Value: func(e Entry) string { return e.Account }},
        ui.CSVColumn[Entry]{Title: "Amount", Value: func(e Entry) string { return strconv.Itoa(e.Amount) }},
    ))
})`),
		prose("An `EditCell` is a component for the `Cell` of a column: the grid does not know about it, so it works in a `Table` too. A click, Enter, Space or F2 on the value opens a field in its place. Enter, or leaving the field, stores what was typed; Escape gives up."),
		list(
			"The function given to `EditCell` stores the value and returns an empty text, or returns why the value is not accepted. Storing changes the rows the application gives the grid: the row is drawn again, the totals follow and the filters apply to the new value.",
			"`CSV` takes the rows to export, not the ones on screen: with a `DataView`, `Filtered()` is every row that passes the filters, in the order shown.",
			"A value that a spreadsheet would run as a formula, one that starts with `=`, `+`, `-` or `@`, is written with an apostrophe before it, so what a user typed cannot become a formula in the file of another. Numbers with a sign are left alone. `Raw: true` in a column writes its values as they are, for formulas the application itself builds.",
			"`CSVWith(\";\", ...)` uses another separator, which is what a spreadsheet expects where the comma is the decimal separator.",
			"A value that starts with `=`, `+`, `-` or `@` is exported as it is, and a spreadsheet may read it as a formula. Clean in `Value` what comes from people you do not trust.",
		),
		props("EditCell",
			prop{"ui.EditCell(value, commit)", "The value shown and the function that stores a new one, or returns why it is not accepted."},
			prop{"Type(kind)", "The type of the field: `text` (the default), `number`, `date`."},
			prop{"Options(options...)", "A select instead of a field; the cell shows the label of the option."},
			prop{"Label(text)", "The name of the cell for assistive technology. Name the cell and its row."},
			prop{"End()", "Aligns the value and the field to the end edge, for numbers."},
		),
		props("CSV",
			prop{"ui.CSV(rows, columns...)", "The rows as text separated by commas, with a first line of titles."},
			prop{"ui.CSVWith(separator, rows, columns...)", "The same with another separator."},
			prop{"CSVColumn{Title, Value, Raw}", "A column: its title, the text of a row in it, and whether formulas are let through."},
			prop{"ui.DownloadCSV(name, csv)", "Gives the text to the user as a UTF-8 file."},
			prop{"dom.Download(name, mime, content)", "Gives any text to the user as a file."},
		),
	)
}
