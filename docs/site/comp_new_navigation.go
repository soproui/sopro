//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
	"github.com/soproui/sopro/ui/icons"
)

// menuLog is the line under a menu that says what was chosen, and what
// writes to it.
func menuLog() (pick func(string) func(), view ui.Component) {
	last := reactive.NewSignal("Nothing chosen yet")
	pick = func(what string) func() { return func() { last.Set("Chosen: " + what) } }
	return pick, ui.TextValue[string](last).Muted()
}

// menuDemo puts menus side by side over the line that says what was chosen.
func menuDemo(view ui.Component, menus ...ui.Component) ui.Component {
	return ui.VBox(ui.HBox(menus...).Gap(12).Wrap(), view).Gap(12)
}

func menuPage() ui.Component {
	pick, view := menuLog()

	inbox := ui.MenuItem("Inbox").OnClick(pick("Inbox"))
	inbox.Element().Add(ui.Badge("3"))

	return component("Menu", "The items of a menu: actions, keys, separators.",
		section("Basic usage",
			prose("There is no component called Menu on its own: a menu is a list of items given to a `Dropdown`, a `ContextMenu` or a menu of a `MenuBar`. What is on this page works in the three."),
			example(menuDemo(view,
				ui.Dropdown(ui.Text("Record"),
					ui.MenuItemKeys("Duplicate", "Alt+D").OnClick(pick("Duplicate")),
					ui.MenuItemKeys("Print", "Ctrl+P").OnClick(pick("Print")),
					ui.MenuSeparator(),
					ui.MenuItem("Delete").Variant(ui.Danger).OnClick(pick("Delete")),
				),
			), imported(`
ui.Dropdown(ui.Text("Record"),
    ui.MenuItemKeys("Duplicate", "Alt+D").OnClick(duplicate),
    ui.MenuItemKeys("Print", "Ctrl+P").OnClick(print),
    ui.MenuSeparator(),
    ui.MenuItem("Delete").Variant(ui.Danger).OnClick(remove),
)`, "ui")),
		),
		section("The keys of a shortcut",
			example(menuDemo(view,
				ui.Dropdown(ui.Text("Edit"),
					ui.MenuItemKeys("Copy", "Ctrl+C").OnClick(pick("Copy")),
					ui.MenuItemKeys("Paste", "Ctrl+V").OnClick(pick("Paste")),
					ui.MenuItemKeys("Export", ui.ShortcutLabel("mod+shift+e")).OnClick(pick("Export")),
				),
			), `
ui.MenuItemKeys("Copy", "Ctrl+C").OnClick(copyRow)
ui.MenuItemKeys("Paste", "Ctrl+V").OnClick(pasteRow)
ui.MenuItemKeys("Export", ui.ShortcutLabel("mod+shift+e")).OnClick(export)`),
			prose("The keys are only shown and announced. A `Shortcut` is what listens to them; `ShortcutLabel` writes them as the device of the reader does."),
		),
		section("Icons",
			example(menuDemo(view,
				ui.Dropdown(ui.Text("File"),
					ui.MenuItem("New").Icon(icons.Plus()).OnClick(pick("New")),
					ui.MenuItem("Edit").Icon(icons.Pencil()).OnClick(pick("Edit")),
					ui.MenuItem("Download").Icon(icons.Download()).OnClick(pick("Download")),
				),
			), `
ui.MenuItem("New").Icon(icons.Plus())
ui.MenuItem("Edit").Icon(icons.Pencil())
ui.MenuItem("Download").Icon(icons.Download())`),
		),
		section("An action that destroys",
			example(menuDemo(view,
				ui.Dropdown(ui.Text("Customer"),
					ui.MenuItem("Open").OnClick(pick("Open")),
					ui.MenuSeparator(),
					ui.MenuItem("Delete").Icon(icons.Trash()).Variant(ui.Danger).OnClick(pick("Delete")),
				),
			), `
ui.MenuSeparator(),
ui.MenuItem("Delete").Icon(icons.Trash()).Variant(ui.Danger).OnClick(remove)`),
		),
		section("A disabled item",
			example(menuDemo(view,
				ui.Dropdown(ui.Text("Invoice"),
					ui.MenuItem("View").OnClick(pick("View")),
					ui.MenuItem("Cancel invoice").Disabled(reactive.NewSignal(true)).OnClick(pick("Cancel invoice")),
				),
			), `
ui.MenuItem("Cancel invoice").Disabled(alreadyPaid).OnClick(cancel)

ui.MenuItem("").LabelOf(startOrStop).Busy(working).OnClick(toggle)`),
			prose("`Disabled` follows a value. A disabled item does not run. `Busy` disables it with a spinner, and `LabelOf` is for a text that changes."),
		),
		section("Sizes, outline and corners",
			example(menuDemo(view,
				ui.Dropdown(ui.Text("Options"),
					ui.MenuItem("Small").Size(ui.Small).OnClick(pick("Small")),
					ui.MenuItem("Outlined").Variant(ui.Danger).Outlined().OnClick(pick("Outlined")),
					ui.MenuItem("Square corners").BorderRadius(0).OnClick(pick("Square corners")),
				),
			), `
ui.MenuItem("Small").Size(ui.Small)
ui.MenuItem("Outlined").Variant(ui.Danger).Outlined()
ui.MenuItem("Restore").Tone(ui.Danger).Block().AlignStart().IconBelow(ui.MD) // no effect either
ui.MenuItem("Square corners").BorderRadius(0)`),
			prose("An item is a button, so it has the methods of one. A menu draws every item at the same height, so `Size`, `Outlined`, `Tone`, `Block`, `AlignStart` and `IconBelow` change nothing you can see here; `ui.Danger` is the variant a menu styles."),
		),
		section("Classes, attributes and names",
			example(menuDemo(view,
				ui.Dropdown(ui.Text("View"),
					ui.MenuItem("Zoom").Class("doc-wide").Attr("data-command", "zoom").Label("Zoom to the whole page").OnClick(pick("Zoom")),
				),
			), `
ui.MenuItem("Zoom").
    Class("my-item").
    Attr("data-command", "zoom").
    Label("Zoom to the whole page") // the accessible name and the tooltip`),
		),
		section("Anything inside an item",
			example(menuDemo(view, ui.Dropdown(ui.Text("Folders"), inbox)), `
inbox := ui.MenuItem("Inbox").OnClick(openInbox)
inbox.Element().Add(ui.Badge("3"))

ui.Dropdown(ui.Text("Folders"), inbox)`),
			prose("`Element` gives the button itself, to add what an item has no method for."),
		),
		section("A menu inside a menu",
			example(menuDemo(view,
				ui.Dropdown(ui.Text("Send"),
					ui.SubMenu("Send to",
						ui.MenuItem("Email").OnClick(pick("Email")),
						ui.MenuItem("Chat").OnClick(pick("Chat")),
					),
				),
			), `
ui.SubMenu("Send to",
    ui.MenuItem("Email").OnClick(byEmail),
    ui.MenuItem("Chat").OnClick(byChat),
)`),
		),
		menuLabelled(),
		menuPlayground(),
		section("Properties and methods",
			api("MenuItem MenuItemKeys MenuLabel MenuSeparator SubMenu ButtonEl"),
		),
		section("Events", events("ButtonEl")),
		section("Keyboard and accessibility",
			prose("The menu is one stop of Tab; inside it the up and down arrows, Home, End and the first letter of an item move the focus. The keys shown by `MenuItemKeys` are announced with `aria-keyshortcuts`."),
		),
		section("Related components", related("dropdown", "context-menu", "menu-bar", "sub-menu")),
	)
}

