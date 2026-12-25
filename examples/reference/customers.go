//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/client"
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/router"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
	"github.com/soproui/sopro/ui/icons"
)

// customerQuery is the state of the list of customers: the paging contract
// plus the two filters of this screen.
type customerQuery struct {
	client.Query
	Plan, Active string
}

func (q customerQuery) encode() string {
	s := q.Query.Encode()
	add := func(name, value string) {
		if value == "" {
			return
		}
		if s != "" {
			s += "&"
		}
		s += name + "=" + router.Escape(value)
	}
	add("plan", q.Plan)
	add("active", q.Active)
	return s
}

// customersPage is the paginated list with search, filters and sorting, all
// done by the server. Its state lives in the URL query, so a reload or a
// shared link shows the same list.
func customersPage() ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		sc := ctx.Scope()
		raw := app.Location().Get().Query
		initial := customerQuery{client.ParseQuery(raw), router.QueryValue(raw, "plan"), router.QueryValue(raw, "active")}
		initial.Page, initial.PageSize = max(initial.Page, 1), 10
		query := reactive.NewSignal(initial)

		page := reactive.NewSignal(initial.Page)
		sort := reactive.NewSignal(ui.SortBy{Field: initial.Sort, Desc: initial.Desc})
		filters := ui.NewForm()
		search := ui.NewField(filters, "q", initial.Search)
		plan := ui.NewField(filters, "plan", initial.Plan)
		active := ui.NewField(filters, "active", initial.Active)
		term := ui.Debounce(sc, search, 300)

		reactive.NewEffect(sc, func() {
			query.Update(func(q customerQuery) customerQuery { q.Page = page.Get(); return q })
		}, page)
		reactive.NewEffect(sc, func() {
			reactive.Batch(func() {
				query.Update(func(q customerQuery) customerQuery {
					next := q
					next.Search, next.Plan, next.Active = term.Get(), plan.Get(), active.Get()
					next.Sort, next.Desc = sort.Get().Field, sort.Get().Desc
					if next != q {
						next.Page = 1 // a different list starts at its first page
					}
					return next
				})
				page.Set(query.Get().Page)
			})
		}, term, plan, active, sort)

		// Keep the URL in step, without adding history entries.
		reactive.NewEffect(sc, func() {
			q := query.Get()
			q.PageSize = 0
			url := "/customers"
			if enc := q.encode(); enc != "" {
				url += "?" + enc
			}
			if app.Path().Get() == "/customers" {
				app.Replace(url)
			}
		}, query)

		list := client.NewResource(sc, func(done func(client.Page[Customer], error)) func() {
			return client.Get(api, "/customers?"+query.Get().encode(), done)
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
		clear := func() {
			reactive.Batch(func() {
				search.Set("")
				plan.Set("")
				active.Set("")
			})
		}

		// Rows chosen for a bulk action. The set is by ID, so it survives
		// paging, sorting and filtering.
		selected := ui.NewSelection[int]()
		confirmingMany := reactive.NewSignal(false)
		var cancelMany func()
		ctx.OnCleanup(func() {
			if cancelMany != nil {
				cancelMany()
			}
		})
		// removeMany deletes the selected customers one request at a time:
		// the API has no bulk endpoint, and a failure stops the run with
		// what is left still selected.
		var removeNext func(ids []int, done int)
		removeNext = func(ids []int, done int) {
			if len(ids) == 0 {
				cancelMany = nil
				toasts.Success(count(done, "customer was", "customers were") + " deleted")
				list.Reload()
				return
			}
			cancelMany = api.Do("DELETE", "/customers/"+strconv.Itoa(ids[0]), nil, func(err error) {
				if err != nil && !client.IsStatus(err, 404) { // already gone is fine
					cancelMany = nil
					toasts.Error("Stopped after deleting " + strconv.Itoa(done) + ": " + err.Error())
					list.Reload()
					return
				}
				selected.Set(false, ids[0])
				removeNext(ids[1:], done+1)
			})
		}

		grid := ui.DataGrid(rows, func(c Customer) int { return c.ID },
			ui.GridColumn[Customer]{ID: "name", Title: "Name", Sort: "name", Pin: ui.PinStart, Width: "220px", Locked: true,
				Cell: func(c Customer) ui.Component {
					return ui.HBox(ui.Avatar(c.Name).Size(ui.Small), link("/customers/"+strconv.Itoa(c.ID), c.Name)).
						Gap(10).Align(ui.AlignCenter)
				}},
			ui.GridColumn[Customer]{ID: "email", Title: "E-mail", Sort: "email", Cell: func(c Customer) ui.Component {
				return ui.Text(c.Email).Muted()
			}},
			ui.GridColumn[Customer]{ID: "plan", Title: "Plan", Sort: "plan", Cell: func(c Customer) ui.Component {
				return ui.Badge(c.Plan)
			}},
			ui.GridColumn[Customer]{ID: "status", Title: "Status", Cell: func(c Customer) ui.Component {
				if c.Active {
					return ui.Badge("active").Variant(ui.Success)
				}
				return ui.Badge("inactive").Variant(ui.Warning)
			}},
			ui.GridColumn[Customer]{ID: "channel", Title: "Contact by", Hidden: true, Cell: func(c Customer) ui.Component {
				return ui.Text(c.Channel)
			}},
			ui.GridColumn[Customer]{ID: "actions", Title: "Actions", End: true, Width: "104px", Pin: ui.PinEnd, Locked: true,
				Cell: func(c Customer) ui.Component {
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
			MinWidth(ui.Px(760)).Cards().
			Selection(selected).
			SelectionLabels("Select every customer on this page", func(c Customer) string { return "Select " + c.Name }).
			Detail(customerPeek).DetailLabel("Show the latest orders").
			Empty(ui.EmptyState("No customers found", "Try a different search or filter, or add a customer.",
				ui.Button("Clear filters").Attr(testID("clear-filters")).OnClick(clear)))
		// The columns the user hid are a preference, kept like the others.
		if hidden, ok := dom.StorageGet(keyCustomerColumns); ok {
			grid.HiddenColumns().Set(hidden)
		}
		reactive.NewEffect(sc, func() {
			dom.StorageSet(keyCustomerColumns, grid.HiddenColumns().Get())
		}, grid.HiddenColumns())

		return ui.VBox(
			admin.PageHeader("Customers",
				ui.Button("New customer").Variant(ui.Primary).Icon(icons.Plus()).Attr(testID("new")).
					OnClick(func() { navigate("/customers/new") }),
			).Description("Search, filter and sort happen on the server; this page holds ten rows at a time."),
			ui.Card(
				ui.HBox(
					ui.Box(ui.Input(search).Label("Search").Type("search").
						Placeholder("Name or e-mail").Attr(testID("search"))).Grow(1).MaxWidth(ui.Px(320)),
					ui.Box(ui.Select(plan,
						ui.Option{Value: "", Label: "Any plan"},
						ui.Option{Value: "free", Label: "Free"},
						ui.Option{Value: "pro", Label: "Pro"},
						ui.Option{Value: "enterprise", Label: "Enterprise"},
					).Label("Plan").Attr(testID("plan-filter"))).MinWidth(ui.Px(150)),
					ui.Box(ui.Select(active,
						ui.Option{Value: "", Label: "Any status"},
						ui.Option{Value: "true", Label: "Active"},
						ui.Option{Value: "false", Label: "Inactive"},
					).Label("Status").Attr(testID("active-filter"))).MinWidth(ui.Px(150)),
					core.If(loading, ui.Spinner("Loading customers").Size(ui.Small), nil),
					ui.Spacer(),
					grid.ColumnChooser("Columns"),
				).Gap(12).Align(ui.AlignEnd).Wrap(),
				ui.SelectionBar(selected, func(n int) string { return count(n, "customer", "customers") + " selected" },
					ui.Button("Delete selected").Variant(ui.Danger).Size(ui.Small).Attr(testID("delete-selected")).
						OnClick(func() { confirmingMany.Set(true) }),
					ui.Button("Clear selection").Size(ui.Small).OnClick(selected.Clear),
				),
				core.If(failed, core.Func(func(*core.Context) ui.Component {
					return errorBox(list.Err(), list.Reload)
				}), nil),
				grid,
				ui.HBox(
					ui.TextFunc(list.Data(), func(p client.Page[Customer]) string { return count(p.Total, "customer", "customers") }).
						Muted().Attr(testID("total")),
					ui.Spacer(),
					ui.Pagination(page, pages),
				).Align(ui.AlignCenter).Gap(12).Wrap(),
			).Class("sopro-v").Gap(16),
			ui.ConfirmDialog(confirming, "Delete customer?", remove,
				ui.TextFunc(target, func(c Customer) string {
					return c.Name + " and the orders of this customer will be removed permanently. This cannot be undone."
				}),
			).Labels("Delete", "Cancel").Danger(),
			ui.ConfirmDialog(confirmingMany, "Delete the selected customers?",
				func() { removeNext(selected.Keys(), 0) },
				ui.TextFunc(selected.Count(), func(n int) string {
					return count(n, "customer", "customers") + " and their orders will be removed permanently. This cannot be undone."
				}),
			).Labels("Delete", "Cancel").Danger(),
		).Gap(24)
	})
}

// customerPeek is what an expanded row of the list shows: the notes and the
// latest orders of the customer, loaded when the row is expanded.
func customerPeek(c Customer) ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		sc := ctx.Scope()
		list := client.NewResource(sc, func(done func(client.Page[Order], error)) func() {
			return client.Get(api, "/customers/"+strconv.Itoa(c.ID)+"/orders?"+client.Query{Page: 1, PageSize: 3}.Encode(), done)
		})
		rows := reactive.NewComputedFunc(sc, func() []Order { return list.Data().Get().Items }, nil, list.Data())
		loading := reactive.NewComputed(sc, func() bool { return list.State().Get() == client.Loading }, list.State())
		failed := reactive.NewComputed(sc, func() bool { return list.State().Get() == client.Failed }, list.State())
		notes := c.Notes
		if notes == "" {
			notes = "No notes."
		}
		return ui.VBox(
			ui.Text(notes).Muted(),
			core.If(failed, core.Func(func(*core.Context) ui.Component {
				return errorBox(list.Err(), list.Reload)
			}), nil),
			ui.DataGrid(rows, func(o Order) int { return o.ID },
				ui.GridColumn[Order]{Title: "Order", Cell: func(o Order) ui.Component {
					return link("/orders/"+strconv.Itoa(o.ID), o.Number)
				}},
				ui.GridColumn[Order]{Title: "Date", Cell: func(o Order) ui.Component { return ui.Text(o.Date).Class("ref-num") }},
				ui.GridColumn[Order]{Title: "Status", Cell: func(o Order) ui.Component { return statusBadge(o.Status) }},
				ui.GridColumn[Order]{Title: "Total", End: true, Cell: func(o Order) ui.Component {
					return ui.Text(money(o.TotalCents)).Class("ref-num")
				}},
			).Caption("Latest orders of "+c.Name).Busy(loading).Class("customer-peek").Cards().
				Empty(ui.Text("No orders yet.").Muted()),
		).Gap(10)
	})
}

