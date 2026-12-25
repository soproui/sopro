//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

// columnsSection shows a grid whose columns the user resizes and moves.
func columnsSection() ui.Component {
	rows := reactive.NewSignalFunc(ledger(6), func(a, b []ledgerEntry) bool { return false })
	widths, order := reactive.NewSignal(""), reactive.NewSignal("")
	cols := ledgerColumns()
	cols[0].Pin = ui.PinStart
	for i := range cols {
		cols[i].Sort = ""
	}
	grid := ui.DataGrid(rows, func(e ledgerEntry) int { return e.ID }, cols...).Caption("Ledger")
	ui.ResizeColumns(grid, widths)
	ui.ReorderColumns(grid, order)
	or := func(empty string) func(string) string {
		return func(s string) string {
			if s == "" {
				return empty
			}
			return s
		}
	}
	return section("Columns the user resizes and moves",
		example(
			ui.VBox(
				grid,
				ui.HBox(
					ui.Button("Reset").Size(ui.Small).OnClick(func() {
						widths.Set("")
						order.Set("")
					}),
					ui.TextFunc[string](widths, or("widths: as declared")).Muted().Attr("data-testid", "columns-widths"),
					ui.TextFunc[string](order, or("order: as declared")).Muted().Attr("data-testid", "columns-order"),
				).Gap(12).Align(ui.AlignCenter).Wrap(),
			).Gap(10).Attr("data-testid", "columns-demo"),
			`
widths, order := reactive.NewSignal(""), reactive.NewSignal("") // or what was saved

grid := ui.DataGrid(rows, key, columns...)
ui.ResizeColumns(grid, widths) // "account:240,city:120"
ui.ReorderColumns(grid, order) // "entry,city,account,amount"`),
		prose("Drag the bar at the end of a title to change the width of its column, and a title onto another to move it. With the keyboard, the bar takes the left and right arrows, and a title that has focus moves with Alt and the arrows. A pinned column moves among the ones pinned to its side."),
		list(
			"Both signals hold text an application can save as it is and set again: the widths as `id:pixels` and the order as IDs, separated by commas. An empty text is the columns as they were declared.",
			"After the first change of width every column has a width in pixels and the table is as wide as their sum: it scrolls sideways when that is more than the space it has. Text that does not fit a cell is cut with an ellipsis.",
			"Columns need an `ID`, or a title that does not change, to be remembered.",
		),
	)
}
