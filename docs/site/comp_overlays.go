//go:build js && wasm

package main

import (
	"strconv"
	"strings"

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
		section("Without a footer",
			example(dialogPlain(), `
ui.Dialog(open, "About this report",
    ui.Text("Totals are calculated every night."),
)`),
			prose("The close button, Escape and the backdrop are always there, so a dialog that only informs needs no action."),
		),
		section("A form inside",
			example(dialogForm(), `
form := ui.NewForm()
name := ui.NewField(form, "name", "", ui.Required[string]("A name is required"))

ui.Dialog(open, "New category",
    ui.Input(name).Label("Name").Required(),
).Footer(
    ui.Button("Cancel").OnClick(func() { open.Set(false) }),
    ui.Button("Save").Variant(ui.Primary).OnClick(func() {
        if form.Validate() {
            open.Set(false)
        }
    }),
)`),
		),
		section("A long body",
			example(dialogLong(), `
ui.Dialog(open, "Terms of use", paragraphs...).
    Footer(ui.Button("Close").OnClick(func() { open.Set(false) }))`),
			prose("The body scrolls, and the title and the footer stay in view."),
		),
		section("A header of its own",
			example(dialogHeader(), `
ui.Dialog(open, "Ana Lima", ui.Text("The details of the customer.")).
    Header(ui.Avatar("Ana Lima"), ui.Text("Ana Lima").Bold(), ui.Badge("Active").Variant(ui.Success))`),
			prose("`Header` takes the place of the title, which still names the dialog for assistive technology."),
		),
		section("The close button in another language",
			example(dialogCloseLabel(), `
ui.Dialog(open, "Compartilhar", ui.Text("Quem tiver o link pode ler.")).CloseLabel("Fechar")`),
		),
		dialogMore(),
		dialogPlayground(),
		section("Properties and methods",
			api("Dialog DialogEl",
				prop{"Header(children...)", "What the band at the top shows in the place of the title, which still names the dialog for assistive technology."},
				prop{"Footer(children...)", "A band of actions that stays visible while the body scrolls."},
				prop{"CloseLabel(text)", "The accessible name of the close button, for a language other than English."},
			),
		),
		section("Keyboard and accessibility",
			list(
				"Tab goes through what is in the dialog; the page behind is inert.",
				"Escape closes it and the focus returns to where it was.",
				"The title is the accessible name of the dialog.",
			),
		),
		section("Related components",
			prose("Dialog, drawer, menu, popover and tooltip, built on what the browser provides, so focus and the keyboard behave as users expect."),
			related("form-dialog", "drawer", "dropdown", "popover", "tooltip"),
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
		drawerDocked(),
		drawerSticky(),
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
		section("The close button in another language",
			example(drawerCloseLabel(), `
ui.Drawer(open, "Filtros", ui.Text("Os filtros da lista.")).Start().CloseLabel("Fechar")`),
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
		section("Keyboard and accessibility",
			list(
				"It is a modal dialog: the focus stays in it and the page behind is inert.",
				"Escape, the backdrop or the close button close it, and the focus returns to where it was.",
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
	side := k.pick("Edge", "End", "Start", "Top", "Bottom")
	width := k.pick("Width", "420", "320", "640")
	k.only(side, "End", "Start")
	footer := k.flag("Footer", true)
	header := k.flag("Header of its own", false)
	return section("Playground",
		prose("A drawer comes from any edge. Choose, then open it."),
		playground("drawer-demo", k,
			func() overlayDrawerState {
				return overlayDrawerState{drawerState{side.Get(), width.Get(), footer.Get()}, header.Get()}
			},
			func(s overlayDrawerState) ui.Component {
				px, _ := num.Atoi(s.width)
				d := ui.Drawer(open, "Edit customer",
					ui.Text("A form or the details of a record go here. The body scrolls; the title and the footer stay."),
				).Width(ui.Px(px))
				switch s.side {
				case "Start":
					d.Start()
				case "Top":
					d.Top()
				case "Bottom":
					d.Bottom()
				}
				if s.header {
					d.Header(ui.Avatar("Ana Lima"), ui.Text("Ana Lima").Bold())
				}
				if s.footer {
					d.Footer(
						ui.Button("Cancel").OnClick(func() { open.Set(false) }),
						ui.Button("Save").Variant(ui.Primary).OnClick(func() { open.Set(false) }),
					)
				}
				return ui.Box(ui.Button("Open the drawer").Variant(ui.Primary).OnClick(func() { open.Set(true) }), d)
			},
			func(s overlayDrawerState) string {
				var calls []string
				switch s.side {
				case "Start":
					calls = append(calls, "    Start() // from the start edge")
				case "Top":
					calls = append(calls, "    Top()")
				case "Bottom":
					calls = append(calls, "    Bottom()")
				}
				if s.side == "Start" || s.side == "End" {
					calls = append(calls, "    Width(ui.Px("+s.width+"))")
				}
				if s.header {
					calls = append(calls, `    Header(ui.Avatar("Ana Lima"), ui.Text("Ana Lima").Bold())`)
				}
				if s.footer {
					calls = append(calls, `    Footer(ui.Button("Cancel").OnClick(cancel), ui.Button("Save").Variant(ui.Primary).OnClick(save))`)
				}
				out := []string{"open := reactive.NewSignal(false)", " ", `ui.Drawer(open, "Edit customer", body)`}
				for i, c := range calls {
					// The dot goes on the line before, and before its comment.
					at := len(out) - 1
					if i == 0 {
						out[at] += "."
					} else if head, comment, found := strings.Cut(out[at], " //"); found {
						out[at] = head + ". //" + comment
					} else {
						out[at] += "."
					}
					out = append(out, c)
				}
				return lines(out...)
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
		section("Aligned to the end, or upward",
			example(dropdownPlaced(), `
ui.Dropdown(ui.Text("Aligned to the end"), items...).AlignEnd()
ui.Dropdown(ui.Text("Opens upward"), items...).Up()`),
		),
		section("A button without text",
			example(dropdownIcon(), `
ui.Dropdown(icons.MoreVertical(),
    ui.MenuItem("Edit").Icon(icons.Pencil()),
    ui.MenuItem("Delete").Icon(icons.Trash()).Variant(ui.Danger),
).Label("Actions for the row").Class("row-actions")`),
			prose("`Label` names the button for assistive technology. It is required when the trigger is only an icon."),
		),
		dropdownVariants(),
		dropdownPlayground(),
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
		section("A button without text",
			example(popoverIcon(), `
ui.Popover(icons.Search(),
    ui.Input(query).Label("Search"),
).Label("Search").Class("search-panel")`),
			prose("`Label` names the button and the panel; `Class` styles the panel."),
		),
		section("Closed by the application",
			example(popoverOpen(), `
open := reactive.NewSignal(false)

ui.Popover(ui.Text("Rename"),
    ui.VBox(
        ui.Input(name).Label("Name"),
        ui.Button("Save").Variant(ui.Primary).OnClick(func() { open.Set(false) }),
    ).Gap(8),
).Open(open)`),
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
		section("Keyboard and accessibility",
			list(
				"Enter or Space on the button opens the panel and moves the focus into it; Tab stays in it.",
				"Escape, the button or a click outside close it, and the focus returns to the button.",
				"The button says whether the panel is open with `aria-expanded`; the panel is a `dialog`.",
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
		section("On every side",
			example(tooltipSides(), `
ui.Tooltip("Above", ui.Button("Top")).Placement(ui.PlaceTop) // the default
ui.Tooltip("Below", ui.Button("Bottom")).Placement(ui.PlaceBottom)
ui.Tooltip("At the start", ui.Button("Start")).Placement(ui.PlaceStart)
ui.Tooltip("At the end", ui.Button("End")).Placement(ui.PlaceEnd)`),
		),
		section("On icon buttons",
			example(tooltipIcons(), `
ui.Tooltip("Edit the record", ui.IconButton(icons.Pencil()).Label("Edit"))
ui.Tooltip("Removes it for good", ui.IconButton(icons.Trash()).Label("Delete"))`),
			prose("The button still needs its `Label`: the tooltip describes it, it does not name it."),
		),
		tooltipPlayground(),
		section("Properties and methods",
			api("Tooltip TooltipEl",
				prop{"Placement(side)", "`ui.PlaceBottom`, `ui.PlaceTop`, `ui.PlaceStart` or `ui.PlaceEnd`: the preferred side."},
			),
		),
		section("Keyboard and accessibility",
			list(
				"It shows when the first control it wraps receives the focus, and Escape hides it.",
				"The text is the description of that control, through `aria-describedby`.",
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
		section("Header, footer and height",
			example(sheetFull(), `
ui.BottomSheet(open, "Order 1042", items...).
    Header(ui.Text("Order 1042").Bold(), ui.Badge("Paid").Variant(ui.Success)).
    Footer(ui.Button("Done").Variant(ui.Primary).OnClick(func() { open.Set(false) })).
    Height(ui.Px(360))`),
		),
		section("The close button in another language",
			example(sheetCloseLabel(), `
ui.BottomSheet(open, "Compartilhar", ui.Text("Escolha como enviar.")).CloseLabel("Fechar")`),
		),
		sheetPlayground(),
		section("Properties and methods",
			api("BottomSheet SheetEl",
				prop{"BottomSheet(open, title, body...)", "A sheet shown while `open` is true."},
				prop{"Height(length)", "The height (default: that of the content, up to most of the viewport)."},
				prop{"Header(children...)", "What the band at the top shows in the place of the title, which still names the sheet for assistive technology."},
				prop{"Footer(children...)", "A band of actions that stays visible while the body scrolls."},
				prop{"CloseLabel(text)", "The name of the close button for assistive technology."},
			),
		),
		section("Keyboard and accessibility",
			prose("It is a modal dialog: the focus stays in it, and Escape or the close button close it. The handle is for the pointer only."),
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
		section("Where it opens",
			example(windowAt(), `
ui.Window(open, "Stock", ui.Text("42 units on hand.")).Size(280, 140).At(24, 96)`),
			prose("Without `At` a window opens centered."),
		),
		section("A class and the close button",
			example(windowClass(), `
ui.Window(open, "Anotações", ui.Text("Fica aberta enquanto você trabalha.")).
    Class("notes-window").
    CloseLabel("Fechar")`),
		),
		windowPlayground(),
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

// overlayDrawerState is the state of the playground of the drawer.
type overlayDrawerState struct {
	drawerState
	header bool
}

// overlayOpener is a button that opens something, with what it opens
// beside it.
func overlayOpener(label string, open *reactive.Signal[bool], what ui.Component) ui.Component {
	return ui.Box(ui.Button(label).OnClick(func() { open.Set(true) }), what)
}

// ---- Dialog ----

func dialogPlain() ui.Component {
	open := reactive.NewSignal(false)
	return overlayOpener("About this report", open,
		ui.Dialog(open, "About this report", ui.Text("Totals are calculated every night.")))
}

func dialogForm() ui.Component {
	open := reactive.NewSignal(false)
	form := ui.NewForm()
	name := ui.NewField(form, "name", "", ui.Required[string]("A name is required"))
	return overlayOpener("New category", open,
		ui.Dialog(open, "New category",
			ui.Input(name).Label("Name").Required(),
		).Footer(
			ui.Button("Cancel").OnClick(func() { open.Set(false) }),
			ui.Button("Save").Variant(ui.Primary).OnClick(func() {
				if form.Validate() {
					open.Set(false)
				}
			}),
		))
}

// overlayParagraphs is a body long enough to scroll.
func overlayParagraphs() []ui.Component {
	var out []ui.Component
	for i := 1; i <= 30; i++ {
		out = append(out, ui.Box(ui.Text("Clause "+strconv.Itoa(i)+": the reader of this report keeps it to themselves.")).Padding(6))
	}
	return out
}

func dialogLong() ui.Component {
	open := reactive.NewSignal(false)
	return overlayOpener("Read the terms", open,
		ui.Dialog(open, "Terms of use", overlayParagraphs()...).
			Footer(ui.Button("Close").OnClick(func() { open.Set(false) })))
}

func dialogHeader() ui.Component {
	open := reactive.NewSignal(false)
	return overlayOpener("Customer details", open,
		ui.Dialog(open, "Ana Lima", ui.Text("The details of the customer.")).
			Header(ui.Avatar("Ana Lima"), ui.Text("Ana Lima").Bold(), ui.Badge("Active").Variant(ui.Success)))
}

func dialogCloseLabel() ui.Component {
	open := reactive.NewSignal(false)
	return overlayOpener("Compartilhar", open,
		ui.Dialog(open, "Compartilhar", ui.Text("Quem tiver o link pode ler.")).CloseLabel("Fechar"))
}

type dialogPlayState struct{ header, footer, long, danger bool }

func dialogPlayground() ui.Component {
	open := reactive.NewSignal(false)
	k := newKnobs()
	header := k.flag("Header of its own", false)
	footer := k.flag("Footer", true)
	long := k.flag("Long body", false)
	danger := k.flag("Destructive action", false)
	return section("Playground",
		playground("dialog-play", k,
			func() dialogPlayState { return dialogPlayState{header.Get(), footer.Get(), long.Get(), danger.Get()} },
			func(s dialogPlayState) ui.Component {
				body := []ui.Component{ui.Text("The text of the dialog.")}
				if s.long {
					body = overlayParagraphs()
				}
				d := ui.Dialog(open, "Remove the product", body...)
				if s.header {
					d.Header(ui.Badge("Stock").Variant(ui.Warning), ui.Text("Remove the product").Bold())
				}
				if s.footer {
					variant := ui.Primary
					if s.danger {
						variant = ui.Danger
					}
					action := ui.Button("Confirm").Variant(variant)
					d.Footer(ui.Button("Cancel").OnClick(func() { open.Set(false) }), action.OnClick(func() { open.Set(false) }))
				}
				return overlayOpener("Try the dialog", open, d)
			},
			func(s dialogPlayState) string {
				variant := "ui.Primary"
				if s.danger {
					variant = "ui.Danger"
				}
				return lines(
					`d := ui.Dialog(open, "Remove the product", body...)`,
					when(s.header, `d.Header(ui.Badge("Stock").Variant(ui.Warning), ui.Text("Remove the product").Bold())`),
					when(s.footer, `d.Footer(ui.Button("Cancel").OnClick(cancel), ui.Button("Confirm").Variant(`+variant+`).OnClick(confirm))`),
				)
			}),
	)
}

// ---- Drawer ----

func drawerCloseLabel() ui.Component {
	open := reactive.NewSignal(false)
	return overlayOpener("Filtros", open,
		ui.Drawer(open, "Filtros", ui.Text("Os filtros da lista.")).Start().CloseLabel("Fechar"))
}

// ---- Dropdown ----

func dropdownPlaced() ui.Component {
	items := func() []ui.Component {
		return []ui.Component{ui.MenuItem("A rather long action of the menu"), ui.MenuItem("Short")}
	}
	return ui.HBox(
		ui.Dropdown(ui.Text("Aligned to the end"), items()...).AlignEnd(),
		ui.Dropdown(ui.Text("Opens upward"), items()...).Up(),
	).Gap(12).Wrap().Justify(ui.JustifyCenter)
}

func dropdownIcon() ui.Component {
	return ui.Box(ui.Dropdown(icons.MoreVertical(),
		ui.MenuItem("Edit").Icon(icons.Pencil()),
		ui.MenuItem("Delete").Icon(icons.Trash()).Variant(ui.Danger),
	).Label("Actions for the row").Class("doc-wide"))
}

type dropdownPlayState struct{ end, up, icon, danger bool }

func dropdownPlayground() ui.Component {
	k := newKnobs()
	end := k.flag("Align to the end", false)
	up := k.flag("Open upward", false)
	icon := k.flag("Icon trigger", false)
	danger := k.flag("Destructive item", true)
	return section("Playground",
		playground("dropdown-play", k,
			func() dropdownPlayState { return dropdownPlayState{end.Get(), up.Get(), icon.Get(), danger.Get()} },
			func(s dropdownPlayState) ui.Component {
				items := []ui.Component{ui.MenuItem("Duplicate"), ui.MenuItem("Archive")}
				if s.danger {
					items = append(items, ui.MenuSeparator(), ui.MenuItem("Delete").Variant(ui.Danger))
				}
				var trigger ui.Component = ui.Text("Actions")
				if s.icon {
					trigger = icons.MoreVertical()
				}
				d := ui.Dropdown(trigger, items...)
				if s.icon {
					d.Label("Actions")
				}
				if s.end {
					d.AlignEnd()
				}
				if s.up {
					d.Up()
				}
				return ui.HBox(d).Justify(ui.JustifyCenter).Padding(24)
			},
			func(s dropdownPlayState) string {
				trigger := `ui.Text("Actions")`
				if s.icon {
					trigger = "icons.MoreVertical()"
				}
				calls := when(s.icon, `.Label("Actions")`) + when(s.end, ".AlignEnd()") + when(s.up, ".Up()")
				return lines(
					"ui.Dropdown("+trigger+",",
					`    ui.MenuItem("Duplicate"),`,
					`    ui.MenuItem("Archive"),`,
					when(s.danger, "    ui.MenuSeparator(),\n    ui.MenuItem(\"Delete\").Variant(ui.Danger),"),
					")"+calls,
				)
			}),
	)
}

// ---- Popover ----

func popoverIcon() ui.Component {
	query := ui.NewField(ui.NewForm(), "query", "")
	return ui.Box(ui.Popover(icons.Search(),
		ui.Input(query).Label("Search"),
	).Label("Search").Class("doc-wide"))
}

func popoverOpen() ui.Component {
	open := reactive.NewSignal(false)
	name := ui.NewField(ui.NewForm(), "name", "Monthly report")
	return ui.Box(ui.Popover(ui.Text("Rename"),
		ui.VBox(
			ui.Input(name).Label("Name"),
			ui.Button("Save").Variant(ui.Primary).OnClick(func() { open.Set(false) }),
		).Gap(8),
	).Open(open))
}

// ---- Tooltip ----

func tooltipSides() ui.Component {
	return ui.HBox(
		ui.Tooltip("Above", ui.Button("Top")).Placement(ui.PlaceTop),
		ui.Tooltip("Below", ui.Button("Bottom")).Placement(ui.PlaceBottom),
		ui.Tooltip("At the start", ui.Button("Start")).Placement(ui.PlaceStart),
		ui.Tooltip("At the end", ui.Button("End")).Placement(ui.PlaceEnd),
	).Gap(12).Wrap().Justify(ui.JustifyCenter).Padding(24)
}

func tooltipIcons() ui.Component {
	return ui.HBox(
		ui.Tooltip("Edit the record", ui.IconButton(icons.Pencil()).Label("Edit")),
		ui.Tooltip("Removes it for good", ui.IconButton(icons.Trash()).Label("Delete")),
	).Gap(8)
}

type tooltipPlayState struct{ side, text string }

func tooltipPlayground() ui.Component {
	k := newKnobs()
	side := k.pick("Side", "Top", "Bottom", "Start", "End")
	text := k.text("Text", "Sends the invoice by e-mail")
	return section("Playground",
		playground("tooltip-play", k,
			func() tooltipPlayState { return tooltipPlayState{side.Get(), text.Get()} },
			func(s tooltipPlayState) ui.Component {
				return ui.HBox(ui.Tooltip(s.text, ui.Button("Send")).Placement(placement(s.side))).
					Justify(ui.JustifyCenter).Padding(32)
			},
			func(s tooltipPlayState) string {
				return `ui.Tooltip("` + s.text + `", ui.Button("Send")).Placement(ui.Place` + s.side + ")"
			}),
	)
}

// ---- BottomSheet ----

func sheetFull() ui.Component {
	open := reactive.NewSignal(false)
	var items []ui.Component
	for i := 1; i <= 12; i++ {
		items = append(items, ui.Box(ui.Text("Item "+strconv.Itoa(i))).Padding(8))
	}
	return overlayOpener("Order details", open,
		ui.BottomSheet(open, "Order 1042", items...).
			Header(ui.Text("Order 1042").Bold(), ui.Badge("Paid").Variant(ui.Success)).
			Footer(ui.Button("Done").Variant(ui.Primary).OnClick(func() { open.Set(false) })).
			Height(ui.Px(360)))
}

func sheetCloseLabel() ui.Component {
	open := reactive.NewSignal(false)
	return overlayOpener("Compartilhar", open,
		ui.BottomSheet(open, "Compartilhar", ui.Text("Escolha como enviar.")).CloseLabel("Fechar"))
}

type sheetPlayState struct{ header, footer, tall bool }

func sheetPlayground() ui.Component {
	open := reactive.NewSignal(false)
	k := newKnobs()
	header := k.flag("Header of its own", false)
	footer := k.flag("Footer", false)
	tall := k.flag("Fixed height", false)
	return section("Playground",
		playground("sheet-play", k,
			func() sheetPlayState { return sheetPlayState{header.Get(), footer.Get(), tall.Get()} },
			func(s sheetPlayState) ui.Component {
				d := ui.BottomSheet(open, "Actions", ui.Text("The actions of what was touched."))
				if s.header {
					d.Header(ui.Avatar("Ana Lima"), ui.Text("Ana Lima").Bold())
				}
				if s.footer {
					d.Footer(ui.Button("Done").OnClick(func() { open.Set(false) }))
				}
				if s.tall {
					d.Height(ui.Px(420))
				}
				return overlayOpener("Try the sheet", open, d)
			},
			func(s sheetPlayState) string {
				return lines(
					`sheet := ui.BottomSheet(open, "Actions", body)`,
					when(s.header, `sheet.Header(ui.Avatar("Ana Lima"), ui.Text("Ana Lima").Bold())`),
					when(s.footer, `sheet.Footer(ui.Button("Done").OnClick(done))`),
					when(s.tall, `sheet.Height(ui.Px(420))`),
				)
			}),
	)
}

// ---- Window ----

func windowAt() ui.Component {
	open := reactive.NewSignal(false)
	return overlayOpener("Stock", open,
		ui.Window(open, "Stock", ui.Text("42 units on hand.")).Size(280, 140).At(24, 96))
}

func windowClass() ui.Component {
	open := reactive.NewSignal(false)
	return overlayOpener("Anotações", open,
		ui.Window(open, "Anotações", ui.Text("Fica aberta enquanto você trabalha.")).
			Class("doc-wide").
			CloseLabel("Fechar"))
}

type windowPlayState struct {
	size          string
	corner, fixed bool
}

func windowPlayground() ui.Component {
	open := reactive.NewSignal(false)
	k := newKnobs()
	size := k.pick("Size", "420 by 320", "280 by 160", "600 by 400")
	corner := k.flag("Open near the corner", false)
	fixed := k.flag("Fixed size", false)
	return section("Playground",
		prose("A change of a property closes the window: open it again to see it."),
		playground("window-play", k,
			func() windowPlayState { return windowPlayState{size.Get(), corner.Get(), fixed.Get()} },
			func(s windowPlayState) ui.Component {
				// Built again with the window open, it would take the focus
				// from the property being changed.
				open.Set(false)
				w, h := overlaySize(s.size)
				win := ui.Window(open, "Playground window", ui.Text("Move it by the title bar.")).Size(w, h)
				if s.corner {
					win.At(24, 96)
				}
				if s.fixed {
					win.FixedSize()
				}
				return overlayOpener("Try the window", open, win)
			},
			func(s windowPlayState) string {
				w, h := overlaySize(s.size)
				return `ui.Window(open, "Playground window", body).Size(` + strconv.Itoa(w) + ", " + strconv.Itoa(h) + ")" +
					when(s.corner, ".At(24, 96)") + when(s.fixed, ".FixedSize()")
			}),
	)
}

// overlaySize reads "420 by 320".
func overlaySize(text string) (width, height int) {
	a, b, _ := strings.Cut(text, " by ")
	width, _ = num.Atoi(a)
	height, _ = num.Atoi(b)
	return width, height
}
