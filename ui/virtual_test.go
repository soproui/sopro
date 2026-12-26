package ui_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func numbers(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

func TestVirtualList(t *testing.T) {
	items := reactive.NewSignalFunc(numbers(10000), func(a, b []int) bool { return false })
	mounts := 0
	goTo := reactive.NewSignal(-1)
	base := dom.LiveCallbacks()
	n := render(t, ui.VirtualList(items, func(i int) int { return i }, 20, func(i int) ui.Component {
		mounts++
		return ui.Text("item " + strconv.Itoa(i))
	}).Height(ui.Px(200)).Label("Numbers").ScrollTo(goTo).Empty(ui.Text("nothing")))
	n.SetExtent(300, 200)
	n.SetScrollTop(0)

	rows := func() []dom.Node { return n.ByClass("sopro-virtual-item") }
	pads := func() string {
		p := n.ByClass("sopro-virtual-pad")
		return styleOf(p[0]) + " | " + styleOf(p[1])
	}
	shown := func() string {
		r := rows()
		if len(r) == 0 {
			return "none"
		}
		return r[0].Text() + " .. " + r[len(r)-1].Text() + " (" + strconv.Itoa(len(r)) + ")"
	}
	if n.Attr("role") != "list" || n.Attr("tabindex") != "0" || n.Attr("aria-label") != "Numbers" || !strings.Contains(styleOf(n), "height: 200px") {
		t.Fatalf("box = %s", strings.SplitN(n.HTML(), ">", 2)[0])
	}
	// 200 px of rows 20 px tall: 10 in view, one partly, and 6 spare after.
	if shown() != "item 0 .. item 16 (17)" || pads() != "height: 0px | height: 199660px" {
		t.Fatalf("at the top: %s, pads %s", shown(), pads())
	}
	if r := rows()[3]; r.Attr("role") != "listitem" || r.Attr("aria-posinset") != "4" || r.Attr("aria-setsize") != "10000" || styleOf(r) != "height: 20px" {
		t.Fatalf("row = %s", r.HTML())
	}
	// Before it is laid out the box is taken to be 600 px tall.
	if mounts != 37 {
		t.Fatalf("%d rows were built for a list of 10,000", mounts)
	}

	// Scrolling by one row builds one row and keeps the others.
	kept := rows()[5]
	n.SetScrollTop(140) // row 7 at the top
	if shown() != "item 1 .. item 23 (23)" || pads() != "height: 20px | height: 199520px" {
		t.Fatalf("after 140 px: %s, pads %s", shown(), pads())
	}
	if !rows()[4].Equal(kept) || mounts != 37+7 {
		t.Fatalf("a row in view was built again, or too many were: %d", mounts)
	}

	// The end, and a position asked by the application.
	n.SetScrollTop(10000*20 - 200)
	if shown() != "item 9984 .. item 9999 (16)" || pads() != "height: 199680px | height: 0px" {
		t.Fatalf("at the end: %s, pads %s", shown(), pads())
	}
	goTo.Set(5000)
	if n.ScrollTop() != 100000 || !strings.HasPrefix(shown(), "item 4994 .. item 5016") {
		t.Fatalf("after ScrollTo(5000): top %d, %s", n.ScrollTop(), shown())
	}

	// The list gets shorter while scrolled far, then empty, then fills.
	items.Set(numbers(30))
	if shown() != "item 14 .. item 29 (16)" || rows()[0].Attr("aria-setsize") != "30" {
		t.Fatalf("after shrinking to 30: %s", shown())
	}
	items.Set(nil)
	if shown() != "none" || first(t, n, "sopro-virtual-empty").Text() != "nothing" {
		t.Fatalf("empty list = %s", n.HTML())
	}
	n.SetScrollTop(0)
	items.Set(numbers(5))
	if shown() != "item 0 .. item 4 (5)" || len(n.ByClass("sopro-virtual-empty")) != 0 {
		t.Fatalf("after filling: %s", shown())
	}

	// A taller box shows more rows.
	items.Set(numbers(1000))
	n.SetExtent(300, 400)
	n.SetOverflow(false, false) // what tells the handlers of OnResize
	if shown() != "item 0 .. item 26 (27)" {
		t.Fatalf("after growing to 400 px: %s", shown())
	}
	if dom.LiveCallbacks() <= base {
		t.Fatal("the list registered no listeners")
	}
}

type vrow struct {
	ID   int
	Name string
}

func TestDataGridVirtual(t *testing.T) {
	all := make([]vrow, 5000)
	for i := range all {
		all[i] = vrow{i, "Customer " + strconv.Itoa(i)}
	}
	rows := reactive.NewSignalFunc(all, func(a, b []vrow) bool { return false })
	sel := ui.NewSelection[int]()
	cells := 0
	n := render(t, ui.VirtualRows(ui.DataGrid(rows, func(r vrow) int { return r.ID },
		ui.GridColumn[vrow]{Title: "Name", Pin: ui.PinStart, Width: "200px", Cell: func(r vrow) ui.Component {
			cells++
			return ui.Text(r.Name)
		}},
		ui.GridColumn[vrow]{Title: "ID", Cell: func(r vrow) ui.Component { return ui.Text(strconv.Itoa(r.ID)) }},
	).Selection(sel).Cards().Detail(func(vrow) ui.Component { return ui.Text("detail") }).Caption("Customers"),
		40, ui.Px(400)))
	n = first(t, n, "sopro-datagrid-wrap")
	n.SetExtent(800, 400)
	n.SetScrollTop(0)

	if !n.HasClass("sopro-datagrid--virtual") || n.HasClass("sopro-datagrid--cards") || n.Attr("tabindex") != "0" ||
		!strings.Contains(styleOf(n), "max-height: 400px") || !strings.Contains(styleOf(n), "--sopro-row: 40px") {
		t.Fatalf("container = %s", strings.SplitN(n.HTML(), ">", 2)[0])
	}
	table := first(t, n, "sopro-datagrid")
	body := func() []dom.Node { return n.ByClass("sopro-datagrid-row") }
	names := func() string {
		b := body()
		cell := func(r dom.Node) string { return r.ChildNodes()[0].ChildNodes()[1].Text() }
		return cell(b[0]) + " .. " + cell(b[len(b)-1]) + " (" + strconv.Itoa(len(b)) + ")"
	}
	pads := func() string {
		p := n.ByClass("sopro-virtual-pad")
		return styleOf(p[0].ChildNodes()[0].ChildNodes()[0]) + " | " + styleOf(p[1].ChildNodes()[0].ChildNodes()[0])
	}
	if table.Attr("aria-rowcount") != "5001" || names() != "Customer 0 .. Customer 16 (17)" || pads() != "height: 0px | height: 199320px" {
		t.Fatalf("at the top: rowcount %s, %s, pads %s", table.Attr("aria-rowcount"), names(), pads())
	}
	if cells != 22 || len(n.ByClass("sopro-datagrid-expand")) != 0 {
		t.Fatalf("%d rows built; a virtual grid has no rows that expand", cells)
	}
	if tr := body()[2].ChildNodes()[0]; tr.Attr("aria-rowindex") != "4" || tr.HasAttr("role") {
		t.Fatalf("row = %s", tr.HTML())
	}
	if p := n.ByClass("sopro-virtual-pad")[0]; p.Attr("aria-hidden") != "true" || p.ChildNodes()[0].ChildNodes()[0].Attr("colspan") != "3" {
		t.Fatalf("pad = %s", p.HTML())
	}

	// Selection belongs to the application: it outlives the rows.
	box := body()[1].ByClass("sopro-checkbox")[0]
	box.Dispatch("change", dom.Event{TargetChecked: true})
	if !sel.Has(1) || !body()[1].HasClass("is-selected") {
		t.Fatal("selecting a row")
	}
	n.SetScrollTop(40 * 2000)
	if names() != "Customer 1994 .. Customer 2016 (23)" || len(n.ByClass("is-selected")) != 0 {
		t.Fatalf("after scrolling to row 2000: %s", names())
	}
	n.SetScrollTop(0)
	if !body()[1].HasClass("is-selected") || !body()[1].ByClass("sopro-checkbox")[0].BoolProp("checked") {
		t.Fatal("the row that came back is not selected")
	}
	n.ByClass("sopro-checkbox")[0].Dispatch("change", dom.Event{TargetChecked: true})
	if len(sel.Keys()) != 5000 {
		t.Fatalf("select all selected %d of 5000", len(sel.Keys()))
	}

	// Sorting replaces what is in view; hiding a column keeps the position.
	reversed := make([]vrow, len(all))
	for i, r := range all {
		reversed[len(all)-1-i] = r
	}
	rows.Set(reversed)
	if names() != "Customer 4999 .. Customer 4983 (17)" {
		t.Fatalf("after reversing: %s", names())
	}
	rows.Set(all[:3])
	if names() != "Customer 0 .. Customer 2 (3)" || table.Attr("aria-rowcount") != "4" || pads() != "height: 0px | height: 0px" {
		t.Fatalf("with three rows: %s, pads %s", names(), pads())
	}
}
