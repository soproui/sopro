package ui_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

type viewRow struct {
	ID    int
	Name  string
	City  string
	Total int
}

func viewRows() []viewRow {
	return []viewRow{
		{1, "Ágata", "Recife", 300},
		{2, "bruno", "Natal", 120},
		{3, "Carla", "Recife", 120},
		{4, "Davi", "Natal", 50},
		{5, "Élcio", "Olinda", 900},
	}
}

func newView(source reactive.Value[[]viewRow]) *ui.DataView[viewRow] {
	return ui.NewDataView(nil, source).
		Text("name", func(r viewRow) string { return r.Name }).
		Text("city", func(r viewRow) string { return r.City }).
		Number("total", func(r viewRow) int { return r.Total })
}

func idsOf(rows []viewRow) string {
	var out []string
	for _, r := range rows {
		out = append(out, strconv.Itoa(r.ID))
	}
	return strings.Join(out, ",")
}

func TestDataViewFilters(t *testing.T) {
	source := reactive.NewSignalFunc(viewRows(), nil)
	v := newView(source)
	check := func(what, want string) {
		t.Helper()
		if got := idsOf(v.Rows().Get()); got != want {
			t.Fatalf("%s: rows %q, want %q", what, got, want)
		}
	}
	check("no filter", "1,2,3,4,5")

	v.Filter("name").Set("  AGA ")
	check("text ignores case, accents and spaces around", "1")
	v.Filter("name").Set("")
	v.Filter("city").Set("recife")
	check("one filter", "1,3")
	v.Filter("total").Set(">=300")
	check("two filters are both required", "1")
	v.Filter("city").Set("")

	for query, want := range map[string]string{
		"120": "2,3", "=120": "2,3", ">120": "1,5", ">= 120": "1,2,3,5",
		"<120": "4", "<=120": "2,3,4", "100..300": "1,2,3", "abc": "", ">": "", "1..x": "",
	} {
		v.Filter("total").Set(query)
		check("number "+query, want)
	}
	v.ClearFilters()

	v.Search().Set("nat")
	check("search looks at every text field", "2,4")
	v.Search().Set("elc")
	check("search by name", "5")
	if v.Count().Get() != 1 {
		t.Fatalf("count %d, want 1", v.Count().Get())
	}
	v.ClearFilters()
	check("cleared", "1,2,3,4,5")

	v.Filter("unknown").Set("x")
	check("a filter of an unknown field does nothing", "1,2,3,4,5")

	v.Match("city", func(r viewRow, q string) bool { return r.City == q })
	v.Filter("city").Set("Natal")
	check("a match of the application", "2,4")
	v.Filter("city").Set("natal")
	check("which replaces the one of Text", "")
	v.Filter("city").Set("")

	source.Set(viewRows()[:2])
	check("follows the source", "1,2")
}

