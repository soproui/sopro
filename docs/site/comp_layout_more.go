//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

// What every container can do, shared by the pages of the containers. Each
// page says which constructor it shows, and the code of each example is
// built from it, so that the code is the one that runs.

// layoutOutline draws the edge of a box, so that its size is seen. It is
// drawn outside the box and takes no room.
func layoutOutline(l *ui.Layout) *ui.Layout {
	return l.Style("outline", "1px solid var(--sopro-border-strong)")
}

// layoutTile is a child with a minimum height, to show alignment.
func layoutTile(label string, height int) ui.Component {
	return ui.Box(ui.Text(label)).Class("doc-swatch").MinHeight(ui.Px(height)).Padding(8)
}

// layoutCase is a label over a box, to compare values side by side.
func layoutCase(label string, box ui.Component) ui.Component {
	return ui.VBox(ui.Text(label).Muted(), box).Gap(4)
}

// layoutArrange is how a container arranges its children. ctor is the name
// of the constructor in the code, build the constructor itself, and column
// says that the children are one under the other, where Justify needs room.
func layoutArrange(ctor string, build func(...ui.Component) *ui.Layout, column bool) []ui.Component {
	trio := func() *ui.Layout {
		return layoutOutline(build(layoutSwatch("A"), layoutSwatch("B"), layoutSwatch("C")))
	}
	uneven := func() *ui.Layout {
		return layoutOutline(build(layoutTile("A", 32), layoutTile("B", 64), layoutTile("C", 44))).Gap(8)
	}
	justified := func(j ui.Justify) *ui.Layout {
		box := layoutOutline(build(layoutSwatch("A"), layoutSwatch("B"), layoutSwatch("C"))).Justify(j)
		if column {
			box.MinHeight(ui.Px(220))
		}
		return box
	}
	room := ""
	if column {
		room = ".MinHeight(ui.Px(220))"
	}
	return []ui.Component{
		section("Space between children",
			prose("`Gap` is a number of pixels. `GapOf` is a step of the spacing scale, which follows the density and the unit of the theme."),
			example(
				ui.VBox(
					layoutCase("No gap", trio()),
					layoutCase("Gap(16)", trio().Gap(16)),
					layoutCase("GapOf(ui.SpaceXS)", trio().GapOf(ui.SpaceXS)),
					layoutCase("GapOf(ui.Space2XL)", trio().GapOf(ui.Space2XL)),
				).Gap(12),
				ctor+"(a, b, c)\n"+ctor+"(a, b, c).Gap(16)\n"+ctor+"(a, b, c).GapOf(ui.SpaceXS)\n"+ctor+"(a, b, c).GapOf(ui.Space2XL)"),
		),
		section("Alignment across",
			prose("`Align` places the children across the direction of the container: vertically in a row, horizontally in a column. The default stretches them."),
			example(
				ui.VBox(
					layoutCase("ui.AlignStretch", uneven().Align(ui.AlignStretch)),
					layoutCase("ui.AlignStart", uneven().Align(ui.AlignStart)),
					layoutCase("ui.AlignCenter", uneven().Align(ui.AlignCenter)),
					layoutCase("ui.AlignEnd", uneven().Align(ui.AlignEnd)),
					layoutCase("ui.AlignBaseline", uneven().Align(ui.AlignBaseline)),
				).Gap(12),
				ctor+"(a, b, c).Align(ui.AlignStretch)\n"+ctor+"(a, b, c).Align(ui.AlignStart)\n"+ctor+"(a, b, c).Align(ui.AlignCenter)\n"+ctor+"(a, b, c).Align(ui.AlignEnd)\n"+ctor+"(a, b, c).Align(ui.AlignBaseline)"),
		),
		section("Distribution along",
			prose("`Justify` distributes the free room along the direction of the container. A column has free room only when it has a height."),
			example(
				ui.VBox(
					layoutCase("ui.JustifyStart", justified(ui.JustifyStart)),
					layoutCase("ui.JustifyCenter", justified(ui.JustifyCenter)),
					layoutCase("ui.JustifyEnd", justified(ui.JustifyEnd)),
					layoutCase("ui.JustifyBetween", justified(ui.JustifyBetween)),
					layoutCase("ui.JustifyAround", justified(ui.JustifyAround)),
					layoutCase("ui.JustifyEvenly", justified(ui.JustifyEvenly)),
				).Gap(12),
				ctor+"(a, b, c).Justify(ui.JustifyStart)"+room+"\n"+ctor+"(a, b, c).Justify(ui.JustifyCenter)"+room+"\n"+ctor+"(a, b, c).Justify(ui.JustifyEnd)"+room+"\n"+ctor+"(a, b, c).Justify(ui.JustifyBetween)"+room+"\n"+ctor+"(a, b, c).Justify(ui.JustifyAround)"+room+"\n"+ctor+"(a, b, c).Justify(ui.JustifyEvenly)"+room),
		),
		section("Wrapping",
			prose("Without `Wrap`, the children of a row are squeezed into one line. With it, those that do not fit go to the next."),
			example(
				layoutOutline(build(
					layoutSwatch("Open"), layoutSwatch("Awaiting payment"), layoutSwatch("Paid"),
					layoutSwatch("Shipped"), layoutSwatch("Delivered"), layoutSwatch("Cancelled"),
				)).Gap(8).Wrap(),
				ctor+"(statuses...).Gap(8).Wrap()"),
		),
		section("Growing and shrinking",
			prose("`Grow` and `Shrink` are set on a child: how much of the free room of its row or column it takes, and how much it gives up when room is short."),
			example(
				ui.VBox(
					layoutCase("Grow 1 and 2", ui.HBox(
						build(layoutSwatch("1")).Grow(1),
						build(layoutSwatch("2")).Grow(2),
					).Gap(8)),
					layoutCase("Shrink 0 keeps its width", ui.HBox(
						layoutOutline(build(layoutSwatch("Kept"))).Width(ui.Px(120)).Shrink(0),
						layoutOutline(build(layoutSwatch("Gives up"))).Width(ui.Px(320)).Shrink(1),
					).Gap(8)),
				).Gap(12),
				"ui.HBox(\n    "+ctor+"(a).Grow(1),\n    "+ctor+"(b).Grow(2),\n)\n\nui.HBox(\n    "+ctor+"(a).Width(ui.Px(120)).Shrink(0),\n    "+ctor+"(b).Width(ui.Px(320)).Shrink(1),\n)"),
		),
		section("Values by screen width",
			prose("`SM`, `MD`, `LG` and `XL` take `ui.Gap`, `ui.Padding`, `ui.Columns` or `ui.Span`, or `ui.GapOf` and `ui.PaddingOf`, and apply them from 640, 768, 1024 and 1280 pixels up. Make the window wider and narrower to see them."),
			example(
				trio().Gap(4).
					SM(ui.Gap(12)).
					MD(ui.Padding(12)).
					LG(ui.Gap(24)).
					XL(ui.Padding(24)),
				ctor+"(a, b, c).Gap(4).\n    SM(ui.Gap(12)).\n    MD(ui.Padding(12)).\n    LG(ui.Gap(24)).\n    XL(ui.Padding(24))"),
		),
	}
}

