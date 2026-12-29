//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

// Lists, names with their values, joined options, and what cards, alerts,
// buttons and the small parts gained with them.

func listPage() ui.Component {
	picked := reactive.NewSignal("")
	is := func(id string) reactive.Value[bool] {
		return reactive.NewComputed(nil, func() bool { return picked.Get() == id }, picked)
	}
	person := func(name, area string) ui.Component {
		return ui.ListItem(name).Text(area).Leading(ui.Avatar(name).Size(ui.Small)).
			Selected(is(name)).OnClick(func() { picked.Set(name) }).
			Trailing(ui.IconButton(icons.Trash()).Label("Remove " + name).Variant(ui.Ghost).Size(ui.Small))
	}
	return component("List",
		"Records one under the other, each with up to two lines, something before them and actions after.",
		section("Basic usage",
			example(
				ui.Card(ui.List(
					person("Ana Lima", "Finance"),
					person("Bruno Reis", "Logistics"),
					person("Carla Souza", "Sales"),
				).Label("People")).Flush().MaxWidth(ui.Px(420)).Attr("data-testid", "people"),
				imported(`
ui.Card(ui.List(
    ui.ListItem("Ana Lima").Text("Finance").
        Leading(ui.Avatar("Ana Lima").Size(ui.Small)).
        Selected(chosen).                       // a reactive.Value[bool]
        OnClick(func() { show("Ana Lima") }).
        Trailing(ui.IconButton(icons.Trash()).Label("Remove Ana Lima").Variant(ui.Ghost).Size(ui.Small)),
).Label("People")).Flush()`, "ui", "ui/icons")),
			prose("`OnClick` makes the text of the item a button. What `Trailing` shows is beside it, so it is pressed on its own. A `Card` with `Flush` lets the lines reach its edges."),
		),
		listLinks(),
		listChanging(),
		listParts(),
		section("Classes, attributes and the element",
			example(listElements(), `
l := ui.List(item).Class("doc-wide").Attr("data-part", "shares")
l.Element().Attr("data-count", "1")

item := ui.ListItem("Contracts").Class("doc-wide").Attr("data-id", "7")
item.Element().Attr("data-kind", "folder")`),
		),
		section("Properties and methods", api("List ListEl ListItem ListItemEl")),
		section("Events", events("ListItemEl")),
		section("Keyboard and accessibility",
			list(
				"Each item that is pressed is one stop of Tab, and so is each action after it.",
				"The selected item is announced as the current one.",
				"For columns that line up use a `Table`, and for thousands of rows a `VirtualList`.",
			),
		),
		section("Related components", related("card", "key-values", "table", "virtual")),
	)
}

func listLinks() ui.Component {
	return section("Links and items that only show",
		example(
			ui.Card(ui.List(
				ui.ListItem("Card").Text("A surface with a border.").Leading(icons.ArrowRight()).Href("/ui/card", navigate),
				ui.ListItem("Backup").Text("Every day at 02:00").Leading(icons.Database()).Trailing(ui.Badge("On").Variant(ui.Success)),
			)).Flush().MaxWidth(ui.Px(420)), `
ui.ListItem("Card").Text("A surface with a border.").
    Leading(icons.ArrowRight()).Href("/ui/card", r.Navigate) // r is the router

ui.ListItem("Backup").Text("Every day at 02:00").
    Leading(icons.Database()).Trailing(ui.Badge("On").Variant(ui.Success))`),
		prose("`Href` takes the function that navigates, because the components do not know the router. With `nil` the browser follows the link and loads the page again."),
	)
}

