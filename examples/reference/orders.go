//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/client"
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/internal/num"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/router"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
)

// ordersTable is the table of orders used by the dashboard, the list of
// orders and the orders of one customer. busy and sort may be nil.
func ordersTable(rows reactive.Value[[]Order], busy reactive.Value[bool], sort *reactive.Signal[ui.SortBy], caption string) *ui.TableEl[Order, int] {
	sortable := func(field string) string {
		if sort == nil {
			return ""
		}
		return field
	}
	t := ui.Table(rows, func(o Order) int { return o.ID },
		ui.Column[Order]{Title: "Order", Cell: func(o Order) ui.Component {
			return link("/orders/"+strconv.Itoa(o.ID), o.Number)
		}},
		ui.Column[Order]{Title: "Customer", Sort: sortable("customer"), Cell: func(o Order) ui.Component {
			return link("/customers/"+strconv.Itoa(o.CustomerID), o.Customer)
		}},
		ui.Column[Order]{Title: "Date", Sort: sortable("date"), Cell: func(o Order) ui.Component {
			return ui.Text(o.Date).Class("ref-num")
		}},
		ui.Column[Order]{Title: "Status", Cell: func(o Order) ui.Component { return statusBadge(o.Status) }},
		ui.Column[Order]{Title: "Total", Sort: sortable("total"), End: true, Cell: func(o Order) ui.Component {
			return ui.Text(money(o.TotalCents)).Class("ref-num")
		}},
	).Caption(caption).Empty(ui.EmptyState("No orders found", "Nothing matches what was asked for."))
	if busy != nil {
		t.Busy(busy)
	}
	if sort != nil {
		t.Sort(sort)
	}
	return t
}

// orderQuery is the state of the list of orders. It is comparable, so it
// lives in one signal and any change to it starts exactly one request.
type orderQuery struct {
	client.Query
	Status   string
	Customer string // an ID
	From, To string // dates as YYYY-MM-DD
}

func (q orderQuery) encode() string {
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
	add("status", q.Status)
	add("customer", q.Customer)
	add("from", q.From)
	add("to", q.To)
	return s
}