type menuPlayState struct{ icons, keys, separator, sub, danger, disabled bool }

func menuPlayground() ui.Component {
	k := newKnobs()
	withIcons := k.flag("Icons", true)
	keys := k.flag("Shortcut keys", false)
	separator := k.flag("Separator", true)
	sub := k.flag("Menu inside", false)
	danger := k.flag("Destructive item", true)
	disabled := k.flag("Disabled item", false)
	pick, view := menuLog()
	return section("Playground",
		playground("menu-play", k,
			func() menuPlayState {
				return menuPlayState{withIcons.Get(), keys.Get(), separator.Get(), sub.Get(), danger.Get(), disabled.Get()}
			},
			func(s menuPlayState) ui.Component {
				edit := ui.MenuItem("Edit")
				if s.keys {
					edit = ui.MenuItemKeys("Edit", "F2")
				}
				edit.OnClick(pick("Edit"))
				if s.icons {
					edit.Icon(icons.Pencil())
				}
				items := []ui.Component{edit}
				if s.sub {
					items = append(items, ui.SubMenu("Move to",
						ui.MenuItem("Archive").OnClick(pick("Move to Archive")),
						ui.MenuItem("Shared").OnClick(pick("Move to Shared")),
					))
				}
				if s.separator {
					items = append(items, ui.MenuSeparator())
				}
				if s.danger {
					remove := ui.MenuItem("Delete").Variant(ui.Danger).OnClick(pick("Delete"))
					if s.icons {
						remove.Icon(icons.Trash())
					}
					items = append(items, remove)
				}
				if s.disabled {
					items = append(items, ui.MenuItem("Restore").Disabled(reactive.NewSignal(true)))
				}
				return ui.VBox(ui.Box(ui.Dropdown(ui.Text("Actions"), items...)), view).Gap(12)
			},
			func(s menuPlayState) string {
				edit := `ui.MenuItem("Edit")`
				if s.keys {
					edit = `ui.MenuItemKeys("Edit", "F2")`
				}
				return lines(
					`ui.Dropdown(ui.Text("Actions"),`,
					"    "+edit+when(s.icons, ".Icon(icons.Pencil())")+".OnClick(edit),",
					when(s.sub, `    ui.SubMenu("Move to", ui.MenuItem("Archive"), ui.MenuItem("Shared")),`),
					when(s.separator, `    ui.MenuSeparator(),`),
					when(s.danger, `    ui.MenuItem("Delete").Variant(ui.Danger)`+when(s.icons, ".Icon(icons.Trash())")+`.OnClick(remove),`),
					when(s.disabled, `    ui.MenuItem("Restore").Disabled(reactive.NewSignal(true)),`),
					")",
				)
			}),
	)
}

