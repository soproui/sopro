//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/internal/num"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

// The pages of what opens over the page: one for each component.

func dialogPage() ui.Component {
	open := reactive.NewSignal(false)
	return component("Dialog",
		"A question or a short task that must be finished before going back to the page.",
		section("Basic usage",
			example(
				ui.Box(
					ui.Button("Open dialog").Variant(ui.Primary).Attr("data-testid", "open-dialog").OnClick(func() { open.Set(true) }),
					ui.Dialog(open, "Share report",
						ui.Text("Anyone with the link will be able to read this report."),
					).Footer(
						ui.Button("Cancel").OnClick(func() { open.Set(false) }),
						ui.Button("Copy link").Variant(ui.Primary).OnClick(func() { open.Set(false) }),
					),
				),
				`
import (
    "github.com/soproui/sopro/reactive"
    "github.com/soproui/sopro/ui"
)

open := reactive.NewSignal(false)

ui.Button("Open dialog").Variant(ui.Primary).OnClick(func() { open.Set(true) })
ui.Dialog(open, "Share report",
    ui.Text("Anyone with the link will be able to read this report."),
).Footer(
    ui.Button("Cancel").OnClick(func() { open.Set(false) }),
    ui.Button("Copy link").Variant(ui.Primary).OnClick(func() { open.Set(false) }),
)`),
			prose("It is a native modal `dialog`: focus moves into it, the page behind is inert, Escape or the backdrop closes it and focus returns to the button. The body is mounted only while it is open."),
		),
		section("Properties and methods",
			api("Dialog DialogEl",
				prop{"Header(children...)", "What the band at the top shows in the place of the title, which still names the dialog for assistive technology."},
				prop{"Footer(children...)", "A band of actions that stays visible while the body scrolls."},
				prop{"CloseLabel(text)", "The accessible name of the close button, for a language other than English."},
			),
		),
		section("Related components",
			prose("Dialog, drawer, menu, popover and tooltip, built on what the browser provides, so focus and the keyboard behave as users expect."),
			related("drawer", "dropdown", "popover", "tooltip"),
		),
	)
}

