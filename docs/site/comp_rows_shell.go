//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
	"github.com/soproui/sopro/ui/chart"
	"github.com/soproui/sopro/ui/icons"
)

// What the grid, the log, the charts, the palette and the frame of an
// administrative application gained in v0.4.7.

type parcel struct {
	ID     int
	Client string
	Status string
}

func gridRowsPressed() ui.Component {
	rows := reactive.NewSignalFunc([]parcel{{1, "Aurora Mills", "On its way"}, {2, "Brisa Logistics", "Late"}, {3, "Cais Trading", "Delivered"}}, nil)
	current, last := reactive.NewSignal(0), reactive.NewSignal("")
	picked := ui.NewSelection[int]()
	show := func(s parcel) { current.Set(s.ID); last.Set("Shown: " + s.Client) }
	grid := ui.DataGrid(rows, func(s parcel) int { return s.ID },
		ui.GridColumn[parcel]{Title: "Customer", Cell: func(s parcel) ui.Component { return ui.Text(s.Client) }},
		ui.GridColumn[parcel]{Title: "Status", Cell: func(s parcel) ui.Component { return ui.Text(s.Status) }},
	).Caption("Shipments").Selection(picked).
		OnRowClick(show).Current(current).
		RowClass(func(s parcel) string {
			if s.Status == "Late" {
				return "doc-late"
			}
			return ""
		}).
		Toolbar(ui.Text("Shipments").Bold()).
		ToolbarRow(ui.SelectionBar(picked, func(n int) string { return strconv.Itoa(n) + " selected" },
			ui.Button("Clear").Size(ui.Small).OnClick(picked.Clear)))
	ui.RowMenu(grid, "Actions of the shipment", func(s parcel) []ui.Component {
		return []ui.Component{
			ui.MenuItem("Show").Icon(icons.Eye()).OnClick(func() { show(s) }),
			ui.MenuItem("Copy the name").Icon(icons.Copy()).OnClick(func() { last.Set("Copied: " + s.Client) }),
		}
	})
	return section("Rows that are pressed",
		example(ui.VBox(grid, ui.TextFunc(last, func(s string) string { return s }).Muted()).Gap(8).Attr("data-testid", "grid-rows"), `
grid := ui.DataGrid(rows, key, columns...).
    Selection(picked).
    OnRowClick(show).           // a click, or Enter with the focus on the row
    Current(current).           // a reactive.Value with the key of the row shown
    RowClass(func(s Shipment) string { // "" for none
        if s.Status == "Late" {
            return "late"
        }
        return ""
    }).
    Toolbar(ui.Text("Shipments").Bold()).
    ToolbarRow(ui.SelectionBar(picked, countText, clear)) // says that none is selected until one is

ui.RowMenu(grid, "Actions of the shipment", func(s Shipment) []ui.Component {
    return []ui.Component{
        ui.MenuItem("Show").Icon(icons.Eye()).OnClick(func() { show(s) }),
        ui.MenuItem("Copy the name").Icon(icons.Copy()).OnClick(func() { copyName(s) }),
    }
})`),
		prose("A click on a button, a link or a checkbox of the row is not a click on the row, and neither is one that ends a selection of text. `Current` marks the record that is open beside the grid, apart from the rows selected with the boxes."),
		prose("The menu opens with the secondary button, with a long press on a touch screen and with Shift+F10. Nobody sees that it exists, so what is in it has to be reached in another way too."),
	)
}

func logWhole() ui.Component {
	log := ui.NewLog(500)
	text, percent := "Reading the packages\nDownloading 10%", 10
	log.Replace(ui.LogLines(text)...)
	recent := ui.NewLog(500)
	turn := 1
	window := func() []ui.LogLine {
		var out []ui.LogLine
		for i := turn; i < turn+4; i++ {
			out = append(out, ui.LogLine{Text: "Line " + strconv.Itoa(i)})
		}
		return out
	}
	recent.Tail(window()...)
	return section("A source that is read whole, or by its end",
		example(ui.Grid(
			ui.VBox(ui.LogView(log).Height(ui.Px(140)).Label("The whole text"),
				ui.Button("Read again").Size(ui.Small).OnClick(func() {
					percent = min(percent+30, 100)
					text = "Reading the packages\nDownloading " + strconv.Itoa(percent) + "%"
					if percent == 100 {
						text += "\nInstalled"
					}
					log.Replace(ui.LogLines(text)...)
				})).Gap(8),
			ui.VBox(ui.LogView(recent).Height(ui.Px(140)).Label("The last lines"),
				ui.Button("Ask for the last lines").Size(ui.Small).OnClick(func() { turn += 2; recent.Tail(window()...) })).Gap(8),
		).Columns(1).MD(ui.Columns(2)).Gap(16).Attr("data-testid", "log-whole"), `
// The whole text each time: only what is new is added.
log.Replace(ui.LogLines(text)...)

// The last lines each time: the ones already there are not repeated.
recent.Tail(lastLines...)`),
		prose("The lines that stay are not drawn again, so who scrolled up to read keeps the place. A last line that changes, as one that counts a progress does, is written over; when the text is another one, `Replace` starts over."),
	)
}

