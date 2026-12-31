//go:build js && wasm

// Command panels puts on one page the dialogs, the drawer, the cards and the
// messages whose place on the screen matters: what stays in reach, what does
// not move, what is not covered. It exists for the browser tests.
package main

import (
	"strconv"
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

type item struct {
	ID          int
	Name, Login string
	Folder      bool
}

func main() {
	ui.SetThemes(ui.NewTheme().Primary("#0b5cad").Surface("#FFF"), ui.NewTheme().Primary("#5aa9f5").PrimaryForeground("#0d1117"))
	said := reactive.NewSignal("")
	toasts := ui.NewToaster()
	toasts.Duration = 0

	creating, groupsOpen, drawer := reactive.NewSignal(false), reactive.NewSignal(false), reactive.NewSignal(false)
	form := ui.NewForm()
	kind := ui.NewField(form, "kind", "A")
	name := ui.NewField(form, "name", "", ui.Required[string]("Say the name"))
	owner := ui.NewField(form, "owner", "", ui.Required[string]("Say the owner"))
	record := ui.FormDialog(creating, "New record", form, func(done func(error)) { done(nil) },
		ui.Select(kind, ui.Option{Value: "A", Label: "A"}, ui.Option{Value: "B", Label: "B"}).Label("Kind"),
		ui.Input(name).Label("Name").Required().Autofocus().Attr("data-testid", "name"),
		ui.HBox(
			ui.Input(owner).Label("Owner").Grow(1).Attr("data-testid", "owner"),
			ui.Input(ui.NewField(form, "code", "")).Label("Code").Width(ui.Px(96)).Attr("data-testid", "code"),
		).Gap(12),
	)

	groups := ui.NewForm()
	chosen := ui.NewListField[string](groups, "groups", nil)
	options := reactive.NewSignalFunc([]ui.Option(nil), nil)
	picker := ui.FormDialog(groupsOpen, "Add to groups", groups, func(done func(error)) {
		said.Set("groups " + strconv.Itoa(len(chosen.Get())))
		done(nil)
	}, ui.MultiSelect(chosen).Label("Groups").OptionsOf(options).Attr("data-testid", "groups")).Labels("Apply", "Cancel")

	rows := reactive.NewSignalFunc([]item{{1, "Sales", "", true}, {2, "Ana Lima", "ana", false}}, nil)
	picked := ui.NewSelection[int]()
	grid := ui.DataGrid(rows, func(i item) int { return i.ID },
		ui.GridColumn[item]{Title: "Login", Cell: func(i item) ui.Component { return ui.Text(i.Login) }},
		ui.GridColumn[item]{Title: "Name", CardTitle: true, Cell: func(i item) ui.Component { return ui.Text(i.Name) }},
		ui.GridColumn[item]{Title: "Mark", Cell: func(i item) ui.Component { return icons.Check() }},
	).Caption("Objects").Selection(picked).Cards().CardsSkipEmpty().
		OnRowClickIf(func(i item) bool { return i.Folder }, func(i item) { said.Set("in " + i.Name) }).
		Toolbar(ui.Text("Objects")).
		ToolbarRow(ui.SelectionBar(picked, func(n int) string { return strconv.Itoa(n) + " selected" }, ui.Button("Remove").Size(ui.Small)))

	filter := reactive.NewSignal("")
	var lines []ui.Component
	for i := range 40 {
		lines = append(lines, ui.Text("Line "+strconv.Itoa(i)))
	}
	details := ui.Drawer(drawer, "Details", ui.VBox(lines...).Gap(16)).Width(ui.Px(360)).Docked(ui.LG).Sticky(ui.Px(24)).
		Footer(ui.Button("Save").Variant(ui.Primary).Attr("data-testid", "save").OnClick(func() { said.Set("saved") }))

	// Two lists at the end of a drawer that scrolls: the scenario moves them
	// with the box above.
	places := reactive.NewSignal(false)
	var towns []ui.Option
	for i := range 12 {
		towns = append(towns, ui.Option{Value: strconv.Itoa(i), Label: "Town " + strconv.Itoa(i)})
	}
	where := ui.NewForm()
	lists := ui.Drawer(places, "Places", ui.VBox(
		ui.Box().Height(ui.Px(100)).Attr("data-testid", "spacer"),
		ui.Combobox(ui.NewField(where, "from", ""), towns...).Label("From").Attr("data-testid", "from"),
		ui.Combobox(ui.NewField(where, "to", ""), towns...).Label("To").Attr("data-testid", "to"),
	).Gap(16)).Width(ui.Px(400))

	config := "[global]\n\tworkgroup = LAB\n"
	for i := range 60 {
		config += "\toption " + strconv.Itoa(i) + " = " + strings.Repeat("value ", 60) + "\n"
	}
	page := ui.NewForm()

	core.Mount(dom.Body(), ui.Box(html.Main(ui.VBox(
		ui.Heading("Panels").Level(1),
		ui.HBox(
			ui.Button("New").Attr("data-testid", "new").OnClick(func() { creating.Set(true) }),
			ui.Button("Groups").Attr("data-testid", "open-groups").OnClick(func() {
				var all []ui.Option
				for i := range 30 {
					all = append(all, ui.Option{Value: strconv.Itoa(i), Label: "Group " + strconv.Itoa(i)})
				}
				options.Set(all)
				groupsOpen.Set(true)
			}),
			ui.Button("Details").Attr("data-testid", "details").OnClick(func() { drawer.Set(true) }),
			ui.Button("Tell").Icon(icons.Info()).IconBelow(ui.MD).Attr("data-testid", "tell").OnClick(func() { toasts.Success("The properties were saved.") }),
		).Gap(8).Wrap(),
		html.P(html.TextOf(said)).Attr("data-testid", "said"),
		ui.Button("Places").Attr("data-testid", "places").OnClick(func() { places.Set(true) }),
		ui.NumberInput(ui.NewField(page, "days", 90)).Label("Days").Min(1).Attr("data-testid", "days"),
		ui.SourceView(reactive.NewSignal(config)).Label("smb.conf").Height(ui.Px(200)).Class("source").
			OnCopy(func(ok bool) { said.Set("copied " + strconv.FormatBool(ok)) }),
		variants("light"),
		ui.Box(ui.Text("Always dark"), variants("dark")).Scheme(ui.Dark).Padding(8).Attr("data-testid", "dark"),
		ui.HBox(
			ui.VBox(ui.FilterText(filter, "Find an account").Icon(icons.Search()).Attr("data-testid", "filter"), ui.Text("one")).Grow(1),
			ui.Box().Height(ui.Px(240)),
		).Gap(8),
		ui.HBox(
			ui.VBox(ui.Box(grid).Attr("data-testid", "grid"), ui.Box().Height(ui.Px(1600))).Grow(1),
			details,
		).Gap(16),
	).Gap(12).Padding(16)), record, picker, lists, toasts.View()))
	select {}
}

// variants is a button of each variant, filled and as a line, after one
// without a variant.
func variants(where string) ui.Component {
	row := []ui.Component{ui.Button("default")}
	for _, v := range []ui.Variant{ui.Primary, ui.Danger, ui.Success, ui.Warning, ui.Info} {
		row = append(row, ui.Button(string(v)).Variant(v), ui.Button(string(v)+" line").Variant(v).Outlined())
	}
	return ui.HBox(row...).Gap(8).Wrap().Attr("data-testid", "variants-"+where)
}
