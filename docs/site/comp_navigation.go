//go:build js && wasm

package main

import (
	"strconv"
	"strings"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

// The pages of what takes the user from a place to another, or to a
// command: menus, tabs, the steps of a task, the palette and shortcuts.

// ---- Menus ----

func menuBarPage() ui.Component {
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

	return component("MenuBar",
		"A bar of menus, as at the top of a desktop application: a title for each menu, and menus inside menus.",
		section("Basic usage",
			example(
				ui.VBox(bar, chosen("menubar-chosen")).Gap(12).Attr("data-testid", "menubar-demo"),
				`
import "github.com/soproui/sopro/ui"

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
		),
		section("Properties and methods",
			api("MenuBar MenuBarEl Menu MenuItem MenuItemKeys MenuSeparator",
				prop{"MenuBar(menus...)", "The bar, with one `ui.Menu(label, items...)` for each title."},
				prop{"Label(text)", "The name of the bar for assistive technology."},
				prop{"MenuItem(label)", "An action. `OnClick` handles it, `Icon` puts an icon before it and `Variant(ui.Danger)` marks one that destroys."},
				prop{"MenuItemKeys(label, keys)", "An action that shows the keys of its shortcut. The shortcut itself is handled by the application."},
				prop{"MenuSeparator()", "A line between two groups of items."},
			),
		),
		section("Keyboard and accessibility",
			prose("The bar is one stop of Tab. The left and right arrows go from a menu to the next and keep it open when one is; the down arrow, Enter or Space open a menu at its first item, and the up arrow at its last. Escape closes the menu and gives the focus back to its title."),
		),
		section("Related components", related("context-menu", "sub-menu", "shortcut")),
	)
}

func contextMenuPage() ui.Component {
	last := reactive.NewSignal("Nothing chosen yet")
	pick := func(what string) func() { return func() { last.Set("Chosen: " + what) } }
	chosen := func(id string) ui.Component {
		return ui.TextValue[string](last).Muted().Attr("data-testid", id)
	}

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

	return component("ContextMenu",
		"A menu that opens at the point of a click with the secondary button, in place of the browser's.",
		section("Basic usage",
			example(
				ui.VBox(
					ui.HBox(file("report.pdf"), file("budget.xlsx"), file("notes.txt")).Gap(12).Wrap(),
					chosen("context-chosen"),
				).Gap(12).Attr("data-testid", "context-demo"),
				`
import "github.com/soproui/sopro/ui"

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
		section("Items that depend on what was clicked",
			example(trashDemo(),
				`
var trash html.Ref // the element of the trash

ui.ContextMenu("Actions", files).Items(func(e dom.Event) []ui.Component {
    if n, ok := trash.Node(); ok && e.TargetWithin(n) {
        return []ui.Component{ui.MenuItem("Empty").OnClick(empty)}
    }
    return nil // anywhere else: the browser's own menu
})`),
			prose("`Items` is called at each opening with the click, the touch or the key that asks for the menu. What it returns takes the place of the items given to `ContextMenu`; when it returns none, the menu does not open. A `Tree` has `Menu`, which gives the ID of the item."),
		),
		section("Properties and methods", api("ContextMenu ContextMenuEl MenuItem MenuItemKeys MenuSeparator")),
		section("Events", events("ContextMenuEl")),
		section("Related components", related("menu-bar", "sub-menu")),
	)
}

// trashDemo has a menu whose items depend on what was clicked.
func trashDemo() ui.Component {
	last := reactive.NewSignal("Nothing chosen yet")
	var trash, inbox html.Ref
	box := func(ref *html.Ref, name string, icon ui.Component) ui.Component {
		return html.Div(ui.Card(ui.HBox(icon, ui.Text(name)).Gap(8).Align(ui.AlignCenter)).Attr("tabindex", "0")).Ref(ref)
	}
	item := func(what string) []ui.Component {
		return []ui.Component{ui.MenuItem(what).OnClick(func() { last.Set("Chosen: " + what) })}
	}
	menu := ui.ContextMenu("Actions",
		ui.HBox(box(&inbox, "Inbox", icons.Folder()), box(&trash, "Trash", icons.Trash()), ui.Text("No menu of its own here.").Muted()).
			Gap(12).Wrap().Align(ui.AlignCenter),
	).Items(func(e dom.Event) []ui.Component {
		if n, ok := trash.Node(); ok && e.TargetWithin(n) {
			return item("Empty the trash")
		}
		if n, ok := inbox.Node(); ok && e.TargetWithin(n) {
			return item("Mark all as read")
		}
		return nil
	})
	return ui.VBox(menu, ui.TextValue[string](last).Muted().Attr("data-testid", "items-chosen")).Gap(12).Attr("data-testid", "items-demo")
}

func subMenuPage() ui.Component {
	last := reactive.NewSignal("Nothing chosen yet")
	pick := func(what string) func() { return func() { last.Set("Chosen: " + what) } }
	chosen := func(id string) ui.Component {
		return ui.TextValue[string](last).Muted().Attr("data-testid", id)
	}

	return component("SubMenu",
		"A menu inside a menu: an item that opens more items beside it.",
		section("Basic usage",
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
import "github.com/soproui/sopro/ui"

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
		section("Properties and methods", api("SubMenu SubMenuEl")),
		section("Related components", related("menu-bar", "context-menu")),
	)
}

// ---- Tabs ----

// tabsPlay is the playground of Tabs.
func tabsPlay() ui.Component {
	selected := reactive.NewSignal("details")
	k := newKnobs()
	position := k.pick("Position", "Top", "Bottom", "Start", "End")
	look := k.pick("Look", "Line", "Pills", "Enclosed")
	panels := k.pick("Panels", "Only the selected", "Keep the visited", "All from the start")
	fill := k.flag("Fill the width", false)
	extras := k.flag("Icon, badge and a disabled tab", false)
	many := k.flag("Many tabs", false)
	scrolls := k.flag("Scroll buttons", false)
	manual := k.flag("Manual activation", false)
	// A panel with something to lose: the count goes back to zero when the
	// panel is built again.
	tab := func(id, label, text string) ui.Tab {
		return ui.Tab{ID: id, Label: label, Content: func() ui.Component {
			count := reactive.NewSignal(0)
			return ui.VBox(
				ui.Text(text),
				ui.HBox(
					ui.Button("Add one").Size(ui.Small).OnClick(func() { count.Set(count.Get() + 1) }),
					ui.TextFunc[int](count, func(n int) string { return label + ": " + strconv.Itoa(n) }).Muted(),
				).Gap(10).Align(ui.AlignCenter),
			).Gap(10)
		}}
	}
	return section("Playground",
		prose("Focus a tab and use the arrow keys. Press “Add one” in a panel, go to another tab and come back: with the panels kept the count is still there."),
		playground("tabs-demo", k,
			func() tabsState {
				return tabsState{position.Get(), look.Get(), panels.Get(), fill.Get(), extras.Get(), manual.Get(), many.Get(), scrolls.Get()}
			},
			func(s tabsState) ui.Component {
				tabs := []ui.Tab{
					tab("details", "Details", "Ana Lima, on the Pro plan since March."),
					tab("orders", "Orders", "Three orders, one of them open."),
					tab("notes", "Notes", "Prefers to be contacted by e-mail."),
				}
				if s.extras {
					tabs[0].Icon = icons.User()
					tabs[1].Badge = "3"
					tabs = append(tabs, ui.Tab{ID: "audit", Label: "Audit", Disabled: true})
				}
				if s.many {
					for _, name := range []string{"Invoices", "Payments", "Contracts", "Addresses", "Contacts", "Documents", "Tickets", "Preferences", "History"} {
						tabs = append(tabs, tab(strings.ToLower(name), name, name+" of the customer."))
					}
				}
				t := ui.Tabs(selected, tabs...).Label("Customer")
				switch s.position {
				case "Bottom":
					t.Position(ui.TabsBottom)
				case "Start":
					t.Position(ui.TabsStart)
				case "End":
					t.Position(ui.TabsEnd)
				}
				switch s.look {
				case "Pills":
					t.Variant(ui.TabsPills)
				case "Enclosed":
					t.Variant(ui.TabsEnclosed)
				}
				switch s.panels {
				case "Keep the visited":
					t.KeepAlive()
				case "All from the start":
					t.Eager()
				}
				if s.fill {
					t.Fill()
				}
				if s.scrolls {
					t.ScrollButtons()
				}
				if s.manual {
					t.Manual()
				}
				return t
			},
			func(s tabsState) string {
				calls := `.Label("Customer")`
				if s.position != "Top" {
					calls += ".Position(ui.Tabs" + s.position + ")"
				}
				if s.look != "Line" {
					calls += ".Variant(ui.Tabs" + s.look + ")"
				}
				switch s.panels {
				case "Keep the visited":
					calls += ".KeepAlive()"
				case "All from the start":
					calls += ".Eager()"
				}
				calls += when(s.fill, ".Fill()") + when(s.scrolls, ".ScrollButtons()") + when(s.manual, ".Manual()")
				return lines(
					`selected := reactive.NewSignal("details") // put it in the URL to make tabs linkable`,
					" ",
					"ui.Tabs(selected,",
					`    ui.Tab{ID: "details", Label: "Details", Content: details`+when(s.extras, ", Icon: icons.User()")+`},`,
					`    ui.Tab{ID: "orders", Label: "Orders", Content: orders`+when(s.extras, `, Badge: "3"`)+`},`,
					`    ui.Tab{ID: "notes", Label: "Notes", Content: notes},`,
					when(s.extras, `    ui.Tab{ID: "audit", Label: "Audit", Disabled: true},`),
					when(s.many, `    // ... and nine more`),
					`)`+calls,
				)
			}),
	)
}

func tabsComponentPage() ui.Component {
	selected := reactive.NewSignal("details")
	return component("Tabs",
		"A row of tabs and the panel of the selected one, on any side of it, in three looks. Panels can be built when shown, kept once visited or all built at once, and tabs can be opened and closed.",
		section("Basic usage",
			example(
				ui.Tabs(selected,
					ui.Tab{ID: "details", Label: "Details", Content: func() ui.Component {
						return ui.Text("Ana Lima, on the Pro plan since March.")
					}},
					ui.Tab{ID: "orders", Label: "Orders", Content: func() ui.Component {
						return ui.Text("Three orders, one of them open.")
					}},
					ui.Tab{ID: "notes", Label: "Notes", Content: func() ui.Component {
						return ui.Text("Prefers to be contacted by e-mail.").Muted()
					}},
				).Label("Customer"),
				`
import (
    "github.com/soproui/sopro/reactive"
    "github.com/soproui/sopro/ui"
)

selected := reactive.NewSignal("details")

ui.Tabs(selected,
    ui.Tab{ID: "details", Label: "Details", Content: details},
    ui.Tab{ID: "orders", Label: "Orders", Content: orders},
    ui.Tab{ID: "notes", Label: "Notes", Content: notes},
).Label("Customer")`),
			prose("The selected tab lives in a signal of the application, so it can come from the URL, from a preference or from nowhere. `Content` runs when its tab is shown, and what it returns is unmounted when another tab is chosen: a tab that loads data loads it when opened, and cancels the request when left."),
		),
		tabsPlay(),
		section("Tabs that open and close",
			example(tabsWorkspace(), `
tabs := ui.NewTabList(home, order(1), order(2))
selected := reactive.NewSignal("1")

open := func(n int) {
    tabs.Set(append(slices.Clone(tabs.Get()), order(n)))
    selected.Set(strconv.Itoa(n))
}

ui.TabsOf(selected, tabs).Label("Open orders").
    Variant(ui.TabsEnclosed).KeepAlive().ScrollButtons().
    OnClose(func(id string) { ui.CloseTab(tabs, selected, id) })

// order returns ui.Tab{ID: ..., Label: ..., Closable: true, Content: ...}`),
			prose("`TabsOf` follows a list. A tab that stays in the list keeps its place, its focus and, with `KeepAlive`, its panel: what was typed in one order is there after others are opened and closed. `OnClose` only reports the request, so the application can ask about unsaved work before it calls `CloseTab`, which removes the tab and selects its neighbour."),
		),
		section("Properties and methods",
			api("Tabs TabsOf NewTabList CloseTab TabsEl",
				prop{"Position(p)", "`TabsTop`, `TabsBottom`, `TabsStart` or `TabsEnd`. On a side the tabs are a column; on a phone they are a row again."},
				prop{"Variant(v)", "`TabsLine`, `TabsPills` or `TabsEnclosed`. Enclosed is drawn for tabs at the top."},
				prop{"KeepAlive()", "Keeps the panel of a tab once it has been shown. Panels never opened are not built."},
				prop{"Eager()", "Builds every panel at once and keeps them: a form spread over tabs has all its controls from the start."},
				prop{"Fill()", "The tabs share the whole width in equal parts."},
				prop{"ScrollButtons()", "A button at each end of the row while tabs are hidden on that side. Without it the row still scrolls."},
				prop{"Manual()", "The arrows only move focus; Enter, Space or a click selects."},
				prop{"Label(text)", "The accessible name of the row of tabs."},
				prop{"Tab.ID, Tab.Label, Tab.Content", "The value of the selection, the text of the tab and what its panel shows."},
				prop{"Tab.Icon", "A component drawn before the label."},
				prop{"Tab.Badge", "A short text after the label, such as a count."},
				prop{"Tab.Disabled", "The tab stays in the row, out of reach of pointer and keyboard."},
				prop{"Tab.Closable", "Adds the button that closes the tab."},
			),
		),
		section("Events",
			events("TabsEl",
				prop{"OnClose(fn)", "Called with the ID of a closable tab when its button or Delete is pressed."},
			),
		),
		section("Keyboard and accessibility",
			list(
				"The selected tab is the only one in the Tab order; from it, Tab goes to the panel.",
				"The left and right arrows move between tabs and select as they go; Home and End go to the first and the last. Tabs on a side also take the up and down arrows. Disabled tabs are skipped.",
				"Delete closes a closable tab, and focus goes to the tab selected next. The close button is for the pointer and is not in the Tab order.",
				"The scroll buttons are for the pointer too: the arrows reach every tab, and a tab that receives focus is brought into view.",
				"The markup follows the tabs pattern: `tablist`, `tab` with `aria-selected` and `aria-controls`, and a `tabpanel` labelled by its tab.",
			),
		),
		section("Related components", related("stepper", "workspace", "accordion")),
	)
}

// ---- Stepper ----

func stepperPage() ui.Component {
	// A task in three steps; the second has something to check.
	current := reactive.NewSignal(0)
	account, address := ui.NewForm(), ui.NewForm()
	name := ui.NewField(account, "name", "", ui.Required[string]("A name is required"))
	city := ui.NewField(address, "city", "", ui.Required[string]("A city is required"))
	cityMissing := reactive.NewSignal(false)
	done := reactive.NewSignal("")
	next := func() {
		switch current.Get() {
		case 0:
			if !account.Validate() {
				return
			}
		case 1:
			ok := address.Validate()
			cityMissing.Set(!ok)
			if !ok {
				return
			}
		case 2:
			done.Set("Sent: " + name.Get() + ", " + city.Get())
			return
		}
		current.Set(current.Get() + 1)
	}
	back := func() {
		if at := current.Get(); at > 0 {
			current.Set(at - 1)
		}
	}
	first := reactive.NewComputed(nil, func() bool { return current.Get() == 0 }, current)
	nextLabel := reactive.NewComputed(nil, func() string {
		if current.Get() == 2 {
			return "Send"
		}
		return "Next"
	}, current)

	// One button whose text changes, so that it keeps the focus.
	nextButton := ui.Button("").Variant(ui.Primary).OnClick(next)
	nextButton.Element().Add(html.TextOf(nextLabel))

	steps := ui.Stepper(current,
		ui.Step{Title: "Account", Description: "Who you are", Content: func() ui.Component {
			return ui.Input(name).Label("Name").Required()
		}},
		ui.Step{Title: "Address", Description: "Where to deliver", Invalid: cityMissing, Content: func() ui.Component {
			return ui.Input(city).Label("City").Required()
		}},
		ui.Step{Title: "Review", Content: func() ui.Component {
			return ui.VBox(ui.Text("Name: "+name.Get()), ui.Text("City: "+city.Get())).Gap(4)
		}},
	).Label("Sign up")

	// A free one, in a column.
	at := reactive.NewSignal(1)
	free := ui.Stepper(at,
		ui.Step{Title: "Company", Content: func() ui.Component { return ui.Text("The data of the company.") }},
		ui.Step{Title: "Taxes", Description: "Rates and codes", Content: func() ui.Component { return ui.Text("The taxes that apply.") }},
		ui.Step{Title: "Users", Content: func() ui.Component { return ui.Text("Who has access.") }},
	).Free().Vertical().Label("Settings")

	return component("Stepper",
		"The steps of a task, numbered and in order, with the content of the current one.",
		section("Basic usage",
			example(
				ui.VBox(
					steps,
					ui.HBox(
						ui.Button("Back").Disabled(first).OnClick(back),
						nextButton,
						ui.TextValue[string](done).Muted().Attr("data-testid", "stepper-done"),
					).Gap(8).Align(ui.AlignCenter),
				).Gap(16).Attr("data-testid", "stepper-demo"),
				`
import (
    "github.com/soproui/sopro/reactive"
    "github.com/soproui/sopro/ui"
)

current := reactive.NewSignal(0)

ui.VBox(
    ui.Stepper(current,
        ui.Step{Title: "Account", Description: "Who you are", Content: accountForm},
        ui.Step{Title: "Address", Description: "Where to deliver", Content: addressForm, Invalid: addressWrong},
        ui.Step{Title: "Review", Content: summary},
    ).Label("Sign up"),
    ui.HBox(
        ui.Button("Back").OnClick(func() { current.Set(current.Get() - 1) }),
        ui.Button("Next").Variant(ui.Primary).OnClick(func() {
            if form.Validate() { // the application decides when to go on
                current.Set(current.Get() + 1)
            }
        }),
    ),
)`),
			prose("The stepper shows where the user is; the application moves it. `current` is a signal with the position of the step, and the buttons that change it are the application's, which is where a step is checked before the next one. Press Next with the field empty, then fill it in."),
			list(
				"The steps before the current one are marked as completed. The user goes back to a step already visited by clicking it, and cannot click one not reached yet.",
				"`Invalid` marks a step that has something to correct, wherever the user is.",
				"The content of a step is mounted when it becomes the current one and unmounted when it stops being it. What the user types stays in the signals of the application, as the review shows.",
				"In a narrow place only the current step shows its title.",
			),
		),
		section("Any order, in a column",
			example(
				ui.Box(free).Attr("data-testid", "stepper-free"),
				`
ui.Stepper(current, steps...).Free().Vertical().Label("Settings")`),
			prose("`Free` lets the user go to any step, for settings in parts that do not depend on one another. `Vertical` puts the steps in a column beside the content."),
		),
		section("Properties and methods",
			api("Stepper StepperEl",
				prop{"Stepper(current, steps...)", "The steps and the signal with the position of the current one, from zero."},
				prop{"Step.Title, Step.Description", "The title of the step and a line under it."},
				prop{"Step.Content", "A function that renders the step while it is the current one."},
				prop{"Step.Invalid", "A value that marks the step as having something to correct."},
				prop{"Free()", "Lets the user go to any step, in any order."},
				prop{"Vertical()", "Puts the steps in a column beside the content."},
				prop{"Label(text)", "The name of the list of steps for assistive technology."},
			),
		),
		section("Related components", related("tabs", "accordion")),
	)
}

// ---- Command palette and shortcuts ----

func palettePage() ui.Component {
	open := reactive.NewSignal(false)
	last := reactive.NewSignal("Nothing run yet")
	run := func(what string) func() { return func() { last.Set("Ran: " + what) } }

	palette := ui.CommandPalette(open, "Type a command or search",
		ui.Command{Label: "New customer", Group: "Customers", Icon: icons.Plus(), Keys: ui.ShortcutLabel("alt+c"), Run: run("New customer")},
		ui.Command{Label: "Import customers", Group: "Customers", Icon: icons.Users(), Keywords: "csv upload", Run: run("Import customers")},
		ui.Command{Label: "Go to orders", Group: "Navigation", Icon: icons.Wallet(), Keywords: "sales", Run: run("Go to orders")},
		ui.Command{Label: "Go to reports", Group: "Navigation", Icon: icons.Chart(), Run: run("Go to reports")},
		ui.Command{Label: "Open the calendar", Group: "Navigation", Icon: icons.Calendar(), Keywords: "agenda schedule", Run: run("Open the calendar")},
		ui.Command{Label: "Switch to the dark theme", Group: "Preferences", Icon: icons.Moon(), Keywords: "night colors", Run: run("Switch to the dark theme")},
		ui.Command{Label: "Sign out", Icon: icons.User(), Run: run("Sign out")},
	)

	return component("CommandPalette",
		"A dialog where the user types to find a command.",
		section("Basic usage",
			example(
				ui.VBox(
					ui.HBox(
						ui.Button("Open the palette").Icon(icons.Search()).OnClick(func() { open.Set(true) }),
						ui.Text(ui.ShortcutLabel("mod+j")).Muted(),
					).Gap(12).Align(ui.AlignCenter),
					ui.TextValue[string](last).Muted().Attr("data-testid", "palette-ran"),
					palette,
					ui.Shortcut("mod+j", func() { open.Set(true) }),
				).Gap(12).Attr("data-testid", "palette-demo"),
				`
import (
    "github.com/soproui/sopro/reactive"
    "github.com/soproui/sopro/ui"
    "github.com/soproui/sopro/ui/icons"
)

open := reactive.NewSignal(false)

ui.CommandPalette(open, "Type a command or search",
    ui.Command{Label: "New customer", Group: "Customers", Icon: icons.Plus(), Run: newCustomer},
    ui.Command{Label: "Go to orders", Group: "Navigation", Keywords: "sales", Run: goToOrders},
    ui.Command{Label: "Sign out", Run: signOut},
)
ui.Shortcut("mod+j", func() { open.Set(true) }) // Command+J on Apple devices, Ctrl+J on the others
ui.Button("Open the palette").OnClick(func() { open.Set(true) })`),
			prose("Every word typed has to be in the label, the group or the keywords of a command, whatever the case and the accents: `cust imp` finds \"Import customers\" and `sales` finds \"Go to orders\". The up and down arrows move over the results, Enter or a click runs one and Escape closes the dialog."),
			list(
				"A command runs after the palette closes, so it can open a dialog of its own or go to another page.",
				"Give the palette a button as well as a shortcut: a shortcut is not announced by anything on the screen, and a phone has no keyboard.",
				"At most fifty commands are shown at once; the user types to narrow them down.",
			),
		),
		section("Results that come from a search",
			prose("A palette can show what a function finds instead of looking in a fixed list: customers, orders, pages. `Source` hands it that function, which is asked for what to show at each thing typed, and with nothing typed when the palette opens."),
			code(`
ui.CommandPalette(open, "Search customers").Source(func(query string) []ui.Command {
    var found []ui.Command
    for _, c := range customers.Get() {
        if ui.ContainsFold(c.Name, query) {
            found = append(found, ui.Command{
                Label: c.Name, Detail: c.City, Group: "Customers",
                Run:   func() { app.Navigate("/customers/" + c.ID) },
            })
        }
    }
    return found
}, customers)`),
			list(
				"The commands are shown in the order they come, with a title above each run of the same group: the function decides what comes first.",
				"The signals given after the function are what the results depend on. When one of them changes while the palette is open, the function is asked again, for what is typed: this is how results that arrive later, from a server or from a file, get shown.",
				"The search of this tutor is made this way. Press Ctrl+K, Command+K on an Apple device, or the button at the top of the page: it looks in an index of the pages, their sections and their tables, a file asked for the first time the search opens.",
			),
		),
		section("Properties and methods",
			api("CommandPalette PaletteEl",
				prop{"CommandPalette(open, label, commands...)", "The signal that shows it, the name and placeholder of its field, and the commands."},
				prop{"Source(find, deps...)", "The function asked for what to show, and the signals its results depend on."},
				prop{"Command.Label, Command.Group", "The text of the command and the title it is listed under."},
				prop{"Command.Detail", "A second line under the label, smaller: where the thing is, or a few words about it. Shown, not searched."},
				prop{"Command.Keywords", "Other words the command is found by."},
				prop{"Command.Icon, Command.Keys", "An icon before the label and the text of a shortcut after it."},
				prop{"Command.Run", "What the command does, called after the palette closes."},
			),
		),
		section("Related components",
			prose("A dialog where the user types to find a command, and shortcuts heard anywhere in the page."), related("shortcut", "menu-bar")),
	)
}

func shortcutPage() ui.Component {
	heard := reactive.NewSignal("No shortcut heard yet")

	return component("Shortcut",
		"Keys heard anywhere in the page, while the component is mounted.",
		section("Basic usage",
			example(
				ui.VBox(
					ui.TextValue[string](heard).Attr("data-testid", "shortcut-heard"),
					ui.Box(ui.Input(ui.NewField(ui.NewForm(), "note", "")).Label("A field, to try typing the same keys")).MaxWidth(ui.Px(360)),
					ui.Shortcut("alt+c", func() { heard.Set("Heard " + ui.ShortcutLabel("alt+c")) }),
					ui.Shortcut("g", func() { heard.Set("Heard G") }),
					ui.Shortcut("?", func() { heard.Set("Heard ?") }),
					ui.Shortcut("f2", func() { heard.Set("Heard F2") }),
					ui.Shortcut("mod+shift+e", func() { heard.Set("Heard " + ui.ShortcutLabel("mod+shift+e")) }),
				).Gap(12).Attr("data-testid", "shortcut-demo"),
				`
import "github.com/soproui/sopro/ui"

ui.Shortcut("g", goHome)              // a key alone: not heard while typing in a field
ui.Shortcut("?", showHelp)
ui.Shortcut("f2", rename)             // F1 to F12 are heard in a field too
ui.Shortcut("mod+shift+e", export)    // and so is anything with Ctrl or Command

ui.MenuItemKeys("Export", ui.ShortcutLabel("mod+shift+e")) // "⇧⌘E" or "Ctrl+Shift+E"`),
			prose("A `Shortcut` is a component that shows nothing: it listens while it is mounted, so the shortcuts of a page come and go with the page, and those of the whole application are placed beside its layout. Try G, ?, F2 and "+ui.ShortcutLabel("mod+shift+e")+" here, then again with the focus in the field."),
			list(
				"`mod` is Command on Apple devices and Ctrl on the others. `ShortcutLabel` writes the keys as the user reads them on the device.",
				"The browser's own action for the keys is canceled. Some combinations never reach a page, such as the ones that close a tab or open a window: choose others.",
				"On a Mac, Option with a letter writes another character, so a shortcut with `alt` and a letter is not heard there. Prefer `mod`.",
			),
		),
		section("Properties and methods",
			api("Shortcut ShortcutLabel",
				prop{"Shortcut(keys, fn)", "Calls `fn` when the keys are pressed anywhere, while the component is mounted."},
				prop{"ShortcutLabel(keys)", "The keys as text for this device, for a menu, a command or a tooltip."},
			),
		),
		section("Related components", related("palette", "menu-bar")),
	)
}
