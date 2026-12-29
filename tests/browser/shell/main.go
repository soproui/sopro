//go:build js && wasm

// Command shell puts on one page the frame of an administrative application
// and the grid, the log and the lists whose measures, pointer and scroll are
// the browser's. It exists for the browser tests.
package main

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
	"github.com/soproui/sopro/ui/chart"
	"github.com/soproui/sopro/ui/icons"
)

type order struct {
	ID     int
	Client string
}

func main() {
	collapsed, drawer, busy := reactive.NewSignal(true), reactive.NewSignal(false), reactive.NewSignal(false)
	path, said, current, open := reactive.NewSignal("/orders"), reactive.NewSignal(""), reactive.NewSignal(0), reactive.NewSignal(false)
	asked := reactive.NewSignal(0)

	ui.SetThemes(ui.NewTheme().Primary("#0b5cad"), ui.NewTheme().Primary("#5aa9f5"))
	side := admin.Sidebar(admin.NavMenu(
		admin.NavItem("Orders", "/orders").Icon(icons.Cart()),
		admin.NavGroup("Finance",
			admin.NavItem("Accounts receivable and collection", "/receivable"),
			admin.NavItem("Cash", "/cash"),
		),
	).Current(path).OnNavigate(path.Set)).
		Collapsed(collapsed).MobileDrawer(drawer).ExpandOnHover().Remember("shell-menu").
		Scheme(ui.Dark).Theme(ui.NewTheme().Background("#0b2545").Set("surface-hover", "#16365f")).
		Attr("data-testid", "side")

	rows := reactive.NewSignalFunc([]order{{1, "Aurora"}, {2, "Brisa"}, {3, "Cais"}}, nil)
	picked := ui.NewSelection[int]()
	grid := ui.DataGrid(rows, func(o order) int { return o.ID },
		ui.GridColumn[order]{Title: "Customer", Cell: func(o order) ui.Component { return ui.Text(o.Client) }},
		ui.GridColumn[order]{Title: "Actions", Cell: func(o order) ui.Component {
			return ui.Button("Pay").Size(ui.Small).OnClick(func() { said.Set("paid " + o.Client) })
		}},
	).Caption("Orders").Selection(picked).Current(current).
		OnRowClick(func(o order) { current.Set(o.ID); said.Set("opened " + o.Client) }).
		RowClass(func(o order) string {
			if o.ID == 3 {
				return "is-late"
			}
			return ""
		}).
		Toolbar(ui.Text("Orders")).
		ToolbarRow(ui.SelectionBar(picked, func(n int) string { return strconv.Itoa(n) + " selected" }))
	ui.RowMenu(grid, "Actions of the order", func(o order) []ui.Component {
		return []ui.Component{ui.MenuItem("Copy").OnClick(func() { said.Set("copied " + o.Client) })}
	})

	log := ui.NewLog(500)
	text := ""
	for i := range 60 {
		text += "line " + strconv.Itoa(i) + "\n"
	}
	log.Replace(ui.LogLines(text)...)

	account := ui.NewField(ui.NewForm(), "account", "")
	readings := reactive.NewSignalFunc([]float64{3, 4, 3}, nil)
	core.Mount(dom.Body(), ui.VBox(
		admin.AppBar(ui.Text("Shell"), ui.Button("Menu").Attr("data-testid", "toggle").OnClick(admin.ToggleSidebar(collapsed, drawer))).
			Busy(busy).Attr("data-testid", "bar"),
		ui.HBox(side, admin.Content(
			ui.Heading("Shell").Level(1),
			ui.Box(grid).Attr("data-testid", "grid"),
			ui.Box(ui.LogView(log).Height(ui.Px(160)).Label("Output")).Attr("data-testid", "log"),
			ui.HBox(
				ui.Button("Replace").Attr("data-testid", "replace").OnClick(func() { text += "the new one\n"; log.Replace(ui.LogLines(text)...) }),
				ui.Button("Wait").Attr("data-testid", "wait").OnClick(func() { busy.Set(!busy.Get()) }),
				ui.Button("Search").Attr("data-testid", "search").OnClick(func() { open.Set(true) }),
			).Gap(8).Wrap(),
			ui.Combobox(account).Label("Account").Attr("data-testid", "account").
				SearchPages(func(query string, page int, done func([]ui.Option, bool)) func() {
					asked.Set(asked.Get() + 1)
					var found []ui.Option
					for i := page*20 - 20; i < page*20; i++ {
						name := strconv.Itoa(i)
						found = append(found, ui.Option{Value: name, Label: "Account " + name})
					}
					done(found, page < 3)
					return nil
				}),
			ui.Box(chart.Line(chart.Of("Load", readings).Color("rgb(200, 0, 0)")).
				AtLeast(10).Window(30).Label("Load")).Attr("data-testid", "chart"),
			html.P(html.TextOf(said)).Attr("data-testid", "said"),
			html.P(html.TextOf(path)).Attr("data-testid", "path"),
			html.P(html.TextFunc(asked, strconv.Itoa)).Attr("data-testid", "asked"),
		).Gap(12).Padding(16).Grow(1)),
		admin.BottomNav(
			admin.NavItem("Orders", "/orders").Icon(icons.Cart()),
			admin.NavItem("Cash", "/cash").Icon(icons.Wallet()),
			admin.NavAction("Menu", func() { drawer.Set(true) }).Icon(icons.Menu()),
		).Label("Shortcuts").Current(path).OnNavigate(path.Set),
		ui.CommandPalette(open, "Search the shell").Placeholder("A customer or an order").Grouped().
			Footer(ui.Text("Enter opens"), ui.Text("Esc closes")).
			Source(func(string) []ui.Command {
				return []ui.Command{
					{Label: "Aurora", Group: "Customers"}, {Label: "Order 1", Group: "Orders"}, {Label: "Brisa", Group: "Customers"},
				}
			}),
	))
	select {}
}
