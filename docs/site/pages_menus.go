//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

func menusPage() ui.Component {
	last := reactive.NewSignal("Nothing chosen yet")
	pick := func(what string) func() { return func() { last.Set("Chosen: " + what) } }
	chosen := func(id string) ui.Component {
		return ui.TextValue[string](last).Muted().Attr("data-testid", id)
	}

	bar := ui.MenuBar(
		ui.Menu("File",
			ui.MenuItemKeys("New", "Ctrl+N").OnClick(pick("New")),
			ui.MenuItemKeys("Open", "Ctrl+O").OnClick(pick("Open")),
			ui.SubMenu("Export",
				ui.MenuItem("PDF").OnClick(pick("Export as PDF")),
				ui.MenuItem("CSV").OnClick(pick("Export as CSV")),
				ui.SubMenu("Image",
					ui.MenuItem("PNG").OnClick(pick("Export as PNG")),
					ui.MenuItem("SVG").OnClick(pick("Export as SVG")),
				),
			),
			ui.MenuSeparator(),
			ui.MenuItem("Close").OnClick(pick("Close")),
		),
		ui.Menu("Edit",
			ui.MenuItemKeys("Undo", "Ctrl+Z").OnClick(pick("Undo")),
			ui.MenuItemKeys("Redo", "Ctrl+Y").OnClick(pick("Redo")),
			ui.MenuSeparator(),
			ui.MenuItem("Select all").OnClick(pick("Select all")),
		),
		ui.Menu("View",
			ui.MenuItem("Zoom in").OnClick(pick("Zoom in")),
			ui.MenuItem("Zoom out").OnClick(pick("Zoom out")),
		),
	).Label("Document")

	file := func(name string) ui.Component {
		return ui.ContextMenu("Actions for "+name,
			ui.Card(ui.HBox(icons.File(), ui.Text(name)).Gap(8).Align(ui.AlignCenter)).Attr("tabindex", "0"),
			ui.MenuItem("Open").Icon(icons.Folder()).OnClick(pick("Open "+name)),
			ui.MenuItemKeys("Rename", "F2").Icon(icons.Pencil()).OnClick(pick("Rename "+name)),
			ui.SubMenu("Move to",
				ui.MenuItem("Archive").OnClick(pick("Move "+name+" to Archive")),
				ui.MenuItem("Shared").OnClick(pick("Move "+name+" to Shared")),
			).Icon(icons.Folder()),
			ui.MenuSeparator(),
			ui.MenuItem("Delete").Icon(icons.Trash()).Variant(ui.Danger).OnClick(pick("Delete "+name)),
		)
	}

	return page("Menus",
		"A bar of menus, a menu at the point of a click and menus inside menus.",
		section("Menu bar",
			example(
				ui.VBox(bar, chosen("menubar-chosen")).Gap(12).Attr("data-testid", "menubar-demo"),
				`
ui.MenuBar(
    ui.Menu("File",
        ui.MenuItemKeys("New", "Ctrl+N").OnClick(newFile),
        ui.SubMenu("Export",
            ui.MenuItem("PDF").OnClick(exportPDF),
            ui.MenuItem("CSV").OnClick(exportCSV),
        ),
        ui.MenuSeparator(),
        ui.MenuItem("Close").OnClick(closeFile),
    ),
    ui.Menu("Edit", ...),
).Label("Document")`),
			prose("The bar is one stop of Tab. The left and right arrows go from a menu to the next and keep it open when one is; the down arrow, Enter or Space open a menu at its first item, and the up arrow at its last. Escape closes the menu and gives the focus back to its title."),
			props("MenuBar",
				prop{"ui.MenuBar(menus...)", "The bar, with one `ui.Menu(label, items...)` for each title."},
				prop{"Label(text)", "The name of the bar for assistive technology."},
				prop{"ui.MenuItem(label)", "An action. `OnClick` handles it, `Icon` puts an icon before it and `Variant(ui.Danger)` marks one that destroys."},
				prop{"ui.MenuItemKeys(label, keys)", "An action that shows the keys of its shortcut. The shortcut itself is handled by the application."},
				prop{"ui.MenuSeparator()", "A line between two groups of items."},
			),
		),
		section("Context menu",
			example(
				ui.VBox(
					ui.HBox(file("report.pdf"), file("budget.xlsx"), file("notes.txt")).Gap(12).Wrap(),
					chosen("context-chosen"),
				).Gap(12).Attr("data-testid", "context-demo"),
				`
ui.ContextMenu("Actions for report.pdf", fileCard, // the name of the menu and what it is for
    ui.MenuItem("Open").OnClick(open),
    ui.MenuItemKeys("Rename", "F2").OnClick(rename),
    ui.SubMenu("Move to", ui.MenuItem("Archive").OnClick(archive)),
    ui.MenuSeparator(),
    ui.MenuItem("Delete").Variant(ui.Danger).OnClick(remove),
)`),
			prose("Click a file with the secondary button, or give it the focus and press Shift+F10 or the menu key. On a touch screen, press it for a while. The menu opens at the point and takes the place of the browser's; when it would leave the window it opens to the other side of the point."),
			list(
				"What the menu is for has to be reachable with the keyboard for Shift+F10 to work: the cards above take the focus with Tab.",
				"The same actions should exist somewhere in sight, such as a button of the row: a context menu is a shortcut that nothing on the screen announces.",
			),
		),
		section("Menus inside menus",
			example(
				ui.VBox(
					ui.Dropdown(ui.Text("Share"),
						ui.MenuItem("Copy link").OnClick(pick("Copy link")),
						ui.SubMenu("Send to",
							ui.MenuItem("Email").OnClick(pick("Send by email")),
							ui.MenuItem("Chat").OnClick(pick("Send by chat")),
						),
						ui.MenuSeparator(),
						ui.MenuItem("Stop sharing").Variant(ui.Danger).OnClick(pick("Stop sharing")),
					),
					chosen("submenu-chosen"),
				).Gap(12).Attr("data-testid", "submenu-demo"),
				`
ui.Dropdown(ui.Text("Share"),
    ui.MenuItem("Copy link").OnClick(copyLink),
    ui.SubMenu("Send to",
        ui.MenuItem("Email").OnClick(byEmail),
        ui.MenuItem("Chat").OnClick(byChat),
    ),
    ui.MenuSeparator(),
    ui.MenuItem("Stop sharing").Variant(ui.Danger).OnClick(stop),
)`),
			prose("`SubMenu`, `MenuSeparator` and `MenuItemKeys` work in a `Dropdown`, a `ContextMenu` and a menu of a `MenuBar`. A menu inside a menu opens with a click, Enter, the arrow that points to it or the pointer over it, and closes with Escape or the opposite arrow."),
		),
	)
}