// customerPage creates a customer (id 0) or shows an existing one in two
// tabs: its details, which can be edited, and its orders. The open tab is
// in the URL, so it survives a reload and can be linked to.
func customerPage(id int) ui.Component {
	if id == 0 {
		return ui.VBox(admin.PageHeader("New customer"), customerForm(Customer{Channel: "email", Active: true})).Gap(24)
	}
	return core.Func(func(ctx *core.Context) ui.Component {
		sc := ctx.Scope()
		path := "/customers/" + strconv.Itoa(id)
		record := client.NewResource(sc, func(done func(Customer, error)) func() {
			return client.Get(api, path, done)
		})
		tab := reactive.NewSignal(router.QueryValue(app.Location().Get().Query, "tab"))
		reactive.NewEffect(sc, func() {
			url := path
			if tab.Get() == "orders" {
				url += "?tab=orders"
			}
			if app.Path().Get() == path {
				app.Replace(url)
			}
		}, tab)

		return loaded(record, "the customer", path, func(c Customer) ui.Component {
			return ui.VBox(
				admin.PageHeader(c.Name).Description(c.Email),
				ui.Tabs(tab,
					ui.Tab{ID: "details", Label: "Details", Content: func() ui.Component { return customerForm(c) }},
					ui.Tab{ID: "orders", Label: "Orders", Content: func() ui.Component { return customerOrders(id) }},
				).Label("Sections of the customer"),
			).Gap(24)
		})
	})
}

