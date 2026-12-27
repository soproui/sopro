//go:build js && wasm

package main

import (
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

func folderIcon() ui.Component { return icons.Folder() }

func folders() []ui.TreeNode {
	return []ui.TreeNode{{ID: "domain", Label: "directory.example", Icon: func() ui.Component { return icons.Home() }, Open: true, Children: []ui.TreeNode{
		{ID: "users", Label: "Users", Icon: folderIcon},
		{ID: "groups", Label: "Groups", Icon: folderIcon},
		{ID: "computers", Label: "Computers", Icon: folderIcon},
		{ID: "controllers", Label: "Domain Controllers", Icon: func() ui.Component { return icons.Grid() }},
		{ID: "departments", Label: "Departments", Icon: folderIcon, Lazy: true},
	}}}
}

func kindIcon(kind string) ui.Component {
	switch kind {
	case "group":
		return icons.Users()
	case "computer":
		return icons.Grid()
	}
	return icons.User()
}

func state(a account) ui.Component {
	switch {
	case a.Problem:
		return ui.Chip("Locked").Variant(ui.Danger)
	case !a.Active:
		return ui.Chip("Disabled").Variant(ui.Warning)
	}
	return ui.Chip("Active").Variant(ui.Success)
}

func setActive(a account, on bool) {
	change(a.ID, func(x *account) { x.Active, x.Problem = on, false })
	word := " was disabled"
	if on {
		word = " was enabled"
	}
	toasts.Success(a.Name + word)
}

// directoryPage keeps in its address the folder shown, the folders open and
// the object whose properties are open.
func directoryPage() ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		sc := ctx.Scope()
		folder := app.Query(sc, "folder")
		object := app.Query(sc, "object")
		open := app.QueryList(sc, "open")
		if len(open.Get()) == 0 {
			open.Set([]string{"domain"})
		}

		kind := reactive.NewSignal("all")
		system := reactive.NewSignal(false)
		form := ui.NewForm()
		search := ui.NewField(form, "search", "")
		systemField := ui.NewField(form, "system", false)
		reactive.NewEffect(sc, func() { system.Set(systemField.Get()) }, systemField)

		// inFolder is what the folder and the switch leave; the chips count it.
		inFolder := reactive.NewComputedFunc(sc, func() []account {
			var out []account
			at := folder.Get()
			for _, a := range accounts.Get() {
				if (at == "" || at == "domain" || a.Folder == at ||
					at == "departments" && (a.Folder == "sales" || a.Folder == "finance")) &&
					(!a.System || system.Get()) {
					out = append(out, a)
				}
			}
			return out
		}, nil, accounts, folder, system)
		match := func(a account, k string) bool {
			return k == "all" || a.Kind == k || k == "problem" && a.Problem
		}
		rows := reactive.NewComputedFunc(sc, func() []account {
			var out []account
			needle := strings.ToLower(search.Get())
			for _, a := range inFolder.Get() {
				if match(a, kind.Get()) && strings.Contains(strings.ToLower(a.Name+" "+a.Login), needle) {
					out = append(out, a)
				}
			}
			return out
		}, nil, inFolder, kind, search)

		chip := func(label, k string) ui.Component {
			count := reactive.NewComputed(sc, func() int {
				n := 0
				for _, a := range inFolder.Get() {
					if match(a, k) {
						n++
					}
				}
				return n
			}, inFolder)
			return ui.Chip(label).CountOf(count).Choice(kind, k)
		}

		show := func(a account) { object.Set(itoa(a.ID)) }
		actions := func(a account) []ui.Component {
			toggle := ui.MenuItem("Disable").Icon(icons.Close()).OnClick(func() { setActive(a, false) })
			if !a.Active || a.Problem {
				toggle = ui.MenuItem("Enable").Icon(icons.Check()).OnClick(func() { setActive(a, true) })
			}
			items := []ui.Component{ui.MenuItem("Properties").Icon(icons.Pencil()).OnClick(func() { show(a) })}
			if a.Kind == "user" {
				items = append(items, ui.MenuItem("Reset password").Icon(icons.Clock()).
					OnClick(func() { toasts.Success("A new password was sent to " + a.Name) }))
			}
			return append(items, toggle, ui.MenuSeparator(),
				ui.MenuItem("Delete").Icon(icons.Trash()).Variant(ui.Danger).OnClick(func() {
					remove(a.ID)
					toasts.Info(a.Name + " was deleted")
				}))
		}

		selection := ui.NewSelection[int]()
		grid := ui.DataGrid(rows, func(a account) int { return a.ID },
			ui.GridColumn[account]{ID: "name", Title: "Name", Width: "260px", Locked: true, Cell: func(a account) ui.Component {
				return ui.HBox(
					kindIcon(a.Kind),
					ui.VBox(
						ui.Button(a.Name).Variant(ui.Ghost).Size(ui.Small).Class("console-name").Attr("data-object", itoa(a.ID)).OnClick(func() { show(a) }),
						ui.Text(a.About).Muted(),
					).Align(ui.AlignStart),
				).Gap(10).Align(ui.AlignCenter)
			}},
			ui.GridColumn[account]{ID: "state", Title: "Status", Width: "130px", Cell: state},
			ui.GridColumn[account]{ID: "logon", Title: "Last logon", Width: "130px", Cell: func(a account) ui.Component { return ui.Text(a.LastLogon) }},
			ui.GridColumn[account]{ID: "actions", Title: "Actions", Width: "90px", End: true, Locked: true, Cell: func(a account) ui.Component {
				return ui.Dropdown(icons.MoreVertical(), actions(a)...).Label("Actions for " + a.Name).AlignEnd()
			}},
		).Caption("Objects of the directory").Selection(selection).Cards().
			SelectionLabels("Select every object", func(a account) string { return "Select " + a.Name }).
			Empty(ui.EmptyState("Nothing here", "No object matches the folder and the filters."))
		grid.Toolbar(ui.SelectionBar(selection, func(n int) string { return itoa(n) + " selected" },
			ui.Button("Disable").Size(ui.Small).Outlined().Variant(ui.Danger).OnClick(func() {
				disable(selection.Keys())
				selection.Clear()
			})), ui.Spacer(), grid.ColumnChooser("Columns"))

		// The same items with the secondary button anywhere on a row: the
		// button of its name says which object the row is.
		var table html.Ref
		menu := ui.ContextMenu("Actions on the object", html.Div(grid).Ref(&table)).Items(func(e dom.Event) []ui.Component {
			root, ok := table.Node()
			if !ok {
				return nil
			}
			for _, row := range root.ByRole("row") {
				if !e.TargetWithin(row) {
					continue
				}
				for _, control := range row.Focusables() {
					for _, a := range rows.Get() {
						if control.Attr("data-object") == itoa(a.ID) {
							return actions(a)
						}
					}
				}
			}
			return nil
		})

		tree := ui.Tree(folders()...).Label("Folders").Selected(folder).Opened(open).Load(departments).
			Menu("Actions on the folder", func(id string) []ui.Component {
				return []ui.Component{
					ui.MenuItem("Show").Icon(icons.Folder()).OnClick(func() { folder.Set(id) }),
					ui.MenuItem("New object").Icon(icons.Plus()).OnClick(func() { toasts.Info("A form for a new object in " + id) }),
				}
			})

		return ui.VBox(
			heading("Directory", ui.Button("New").Variant(ui.Primary).Icon(icons.Plus()).
				OnClick(func() { toasts.Info("A form for a new object") })),
			ui.HBox(
				ui.Card(tree).Attr(testID("folders")).Class("console-folders"),
				ui.VBox(
					ui.Input(search).Label("Find in the directory"),
					ui.HBox(chip("All", "all"), chip("Users", "user"), chip("Groups", "group"), chip("Computers", "computer"), chip("With problems", "problem"),
						ui.Spacer(), ui.Switch(systemField).Label("System objects")).Gap(8).Wrap().Align(ui.AlignCenter),
					menu,
				).Gap(12).Grow(1).MinWidth(ui.Px(0)),
			).Gap(16).Align(ui.AlignStart).Wrap(),
			properties(sc, object),
		).Gap(16)
	})
}