func drawerPage() ui.Component {
	drawer, record := reactive.NewSignal(false), reactive.NewSignal(false)
	top, bottom := reactive.NewSignal(false), reactive.NewSignal(false)
	return component("Drawer",
		"A panel that slides in from an edge of the viewport, for a form or the details of a record.",
		section("Basic usage",
			example(
				ui.Box(
					ui.Button("Edit customer").Attr("data-testid", "open-drawer").OnClick(func() { drawer.Set(true) }),
					ui.Drawer(drawer, "Edit customer",
						ui.Text("A form or the details of a record go here. The body scrolls; the title and the footer stay."),
					).Footer(
						ui.Button("Cancel").OnClick(func() { drawer.Set(false) }),
						ui.Button("Save").Variant(ui.Primary).OnClick(func() { drawer.Set(false) }),
					),
				),
				`
import (
    "github.com/soproui/sopro/reactive"
    "github.com/soproui/sopro/ui"
)

open := reactive.NewSignal(false)

ui.Button("Edit customer").OnClick(func() { open.Set(true) })
ui.Drawer(open, "Edit customer",
    ui.Text("A form or the details of a record go here. The body scrolls; the title and the footer stay."),
).Footer(
    ui.Button("Cancel").OnClick(func() { open.Set(false) }),
    ui.Button("Save").Variant(ui.Primary).OnClick(func() { open.Set(false) }),
)`),
			prose("A drawer is a `Dialog` attached to the edge of the viewport: the same focus handling, the same ways of closing."),
			code(`
ui.Drawer(open, "Edit customer", form.View(save, fields...)).
    Width(ui.Px(480)).
    Footer(ui.Button("Cancel").OnClick(cancel), ui.SubmitButton(form, "Save"))

ui.Drawer(open, "Filters", filters).Start() // from the start edge`),
		),
		drawerPlayground(),
		section("A header of its own",
			example(
				ui.Box(
					ui.Button("Open properties").Attr("data-testid", "open-record").OnClick(func() { record.Set(true) }),
					ui.Drawer(record, "Ana Lima",
						ui.VBox(
							ui.HBox(
								ui.Button("Reset password").Size(ui.Small),
								ui.Button("Disable").Variant(ui.Danger).Outlined().Size(ui.Small),
							).Gap(8).Wrap(),
							ui.Text("The details of the record go here, in tabs or in a form."),
						).Gap(16),
					).Header(
						ui.Avatar("Ana Lima"),
						ui.VBox(ui.Text("Ana Lima").Bold(), ui.Text("ana.lima").Muted()),
						ui.Badge("Active").Variant(ui.Success).Dot(),
					).Footer(
						ui.Button("Close").OnClick(func() { record.Set(false) }),
					),
				),
				`
ui.Drawer(open, "Ana Lima", details).
    Header(
        ui.Avatar("Ana Lima"),
        ui.VBox(ui.Text("Ana Lima").Bold(), ui.Text("ana.lima").Muted()),
        ui.Badge("Active").Variant(ui.Success).Dot(),
    ).
    Footer(ui.Button("Close").OnClick(func() { open.Set(false) }))`),
			prose("`Header` takes the place of the title in the band at the top, beside the close button. The title is not drawn then, and is still what a screen reader says when the drawer opens. The header and the footer stay in place while the body scrolls."),
		),
		section("A drawer on any edge",
			example(
				ui.HBox(
					ui.Button("From the top").Attr("data-testid", "open-top").OnClick(func() { top.Set(true) }),
					ui.Button("From the bottom").Attr("data-testid", "open-bottom").OnClick(func() { bottom.Set(true) }),
					ui.Drawer(top, "Search everywhere",
						ui.Text("A search or the filters of the whole page: as wide as the viewport, out of the way when closed."),
					).Top().Height(ui.Px(200)),
					ui.Drawer(bottom, "Selected rows",
						ui.Text("The details of what is selected, or a console: it covers the bottom and leaves the top in view."),
					).Bottom().Footer(ui.Button("Done").Variant(ui.Primary).OnClick(func() { bottom.Set(false) })),
				).Gap(8).Wrap(),
				`
ui.Drawer(open, "Search everywhere", search).Top().Height(ui.Px(200))
ui.Drawer(open, "Selected rows", details).Bottom()

ui.Drawer(open, "Filters", filters).Start() // the side edges, as before
ui.Drawer(open, "Edit customer", form).Width(ui.Px(480))`),
			prose("The same `Drawer` comes from any of the four edges. On the top or the bottom it is as wide as the viewport and `Height` says how tall; on the sides it is as tall as the viewport and `Width` says how wide. Everything else is what a `Dialog` does."),
		),
		section("Properties and methods",
			api("Drawer DrawerEl",
				prop{"Start()", "From the start edge: the left, in a left-to-right language."},
				prop{"Top() / Bottom()", "From the top or the bottom edge, as wide as the viewport."},
				prop{"Width(length)", "The width on a side edge (default 420px)."},
				prop{"Height(length)", "The height on the top or the bottom edge (default 320px)."},
				prop{"Header(children...)", "What the band at the top shows in the place of the title, which still names the drawer for assistive technology."},
				prop{"Footer(children...)", "A band of actions that stays visible while the body scrolls."},
				prop{"CloseLabel(text)", "The accessible name of the close button, for a language other than English."},
			),
		),
		section("Related components",
			prose("Panels from the top and the bottom edge, a sheet the user drags away, and windows that float over the page."),
			related("dialog", "bottom-sheet", "window"),
		),
	)
}

