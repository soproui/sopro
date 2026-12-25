//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/client"
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
	"github.com/soproui/sopro/ui/icons"
)

func dashboardPage() ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		summary := client.NewResource(ctx.Scope(), func(done func(Summary, error)) func() {
			return client.Get(api, "/dashboard", done)
		})
		return ui.VBox(
			admin.PageHeader("Dashboard",
				ui.Button("New customer").Variant(ui.Primary).Icon(icons.Plus()).
					OnClick(func() { navigate("/customers/new") }),
			).Description("What is happening with customers and orders."),
			loaded(summary, "the dashboard", "", func(s Summary) ui.Component {
				recent := reactive.NewSignalFunc(s.Recent, nil)
				return ui.VBox(
					ui.Grid(
						stat("Customers", strconv.Itoa(s.Customers), count(s.ActiveCustomers, "active", "active"), ui.Success),
						stat("Orders", strconv.Itoa(s.Orders), "all time", ui.Info),
						stat("Open orders", strconv.Itoa(s.OpenOrders), "to handle", ui.Warning),
						stat("Revenue", money(s.RevenueCents), "paid or shipped", ui.Success),
					).Columns(1).SM(ui.Columns(2)).LG(ui.Columns(4)).Gap(16),
					ui.Card(
						ui.HBox(
							ui.Heading("Latest orders").Level(2),
							ui.Spacer(),
							ui.Button("All orders").Size(ui.Small).OnClick(func() { navigate("/orders") }),
						).Align(ui.AlignCenter).Gap(12),
						ordersTable(recent, nil, nil, "Latest orders").Class("recent-orders"),
					).Class("sopro-v").Gap(16),
				).Gap(24)
			}),
		).Gap(24)
	})
}

func stat(label, value, note string, tone ui.Variant) ui.Component {
	return ui.Card(
		ui.HBox(ui.Text(label).Muted(), ui.Spacer(), ui.Badge(note).Variant(tone)).Align(ui.AlignCenter).Gap(8),
		ui.Text(value).Class("ref-stat-value"),
	).Class("sopro-v").Gap(8).Attr(testID("stat"))
}
