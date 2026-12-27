//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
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
		api("EditCell EditCellEl",
			prop{"EditCell(value, commit)", "The value shown and the function that stores a new one, or returns why it is not accepted."},
			prop{"Type(kind)", "The type of the field: `text` (the default), `number`, `date`."},
			prop{"Options(options...)", "A select instead of a field; the cell shows the label of the option."},
			prop{"Label(text)", "The name of the cell for assistive technology. Name the cell and its row."},
			prop{"End()", "Aligns the value and the field to the end edge, for numbers."},
		),
		api("CSV CSVWith DownloadCSV",
			prop{"CSV(rows, columns...)", "The rows as text separated by commas, with a first line of titles."},
			prop{"CSVWith(separator, rows, columns...)", "The same with another separator."},
			prop{"CSVColumn{Title, Value, Raw}", "A column: its title, the text of a row in it, and whether formulas are let through."},
			prop{"DownloadCSV(name, csv)", "Gives the text to the user as a UTF-8 file."},
			prop{"dom.Download(name, mime, content)", "Gives any text to the user as a file."},
		),
	)
}

// rowEditingSection shows a grid whose rows are edited whole, and gain new
// ones from the toolbar.
func rowEditingSection() ui.Component {
	entries := reactive.NewSignalFunc(ledger(6), func(a, b []ledgerEntry) bool { return false })
	cities := []ui.Option{{Value: "Lisbon", Label: "Lisbon"}, {Value: "Porto", Label: "Porto"},
		{Value: "Recife", Label: "Recife"}, {Value: "Curitiba", Label: "Curitiba"}, {Value: "Manaus", Label: "Manaus"}}

	grid := ui.DataGrid(entries, func(e ledgerEntry) int { return e.ID }, ledgerColumns()...).
		Caption("Ledger edited by the row").Striped().MinWidth(ui.Px(720))
	editor := ui.EditRows(grid, map[string]ui.RowField[ledgerEntry]{
		"account": {Value: func(e ledgerEntry) string { return e.Account }, Check: func(v string) string {
			if v == "" {
				return "An account is required"
			}
			return ""
		}},
		"city": {Value: func(e ledgerEntry) string { return e.City }, Options: cities},
		"amount": {Value: func(e ledgerEntry) string { return strconv.Itoa(e.Amount) }, Type: "number", Check: func(v string) string {
			if n, err := strconv.Atoi(v); err != nil || n < 0 {
				return "A whole number, zero or more"
			}
			return ""
		}},
	}, func(e ledgerEntry, values map[string]string, done func(problem string)) {
		// What only the place that stores the rows can tell.
		next := append([]ledgerEntry(nil), entries.Get()...)
		last := 0
		for _, other := range next {
			if other.ID != e.ID && other.Account == values["account"] {
				done("There is already an account with this name")
				return
			}
			last = max(last, other.ID)
		}
		e.Account, e.City = values["account"], values["city"]
		e.Amount, _ = strconv.Atoi(values["amount"])
		if e.ID == 0 { // a new row
			e.ID = last + 1
			next = append([]ledgerEntry{e}, next...)
		}
		for i := range next {
			if next[i].ID == e.ID {
				next[i] = e
			}
		}
		entries.Set(next)
		done("")
	})
	grid.Toolbar(ui.Button("New entry").Icon(icons.Plus()).Variant(ui.Primary).Size(ui.Small).
		OnClick(func() { editor.Add(ledgerEntry{City: "Lisbon"}) }))

	return section("Editing a whole row",
		example(
			ui.Box(grid).Attr("data-testid", "rowedit-demo"),
			`
grid := ui.DataGrid(entries, key, columns...)

editor := ui.EditRows(grid, map[string]ui.RowField[Entry]{
    "account": {Value: func(e Entry) string { return e.Account }, Check: required},
    "city":    {Value: func(e Entry) string { return e.City }, Options: cities},
    "amount":  {Value: func(e Entry) string { return strconv.Itoa(e.Amount) }, Type: "number", Check: wholeNumber},
}, func(e Entry, values map[string]string, done func(problem string)) {
    if taken(values["account"]) {
        done("There is already an account with this name") // shown under the row
        return
    }
    store(e, values) // changes the rows the grid shows; e.ID is 0 for a new row
    done("")
})
grid.Toolbar(ui.Button("New entry").OnClick(func() { editor.Add(Entry{City: "Lisbon"}) }))`),
		prose("`ui.EditRows` gives the grid a column of buttons at its end. The pencil of a row puts a field in each column that has one in the map, by the ID of the column, and gives place to the buttons that save and cancel; Enter in a field saves as well, and Escape gives up. One row is edited at a time. `Add` opens a new row at the top, with the values it is given, which is how a button of the toolbar adds one."),
		list(
			"`Check` returns why a value is not accepted, or an empty text. Every field is checked before the row is saved, and what is wrong is shown under each one.",
			"The function that saves receives the row as it was and the values typed, by the ID of their columns. It calls `done` with an empty text when they are stored, which ends the editing, or with what went wrong, which is shown under the row while it stays open. It may call `done` later, when a server answers: the buttons wait until then.",
			"Storing is the application's part: it changes the rows it gives the grid, and the row is drawn again. A new row comes as the value given to `Add`, so its empty key tells it apart.",
			"`EditCell` is the other way, for a value that is stored the moment it is typed. A grid can have either.",
		),
		props("RowField",
			prop{"Value", "The text the field starts with, for a row."},
			prop{"Type", "The type of the field: `text` (the default), `number`, `date`."},
			prop{"Options", "A select instead of a field."},
			prop{"Check", "Returns why a value is not accepted, or an empty text."},
		),
		api("EditRows RowEditor",
			prop{"EditRows(grid, fields, save)", "Makes the rows of the grid editable in place and returns the editor."},
			prop{"Add(blank)", "Opens a new row at the top, with the values of `blank`."},
			prop{"Edit(row) / Save() / Cancel()", "What the buttons of a row do, for a shortcut or a button of your own."},
			prop{"Editing()", "Whether a row is being edited or added."},
		),
	)
}
