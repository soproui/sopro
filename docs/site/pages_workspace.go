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

	// A second workspace: a limit, unsaved work and tabs that come back.
	titles := map[string]string{"customers": "Customers", "orders": "Orders", "reports": "Reports", "calendar": "Calendar"}
	var kept *admin.Workspace
	screenOf := func(id string) (ui.Tab, bool) {
		title, ok := titles[id]
		return ui.Tab{ID: id, Label: title, Closable: true, Content: func() ui.Component {
			form := ui.NewForm()
			note := ui.NewField(form, "note", "")
			kept.Unsaved(id, form.Dirty())
			return ui.Box(form.View(func(done func(error)) { done(nil) },
				ui.Input(note).Label("A note about "+title),
				ui.SubmitButton(form, "Save"),
			)).Padding(16)
		}}, ok
	}
	kept = admin.NewWorkspace().Limit(4).
		OnFull(func() { toasts.Info("Four screens are open. Close one to open another.") }).
		Screens(screenOf)
	kept.Pin("home", "Home", func() ui.Component {
		return ui.Box(ui.Text("Open screens, type in one and try to close it. Reload the page: the tabs come back.").Muted()).Padding(16)
	})
	kept.Remember("sopro-docs-workspace")
	openKept := func(id string) ui.Component {
		return ui.Button(titles[id]).Variant(ui.Ghost).OnClick(func() {
			tab, _ := screenOf(id)
			kept.OpenTab(tab)
		})
	}

	return component("Workspace",
		"Each screen the user opens gets a tab and keeps its state, as in a desktop application.",
		section("Basic usage",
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
import (
    "github.com/soproui/sopro/ui"
    "github.com/soproui/sopro/ui/admin"
)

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
		),
		section("Unsaved work, a limit and tabs that come back",
			example(
				ui.HBox(
					ui.VBox(openKept("customers"), openKept("orders"), openKept("reports"), openKept("calendar")).
						Gap(4).Attr("data-testid", "workspace-keep-menu"),
					ui.Box(
						admin.WorkspaceTabs(kept).Label("Screens that are kept"),
					).Grow(1).MinHeight(ui.Px(260)),
				).Gap(16).Wrap().Attr("data-testid", "workspace-keep"),
				`
ws := admin.NewWorkspace().
    Limit(4).
    OnFull(func() { toasts.Info("Close a screen to open another.") }).
    Screens(screenOf) // func(id string) (ui.Tab, bool): the tab of a screen, from its ID
ws.Pin("home", "Home", homeScreen)
ws.Remember("my-app-workspace") // the open tabs survive a reload

// Where a screen is built: its tab is marked while the form has changes.
form := ui.NewForm()
ws.Unsaved("customer-42", form.Dirty())`),
			prose("`Unsaved` ties the mark of a tab to a value, such as the `Dirty` of the form of its screen. While it is true the tab shows a dot, closing it asks first, and the browser asks before the page is left. Type a note and close the tab; then save and close it."),
			list(
				"`Limit` is how many screens can be open, pinned ones included. One more does not open, and `OnFull` is where the application says so.",
				"`Remember(key)` keeps which screens are open, and which is shown, in the storage of the browser, and opens them again when the application starts. It needs `Screens`, which builds the tab of a screen from its ID alone. Only which screens were open is kept: what was typed in them is not.",
				"`Restore(ids, current)` opens screens by ID, for an application that keeps them somewhere else, such as its server.",
				"`Close` asks when the screen has unsaved work, whoever calls it. `Discard` closes without asking: use it after saving.",
				"The question and the mark are in English until `Texts` sets others, such as `ptbr.Workspace` for Portuguese.",
			),
		),
		section("Properties and methods",
			api("NewWorkspace Workspace WorkspaceTabs WorkspaceTabsEl",
				prop{"NewWorkspace()", "A workspace with no screen open."},
				prop{"Limit(screens) / OnFull(fn)", "How many screens can be open, and what is called when one more is asked for."},
				prop{"Unsaved(id, value)", "Marks the tab while the value is true; closing it asks first."},
				prop{"HasUnsaved()", "Whether any open screen is marked."},
				prop{"Discard(id)", "Closes a tab without asking."},
				prop{"Screens(of)", "How to build the tab of a screen from its ID, for `Restore` and `Remember`."},
				prop{"Restore(ids, current)", "Opens the screens with these IDs and shows one of them."},
				prop{"Remember(key)", "Keeps the open screens in the storage of the browser and opens them again."},
				prop{"Texts(texts)", "The texts about unsaved work, in another language."},
				prop{"Open(id, title, content)", "Shows the screen, in a new tab or in the one it has."},
				prop{"Pin(id, title, content)", "The same for a screen the user cannot close."},
				prop{"OpenTab(tab)", "The same with every property of a `ui.Tab`."},
				prop{"Select(id) / IsOpen(id)", "Shows a screen that is open, and tells whether one is."},
				prop{"Close(id) / CloseOthers(id) / CloseAll()", "Close tabs; pinned ones stay."},
				prop{"Current() / Tabs()", "The ID of the screen shown and the list of open ones, as values to follow."},
				prop{"WorkspaceTabs(ws)", "The tabs of the workspace and the screen of the one shown."},
				prop{"Label(text)", "The name of the row of tabs for assistive technology."},
				prop{"Empty(component)", "What is shown while no screen is open."},
			),
		),
		section("Events",
			events("Workspace"),
		),
		section("Related components",
			related("sidebar", "nav-menu", "app-bar"),
		),
	)
}