func customerForm(c Customer) ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		form := ui.NewForm()
		name := ui.NewField(form, "name", c.Name,
			ui.Required[string]("Enter the customer's name"), ui.MinLen(3, "Use at least 3 characters"))
		email := ui.NewField(form, "email", c.Email,
			ui.Required[string]("Enter an e-mail address"), ui.Email("This does not look like an e-mail address"))
		plan := ui.NewField(form, "plan", c.Plan, ui.Required[string]("Choose a plan"))
		channel := ui.NewField(form, "channel", c.Channel)
		notes := ui.NewField(form, "notes", c.Notes, ui.MaxLen(200, "Use at most 200 characters"))
		active := ui.NewField(form, "active", c.Active)
		newsletter := ui.NewField(form, "newsletter", c.Newsletter)

		var cancel func()
		ctx.OnCleanup(func() {
			if cancel != nil {
				cancel()
			}
		})
		save := func(done func(error)) {
			body := Customer{Name: name.Get(), Email: email.Get(), Plan: plan.Get(), Channel: channel.Get(),
				Notes: notes.Get(), Active: active.Get(), Newsletter: newsletter.Get()}
			method, path := "POST", "/customers"
			if c.ID != 0 {
				method, path = "PUT", "/customers/"+strconv.Itoa(c.ID)
			}
			cancel = client.Send(api, method, path, body, func(saved Customer, err error) {
				cancel = nil
				done(err) // shows field and form errors, re-enables the button
				if err == nil {
					toasts.Success(saved.Name + " was saved")
					navigate("/customers")
				}
			})
		}

		return ui.Card(form.View(save,
			ui.Grid(
				ui.Input(name).Label("Name").Required().Attr("autocomplete", "off").Attr(testID("name")),
				ui.Input(email).Label("E-mail").Type("email").Required().
					Help("Used to sign in and for invoices.").Attr("autocomplete", "off").Attr(testID("email")),
			).Columns(1).MD(ui.Columns(2)).Gap(16),
			ui.Grid(
				ui.Select(plan,
					ui.Option{Value: "", Label: "Choose…"},
					ui.Option{Value: "free", Label: "Free"},
					ui.Option{Value: "pro", Label: "Pro"},
					ui.Option{Value: "enterprise", Label: "Enterprise"},
				).Label("Plan").Required().Attr(testID("plan")),
				ui.RadioGroup(channel,
					ui.Option{Value: "email", Label: "E-mail"},
					ui.Option{Value: "phone", Label: "Phone"},
				).Label("Preferred contact"),
			).Columns(1).MD(ui.Columns(2)).Gap(16),
			ui.TextArea(notes).Label("Notes").Rows(3).Attr(testID("notes")),
			ui.Switch(active).Label("Active").Help("Inactive customers cannot sign in."),
			ui.Checkbox(newsletter).Label("Send the monthly newsletter"),
			ui.HBox(
				ui.SubmitButton(form, "Save").Attr(testID("save")),
				ui.Button("Cancel").Attr(testID("cancel")).OnClick(func() { navigate("/customers") }),
				core.If(form.Submitting(), ui.Spinner("Saving").Size(ui.Small), nil),
			).Gap(8).Align(ui.AlignCenter),
		).Attr(testID("customer-form")))
	})
}

