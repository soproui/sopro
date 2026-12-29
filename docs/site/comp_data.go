//go:build js && wasm

package main

import (
	"errors"
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

// The pages of the components that show rows: Table, Pagination, DataGrid
// and Tree. Each follows the model of component (see kit.go).

func tableComponent() ui.Component {
	all := []product{{1, "Anchor bolt", 320}, {2, "Bracket", 14}, {3, "Cable tie", 0}, {4, "Drill bit", 58}, {5, "End cap", 7}}
	sort := reactive.NewSignal(ui.SortBy{})
	pageNo := reactive.NewSignal(1)
	const size = 3
	rows := reactive.NewComputedFunc(nil, func() []product {
		list := append([]product(nil), all...)
		if s := sort.Get(); s.Field == "stock" {
			for i := 1; i < len(list); i++ {
				for j := i; j > 0 && (list[j].Stock < list[j-1].Stock) != s.Desc; j-- {
					list[j], list[j-1] = list[j-1], list[j]
				}
			}
		}
		start := min((pageNo.Get()-1)*size, len(list))
		return list[start:min(start+size, len(list))]
	}, nil, sort, pageNo)
	pages := reactive.NewSignal((len(all) + size - 1) / size)
	few := reactive.NewSignalFunc(all[:3], func(a, b []product) bool { return false })
	return component("Table",
		"A data table with keyed rows, sortable headers, a busy state and an empty state. Paging is a separate component.",
		section("Basic usage",
			example(
				ui.Table(few, func(p product) int { return p.ID },
					ui.Column[product]{Title: "Product", Cell: func(p product) ui.Component { return ui.Text(p.Name) }},
					ui.Column[product]{Title: "Stock", End: true, Cell: func(p product) ui.Component { return ui.Text(strconv.Itoa(p.Stock)) }},
				).Caption("Products"),
				`
package main

import (
    "strconv"

    "github.com/soproui/sopro/reactive"
    "github.com/soproui/sopro/ui"
)

type Product struct {
    ID    int
    Name  string
    Stock int
}

func Products() ui.Component {
    rows := reactive.NewSignalFunc([]Product{
        {1, "Anchor bolt", 320}, {2, "Bracket", 14}, {3, "Cable tie", 0},
    }, nil)
    return ui.Table(rows, func(p Product) int { return p.ID },
        ui.Column[Product]{Title: "Product", Cell: func(p Product) ui.Component {
            return ui.Text(p.Name)
        }},
        ui.Column[Product]{Title: "Stock", End: true, Cell: func(p Product) ui.Component {
            return ui.Text(strconv.Itoa(p.Stock))
        }},
    ).Caption("Products")
}`),
		),
		section("Sorting and paging",
			example(
				ui.VBox(
					ui.Table(rows, func(p product) int { return p.ID },
						ui.Column[product]{Title: "Product", Cell: func(p product) ui.Component { return ui.Text(p.Name) }},
						ui.Column[product]{Title: "Stock", Sort: "stock", End: true, Cell: func(p product) ui.Component {
							if p.Stock == 0 {
								return ui.Badge("out").Variant(ui.Danger)
							}
							return ui.Text(strconv.Itoa(p.Stock))
						}},
					).Caption("Products").Sort(sort),
					ui.HBox(ui.Spacer(), ui.Pagination(pageNo, pages)),
				).Gap(12),
				`
ui.Table(rows, func(p Product) int { return p.ID },
    ui.Column[Product]{Title: "Product", Cell: func(p Product) ui.Component {
        return ui.Text(p.Name)
    }},
    ui.Column[Product]{Title: "Stock", Sort: "stock", End: true, Cell: stockCell},
).Caption("Products").Sort(sort).Busy(loading).Empty(ui.EmptyState("No products", ""))

ui.Pagination(page, pages)

// What a long list asks for: the pages as numbers, the first and the last, the size of a page and what it shows.
ui.Pager(page, pages).Sizes(size, 10, 20, 50).Items(count, size)`),
			list(
				"`rows` is a reactive slice holding the page to show. The table does not page, sort or filter: whoever provides the rows does, normally the server.",
				"The key function lets rows that stay keep their DOM nodes.",
				"`Sort` connects the headers to a `ui.SortBy` signal; `aria-sort` follows it.",
				"`Busy` dims the rows and sets `aria-busy`; `Empty` is shown only when a load ends with nothing.",
			),
		),
		tableSections(),
		section("Properties and methods",
			api("Table TableEl"),
		),
		section("Keyboard and accessibility",
			prose("The table is a native table named by `Caption`. A header that sorts is a button, and its column carries `aria-sort`. `Busy` sets `aria-busy`. The controls inside the cells are reached with Tab; rows are not."),
		),
		section("Related components", related("pagination", "grid", "dataview")),
	)
}

func paginationComponent() ui.Component {
	pageNo := reactive.NewSignal(2)
	pages := reactive.NewSignal(5)

	const count = 77
	long := reactive.NewSignal(1)
	size := reactive.NewSignal(10)
	longPages := reactive.NewComputed(nil, func() int { return (count + size.Get() - 1) / size.Get() }, size)
	return component("Pagination",
		"The controls that move between the pages of a list: Pagination is the small one, with the previous, the next and where one is; Pager is the one with numbers, for a long list.",
		section("Basic usage",
			example(
				ui.Box(ui.Pagination(pageNo, pages)).Attr("data-testid", "pagination-demo"),
				`
package main

import (
    "github.com/soproui/sopro/reactive"
    "github.com/soproui/sopro/ui"
)

func Pages() ui.Component {
    page := reactive.NewSignal(2)  // 1-based; the buttons change it
    pages := reactive.NewSignal(5) // how many pages there are
    return ui.Pagination(page, pages)
}`),
		),
		section("Pager",
			example(
				ui.Box(ui.Pager(long, longPages).Sizes(size, 10, 20, 50).Items(reactive.NewSignal(count), size)).Attr("data-testid", "pager-demo"),
				`
const count = 77
page := reactive.NewSignal(1)
size := reactive.NewSignal(10)
pages := reactive.NewComputed(nil, func() int { return (count + size.Get() - 1) / size.Get() }, size)

// What a long list asks for: the pages as numbers, the first and the last, the size of a page and what it shows.
ui.Pager(page, pages).Sizes(size, 10, 20, 50).Items(reactive.NewSignal(count), size)`),
			list(
				"`ui.Pager` shows the pages as numbers to go to, the first, the last and the ones around the page shown, between the buttons of the first, the previous, the next and the last page.",
				"`Sizes(size, options...)` adds the choice of how many items a page holds, bound to a signal. Choosing one goes back to the first page.",
				"`Items(count, size)` says which items the page shows and how many there are: “1 - 15 of 77 items”.",
				"Inside a grid, give it to `Footer`, and it closes the frame of the grid. `Pagination` is lighter: prefer it for a short list.",
			),
		),
		paginationSections(),
		section("Properties and methods",
			api("Pagination PaginationEl Pager PagerEl"),
		),
		section("Keyboard and accessibility",
			prose("Both are navigation regions with named buttons, reached with Tab and pressed with Enter or Space. A button that leads nowhere is disabled, and the position is announced when it changes."),
		),
		section("Related components", related("table", "grid", "dataview", "remote")),
	)
}

func treeComponent() ui.Component {
	// What must survive a change of property lives outside the playground.
	selected := reactive.NewSignal("invoices")
	last := reactive.NewSignal("none yet")
	folder := func() ui.Component { return icons.Folder() }
	file := func() ui.Component { return icons.File() }

	k := newKnobs()
	menu := k.flag("Context menu", true)

	render := func(withMenu bool) ui.Component {
		var tree ui.Component = ui.Tree(
			ui.TreeNode{ID: "finance", Label: "Finance", Icon: folder, Open: true, Children: []ui.TreeNode{
				{ID: "invoices", Label: "Invoices", Icon: file},
				{ID: "taxes", Label: "Taxes", Icon: folder, Children: []ui.TreeNode{
					{ID: "2025", Label: "2025", Icon: file},
					{ID: "2026", Label: "2026", Icon: file},
				}},
			}},
			ui.TreeNode{ID: "people", Label: "People", Icon: folder, Children: []ui.TreeNode{
				{ID: "contracts", Label: "Contracts", Icon: file},
			}},
			ui.TreeNode{ID: "readme", Label: "Read me", Icon: file},
		).Selected(selected).Label("Documents")
		if withMenu {
			act := func(what, id string) func() { return func() { last.Set(what + " " + id) } }
			tree.(*ui.TreeEl).Menu("Actions on the item", func(id string) []ui.Component {
				return []ui.Component{
					ui.MenuItem("Open").OnClick(func() { selected.Set(id) }),
					ui.MenuItemKeys("Rename", "F2").OnClick(act("Rename", id)),
					ui.MenuItem("Duplicate").OnClick(act("Duplicate", id)),
					ui.MenuSeparator(),
					ui.MenuItem("Delete").Variant(ui.Danger).OnClick(act("Delete", id)),
				}
			})
		}
		box := ui.VBox(
			tree,
			ui.TextFunc(selected, func(v string) string { return "Selected: " + v }).Muted().Attr("data-testid", "tree-value"),
		).Gap(8).MaxWidth(ui.Px(320))
		if withMenu {
			box.Element().Add(ui.TextFunc(last, func(v string) string { return "Last action: " + v }).
				Muted().Attr("data-testid", "tree-action"))
		}
		return box
	}
	source := func(withMenu bool) string {
		tree := `ui.Tree(
    ui.TreeNode{ID: "finance", Label: "Finance", Open: true, Children: []ui.TreeNode{
        {ID: "invoices", Label: "Invoices"},
        {ID: "taxes", Label: "Taxes", Children: taxYears},
    }},
    ui.TreeNode{ID: "readme", Label: "Read me"},
).Selected(selected).Label("Documents")`
		if !withMenu {
			return "selected := reactive.NewSignal(\"invoices\")\n\n" + tree
		}
		return "selected := reactive.NewSignal(\"invoices\")\n\n" + tree + `.
    // The items of the menu of each node, asked with its ID.
    Menu("Actions on the item", func(id string) []ui.Component {
        return []ui.Component{
            ui.MenuItem("Open").OnClick(func() { selected.Set(id) }),
            ui.MenuItemKeys("Rename", "F2").OnClick(func() { rename(id) }),
            ui.MenuSeparator(),
            ui.MenuItem("Delete").Variant(ui.Danger).OnClick(func() { remove(id) }),
        }
    })`
	}

	names := map[string]string{"finance": "Finance", "invoices": "Invoices", "taxes": "Taxes", "readme": "Read me"}
	counts := map[string]string{"finance": "15 files", "invoices": "12 files", "taxes": "3 files", "readme": "1 file"}
	detail := map[string]string{"finance": "Invoices and tax filings", "invoices": "Latest invoice #1042", "taxes": "Quarterly returns", "readme": "Document retention policy"}
	chosen := reactive.NewSignal("invoices")
	return component("Tree",
		"A hierarchy of items that expand and collapse.",
		section("Basic usage",
			example(
				ui.HBox(
					ui.Box(ui.Tree(
						ui.TreeNode{ID: "finance", Label: "Finance", Open: true, Children: []ui.TreeNode{
							{ID: "invoices", Label: "Invoices"},
							{ID: "taxes", Label: "Taxes"},
						}},
						ui.TreeNode{ID: "readme", Label: "Read me"},
					).Selected(chosen).Label("Documents")).Width(ui.Px(220)),
					ui.VBox(
						ui.HBox(ui.TextFunc(chosen, func(id string) string { return names[id] }).Bold(),
							ui.TextFunc(chosen, func(id string) string { return counts[id] }).Muted()).Justify(ui.JustifyBetween),
						ui.TextFunc(chosen, func(id string) string { return detail[id] }),
					).Gap(8).Width(ui.Px(220)).Grow(1).Padding(12),
				).Gap(12).Wrap().Attr("data-testid", "tree-basic"),
				`
package main

import (
    "github.com/soproui/sopro/reactive"
    "github.com/soproui/sopro/ui"
)

func Documents() ui.Component {
    names := map[string]string{"finance":"Finance", "invoices":"Invoices", "taxes":"Taxes", "readme":"Read me"}
    counts := map[string]string{"finance":"15 files", "invoices":"12 files", "taxes":"3 files", "readme":"1 file"}
    detail := map[string]string{"finance":"Invoices and tax filings", "invoices":"Latest invoice #1042", "taxes":"Quarterly returns", "readme":"Document retention policy"}
    chosen := reactive.NewSignal("invoices")
    return ui.HBox(
        ui.Box(ui.Tree(
            ui.TreeNode{ID: "finance", Label: "Finance", Open: true, Children: []ui.TreeNode{
                {ID: "invoices", Label: "Invoices"},
                {ID: "taxes", Label: "Taxes"},
            }},
            ui.TreeNode{ID: "readme", Label: "Read me"},
        ).Selected(chosen).Label("Documents")).Width(ui.Px(220)),
        ui.VBox(
            ui.HBox(ui.TextFunc(chosen, func(id string) string { return names[id] }).Bold(),
                ui.TextFunc(chosen, func(id string) string { return counts[id] }).Muted()).Justify(ui.JustifyBetween),
            ui.TextFunc(chosen, func(id string) string { return detail[id] }),
        ).Gap(8).Width(ui.Px(220)).Grow(1).Padding(12),
    ).Gap(12).Wrap()
}`),
		),
		section("Playground",
			playground("tree-demo", k, menu.Get, render, source),
			prose("`Menu` gives each item a menu of its own, opened with the secondary button, a long press, Shift+F10 or the menu key. It is asked with the ID of the item, so different items may have different menus; when it returns none, the browser's menu is left alone."),
		),
		treeChanging(),
		section("Children loaded when a node opens",
			example(treeLoadDemo(),
				`
ui.Tree(
    ui.TreeNode{ID: "reports", Label: "Reports", Lazy: true},
    ui.TreeNode{ID: "archive", Label: "Archive", Lazy: true},
).Label("Files").Load(func(id string, done func([]ui.TreeNode, error)) (cancel func()) {
    return client.Get(api, "/folders/"+id, func(f Folder, err error) {
        done(f.Nodes(), err)
    })
})`),
			list(
				"A node marked `Lazy` asks for its children the first time it opens, and shows a spinner while it waits.",
				"An error is written under the node, with a button to try again; the right arrow tries again too. An empty answer makes the node a leaf.",
				"What was loaded is kept while the tree is on the page. The function returns what cancels it, which is called if the tree leaves the page before the answer.",
			),
		),
		section("What is open, kept in the address",
			example(treeAddressDemo(),
				`
return core.Func(func(ctx *core.Context) ui.Component {
    open := app.QueryList(ctx.Scope(), "open") // ?open=sales&open=north
    item := app.Query(ctx.Scope(), "item")     // &item=orders
    return ui.Tree(nodes...).Label("Regions").Opened(open).Selected(item)
})`),
			prose("`Opened` binds the open items to a list, both ways, and `Selected` the selected one. With the signals of `router.Query` they are the address: a reload, or the address sent to another person, brings back the same view. An ID that is not loaded yet opens when its item arrives."),
		),
		treeSections(),
		section("Properties and methods",
			api("Tree TreeOf TreeEl"),
		),
		section("Events",
			events("TreeEl"),
		),
		section("Keyboard and accessibility",
			prose("The tree is one stop in the Tab order. The up and down arrows move between the visible items, the right arrow expands or goes to the first child, the left arrow collapses or goes to the parent, Enter or Space selects. The children of a collapsed item are not mounted."),
		),
		section("Related components", related("accordion", "context-menu", "nav-menu")),
	)
}

// treeLoadDemo loads its children after a while, and fails the first time
// for one of them.
func treeLoadDemo() ui.Component {
	failed := false
	load := func(id string, done func([]ui.TreeNode, error)) func() {
		return dom.SetTimeout(600, func() {
			switch {
			case id == "archive" && !failed:
				failed = true
				done(nil, errors.New("The server did not answer."))
			case id == "archive":
				done(nil, nil)
			default:
				done([]ui.TreeNode{{ID: "monthly", Label: "Monthly"}, {ID: "yearly", Label: "Yearly"}}, nil)
			}
		})
	}
	return ui.VBox(
		ui.Tree(
			ui.TreeNode{ID: "reports", Label: "Reports", Lazy: true},
			ui.TreeNode{ID: "archive", Label: "Archive", Lazy: true},
		).Label("Files").Load(load),
	).MaxWidth(ui.Px(320)).Attr("data-testid", "tree-load")
}

// treeAddressDemo keeps what it has open in the address of this page.
func treeAddressDemo() ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		open := app.QueryList(ctx.Scope(), "open")
		item := app.Query(ctx.Scope(), "item")
		return ui.VBox(
			ui.Tree(
				ui.TreeNode{ID: "sales", Label: "Sales", Children: []ui.TreeNode{
					{ID: "north", Label: "North", Children: []ui.TreeNode{{ID: "orders", Label: "Orders"}}},
					{ID: "south", Label: "South"},
				}},
				ui.TreeNode{ID: "stock", Label: "Stock"},
			).Label("Regions").Opened(open).Selected(item),
			ui.Button("Close all").Size(ui.Small).Variant(ui.Ghost).OnClick(func() { open.Set(nil) }),
		).Gap(8).MaxWidth(ui.Px(320)).Attr("data-testid", "tree-address")
	})
}