// layoutSurface is what a container is, apart from how it arranges: its
// size, its room, its colors and the ways out to HTML. call is the call of
// the constructor in the code, with a child named a.
func layoutSurface(call string, build func(ui.Component) *ui.Layout) []ui.Component {
	box := func(label string) *ui.Layout { return layoutOutline(build(ui.Text(label))) }
	rows := func() ui.Component {
		var list []ui.Component
		for i := 1; i <= 8; i++ {
			list = append(list, ui.Text("Line "+strconv.Itoa(i)))
		}
		return ui.VBox(list...).Gap(4)
	}
	return []ui.Component{
		section("Width and height",
			prose("Lengths are `ui.Px`, `ui.Pct`, `ui.VW`, `ui.VH` or `ui.Auto`."),
			example(
				ui.VBox(
					box("Width").Width(ui.Px(200)),
					box("Half").Width(ui.Pct(50)),
					box("MinWidth").Width(ui.Pct(10)).MinWidth(ui.Px(160)),
					box("MaxWidth").MaxWidth(ui.Px(240)),
					box("Height").Height(ui.Px(64)),
					box("MinHeight").MinHeight(ui.Px(48)),
				).Gap(8),
				call+".Width(ui.Px(200))\n"+call+".Width(ui.Pct(50))\n"+call+".Width(ui.Pct(10)).MinWidth(ui.Px(160))\n"+call+".MaxWidth(ui.Px(240))\n"+call+".Height(ui.Px(64))\n"+call+".MinHeight(ui.Px(48))"),
		),
		section("What does not fit",
			prose("`Overflow` cuts or scrolls what is larger than the box. For an area the keyboard can scroll, use `ScrollArea`."),
			example(
				ui.VBox(
					layoutCase("ui.OverflowHidden", layoutOutline(build(rows())).MaxHeight(ui.Px(64)).Overflow(ui.OverflowHidden)),
					layoutCase("ui.OverflowAuto", layoutOutline(build(rows())).MaxHeight(ui.Px(64)).Overflow(ui.OverflowAuto)),
				).Gap(12),
				call+".MaxHeight(ui.Px(64)).Overflow(ui.OverflowHidden)\n"+call+".MaxHeight(ui.Px(64)).Overflow(ui.OverflowAuto)"),
		),
		section("Padding and margin",
			prose("`Padding` and `PaddingOf` are the room inside, the second in steps of the spacing scale. `Margin` is the room outside, the same on all sides."),
			example(
				ui.VBox(
					box("Padding(24)").Padding(24),
					box("PaddingOf(ui.SpaceXL)").PaddingOf(ui.SpaceXL),
					box("Margin(16)").Padding(8).Margin(16),
				).Gap(8),
				call+".Padding(24)\n"+call+".PaddingOf(ui.SpaceXL)\n"+call+".Padding(8).Margin(16)"),
		),
		section("Inside a grid",
			prose("`Span` is how many columns of a `Grid` the box takes. `Columns` is the number of columns of the grid itself."),
			example(
				ui.Grid(
					box("Two columns").Padding(8).Span(2),
					box("One").Padding(8),
					box("One").Padding(8),
					box("Two columns").Padding(8).Span(2),
				).Columns(3).Gap(8),
				"ui.Grid(\n    "+call+".Padding(8).Span(2),\n    "+call+".Padding(8),\n    "+call+".Padding(8),\n    "+call+".Padding(8).Span(2),\n).Columns(3).Gap(8)"),
		),
		section("Theme and color scheme",
			prose("`Theme` and `Scheme` apply to the box and to what is in it, and nothing else."),
			example(
				ui.VBox(
					build(ui.Button("Violet").Variant(ui.Primary)).Padding(12).Theme(ui.NewTheme().Primary("#6d28d9")),
					build(ui.Button("Compact").Variant(ui.Primary)).Padding(12).Theme(ui.NewTheme().Density(ui.Compact)),
					build(ui.Text("Dark")).Padding(12).Scheme(ui.Dark),
					build(ui.Text("Light")).Padding(12).Scheme(ui.Light),
				).Gap(8),
				call+".Padding(12).Theme(ui.NewTheme().Primary(\"#6d28d9\"))\n"+call+".Padding(12).Theme(ui.NewTheme().Density(ui.Compact))\n"+call+".Padding(12).Scheme(ui.Dark)\n"+call+".Padding(12).Scheme(ui.Light)"),
		),
		section("Hidden by screen width",
			prose("`HideBelow` hides the box on screens narrower than a breakpoint, `HideFrom` from it up. A hidden box also leaves the tab order and the screen reader."),
			example(
				ui.VBox(
					box("Shown from 768px").Padding(8).HideBelow(ui.MD),
					box("Shown under 768px").Padding(8).HideFrom(ui.MD),
				),
				call+".Padding(8).HideBelow(ui.MD)\n"+call+".Padding(8).HideFrom(ui.MD)"),
		),
		section("Another tag",
			prose("`As` changes the tag and nothing else, for a container that is also a `section`, a `nav` or a `header`."),
			example(box("A section").Padding(8).As("section").Attr("aria-label", "Example"),
				call+".Padding(8).As(\"section\").Attr(\"aria-label\", \"Example\")"),
		),
		section("Classes, attributes and the element",
			prose("For what has no method: `Class`, `ID`, `Attr` and `Style` set them on the element, and `Element` gives the element itself, for events and bindings. Double click the last box."),
			example(
				ui.VBox(
					box("Class").Padding(8).Class("doc-wide"),
					box("ID and Attr").Padding(8).ID("totals").Attr("data-state", "closed"),
					box("Style").Padding(8).Style("border-inline-start", "4px solid var(--sopro-primary)"),
					layoutEvents(box("Element").Padding(8)),
				).Gap(8),
				call+".Padding(8).Class(\"summary\")\n"+call+".Padding(8).ID(\"totals\").Attr(\"data-state\", \"closed\")\n"+call+".Padding(8).Style(\"border-inline-start\", \"4px solid var(--sopro-primary)\")\n\nbox := "+call+".Padding(8)\nbox.Element().On(\"dblclick\", func(dom.Event) { toasts.Info(\"Double click\") })"),
		),
	}
}

