//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

// What dialogs, drawers, cards, lists and the grid gained when a first
// application had been moved to v0.4.7.

func confirmTexts() ui.Component {
	open, on, host := reactive.NewSignal(false), reactive.NewSignal(false), reactive.NewSignal("SRV01")
	locked := reactive.NewSignal(false)
	return section("Texts, tone and a condition",
		example(
			core.Func(func(ctx *core.Context) ui.Component {
				act := reactive.NewComputed(ctx.Scope(), func() string {
					if on.Get() {
						return "Turn off"
					}
					return "Turn on"
				}, on)
				return ui.VBox(
					ui.HBox(
						ui.Button("Maintenance of the server").Icon(icons.Server()).OnClick(func() { open.Set(true) }),
						ui.Button("Block or release").OnClick(func() { locked.Set(!locked.Get()) }),
					).Gap(8).Wrap(),
					ui.ConfirmDialog(open, "Maintenance", func() { on.Set(!on.Get()) },
						ui.Text("Who is connected loses the connection.")).
						LabelsOf(act, "Not now").
						Icon(icons.Warning()).Variant(ui.Warning).CloseLabel("Close without changing").
						Disabled(locked).
						TypedOf(host).IgnoreCase().
						TypedLabel(func(name string) string { return "Type the name of the server: " + name }),
				).Gap(12).Align(ui.AlignStart)
			}), `
ui.ConfirmDialog(open, "Maintenance", toggle, body).
    LabelsOf(act, "Not now").            // act is a reactive.Value[string]
    Icon(icons.Warning()).
    Variant(ui.Warning).
    CloseLabel("Close without changing").
    Disabled(locked).                    // a reactive.Value[bool]
    TypedOf(host).IgnoreCase().          // "srv01" is taken for "SRV01"
    TypedLabel(func(name string) string { return "Type the name of the server: " + name })`),
		prose("`LabelsOf` is for a dialog that serves two actions. When the answer to `Wait` takes the user somewhere else, give `done` the error `ui.ErrKeepOpen`: the dialog stays, free again, without a message."),
	)
}

func formDialogCondition() ui.Component {
	open, users, reading := reactive.NewSignal(false), reactive.NewSignal(0), reactive.NewSignal(true)
	form := ui.NewForm()
	folder := ui.NewField(form, "folder", "", ui.Required[string]("Enter a folder"))
	letter := ui.NewField(form, "letter", "S")
	return section("A button that waits and says how many",
		example(
			core.Func(func(ctx *core.Context) ui.Component {
				label := reactive.NewComputed(ctx.Scope(), func() string { return "Import " + strconv.Itoa(users.Get()) }, users)
				return overlayOpener("Import users", open,
					ui.FormDialog(open, "Import users", form, func(done func(error)) { answerLater(done, nil) },
						ui.HBox(
							ui.Select(letter, ui.Option{Value: "S", Label: "S:"}, ui.Option{Value: "T", Label: "T:"}).Label("Drive").Width(ui.Px(96)),
							ui.Input(folder).Label("Folder").Required().Autofocus().Grow(1),
						).Gap(12),
						ui.Button("Read the file").Icon(icons.File()).OnClick(func() {
							reading.Set(true)
							dom.SetTimeout(700, func() { users.Set(12); reading.Set(false) })
						}),
					).LabelsOf(label, "Cancel").Disabled(reading).Variant(ui.Primary).CloseLabel("Close without importing"))
			}), `
ui.FormDialog(open, "Import users", form, send,
    ui.HBox(
        ui.Select(letter, drives...).Label("Drive").Width(ui.Px(96)),
        ui.Input(folder).Label("Folder").Required().Autofocus().Grow(1),
    ).Gap(12),
    ui.Button("Read the file").OnClick(read),
).
    LabelsOf(label, "Cancel"). // label is a reactive.Value[string]
    Disabled(reading).         // a reactive.Value[bool]
    Variant(ui.Primary).
    CloseLabel("Close without importing")`),
		prose("`Disabled` is for a condition of no field, such as a file that is still being read. For what a field lacks give it a validator: a button that is only dimmed does not say why. `Width` and `Grow` put fields side by side, and the focus starts on the one with `Autofocus`."),
	)
}

