//go:build js && wasm

package main

import (
	"sort"
	"strconv"
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

// ledgerServer stands for a server: it searches, filters, sorts and pages
// the ledger, and answers a little later. asked counts its requests.
func ledgerServer(all []ledgerEntry, asked *reactive.Signal[int]) func(q ui.RemoteQuery, done func([]ledgerEntry, int, error)) func() {
	return func(q ui.RemoteQuery, done func([]ledgerEntry, int, error)) func() {
		asked.Set(asked.Get() + 1)
		return dom.SetTimeout(250, func() {
			var found []ledgerEntry
			for _, e := range all {
				if strings.Contains(strings.ToLower(e.Account), strings.ToLower(q.Search)) &&
					(q.Filters["city"] == "" || q.Filters["city"] == e.City) {
					found = append(found, e)
				}
			}
			if q.Sort.Field != "" {
				sort.SliceStable(found, func(i, j int) bool {
					a, b := found[i], found[j]
					if q.Sort.Desc {
						a, b = b, a
					}
					if q.Sort.Field == "amount" {
						return a.Amount < b.Amount
					}
					return a.Account < b.Account
				})
			}
			from := min((q.Page-1)*q.PageSize, len(found))
			done(found[from:min(from+q.PageSize, len(found))], len(found), nil)
		})
	}
}

func remotePage() ui.Component {
	return core.Func(func(ctx *core.Context) core.Component {
		sc := ctx.Scope()
		all := ledger(2000)
		columns := func() []ui.GridColumn[ledgerEntry] {
			return []ui.GridColumn[ledgerEntry]{
				{ID: "account", Title: "Account", Sort: "account", Cell: func(e ledgerEntry) ui.Component { return ui.Text(e.Account) }},
				{ID: "city", Title: "City", Cell: func(e ledgerEntry) ui.Component { return ui.Text(e.City) }},
				{ID: "amount", Title: "Amount", Sort: "amount", End: true, Cell: func(e ledgerEntry) ui.Component { return ui.Text(strconv.Itoa(e.Amount)) }},
			}
		}
		key := func(e ledgerEntry) int { return e.ID }
		requests := func(asked *reactive.Signal[int]) ui.Component {
			return ui.TextFunc[int](asked, func(n int) string { return strconv.Itoa(n) + " requests" }).Muted().Attr("data-testid", "remote-requests")
		}

		// Pages.
		askedPages := reactive.NewSignal(0)
		paged := ui.NewRemoteView(sc, ledgerServer(all, askedPages)).PageSize(8)

		// Endless.
		askedEndless := reactive.NewSignal(0)
		feed := ui.NewRemoteView(sc, ledgerServer(all, askedEndless)).PageSize(30).Endless()

		// The least: a table of one page and the buttons that ask for another.
		basic := ui.NewRemoteView(sc, ledgerServer(all, reactive.NewSignal(0))).PageSize(5)

		return component("RemoteView",
			"A list too long to bring whole: the server searches, sorts and pages it, and the screen asks for what it shows.",
			section("Basic usage",
				example(
					ui.VBox(
						ui.Table(basic.Rows(), key,
							ui.Column[ledgerEntry]{Title: "Account", Cell: func(e ledgerEntry) ui.Component { return ui.Text(e.Account) }},
							ui.Column[ledgerEntry]{Title: "City", Cell: func(e ledgerEntry) ui.Component { return ui.Text(e.City) }},
						).Caption("Ledger, a page at a time").Busy(basic.Loading()).Class("doc-rows-5"),
						ui.HBox(ui.Spacer(), ui.Pagination(basic.Page(), basic.Pages())),
					).Gap(12).Attr("data-testid", "remote-basic"),
					`
package main

import (
    "github.com/soproui/sopro/client"
    "github.com/soproui/sopro/core"
    "github.com/soproui/sopro/ui"
)

type Entry struct {
    ID            int
    Account, City string
}

func Ledger(api *client.Client) ui.Component {
    return core.Func(func(ctx *core.Context) ui.Component {
        // Asks for one page; what it returns cancels the request.
        list := ui.NewRemoteView(ctx.Scope(), func(q ui.RemoteQuery, done func([]Entry, int, error)) func() {
            return client.Get(api, "/entries?"+encode(q), func(p client.Page[Entry], err error) {
                done(p.Items, p.Total, err)
            })
        }).PageSize(5)
        return ui.VBox(
            ui.Table(list.Rows(), func(e Entry) int { return e.ID },
                ui.Column[Entry]{Title: "Account", Cell: func(e Entry) ui.Component { return ui.Text(e.Account) }},
                ui.Column[Entry]{Title: "City", Cell: func(e Entry) ui.Component { return ui.Text(e.City) }},
            ).Caption("Ledger, a page at a time").Busy(list.Loading()),
            ui.HBox(ui.Spacer(), ui.Pagination(list.Page(), list.Pages())),
        ).Gap(12)
    })
}`),
			),
			section("Pages",
				example(
					ui.VBox(
						ui.DataGrid(paged.Rows(), key, columns()...).Caption("Ledger, by pages").Class("doc-rows-8").
							Sort(paged.Sort()).Busy(paged.Loading()).Empty(ui.Text("Nothing found.")).Striped().
							Toolbar(
								ui.Box(ui.FilterText(paged.Search(), "Search accounts")).Width(ui.Px(220)),
								ui.Box(ui.FilterSelect(paged.Filter("city"), "City", "Any city",
									ui.Option{Value: "Lisbon", Label: "Lisbon"}, ui.Option{Value: "Porto", Label: "Porto"},
									ui.Option{Value: "Recife", Label: "Recife"})).Width(ui.Px(160)),
								ui.Spacer(),
								requests(askedPages),
							).
							Footer(
								ui.TextFunc[int](paged.Count(), func(n int) string { return strconv.Itoa(n) + " entries" }).Muted().Attr("data-testid", "remote-count"),
								ui.Pager(paged.Page(), paged.Pages()),
							),
					).Gap(12).Attr("data-testid", "remote-pages"),
					`
list := ui.NewRemoteView(ctx.Scope(), func(q ui.RemoteQuery, done func([]Entry, int, error)) func() {
    return client.Get(api, "/entries?"+encode(q), func(p client.Page[Entry], err error) {
        done(p.Items, p.Total, err)
    })
}).PageSize(8)

ui.DataGrid(list.Rows(), key, columns...).Sort(list.Sort()).Busy(list.Loading()).
    Toolbar(
        ui.FilterText(list.Search(), "Search accounts"),
        ui.FilterSelect(list.Filter("city"), "City", "Any city", cities...),
    ).
    Footer(ui.Pager(list.Page(), list.Pages()))`),
				prose("`NewRemoteView` takes the function that asks for one page: it gets the query, calls `done` with the rows, the size of the whole list and the error, and returns what cancels the request. The view has the names of `DataView`, so the grid, the filters and the pagination are the same for rows in memory and rows on a server."),
				list(
					"One change, one request. A new search, filter or order goes back to the first page in the same request.",
					"The search and the filters wait 300 ms of quiet before asking; `Delay` changes it. The page and the order ask at once.",
					"A request overtaken by another is canceled, and an answer that comes late is ignored. Type fast and watch the count of requests.",
					"Nothing is asked for what is already shown. `Reload` asks again, after the application changed something on the server.",
					"The first request leaves when the code that created the view has finished: set the page, the order and the filters read from the address right after creating it.",
					"`Query()` is the last query sent: follow it to write the address. `Failed()` and `Err()` tell of a request that failed; the rows of before stay.",
				),
			),
			section("A list that grows",
				example(
					ui.VBox(
						ui.HBox(
							ui.TextFunc[[]ledgerEntry](feed.Rows(), func(rows []ledgerEntry) string { return strconv.Itoa(len(rows)) + " rows on the page" }).Muted().Attr("data-testid", "remote-loaded"),
							ui.Spacer(),
							requests(askedEndless),
						).Align(ui.AlignCenter),
						ui.EndlessRows(
							ui.DataGrid(feed.Rows(), key, columns()...).Caption("Ledger, endless").Sort(feed.Sort()).Busy(feed.Loading()).Class("doc-rows-fill"),
							feed, ui.Px(320)),
					).Gap(12).Attr("data-testid", "remote-endless"),
					`
feed := ui.NewRemoteView(ctx.Scope(), load).PageSize(30).Endless()

ui.EndlessRows(
    ui.DataGrid(feed.Rows(), key, columns...).Sort(feed.Sort()).Busy(feed.Loading()),
    feed, ui.Px(320))`),
				prose("`Endless` makes the rows add up, and `EndlessRows` gives the grid a height and asks for the next page a little before its last row. The button under the rows does the same for who does not scroll."),
				list(
					"A new search, filter or order starts over from the first page.",
					"`More()` asks for the next page and `HasMore()` tells whether there is one, for a list that is not a grid.",
					"Every row asked for stays on the page. For a list read to its end by the thousands, pages are lighter.",
				),
			),
			remoteSections(sc),
			section("Properties and methods",
				api("NewRemoteView RemoteView EndlessRows",
					prop{"NewRemoteView(scope, load)", "A view of a list on a server."},
					prop{"PageSize(rows) / Delay(ms) / Endless()", "Rows a page, the wait of the search, and rows that add up."},
					prop{"Search() / Filter(field) / Sort() / Page()", "What is asked for, as signals to bind."},
					prop{"Rows() / Count() / Pages()", "What the server answered."},
					prop{"Loading() / Failed() / Err()", "Where the request is."},
					prop{"Query()", "The last query sent."},
					prop{"Reload()", "Asks again for what is shown."},
					prop{"More() / HasMore()", "The next page of an endless view."},
					prop{"EndlessRows(grid, view, height)", "A grid that asks for more as its end is reached."},
				),
			),
			section("Keyboard and accessibility",
				prose("A RemoteView has no screen of its own. Give `Loading` to `Busy`, so that the change is told, and show `Err` in an `Alert`, which is announced."),
			),
			section("Related components", related("dataview", "grid", "virtual", "pagination")),
		)
	})
}