func layoutEvents(box *ui.Layout) *ui.Layout {
	box.Element().On("dblclick", func(dom.Event) { toasts.Info("Double click") })
	return box
}

// layoutJoin joins the groups of sections of a page of a container.
func layoutJoin(groups ...[]ui.Component) ui.Component {
	var all []ui.Component
	for _, g := range groups {
		all = append(all, g...)
	}
	return sections(all...)
}

// layoutOnRow says why a page shows the arrangement on a row.
func layoutOnRow(text string) []ui.Component {
	return []ui.Component{section("Arranging children", prose(text))}
}

// ---- Playgrounds ----

type boxState struct {
	padding, margin, width, height, overflow string
	dark                                     bool
}

func boxPlayground() ui.Component {
	k := newKnobs()
	padding := k.pick("Padding", "16", "0", "8", "32")
	margin := k.pick("Margin", "0", "8", "24")
	width := k.pick("Max width", "none", "200", "280")
	height := k.pick("Max height", "none", "64")
	overflow := k.pick("Overflow", "Visible", "Hidden", "Auto")
	k.only(height, "64")
	dark := k.flag("Dark scheme", false)
	overflows := map[string]ui.Overflow{"Hidden": ui.OverflowHidden, "Auto": ui.OverflowAuto}
	return section("Playground",
		playground("box-play", k,
			func() boxState {
				return boxState{padding.Get(), margin.Get(), width.Get(), height.Get(), overflow.Get(), dark.Get()}
			},
			func(s boxState) ui.Component {
				box := layoutOutline(ui.Box(ui.Text("The orders of the month: 128 open, 42 awaiting payment, 310 paid and 7 cancelled since the first day."))).
					Padding(layoutNumber(s.padding)).Margin(layoutNumber(s.margin))
				if s.width != "none" {
					box.MaxWidth(ui.Px(layoutNumber(s.width)))
				}
				if s.height != "none" {
					box.MaxHeight(ui.Px(64))
					if o, ok := overflows[s.overflow]; ok {
						box.Overflow(o)
					}
				}
				if s.dark {
					box.Scheme(ui.Dark)
				}
				return box
			},
			func(s boxState) string {
				return "ui.Box(content).Padding(" + s.padding + ")" +
					when(s.margin != "0", ".Margin("+s.margin+")") +
					when(s.width != "none", ".MaxWidth(ui.Px("+s.width+"))") +
					when(s.height != "none", ".MaxHeight(ui.Px("+s.height+"))") +
					when(s.height != "none" && s.overflow != "Visible", ".Overflow(ui.Overflow"+s.overflow+")") +
					when(s.dark, ".Scheme(ui.Dark)")
			}),
	)
}