func TestDataViewSortAndPages(t *testing.T) {
	v := newView(reactive.NewSignalFunc(viewRows(), nil))
	check := func(what, want string) {
		t.Helper()
		if got := idsOf(v.Rows().Get()); got != want {
			t.Fatalf("%s: rows %q, want %q", what, got, want)
		}
	}
	v.Sort().Set(ui.SortBy{Field: "name", Desc: true})
	check("text in order, whatever the case and the accents", "5,4,3,2,1")
	if got := v.Sorts().Get(); len(got) != 1 || got[0].Field != "name" || !got[0].Desc {
		t.Fatalf("Sorts does not follow Sort: %v", got)
	}

	v.Sorts().Set([]ui.SortBy{{Field: "total"}, {Field: "name", Desc: true}})
	check("two fields", "4,3,2,1,5")
	if got := v.Sort().Get(); got.Field != "total" || got.Desc {
		t.Fatalf("Sort is not the first of Sorts: %v", got)
	}
	v.Sorts().Set([]ui.SortBy{{Field: "city"}, {Field: "total", Desc: true}})
	check("city, then the largest total", "2,4,5,1,3")
	v.Sorts().Set([]ui.SortBy{{Field: "city"}})
	check("equal rows keep the order of the source", "2,4,5,1,3")
	v.Sort().Set(ui.SortBy{})
	check("no order", "1,2,3,4,5")
	if len(v.Sorts().Get()) != 0 {
		t.Fatalf("Sorts kept %v", v.Sorts().Get())
	}

	v.Compare("city", func(a, b viewRow) bool { return len(a.City) < len(b.City) })
	v.Sort().Set(ui.SortBy{Field: "city"})
	check("an order of the application", "2,4,1,3,5")
	v.Sort().Set(ui.SortBy{})

	v.PageSize().Set(2)
	check("first page", "1,2")
	if v.Pages().Get() != 3 {
		t.Fatalf("pages %d, want 3", v.Pages().Get())
	}
	v.Page().Set(3)
	check("last page", "5")
	if got := idsOf(v.Filtered().Get()); got != "1,2,3,4,5" {
		t.Fatalf("Filtered %q ignores the page", got)
	}
	v.Filter("city").Set("recife")
	check("a filter goes back to the first page", "1,3")
	if v.Page().Get() != 1 || v.Pages().Get() != 1 {
		t.Fatalf("page %d of %d", v.Page().Get(), v.Pages().Get())
	}
	v.Filter("city").Set("")
	v.Page().Set(3)
	v.Sort().Set(ui.SortBy{Field: "total"})
	if v.Page().Get() != 1 {
		t.Fatalf("a new order kept page %d", v.Page().Get())
	}
	v.Page().Set(9)
	if v.Page().Get() != 3 {
		t.Fatalf("page %d past the last", v.Page().Get())
	}
	v.Page().Set(0)
	if v.Page().Get() != 1 {
		t.Fatalf("page %d before the first", v.Page().Get())
	}
	v.Filter("name").Set("zzz")
	if v.Pages().Get() != 1 || v.Count().Get() != 0 || len(v.Rows().Get()) != 0 {
		t.Fatalf("no rows: pages %d count %d", v.Pages().Get(), v.Count().Get())
	}
}

func viewGrid(v *ui.DataView[viewRow]) *ui.GridEl[viewRow, int] {
	total := reactive.NewComputed(nil, func() string {
		sum := 0
		for _, r := range v.Filtered().Get() {
			sum += r.Total
		}
		return strconv.Itoa(sum)
	}, v.Filtered())
	grid := ui.DataGrid(v.Rows(), func(r viewRow) int { return r.ID },
		ui.GridColumn[viewRow]{ID: "name", Title: "Name", Sort: "name",
			Cell: func(r viewRow) core.Component { return ui.Text(r.Name) }},
		ui.GridColumn[viewRow]{ID: "city", Title: "City", Sort: "city",
			Cell: func(r viewRow) core.Component { return ui.Text(r.City) }},
		ui.GridColumn[viewRow]{ID: "total", Title: "Total", Sort: "total", End: true,
			Cell: func(r viewRow) core.Component { return ui.Text(strconv.Itoa(r.Total)) }},
	)
	ui.ColumnFilters(grid, ui.ColumnParts{
		"name": ui.FilterText(v.Filter("name"), "Filter name"),
		"city": ui.FilterSelect(v.Filter("city"), "Filter city", "All",
			ui.Option{Value: "Recife", Label: "Recife"}, ui.Option{Value: "Natal", Label: "Natal"}),
	})
	return ui.ColumnFooters(grid, ui.ColumnParts{"total": html.TextOf(total)})
}

