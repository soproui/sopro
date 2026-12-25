package ui_test

import (
	"strings"
	"testing"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func colsGrid() *ui.GridEl[gridRow, int] {
	text := func(get func(gridRow) string) func(gridRow) core.Component {
		return func(r gridRow) core.Component { return ui.Text(get(r)) }
	}
	sort := reactive.NewSignal(ui.SortBy{})
	return ui.DataGrid(reactive.NewSignalFunc(gridRows(1, 2), nil), func(r gridRow) int { return r.ID },
		ui.GridColumn[gridRow]{ID: "id", Title: "ID", Pin: ui.PinStart, Width: "80px", Cell: text(func(r gridRow) string { return "#" })},
		ui.GridColumn[gridRow]{ID: "name", Title: "Name", Sort: "name", Cell: text(func(r gridRow) string { return r.Name })},
		ui.GridColumn[gridRow]{ID: "city", Title: "City", Cell: text(func(r gridRow) string { return r.City })},
		ui.GridColumn[gridRow]{ID: "notes", Title: "Notes", Cell: text(func(r gridRow) string { return "note" })},
	).Sort(sort).Selection(ui.NewSelection[int]())
}

// headCells returns the titles of the grid on screen, and lays them out
// one after the other, each 100 pixels wide.
func headCells(n dom.Node) []dom.Node {
	cells := n.ByClass("sopro-datagrid")[0].ChildNodes()[0].ChildNodes()[0].ChildNodes()
	for i, c := range cells {
		c.SetBox(i*100, 0, 100, 40)
	}
	return cells
}

func TestResizeColumns(t *testing.T) {
	widths := reactive.NewSignal("")
	n := render(t, ui.ResizeColumns(colsGrid(), widths))
	cells := headCells(n)
	table := first(t, n, "sopro-datagrid")
	grips := n.ByClass("sopro-col-resize")
	if len(grips) != 4 || len(cells[0].ByClass("sopro-col-resize")) != 0 {
		t.Fatalf("%d bars, want one for each column of the application and none for the checkboxes", len(grips))
	}
	if g := grips[1]; g.Attr("role") != "separator" || g.Attr("aria-label") != "Resize: Name" || g.Attr("tabindex") != "0" || g.Attr("aria-orientation") != "vertical" {
		t.Fatalf("bar = %s", g.HTML())
	}
	if strings.Contains(styleOf(table), "width") {
		t.Fatalf("the table has a width before any change: %s", styleOf(table))
	}

	// Dragging the bar of Name 30 pixels: every column gets the width it
	// has, Name 30 more, and the table their sum with the checkboxes.
	grips[1].Dispatch("pointerdown", dom.Event{X: 300})
	dom.Root().Dispatch("pointermove", dom.Event{X: 330})
	if got := widths.Get(); got != "id:100,name:130,city:100,notes:100" {
		t.Fatalf("widths = %q", got)
	}
	if !strings.Contains(styleOf(cells[2]), "width: 130px") || !strings.Contains(styleOf(cells[1]), "width: 100px") {
		t.Fatalf("titles: %s | %s", styleOf(cells[1]), styleOf(cells[2]))
	}
	if !strings.Contains(styleOf(table), "width: 530px") || !strings.Contains(styleOf(table), "min-width: 0") {
		t.Fatalf("table: %s", styleOf(table))
	}
	if grips[1].Attr("aria-valuenow") != "130" {
		t.Fatalf("the bar says %q", grips[1].Attr("aria-valuenow"))
	}
	dom.Root().Dispatch("pointermove", dom.Event{X: 10})
	if got := widths.Get(); !strings.Contains(got, "name:48") {
		t.Fatalf("a column went under the least: %q", got)
	}
	dom.Root().Dispatch("pointerup", dom.Event{})
	dom.Root().Dispatch("pointermove", dom.Event{X: 900})
	if got := widths.Get(); !strings.Contains(got, "name:48") {
		t.Fatalf("the drag did not end: %q", got)
	}

	// The keyboard, and from right to left.
	grips[2].Key("ArrowRight")
	if got := widths.Get(); !strings.Contains(got, "city:116") {
		t.Fatalf("ArrowRight: %q", got)
	}
	grips[2].Key("ArrowLeft")
	grips[2].Key("ArrowLeft")
	if got := widths.Get(); !strings.Contains(got, "city:84") {
		t.Fatalf("ArrowLeft: %q", got)
	}
	dom.Root().SetAttr("dir", "rtl")
	grips[2].Key("ArrowLeft")
	dom.Root().RemoveAttr("dir")
	if got := widths.Get(); !strings.Contains(got, "city:100") {
		t.Fatalf("ArrowLeft from right to left: %q", got)
	}

	// The application restores widths, and takes them all back.
	widths.Set("name:250,gone:90,bad,city:x")
	if !strings.Contains(styleOf(cells[2]), "width: 250px") || !strings.Contains(styleOf(table), "width: 650px") {
		t.Fatalf("restored: %s | %s", styleOf(cells[2]), styleOf(table))
	}
	widths.Set("")
	if strings.Contains(styleOf(table), "width") || !strings.Contains(styleOf(cells[1]), "width: 80px") || strings.Contains(styleOf(cells[2]), "width") {
		t.Fatalf("reset: table %q id %q name %q", styleOf(table), styleOf(cells[1]), styleOf(cells[2]))
	}
}

func TestReorderColumns(t *testing.T) {
	order := reactive.NewSignal("")
	grid := ui.ReorderColumns(colsGrid(), order)
	n := render(t, ui.Box(grid, grid.ColumnChooser("Columns")))
	if got := headers(n); got != "|ID|Name|City|Notes" {
		t.Fatalf("headers = %q", got)
	}
	cells := headCells(n)
	if cells[0].HasClass("sopro-col-move") || !cells[2].HasClass("sopro-col-move") {
		t.Fatalf("the columns of the application move, the checkboxes do not")
	}
	if cells[2].HasAttr("tabindex") || cells[3].Attr("tabindex") != "0" {
		t.Fatalf("a title with a button takes focus through it, another takes it itself")
	}

	// A click that trembles is not a drag.
	cells[2].Dispatch("pointerdown", dom.Event{X: 250})
	dom.Root().Dispatch("pointermove", dom.Event{X: 253})
	dom.Root().Dispatch("pointerup", dom.Event{X: 253})
	if order.Get() != "" || cells[2].HasClass("is-dragging") {
		t.Fatalf("a click moved a column: %q", order.Get())
	}

	// Name dragged onto the second half of Notes goes after it.
	cells[2].Dispatch("pointerdown", dom.Event{X: 250})
	dom.Root().Dispatch("pointermove", dom.Event{X: 320})
	if !cells[2].HasClass("is-dragging") || !cells[3].HasClass("is-drop-before") {
		t.Fatalf("no sign of the drag over the first half of City")
	}
	dom.Root().Dispatch("pointermove", dom.Event{X: 480})
	if cells[3].HasClass("is-drop-before") || !cells[4].HasClass("is-drop-after") {
		t.Fatalf("the sign did not follow the pointer")
	}
	dom.Root().Dispatch("pointermove", dom.Event{X: 150}) // over a pinned column: not a place for it
	if cells[4].HasClass("is-drop-after") || cells[1].HasClass("is-drop-before") || cells[1].HasClass("is-drop-after") {
		t.Fatalf("a column can be dropped among the pinned ones")
	}
	dom.Root().Dispatch("pointerup", dom.Event{})
	if order.Get() != "" {
		t.Fatalf("dropped outside its group: %q", order.Get())
	}
	cells[2].Dispatch("pointerdown", dom.Event{X: 250})
	dom.Root().Dispatch("pointermove", dom.Event{X: 480})
	dom.Root().Dispatch("pointerup", dom.Event{})
	if order.Get() != "id,city,notes,name" || headers(n) != "|ID|City|Notes|Name" {
		t.Fatalf("order %q, headers %q", order.Get(), headers(n))
	}
	if got := first(t, n, "sopro-datagrid-row").Text(); !strings.HasSuffix(got, "noteName B") {
		t.Fatalf("the cells did not follow the titles: %q", got)
	}

	// The keyboard moves a column and stays on it.
	cells = headCells(n)
	cells[4].Dispatch("keydown", dom.Event{KeyName: "ArrowLeft"})
	if order.Get() != "id,city,notes,name" {
		t.Fatalf("an arrow without Alt moved a column")
	}
	cells[4].ChildNodes()[0].Dispatch("keydown", dom.Event{KeyName: "ArrowLeft", Alt: true})
	if headers(n) != "|ID|City|Name|Notes" {
		t.Fatalf("Alt+ArrowLeft: %q", headers(n))
	}
	cells = headCells(n)
	if active, ok := dom.ActiveElement(); !ok || !active.Equal(cells[3].ChildNodes()[0]) {
		t.Fatalf("focus did not stay on the button of the column that moved")
	}
	cells[4].Dispatch("keydown", dom.Event{KeyName: "ArrowRight", Alt: true})
	if headers(n) != "|ID|City|Name|Notes" {
		t.Fatalf("the last column moved further: %q", headers(n))
	}
	cells[4].Dispatch("keydown", dom.Event{KeyName: "ArrowLeft", Alt: true})
	cells = headCells(n)
	if active, ok := dom.ActiveElement(); headers(n) != "|ID|City|Notes|Name" || !ok || !active.Equal(cells[3]) {
		t.Fatalf("a title with no button keeps focus itself: %q", headers(n))
	}
	cells[1].Dispatch("keydown", dom.Event{KeyName: "ArrowRight", Alt: true})
	if headers(n) != "|ID|City|Notes|Name" {
		t.Fatalf("the only pinned column moved: %q", headers(n))
	}

	// The application restores an order; hiding a column keeps it.
	order.Set("notes,id")
	if headers(n) != "|ID|Notes|Name|City" {
		t.Fatalf("restored: %q", headers(n))
	}
	order.Set("")
	if headers(n) != "|ID|Name|City|Notes" {
		t.Fatalf("an empty order is not the declared one: %q", headers(n))
	}
	order.Set("notes,id")
	grid.HiddenColumns().Set("city")
	if headers(n) != "|ID|Notes|Name" {
		t.Fatalf("hidden: %q", headers(n))
	}
	grid.HiddenColumns().Set("")
	if headers(n) != "|ID|Notes|Name|City" {
		t.Fatalf("shown again: %q", headers(n))
	}
}

func TestResizeAndReorderTogether(t *testing.T) {
	widths, order := reactive.NewSignal("name:200"), reactive.NewSignal("")
	n := render(t, ui.ReorderColumns(ui.ResizeColumns(colsGrid(), widths), order))
	cells := headCells(n)
	if !strings.Contains(styleOf(cells[2]), "width: 200px") {
		t.Fatalf("the widths kept are applied when the grid is mounted: %s", styleOf(cells[2]))
	}
	// The bar is not a place to start moving the column from.
	n.ByClass("sopro-col-resize")[1].Dispatch("pointerdown", dom.Event{X: 300})
	dom.Root().Dispatch("pointermove", dom.Event{X: 480})
	dom.Root().Dispatch("pointerup", dom.Event{})
	if order.Get() != "" || cells[2].HasClass("is-dragging") {
		t.Fatalf("resizing moved the column: %q", order.Get())
	}
	order.Set("id,city,name,notes")
	cells = headCells(n)
	if headers(n) != "|ID|City|Name|Notes" || !strings.Contains(styleOf(cells[3]), "width: 380px") {
		t.Fatalf("a column keeps its width when it moves: %q %s", headers(n), styleOf(cells[3]))
	}
}
