//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/ui"
)

func spacerPage() ui.Component {
	own := func(a ui.Component) *ui.Layout { return ui.Box(a) }
	return component("Spacer", "The empty room that pushes what follows to the other end.",
		section("Basic usage",
			example(
				ui.HBox(
					ui.Text("Orders").Bold(),
					ui.Spacer(),
					ui.Button("New order").Variant(ui.Primary),
				).Gap(8).Align(ui.AlignCenter),
				imported(`
ui.HBox(
    ui.Text("Orders").Bold(),
    ui.Spacer(),
    ui.Button("New order").Variant(ui.Primary),
).Gap(8).Align(ui.AlignCenter)`, "ui")),
		),
		spacerPlayground(),
		section("In a column",
			prose("In a column with a height, a spacer pushes what follows to the bottom."),
			example(
				layoutOutline(ui.VBox(
					ui.Text("Summary"),
					ui.Spacer(),
					ui.Text("Updated a minute ago").Muted(),
				)).Padding(12).MinHeight(ui.Px(140)),
				`
ui.VBox(
    ui.Text("Summary"),
    ui.Spacer(),
    ui.Text("Updated a minute ago").Muted(),
).Padding(12).MinHeight(ui.Px(140))`),
		),
		section("Sharing the room",
			prose("Two spacers share the free room equally; `Grow` gives one of them a larger share."),
			example(
				ui.HBox(
					ui.Text("A"),
					layoutOutline(ui.Spacer()).Height(ui.Px(20)),
					ui.Text("B"),
					layoutOutline(ui.Spacer()).Height(ui.Px(20)).Grow(3),
					ui.Text("C"),
				).Gap(8),
				`
ui.HBox(a, ui.Spacer(), b, ui.Spacer().Grow(3), c).Gap(8)`),
		),
		section("A fixed space",
			prose("`MinWidth` is the least a spacer keeps when the row is full. `Grow(0)` with `Width` makes it a space of a fixed size."),
			example(
				ui.VBox(
					ui.HBox(ui.Text("Total"), ui.Spacer().Grow(0).Width(ui.Px(48)), ui.Text("128.00").Bold()),
					ui.HBox(ui.Text("A long name of a customer that fills the row"), ui.Spacer().MinWidth(ui.Px(32)), ui.Text("Paid")),
				).Gap(8),
				`
ui.HBox(total, ui.Spacer().Grow(0).Width(ui.Px(48)), amount)
ui.HBox(name, ui.Spacer().MinWidth(ui.Px(32)), status)`),
		),
		layoutJoin(
			layoutOnRow("`Spacer` returns a `Layout`, so it has every method of one. Few of them say anything on empty room; they are shown here on a row and a box."),
			layoutArrange("ui.HBox", ui.HBox, false),
			layoutSurface("ui.Box(a)", own),
		),
		section("Properties and methods",
			api("Spacer Layout"),
		),
		section("Keyboard and accessibility",
			list("A spacer is an empty element: it is not announced and never takes focus."),
		),
		section("Related components", related("hbox", "vbox", "box")),
	)
}

type spacerState struct{ place, grow string }

func spacerPlayground() ui.Component {
	k := newKnobs()
	place := k.pick("Spacer", "before the last", "after the first", "both sides")
	grow := k.pick("Grow of the first spacer", "1", "0", "3")
	return section("Playground",
		playground("spacer-demo", k,
			func() spacerState { return spacerState{place.Get(), grow.Get()} },
			func(s spacerState) ui.Component {
				n, _ := strconv.Atoi(s.grow)
				gap := ui.Spacer().Grow(n)
				a, b, c := layoutSwatch("A"), layoutSwatch("B"), layoutSwatch("C")
				switch s.place {
				case "after the first":
					return ui.HBox(a, gap, b, c).Gap(8)
				case "both sides":
					return ui.HBox(a, gap, b, ui.Spacer(), c).Gap(8)
				}
				return ui.HBox(a, b, gap, c).Gap(8)
			},
			func(s spacerState) string {
				gap := "ui.Spacer()" + when(s.grow != "1", ".Grow("+s.grow+")")
				switch s.place {
				case "after the first":
					return "ui.HBox(a, " + gap + ", b, c).Gap(8)"
				case "both sides":
					return "ui.HBox(a, " + gap + ", b, ui.Spacer(), c).Gap(8)"
				}
				return "ui.HBox(a, b, " + gap + ", c).Gap(8)"
			}),
	)
}