// customerOrders is the second tab: the orders of one customer, paged by
// the server. It loads when the tab is opened, not before.
func customerOrders(id int) ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		sc := ctx.Scope()
		page := reactive.NewSignal(1)
		list := client.NewResource(sc, func(done func(client.Page[Order], error)) func() {
			q := client.Query{Page: page.Get(), PageSize: 5}
			return client.Get(api, "/customers/"+strconv.Itoa(id)+"/orders?"+q.Encode(), done)
		}, page)
		rows := reactive.NewComputedFunc(sc, func() []Order { return list.Data().Get().Items }, nil, list.Data())
		pages := reactive.NewComputed(sc, func() int { return list.Data().Get().Pages() }, list.Data())
		loading := reactive.NewComputed(sc, func() bool { return list.State().Get() == client.Loading }, list.State())
		failed := reactive.NewComputed(sc, func() bool { return list.State().Get() == client.Failed }, list.State())

		return ui.Card(
			core.If(failed, core.Func(func(*core.Context) ui.Component {
				return errorBox(list.Err(), list.Reload)
			}), nil),
			ui.Box(ordersTable(rows, loading, nil, "Orders of the customer").Class("customer-orders")).Class("ref-scroll"),
			ui.HBox(
				ui.TextFunc(list.Data(), func(p client.Page[Order]) string { return count(p.Total, "order", "orders") }).
					Muted().Attr(testID("orders-total")),
				ui.Spacer(),
				ui.Pagination(page, pages),
			).Align(ui.AlignCenter).Gap(12).Wrap(),
		).Class("sopro-v").Gap(16)
	})
}
