//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

// layoutSections shows the spacing scale and the containers that are more
// than a row or a column.
func layoutSections() []ui.Component {
	box := func(label string) ui.Component { return ui.Box(ui.Text(label)).Class("doc-swatch") }
	trio := func() *ui.Layout { return ui.HBox(box("A"), box("B"), box("C")).GapOf(ui.SpaceLG) }
	size := reactive.NewSignal(0)
	var lines []ui.Component
	for i := 1; i <= 30; i++ {
		lines = append(lines, ui.Text("Entry "+strconv.Itoa(i)+": order paid"))
	}
	return []ui.Component{
		section("The spacing scale",
			example(
				ui.VBox(
					ui.HBox(ui.Text("Default").Muted(), trio()).Gap(16).Align(ui.AlignCenter),
					ui.HBox(ui.Text("Compact").Muted(), trio()).Gap(16).Align(ui.AlignCenter).Theme(ui.NewTheme().Density(ui.Compact)),
					ui.HBox(ui.Text("Unit of 8").Muted(), trio()).Gap(16).Align(ui.AlignCenter).Theme(ui.NewTheme().Space(8)),
				).Gap(12).Attr("data-testid", "space-demo"),
				`
ui.HBox(a, b, c).GapOf(ui.SpaceLG)                 // 16px
ui.Card(form).PaddingOf(ui.SpaceXL)                // 24px
ui.Grid(cards...).GapOf(ui.SpaceSM).MD(ui.GapOf(ui.SpaceLG))

ui.SetTheme(ui.NewTheme().Density(ui.Compact))     // everything closer
ui.SetTheme(ui.NewTheme().Space(8))                // a wider scale`),
			prose("`Gap(12)` is twelve pixels whatever the theme. `GapOf` and `PaddingOf` take a step of a scale instead: `SpaceXS`, `SpaceSM`, `SpaceMD`, `SpaceLG`, `SpaceXL` and `Space2XL` are 1, 2, 3, 4, 6 and 8 units of 4 pixels, multiplied by the density of the theme. An application written with them changes its rhythm in one place, and a compact theme tightens the space between things and not only the controls."),
		),
		section("Stack",
			example(
				ui.Stack(box("Profile"), box("Security"), box("Billing")).HorizontalFrom(ui.MD).Dividers().Attr("data-testid", "stack-demo"),
				`
ui.Stack(profile, security, billing).
    HorizontalFrom(ui.MD).   // a column on a phone, a row from 768px
    Dividers()`),
			prose("A `Stack` is a column with the spacing of the scale already in it (`SpaceMD`). `Horizontal` makes it a row, `HorizontalFrom` a row only from a breakpoint on, and `Dividers` draws a line between its children, on the side that separates them. It is a `Layout`: `GapOf`, `Align` and the rest apply, after the methods of the stack."),
		),
		section("Center and AspectRatio",
			example(
				ui.AspectRatio(16, 9, ui.Center(ui.Text("16 : 9")).Class("doc-swatch")).MaxWidth(ui.Px(320)).Attr("data-testid", "ratio-demo"),
				`
ui.AspectRatio(16, 9, ui.Center(ui.Text("16 : 9")))

ui.AspectRatio(1, 1, html.El("img").Attr("src", photo).Attr("alt", name))`),
			prose("`Center` puts its children in the middle of the room it has, in both directions: an empty state, a sign-in card, a spinner. `AspectRatio` keeps a proportion whatever the width, so the page does not jump when an image or a chart arrives; an image covers the box and is cropped at the edges instead of distorted."),
		),
		section("ScrollArea",
			example(
				ui.ScrollArea(ui.VBox(lines...).Gap(6)).Label("Activity").MaxHeight(ui.Px(140)).Attr("data-testid", "scroll-demo"),
				`
ui.ScrollArea(entries).Label("Activity").MaxHeight(ui.Px(140))`),
			prose("A box that scrolls what does not fit, up and down, sideways with `Horizontal` or both ways with `Both`. It takes focus, so the arrow keys and Page Down scroll it without a mouse, and scrolling to its end does not start scrolling the page. `Label` names it for a screen reader."),
		),
		section("SplitPane",
			example(
				ui.VBox(
					ui.SplitPane(
						ui.VBox(ui.Text("Invoices"), ui.Text("Orders"), ui.Text("Customers")).Gap(8).Padding(12),
						ui.VBox(ui.Text("Orders").Class("sopro-heading"), ui.Text("Drag the bar, or focus it and use the arrow keys. A double click puts it back.").Muted()).Gap(8).Padding(12),
					).Initial(200).Min(120).Bind(size).Label("Resize the list").Class("doc-split"),
					ui.TextFunc[int](size, func(px int) string { return "List: " + strconv.Itoa(px) + " px" }).Muted(),
				).Gap(8).Attr("data-testid", "split-demo"),
				`
width := reactive.NewSignal(0) // keep it in storage to find it next time

ui.SplitPane(list, detail).
    Initial(200).Min(120).
    Bind(width).
    Label("Resize the list")`),
			prose("Two panes and a bar between them. The first pane has a size in pixels and the second takes the rest; `End` gives the size to the second instead, for an inspector on the far side, and `Vertical` puts one above the other. `Min` is the least either pane can have and `Max` the most the sized one can. Until a size is given or the bar is moved each pane has half."),
			list(
				"The bar is a `separator` that takes focus and says its position: the arrows move it by 16 pixels, Home and End take it to its limits.",
				"A double click puts the bar back where it started.",
				"On a phone panes side by side go one under the other and the bar is not shown.",
			),
		),
	}
}