func ordersPage() ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		sc := ctx.Scope()
		raw := app.Location().Get().Query
		initial := orderQuery{Query: client.ParseQuery(raw), Status: router.QueryValue(raw, "status"),
			Customer: router.QueryValue(raw, "customer"), From: router.QueryValue(raw, "from"), To: router.QueryValue(raw, "to")}
		initial.Page, initial.PageSize = max(initial.Page, 1), 10
		query := reactive.NewSignal(initial)

		page := reactive.NewSignal(initial.Page)
		sort := reactive.NewSignal(ui.SortBy{Field: initial.Sort, Desc: initial.Desc})
		filters := ui.NewForm()
		search := ui.NewField(filters, "q", initial.Search)
		status := ui.NewField(filters, "status", initial.Status)
		customer := ui.NewField(filters, "customer", initial.Customer)
		from := ui.NewField(filters, "from", initial.From)
		to := ui.NewField(filters, "to", initial.To)
		term := ui.Debounce(sc, search, 300)

		// The customer filter is an autocomplete over the server's search.
		// A customer that came in the URL is loaded once, for its name.
		known := reactive.NewSignalFunc[[]ui.Option](nil, nil)
		if id, ok := num.Atoi(initial.Customer); ok {
			ctx.OnCleanup(client.Get(api, "/customers/"+strconv.Itoa(id), func(c Customer, err error) {
				if err == nil {
					known.Set([]ui.Option{{Value: strconv.Itoa(c.ID), Label: c.Name}})
				}
			}))
		}
		findCustomers := func(text string, done func([]ui.Option)) func() {
			q := client.Query{Page: 1, PageSize: 8, Search: text, Sort: "name"}
			return client.Get(api, "/customers?"+q.Encode(), func(p client.Page[Customer], err error) {
				options := make([]ui.Option, len(p.Items))
				for i, c := range p.Items {
					options[i] = ui.Option{Value: strconv.Itoa(c.ID), Label: c.Name}
				}
				done(options) // a failed search shows no options; the list says so
			})
		}

		reactive.NewEffect(sc, func() {
			query.Update(func(q orderQuery) orderQuery { q.Page = page.Get(); return q })
		}, page)
		restart := func() {
			reactive.Batch(func() {
				query.Update(func(q orderQuery) orderQuery {
					next := q
					next.Search, next.Status = term.Get(), status.Get()
					next.Customer, next.From, next.To = customer.Get(), from.Get(), to.Get()
					next.Sort, next.Desc = sort.Get().Field, sort.Get().Desc
					if next != q {
						next.Page = 1 // a different list starts at its first page
					}
					return next
				})
				page.Set(query.Get().Page)
			})
		}
		reactive.NewEffect(sc, restart, term, status, customer, from, to, sort)

		// Keep the URL in step, without adding history entries.
		reactive.NewEffect(sc, func() {
			q := query.Get()
			q.PageSize = 0
			url := "/orders"
			if enc := q.encode(); enc != "" {
				url += "?" + enc
			}
			if app.Path().Get() == "/orders" {
				app.Replace(url)
			}
		}, query)

		list := client.NewResource(sc, func(done func(client.Page[Order], error)) func() {
			return client.Get(api, "/orders?"+query.Get().encode(), done)
		}, query)
		rows := reactive.NewComputedFunc(sc, func() []Order { return list.Data().Get().Items }, nil, list.Data())
		pages := reactive.NewComputed(sc, func() int { return list.Data().Get().Pages() }, list.Data())
		loading := reactive.NewComputed(sc, func() bool { return list.State().Get() == client.Loading }, list.State())
		failed := reactive.NewComputed(sc, func() bool { return list.State().Get() == client.Failed }, list.State())
		reactive.NewEffect(sc, func() {
			if p := list.Data().Get().Page; p > 0 {
				page.Set(p)
			}
		}, list.Data())

		return ui.VBox(
			admin.PageHeader("Orders").Description("Every order, newest first unless sorted."),
			ui.Card(
				ui.HBox(
					ui.Box(ui.Input(search).Label("Search").Type("search").
						Placeholder("Number or customer").Attr(testID("search"))).Grow(1).MaxWidth(ui.Px(320)),
					ui.Box(ui.Select(status,
						ui.Option{Value: "", Label: "Any status"},
						ui.Option{Value: "open", Label: "Open"},
						ui.Option{Value: "paid", Label: "Paid"},
						ui.Option{Value: "shipped", Label: "Shipped"},
						ui.Option{Value: "canceled", Label: "Canceled"},
					).Label("Status").Attr(testID("status"))).MinWidth(ui.Px(160)),
					ui.Box(ui.Combobox(customer).Label("Customer").Placeholder("Any customer").
						Search(findCustomers).Known(known).Attr(testID("customer-filter"))).MinWidth(ui.Px(220)),
					ui.Box(ui.DatePicker(from).Label("From").Attr(testID("from"))).Width(ui.Px(190)),
					ui.Box(ui.DatePicker(to).Label("To").Attr(testID("to"))).Width(ui.Px(190)),
					core.If(loading, ui.Spinner("Loading orders").Size(ui.Small), nil),
				).Gap(12).Align(ui.AlignEnd).Wrap(),
				core.If(failed, core.Func(func(*core.Context) ui.Component {
					return errorBox(list.Err(), list.Reload)
				}), nil),
				ui.Box(ordersTable(rows, loading, sort, "Orders").Class("orders-table")).Class("ref-scroll"),
				ui.HBox(
					ui.TextFunc(list.Data(), func(p client.Page[Order]) string { return count(p.Total, "order", "orders") }).
						Muted().Attr(testID("total")),
					ui.Spacer(),
					ui.Pagination(page, pages),
				).Align(ui.AlignCenter).Gap(12).Wrap(),
			).Class("sopro-v").Gap(16),
		).Gap(24)
	})
}