func listChanging() ui.Component {
	busy, state := reactive.NewSignal(false), reactive.NewSignal("Never run")
	return section("A text that changes, and an item that waits",
		example(
			ui.VBox(
				ui.Card(ui.List(
					ui.ListItem("Run the backup").TextOf(state).Leading(icons.Play()).Disabled(busy).OnClick(func() { state.Set("Run just now") }),
				)).Flush().MaxWidth(ui.Px(420)),
				ui.Button("Block or release").OnClick(func() { busy.Set(!busy.Get()) }),
			).Gap(12), `
ui.ListItem("Run the backup").
    TextOf(state).  // a reactive.Value[string]
    Disabled(busy). // a reactive.Value[bool]
    OnClick(run)`),
	)
}

func listElements() ui.Component {
	item := ui.ListItem("Contracts").Class("doc-wide").Attr("data-id", "7")
	item.Element().Attr("data-kind", "folder")
	l := ui.List(item).Class("doc-wide").Attr("data-part", "shares")
	l.Element().Attr("data-count", "1")
	return l
}

func keyValuesPage() ui.Component {
	return component("KeyValues",
		"The facts of a record: names and their values, only to read.",
		section("Basic usage",
			example(
				ui.Card(ui.KeyValues(
					ui.KV("Name", ui.Text("Ana Lima")),
					ui.KV("Status", ui.Badge("Active").Variant(ui.Success).Dot()),
					ui.KV("Limit", ui.Text("$450.00")),
				)).MaxWidth(ui.Px(420)),
				imported(`
ui.KeyValues(
    ui.KV("Name", ui.Text("Ana Lima")),
    ui.KV("Status", ui.Badge("Active").Variant(ui.Success).Dot()),
    ui.KV("Limit", ui.Text("$450.00")),
)`, "ui")),
		),
		section("In columns",
			example(
				ui.Card(ui.KeyValues(
					ui.KV("Company", ui.Text("Aurora Mills")),
					ui.KV("Registration", ui.Text("110.042.490")),
					ui.KV("Environment", ui.Text("Production")),
					ui.KV("Monthly limit", ui.Text("$450,000.00")),
				).Columns(4)).Attr("data-testid", "kv-columns"), `
ui.KeyValues(pairs...).Columns(4)`),
			prose("The name goes over the value. Where four do not fit there are fewer in a line, without a breakpoint."),
		),
		section("Classes, attributes and the element",
			example(keyValuesElement(), `
k := ui.KeyValues(ui.KV("Port", ui.Text("8082"))).Class("doc-wide").Attr("data-part", "server")
k.Element().Attr("data-count", "1")`),
		),
		section("Properties and methods", api("KeyValues KeyValuesEl KV")),
		section("Keyboard and accessibility",
			prose("It is a description list: a screen reader says each name with its value. It takes no focus, apart from what the values have."),
		),
		section("Related components", related("card", "list", "table")),
	)
}

func keyValuesElement() ui.Component {
	k := ui.KeyValues(ui.KV("Port", ui.Text("8082"))).Class("doc-wide").Attr("data-part", "server")
	k.Element().Attr("data-count", "1")
	return k
}

