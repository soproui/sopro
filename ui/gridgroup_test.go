package ui_test

import (
	"strings"
	"testing"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func TestGroupRows(t *testing.T) {
	all := []gridRow{{1, "Ana", "Porto"}, {2, "Bia", "Lisbon"}, {3, "Caio", "Porto"}, {4, "Davi", "Lisbon"}}
	rows := reactive.NewSignalFunc(all, nil)
	by := reactive.NewSignal("")
	g := ui.DataGrid(rows, func(r gridRow) int { return r.ID }, gridCols()...)
	ui.GroupRows(g, by, map[string]func(gridRow) string{
		"city": func(r gridRow) string { return r.City },
	})
	ui.GroupTotals(g, func(in []gridRow) ui.ColumnParts {
		return ui.ColumnParts{"name": ui.Text("rows: " + string(rune('0'+len(in))))}
	})
	n := render(t, ui.ColumnMenu(g))

	panel := first(t, n, "sopro-datagrid-groups")
	if !strings.Contains(panel.Text(), "Drag a column title here") {
		t.Fatalf("the band invites: %q", panel.Text())
	}
	if len(n.ByClass("sopro-datagrid-group")) != 0 || len(n.ByClass("sopro-datagrid-row")) != 4 {
		t.Fatal("no groups before any is asked for")
	}

	// The menu of a column that can group has the item; the others do not.
	item := func(title, label string) (dom.Node, bool) {
		for _, b := range n.ByClass("sopro-dropdown-trigger") {
			if b.Attr("aria-label") == "Options of "+title {
				b.Click()
				for _, it := range n.ByRole("menuitem") {
					if it.Text() == label {
						return it, true
					}
				}
			}
		}
		return dom.Node{}, false
	}
	if _, ok := item("Name", "Group by this column"); ok {
		t.Fatal("Name does not group")
	}
	it, ok := item("City", "Group by this column")
	if !ok {
		t.Fatal("City has no item to group by it")
	}
	it.Click()
	if by.Get() != "city" {
		t.Fatalf("by = %q", by.Get())
	}

	heads := n.ByClass("sopro-datagrid-group")
	cities := map[string]int{}
	for _, r := range all {
		cities[r.City]++
	}
	if len(heads) != len(cities) {
		t.Fatalf("groups: %d, want %d", len(heads), len(cities))
	}
	feet := n.ByClass("sopro-datagrid-group-foot")
	if len(feet) != len(cities) || !strings.Contains(feet[0].Text(), "rows: 2") {
		t.Fatal("each group has its totals")
	}
	// The rows are gathered under their groups, in the order of the first.
	var order []string
	for _, r := range n.ByClass("sopro-datagrid-row") {
		order = append(order, r.Text()[:3])
	}
	if got := strings.Join(order, " "); !strings.HasPrefix(got, "Ana Cai") {
		t.Fatalf("rows under their groups: %s", got)
	}
	chip := first(t, n, "sopro-group-chip")
	if chip.Text() != "City" {
		t.Fatalf("the band names the column: %q", chip.Text())
	}
	toggle := first(t, heads[0], "sopro-datagrid-group-toggle")
	if toggle.Attr("aria-expanded") != "true" || toggle.Text() != "City: Porto2" {
		t.Fatalf("a group starts open and says what it is: %q %q", toggle.Attr("aria-expanded"), toggle.Text())
	}
	before := len(n.ByClass("sopro-datagrid-row"))
	toggle.Click()
	toggle = first(t, n.ByClass("sopro-datagrid-group")[0], "sopro-datagrid-group-toggle")
	if toggle.Attr("aria-expanded") != "false" || len(n.ByClass("sopro-datagrid-row")) >= before {
		t.Fatalf("closing hides its rows: %d of %d", len(n.ByClass("sopro-datagrid-row")), before)
	}
	if len(n.ByClass("sopro-datagrid-group-foot")) != len(cities) {
		t.Fatal("the totals of a closed group stay")
	}
	toggle.Click()
	if len(n.ByClass("sopro-datagrid-row")) != before {
		t.Fatal("opening brings them back")
	}

	// The menu now ends the grouping, and so does the band.
	if _, ok := item("City", "Stop grouping by this column"); !ok {
		t.Fatal("the menu does not offer to stop")
	}
	first(t, n, "sopro-group-chip-remove").Click()
	if by.Get() != "" || len(n.ByClass("sopro-datagrid-group")) != 0 || len(n.ByClass("sopro-datagrid-row")) != 4 {
		t.Fatalf("after removing: by %q", by.Get())
	}
}