func skipLinkPage() ui.Component {
	return component("SkipLink", "A link for the keyboard that jumps to the content.",
		section("Basic usage",
			prose("Click the button, then press Tab: the link appears at the top corner of the window. Enter moves the focus to the content of this page."),
			example(
				ui.VBox(
					ui.Box(ui.Button("Start here, then press Tab")),
					admin.SkipLink("Skip to content"),
				).Gap(8),
				imported(`
admin.SkipLink("Skip to content")`, "ui/admin")),
		),
		section("Where it goes",
			prose("It is invisible until it receives the focus. Put it first in the page, so that it is the first stop of the Tab key, and put what it skips to in `admin.Content`, the main region of the page."),
			code(`
ui.VBox(
    admin.SkipLink("Skip to content"), // first
    ui.HBox(
        admin.Sidebar(menu),
        admin.Content(app.Outlet()), // where the link goes
    ),
)`),
			prose("The address of the page does not change: it belongs to the router."),
		),
		section("The text",
			example(
				ui.VBox(
					ui.Box(ui.Button("Then press Tab")),
					admin.SkipLink("Pular para o conteúdo"),
				).Gap(8),
				`
admin.SkipLink("Pular para o conteúdo")`),
			prose("The label is the only property: give it in the language of the application."),
		),
		section("Properties and methods", api("SkipLink")),
		section("Keyboard and accessibility",
			list(
				"It is a link: Tab reaches it and Enter follows it.",
				"The focus goes to `Content`, which can receive it without being a stop of Tab. Without a `Content` in the page the link does nothing.",
			),
		),
		section("Related components", related("app-bar", "sidebar", "shortcut")),
	)
}