func segmentedPage() ui.Component {
	period, view, off, said := reactive.NewSignal("month"), reactive.NewSignal("list"), reactive.NewSignal(false), reactive.NewSignal("")
	periods := []ui.Option{{Value: "month", Label: "Month"}, {Value: "week", Label: "Week"}, {Value: "day", Label: "Day"}}
	return component("Segmented",
		"A few options joined in a row, of which one is always chosen.",
		section("Basic usage",
			example(
				ui.VBox(
					ui.Segmented(period, periods...).Label("Period").OnChange(func(v string) { said.Set("Chosen: " + v) }).Attr("data-testid", "period"),
					ui.TextValue(said).Muted(),
				).Gap(12).Align(ui.AlignStart),
				imported(`
period := reactive.NewSignal("month")

ui.Segmented(period,
    ui.Option{Value: "month", Label: "Month"},
    ui.Option{Value: "week", Label: "Week"},
    ui.Option{Value: "day", Label: "Day"},
).Label("Period").OnChange(func(v string) { load(v) })`, "reactive", "ui")),
			prose("`OnChange` is called after the value changed, and not when the option already chosen is pressed again."),
		),
		section("With icons, and the whole width",
			example(
				ui.Segmented(view, ui.Option{Value: "list", Label: "List"}, ui.Option{Value: "table", Label: "Table"}).Label("View").
					Icon("list", icons.List()).Icon("table", icons.Table()).Block().Class("doc-wide").Attr("data-part", "view"), `
ui.Segmented(view, ui.Option{Value: "list", Label: "List"}, ui.Option{Value: "table", Label: "Table"}).
    Label("View").
    Icon("list", icons.List()).Icon("table", icons.Table()).
    Block().Class("doc-wide").Attr("data-part", "view")`),
		),
		section("Disabled",
			example(
				ui.VBox(
					ui.Segmented(period, periods...).Label("Period").Disabled(off),
					ui.Button("Block or release").OnClick(func() { off.Set(!off.Get()) }),
				).Gap(12).Align(ui.AlignStart), `
ui.Segmented(period, options...).Label("Period").Disabled(off) // a reactive.Value[bool]`),
		),
		section("Properties and methods", api("Segmented SegmentedEl")),
		section("Events", events("SegmentedEl")),
		section("Keyboard and accessibility",
			list(
				"The row is one stop of Tab; the arrows choose. It is announced as a group of radio buttons, named by `Label`.",
				"Use it for two to five short options that apply at once. In a form that is submitted use a `RadioGroup`, and for more options a `Select`.",
			),
		),
		section("Related components", related("radio-group", "chip", "tabs", "select")),
	)
}

func cardParts() ui.Component {
	open := reactive.NewSignal(3)
	return sections(
		section("Header and footer",
			example(
				ui.Card(
					ui.KeyValues(ui.KV("Company", ui.Text("Aurora Mills")), ui.KV("Limit", ui.Text("$450,000.00"))).Columns(2),
				).Title("Tax settings").Subtitle("Head office").Icon(icons.Building()).Level(3).
					Actions(ui.Button("Edit").Icon(icons.Pencil())).
					Footer(ui.Text("Checked today at 17:20").Muted()).Attr("data-testid", "card-parts"), `
ui.Card(facts).
    Title("Tax settings").Subtitle("Head office").Icon(icons.Building()).
    Level(3). // the level of the heading; its size stays
    Actions(ui.Button("Edit").Icon(icons.Pencil())).
    Footer(ui.Text("Checked today at 17:20").Muted())`),
			prose("Call the methods of the card first: those of `Layout` return a `*ui.Layout`, which has no `Title`."),
		),
		section("Stacked content, and a title that changes",
			example(
				ui.VBox(
					ui.Card(ui.Text("Aurora Mills"), ui.Text("Blue Harbor")).
						TitleOf(reactive.NewComputed(nil, func() string { return "Open: " + format(open.Get()) }, open)).Gap(8),
					ui.Card(ui.Text("A step of the scale"), ui.Text("between the two.")).GapOf(ui.SpaceSM),
					ui.Button("One more").OnClick(func() { open.Set(open.Get() + 1) }),
				).Gap(12), `
ui.Card(rows...).TitleOf(title).Gap(8) // title is a reactive.Value[string]
ui.Card(rows...).GapOf(ui.SpaceSM)`),
			prose("`Gap` puts what is in the card one under the other. Without it the content flows as in any block."),
		),
		section("Closed on a phone",
			example(
				ui.Card(ui.Text("Seen at once on a wide screen, and at a touch on a narrow one.")).
					Title("Details").Collapsible(ui.MD).Attr("data-testid", "card-collapsible"), `
ui.Card(details).Title("Details").Collapsible(ui.MD)`),
		),
		section("The whole card pressed",
			example(
				ui.Grid(
					ui.Card(ui.Text("Lists").Muted(), ui.Heading("12").Level(3)).Href("/ui/list", navigate).Gap(4),
					ui.Card(ui.Text("One more").Muted(), ui.HeadingOf(reactive.NewComputed(nil, func() string { return format(open.Get()) }, open)).Level(3)).
						OnClick(func() { open.Set(open.Get() + 1) }).Gap(4),
				).Columns(2).Gap(12).Attr("data-testid", "card-pressed"), `
ui.Card(ui.Text("Orders").Muted(), ui.Heading("12").Level(3)).Href("/orders", r.Navigate).Gap(4)

ui.Card(ui.Text("One more").Muted(), count).OnClick(add).Gap(4)`),
			prose("Use `Href` for what goes somewhere, so that it opens in another tab too, and `OnClick` for what does something. Put nothing that can be pressed inside such a card."),
		),
		section("From edge to edge",
			example(
				ui.Card(ui.List(ui.ListItem("Contracts"), ui.ListItem("Invoices"))).Title("Folders").Flush().MaxWidth(ui.Px(420)), `
ui.Card(ui.List(items...)).Title("Folders").Flush()`),
		),
	)
}

