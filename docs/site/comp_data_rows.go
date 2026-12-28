//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

// What fits in a row of a list, shared by the pages of Table, DataGrid,
// DataView, VirtualList and RemoteView, and what only the page of Table
// shows.

// tableExample is an example whose live rows are not counted among the rows
// of the first examples of the page, with its code always in view.
func tableExample(id string, live ui.Component, src string) ui.Component {
	return ui.VBox(
		ui.Box(live).Class("doc-demo").Attr("data-testid", id),
		code(src),
	).Gap(8)
}

func tablePeople() []account {
	return []account{
		{1, "Ana Lima", "Team", "Porto", "ana@example.com", 42},
		{2, "Rui Costa", "Free", "Recife", "rui@example.com", 3},
		{3, "Lia Prado", "Enterprise", "Lisbon", "lia@example.com", 17},
	}
}

func tableKey(a account) int { return a.ID }

func tablePlan(a account) ui.Component {
	switch a.Plan {
	case "Enterprise":
		return ui.Badge(a.Plan).Variant(ui.Success).Dot()
	case "Team":
		return ui.Badge(a.Plan).Variant(ui.Info)
	}
	return ui.Badge(a.Plan)
}

// tableDropdown is the menu of the actions of a row.
func tableDropdown(name string) ui.Component {
	say := func(what string) func() { return func() { toasts.Info(what + " " + name) } }
	return ui.Dropdown(icons.MoreVertical(),
		ui.MenuItem("Open").OnClick(say("Open")),
		ui.MenuItem("Duplicate").OnClick(say("Duplicate")),
		ui.MenuSeparator(),
		ui.MenuItem("Remove").Variant(ui.Danger).OnClick(say("Remove")),
	).Label("Actions of " + name).AlignEnd()
}

// tableWho is the avatar and the name of a row, with a context menu.
func tableWho(a account) ui.Component {
	say := func(what string) func() { return func() { toasts.Info(what + " " + a.Name) } }
	return ui.ContextMenu("Menu of "+a.Name,
		ui.HBox(ui.Avatar(a.Name).Size(ui.Small), ui.Text(a.Name)).Gap(8).Align(ui.AlignCenter),
		ui.MenuItem("Open").OnClick(say("Open")),
		ui.MenuItem("Copy the address").OnClick(say("Copy the address of")),
	)
}

func tableButtons(a account) ui.Component {
	return ui.HBox(
		ui.Button("Open").Size(ui.Small).OnClick(func() { toasts.Info("Open " + a.Name) }),
		ui.IconButton(icons.Pencil()).Label("Edit "+a.Name).Size(ui.Small).Variant(ui.Ghost).OnClick(func() { toasts.Info("Edit " + a.Name) }),
		tableDropdown(a.Name),
	).Gap(4).Align(ui.AlignCenter).Justify(ui.JustifyEnd)
}

func tableRichColumns() []ui.Column[account] {
	return []ui.Column[account]{
		{Title: "Customer", Cell: tableWho},
		{Title: "Plan", Cell: tablePlan},
		{Title: "Actions", End: true, Cell: tableButtons},
	}
}

func tableGridColumns() []ui.GridColumn[account] {
	return []ui.GridColumn[account]{
		{ID: "name", Title: "Customer", Cell: tableWho},
		{ID: "plan", Title: "Plan", Cell: tablePlan},
		{ID: "actions", Title: "Actions", End: true, Cell: tableButtons},
	}
}

const tableRowSource = `
name := func(c Customer) ui.Component {
    return ui.ContextMenu("Menu of "+c.Name, // secondary button, long press, Shift+F10
        ui.HBox(ui.Avatar(c.Name).Size(ui.Small), ui.Text(c.Name)).Gap(8).Align(ui.AlignCenter),
        ui.MenuItem("Open").OnClick(func() { open(c) }),
        ui.MenuItem("Copy the address").OnClick(func() { copyAddress(c) }),
    )
}
plan := func(c Customer) ui.Component { return ui.Badge(c.Plan).Variant(ui.Success).Dot() }
actions := func(c Customer) ui.Component {
    return ui.HBox(
        ui.Button("Open").Size(ui.Small).OnClick(func() { open(c) }),
        ui.IconButton(icons.Pencil()).Label("Edit "+c.Name).Size(ui.Small).Variant(ui.Ghost),
        ui.Dropdown(icons.MoreVertical(),
            ui.MenuItem("Duplicate").OnClick(func() { duplicate(c) }),
            ui.MenuSeparator(),
            ui.MenuItem("Remove").Variant(ui.Danger).OnClick(func() { remove(c) }),
        ).Label("Actions of "+c.Name).AlignEnd(),
    ).Gap(4)
}
`

type tableState struct {
	sortable, busy, rows, actions bool
}

