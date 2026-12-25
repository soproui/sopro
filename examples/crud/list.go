//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/client"
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

const pageSize = 10

// customerList is the paginated, searchable and sortable list.
//
// Its state (page, search and order) lives in the URL query, so a reload or
// a shared link shows the same list. One signal holds the whole query; any
// change to it starts one request, and client.Resource cancels the previous
// one and ignores answers that arrive late.
func customerList() ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		sc := ctx.Scope()
		initial := client.ParseQuery(app.Location().Get().Query)
		initial.Page = max(initial.Page, 1)
		initial.PageSize = pageSize
		query := reactive.NewSignal(initial)

		// The widgets own small signals; these effects fold them into query.
		page := reactive.NewSignal(initial.Page)
		sort := reactive.NewSignal(ui.SortBy{Field: initial.Sort, Desc: initial.Desc})
		filters := ui.NewForm()
		search := ui.NewField(filters, "q", initial.Search)
		term := ui.Debounce(sc, search, 300)

		reactive.NewEffect(sc, func() {
			query.Update(func(q client.Query) client.Query { q.Page = page.Get(); return q })
		}, page)
		restart := func(change func(q *client.Query)) {
			reactive.Batch(func() {
				query.Update(func(q client.Query) client.Query {
					change(&q)
					if q != query.Get() {
						q.Page = 1 // a different list starts at its first page
					}
					return q
				})
				page.Set(query.Get().Page)
			})
		}
		reactive.NewEffect(sc, func() {
			restart(func(q *client.Query) { q.Search = term.Get() })
		}, term)
		reactive.NewEffect(sc, func() {
			restart(func(q *client.Query) { q.Sort, q.Desc = sort.Get().Field, sort.Get().Desc })
		}, sort)

		// Keep the URL in step, without adding history entries.
		reactive.NewEffect(sc, func() {
			q := query.Get()
			q.PageSize = 0
			url := "/customers"
			if enc := q.Encode(); enc != "" {
				url += "?" + enc
			}
			if app.Path().Get() == "/customers" {
				app.Replace(url)
			}
		}, query)

		list := client.NewResource(sc, func(done func(client.Page[Customer], error)) func() {
			return client.Get(api, "/customers?"+query.Get().Encode(), done)
		}, query)

		rows := reactive.NewComputedFunc(sc, func() []Customer { return list.Data().Get().Items }, nil, list.Data())
		pages := reactive.NewComputed(sc, func() int { return list.Data().Get().Pages() }, list.Data())
		loading := reactive.NewComputed(sc, func() bool { return list.State().Get() == client.Loading }, list.State())
		failed := reactive.NewComputed(sc, func() bool { return list.State().Get() == client.Failed }, list.State())
		// The server answers a page past the end with the last page.
		reactive.NewEffect(sc, func() {
			if p := list.Data().Get().Page; p > 0 {
				page.Set(p)
			}
		}, list.Data())

		// Deletion: the row button chooses the target, the dialog confirms.
		target := reactive.NewSignal(Customer{})
		confirming := reactive.NewSignal(false)
		var cancelDelete func()
		ctx.OnCleanup(func() {
			if cancelDelete != nil {
				cancelDelete()
			}
		})
		remove := func() {
			c := target.Get()
			cancelDelete = api.Do("DELETE", "/customers/"+strconv.Itoa(c.ID), nil, func(err error) {
				cancelDelete = nil
				if err != nil {
					toasts.Error("Could not delete " + c.Name + ": " + err.Error())
					return
				}
				toasts.Success(c.Name + " was deleted")
				list.Reload()
			})
		}

		table := ui.Table(rows, func(c Customer) int { return c.ID },
			ui.Column[Customer]{Title: "Name", Sort: "name", Cell: func(c Customer) ui.Component {
				return ui.HBox(ui.Avatar(c.Name).Size(ui.Small), ui.Text(c.Name).Bold()).Gap(10).Align(ui.AlignCenter)
			}},
			ui.Column[Customer]{Title: "E-mail", Sort: "email", Cell: func(c Customer) ui.Component {
				return ui.Text(c.Email).Muted()
			}},
			ui.Column[Customer]{Title: "Plan", Sort: "plan", Cell: func(c Customer) ui.Component {
				return ui.Badge(c.Plan)
			}},
			ui.Column[Customer]{Title: "Status", Cell: func(c Customer) ui.Component {
				if c.Active {
					return ui.Badge("active").Variant(ui.Success)
				}
				return ui.Badge("inactive").Variant(ui.Warning)
			}},
			ui.Column[Customer]{Title: "Actions", End: true, Width: "96px", Cell: func(c Customer) ui.Component {
				return ui.HBox(
					ui.IconButton(icons.Pencil()).Label("Edit "+c.Name).Variant(ui.Ghost).Size(ui.Small).
						OnClick(func() { navigate("/customers/" + strconv.Itoa(c.ID)) }),
					ui.IconButton(icons.Trash()).Label("Delete "+c.Name).Variant(ui.Ghost).Size(ui.Small).
						OnClick(func() {
							target.Set(c)
							confirming.Set(true)
						}),
				).Gap(4).Justify(ui.JustifyEnd)
			}},
		).Caption("Customers").Busy(loading).Sort(sort).Class("customers-table").
			Empty(ui.EmptyState("No customers found", "Try a different search, or add a customer.",
				ui.Button("Clear search").Attr(testID("clear-search")).OnClick(func() { search.Set("") })))

		total := ui.TextFunc(list.Data(), func(p client.Page[Customer]) string {
			if p.Total == 1 {
				return "1 customer"
			}
			return strconv.Itoa(p.Total) + " customers"
		}).Muted().Attr(testID("total"))

		return ui.VBox(
			ui.HBox(
				title("Customers"),
				ui.Spacer(),
				ui.Button("New customer").Variant(ui.Primary).Icon(icons.Plus()).Attr(testID("new")).
					OnClick(func() { navigate("/customers/new") }),
			).Align(ui.AlignCenter).Gap(12).Wrap(),
			ui.Card(
				ui.HBox(
					ui.Box(ui.Input(search).Label("Search").Type("search").
						Placeholder("Name or e-mail").Attr(testID("search"))).Grow(1).MaxWidth(ui.Px(360)),
					core.If(loading, ui.Spinner("Loading customers").Size(ui.Small), nil),
				).Gap(12).Align(ui.AlignEnd),
				core.If(failed, core.Func(func(*core.Context) ui.Component {
					return errorBox(list.Err(), list.Reload)
				}), nil),
				table,
				ui.HBox(total, ui.Spacer(), ui.Pagination(page, pages)).Align(ui.AlignCenter).Gap(12).Wrap(),
			).Class("sopro-v").Gap(16),
			ui.ConfirmDialog(confirming, "Delete customer?", remove,
				ui.TextFunc(target, func(c Customer) string {
					return c.Name + " will be removed permanently. This cannot be undone."
				}),
			).Labels("Delete", "Cancel").Danger(),
		).Gap(24)
	})
}
