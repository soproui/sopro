//go:build js && wasm

// Command widgets is the benchmark subject for the ui package: forms and
// data grids as an application builds them, shown one at a time. The
// buttons are clicked and timed by cmd/sopro's bench driver
// (`sopro bench -suite widgets`).
//
// benchmarks/app measures the engine; this measures what the widgets add
// on top of it, and what each screen keeps alive while it is shown.
package main

import (
	"runtime"
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

var (
	view  = reactive.NewSignal("none")
	probe = reactive.NewSignal("")
	// The form on screen, for the validate button.
	current *ui.Form
)

type order struct {
	ID       int
	Customer string
	City     string
	Status   string
	Total    int
}

var (
	names    = []string{"Amber Supplies", "Birch & Sons", "Cedar Logistics", "Delta Foods", "Ember Tools", "Fjord Marine", "Grove Paper", "Harbor Freight"}
	cities   = []string{"Lisbon", "Porto", "Recife", "Curitiba", "Manaus"}
	statuses = []string{"open", "paid", "late"}
)

func orders(n int) []order {
	out := make([]order, n)
	for i := range out {
		out[i] = order{i + 1, names[i%len(names)] + " " + strconv.Itoa(i+1), cities[i%len(cities)], statuses[i%len(statuses)], (i*37)%5000 + 100}
	}
	return out
}

var (
	rows      = reactive.NewSignalFunc[[]order](nil, nil)
	selection = ui.NewSelection[int]()
)

// grid is a list screen: pinned identity and actions, a badge, selection.
//
// With virtual rows it is a box 600 pixels tall with rows of 40.
func grid(n int, virtual bool) core.Component {
	rows.Set(orders(n))
	selection.Clear()
	g := ui.DataGrid(rows, func(o order) int { return o.ID },
		ui.GridColumn[order]{Title: "Order", Pin: ui.PinStart, Locked: true, Cell: func(o order) ui.Component {
			return ui.Text("#" + strconv.Itoa(o.ID))
		}},
		ui.GridColumn[order]{Title: "Customer", Sort: "customer", Cell: func(o order) ui.Component { return ui.Text(o.Customer) }},
		ui.GridColumn[order]{Title: "City", Cell: func(o order) ui.Component { return ui.Text(o.City) }},
		ui.GridColumn[order]{Title: "Status", Cell: func(o order) ui.Component { return ui.Badge(o.Status) }},
		ui.GridColumn[order]{Title: "Total", End: true, Cell: func(o order) ui.Component { return ui.Text(strconv.Itoa(o.Total)) }},
		ui.GridColumn[order]{Title: "Actions", End: true, Pin: ui.PinEnd, Locked: true, Cell: func(o order) ui.Component {
			return ui.HBox(
				ui.IconButton(icons.Pencil()).Label("Edit").Variant(ui.Ghost).OnClick(func() {}),
				ui.IconButton(icons.Trash()).Label("Delete").Variant(ui.Ghost).OnClick(func() {}),
			)
		}},
	).Selection(selection).Caption("Orders")
	if virtual {
		ui.VirtualRows(g, 40, ui.Px(600))
	}
	return g
}

// form is a record screen with n controls of the six most common kinds.
// The first is a required text input.
func form(n int) core.Component {
	f := ui.NewForm()
	current = f
	fields := make([]ui.Component, n)
	for i := range fields {
		label := "Field " + strconv.Itoa(i+1)
		name := "f" + strconv.Itoa(i)
		switch i % 6 {
		case 0:
			fields[i] = ui.Input(ui.NewField(f, name, "", ui.Required[string]("Required"))).Label(label).Required()
		case 1:
			fields[i] = ui.Select(ui.NewField(f, name, "a"),
				ui.Option{Value: "a", Label: "First"}, ui.Option{Value: "b", Label: "Second"}, ui.Option{Value: "c", Label: "Third"}).Label(label)
		case 2:
			fields[i] = ui.Checkbox(ui.NewField(f, name, false)).Label(label)
		case 3:
			fields[i] = ui.NumberInput(ui.NewField(f, name, 0)).Label(label)
		case 4:
			fields[i] = ui.TextArea(ui.NewField(f, name, "")).Label(label).Help("Up to 200 characters")
		default:
			fields[i] = ui.Input(ui.NewField(f, name, "", ui.Email("Not an address"))).Label(label).Type("email")
		}
	}
	return f.View(func(done func(error)) { done(nil) },
		ui.Grid(fields...).Columns(3).Gap(12),
		ui.SubmitButton(f, "Save"),
	)
}

func button(id string, fn func()) core.Component {
	return html.Button(html.Text(id)).Attr("type", "button").Attr("data-testid", id).OnClick(fn)
}

func show(name string) core.Component {
	return button("show-"+name, func() { view.Set(name) })
}

func main() {
	root, ok := dom.Query("#app")
	if !ok {
		panic("bench: #app not found")
	}
	core.Mount(root, html.Div(
		html.Div(
			show("none"), show("form30"), show("form100"), show("grid50"), show("grid1000"), show("vgrid1000"), show("vgrid10000"),
			button("validate", func() {
				if current != nil {
					current.Validate()
				}
			}),
			button("reverse", func() {
				list := append([]order(nil), rows.Get()...)
				for i, j := 0, len(list)-1; i < j; i, j = i+1, j-1 {
					list[i], list[j] = list[j], list[i]
				}
				rows.Set(list)
			}),
			button("select-all", func() {
				keys := make([]int, len(rows.Get()))
				for i, o := range rows.Get() {
					keys[i] = o.ID
				}
				selection.Set(selection.Count().Get() == 0, keys...)
			}),
			// Reports what is alive: listeners, and memory obtained from
			// the system by the Go runtime.
			button("probe", func() {
				var m runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&m)
				probe.Set("callbacks=" + strconv.Itoa(dom.LiveCallbacks()) +
					" sys=" + strconv.FormatUint(m.Sys, 10) +
					" heap=" + strconv.FormatUint(m.HeapInuse, 10))
			}),
			html.Output(html.TextOf(probe)).Attr("data-testid", "probe-out"),
		).Attr("data-testid", "controls"),
		html.Div(core.Switch(view, func(name string) core.Component {
			current = nil
			switch name {
			case "form30":
				return form(30)
			case "form100":
				return form(100)
			case "grid50":
				return grid(50, false)
			case "grid1000":
				return grid(1000, false)
			case "vgrid1000":
				return grid(1000, true)
			case "vgrid10000":
				return grid(10000, true)
			}
			return nil
		})).Attr("data-testid", "stage").BindAttr("data-view", view),
	))
	select {}
}
