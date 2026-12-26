//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func windowsPage() ui.Component {
	top, bottom := reactive.NewSignal(false), reactive.NewSignal(false)
	sheet := reactive.NewSignal(false)
	notes, calc := reactive.NewSignal(false), reactive.NewSignal(false)
	note := ui.NewField(ui.NewForm(), "note", "")
	shared := reactive.NewSignal("nothing yet")
	share := func(how string) ui.Component {
		return ui.Button(how).Variant(ui.Ghost).OnClick(func() {
			shared.Set(how)
			sheet.Set(false)
		})
	}

	return page("Sheets and windows",
		"Panels from the top and the bottom edge, a sheet the user drags away, and windows that float over the page.",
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
			props("Drawer",
				prop{"Start()", "From the start edge: the left, in a left-to-right language."},
				prop{"Top() / Bottom()", "From the top or the bottom edge, as wide as the viewport."},
				prop{"Width(length)", "The width on a side edge (default 420px)."},
				prop{"Height(length)", "The height on the top or the bottom edge (default 320px)."},
			),
		),
		section("Bottom sheet",
			example(
				ui.HBox(
					ui.Button("Share").Attr("data-testid", "open-sheet").OnClick(func() { sheet.Set(true) }),
					ui.TextFunc(shared, func(s string) string { return "Shared by: " + s }).Muted().Attr("data-testid", "shared"),
					ui.BottomSheet(sheet, "Share report",
						ui.VBox(share("Copy link"), share("Send by e-mail"), share("Export as PDF")).Gap(4),
					),
				).Gap(12).Align(ui.AlignCenter).Wrap(),
				`
ui.BottomSheet(open, "Share report",
    ui.Button("Copy link").OnClick(copyLink),
    ui.Button("Send by e-mail").OnClick(send),
)`),
			prose("A bottom sheet is where a phone shows the actions of what was just touched: within reach of the thumb, as tall as its content. On a wide screen it stays centered at the bottom."),
			list(
				"The handle at the top can be dragged down: past a third of the height the sheet closes, before that it springs back.",
				"Dragging is a shortcut, never the only way: the close button, Escape and the backdrop close it too.",
				"`Height` fixes the height when the content should scroll inside; `Footer` keeps the actions in view.",
			),
			props("BottomSheet",
				prop{"ui.BottomSheet(open, title, body...)", "A sheet shown while `open` is true."},
				prop{"Height(length)", "The height (default: that of the content, up to most of the viewport)."},
				prop{"Footer(children...)", "A row of actions that stays visible while the body scrolls."},
				prop{"CloseLabel(text)", "The name of the close button for assistive technology."},
			),
		),
		section("Window",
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
ui.Window(open, "Notes", editor).Size(360, 260)

ui.Window(open, "Calculator", keys).Size(280, 140).FixedSize().At(24, 96)`),
			prose("A window floats over the page without blocking it: the user goes on working behind it. It is for what stays at hand, such as notes, a calculator or the details of another record. For a question that must be answered first, use a `Dialog`."),
			list(
				"The title bar moves the window and the corner resizes it; it never leaves the viewport, also when the browser window shrinks.",
				"With focus on the title bar, the arrow keys move it and Shift with an arrow resizes it.",
				"Touching a window, or moving focus into it, brings it in front of the others.",
				"Escape or the close button closes it and focus returns to where it was. It opens again where it was left, at the size it had.",
				"The body is built when the window opens and released when it closes: keep what must survive in a signal or a field outside, as the note here.",
			),
			props("Window",
				prop{"ui.Window(open, title, body...)", "A window shown while `open` is true."},
				prop{"Size(width, height)", "The size it opens with, in pixels (default 420 by 320)."},
				prop{"At(left, top)", "Where it opens, in pixels from the corner of the viewport (default: centered)."},
				prop{"FixedSize()", "No resizing."},
				prop{"CloseLabel(text) / Class(names...)", "The name of the close button, and CSS classes for the window."},
			),
		),
	)
}