func chartMonitor() ui.Component {
	used := reactive.NewSignalFunc([]float64{3, 4, 3}, nil)
	next := 0
	return section("A monitor: room for the points to come",
		example(ui.VBox(
			ui.Box(chart.Line(chart.Of("Errors", used).Color("var(--sopro-danger)")).Label("Errors by minute").
				Window(20).AtLeast(10).Height(120)).Attr("data-testid", "chart-window"),
			ui.HBox(ui.Button("One more reading").Size(ui.Small).OnClick(func() {
				next++
				chart.Push(used, float64([]int{5, 2, 4, 7, 3}[next%5]), 20)
			})),
		).Gap(8), `
chart.Line(chart.Of("Errors", errors).Color("var(--sopro-danger)")).
    Window(20).  // room for 20 points; the first ones stand at the end
    AtLeast(10)  // the scale reaches 10 even when every value is lower`),
		prose("`Color` takes a color of CSS or a token of the theme, which follows the light and the dark. Without `AtLeast` a value that moves between 3 and 4 fills the whole height and looks like an alarm."),
	)
}

func paletteParts() ui.Component {
	open := reactive.NewSignal(false)
	return section("A hint, groups and a footer",
		example(ui.VBox(
			ui.HBox(ui.Button("Open").OnClick(func() { open.Set(true) }).Attr("data-testid", "palette-parts")),
			ui.CommandPalette(open, "Search everything").Placeholder("A customer, a page or the number of an order").Grouped().
				Source(func(query string) []ui.Command {
					var out []ui.Command
					for _, c := range []ui.Command{
						{Label: "Aurora Mills", Group: "Customers"}, {Label: "Order 1042", Group: "Orders"},
						{Label: "Brisa Logistics", Group: "Customers"}, {Label: "Order 1043", Group: "Orders"},
					} {
						if ui.ContainsFold(c.Label, query) {
							out = append(out, c)
						}
					}
					return out
				}).Footer(ui.Text("Enter opens"), ui.Text("Esc closes")),
		), `
ui.CommandPalette(open, "Search everything").         // the name, for who hears it
    Placeholder("A customer, a page or the number of an order").
    Source(find).Grouped().                           // the results of a group together
    Footer(ui.Text("Enter opens"), ui.Text("Esc closes"))`),
		prose("With `Grouped`, results that come in the order of how well they match are put under one title for each group, in the order of the first of each."),
	)
}

// accounts answers as a server with many records would, twenty at a time.
func accounts(query string, page int, done func([]ui.Option, bool)) func() {
	var found []ui.Option
	for i := 1; i <= 200; i++ {
		if name := "Account " + strconv.Itoa(i); ui.ContainsFold(name, query) {
			found = append(found, ui.Option{Value: strconv.Itoa(i), Label: name})
		}
	}
	from := min((page-1)*20, len(found))
	to := min(from+20, len(found))
	done(found[from:to], to < len(found))
	return nil
}

func comboboxPages() ui.Component {
	account := ui.NewField(ui.NewForm(), "account", "")
	return section("A list with thousands of records",
		example(narrow(ui.Combobox(account).Label("Account").SearchPages(accounts)), `
ui.Combobox(account).Label("Account").SearchPages(
    func(query string, page int, done func([]ui.Option, bool)) func() {
        return client.Get(api, url(query, page), func(r Page, err error) {
            done(r.Options(), r.More) // whether there is another page
        })
    })`),
		prose("The first page comes when the list opens and the next ones as the user gets near its end, with the wheel, a finger or the arrows."),
	)
}

func multiSelectPages() ui.Component {
	chosen := ui.NewListField[string](ui.NewForm(), "accounts", nil)
	return section("A list with thousands of records",
		example(narrow(ui.MultiSelect(chosen).Label("Accounts").SearchPages(accounts)), `
ui.MultiSelect(accounts).Label("Accounts").SearchPages(find) // as in a Combobox`),
	)
}

