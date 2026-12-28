//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

type ledgerEntry struct {
	ID      int
	Account string
	City    string
	Amount  int
}

func ledger(n int) []ledgerEntry {
	accounts := []string{"Amber Supplies", "Birch & Sons", "Cedar Logistics", "Delta Foods", "Ember Tools", "Fjord Marine", "Grove Paper"}
	cities := []string{"Lisbon", "Porto", "Recife", "Curitiba", "Manaus"}
	out := make([]ledgerEntry, n)
	for i := range out {
		out[i] = ledgerEntry{i + 1, accounts[i%len(accounts)] + " " + strconv.Itoa(i+1), cities[i%len(cities)], (i*37)%5000 + 100}
	}
	return out
}

func virtualPage() ui.Component {
	never := func(a, b []ledgerEntry) bool { return false }

	// The list.
	entries := reactive.NewSignalFunc(ledger(10000), never)
	goTo := reactive.NewSignal(-1)
	jump := func(label string, at int) ui.Component {
		return ui.Button(label).Size(ui.Small).OnClick(func() {
			goTo.Set(-1) // so that asking for the same place twice scrolls twice
			goTo.Set(at)
		})
	}

	// The grid.
	rows := reactive.NewSignalFunc(ledger(20000), never)
	selection := ui.NewSelection[int]()
	reverse := func() {
		list := append([]ledgerEntry(nil), rows.Get()...)
		for i, j := 0, len(list)-1; i < j; i, j = i+1, j-1 {
			list[i], list[j] = list[j], list[i]
		}
		rows.Set(list)
	}

	return component("VirtualList",
		"Ten thousand rows cost what thirty do: only the rows in view exist, and the scroll bar is the one of the whole list.",
		section("Basic usage",
			example(
				ui.VBox(
					ui.HBox(jump("Top", 0), jump("Entry 5,000", 4999), jump("End", 9999)).Gap(8),
					ui.VirtualList(entries, func(e ledgerEntry) int { return e.ID }, 36, func(e ledgerEntry) ui.Component {
						return ui.HBox(
							ui.Text("#"+strconv.Itoa(e.ID)).Muted(), ui.Text(e.Account), ui.Spacer(), ui.Text(e.City).Muted(),
						).Gap(12).Align(ui.AlignCenter).Height(ui.Px(36)).Class("doc-row")
					}).Height(ui.Px(288)).Label("Ledger").ScrollTo(goTo).Class("doc-list"),
				).Gap(10).Attr("data-testid", "virtual-list"),
				`
package main

import (
    "github.com/soproui/sopro/reactive"
    "github.com/soproui/sopro/ui"
)

type Entry struct {
    ID            int
    Account, City string
}

func Ledger() ui.Component {
    entries := reactive.NewSignalFunc(load(), nil) // 10,000 of them
    goTo := reactive.NewSignal(-1)                 // the position to bring to the top
    jump := func(label string, at int) ui.Component {
        return ui.Button(label).Size(ui.Small).OnClick(func() {
            goTo.Set(-1) // so that asking for the same place twice scrolls twice
            goTo.Set(at)
        })
    }
    return ui.VBox(
        ui.HBox(jump("Top", 0), jump("Entry 5,000", 4999), jump("End", 9999)).Gap(8),
        ui.VirtualList(entries, func(e Entry) int { return e.ID }, 36, func(e Entry) ui.Component {
            return ui.HBox(ui.Text(e.Account), ui.Spacer(), ui.Text(e.City)).Height(ui.Px(36))
        }).Height(ui.Px(288)).Label("Ledger").ScrollTo(goTo),
    ).Gap(10)
}`),
			prose("Every row has the same height, the third argument, in pixels: that is what lets the list know where any row is without building it. A row that scrolls out of view is unmounted, and with it what was typed or focused in it, so what must last belongs in the items."),
		),
		section("A data grid with virtual rows",
			example(
				ui.VBox(
					ui.HBox(
						ui.Button("Reverse the order").Size(ui.Small).OnClick(reverse),
						ui.TextFunc[int](selection.Count(), func(n int) string { return strconv.Itoa(n) + " selected" }).Muted(),
					).Gap(12).Align(ui.AlignCenter),
					ui.VirtualRows(ui.DataGrid(rows, func(e ledgerEntry) int { return e.ID },
						ui.GridColumn[ledgerEntry]{Title: "Entry", Width: "90px", Pin: ui.PinStart, Cell: func(e ledgerEntry) ui.Component { return ui.Text("#" + strconv.Itoa(e.ID)) }},
						ui.GridColumn[ledgerEntry]{Title: "Account", Cell: func(e ledgerEntry) ui.Component { return ui.Text(e.Account) }},
						ui.GridColumn[ledgerEntry]{Title: "City", Cell: func(e ledgerEntry) ui.Component { return ui.Text(e.City) }},
						ui.GridColumn[ledgerEntry]{Title: "Amount", End: true, Cell: func(e ledgerEntry) ui.Component { return ui.Text(strconv.Itoa(e.Amount)) }},
					).Selection(selection).Caption("Ledger"), 40, ui.Px(360)),
				).Gap(10).Attr("data-testid", "virtual-grid"),
				`
grid := ui.DataGrid(rows, key, columns...).Selection(selection) // 20,000 rows

ui.VirtualRows(grid, 40, ui.Px(360)) // rows of 40px in a box of at most 360px`),
			prose("`VirtualRows` takes a grid, the height of a row and the most the grid may be tall, and returns the grid. The grid scrolls inside that box with its header always in view; pinned columns, hidden columns, sorting and selection work as before, and “select all” selects every row, not only the ones that exist. Text that does not fit a cell is cut with an ellipsis."),
			list(
				"A grid with virtual rows does not expand rows (`Detail`) and does not turn into cards (`Cards`): both give rows heights of their own.",
				"Assistive technology is told the real size: `aria-rowcount` on the table and `aria-rowindex` on each row.",
				"It is a function and not a method of the grid so that a grid without virtual rows does not pay for them.",
				"Measured in Chrome: 10,000 rows mount in under 10 ms, where 1,000 ordinary rows take about 300.",
			),
		),
		virtualSections(),
		section("Properties and methods",
			api("VirtualList VirtualEl VirtualRows",
				prop{"Height(l)", "The height of the box, 320 pixels by default."},
				prop{"Overscan(rows)", "How many rows exist beyond each end of what is in view. The default is 6."},
				prop{"ScrollTo(index)", "A signal with a position: the item there is brought to the top whenever it changes."},
				prop{"Empty(c)", "What is shown when there are no items."},
				prop{"Label(text)", "The accessible name of the list."},
			),
		),
		section("Keyboard and accessibility",
			prose("The box is a list named by `Label` that takes the focus and scrolls with the keyboard. Each item says its position and the size of the list. A row that leaves the view is unmounted, and the focus inside it is lost."),
		),
		section("Related components", related("grid", "dataview", "remote")),
	)
}