// properties is the drawer of the object the address names.
func properties(sc *reactive.Scope, object *reactive.Signal[string]) ui.Component {
	find := func() (account, bool) {
		for _, a := range accounts.Get() {
			if itoa(a.ID) == object.Get() {
				return a, true
			}
		}
		return account{}, false
	}
	open := reactive.NewSignal(false)
	reactive.NewEffect(sc, func() {
		_, ok := find()
		open.Set(ok)
	}, object, accounts)
	reactive.NewEffect(sc, func() {
		if !open.Get() {
			object.Set("")
		}
	}, open)

	current := reactive.NewComputedFunc(sc, func() account { a, _ := find(); return a }, nil, object, accounts)
	part := func(build func(a account) ui.Component) ui.Component {
		return core.Switch[account](current, func(a account) ui.Component { return build(a) })
	}
	tab := reactive.NewSignal("general")
	pair := func(name, value string) ui.Component {
		return ui.VBox(ui.Text(name).Muted(), ui.Text(value)).Gap(2)
	}
	return ui.Drawer(open, "Properties", ui.Tabs(tab,
		ui.Tab{ID: "general", Label: "General", Content: func() ui.Component {
			return part(func(a account) ui.Component {
				return ui.VBox(pair("Name", a.Name), pair("Description", a.About), pair("Folder", a.Folder)).Gap(12)
			})
		}},
		ui.Tab{ID: "account", Label: "Account", Content: func() ui.Component {
			return part(func(a account) ui.Component {
				if a.Kind == "group" {
					return ui.VBox(pair("Group name", a.Login)).Gap(12)
				}
				return ui.VBox(pair("Logon name", a.Login), pair("Last logon", a.LastLogon)).Gap(12)
			})
		}},
		ui.Tab{ID: "groups", Label: "Member of", Content: func() ui.Component {
			return part(func(a account) ui.Component {
				var chips []ui.Component
				for _, name := range memberOf(a.Kind) {
					chips = append(chips, ui.Chip(name).Icon(icons.Users()))
				}
				return ui.HBox(chips...).Gap(8).Wrap()
			})
		}},
	).ScrollButtons()).Width(ui.Px(420)).Header(part(func(a account) ui.Component {
		return ui.HBox(
			ui.Avatar(a.Name),
			ui.VBox(ui.Text(a.Name).Bold(), ui.Text(a.Login).Muted()),
			state(a),
		).Gap(12).Align(ui.AlignCenter).Attr(testID("properties-head"))
	})).Footer(part(func(a account) ui.Component {
		label := "Disable"
		if !a.Active || a.Problem {
			label = "Enable"
		}
		var actions []ui.Component
		if a.Kind == "user" {
			actions = append(actions, ui.Button("Reset password").OnClick(func() { toasts.Success("A new password was sent to " + a.Name) }))
		}
		actions = append(actions, ui.Button(label).Outlined().Variant(ui.Danger).OnClick(func() { setActive(a, label == "Enable") }))
		return ui.HBox(actions...).Gap(8).Wrap()
	}))
}