func TestDataGridFiltersAndFooter(t *testing.T) {
	v := newView(reactive.NewSignalFunc(viewRows(), nil))
	n := render(t, viewGrid(v).Sort(v.Sort()))

	filters := first(t, n, "sopro-datagrid-filters")
	if parentTag(filters) != "thead" || len(filters.ChildNodes()) != 3 {
		t.Fatalf("the filters are not a row of the header with a cell a column: %s", filters.HTML())
	}
	boxes := n.ByClass("sopro-filter")
	if len(boxes) != 2 || boxes[0].Attr("aria-label") != "Filter name" || boxes[1].Tag() != "select" {
		t.Fatalf("filters: %s", filters.HTML())
	}
	if len(filters.ChildNodes()[2].ChildNodes()) != 0 {
		t.Fatalf("a column with no filter has an empty cell")
	}
	footer := first(t, n, "sopro-datagrid-footer")
	if parentTag(footer) != "tfoot" || footer.Text() != "1490" {
		t.Fatalf("footer: %s", n.HTML())
	}
	if cell := footer.ChildNodes()[2]; cell.Attr("data-label") != "Total" || !strings.Contains(cell.Attr("class"), "sopro-cell--end") {
		t.Fatalf("the total is not labelled and aligned as its column: %s", cell.HTML())
	}

	boxes[0].Dispatch("input", dom.Event{TargetValue: "a"})
	if got := len(n.ByClass("sopro-datagrid-row")); got != 3 {
		t.Fatalf("%d rows contain an a, want 3", got)
	}
	boxes[1].Dispatch("change", dom.Event{TargetValue: "Recife"})
	if got := len(n.ByClass("sopro-datagrid-row")); got != 2 {
		t.Fatalf("%d rows in Recife, want 2", got)
	}
	if footer.Text() != "420" {
		t.Fatalf("the total did not follow the filters: %q", footer.Text())
	}

	plain := render(t, ui.DataGrid(v.Rows(), func(r viewRow) int { return r.ID },
		ui.GridColumn[viewRow]{ID: "name", Title: "Name", Cell: func(r viewRow) core.Component { return ui.Text(r.Name) }}))
	if len(plain.ByClass("sopro-datagrid-filters"))+len(plain.ByClass("sopro-datagrid-footer")) != 0 {
		t.Fatalf("a grid with no filter and no footer has the rows for them")
	}
}

func TestDataGridSortMany(t *testing.T) {
	v := newView(reactive.NewSignalFunc(viewRows(), nil))
	n := render(t, ui.SortMany(viewGrid(v), v.Sorts()))
	names := func() string {
		var out []string
		for _, row := range n.ByClass("sopro-datagrid-row") {
			out = append(out, row.ChildNodes()[0].ChildNodes()[0].Text())
		}
		return strings.Join(out, ",")
	}
	buttons := n.ByClass("sopro-sort")
	if len(buttons) != 3 {
		t.Fatalf("%d sort buttons, want 3", len(buttons))
	}
	name, city, total := buttons[0], buttons[1], buttons[2]
	state := func() string {
		var out []string
		for _, b := range buttons {
			out = append(out, parentOf(b).Attr("aria-sort")+b.ByClass("sopro-sort-place")[0].Text())
		}
		return strings.Join(out, " ")
	}

	city.Dispatch("click", dom.Event{})
	if state() != "none ascending none" {
		t.Fatalf("one click: %s", state())
	}
	total.Dispatch("click", dom.Event{Shift: true})
	total.Dispatch("click", dom.Event{Shift: true})
	if state() != "none ascending1 descending2" {
		t.Fatalf("shift adds and then reverses: %s", state())
	}
	if names() != "bruno,Davi,Élcio,Ágata,Carla" {
		t.Fatalf("city, then the largest total: %s", names())
	}
	city.Dispatch("click", dom.Event{Shift: true})
	if state() != "none descending1 descending2" {
		t.Fatalf("shift on the first reverses it in place: %s", state())
	}
	name.Dispatch("click", dom.Event{})
	if state() != "ascending none none" {
		t.Fatalf("a plain click sorts by that column alone: %s", state())
	}
	name.Dispatch("click", dom.Event{})
	if state() != "descending none none" || names() != "Élcio,Davi,Carla,bruno,Ágata" {
		t.Fatalf("a second click reverses: %s %s", state(), names())
	}
}

func parentOf(n dom.Node) dom.Node {
	p, _ := n.Parent()
	return p
}