func format(n int) string { return ui.FormatNumber(float64(n), 0) }

func alertParts() ui.Component {
	return section("Title and icon",
		example(
			ui.VBox(
				ui.Alert(ui.Success, ui.Text("18 invoices in 1.4 s, none refused.")).Title("Batch 841 authorized").Icon(icons.CheckCircle()),
				ui.Alert(ui.Warning, ui.Text("Renew the file in Settings.")).Title("The certificate expires in 12 days").Icon(icons.Warning()),
			).Gap(8).Attr("data-testid", "alert-parts"), `
ui.Alert(ui.Success, ui.Text("18 invoices in 1.4 s, none refused.")).
    Title("Batch 841 authorized").Icon(icons.CheckCircle())
ui.Alert(ui.Warning, ui.Text("Renew the file in Settings.")).
    Title("The certificate expires in 12 days").Icon(icons.Warning())`),
	)
}

func progressParts() ui.Component {
	used, counting := reactive.NewSignal(60), reactive.NewSignal(true)
	return sections(
		section("A color for how full it is",
			example(
				ui.VBox(
					ui.ProgressBar(used).Label("Disk space").Thresholds(75, 90),
					ui.ProgressBar(used).Label("Imported").Variant(ui.Success),
					ui.Button("Fill").OnClick(func() { used.Set((used.Get() + 16) % 101) }),
				).Gap(12).Align(ui.AlignStart).Attr("data-testid", "progress-tones"), `
ui.ProgressBar(used).Label("Disk space").Thresholds(75, 90) // warning from 75, danger from 90
ui.ProgressBar(done).Label("Imported").Variant(ui.Success)`),
			prose("A color says nothing to who does not tell colors apart: write the value beside the bar."),
		),
		section("While the total is not known",
			example(
				ui.VBox(
					ui.ProgressBar(used).Label("Scanning").Indeterminate(counting),
					ui.Button("The total is known, or not").OnClick(func() { counting.Set(!counting.Get()) }),
				).Gap(12).Align(ui.AlignStart), `
ui.ProgressBar(done).Label("Scanning").Indeterminate(counting) // a reactive.Value[bool]`),
		),
	)
}

func avatarParts() ui.Component {
	return section("What is not a person",
		example(
			ui.HBox(
				ui.Avatar("Finance").Icon(icons.Users()).Square(),
				ui.Avatar("File server").Icon(icons.Server()).Square().Variant(ui.Info),
				ui.Avatar("Blocked").Icon(icons.Ban()).Variant(ui.Danger),
			).Gap(12).Align(ui.AlignCenter), `
ui.Avatar("Finance").Icon(icons.Users()).Square()
ui.Avatar("File server").Icon(icons.Server()).Square().Variant(ui.Info)
ui.Avatar("Blocked").Icon(icons.Ban()).Variant(ui.Danger)`),
	)
}