// drawerPlayground is the part of the playground of the overlays that is
// about the drawer.
func drawerPlayground() ui.Component {
	open := reactive.NewSignal(false)
	k := newKnobs()
	side := k.pick("Edge", "End", "Start")
	width := k.pick("Width", "420", "320", "640")
	footer := k.flag("Footer", true)
	return section("Playground",
		prose("A drawer comes from either edge. Choose, then open it."),
		playground("drawer-demo", k,
			func() drawerState { return drawerState{side.Get(), width.Get(), footer.Get()} },
			func(s drawerState) ui.Component {
				px, _ := num.Atoi(s.width)
				d := ui.Drawer(open, "Edit customer",
					ui.Text("A form or the details of a record go here. The body scrolls; the title and the footer stay."),
				).Width(ui.Px(px))
				if s.side == "Start" {
					d.Start()
				}
				if s.footer {
					d.Footer(
						ui.Button("Cancel").OnClick(func() { open.Set(false) }),
						ui.Button("Save").Variant(ui.Primary).OnClick(func() { open.Set(false) }),
					)
				}
				return ui.Box(ui.Button("Open the drawer").Variant(ui.Primary).OnClick(func() { open.Set(true) }), d)
			},
			func(s drawerState) string {
				return lines(
					"open := reactive.NewSignal(false)",
					" ",
					`ui.Drawer(open, "Edit customer", body).`,
					when(s.side == "Start", "    Start().               // from the start edge"),
					"    Width(ui.Px("+s.width+"))"+when(s.footer, "."),
					when(s.footer, "    Footer(ui.Button(\"Cancel\").OnClick(cancel), ui.Button(\"Save\").Variant(ui.Primary).OnClick(save))"),
				)
			}),
		list(
			"Comes from the start edge (the left, in a left-to-right language) instead of the end edge.",
			"The width on a wide viewport. On a phone a drawer takes the whole width.",
		),
	)
}

func dropdownPage() ui.Component {
	last := reactive.NewSignal("nothing yet")
	return component("Dropdown",
		"A button that opens a menu of actions.",
		section("Basic usage",
			example(
				ui.HBox(
					ui.Dropdown(ui.Text("Actions"),
						ui.MenuItem("Duplicate").OnClick(func() { last.Set("Duplicate") }),
						ui.MenuItem("Archive").OnClick(func() { last.Set("Archive") }),
						ui.MenuItem("Delete").Variant(ui.Danger).OnClick(func() { last.Set("Delete") }),
					),
					ui.TextFunc(last, func(s string) string { return "Last action: " + s }).Muted(),
				).Gap(12).Align(ui.AlignCenter),
				`
import (
    "github.com/soproui/sopro/reactive"
    "github.com/soproui/sopro/ui"
)

last := reactive.NewSignal("nothing yet")

ui.Dropdown(ui.Text("Actions"),
    ui.MenuItem("Duplicate").OnClick(func() { last.Set("Duplicate") }),
    ui.MenuItem("Archive").OnClick(func() { last.Set("Archive") }),
    ui.MenuItem("Delete").Variant(ui.Danger).OnClick(func() { last.Set("Delete") }),
)
ui.TextFunc(last, func(s string) string { return "Last action: " + s }).Muted()`),
		),
		section("Properties and methods",
			api("Dropdown DropdownEl MenuItem",
				prop{"AlignEnd(), Up()", "Aligns the menu with the end of its button, or opens it upward. Where that does not fit, the menu goes to the other side."},
			),
		),
		section("Keyboard and accessibility",
			prose("Enter or Space opens the menu and focuses the first item; the arrow keys, Home, End or a letter move; Escape closes and returns focus; Tab closes and moves on."),
		),
		section("Related components",
			related("popover", "tooltip", "button"),
		),
	)
}