func parentTag(n dom.Node) string { return parentOf(n).Tag() }

func TestDataGridVirtualWithFiltersAndFooter(t *testing.T) {
	v := newView(reactive.NewSignalFunc(viewRows(), nil))
	grid := viewGrid(v)
	n := render(t, ui.VirtualRows(ui.DataGrid(v.Filtered(), func(r viewRow) int { return r.ID },
		ui.GridColumn[viewRow]{ID: "name", Title: "Name", Cell: func(r viewRow) core.Component { return ui.Text(r.Name) }}), 40, ui.Px(200)))
	if got := first(t, n, "sopro-datagrid").Attr("aria-rowcount"); got != "6" {
		t.Fatalf("rowcount %q of a plain grid, want 6", got)
	}
	n = render(t, ui.VirtualRows(grid, 40, ui.Px(200)))
	table := first(t, n, "sopro-datagrid")
	if got := table.Attr("aria-rowcount"); got != "8" {
		t.Fatalf("rowcount %q, want the 5 rows, the titles, the filters and the totals", got)
	}
	if got := first(t, n, "sopro-datagrid-row").ChildNodes()[0].Attr("aria-rowindex"); got != "3" {
		t.Fatalf("the first row is row %q, want 3", got)
	}
	if len(n.ByClass("sopro-datagrid-filters")) != 1 || len(n.ByClass("sopro-datagrid-footer")) != 1 {
		t.Fatalf("a grid with virtual rows lost its filters or its totals")
	}
}

func TestClearFiltersIsOneChange(t *testing.T) {
	v := newView(reactive.NewSignalFunc(viewRows(), nil))
	v.Filter("name").Set("a")
	v.Filter("city").Set("recife")
	v.Filter("total").Set(">0")
	v.Search().Set("a")
	changes := 0
	defer v.Rows().Subscribe(func() { changes++ })()
	v.ClearFilters()
	if changes != 1 {
		t.Fatalf("the rows changed %d times for one ClearFilters, want 1", changes)
	}
}

func TestColumnPartsFollowTheTitleOfAColumnWithoutID(t *testing.T) {
	rows := reactive.NewSignalFunc(viewRows(), nil)
	grid := ui.DataGrid(rows, func(r viewRow) int { return r.ID },
		ui.GridColumn[viewRow]{Title: "Name", Cell: func(r viewRow) core.Component { return ui.Text(r.Name) }},
		ui.GridColumn[viewRow]{Title: "Total", End: true,
			Cell: func(r viewRow) core.Component { return ui.Text(strconv.Itoa(r.Total)) }},
	)
	ui.ColumnFilters(grid, ui.ColumnParts{"Name": ui.FilterText(reactive.NewSignal(""), "Filter name")})
	n := render(t, ui.ColumnFooters(grid, ui.ColumnParts{"Total": ui.Text("sum 870")}))
	if footer := first(t, n, "sopro-datagrid-footer"); !strings.Contains(footer.HTML(), "sum 870") {
		t.Fatalf("the footer lost the total of a column named by its title: %s", footer.HTML())
	}
	if len(n.ByClass("sopro-filter")) != 1 {
		t.Fatalf("the filter of a column named by its title is missing")
	}
}

func TestSelectionDeselectsManyKeepingTheOrder(t *testing.T) {
	sel := ui.NewSelection[int]()
	keys := make([]int, 20000)
	for i := range keys {
		keys[i] = i
	}
	sel.Set(true, keys...)
	sel.Set(false, keys[1:len(keys)-1]...)
	if got := sel.Keys(); len(got) != 2 || got[0] != 0 || got[1] != 19999 || sel.Count().Get() != 2 {
		t.Fatalf("after deselecting the middle: %v, count %d", got, sel.Count().Get())
	}
	sel.Set(true, 7)
	sel.Set(false, 0)
	if got := sel.Keys(); len(got) != 2 || got[0] != 19999 || got[1] != 7 {
		t.Fatalf("the order of selection was not kept: %v", got)
	}
}
