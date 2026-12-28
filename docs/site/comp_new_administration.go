//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
	"github.com/soproui/sopro/ui/icons"
)

// pageHeaderMiniature shows a PageHeader inside a page that already has its
// level 1 heading: the title of the example is drawn in a div of the same
// class, so that the page keeps one heading of that level.
func pageHeaderMiniature(header ui.Component) ui.Component {
	id := ui.NewID("doc-page-header")
	return html.Div(header).ID(id).Use(func(ctx *core.Context, _ dom.Node) {
		ctx.OnMount(func() {
			title, ok := dom.Query("#" + id + " h1")
			if !ok {
				return
			}
			parent, ok := title.Parent()
			if !ok {
				return
			}
			stand := dom.El("div")
			stand.SetAttr("class", "sopro-page-title")
			stand.SetText(title.Text())
			parent.InsertBefore(stand, title)
			title.Remove()
		})
	})
}

func pageHeaderPage() ui.Component {
	done := reactive.NewSignal("Nothing done yet")
	act := func(what string) func() { return func() { done.Set("Done: " + what) } }

	return component("PageHeader", "The title of a screen and its actions.",
		section("Basic usage",
			prose("`PageHeader` draws the level 1 heading of a page. A page has only one, and this page has its own, so in the examples here the title is drawn in a plain block of the same look."),
			example(
				pageHeaderMiniature(admin.PageHeader("Customers")),
				imported(`
admin.PageHeader("Customers")`, "ui/admin")),
		),
		section("Actions of the page",
			example(
				ui.VBox(
					pageHeaderMiniature(admin.PageHeader("Orders",
						ui.Button("Export").Icon(icons.Download()).OnClick(act("Export")),
						ui.Button("New order").Icon(icons.Plus()).Variant(ui.Primary).OnClick(act("New order")),
					)),
					ui.TextValue[string](done).Muted(),
				).Gap(12),
				`
admin.PageHeader("Orders",
    ui.Button("Export").Icon(icons.Download()).OnClick(export),
    ui.Button("New order").Icon(icons.Plus()).Variant(ui.Primary).OnClick(newOrder),
)`),
			prose("The actions are at the other end of the title and go below it where there is no room. Any component can be one, such as a `Dropdown`."),
		),
		section("A line under the title",
			example(
				pageHeaderMiniature(admin.PageHeader("Invoices").Description("Everything issued in the current month.")),
				`
admin.PageHeader("Invoices").Description("Everything issued in the current month.")`),
		),
		section("With the trail above",
			example(
				ui.VBox(
					admin.Breadcrumb(admin.Crumb("Sales", ""), admin.Crumb("Orders", "/orders"), admin.Crumb("Order 1042", "/orders/1042")).
						Label("Trail of the order").OnNavigate(func(string) {}),
					pageHeaderMiniature(admin.PageHeader("Order 1042",
						ui.Badge("Paid").Variant(ui.Success).Dot(),
						ui.Dropdown(ui.Text("More"), ui.MenuItem("Duplicate"), ui.MenuItem("Cancel order").Variant(ui.Danger)).AlignEnd(),
					).Description("Placed by Ana Lima.")),
				).Gap(8),
				`
ui.VBox(
    admin.Breadcrumb(
        admin.Crumb("Sales", ""),
        admin.Crumb("Orders", "/orders"),
        admin.Crumb("Order 1042", "/orders/1042"),
    ).OnNavigate(app.Navigate),
    admin.PageHeader("Order 1042",
        ui.Badge("Paid").Variant(ui.Success).Dot(),
        ui.Dropdown(ui.Text("More"), ui.MenuItem("Duplicate"), ui.MenuItem("Cancel order").Variant(ui.Danger)).AlignEnd(),
    ).Description("Placed by Ana Lima."),
).Gap(8)`),
		),
		pageHeaderPlayground(),
		section("Properties and methods", api("PageHeader PageHeaderEl")),
		section("Keyboard and accessibility",
			prose("The title is the `h1` of the page. Use one `PageHeader` for each screen, and `Heading` for the parts under it."),
		),
		section("Related components", related("breadcrumb", "app-bar", "heading")),
	)
}

type pageHeaderPlayState struct {
	title                string
	description, actions bool
}

func pageHeaderPlayground() ui.Component {
	k := newKnobs()
	title := k.text("Title", "Customers")
	description := k.flag("Description", true)
	actions := k.flag("Actions", true)
	return section("Playground",
		playground("page-header-play", k,
			func() pageHeaderPlayState {
				return pageHeaderPlayState{title.Get(), description.Get(), actions.Get()}
			},
			func(s pageHeaderPlayState) ui.Component {
				var list []ui.Component
				if s.actions {
					list = []ui.Component{ui.Button("Import"), ui.Button("New").Variant(ui.Primary)}
				}
				h := admin.PageHeader(s.title, list...)
				if s.description {
					h.Description("People and companies that buy from us.")
				}
				return pageHeaderMiniature(h)
			},
			func(s pageHeaderPlayState) string {
				return lines(
					`admin.PageHeader("`+s.title+`"`+when(s.actions, `, ui.Button("Import"), ui.Button("New").Variant(ui.Primary)`)+")"+
						when(s.description, "."),
					when(s.description, `    Description("People and companies that buy from us.")`),
				)
			}),
	)
}