func tablePlayground() ui.Component {
	k := newKnobs()
	sortable := k.flag("Sortable headers", true)
	busy := k.flag("Busy", false)
	rows := k.flag("With rows", true)
	actions := k.flag("Actions column", true)
	sort := reactive.NewSignal(ui.SortBy{})
	return section("Playground",
		playground("table-play", k,
			func() tableState { return tableState{sortable.Get(), busy.Get(), rows.Get(), actions.Get()} },
			func(s tableState) ui.Component {
				return core.Func(func(ctx *core.Context) ui.Component {
					data := reactive.NewComputedFunc(ctx.Scope(), func() []account {
						if !s.rows {
							return nil
						}
						out := tablePeople()
						if by := sort.Get(); by.Field == "orders" {
							for i := 1; i < len(out); i++ {
								for j := i; j > 0 && (out[j].Orders < out[j-1].Orders) != by.Desc; j-- {
									out[j], out[j-1] = out[j-1], out[j]
								}
							}
						}
						return out
					}, nil, sort)
					orders := ui.Column[account]{Title: "Orders", End: true, Cell: func(a account) ui.Component { return ui.Text(strconv.Itoa(a.Orders)) }}
					if s.sortable {
						orders.Sort = "orders"
					}
					cols := []ui.Column[account]{{Title: "Customer", Cell: tableWho}, orders}
					if s.actions {
						cols = append(cols, ui.Column[account]{Title: "Actions", End: true, Cell: func(a account) ui.Component { return tableDropdown(a.Name) }})
					}
					table := ui.Table(data, tableKey, cols...).Caption("Customers, to try").
						Empty(ui.EmptyState("No customers", "There is nothing to show yet."))
					if s.sortable {
						table.Sort(sort)
					}
					if s.busy {
						table.Busy(reactive.NewSignal(true))
					}
					return table
				})
			},
			func(s tableState) string {
				return lines(
					"ui.Table(customers, key,",
					`    ui.Column[Customer]{Title: "Customer", Cell: name},`,
					`    ui.Column[Customer]{Title: "Orders", End: true, `+when(s.sortable, `Sort: "orders", `)+"Cell: orders},",
					when(s.actions, `    ui.Column[Customer]{Title: "Actions", End: true, Cell: actions},`),
					`).Caption("Customers, to try").`,
					when(s.sortable, "    Sort(sort). // you sort the rows"),
					when(s.busy, "    Busy(loading)."),
					`    Empty(ui.EmptyState("No customers", "There is nothing to show yet."))`,
					when(!s.rows, "customers.Set(nil)"),
				)
			}),
	)
}

func tableSections() ui.Component {
	rows := reactive.NewSignalFunc(tablePeople(), nil)
	none := reactive.NewSignalFunc([]account{}, nil)
	busy := reactive.NewSignal(true)
	text := func(get func(account) string) func(account) ui.Component {
		return func(a account) ui.Component { return ui.Text(get(a)) }
	}
	return sections(
		section("What fits in a row",
			tableExample("table-row", ui.Table(rows, tableKey, tableRichColumns()...).Caption("Customers with actions"),
				imported(tableRowSource+`
ui.Table(customers, key,
    ui.Column[Customer]{Title: "Customer", Cell: name},
    ui.Column[Customer]{Title: "Plan", Cell: plan},
    ui.Column[Customer]{Title: "Actions", End: true, Cell: actions},
).Caption("Customers with actions")`, "ui", "ui/icons")),
			prose("A cell is any component: an avatar, a badge, buttons, a menu. A table that does not fit scrolls sideways."),
		),
		section("Widths, alignment and class",
			tableExample("table-widths",
				ui.Table(rows, tableKey,
					ui.Column[account]{Title: "Customer", Width: "55%", Cell: text(func(a account) string { return a.Name })},
					ui.Column[account]{Title: "City", Cell: text(func(a account) string { return a.City })},
					ui.Column[account]{Title: "Orders", End: true, Width: "90px", Cell: text(func(a account) string { return strconv.Itoa(a.Orders) })},
				).Caption("Customers and their cities").Class("doc-wide"),
				`
ui.Table(customers, key,
    ui.Column[Customer]{Title: "Customer", Width: "55%", Cell: name},
    ui.Column[Customer]{Title: "City", Cell: city},
    ui.Column[Customer]{Title: "Orders", End: true, Width: "90px", Cell: orders},
).Caption("Customers and their cities").Class("doc-wide")`),
		),
		section("Loading and empty",
			tableExample("table-states",
				ui.VBox(
					ui.Table(rows, tableKey, tableRichColumns()[:2]...).Caption("Customers being loaded").Busy(busy),
					ui.HBox(ui.Button("Finish loading").Size(ui.Small).OnClick(func() { busy.Set(!busy.Get()) })),
					ui.Table(none, tableKey, tableRichColumns()[:2]...).Caption("No customers yet").
						Empty(ui.EmptyState("No customers", "Create the first one.", ui.Button("New customer").Size(ui.Small))),
				).Gap(12),
				`
ui.Table(customers, key, columns...).Caption("Customers being loaded").Busy(loading)

ui.Table(none, key, columns...).Caption("No customers yet").
    Empty(ui.EmptyState("No customers", "Create the first one.", ui.Button("New customer")))`),
		),
		tablePlayground(),
	)
}
