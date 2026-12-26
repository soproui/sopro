package ui_test

import (
	"strings"
	"testing"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

type gridRow struct {
	ID   int
	Name string
	City string
}

func gridRows(ids ...int) []gridRow {
	out := make([]gridRow, len(ids))
	for i, id := range ids {
		out[i] = gridRow{id, "Name " + string(rune('A'+id)), "City " + string(rune('A'+id))}
	}
	return out
}

func gridCols() []ui.GridColumn[gridRow] {
	return []ui.GridColumn[gridRow]{
		{ID: "actions", Title: "Actions", Pin: ui.PinEnd, Width: "90px", Locked: true,
			Cell: func(r gridRow) core.Component { return ui.Button("Edit") }},
		{ID: "city", Title: "City", Cell: func(r gridRow) core.Component { return ui.Text(r.City) }},
		{ID: "name", Title: "Name", Pin: ui.PinStart, Width: "200px", Locked: true, Sort: "name",
			Cell: func(r gridRow) core.Component { return ui.Text(r.Name) }},
		{ID: "notes", Title: "Notes", Hidden: true, Cell: func(r gridRow) core.Component { return ui.Text("note") }},
	}
}

func headers(n dom.Node) string {
	var out []string
	for _, th := range n.ByClass("sopro-datagrid")[0].ChildNodes()[0].ChildNodes()[0].ChildNodes() {
		out = append(out, th.Text())
	}
	return strings.Join(out, "|")
}

func TestDataGridPinningAndColumns(t *testing.T) {
	rows := reactive.NewSignalFunc(gridRows(1, 2), nil)
	sel := ui.NewSelection[int]()
	sort := reactive.NewSignal(ui.SortBy{})
	grid := ui.DataGrid(rows, func(r gridRow) int { return r.ID }, gridCols()...).
		Selection(sel).Sort(sort).Caption("Customers").MinWidth(ui.Px(900))
	n := render(t, ui.Box(grid, grid.ColumnChooser("Columns")))

	// Start pins first, end pins last, hidden columns out.
	if got := headers(n); got != "|Name|City|Actions" {
		t.Fatalf("headers = %q", got)
	}
	table := first(t, n, "sopro-datagrid")
	ths := table.ChildNodes()[0].ChildNodes()[0].ChildNodes()
	if !ths[0].HasClass("sopro-cell--pin") || !ths[1].HasClass("sopro-cell--pin-start") ||
		!strings.Contains(ths[1].HTML()+ths[1].Attr("style"), "44px") || !ths[3].HasClass("sopro-cell--pin-end") {
		t.Fatalf("pinned headers: %s", table.ChildNodes()[0].HTML())
	}
	if table.Attr("aria-label") != "Customers" || ths[1].Attr("aria-sort") != "none" {
		t.Fatalf("caption and sort: %s", table.ChildNodes()[0].HTML())
	}
	first(t, ths[1], "sopro-sort").Click()
	if sort.Get() != (ui.SortBy{Field: "name"}) {
		t.Fatalf("sort = %+v", sort.Get())
	}

	// The chooser lists what can be hidden and rebuilds the table.
	sel.Set(true, 1)
	first(t, n, "sopro-popover-trigger").Click()
	boxes := first(t, n, "sopro-column-chooser").ByClass("sopro-checkbox")
	if len(boxes) != 2 || !boxes[0].BoolProp("checked") || boxes[1].BoolProp("checked") {
		t.Fatalf("chooser: %s", first(t, n, "sopro-column-chooser").HTML())
	}
	boxes[1].Dispatch("change", dom.Event{TargetChecked: true})
	boxes[0].Dispatch("change", dom.Event{TargetChecked: false})
	if got := headers(n); got != "|Name|Notes|Actions" || grid.HiddenColumns().Get() != "city" {
		t.Fatalf("after the chooser: headers = %q, hidden = %q", got, grid.HiddenColumns().Get())
	}
	if !first(t, n, "sopro-datagrid-row").HasClass("is-selected") {
		t.Fatal("selection survives a change of columns")
	}
	grid.HiddenColumns().Set("")
	if got := headers(n); got != "|Name|City|Notes|Actions" {
		t.Fatalf("restored: %q", got)
	}
}

func TestDataGridCardsAlways(t *testing.T) {
	rows := reactive.NewSignalFunc(gridRows(1), nil)
	n := render(t, ui.DataGrid(rows, func(r gridRow) int { return r.ID }, gridCols()...).CardsAlways())
	n = first(t, n, "sopro-datagrid-wrap")
	if !n.HasClass("sopro-datagrid--cards") || !n.HasClass("is-cards") {
		t.Fatalf("cards at every width: %s", n.HTML())
	}
}

func TestDataGridSelection(t *testing.T) {
	rows := reactive.NewSignalFunc(gridRows(1, 2, 3), nil)
	sel := ui.NewSelection[int]()
	n := render(t, ui.Box(
		ui.DataGrid(rows, func(r gridRow) int { return r.ID }, gridCols()...).Selection(sel).
			SelectionLabels("Select all customers", func(r gridRow) string { return "Select " + r.Name }),
		ui.SelectionBar(sel, func(n int) string { return string(rune('0'+n)) + " selected" }, ui.Button("Delete")),
	))
	boxes := func() []dom.Node { return first(t, n, "sopro-datagrid").ByClass("sopro-checkbox") }
	all := boxes()[0]
	bar := first(t, n, "sopro-selection-bar")
	if all.Attr("aria-label") != "Select all customers" || boxes()[1].Attr("aria-label") != "Select Name B" || bar.Text() != "" {
		t.Fatalf("labels and empty bar: %s", n.HTML())
	}
	boxes()[1].Dispatch("change", dom.Event{TargetChecked: true})
	if !sel.Has(1) || all.BoolProp("checked") || !all.BoolProp("indeterminate") || bar.Text() != "1 selectedDelete" {
		t.Fatalf("one row: checked = %v, indeterminate = %v, bar = %q", all.BoolProp("checked"), all.BoolProp("indeterminate"), bar.Text())
	}
	all.Dispatch("change", dom.Event{TargetChecked: true})
	if sel.Count().Get() != 3 || !all.BoolProp("checked") || all.BoolProp("indeterminate") {
		t.Fatalf("select all: count = %d", sel.Count().Get())
	}
	// Another page: the selection is kept, the header reflects this page.
	rows.Set(gridRows(4, 5))
	if sel.Count().Get() != 3 || all.BoolProp("checked") || boxes()[1].BoolProp("checked") {
		t.Fatal("rows of another page are not selected, earlier ones stay")
	}
	rows.Set(gridRows(1, 4))
	if !boxes()[1].BoolProp("checked") || !all.BoolProp("indeterminate") {
		t.Fatal("a selected row is checked when it comes back")
	}
	all.Dispatch("change", dom.Event{TargetChecked: false})
	if got := sel.Keys(); len(got) != 2 || got[0] != 2 || got[1] != 3 {
		t.Fatalf("deselecting the page keeps the rest: %v", got)
	}
	sel.Clear()
	if bar.Text() != "" || sel.Count().Get() != 0 {
		t.Fatal("Clear empties the selection")
	}
}

func TestDataGridDetailCardsAndEmpty(t *testing.T) {
	rows := reactive.NewSignalFunc(gridRows(1, 2), nil)
	builds := 0
	n := render(t, ui.DataGrid(rows, func(r gridRow) int { return r.ID }, gridCols()...).
		Detail(func(r gridRow) core.Component {
			builds++
			inner := reactive.NewSignalFunc(gridRows(7), nil)
			return ui.DataGrid(inner, func(r gridRow) int { return r.ID }, gridCols()[1])
		}).DetailLabel("Show orders").Cards().Empty(ui.Text("Nothing here")))
	n = first(t, n, "sopro-datagrid-wrap")
	if !n.HasClass("sopro-datagrid--cards") || n.HasClass("is-cards") {
		t.Fatalf("cards class on a wide viewport: %s", n.HTML())
	}
	dom.SetMedia(ui.MediaBelow(ui.MD), true)
	if !n.HasClass("is-cards") {
		t.Fatalf("cards on a narrow viewport: %s", n.HTML())
	}
	dom.SetMedia(ui.MediaBelow(ui.MD), false)
	bodies := n.ByClass("sopro-datagrid-row")
	expand := first(t, bodies[0], "sopro-datagrid-expand")
	if len(bodies) != 2 || expand.Attr("aria-expanded") != "false" || expand.Attr("aria-label") != "Show orders" || builds != 0 {
		t.Fatalf("collapsed rows: %s", n.HTML())
	}
	cells := bodies[0].ChildNodes()[0].ChildNodes()
	if cells[1].Attr("data-label") != "Name" || cells[1].Attr("role") != "cell" || bodies[0].Attr("role") != "rowgroup" {
		t.Fatalf("card labels and roles: %s", bodies[0].HTML())
	}
	expand.Click()
	detail := bodies[0].ByClass("sopro-datagrid-detail")
	if expand.Attr("aria-expanded") != "true" || !bodies[0].HasClass("is-expanded") || len(detail) != 1 ||
		detail[0].ChildNodes()[0].Attr("colspan") != "4" || len(detail[0].ByClass("sopro-datagrid-detail-box")) != 1 || len(detail[0].ByClass("sopro-datagrid")) != 1 || builds != 1 {
		t.Fatalf("expanded row: builds = %d, %s", builds, bodies[0].HTML())
	}
	// The expansion follows the row through a reorder and a change of value.
	rows.Set([]gridRow{{2, "Name C", "City C"}, {1, "Renamed", "City B"}})
	bodies = n.ByClass("sopro-datagrid-row")
	if !bodies[1].HasClass("is-expanded") || bodies[0].HasClass("is-expanded") {
		t.Fatalf("expansion after reorder: %s", n.HTML())
	}
	rows.Set(nil)
	if first(t, n, "sopro-table-empty").Text() != "Nothing here" {
		t.Fatalf("empty state: %s", n.HTML())
	}
}