// layoutNumber reads the number of a property.
func layoutNumber(s string) int {
	n := 0
	for _, c := range s {
		if c >= '0' && c <= '9' {
			n = n*10 + int(c-'0')
		}
	}
	return n
}

type vboxState struct{ gap, align, justify string }

func vboxPlayground() ui.Component {
	k := newKnobs()
	gap := k.pick("Gap", "8", "0", "24")
	align := k.pick("Align", "Stretch", "Start", "Center", "End")
	justify := k.pick("Justify", "Start", "Center", "End", "Between")
	aligns := map[string]ui.Align{"Stretch": ui.AlignStretch, "Start": ui.AlignStart, "Center": ui.AlignCenter, "End": ui.AlignEnd}
	justifies := map[string]ui.Justify{"Start": ui.JustifyStart, "Center": ui.JustifyCenter, "End": ui.JustifyEnd, "Between": ui.JustifyBetween}
	return section("Playground",
		playground("vbox-demo", k,
			func() vboxState { return vboxState{gap.Get(), align.Get(), justify.Get()} },
			func(s vboxState) ui.Component {
				return layoutOutline(ui.VBox(layoutSwatch("Name"), layoutSwatch("Document"), layoutSwatch("Address"))).
					Gap(layoutNumber(s.gap)).Align(aligns[s.align]).Justify(justifies[s.justify]).MinHeight(ui.Px(280))
			},
			func(s vboxState) string {
				return "ui.VBox(name, document, address).Gap(" + s.gap + ")" +
					when(s.align != "Stretch", ".Align(ui.Align"+s.align+")") +
					when(s.justify != "Start", ".Justify(ui.Justify"+s.justify+")") +
					".MinHeight(ui.Px(280))"
			}),
	)
}