func popoverPage() ui.Component {
	f := newKnobs()
	place := f.pick("Placement", "Bottom", "Top", "Start", "End")
	return component("Popover",
		"A panel that floats beside the button that opens it, for content richer than a menu.",
		section("Basic usage",
			example(
				ui.Popover(ui.Text("Filters"),
					ui.VBox(
						ui.Text("Show only").Bold(),
						ui.Button("Active customers").Size(ui.Small),
						ui.Button("With open orders").Size(ui.Small),
					).Gap(8),
				),
				`
import "github.com/soproui/sopro/ui"

ui.Popover(ui.Text("Filters"),
    ui.VBox(
        ui.Text("Show only").Bold(),
        ui.Button("Active customers").Size(ui.Small),
        ui.Button("With open orders").Size(ui.Small),
    ).Gap(8),
)`),
			prose("For content richer than a menu. The panel floats above everything, including dialogs, flips to the other side when there is no room and stays inside the viewport. Escape, the button or a click outside closes it; `Open(signal)` lets the application close it too."),
			code(`
ui.Popover(ui.Text("Filters"), filterForm).Placement(ui.PlaceBottom)

ui.Popover(icons.Search(), searchBox).Label("Search") // a trigger without text`),
		),
		section("Playground",
			prose("A menu, a popover and a tooltip sit beside their control, move to the other side when there is no room, follow the page when it scrolls and are not cut by what is around them."),
			playground("float-demo", f,
				func() floatState { return floatState{place.Get()} },
				func(s floatState) ui.Component {
					return ui.HBox(
						ui.Popover(ui.Text("Filters"),
							ui.VBox(ui.Text("Show only").Bold(), ui.Button("Active customers").Size(ui.Small)).Gap(8),
						).Placement(placement(s.side)),
						ui.Tooltip("Removes the customer", ui.IconButton(icons.Trash()).Label("Delete")).Placement(placement(s.side)),
					).Gap(24).Align(ui.AlignCenter).Justify(ui.JustifyCenter).Padding(40)
				},
				func(s floatState) string {
					return lines(
						`ui.Popover(ui.Text("Filters"), filters).Placement(ui.Place`+s.side+")",
						" ",
						`ui.Tooltip("Removes the customer", deleteButton).Placement(ui.Place`+s.side+")",
					)
				}),
		),
		section("Properties and methods",
			api("Popover PopoverEl",
				prop{"Placement(side)", "`ui.PlaceBottom`, `ui.PlaceTop`, `ui.PlaceStart` or `ui.PlaceEnd`: the preferred side."},
				prop{"Open(open)", "Lets the application open and close the popover."},
			),
		),
		section("Related components",
			related("tooltip", "dropdown", "dialog"),
		),
	)
}

func tooltipPage() ui.Component {
	return component("Tooltip",
		"A short text that explains a control, shown while the pointer or the focus is on it.",
		section("Basic usage",
			example(
				ui.HBox(
					ui.Tooltip("Copies the address to the clipboard", ui.Button("Copy link")),
					ui.Tooltip("Shown below", ui.Button("Below")).Placement(ui.PlaceBottom),
				).Gap(12),
				`
import "github.com/soproui/sopro/ui"

ui.Tooltip("Copies the address to the clipboard", ui.Button("Copy link"))
ui.Tooltip("Shown below", ui.Button("Below")).Placement(ui.PlaceBottom)`),
			prose("Shown on hover and on keyboard focus, hidden by Escape. Touch users never see a tooltip: it may explain, but nothing needed to use the page can live only there."),
		),
		section("Properties and methods",
			api("Tooltip TooltipEl",
				prop{"Placement(side)", "`ui.PlaceBottom`, `ui.PlaceTop`, `ui.PlaceStart` or `ui.PlaceEnd`: the preferred side."},
			),
		),
		section("Related components",
			related("popover", "dropdown"),
		),
	)
}

func bottomSheetPage() ui.Component {
	sheet := reactive.NewSignal(false)
	shared := reactive.NewSignal("nothing yet")
	share := func(how string) ui.Component {
		return ui.Button(how).Variant(ui.Ghost).OnClick(func() {
			shared.Set(how)
			sheet.Set(false)
		})
	}
	return component("BottomSheet",
		"A panel that rises from the bottom edge, as tall as its content, which the user can drag away.",
		section("Basic usage",
			example(
				ui.HBox(
					ui.Button("Share").Attr("data-testid", "open-sheet").OnClick(func() { sheet.Set(true) }),
					ui.TextFunc(shared, func(s string) string { return "Shared by: " + s }).Muted().Attr("data-testid", "shared"),
					ui.BottomSheet(sheet, "Share report",
						ui.VBox(share("Copy link"), share("Send by e-mail"), share("Export as PDF")).Gap(4),
					),
				).Gap(12).Align(ui.AlignCenter).Wrap(),
				`
import (
    "github.com/soproui/sopro/reactive"
    "github.com/soproui/sopro/ui"
)

open := reactive.NewSignal(false)
shared := reactive.NewSignal("nothing yet")
share := func(how string) ui.Component {
    return ui.Button(how).Variant(ui.Ghost).OnClick(func() {
        shared.Set(how)
        open.Set(false)
    })
}

ui.Button("Share").OnClick(func() { open.Set(true) })
ui.TextFunc(shared, func(s string) string { return "Shared by: " + s }).Muted()
ui.BottomSheet(open, "Share report",
    ui.VBox(share("Copy link"), share("Send by e-mail"), share("Export as PDF")).Gap(4),
)`),
			prose("A bottom sheet is where a phone shows the actions of what was just touched: within reach of the thumb, as tall as its content. On a wide screen it stays centered at the bottom."),
			list(
				"The handle at the top can be dragged down: past a third of the height the sheet closes, before that it springs back.",
				"Dragging is a shortcut, never the only way: the close button, Escape and the backdrop close it too.",
				"`Height` fixes the height when the content should scroll inside; `Footer` keeps the actions in view.",
			),
		),
		section("Properties and methods",
			api("BottomSheet SheetEl",
				prop{"BottomSheet(open, title, body...)", "A sheet shown while `open` is true."},
				prop{"Height(length)", "The height (default: that of the content, up to most of the viewport)."},
				prop{"Header(children...)", "What the band at the top shows in the place of the title, which still names the sheet for assistive technology."},
				prop{"Footer(children...)", "A band of actions that stays visible while the body scrolls."},
				prop{"CloseLabel(text)", "The name of the close button for assistive technology."},
			),
		),
		section("Related components",
			related("drawer", "dialog", "window"),
		),
	)
}