// orderPage shows one order, its lines and the actions its status allows.
func orderPage(id int) ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		path := "/orders/" + strconv.Itoa(id)
		order := client.NewResource(ctx.Scope(), func(done func(OrderDetail, error)) func() {
			return client.Get(api, path, done)
		})

		// One mutation at a time; the confirmation dialog says which.
		next := reactive.NewSignal("")
		confirming := reactive.NewSignal(false)
		busy := reactive.NewSignal(false)
		var cancel func()
		ctx.OnCleanup(func() {
			if cancel != nil {
				cancel()
			}
		})
		change := func() {
			to := next.Get()
			busy.Set(true)
			cancel = client.Send(api, "POST", path+"/status", statusChange(to), func(o OrderDetail, err error) {
				cancel = nil
				busy.Set(false)
				if err != nil {
					// 409: someone else changed the order first. Show why
					// and load what it is now.
					toasts.Error("Could not update the order: " + err.Error())
					if client.IsStatus(err, 409) {
						order.Reload()
					}
					return
				}
				toasts.Success(o.Number + " is now " + o.Status)
				order.Reload()
			})
		}
		ask := func(to string) func() {
			return func() {
				next.Set(to)
				confirming.Set(true)
			}
		}

		return ui.VBox(
			loaded(order, "the order", path, func(o OrderDetail) ui.Component {
				var actions []ui.Component
				switch o.Status {
				case "open":
					actions = append(actions,
						ui.Button("Mark as paid").Variant(ui.Primary).Disabled(busy).Attr(testID("pay")).OnClick(ask("paid")),
						ui.Button("Cancel order").Variant(ui.Danger).Disabled(busy).Attr(testID("cancel-order")).OnClick(ask("canceled")))
				case "paid":
					actions = append(actions,
						ui.Button("Mark as shipped").Variant(ui.Primary).Disabled(busy).Attr(testID("ship")).OnClick(ask("shipped")))
				}
				lines := reactive.NewSignalFunc(o.Lines, nil)
				return ui.VBox(
					admin.PageHeader("Order "+o.Number, actions...),
					ui.Card(
						facts(
							fact("Customer", link("/customers/"+strconv.Itoa(o.CustomerID), o.Customer)),
							fact("Date", ui.Text(o.Date)),
							fact("Status", statusBadge(o.Status)),
							fact("Total", ui.Text(money(o.TotalCents)).Bold()),
						),
					).Attr(testID("order-facts")),
					ui.Card(
						ui.Heading("Items").Level(2),
						ui.Box(ui.Table(lines, func(l Line) string { return l.Description },
							ui.Column[Line]{Title: "Item", Cell: func(l Line) ui.Component { return ui.Text(l.Description) }},
							ui.Column[Line]{Title: "Quantity", End: true, Cell: func(l Line) ui.Component {
								return ui.Text(strconv.Itoa(l.Quantity)).Class("ref-num")
							}},
							ui.Column[Line]{Title: "Unit price", End: true, Cell: func(l Line) ui.Component {
								return ui.Text(money(l.UnitCents)).Class("ref-num")
							}},
							ui.Column[Line]{Title: "Amount", End: true, Cell: func(l Line) ui.Component {
								return ui.Text(money(l.Quantity * l.UnitCents)).Class("ref-num")
							}},
						).Caption("Items of the order").Class("lines-table")).Class("ref-scroll"),
					).Class("sopro-v").Gap(16),
				).Gap(24)
			}),
			ui.ConfirmDialog(confirming, "Change the order?", change,
				ui.TextFunc(next, func(to string) string {
					if to == "canceled" {
						return "The order will be canceled. A canceled order cannot be reopened."
					}
					return "The order will be marked as " + to + "."
				}),
			).Labels("Confirm", "Keep as it is"),
		).Gap(24)
	})
}

// facts lays out label and value pairs as a description list.
func facts(items ...ui.Component) ui.Component {
	return ui.BoxAs("dl", items...).Class("ref-facts")
}

func fact(label string, value ui.Component) ui.Component {
	return ui.Box(
		ui.BoxAs("dt", ui.Text(label)).Class("sopro-muted"),
		ui.BoxAs("dd", value),
	)
}