type columnsState struct {
	columns, wide, gap string
	span               bool
}

func gridLayoutPlayground() ui.Component {
	k := newKnobs()
	columns := k.pick("Columns", "2", "1", "3", "4")
	wide := k.pick("Columns from 768px", "4", "2", "3", "6")
	gap := k.pick("Gap", "12", "0", "4", "24")
	span := k.flag("First takes two columns", false)
	return section("Playground",
		playground("grid-cols-demo", k,
			func() columnsState { return columnsState{columns.Get(), wide.Get(), gap.Get(), span.Get()} },
			func(s columnsState) ui.Component {
				first := ui.Box(ui.Text("1")).Class("doc-swatch")
				if s.span {
					first.Span(2)
				}
				return ui.Grid(first, layoutSwatch("2"), layoutSwatch("3"), layoutSwatch("4"), layoutSwatch("5"), layoutSwatch("6")).
					Columns(layoutNumber(s.columns)).MD(ui.Columns(layoutNumber(s.wide))).Gap(layoutNumber(s.gap))
			},
			func(s columnsState) string {
				first := "a"
				if s.span {
					first = "ui.Box(a).Span(2)"
				}
				return "ui.Grid(" + first + ", b, c, d, e, f).\n    Columns(" + s.columns + ").\n    MD(ui.Columns(" + s.wide + ")).\n    Gap(" + s.gap + ")"
			}),
	)
}

type stackState struct {
	direction, gap string
	dividers       bool
}

func stackPlayground() ui.Component {
	k := newKnobs()
	direction := k.pick("Direction", "Column", "Row", "Row from 768px")
	gap := k.pick("Gap", "SpaceMD", "SpaceXS", "SpaceLG", "Space2XL")
	dividers := k.flag("Dividers", false)
	gaps := map[string]ui.Space{"SpaceXS": ui.SpaceXS, "SpaceLG": ui.SpaceLG, "Space2XL": ui.Space2XL}
	return section("Playground",
		playground("stack-play", k,
			func() stackState { return stackState{direction.Get(), gap.Get(), dividers.Get()} },
			func(s stackState) ui.Component {
				stack := ui.Stack(layoutSwatch("Cash"), layoutSwatch("Card"), layoutSwatch("Credit"))
				switch s.direction {
				case "Row":
					stack.Horizontal()
				case "Row from 768px":
					stack.HorizontalFrom(ui.MD)
				}
				if s.dividers {
					stack.Dividers()
				}
				if g, ok := gaps[s.gap]; ok {
					stack.GapOf(g)
				}
				return stack
			},
			func(s stackState) string {
				return "ui.Stack(cash, card, credit)" +
					when(s.direction == "Row", ".\n    Horizontal()") +
					when(s.direction == "Row from 768px", ".\n    HorizontalFrom(ui.MD)") +
					when(s.dividers, ".\n    Dividers()") +
					when(s.gap != "SpaceMD", ".\n    GapOf(ui."+s.gap+")")
			}),
	)
}