func drawerSticky() ui.Component {
	open := reactive.NewSignal(false)
	var lines []ui.Component
	for i := 1; i <= 30; i++ {
		lines = append(lines, ui.Text("Change "+strconv.Itoa(i)))
	}
	return section("In view beside a long page",
		example(
			ui.HBox(
				ui.VBox(ui.Button("Show the history").OnClick(func() { open.Set(true) }), ui.Box().Height(ui.Px(700))).Grow(1),
				ui.Drawer(open, "History", ui.VBox(lines...).Gap(8)).Width("clamp(240px, 35%, 460px)").
					Docked(ui.LG).Sticky(ui.Px(72)).Class("doc-wide"),
			).Gap(16), `
ui.HBox(
    ui.Box(longGrid).Grow(1),
    ui.Drawer(open, "History", changes).
        Width("clamp(240px, 35%, 460px)"). // any CSS length
        Docked(ui.LG).
        Sticky(ui.Px(72)). // under a fixed bar of 56 pixels
        Class("doc-wide"),
)`),
		prose("With `Sticky` the drawer stays at that distance from the top while the page scrolls. It is no taller than the window, and what is in it scrolls between its title and its footer."),
	)
}

func cardBound() ui.Component {
	open, found := reactive.NewSignal(true), reactive.NewSignal("Nothing searched yet")
	return section("Open and closed from outside",
		example(
			ui.Card(
				ui.Text("On a phone this card starts open and closes when there is an answer."),
				ui.Button("Search").Icon(icons.Search()).OnClick(func() { found.Set("42 orders"); open.Set(false) }),
			).Title("Filters").SubtitleOf(found).Open(open).Collapsible(ui.MD).Gap(12), `
open := reactive.NewSignal(true)

ui.Card(filters...).Title("Filters").
    SubtitleOf(found).           // a reactive.Value[string]
    Open(open).Collapsible(ui.MD)`),
	)
}

func alertFollows() ui.Component {
	domain := reactive.NewSignal("example.com")
	return section("A title that changes",
		example(
			core.Func(func(ctx *core.Context) ui.Component {
				title := reactive.NewComputed(ctx.Scope(), func() string { return "Domain " + domain.Get() + " found" }, domain)
				return ui.VBox(
					ui.Alert(ui.Success, ui.Text("Two controllers answered.")).TitleOf(title),
					ui.Button("Look for another").OnClick(func() { domain.Set("example.org") }),
				).Gap(8).Align(ui.AlignStart)
			}), `
ui.Alert(ui.Success, detail).TitleOf(title) // title is a reactive.Value[string]`),
	)
}

func listParts() ui.Component {
	return section("More on each line",
		example(
			ui.Card(ui.List(
				ui.ListItem("Created a user").Beside(ui.Text("ana.lima").Muted()).Text("Today, by admin").
					Leading(icons.User()).End(ui.Text("14:30").Caption()).OnClick(func() {}),
				ui.ListItem("Changed a password").Beside(ui.Text("bruno.reis").Muted()).
					Under(ui.Text("Today, by admin · "), ui.Badge("Refused").Variant(ui.Danger)).
					Leading(icons.Lock()).End(ui.Text("14:12").Caption()).OnClick(func() {}),
			)).Flush().MaxWidth(ui.Px(460)), `
ui.ListItem("Changed a password").
    Beside(ui.Text("bruno.reis").Muted()).              // on the line of the title
    Under(ui.Text("Today · "), ui.Badge("Refused").Variant(ui.Danger)). // the second line
    End(ui.Text("14:12").Caption()).                    // at the end, inside what is pressed
    OnClick(show)`),
		prose("`Beside`, `Under` and `End` are part of what is pressed, so nothing in them is pressed on its own: a button goes in `Trailing`."),
	)
}

func comboboxOptionsOf() ui.Component {
	city := ui.NewField(ui.NewForm(), "city", "")
	cities, bring := lateCities()
	return section("Options that change",
		example(narrow(ui.Combobox(city).Label("City").OptionsOf(cities), bring), `
ui.Combobox(city).Label("City").OptionsOf(cities) // cities is a reactive.Value[[]ui.Option]`),
		prose("The options may arrive after the record: the field keeps what it holds, and shows its label when an option has it."),
	)
}

