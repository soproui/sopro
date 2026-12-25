//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
	"github.com/soproui/sopro/ui/icons"
)

func workspacePage() ui.Component {
	ws := admin.NewWorkspace()

	// A screen with something to lose: a note and a counter.
	screen := func(name string) func() ui.Component {
		return func() ui.Component {
			note := ui.NewField(ui.NewForm(), "note", "")
			clicks := reactive.NewSignal(0)
			return ui.VBox(
				ui.Heading(name),
				ui.Input(note).Label("A note about "+name),
				ui.HBox(
					ui.Button("Count").Size(ui.Small).OnClick(func() { clicks.Set(clicks.Get() + 1) }),
					ui.TextFunc[int](clicks, func(n int) string { return strconv.Itoa(n) + " clicks" }).Muted(),
				).Gap(8).Align(ui.AlignCenter),
			).Gap(12).Padding(16)
		}
	}
	open := func(id, title string, icon func() ui.Component) ui.Component {
		return ui.Button(title).Icon(icon()).Variant(ui.Ghost).OnClick(func() {
			ws.OpenTab(ui.Tab{ID: id, Label: title, Icon: icon(), Content: screen(title), Closable: true})
		})
	}
	ws.Pin("home", "Home", func() ui.Component {
		return ui.Box(ui.Text("Open screens from the menu. This one stays.").Muted()).Padding(16)
	})

	return page("Workspace tabs",
		"Each screen the user opens gets a tab and keeps its state, as in a desktop application.",
		section("Screens in tabs",
			example(
				ui.HBox(
					ui.VBox(
						open("customers", "Customers", func() ui.Component { return icons.Users() }),
						open("orders", "Orders", func() ui.Component { return icons.Wallet() }),
						open("reports", "Reports", func() ui.Component { return icons.Chart() }),
						open("calendar", "Calendar", func() ui.Component { return icons.Calendar() }),
					).Gap(4).Attr("data-testid", "workspace-menu"),
					ui.Box(
						admin.WorkspaceTabs(ws).Label("Open screens").Empty(ui.Text("Nothing open.")),
					).Grow(1).MinHeight(ui.Px(260)),
				).Gap(16).Wrap().Attr("data-testid", "workspace-demo"),
				`
ws := admin.NewWorkspace()
ws.Pin("home", "Home", homeScreen) // a tab the user cannot close

// From a button or a menu: opens the screen, or shows it when it is open.
ui.Button("Customers").OnClick(func() {
    ws.Open("customers", "Customers", customersScreen)
})

// Where the screens go.
admin.WorkspaceTabs(ws).Label("Open screens")`),
			prose("`Open` shows a screen in a tab of its own: a new one the first time, and the one it already has after that. A screen is built when its tab is first shown and kept while the user works in another, so a form half filled in is still there on the way back. Open two screens, type a note in one, go to the other and come back."),
			list(
				"A tab closes with its button, with Delete, or from the menu the secondary button opens on it, which also closes the others or all of them. Shift+F10 opens that menu on the tab that has the focus.",
				"With a `NavMenu`, open the screens in its `OnNavigate`, which gets the path of the item chosen, instead of going to a route.",
				"`Pin` opens a screen that cannot be closed. `OpenTab` takes a `ui.Tab`, for an icon or a badge.",
				"`Current()` is the ID of the screen shown and `Tabs()` the open ones: follow them to mark the menu, or to remember what was open.",
				"The ID is what makes a screen one screen: `customer-42` and `customer-43` are two tabs, opened by the same function with different data.",
			),
			props("Workspace",
				prop{"admin.NewWorkspace()", "A workspace with no screen open."},
				prop{"Open(id, title, content)", "Shows the screen, in a new tab or in the one it has."},
				prop{"Pin(id, title, content)", "The same for a screen the user cannot close."},
				prop{"OpenTab(tab)", "The same with every property of a `ui.Tab`."},
				prop{"Select(id) / IsOpen(id)", "Shows a screen that is open, and tells whether one is."},
				prop{"Close(id) / CloseOthers(id) / CloseAll()", "Close tabs; pinned ones stay."},
				prop{"Current() / Tabs()", "The ID of the screen shown and the list of open ones, as values to follow."},
			),
			props("WorkspaceTabs",
				prop{"admin.WorkspaceTabs(ws)", "The tabs of the workspace and the screen of the one shown."},
				prop{"Label(text)", "The name of the row of tabs for assistive technology."},
				prop{"Empty(component)", "What is shown while no screen is open."},
			),
		),
	)
}