type centerState struct {
	height, gap string
	action      bool
}

func centerPlayground() ui.Component {
	k := newKnobs()
	height := k.pick("Min height", "160", "96", "240")
	gap := k.pick("Gap", "8", "0", "24")
	action := k.flag("Action", true)
	return section("Playground",
		playground("center-demo", k,
			func() centerState { return centerState{height.Get(), gap.Get(), action.Get()} },
			func(s centerState) ui.Component {
				kids := []ui.Component{ui.Text("No orders yet").Muted()}
				if s.action {
					kids = append(kids, ui.Button("Create an order").OnClick(func() { toasts.Info("Clicked") }))
				}
				return layoutOutline(ui.Center(kids...)).MinHeight(ui.Px(layoutNumber(s.height))).Gap(layoutNumber(s.gap))
			},
			func(s centerState) string {
				return "ui.Center(\n    ui.Text(\"No orders yet\").Muted(),\n" +
					when(s.action, "    ui.Button(\"Create an order\").OnClick(create),\n") +
					").MinHeight(ui.Px(" + s.height + ")).Gap(" + s.gap + ")"
			}),
	)
}

type aspectState struct{ ratio, width string }

func aspectPlayground() ui.Component {
	k := newKnobs()
	ratio := k.pick("Proportion", "16 / 9", "4 / 3", "1 / 1", "3 / 4", "21 / 9")
	width := k.pick("Max width", "320", "160", "240")
	sides := map[string][2]int{"16 / 9": {16, 9}, "4 / 3": {4, 3}, "1 / 1": {1, 1}, "3 / 4": {3, 4}, "21 / 9": {21, 9}}
	return section("Playground",
		playground("aspect-demo", k,
			func() aspectState { return aspectState{ratio.Get(), width.Get()} },
			func(s aspectState) ui.Component {
				side := sides[s.ratio]
				return ui.AspectRatio(side[0], side[1], ui.Center(ui.Text(s.ratio)).Class("doc-swatch")).
					MaxWidth(ui.Px(layoutNumber(s.width)))
			},
			func(s aspectState) string {
				side := sides[s.ratio]
				return "ui.AspectRatio(" + strconv.Itoa(side[0]) + ", " + strconv.Itoa(side[1]) + ", content).\n    MaxWidth(ui.Px(" + s.width + "))"
			}),
	)
}

type scrollState struct {
	direction, height string
	named             bool
}

// scrollSample is content that is taller and wider than its area.
func scrollSample(rows, columns int) ui.Component {
	var list []ui.Component
	for i := 1; i <= rows; i++ {
		var cells []ui.Component
		for j := 1; j <= columns; j++ {
			cells = append(cells, ui.Box(ui.Text("Order "+strconv.Itoa(i)+"."+strconv.Itoa(j))).Class("doc-swatch").MinWidth(ui.Px(120)).Shrink(0))
		}
		list = append(list, ui.HBox(cells...).Gap(8))
	}
	return ui.VBox(list...).Gap(8)
}