func multiSelectOptionsOf() ui.Component {
	chosen := ui.NewListField[string](ui.NewForm(), "cities", nil)
	cities, bring := lateCities()
	return section("Options that change",
		example(narrow(ui.MultiSelect(chosen).Label("Cities").OptionsOf(cities), bring), `
ui.MultiSelect(chosen).Label("Cities").OptionsOf(cities) // cities is a reactive.Value[[]ui.Option]`),
		prose("The list stays open for another choice. Pressing the control again, Escape or Tab puts it away; in a dialog it leaves the buttons at the bottom in reach."),
	)
}

func lateCities() (reactive.Value[[]ui.Option], ui.Component) {
	cities := reactive.NewSignalFunc([]ui.Option{{Value: "rec", Label: "Recife"}}, nil)
	return cities, ui.Button("Bring the others").OnClick(func() {
		cities.Set([]ui.Option{{Value: "rec", Label: "Recife"}, {Value: "sal", Label: "Salvador"}, {Value: "nat", Label: "Natal"}})
	})
}

func gridCardParts() ui.Component {
	type entry struct {
		Name, Login string
		Folder      bool
	}
	rows := reactive.NewSignalFunc([]entry{{"Sales", "", true}, {"Ana Lima", "ana.lima", false}}, nil)
	in := reactive.NewSignal("")
	return section("Shorter cards, and rows that are not all pressed",
		example(
			ui.VBox(
				ui.Box(ui.DataGrid(rows, func(e entry) string { return e.Name },
					ui.GridColumn[entry]{Title: "Login", Cell: func(e entry) ui.Component { return ui.Text(e.Login) }},
					ui.GridColumn[entry]{Title: "Name", CardTitle: true, Cell: func(e entry) ui.Component { return ui.Text(e.Name) }},
				).Caption("Objects").CardsAlways().CardsSkipEmpty().
					OnRowClickIf(func(e entry) bool { return e.Folder }, func(e entry) { in.Set("In " + e.Name) })).MaxWidth(ui.Px(360)),
				ui.TextValue(in).Muted(),
			).Gap(8), `
ui.DataGrid(rows, key,
    ui.GridColumn[Entry]{Title: "Login", Cell: login},
    ui.GridColumn[Entry]{Title: "Name", CardTitle: true, Cell: name}, // the title of each card
).Cards().
    CardsSkipEmpty(). // or CardSkipEmpty in one column
    OnRowClickIf(isFolder, open)`),
		prose("Empty is a cell without a component, or with a text that is \"\". A row `OnRowClickIf` leaves out has neither the pointer nor the stop of Tab."),
	)
}

func buttonBare() ui.Component {
	return section("Only the icon on a phone",
		example(
			ui.Button("New folder").Icon(icons.Plus()).IconBelow(ui.MD), `
ui.Button("New folder").Icon(icons.Plus()).IconBelow(ui.MD)`),
		prose("Below the breakpoint the text is not drawn and is still read by assistive technology. An `IconButton` never has a text, and gains nothing with it."),
	)
}

func textCaption() ui.Component {
	return section("A caption",
		example(
			ui.VBox(ui.Text("4.2 GB").Bold(), ui.Text("of 10 GB, measured at 14:30").Caption().Muted()).Gap(2), `
ui.Text("of 10 GB, measured at 14:30").Caption().Muted()`),
		prose("`Caption` is one size smaller, for what helps to read something else."),
	)
}

func fragmentExample() ui.Component {
	remote := reactive.NewSignal(false)
	form := ui.NewForm()
	host, port := ui.NewField(form, "host", ""), ui.NewField(form, "port", "445")
	return section("Several parts as one",
		example(
			ui.VBox(
				ui.Button("Local or remote").OnClick(func() { remote.Set(!remote.Get()) }),
				core.If(remote, ui.Fragment(ui.Input(host).Label("Server"), ui.Input(port).Label("Port")), nil),
			).Gap(16).MaxWidth(ui.Px(360)), `
ui.VBox(
    toggle,
    core.If(remote, ui.Fragment(
        ui.Input(host).Label("Server"),
        ui.Input(port).Label("Port"),
    ), nil),
).Gap(16)`),
		prose("`Fragment` has no box of its own: its parts take the gap of what holds them."),
	)
}