func gridComponent() ui.Component {
	all := []account{
		{1, "Aurora Mills", "Enterprise", "Lisbon", "ana@aurora.example", 42},
		{2, "Brisa Logistics", "Team", "Porto", "rui@brisa.example", 17},
		{3, "Cais Trading", "Free", "Recife", "lia@cais.example", 3},
		{4, "Duna Foods", "Team", "Luanda", "tom@duna.example", 28},
	}
	// What must survive a change of property lives outside the playground.
	selected := ui.NewSelection[int]()
	sort := reactive.NewSignal(ui.SortBy{})

	k := newKnobs()
	layout := k.pick("Rows as cards", "On a phone", "Always", "Never")
	pinName := k.flag("Pin the first column", true)
	actions := k.pick("Actions column", "Pinned at the end", "Pinned at the start", "Not pinned", "None")
	selection := k.flag("Row selection", true)
	detail := k.flag("Expandable rows", true)
	sortable := k.flag("Sortable headers", false)
	busy := k.flag("Busy", false)
	rows := k.flag("With rows", true)
	striped := k.flag("Striped rows", true)
	ruled := k.flag("Lines between columns", false)

	text := func(get func(account) string) func(account) ui.Component {
		return func(a account) ui.Component { return ui.Text(get(a)) }
	}
	render := func(s gridState) ui.Component {
		return core.Func(func(ctx *core.Context) ui.Component {
			data := reactive.NewComputedFunc(ctx.Scope(), func() []account {
				if !s.rows {
					return nil
				}
				out := append([]account(nil), all...)
				by := sort.Get()
				for i := 1; i < len(out); i++ { // four rows: an insertion sort will do
					for j := i; j > 0; j-- {
						less := out[j].Name < out[j-1].Name
						if by.Field == "orders" {
							less = out[j].Orders < out[j-1].Orders
						}
						if by.Field == "" || less == by.Desc {
							break
						}
						out[j], out[j-1] = out[j-1], out[j]
					}
				}
				return out
			}, nil, sort)

			name := ui.GridColumn[account]{ID: "name", Title: "Customer", Width: "180px", Locked: true,
				Cell: text(func(a account) string { return a.Name })}
			orders := ui.GridColumn[account]{ID: "orders", Title: "Orders", End: true, Width: "110px",
				Cell: text(func(a account) string { return strconv.Itoa(a.Orders) })}
			if s.pinName {
				name.Pin = ui.PinStart
			}
			if s.sortable {
				name.Sort, orders.Sort = "name", "orders"
			}
			cols := []ui.GridColumn[account]{
				name,
				{ID: "plan", Title: "Plan", Width: "140px", Cell: func(a account) ui.Component { return ui.Badge(a.Plan) }},
				{ID: "city", Title: "City", Width: "160px", Cell: text(func(a account) string { return a.City })},
				{ID: "contact", Title: "Contact", Width: "240px", Cell: text(func(a account) string { return a.Contact })},
				orders,
			}
			if s.actions != "None" {
				act := ui.GridColumn[account]{ID: "actions", Title: "Actions", Width: "100px", Locked: true,
					Cell: func(a account) ui.Component {
						return ui.Button("Open").Size(ui.Small).OnClick(func() { toasts.Info("Open " + a.Name) })
					}}
				switch s.actions {
				case "Pinned at the end":
					act.Pin = ui.PinEnd
				case "Pinned at the start":
					act.Pin = ui.PinStart
				}
				cols = append(cols, act)
			}
			grid := ui.DataGrid(data, func(a account) int { return a.ID }, cols...).
				Caption("Customers").MinWidth(ui.Px(980)).
				Empty(ui.EmptyState("No customers", "There is nothing to show yet."))
			switch s.layout {
			case "On a phone":
				grid.Cards()
			case "Always":
				grid.CardsAlways()
			}
			if s.sortable {
				grid.Sort(sort)
			}
			if s.busy {
				grid.Busy(reactive.NewSignal(true))
			}
			if s.striped {
				grid.Striped()
			}
			if s.lines {
				grid.Lines()
			}
			if s.selection {
				grid.Selection(selected).
					SelectionLabels("Select all customers", func(a account) string { return "Select " + a.Name })
				grid.Toolbar(
					ui.SelectionBar(selected, func(n int) string { return strconv.Itoa(n) + " selected" },
						ui.Button("Archive").Size(ui.Small).OnClick(func() { toasts.Info("Archived (not really)"); selected.Clear() }),
					),
					ui.Spacer(),
					grid.ColumnChooser("Columns"),
				)
			} else {
				grid.Toolbar(ui.Spacer(), grid.ColumnChooser("Columns"))
			}
			if s.detail {
				grid.Detail(func(a account) ui.Component {
					items := reactive.NewSignalFunc([]product{{a.ID*10 + 1, "Anchor bolt", 12}, {a.ID*10 + 2, "Bracket", 4}}, nil)
					return ui.DataGrid(items, func(p product) int { return p.ID },
						ui.GridColumn[product]{Title: "Item", Cell: func(p product) ui.Component { return ui.Text(p.Name) }},
						ui.GridColumn[product]{Title: "Quantity", End: true, Cell: func(p product) ui.Component { return ui.Text(strconv.Itoa(p.Stock)) }},
					).Caption("Last order of " + a.Name)
				}).DetailLabel("Show the last order")
			}
			return grid
		})
	}
	source := func(s gridState) string {
		pin := map[string]string{"Pinned at the end": "Pin: ui.PinEnd, ", "Pinned at the start": "Pin: ui.PinStart, "}
		return lines(
			when(s.selection, "selected := ui.NewSelection[int]()"),
			when(s.sortable, "sort := reactive.NewSignal(ui.SortBy{})"),
			when(s.selection || s.sortable, " "),
			"grid := ui.DataGrid(customers, func(c Customer) int { return c.ID },",
			`    ui.GridColumn[Customer]{ID: "name", Title: "Customer", `+when(s.pinName, "Pin: ui.PinStart, ")+
				`Width: "180px", Locked: true, `+when(s.sortable, `Sort: "name", `)+"Cell: name},",
			`    ui.GridColumn[Customer]{ID: "plan", Title: "Plan", Cell: plan},`,
			`    ui.GridColumn[Customer]{ID: "city", Title: "City", Cell: city},`,
			`    ui.GridColumn[Customer]{ID: "contact", Title: "Contact", Cell: contact},`,
			`    ui.GridColumn[Customer]{ID: "orders", Title: "Orders", End: true, `+when(s.sortable, `Sort: "orders", `)+"Cell: orders},",
			when(s.actions != "None", `    ui.GridColumn[Customer]{ID: "actions", Title: "Actions", `+pin[s.actions]+`Width: "100px", Locked: true, Cell: actions},`),
			")."+"\n    Caption(\"Customers\").",
			"    MinWidth(ui.Px(980))."+"   // scrolls sideways instead of squeezing",
			when(s.layout == "On a phone", "    Cards().               // one card per row below 768px"),
			when(s.layout == "Always", "    CardsAlways().         // one card per row at every width"),
			when(s.sortable, "    Sort(sort).            // you sort the rows; the grid shows the arrows"),
			when(s.busy, "    Busy(loading).         // a reactive.Value[bool]"),
			when(s.striped, "    Striped().             // every other row tinted"),
			when(s.lines, "    Lines().               // a line between the columns"),
			when(s.selection, "    Selection(selected).   // a checkbox column; the selection is yours"),
			when(s.detail, "    Detail(lastOrders).    // expandable rows; may return another DataGrid"),
			"    Empty(ui.EmptyState(\"No customers\", \"There is nothing to show yet.\"))",
			" ",
			"grid.Toolbar(             // above the titles, inside the frame",
			when(s.selection, `    ui.SelectionBar(selected, countLabel, ui.Button("Archive").OnClick(archive)),`),
			"    ui.Spacer(),",
			`    grid.ColumnChooser("Columns"),`,
			")",
			when(!s.rows, " "),
			when(!s.rows, "customers.Set(nil)        // no rows: the grid shows what Empty holds"),
		)
	}
	three := reactive.NewSignalFunc(all[:3], func(a, b []account) bool { return false })
	picked := ui.NewSelection[int]()
	picked.Set(true, all[0].ID)
	view := ui.NewDataView(nil, three).Text("name", func(a account) string { return a.Name }).Text("city", func(a account) string { return a.City })
	basic := ui.DataGrid(view.Rows(), func(a account) int { return a.ID },
		ui.GridColumn[account]{ID: "name", Title: "Customer", Cell: text(func(a account) string { return a.Name })},
		ui.GridColumn[account]{ID: "city", Title: "City", Cell: text(func(a account) string { return a.City })},
		ui.GridColumn[account]{ID: "orders", Title: "Orders", End: true, Cell: text(func(a account) string { return strconv.Itoa(a.Orders) })},
	).Caption("Customers").Cards().Selection(picked).SelectionLabels("Select every customer", func(a account) string { return "Select " + a.Name }).
		Toolbar(ui.Box(ui.FilterText(view.Search(), "Search customer or city")).Width(ui.Px(240)), ui.Button("Clear").Size(ui.Small).OnClick(view.ClearFilters))
	ui.ColumnFooters(basic, ui.ColumnParts{"name": ui.Text("Total orders").Bold(), "orders": ui.TextFunc(view.Filtered(), func(rows []account) string {
		total := 0
		for _, a := range rows {
			total += a.Orders
		}
		return strconv.Itoa(total)
	}).Bold()})
	return component("DataGrid",
		"A table with what administrative lists need: pinned columns, columns the user can hide, row selection with bulk actions, rows that expand and a card layout for phones. Each feature is opt-in.",
		section("Basic usage",
			example(
				ui.Box(basic).Attr("data-testid", "grid-basic"),
				`
package main

import (
    "strconv"

    "github.com/soproui/sopro/reactive"
    "github.com/soproui/sopro/ui"
)

type Customer struct {
    ID         int
    Name, City string
    Orders     int
}

func Customers() ui.Component {
    rows := reactive.NewSignalFunc([]Customer{
        {1, "Aurora Mills", "Lisbon", 42},
        {2, "Brisa Logistics", "Porto", 17},
        {3, "Cais Trading", "Recife", 3},
    }, nil)
    picked := ui.NewSelection[int]()
    picked.Set(true, 1)
    view := ui.NewDataView(nil, rows).
        Text("name", func(c Customer) string { return c.Name }).
        Text("city", func(c Customer) string { return c.City })
    grid := ui.DataGrid(view.Rows(), func(c Customer) int { return c.ID },
        ui.GridColumn[Customer]{ID: "name", Title: "Customer", Cell: func(c Customer) ui.Component {
            return ui.Text(c.Name)
        }},
        ui.GridColumn[Customer]{ID: "city", Title: "City", Cell: func(c Customer) ui.Component {
            return ui.Text(c.City)
        }},
        ui.GridColumn[Customer]{ID: "orders", Title: "Orders", End: true, Cell: func(c Customer) ui.Component {
            return ui.Text(strconv.Itoa(c.Orders))
        }},
    ).Caption("Customers").Cards().Selection(picked).
        SelectionLabels("Select every customer", func(c Customer) string { return "Select " + c.Name }).
        Toolbar(ui.Box(ui.FilterText(view.Search(), "Search customer or city")).Width(ui.Px(240)),
            ui.Button("Clear").Size(ui.Small).OnClick(view.ClearFilters))
    ui.ColumnFooters(grid, ui.ColumnParts{
        "name": ui.Text("Total orders").Bold(),
        "orders": ui.TextFunc(view.Filtered(), func(rows []Customer) string {
            total := 0
            for _, c := range rows { total += c.Orders }
            return strconv.Itoa(total)
        }).Bold(),
    })
    return grid
}`),
		),
		section("Playground",
			prose("Change a property and the grid is built again with it; the code below is what produces the grid you see. The selection and the sort order are kept, because the page owns them."),
			playground("grid-demo", k,
				func() gridState {
					return gridState{layout.Get(), actions.Get(), pinName.Get(), selection.Get(), detail.Get(), sortable.Get(), busy.Get(), rows.Get(), striped.Get(), ruled.Get()}
				}, render, source),
		),
		section("A row with an icon, a title and a line under it",
			example(
				ui.Box(ui.DataGrid(three, func(a account) int { return a.ID },
					ui.GridColumn[account]{ID: "name", Title: "Customer", Cell: func(a account) ui.Component {
						return ui.HBox(
							ui.Avatar(a.Name).Size(ui.Small),
							ui.VBox(ui.Text(a.Name).Bold(), ui.Text(a.Contact).Muted()),
						).Gap(10).Align(ui.AlignCenter)
					}},
					ui.GridColumn[account]{ID: "plan", Title: "Plan", Cell: func(a account) ui.Component {
						if a.Plan == "Free" {
							return ui.Badge(a.Plan).Dot()
						}
						return ui.Badge(a.Plan).Variant(ui.Success).Dot()
					}},
					ui.GridColumn[account]{ID: "city", Title: "City", Cell: text(func(a account) string { return a.City })},
				).Caption("Customers")).Attr("data-testid", "grid-rich"),
				`
ui.GridColumn[Customer]{ID: "name", Title: "Customer", Cell: func(c Customer) ui.Component {
    return ui.HBox(
        ui.Avatar(c.Name).Size(ui.Small), // or an icon of ui/icons
        ui.VBox(ui.Text(c.Name).Bold(), ui.Text(c.Contact).Muted()),
    ).Gap(10).Align(ui.AlignCenter)
}},
ui.GridColumn[Customer]{ID: "plan", Title: "Plan", Cell: func(c Customer) ui.Component {
    return ui.Badge(c.Plan).Variant(ui.Success).Dot()
}},`),
			prose("A cell is any component, so the first column of an administrative list is usually a picture or an icon, the name, and a quieter line under it. The grid sorts, filters and exports by what `Value` returns, not by what the cell draws."),
		),
		columnsSection(),
		gridRowsPressed(),
		gridCardParts(),
		gridSections(),
		section("Properties and methods",
			api("DataGrid GridEl",
				prop{"MinWidth(length)", "The grid scrolls sideways below this width instead of squeezing its columns."},
				prop{"Cards()", "Stacks the cells of each row, with the column titles as labels, below 768px. The header row is not shown there: offer another control if sorting matters on a phone."},
				prop{"CardsAlways()", "The same layout at every width, for a grid inside a narrow panel."},
				prop{"Selection(sel)", "Adds the checkbox column, bound to a `ui.Selection`: a set of row keys owned by the application. It survives paging, and `ui.SelectionBar` shows the bulk actions while it is not empty."},
				prop{"SelectionLabels(all, row)", "The accessible names of the checkboxes."},
				prop{"Detail(render)", "Rows expand; `render` is called when a row is expanded, can load its own data and can return another grid. `DetailLabel` names the button."},
				prop{"Sort(signal)", "Columns with `Sort` become buttons that set the signal. The grid does not sort: sort the rows, or ask the server to."},
				prop{"Busy(v)", "Marks the grid as loading (`aria-busy`): a veil covers the rows and a ring turns over them."},
				prop{"Toolbar(components...)", "What works on the list, above the titles and inside the frame: a search, the buttons that add or export, the chooser of columns."},
				prop{"Footer(components...)", "What closes the list, under the rows and inside the frame: the pages, most of the time."},
				prop{"Striped()", "Tints every other row, which helps the eye follow a wide one."},
				prop{"Lines()", "Draws a line between the columns of the rows, as the titles have."},
				prop{"MaxHeight(length)", "Past this height the rows scroll under the titles, which stay in place, as the totals do."},
				prop{"Empty(component)", "Shown in place of the rows when there are none and the grid is not busy."},
				prop{"ColumnChooser(label)", "Returns the button with the list of columns. `HiddenColumns()` is a signal with the hidden IDs, to remember the choice."},
				prop{"Caption(text)", "The accessible name of the table."},
			),
			props("Fields of GridColumn",
				prop{"ID, Title", "`ID` identifies the column in the chooser and in `HiddenColumns`; it defaults to the title."},
				prop{"Cell", "Renders the column for one row."},
				prop{"Pin", "`ui.PinStart` or `ui.PinEnd` keeps the column in view while the grid scrolls sideways. That is how an actions column is put on either side. Pinned columns need a `Width`."},
				prop{"Width", "A CSS width such as `180px`."},
				prop{"End", "Aligns the column to the end edge, for numbers and actions."},
				prop{"Sort", "The field name given to the sort signal when the header is clicked."},
				prop{"Hidden, Locked", "`Hidden` columns start hidden; `Locked` ones cannot be hidden."},
			),
			api("ResizeColumns ReorderColumns HeaderFilters ColumnMenu GroupRows GroupTotals EditRows ColumnFilters ColumnFooters SortMany VirtualRows",
				prop{"ResizeColumns(grid, widths)", "A bar at the end of each title changes the width of its column. `widths` is a signal with what the user chose, to remember it; nil for a grid that does not."},
				prop{"ReorderColumns(grid, order)", "Titles are dragged onto one another, or moved with Alt and the arrows. `order` is a signal with the IDs in order; nil for a grid that does not remember."},
				prop{"HeaderFilters(grid, filters)", "A funnel in the title of a column opens its filter, with conditions by the kind of value: see “Filters and totals”."},
				prop{"ColumnMenu(grid)", "A menu in each title: sort, pin to a side and hide: see “Filters and totals”."},
				prop{"GroupRows(grid, by, values)", "A band over the titles where a title is dropped to group the rows by its column, with groups that open and close: see “Filters and totals”."},
				prop{"GroupTotals(grid, totals)", "A row of totals under each group."},
				prop{"EditRows(grid, fields, save)", "A whole row edited in place, with buttons that save and cancel, and new rows from the toolbar: see “Filters and totals”."},
				prop{"ColumnFilters, ColumnFooters, SortMany", "Filters under the titles, totals under the rows and sorting by several columns: see “Filters and totals”."},
				prop{"VirtualRows(grid, rowHeight, height)", "Only the rows in view are built: see “Long lists”."},
			),
			api("NewSelection Selection SelectionBar"),
			api("RowEditor FilterByText FilterByNumber FilterByChoice EndlessRows"),
			prose("Like `Table`, the grid shows the page of rows it is given. Prefer `Table` when none of this is needed: it is lighter. What not every grid needs is a function that takes the grid and not a method, so that a grid without it does not carry its code."),
		),
		section("Keyboard and accessibility",
			prose("The grid is a native table named by `Caption`. Checkboxes, sort buttons, menus and the buttons of rows are reached with Tab. Name the checkboxes with `SelectionLabels`. A title that can be moved takes Alt and the arrows, and the bar that resizes it takes the arrows."),
		),
		section("Related components", related("table", "dataview", "remote", "virtual", "pagination")),
	)
}