func scrollPlayground() ui.Component {
	k := newKnobs()
	direction := k.pick("Direction", "Vertical", "Horizontal", "Both")
	height := k.pick("Max height", "160", "100", "240")
	named := k.flag("Label", true)
	return section("Playground",
		playground("scroll-play", k,
			func() scrollState { return scrollState{direction.Get(), height.Get(), named.Get()} },
			func(s scrollState) ui.Component {
				rows, columns := 12, 1
				switch s.direction {
				case "Horizontal":
					rows, columns = 1, 8
				case "Both":
					columns = 8
				}
				area := ui.ScrollArea(scrollSample(rows, columns))
				switch s.direction {
				case "Horizontal":
					area.Horizontal()
				case "Both":
					area.Both()
				}
				if s.named {
					area.Label("Orders")
				}
				return area.MaxHeight(ui.Px(layoutNumber(s.height)))
			},
			func(s scrollState) string {
				return "ui.ScrollArea(orders)" +
					when(s.direction == "Horizontal", ".\n    Horizontal()") +
					when(s.direction == "Both", ".\n    Both()") +
					when(s.named, ".\n    Label(\"Orders\")") +
					".\n    MaxHeight(ui.Px(" + s.height + "))"
			}),
	)
}

type splitState struct {
	initial, least, most string
	vertical, end        bool
}

// splitSample is the two panes of a list and a record.
func splitSample() (ui.Component, ui.Component) {
	return ui.VBox(ui.Text("Invoice 101"), ui.Text("Invoice 102"), ui.Text("Invoice 103")).Gap(8).Padding(12),
		ui.VBox(ui.Text("Invoice 101").Bold(), ui.Text("Due on the 10th.").Muted()).Gap(8).Padding(12)
}

func splitPlayground() ui.Component {
	k := newKnobs()
	initial := k.pick("Initial", "half", "96", "160")
	least := k.pick("Min", "80", "40", "120")
	most := k.pick("Max", "none", "200")
	vertical := k.flag("Vertical", false)
	end := k.flag("Sized pane at the end", false)
	return section("Playground",
		playground("split-play", k,
			func() splitState {
				return splitState{initial.Get(), least.Get(), most.Get(), vertical.Get(), end.Get()}
			},
			func(s splitState) ui.Component {
				first, second := splitSample()
				split := ui.SplitPane(first, second).Min(layoutNumber(s.least)).Class("doc-split")
				if s.initial != "half" {
					split.Initial(layoutNumber(s.initial))
				}
				if s.most != "none" {
					split.Max(layoutNumber(s.most))
				}
				if s.vertical {
					split.Vertical()
				}
				if s.end {
					split.End()
				}
				return split
			},
			func(s splitState) string {
				return "ui.SplitPane(list, record).\n    Min(" + s.least + ")" +
					when(s.initial != "half", ".\n    Initial("+s.initial+")") +
					when(s.most != "none", ".\n    Max("+s.most+")") +
					when(s.vertical, ".\n    Vertical()") +
					when(s.end, ".\n    End()")
			}),
	)
}

// splitSections is what a SplitPane can be, one section each.
func splitSections() ui.Component {
	stored := reactive.NewSignal(140)
	panes := func() *ui.SplitEl {
		first, second := splitSample()
		return ui.SplitPane(first, second).Class("doc-split")
	}
	return sections(
		section("Halves",
			prose("With no size, each pane has half until the bar is moved."),
			example(panes(), "\nui.SplitPane(list, record).Class(\"invoices\")"),
		),
		section("One above the other",
			prose("`Vertical` needs a height, which a class gives here."),
			example(panes().Vertical().Initial(64).Min(40), "\nui.SplitPane(list, record).Vertical().Initial(64).Min(40).Class(\"invoices\")"),
		),
		section("Sized pane at the end",
			example(panes().End().Initial(160).Max(240), "\nui.SplitPane(list, record).End().Initial(160).Max(240)"),
		),
		section("Keeping the size",
			prose("`Bind` keeps the size in a signal of the application, which can store it and set it from elsewhere."),
			example(
				ui.VBox(
					panes().Bind(stored).Label("Resize the invoices"),
					ui.HBox(
						ui.Button("Narrow list").OnClick(func() { stored.Set(96) }),
						ui.TextFunc(stored, func(px int) string { return "Size: " + strconv.Itoa(px) + " px" }).Muted(),
					).Gap(8).Align(ui.AlignCenter).Wrap(),
				).Gap(8),
				`
size := reactive.NewSignal(140)

ui.SplitPane(list, record).Bind(size).Label("Resize the invoices")
ui.Button("Narrow list").OnClick(func() { size.Set(96) })`),
		),
	)
}
