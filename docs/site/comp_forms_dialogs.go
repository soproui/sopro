//go:build js && wasm

package main

import (
	"errors"
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

// Forms in dialogs, passwords, and the texts and options that change.

// answerLater stands for a server: it answers after a moment.
func answerLater(done func(error), err error) { dom.SetTimeout(900, func() { done(err) }) }

func formDialogPage() ui.Component {
	open := reactive.NewSignal(false)
	form := ui.NewForm()
	name := ui.NewField(form, "name", "", ui.Required[string]("Enter a name"))
	email := ui.NewField(form, "email", "", ui.Email("This is not an e-mail address"))
	return component("FormDialog",
		"A form in a dialog: the fields, the button that sends it and the one that gives up.",
		section("Basic usage",
			example(
				ui.Box(
					ui.Button("New customer").Variant(ui.Primary).Attr("data-testid", "form-dialog").OnClick(func() { open.Set(true) }),
					ui.FormDialog(open, "New customer", form, func(done func(error)) {
						if email.Get() == "ana@example.com" {
							answerLater(done, errors.New("This customer already exists"))
							return
						}
						toasts.Info("Sending…")
						answerLater(done, nil)
					},
						ui.Input(name).Label("Name").Required(),
						ui.Input(email).Label("E-mail").Type("email").Help("ana@example.com is refused, to show the message."),
					),
				),
				imported(`
open := reactive.NewSignal(false)
form := ui.NewForm()
name := ui.NewField(form, "name", "", ui.Required[string]("Enter a name"))
email := ui.NewField(form, "email", "", ui.Email("This is not an e-mail address"))

ui.Button("New customer").Variant(ui.Primary).OnClick(func() { open.Set(true) })
ui.FormDialog(open, "New customer", form, func(done func(error)) {
    api.Do("POST", "/customers", payload(), done)
},
    ui.Input(name).Label("Name").Required(),
    ui.Input(email).Label("E-mail").Type("email"),
)`, "reactive", "ui")),
			prose("The function runs when the form is valid and calls `done` with the outcome, as in `Form.Submit`. Until then the button is busy and nothing closes the dialog. Without an error it closes; with one it stays, with the messages of the server on their fields and the rest above them."),
		),
		section("Editing a record",
			example(formDialogEdit(), `
edit := func(c Customer) {
    name.Init(c.Name)
    title.Set("Edit " + c.Name)
    open.Set(true)
}

ui.FormDialog(open, "", form, save, ui.Input(name).Label("Name").Required()).
    TitleOf(title).
    Icon(icons.Pencil())`),
			prose("When it closes, the form goes back to its initial values, so that it opens clean the next time. To edit, give the fields the values of the record with `Init` before opening. One dialog serves every record: `TitleOf` follows a value."),
		),
		section("Width and texts",
			example(formDialogLabels(), `
ui.FormDialog(open, "Close the account", form, send, ui.TextArea(reason).Label("Reason").Required()).
    Labels("Close the account", "Keep it").
    Danger().
    Width(ui.Px(560))`),
			prose("Without `Labels` the texts are those of the locale. `Danger` is for a form that destroys something."),
		),
		formDialogCondition(),
		section("Properties and methods", api("FormDialog FormDialogEl")),
		section("Keyboard and accessibility",
			list(
				"The focus starts on the first field, or on the one with `Autofocus`.",
				"Enter in a field sends the form, as the button does.",
				"A refused submission moves the focus to the first field with a message.",
				"Escape and the backdrop give up, except while the form is being sent.",
			),
		),
		section("Related components", related("dialog", "form", "confirm-dialog", "drawer")),
	)
}

func formDialogEdit() ui.Component {
	open, title := reactive.NewSignal(false), reactive.NewSignal("")
	form := ui.NewForm()
	name := ui.NewField(form, "name", "", ui.Required[string]("Enter a name"))
	edit := func(who string) func() {
		return func() {
			name.Init(who)
			title.Set("Edit " + who)
			open.Set(true)
		}
	}
	return ui.HBox(
		ui.Button("Ana Lima").Icon(icons.Pencil()).OnClick(edit("Ana Lima")),
		ui.Button("Bruno Reis").Icon(icons.Pencil()).OnClick(edit("Bruno Reis")),
		ui.FormDialog(open, "", form, func(done func(error)) { answerLater(done, nil) },
			ui.Input(name).Label("Name").Required(),
		).TitleOf(title).Icon(icons.Pencil()),
	).Gap(8).Wrap()
}

func formDialogLabels() ui.Component {
	open := reactive.NewSignal(false)
	form := ui.NewForm()
	reason := ui.NewField(form, "reason", "", ui.Required[string]("Say why"))
	return overlayOpener("Close the account", open,
		ui.FormDialog(open, "Close the account", form, func(done func(error)) { answerLater(done, nil) },
			ui.TextArea(reason).Label("Reason").Required(),
		).Labels("Close the account", "Keep it").Danger().Width(ui.Px(560)))
}

func passwordInputPage() ui.Component {
	form := ui.NewForm()
	password := ui.NewField(form, "password", "")
	chosen := ui.NewField(form, "new", "", ui.MinLen(12, "Use at least 12 characters"))
	return component("PasswordInput",
		"A password, hidden while it is typed, with a button that shows it.",
		section("Basic usage",
			example(
				ui.Box(ui.PasswordInput(password).Label("Password").Attr("autocomplete", "current-password").Attr("data-testid", "password")).MaxWidth(ui.Px(380)),
				`
import "github.com/soproui/sopro/ui"

form := ui.NewForm()
password := ui.NewField(form, "password", "")

ui.PasswordInput(password).Label("Password").Attr("autocomplete", "current-password")`),
			prose("The attribute `autocomplete` tells the browser which password to offer: `current-password` to sign in, `new-password` where one is chosen."),
		),
		section("Choosing a password",
			example(
				ui.Box(ui.PasswordInput(chosen).Label("New password").Help("At least 12 characters.").Required().Attr("autocomplete", "new-password")).MaxWidth(ui.Px(380)),
				`
chosen := ui.NewField(form, "new", "", ui.MinLen(12, "Use at least 12 characters"))

ui.PasswordInput(chosen).Label("New password").Help("At least 12 characters.").Required().
    Attr("autocomplete", "new-password")`),
			prose("Because the password can be seen, there is no need to ask for it twice."),
		),
		section("Properties and methods", api("PasswordInput"),
			prose("The result is the control of `Input`: every property of that page applies to it.")),
		section("Keyboard and accessibility",
			list(
				"The button is reached with Tab after the control and says whether it is pressed.",
				"Pressing it with the pointer leaves the focus and the caret where they were.",
			),
		),
		section("Related components", related("input", "form")),
	)
}

// controlOnlySection is on the page of each kind of Control: they share one
// type, and some of its methods act on one kind only.
func controlOnlySection() ui.Component {
	form := ui.NewForm()
	city := ui.NewField(form, "city", "")
	start := ui.NewField(form, "start", "now")
	public := ui.NewField(form, "public", true)
	folder, wanted := ui.NewField(form, "folder", ""), reactive.NewSignal("")
	south := reactive.NewSignal(false)
	cities := reactive.NewSignalFunc([]ui.Option{{Value: "rec", Label: "Recife"}, {Value: "sal", Label: "Salvador"}}, nil)
	label := reactive.NewSignal("City in the north")
	return section("Options and texts that change",
		example(
			narrow(
				ui.Select(city).LabelOf(label).Empty("Any city").OptionsOf(cities),
				ui.Button("Change the region").OnClick(func() {
					south.Set(!south.Get())
					if south.Get() {
						label.Set("City in the south")
						cities.Set([]ui.Option{{Value: "cur", Label: "Curitiba"}, {Value: "poa", Label: "Porto Alegre"}})
					} else {
						label.Set("City in the north")
						cities.Set([]ui.Option{{Value: "rec", Label: "Recife"}, {Value: "sal", Label: "Salvador"}})
					}
				}),
				ui.RadioGroup(start, ui.Option{Value: "now", Label: "Now"}, ui.Option{Value: "at", Label: "Tonight"}).
					Label("Restart").Extra("at", ui.Badge("22:00")),
				ui.Switch(public).Label("Anyone can read").Variant(ui.Warning),
				ui.Input(folder).Label("Find a folder").HideLabel().Placeholder("Find a folder").Clearable().
					OnEnter(func() { wanted.Set(folder.Get()) }),
				ui.TextFunc(wanted, func(s string) string { return "Searched: " + s }).Muted(),
			), `
ui.Select(city).LabelOf(label).Empty("Any city").OptionsOf(cities) // cities is a reactive.Value[[]ui.Option]

ui.RadioGroup(start, options...).Label("Restart").Extra("at", ui.Badge("22:00"))

ui.Switch(public).Label("Anyone can read").Variant(ui.Warning)

ui.Input(folder).Label("Find a folder").HideLabel().
    Placeholder("Find a folder").
    OnEnter(search)

ui.Input(user).Label("User").PlaceholderOf(hint).Autofocus()`),
		prose("`OptionsOf` here is for `Select` and `RadioGroup`: the options follow a value and may arrive after the record, because the field keeps what it holds. `Empty` gives a `Select` a first option for no choice, and `Extra` puts something beside one option of a `RadioGroup`. `Variant` colors a `Switch` that is on, and `OnEnter` is for an `Input` outside a form."),
		prose("Every control has `LabelOf` and `PlaceholderOf`, whose texts change without losing the focus, `HideLabel`, which keeps the label for a screen reader only, and `Autofocus`, for one control of the page or of the dialog. In a row, `Width` and `Grow` say how much of it a field takes."),
	)
}

func checkboxGroupChanging() ui.Component {
	field := ui.NewListField(ui.NewForm(), "shares", []string{"docs"})
	all := reactive.NewSignalFunc([]ui.Option{{Value: "docs", Label: "Documents"}, {Value: "photos", Label: "Photos"}}, nil)
	return section("Options that change",
		example(narrow(
			ui.CheckboxGroup(field).Label("Folders").OptionsOf(all),
			ui.Button("Add a folder").OnClick(func() {
				if len(all.Get()) < 3 {
					all.Set(append(all.Get()[:2:2], ui.Option{Value: "music", Label: "Music"}))
				}
			}),
		), `
ui.CheckboxGroup(shares).Label("Folders").OptionsOf(folders) // a reactive.Value[[]ui.Option]`),
	)
}

func numberEmpty() ui.Component {
	limit := ui.NewField(ui.NewForm(), "limit", 0)
	return section("An empty control with a meaning",
		example(narrow(
			ui.NumberInput(limit).Label("Limit in MB").Placeholder("No limit").Min(10).EmptyAt(0),
			ui.TextFunc(limit, func(n int) string { return "Field value: " + strconv.Itoa(n) }).Muted(),
		), `
ui.NumberInput(limit).Label("Limit in MB").Placeholder("No limit").Min(10).EmptyAt(0)`),
		prose("`EmptyAt` says which value is shown as an empty control, and is what the field holds when the user clears it. `Min` and `Max` leave it alone."),
	)
}

func comboboxFree() ui.Component {
	dns := ui.NewField(ui.NewForm(), "dns", "")
	return section("A value that is not in the list",
		example(narrow(
			ui.Combobox(dns, ui.Option{Value: "8.8.8.8", Label: "Google"}, ui.Option{Value: "1.1.1.1", Label: "Cloudflare"}).
				Label("Forward to").Free().Help("Pick one or type an address."),
			ui.TextValue[string](dns).Muted(),
		), `
ui.Combobox(dns,
    ui.Option{Value: "8.8.8.8", Label: "Google"},
    ui.Option{Value: "1.1.1.1", Label: "Cloudflare"},
).Label("Forward to").Free()`),
		prose("With `Free` the options are suggestions. The field holds what was typed, or the value of the option whose label was typed."),
	)
}

func multiSelectFree() ui.Component {
	folders := ui.NewListField(ui.NewForm(), "folders", []string{"/var/lib"})
	return section("Several texts",
		example(narrow(
			ui.MultiSelect(folders).Label("Folders to leave out").Free().Help("Type a path and press Enter."),
		), `
folders := ui.NewListField(form, "folders", []string{"/var/lib"})

ui.MultiSelect(folders).Label("Folders to leave out").Free()`),
		prose("Without options it is a field for a list of texts: Enter adds what was typed, and so does leaving the control. The same text is not added twice."),
	)
}

func buttonBusy() ui.Component {
	saving, on := reactive.NewSignal(false), reactive.NewSignal(false)
	return section("While it works, and a text that changes",
		example(
			core.Func(func(ctx *core.Context) ui.Component {
				label := reactive.NewComputed(ctx.Scope(), func() string {
					if on.Get() {
						return "Stop the service"
					}
					return "Start the service"
				}, on)
				return ui.HBox(
					ui.Button("Save").Variant(ui.Primary).Busy(saving).OnClick(func() {
						saving.Set(true)
						dom.SetTimeout(1500, func() { saving.Set(false) })
					}),
					ui.IconButton(icons.Download()).Label("Export").Busy(saving),
					ui.Button("").LabelOf(label).OnClick(func() { on.Set(!on.Get()) }),
				).Gap(8).Wrap()
			}), `
ui.Button("Save").Variant(ui.Primary).Busy(saving).OnClick(save) // saving is a reactive.Value[bool]
ui.IconButton(icons.Download()).Label("Export").Busy(saving)

ui.Button("").LabelOf(label).OnClick(toggle)
ui.IconButton(icons.Bell()).LabelOf(unread) // its name and its tooltip`),
		prose("`Busy` shows a spinner before the label, or in the place of the icon, and disables the button so that it is not asked for twice. It adds to `Disabled`: either one disables it."),
	)
}

func confirmWait() ui.Component {
	open, refused := reactive.NewSignal(false), false
	return section("Waiting for the server",
		example(overlayOpener("Delete the backup", open,
			ui.ConfirmDialog(open, "Delete the backup?", nil, ui.Text("The first try is refused, to show the message.")).
				Labels("Delete", "Keep").Danger().
				Wait(func(done func(error)) {
					refused = !refused
					if refused {
						answerLater(done, errors.New("The backup is being used"))
						return
					}
					answerLater(done, nil)
				})), `
ui.ConfirmDialog(open, "Delete the backup?", nil, body).
    Labels("Delete", "Keep").Danger().
    Wait(func(done func(error)) { api.Do("DELETE", path, nil, done) })`),
		prose("With `Wait` the dialog stays open and busy until `done` is called. Without an error it closes; with one it shows the message, and the user tries again or gives up."),
	)
}

func confirmTyped() ui.Component {
	open, name := reactive.NewSignal(false), reactive.NewSignal("example.com")
	return section("Typing the name",
		example(
			core.Func(func(ctx *core.Context) ui.Component {
				title := reactive.NewComputed(ctx.Scope(), func() string { return "Delete " + name.Get() + "?" }, name)
				ask := func(domain string) func() {
					return func() { name.Set(domain); open.Set(true) }
				}
				return ui.HBox(
					ui.Button("example.com").Icon(icons.Trash()).OnClick(ask("example.com")),
					ui.Button("example.org").Icon(icons.Trash()).OnClick(ask("example.org")),
					ui.ConfirmDialog(open, "", func() { toasts.Info("Deleted (not really)") },
						ui.Text("Its mailboxes and their messages go with it."),
					).TitleOf(title).TypedOf(name).Labels("Delete", "Keep").Danger(),
				).Gap(8).Wrap()
			}), `
ui.ConfirmDialog(open, "Delete example.com?", remove, body).Typed("example.com").Danger()

// One dialog for every record: the title and the name follow values.
ui.ConfirmDialog(open, "", remove, body).TitleOf(title).TypedOf(name).Danger()`),
		prose("`Typed` keeps the button disabled until the name is typed, for what cannot be undone and is easy to mistake for another. It guards against a slip and not against an attack: the server decides who may delete."),
	)
}

func dialogMore() ui.Component {
	open, step := reactive.NewSignal(false), reactive.NewSignal("Restarting the server")
	return section("Width, icon and a dialog that stays",
		example(overlayOpener("Restart the server", open,
			core.Func(func(ctx *core.Context) ui.Component {
				ctx.OnCleanup(open.Subscribe(func() {
					if open.Get() {
						step.Set("Restarting the server")
						dom.SetTimeout(1500, func() { step.Set("Almost there") })
						dom.SetTimeout(3000, func() { open.Set(false) })
					}
				}))
				return ui.Dialog(open, "", ui.HBox(ui.Spinner("Loading"), ui.Text("This page comes back by itself.")).Gap(12).Align(ui.AlignCenter)).
					TitleOf(step).Icon(icons.Clock()).Width(ui.Px(400)).Persistent()
			})), `
ui.Dialog(open, "", ui.Text("This page comes back by itself.")).
    TitleOf(step).          // the title follows a value
    Icon(icons.Clock()).
    Width(ui.Px(400)).
    Persistent()            // only open.Set(false) closes it`),
		prose("A `Persistent` dialog has no close button, and Escape and the backdrop do nothing: use it only for what the user has to wait for. Messages of a `Toaster` are shown over a dialog that is open."),
	)
}

func drawerDocked() ui.Component {
	open, title := reactive.NewSignal(false), reactive.NewSignal("")
	show := func(order string) func() {
		return func() { title.Set(order); open.Set(true) }
	}
	return section("Beside the page",
		example(
			ui.HBox(
				ui.VBox(
					ui.Button("Order 1042").OnClick(show("Order 1042")),
					ui.Button("Order 1043").OnClick(show("Order 1043")),
				).Gap(8).Grow(1),
				ui.Drawer(open, "", ui.Text("The page stays in use while this is open.")).
					TitleOf(title).Icon(icons.File()).Width(ui.Px(280)).Docked(ui.LG),
			).Gap(16).Attr("data-testid", "docked"), `
ui.HBox(
    ui.Box(orders).Grow(1),
    ui.Drawer(open, "", details).TitleOf(title).Icon(icons.File()).Width(ui.Px(280)).Docked(ui.LG),
).Gap(16)`),
		prose("From the breakpoint on, `Docked` makes the drawer a column where it is mounted: the page is not covered, the focus stays where it is and the user goes on choosing. Below it, it is the drawer over the page. Escape closes it only there."),
	)
}

func treeChanging() ui.Component {
	nodes := reactive.NewSignalFunc([]ui.TreeNode{
		{ID: "docs", Label: "Documents", Children: []ui.TreeNode{{ID: "contracts", Label: "Contracts"}}},
		{ID: "photos", Label: "Photos"},
	}, nil)
	added := false
	return section("Items that change",
		example(ui.VBox(
			ui.TreeOf(nodes).Label("Folders"),
			ui.Button("Bring a new folder").OnClick(func() {
				if !added {
					added = true
					nodes.Set(append(nodes.Get()[:2:2], ui.TreeNode{ID: "music", Label: "Music"}))
				}
			}),
		).Gap(12).Align(ui.AlignStart), `
nodes := reactive.NewSignalFunc[[]ui.TreeNode](nil, nil)

ui.TreeOf(nodes).Label("Folders")`),
		prose("`TreeOf` follows a list. When it changes, what was open stays open, and the selection and the focus stay on their items."),
	)
}

func headingFollows() ui.Component {
	n := reactive.NewSignal(3)
	return section("A title that changes",
		example(
			core.Func(func(ctx *core.Context) ui.Component {
				title := reactive.NewComputed(ctx.Scope(), func() string { return strconv.Itoa(n.Get()) + " open orders" }, n)
				return ui.VBox(ui.HeadingOf(title).Level(3),
					ui.Button("One more").OnClick(func() { n.Set(n.Get() + 1) })).Gap(8).Align(ui.AlignStart)
			}), `
ui.HeadingOf(title).Level(3) // title is a reactive.Value[string]`),
	)
}