func windowPage() ui.Component {
	notes, calc := reactive.NewSignal(false), reactive.NewSignal(false)
	note := ui.NewField(ui.NewForm(), "note", "")
	return component("Window",
		"A panel that floats over the page without blocking it, which the user moves and resizes.",
		section("Basic usage",
			example(
				ui.HBox(
					ui.Button("Notes").Attr("data-testid", "open-notes").OnClick(func() { notes.Set(true) }),
					ui.Button("Calculator").Attr("data-testid", "open-calc").OnClick(func() { calc.Set(true) }),
					ui.Window(notes, "Notes",
						ui.TextArea(note).Label("Kept while you work on the page"),
					).Size(360, 260),
					ui.Window(calc, "Calculator",
						ui.Text("1 234,56 + 78,90 = 1 313,46").Class("ref-num"),
					).Size(280, 140).FixedSize(),
				).Gap(8).Wrap(),
				`
import (
    "github.com/soproui/sopro/reactive"
    "github.com/soproui/sopro/ui"
)

notes, calc := reactive.NewSignal(false), reactive.NewSignal(false)
note := ui.NewField(ui.NewForm(), "note", "") // outside the window: it survives closing

ui.Button("Notes").OnClick(func() { notes.Set(true) })
ui.Button("Calculator").OnClick(func() { calc.Set(true) })
ui.Window(notes, "Notes",
    ui.TextArea(note).Label("Kept while you work on the page"),
).Size(360, 260)
ui.Window(calc, "Calculator",
    ui.Text("1 234,56 + 78,90 = 1 313,46"),
).Size(280, 140).FixedSize()`),
			prose("A window floats over the page without blocking it: the user goes on working behind it. It is for what stays at hand, such as notes, a calculator or the details of another record. For a question that must be answered first, use a `Dialog`."),
			code(`
ui.Window(open, "Notes", editor).Size(360, 260)

ui.Window(open, "Calculator", keys).Size(280, 140).FixedSize().At(24, 96)`),
		),
		section("Properties and methods",
			api("Window WindowEl",
				prop{"Window(open, title, body...)", "A window shown while `open` is true."},
				prop{"Size(width, height)", "The size it opens with, in pixels (default 420 by 320)."},
				prop{"At(left, top)", "Where it opens, in pixels from the corner of the viewport (default: centered)."},
				prop{"FixedSize()", "No resizing."},
				prop{"CloseLabel(text) / Class(names...)", "The name of the close button, and CSS classes for the window."},
			),
		),
		section("Keyboard and accessibility",
			list(
				"The title bar moves the window and the corner resizes it; it never leaves the viewport, also when the browser window shrinks.",
				"With focus on the title bar, the arrow keys move it and Shift with an arrow resizes it.",
				"Touching a window, or moving focus into it, brings it in front of the others.",
				"Escape or the close button closes it and focus returns to where it was. It opens again where it was left, at the size it had.",
				"The body is built when the window opens and released when it closes: keep what must survive in a signal or a field outside, as the note here.",
			),
		),
		section("Related components",
			related("dialog", "drawer", "bottom-sheet"),
		),
	)
}
