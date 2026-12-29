//go:build js && wasm

// Command forms puts on one page the dialogs and the fields whose behavior
// is the browser's: what is over what, where the focus goes, what Escape
// does. It exists for the browser tests.
package main

import (
	"errors"
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

func main() {
	toasts := ui.NewToaster()
	form := ui.NewForm()
	name := ui.NewField(form, "name", "", ui.Required[string]("Enter a name"))
	other := ui.NewForm()
	password := ui.NewField(other, "password", "")
	limit := ui.NewField(other, "limit", 0)
	folders := ui.NewListField[string](other, "folders", nil)
	dns := ui.NewField(other, "dns", "")
	city := ui.NewField(other, "city", "sp")
	cities := reactive.NewSignalFunc[[]ui.Option](nil, nil)
	nodes := reactive.NewSignalFunc([]ui.TreeNode{
		{ID: "docs", Label: "Documents", Children: []ui.TreeNode{{ID: "contracts", Label: "Contracts"}}},
	}, nil)
	creating, deleting, waiting, beside := reactive.NewSignal(false), reactive.NewSignal(false), reactive.NewSignal(false), reactive.NewSignal(false)
	var answer func(error)
	send := func(done func(error)) { answer = done }
	button := func(id, label string, fn func()) ui.Component {
		return ui.Button(label).Attr("data-testid", id).OnClick(fn)
	}
	// Outside every dialog, as what a server says arrives.
	dom.Root().On("answer-ok", func(dom.Event) { answer(nil) })
	dom.Root().On("answer-error", func(dom.Event) { answer(errors.New("Refused")) })
	dom.Root().On("say", func(dom.Event) { toasts.Info("Something happened") })
	dom.Root().On("let-go", func(dom.Event) { waiting.Set(false) })

	core.Mount(dom.Body(), html.Main(ui.VBox(
		ui.Heading("Forms").Level(1),
		button("create", "Create", func() { creating.Set(true) }),
		ui.FormDialog(creating, "New customer", form, send, ui.Input(name).Label("Name").Required()),
		button("delete", "Delete", func() { deleting.Set(true) }),
		ui.ConfirmDialog(deleting, "Delete it?", nil).Labels("Delete it", "Keep").Danger().Wait(send).Typed("example.com"),
		button("wait", "Wait", func() { waiting.Set(true) }),
		ui.Dialog(waiting, "Restarting", ui.Text("Wait")).Icon(icons.Clock()).Width(ui.Px(400)).Persistent(),
		ui.PasswordInput(password).Label("Password").Attr("data-testid", "password"),
		ui.NumberInput(limit).Label("Limit").EmptyAt(0).Attr("data-testid", "limit"),
		ui.MultiSelect(folders).Label("Folders").Free().Attr("data-testid", "folders"),
		ui.Combobox(dns, ui.Option{Value: "8.8.8.8", Label: "Google"}).Label("DNS").Free().Attr("data-testid", "dns"),
		html.P(html.TextFunc(dns, func(s string) string { return s })).Attr("data-testid", "dns-value"),
		html.P(html.TextFunc(limit, strconv.Itoa)).Attr("data-testid", "limit-value"),
		ui.Select(city).Label("City").Empty("Any").OptionsOf(cities).Attr("data-testid", "city"),
		button("cities", "Bring the cities", func() {
			cities.Set([]ui.Option{{Value: "rj", Label: "Rio"}, {Value: "sp", Label: "São Paulo"}})
		}),
		html.Div(ui.TreeOf(nodes).Label("Tree")).Attr("data-testid", "tree"),
		ui.HBox(
			ui.Box(button("order", "Order 1", func() { beside.Set(true) })).Grow(1),
			ui.Drawer(beside, "Order 1", ui.Text("Details")).Width(ui.Px(200)).Docked(ui.SM),
		).Gap(8),
		toasts.View(),
	).Gap(12).Padding(16)))
	dom.Root().On("more-nodes", func(dom.Event) {
		nodes.Set(append([]ui.TreeNode{{ID: "new", Label: "A new one"}}, nodes.Get()...))
	})
	select {}
}
