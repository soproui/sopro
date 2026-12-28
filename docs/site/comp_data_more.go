//go:build js && wasm

package main

import (
	"errors"
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/internal/num"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

// More capabilities of Tree, Pagination, VirtualList, DataView and
// RemoteView, after the first examples of their pages.

// ---- Tree ----

func treeSections() ui.Component {
	last := reactive.NewSignal("Nothing activated")
	chosen := reactive.NewSignal("north")
	nodes := func() []ui.TreeNode {
		return []ui.TreeNode{
			{ID: "regions", Label: "Regions", Open: true, Icon: func() ui.Component { return icons.Folder() }, Children: []ui.TreeNode{
				{ID: "north", Label: "North", Icon: func() ui.Component { return icons.Users() }},
				{ID: "south", Label: "South", Icon: func() ui.Component { return icons.Users() }},
			}},
		}
	}
	return section("Icons, activation and class",
		example(
			ui.VBox(
				ui.Tree(nodes()...).Label("Sales regions").Selected(chosen).Class("doc-wide").
					OnActivate(func(id string) { last.Set("Activated " + id) }),
				ui.TextValue[string](last).Muted(),
			).Gap(8).MaxWidth(ui.Px(320)),
			`
folder := func() ui.Component { return icons.Folder() }

ui.Tree(
    ui.TreeNode{ID: "regions", Label: "Regions", Open: true, Icon: folder, Children: children},
).Label("Sales regions").
    Selected(chosen).
    Class("doc-wide").
    OnActivate(func(id string) { open(id) }) // a click, Enter or Space`),
	)
}

// ---- Pagination ----

type paginationState struct {
	pages      string
	portuguese bool
}

func paginationStatus(page, pages int) string {
	return strconv.Itoa(page) + " de " + strconv.Itoa(pages)
}

func paginationSections() ui.Component {
	page := reactive.NewSignal(1)
	pages := reactive.NewSignal(3)
	k := newKnobs()
	count := k.pick("Pages", "5", "1", "40")
	texts := k.flag("Texts of your own", false)
	return sections(
		section("Texts of your own",
			example(
				ui.Pagination(page, pages).Labels("Paginação", "Anterior", "Próxima", paginationStatus),
				`
status := func(page, pages int) string { return strconv.Itoa(page) + " de " + strconv.Itoa(pages) }

ui.Pagination(page, pages).Labels("Paginação", "Anterior", "Próxima", status)`),
			prose("Without `Labels` the texts come from the locale."),
		),
		section("Playground",
			playground("pagination-play", k,
				func() paginationState { return paginationState{count.Get(), texts.Get()} },
				func(s paginationState) ui.Component {
					n, _ := num.Atoi(s.pages)
					p := ui.Pagination(reactive.NewSignal(1), reactive.NewSignal(n))
					if s.portuguese {
						p.Labels("Paginação", "Anterior", "Próxima", paginationStatus)
					}
					return p
				},
				func(s paginationState) string {
					return lines(
						"page := reactive.NewSignal(1)",
						"pages := reactive.NewSignal("+s.pages+")",
						" ",
						"ui.Pagination(page, pages)"+when(s.portuguese, `.Labels("Paginação", "Anterior", "Próxima", status)`),
					)
				}),
		),
	)
}

// ---- VirtualList ----

type virtualState struct {
	height, extra string
	rows          bool
}

func virtualRow(a account) ui.Component {
	return ui.HBox(
		ui.Avatar(a.Name).Size(ui.Small),
		ui.Box(ui.Text(a.Name)).Grow(1),
		tablePlan(a),
		ui.IconButton(icons.Pencil()).Label("Edit "+a.Name).Size(ui.Small).Variant(ui.Ghost).OnClick(func() { toasts.Info("Edit " + a.Name) }),
		tableDropdown(a.Name),
	).Gap(8).Align(ui.AlignCenter).Height(ui.Px(44)).Class("doc-row")
}

func virtualPeople(n int) []account {
	names := []string{"Ana", "Rui", "Lia", "Tom"}
	plans := []string{"Team", "Free", "Enterprise"}
	out := make([]account, n)
	for i := range out {
		out[i] = account{i + 1, names[i%len(names)] + " " + strconv.Itoa(i+1), plans[i%3], "", "", 0}
	}
	return out
}

func virtualSections() ui.Component {
	people := reactive.NewSignalFunc(virtualPeople(1000), nil)
	none := reactive.NewSignalFunc([]account{}, nil)
	k := newKnobs()
	height := k.pick("Height", "240", "160", "360")
	extra := k.pick("Overscan", "6", "0", "20")
	rows := k.flag("With rows", true)
	return sections(
		section("What fits in a row",
			example(
				ui.VirtualList(people, tableKey, 44, func(a account) ui.Component {
					return ui.ContextMenu("Menu of "+a.Name, virtualRow(a),
						ui.MenuItem("Open").OnClick(func() { toasts.Info("Open " + a.Name) }))
				}).Label("People").Height(ui.Px(264)).Class("doc-list"),
				`
ui.VirtualList(people, key, 44, func(p Person) ui.Component {
    row := ui.HBox(
        ui.Avatar(p.Name).Size(ui.Small),
        ui.Box(ui.Text(p.Name)).Grow(1),
        ui.Badge(p.Plan),
        ui.IconButton(icons.Pencil()).Label("Edit "+p.Name).Size(ui.Small),
        ui.Dropdown(icons.MoreVertical(), ui.MenuItem("Remove")).Label("Actions of "+p.Name),
    ).Height(ui.Px(44))
    return ui.ContextMenu("Menu of "+p.Name, row, ui.MenuItem("Open"))
}).Label("People").Height(ui.Px(264))`),
			prose("What a row returns is cut to the height of the row. A text button fits too; on a narrow screen, keep few controls and put the rest in the menu."),
		),
		section("Nothing to show",
			example(
				ui.VirtualList(none, tableKey, 44, virtualRow).Label("No people").Height(ui.Px(200)).
					Empty(ui.EmptyState("No people", "Nobody matches the search.")).Class("doc-list"),
				`
ui.VirtualList(none, key, 44, row).Label("No people").Height(ui.Px(200)).
    Empty(ui.EmptyState("No people", "Nobody matches the search.")).
    Class("doc-list")`),
		),
		section("Playground",
			playground("virtual-play", k,
				func() virtualState { return virtualState{height.Get(), extra.Get(), rows.Get()} },
				func(s virtualState) ui.Component {
					h, _ := num.Atoi(s.height)
					n, _ := num.Atoi(s.extra)
					var items reactive.Value[[]account] = none
					if s.rows {
						items = people
					}
					return ui.VirtualList(items, tableKey, 44, virtualRow).Label("People, to try").
						Height(ui.Px(h)).Overscan(n).Empty(ui.Text("Nothing here.")).Class("doc-list")
				},
				func(s virtualState) string {
					return lines(
						"ui.VirtualList(people, key, 44, row).",
						"    Height(ui.Px("+s.height+")).",
						"    Overscan("+s.extra+"). // rows built beyond each end",
						`    Empty(ui.Text("Nothing here."))`,
						when(!s.rows, "people.Set(nil)"),
					)
				}),
		),
	)
}

// ---- DataView ----

type dataViewState struct {
	size   string
	search bool
}

func dataViewPlan(plan string) int {
	switch plan {
	case "Free":
		return 0
	case "Team":
		return 1
	}
	return 2
}

func dataViewSections() ui.Component {
	people := reactive.NewSignalFunc(gridCustomers(), nil)

	own := ui.NewDataView(nil, people).
		Compare("plan", func(a, b account) bool { return dataViewPlan(a.Plan) < dataViewPlan(b.Plan) }).
		Match("plan", func(a account, q string) bool { return a.Plan == q })
	own.PageSize().Set(4)
	ownCols := []ui.GridColumn[account]{
		{ID: "name", Title: "Customer", Cell: tableWho},
		{ID: "plan", Title: "Plan", Sort: "plan", Cell: tablePlan},
	}

	driven := gridView()
	sum := reactive.NewComputed(nil, func() string {
		total := 0
		for _, a := range driven.Filtered().Get() {
			total += a.Orders
		}
		return strconv.Itoa(total) + " orders"
	}, driven.Filtered())

	rich := gridView()
	rich.PageSize().Set(3)

	k := newKnobs()
	size := k.pick("Rows a page", "4", "0", "8")
	search := k.flag("Search box", true)

	return sections(
		section("Your own order and filter",
			example(
				ui.VBox(
					ui.HBox(
						ui.Chip("All").Choice(own.Filter("plan"), ""),
						ui.Chip("Free").Choice(own.Filter("plan"), "Free"),
						ui.Chip("Enterprise").Choice(own.Filter("plan"), "Enterprise"),
					).Gap(8).Wrap(),
					ui.DataGrid(own.Rows(), tableKey, ownCols...).Caption("Customers by plan").Sort(own.Sort()).
						Footer(ui.Pager(own.Page(), own.Pages())),
				).Gap(10),
				`
view := ui.NewDataView(ctx.Scope(), customers).
    Compare("plan", func(a, b Customer) bool { return rank(a.Plan) < rank(b.Plan) }).
    Match("plan", func(c Customer, query string) bool { return c.Plan == query })

ui.Chip("Free").Choice(view.Filter("plan"), "Free")`),
		),
		section("Driving the view from code",
			example(
				ui.VBox(
					ui.HBox(
						ui.Button("Search “porto”").Size(ui.Small).OnClick(func() { driven.Search().Set("porto") }),
						ui.Button("By city, then orders").Size(ui.Small).OnClick(func() {
							driven.Sorts().Set([]ui.SortBy{{Field: "city"}, {Field: "orders", Desc: true}})
						}),
						ui.Button("Clear").Size(ui.Small).Variant(ui.Ghost).OnClick(driven.ClearFilters),
					).Gap(8).Wrap(),
					ui.HBox(
						ui.TextFunc(driven.Count(), func(n int) string { return strconv.Itoa(n) + " customers" }).Bold(),
						ui.TextValue[string](sum).Muted(),
					).Gap(12).Wrap(),
					ui.Table(driven.Filtered(), tableKey,
						ui.Column[account]{Title: "Customer", Cell: gridText(func(a account) string { return a.Name })},
						ui.Column[account]{Title: "City", Cell: gridText(func(a account) string { return a.City })},
						ui.Column[account]{Title: "Orders", End: true, Cell: gridText(func(a account) string { return strconv.Itoa(a.Orders) })},
					).Caption("Customers driven from code").Class("doc-wide"),
					ui.Text("MatchText(\"Porto\", \"^po\"): "+strconv.FormatBool(ui.MatchText("Porto", "^po"))).Muted(),
				).Gap(10),
				`
view.Search().Set("porto")
view.Sorts().Set([]ui.SortBy{{Field: "city"}, {Field: "orders", Desc: true}})
view.ClearFilters()

view.Count()    // how many rows pass
view.Filtered() // all of them, in order: totals, exports
ui.MatchText("Porto", "^po") // the rule of a text filter`),
		),
		section("What fits in a row",
			example(
				ui.VBox(
					ui.Box(ui.FilterText(rich.Search(), "Search by name or city")).Width(ui.Px(220)),
					ui.DataGrid(rich.Rows(), tableKey, tableGridColumns()...).Caption("Customers, searched, with actions").
						Footer(ui.Pager(rich.Page(), rich.Pages())),
				).Gap(10),
				imported(tableRowSource+`
ui.DataGrid(view.Rows(), key,
    ui.GridColumn[Customer]{ID: "name", Title: "Customer", Cell: name},
    ui.GridColumn[Customer]{ID: "plan", Title: "Plan", Cell: plan},
    ui.GridColumn[Customer]{ID: "actions", Title: "Actions", End: true, Cell: actions},
).Footer(ui.Pager(view.Page(), view.Pages()))`, "ui", "ui/icons")),
		),
		section("Editing and exporting from code",
			example(dataViewExportDemo(),
				`
editor := ui.EditRows(grid, fields, save)

editor.Add(Customer{})
editor.Edit(first)
editor.Editing() // whether a row is open
editor.Save()
editor.Cancel()

ui.CSVWith(";", view.Filtered().Get(),
    ui.CSVColumn[Customer]{Title: "Customer", Value: func(c Customer) string { return c.Name }})`),
			example(dataViewCellDemo(),
				`
ui.EditCell(city, store).Label("City").
    Options(ui.Option{Value: "Lisbon", Label: "Lisbon"}, ui.Option{Value: "Porto", Label: "Porto"})`),
		),
		section("Playground",
			playground("dataview-play", k,
				func() dataViewState { return dataViewState{size.Get(), search.Get()} },
				func(s dataViewState) ui.Component {
					return core.Func(func(ctx *core.Context) ui.Component {
						view := ui.NewDataView(ctx.Scope(), people).Text("name", func(a account) string { return a.Name })
						n, _ := num.Atoi(s.size)
						view.PageSize().Set(n)
						grid := ui.DataGrid(view.Rows(), tableKey, gridPlainColumns()[:1]...).Caption("Customers, to try").
							MaxHeight(ui.Px(320)).Footer(ui.Pager(view.Page(), view.Pages()).Items(view.Count(), view.PageSize()))
						if s.search {
							grid.Toolbar(ui.FilterText(view.Search(), "Search customers"))
						}
						return grid
					})
				},
				func(s dataViewState) string {
					return lines(
						`view := ui.NewDataView(ctx.Scope(), customers).Text("name", name)`,
						"view.PageSize().Set("+s.size+") // 0 is every row",
						" ",
						"ui.DataGrid(view.Rows(), key, columns...).",
						when(s.search, `    Toolbar(ui.FilterText(view.Search(), "Search customers")).`),
						"    Footer(ui.Pager(view.Page(), view.Pages()).Items(view.Count(), view.PageSize()))",
					)
				}),
		),
	)
}

// dataViewExportDemo edits rows and writes them as text separated by
// semicolons.
func dataViewExportDemo() ui.Component {
	written := reactive.NewSignal("")
	return ui.VBox(
		gridEditDemo(),
		ui.HBox(ui.Button("Write as CSV").Size(ui.Small).OnClick(func() {
			written.Set(ui.CSVWith(";", tablePeople(),
				ui.CSVColumn[account]{Title: "Customer", Value: func(a account) string { return a.Name }}))
		})),
		ui.TextValue[string](written).Muted(),
	).Gap(10)
}

// dataViewCellDemo edits one value with a choice.
func dataViewCellDemo() ui.Component {
	city := reactive.NewSignal("Porto")
	return ui.HBox(
		ui.EditCell(city.Get(), func(v string) string {
			city.Set(v)
			return ""
		}).Label("City").Options(ui.Option{Value: "Lisbon", Label: "Lisbon"}, ui.Option{Value: "Porto", Label: "Porto"}),
		ui.TextValue[string](city).Muted(),
	).Gap(12).Align(ui.AlignCenter)
}

// ---- RemoteView ----

type remoteState struct{ size, delay string }

// remoteFlaky is a server that fails while broken is true.
func remoteFlaky(broken *reactive.Signal[bool]) func(ui.RemoteQuery, func([]ledgerEntry, int, error)) func() {
	serve := ledgerServer(ledger(40), reactive.NewSignal(0))
	return func(q ui.RemoteQuery, done func([]ledgerEntry, int, error)) func() {
		if broken.Get() {
			return dom.SetTimeout(250, func() { done(nil, 0, errors.New("The server did not answer.")) })
		}
		return serve(q, done)
	}
}

func remoteColumns() []ui.Column[ledgerEntry] {
	return []ui.Column[ledgerEntry]{
		{Title: "Account", Cell: func(e ledgerEntry) ui.Component { return ui.Text(e.Account) }},
		{Title: "City", Cell: func(e ledgerEntry) ui.Component { return ui.Text(e.City) }},
	}
}

func remoteSections(sc *reactive.Scope) ui.Component {
	key := func(e ledgerEntry) int { return e.ID }

	broken := reactive.NewSignal(false)
	list := ui.NewRemoteView(sc, remoteFlaky(broken)).PageSize(4).Delay(600)
	asked := reactive.NewComputed(sc, func() string {
		q := list.Query().Get()
		return "Last query: page " + strconv.Itoa(q.Page) + ", search “" + q.Search + "”"
	}, list.Query())

	more := ui.NewRemoteView(sc, ledgerServer(ledger(12), reactive.NewSignal(0))).PageSize(4).Endless()
	none := reactive.NewComputed(sc, func() bool { return !more.HasMore().Get() || more.Loading().Get() }, more.HasMore(), more.Loading())

	rich := ui.NewRemoteView(sc, ledgerServer(ledger(40), reactive.NewSignal(0))).PageSize(4)

	k := newKnobs()
	size := k.pick("Rows a page", "4", "2", "10")
	delay := k.pick("Delay of the search", "300", "0", "1000")

	return sections(
		section("Waiting, failing and asking again",
			example(
				ui.VBox(
					ui.HBox(
						ui.Box(ui.FilterText(list.Search(), "Search, after 600 ms of quiet")).Width(ui.Px(240)),
						ui.Chip("Server down").Selected(broken),
						ui.Button("Reload").Size(ui.Small).OnClick(list.Reload),
					).Gap(8).Wrap().Align(ui.AlignCenter),
					core.Switch(list.Failed(), func(failed bool) core.Component {
						if !failed {
							return nil
						}
						return ui.Alert(ui.Danger, ui.Text(list.Err().Error()))
					}),
					ui.Table(list.Rows(), key, remoteColumns()...).Caption("Ledger of a server that may fail").
						Busy(list.Loading()).Empty(ui.Text("Nothing found.")).Class("doc-rows-4"),
					ui.Pagination(list.Page(), list.Pages()),
					ui.TextValue[string](asked).Muted(),
				).Gap(10),
				`
list := ui.NewRemoteView(ctx.Scope(), load).PageSize(4).Delay(600)

ui.Button("Reload").OnClick(func() { list.Reload() })

core.Switch(list.Failed(), func(failed bool) core.Component {
    if !failed {
        return nil
    }
    return ui.Alert(ui.Danger, ui.Text(list.Err().Error()))
})

q := list.Query().Get() // the last query sent`),
		),
		section("More rows from your own button",
			example(
				ui.VBox(
					ui.Table(more.Rows(), key, remoteColumns()...).Caption("Ledger, a few more at a time").Busy(more.Loading()).Class("doc-rows-4"),
					ui.HBox(
						ui.Button("Show more").Size(ui.Small).Disabled(none).OnClick(more.More),
						ui.TextFunc(more.Count(), func(n int) string { return "of " + strconv.Itoa(n) + " entries" }).Muted(),
					).Gap(10).Align(ui.AlignCenter),
				).Gap(10),
				`
list := ui.NewRemoteView(ctx.Scope(), load).PageSize(4).Endless()

ui.Table(list.Rows(), key, columns...).Busy(list.Loading())
ui.Button("Show more").OnClick(func() { list.More() }) // disable it when list.HasMore() is false
ui.TextFunc(list.Count(), totalText)`),
		),
		section("What fits in a row",
			example(
				ui.Box(ui.Table(rich.Rows(), key,
					ui.Column[ledgerEntry]{Title: "Account", Cell: func(e ledgerEntry) ui.Component {
						return ui.ContextMenu("Menu of "+e.Account,
							ui.HBox(ui.Avatar(e.Account).Size(ui.Small), ui.Text(e.Account)).Gap(8).Align(ui.AlignCenter),
							ui.MenuItem("Open").OnClick(func() { toasts.Info("Open " + e.Account) }))
					}},
					ui.Column[ledgerEntry]{Title: "City", Cell: func(e ledgerEntry) ui.Component { return ui.Badge(e.City) }},
					ui.Column[ledgerEntry]{Title: "Actions", End: true, Cell: func(e ledgerEntry) ui.Component {
						return tableButtons(account{ID: e.ID, Name: e.Account})
					}},
				).Caption("Ledger of the server, with actions").Busy(rich.Loading()).Class("doc-rows-4")).MinHeight(ui.Px(232)),
				`
ui.Table(list.Rows(), key,
    ui.Column[Entry]{Title: "Account", Cell: func(e Entry) ui.Component {
        return ui.ContextMenu("Menu of "+e.Account,
            ui.HBox(ui.Avatar(e.Account).Size(ui.Small), ui.Text(e.Account)),
            ui.MenuItem("Open"))
    }},
    ui.Column[Entry]{Title: "City", Cell: func(e Entry) ui.Component { return ui.Badge(e.City) }},
    ui.Column[Entry]{Title: "Actions", End: true, Cell: actions}, // button, icon button, dropdown
)`),
			prose("After an action changes something on the server, call `Reload`."),
		),
		section("Playground",
			playground("remote-play", k,
				func() remoteState { return remoteState{size.Get(), delay.Get()} },
				func(s remoteState) ui.Component {
					return core.Func(func(ctx *core.Context) ui.Component {
						n, _ := num.Atoi(s.size)
						ms, _ := num.Atoi(s.delay)
						view := ui.NewRemoteView(ctx.Scope(), ledgerServer(ledger(40), reactive.NewSignal(0))).PageSize(n).Delay(ms)
						return ui.VBox(
							ui.FilterText(view.Search(), "Search accounts"),
							ui.Table(view.Rows(), key, remoteColumns()...).Caption("Ledger, to try").Busy(view.Loading()).Class("doc-rows-4"),
							ui.Pagination(view.Page(), view.Pages()),
						).Gap(10)
					})
				},
				func(s remoteState) string {
					return lines(
						"list := ui.NewRemoteView(ctx.Scope(), load).",
						"    PageSize("+s.size+").",
						"    Delay("+s.delay+") // of the search and the filters",
						" ",
						`ui.FilterText(list.Search(), "Search accounts")`,
						"ui.Table(list.Rows(), key, columns...).Busy(list.Loading())",
						"ui.Pagination(list.Page(), list.Pages())",
					)
				}),
		),
	)
}