func dropdownVariants() ui.Component {
	return section("As a button of the page",
		example(ui.HBox(
			ui.Dropdown(ui.Text("New"), ui.MenuItem("Customer"), ui.MenuItem("Order")).Variant(ui.Primary),
			ui.Dropdown(ui.Text("Export"), ui.MenuItem("CSV"), ui.MenuItem("PDF")).Outlined(),
		).Gap(8), `
ui.Dropdown(ui.Text("New"), items...).Variant(ui.Primary)
ui.Dropdown(ui.Text("Export"), items...).Outlined()`),
	)
}

// demoMenu is the menu of the examples of a sidebar.
func demoMenu(label string) *admin.NavMenuEl {
	path := reactive.NewSignal("/orders")
	return admin.NavMenu(
		admin.NavItem("Orders", "/orders").Icon(icons.Cart()),
		admin.NavGroup("Finance", admin.NavItem("Accounts receivable and collection", "/receivable"), admin.NavItem("Cash", "/cash")).Icon(icons.Wallet()),
	).Label(label).Current(path).OnNavigate(path.Set)
}

func sidebarColors() ui.Component {
	return section("With a color of its own",
		example(ui.HBox(
			admin.Sidebar(demoMenu("In the color of the brand")).Label("In the color of the brand").
				Scheme(ui.Dark).Theme(ui.NewTheme().Background("#0b2545").Set("surface-hover", "#16365f")).
				Class("doc-wide").Attr("data-testid", "sidebar-brand"),
			ui.Box(ui.Text("The page keeps its scheme.")).Padding(16),
		).Height(ui.Px(260)).Overflow(ui.OverflowHidden), `
admin.Sidebar(menu).
    Scheme(ui.Dark). // light text, whatever the scheme of the page
    Theme(ui.NewTheme().Background("#0b2545").Set("surface-hover", "#16365f")).
    Class("doc-wide").Attr("data-testid", "sidebar-brand")`),
		prose("A name too long for its line takes two. The default width is 210 pixels: `Width` gives more to a menu of long names."),
	)
}

func sidebarHover() ui.Component {
	collapsed := reactive.NewSignal(true)
	return section("Shown whole under the pointer, and remembered",
		example(ui.HBox(
			admin.Sidebar(demoMenu("Opens under the pointer")).Label("Opens under the pointer").
				Collapsed(collapsed).ExpandOnHover().Remember("sopro-docs-sidebar-demo").Attr("data-testid", "sidebar-hover"),
			ui.VBox(ui.Button("Collapse or expand").OnClick(func() { collapsed.Set(!collapsed.Get()) }),
				ui.Text("The page does not move when the menu opens over it.")).Gap(8).Padding(16),
		).Height(ui.Px(260)).Overflow(ui.OverflowHidden), `
admin.Sidebar(menu).
    Collapsed(collapsed).       // a signal
    ExpandOnHover().            // whole while the pointer or the focus is in it
    Remember("my-app-sidebar")  // starts as the user left it`),
	)
}

func navSizes() ui.Component {
	return section("Larger, or smaller",
		example(ui.HBox(
			ui.Box(demoMenu("Large").Size(ui.Large)).Width(ui.Px(230)),
			ui.Box(demoMenu("Small").Size(ui.Small)).Width(ui.Px(230)),
		).Gap(24).Wrap(), `
admin.NavMenu(items...).Size(ui.Large)
admin.NavMenu(items...).Size(ui.Small)`),
	)
}

func navBottom() ui.Component {
	return section("At the bottom of a phone",
		code(`
drawer := reactive.NewSignal(false)

admin.BottomNav(
    admin.NavItem("Orders", "/orders").Icon(icons.Cart()),
    admin.NavItem("Customers", "/customers").Icon(icons.Users()),
    admin.NavAction("Menu", func() { drawer.Set(true) }).Icon(icons.Menu()),
).Label("Shortcuts").Current(app.Path()).OnNavigate(app.Navigate)`),
		prose("`BottomNav` is a bar at the bottom of the window with three to five items, on viewports narrower than 768px, and the page leaves room for it. It goes with a `Sidebar` that is a drawer there: a `NavAction` opens the rest of the menu. It is fixed to the window, so it is not run in this page."),
	)
}

func appBarBusy() ui.Component {
	busy := reactive.NewSignal(false)
	return section("Waiting for the server",
		example(ui.VBox(
			admin.AppBar(ui.Text("Orders").Bold()).Busy(busy),
			ui.HBox(ui.Button("Start or stop").OnClick(func() { busy.Set(!busy.Get()) })).Padding(16),
		).Attr("data-testid", "appbar-busy"), `
admin.AppBar(ui.Text("Orders").Bold()).Busy(api.Busy()) // api is a *client.Client`),
		prose("`Client.Busy` is true while a request of the client is on its way. The line appears only when the wait passes a third of a second, so that what is quick does not flash. For the screens that ask on a timer, use a client of their own."),
	)
}