func accordionParts() ui.Component {
	return section("Two lines, an icon and a badge",
		example(
			ui.Accordion(
				ui.AccordionItem{Title: "Taxes", Subtitle: "Two rates in use", Leading: icons.Percent(),
					Trailing: ui.Badge("Set").Variant(ui.Success), Content: func() ui.Component { return ui.Text("12% and 18%.") }},
				ui.AccordionItem{Title: "Bank", Subtitle: "No account yet", Leading: icons.CreditCard(),
					Trailing: ui.Badge("To do").Variant(ui.Warning), Content: func() ui.Component { return ui.Text("Add an account.") }},
			), `
ui.AccordionItem{
    Title: "Taxes", Subtitle: "Two rates in use",
    Leading:  icons.Percent(),
    Trailing: ui.Badge("Set").Variant(ui.Success),
    Content:  taxes,
}`),
	)
}

func buttonTones() ui.Component {
	return section("A color without a shape, and the whole width",
		example(
			ui.VBox(
				ui.HBox(
					ui.IconButton(icons.Trash()).Label("Remove the share").Variant(ui.Ghost).Tone(ui.Danger),
					ui.Button("Restore").Icon(icons.Undo()).Variant(ui.Ghost).Tone(ui.Primary),
				).Gap(8),
				ui.Button("Sign in").Variant(ui.Primary).Block(),
				ui.Button("Search").Icon(icons.Search()).Block().AlignStart(),
			).Gap(8).MaxWidth(ui.Px(320)), `
ui.IconButton(icons.Trash()).Label("Remove the share").Variant(ui.Ghost).Tone(ui.Danger)
ui.Button("Restore").Icon(icons.Undo()).Variant(ui.Ghost).Tone(ui.Primary)
ui.Button("Sign in").Variant(ui.Primary).Block()
ui.Button("Search").Icon(icons.Search()).Block().AlignStart()`),
	)
}

func headingSized() ui.Component {
	return section("The size apart from the level",
		example(ui.Heading("Permissions of the folder").Level(2).Size(4), `
ui.Heading("Permissions of the folder").Level(2).Size(4) // an h2 as small as an h4`),
		prose("The level says where the part stands in the page; the size is only how it looks."),
	)
}

func menuLabelled() ui.Component {
	return section("A line that is not an item",
		example(
			ui.Dropdown(ui.Text("Ana Lima"),
				ui.MenuLabel("Domain administrator"),
				ui.MenuItem("Profile").Icon(icons.User()),
				ui.MenuSeparator(),
				ui.MenuItem("Sign out").Icon(icons.LogOut()),
			), `
ui.Dropdown(ui.Text("Ana Lima"),
    ui.MenuLabel("Domain administrator"),
    ui.MenuItem("Profile").Icon(icons.User()),
    ui.MenuSeparator(),
    ui.MenuItem("Sign out").Icon(icons.LogOut()),
)`),
		prose("`MenuLabel` is text: the arrows pass over it and a letter does not find it."),
	)
}

func filterTextParts() ui.Component {
	find := reactive.NewSignal("")
	return section("The search box",
		example(
			ui.HBox(
				ui.FilterText(find, "Search orders").Icon(icons.Search()).Clearable().Grow(1).MinWidth(ui.Px(160)).MaxWidth(ui.Px(320)),
				ui.FilterText(find, "The same text").Width(ui.Px(140)).Class("doc-wide").Attr("data-part", "same"),
			).Gap(8).Wrap().Attr("data-testid", "filter-text"), `
ui.FilterText(view.Search(), "Search orders").
    Icon(icons.Search()).Clearable(). // these two first
    Grow(1).MinWidth(ui.Px(160)).MaxWidth(ui.Px(320))

ui.FilterText(view.Search(), "The same text").Width(ui.Px(140)).Class("doc-wide").Attr("data-part", "same")`),
		prose("`Clearable` shows a button while there is a text; Escape empties the box too."),
	)
}
