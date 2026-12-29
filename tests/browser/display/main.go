//go:build js && wasm

// Command display puts on one page the cards, lists and small parts whose
// measures and keys are the browser's. It exists for the browser tests.
package main

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

func main() {
	pressed, went := reactive.NewSignal(0), reactive.NewSignal("")
	period, used, unknown, find := reactive.NewSignal("month"), reactive.NewSignal(95), reactive.NewSignal(false), reactive.NewSignal("ana")
	add := func() { pressed.Set(pressed.Get() + 1) }
	alert := ui.Alert(ui.Warning, ui.Text("In 12 days")).Title("The certificate expires").Icon(icons.Warning()).Attr("data-testid", "alert")
	core.Mount(dom.Body(), html.Main(ui.VBox(
		ui.Heading("Display").Level(1),
		ui.Card(ui.KeyValues(ui.KV("Name", ui.Text("Ana")), ui.KV("Limit", ui.Text("$450.00"))).Columns(2)).
			Title("Details").Subtitle("Of the customer").Icon(icons.User()).Level(2).
			Actions(ui.Button("Edit").Attr("data-testid", "edit").OnClick(add)).Footer(ui.Text("Checked today")).
			Collapsible(ui.MD).Attr("data-testid", "card"),
		ui.Card(ui.List(
			ui.ListItem("Ana").Text("Finance").Leading(ui.Avatar("Ana").Icon(icons.User()).Square()).Selected(reactive.NewSignal(true)).
				OnClick(add).Trailing(ui.IconButton(icons.Trash()).Label("Remove Ana").Variant(ui.Ghost).Tone(ui.Danger)),
			ui.ListItem("Bia").Href("/bia", went.Set),
			ui.ListItem("Only shown"),
		).Label("People").Attr("data-testid", "list")).Flush().Attr("data-testid", "flush"),
		ui.Card(ui.Text("Orders"), ui.Text("12")).Href("/orders", went.Set).Gap(4).Attr("data-testid", "link"),
		ui.Card(ui.Text("Add"), ui.Text("one")).OnClick(add).Gap(4).Attr("data-testid", "press"),
		ui.Segmented(period, ui.Option{Value: "month", Label: "Month"}, ui.Option{Value: "week", Label: "Week"}).Label("Period").Attr("data-testid", "period"),
		ui.ProgressBar(used).Label("Disk").Thresholds(70, 90).Indeterminate(unknown),
		alert,
		ui.HBox(ui.FilterText(find, "Search").Icon(icons.Search()).Clearable().Grow(1).MaxWidth(ui.Px(200)).Attr("data-testid", "find")),
		ui.Button("Sign in").Block().Attr("data-testid", "block"),
		ui.Heading("Small").Size(6).Attr("data-testid", "small"),
		html.P(html.TextFunc(pressed, strconv.Itoa)).Attr("data-testid", "pressed"),
		html.P(html.TextOf(went)).Attr("data-testid", "went"),
		html.P(html.TextOf(period)).Attr("data-testid", "chosen"),
	).Gap(12).Padding(16)))
	select {}
}
