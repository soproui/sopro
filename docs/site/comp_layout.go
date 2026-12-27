//go:build js && wasm

package main

import (
	"strings"

	"github.com/soproui/sopro/ui"
)

// The pages of the containers. The page about layout, among the
// fundamentals, tells how they work together; each of these shows one.

// imported is the code of an example under the packages it uses, named as
// they are after "github.com/soproui/sopro/".
func imported(src string, pkgs ...string) string {
	const module = "github.com/soproui/sopro/"
	src = strings.TrimLeft(src, "\n")
	if len(pkgs) == 1 {
		return "import \"" + module + pkgs[0] + "\"\n\n" + src
	}
	var b strings.Builder
	b.WriteString("import (\n")
	for _, p := range pkgs {
		b.WriteString("    \"" + module + p + "\"\n")
	}
	b.WriteString(")\n\n")
	return b.String() + src
}

// rowsAndColumns is what is said of the three containers everything else
// is made of.
func rowsAndColumns() ui.Component {
	return prose("`HBox` and `VBox` lay children in a row or a column; `Spacer` pushes what follows to the far end; `Grow`, `Wrap`, `Align` and `Justify` do what their names say. Breakpoints are `SM` 640, `MD` 768, `LG` 1024 and `XL` 1280 pixels, and they are media queries: resizing the window runs no Go code.")
}

func boxPage() ui.Component {
	return component("Box",
		"A plain block that holds other components. Every container is one: what a `Box` can do, a row, a column, a grid and a card can do too.",
		section("Basic usage",
			example(
				ui.Box(ui.Text("Orders of the month")).Padding(16).MaxWidth(ui.Px(320)).Class("doc-swatch"),
				imported(`
ui.Box(ui.Text("Orders of the month")).
    Padding(16).
    MaxWidth(ui.Px(320))`, "ui")),
		),
		section("Properties and methods",
			api("Box BoxAs Layout",
				prop{"Gap(px), Padding(px)", "Space between children and around them."},
				prop{"Align(a)", "Across the direction of the container: `ui.AlignStart`, `AlignCenter`, `AlignEnd`, `AlignStretch`, `AlignBaseline`."},
				prop{"Justify(j)", "Along the direction: `ui.JustifyStart`, `JustifyCenter`, `JustifyEnd`, `JustifyBetween`, `JustifyAround`, `JustifyEvenly`."},
				prop{"Wrap()", "Children that do not fit go to the next line."},
				prop{"Grow(n), Shrink(n)", "How a child takes or gives up free space. `ui.Spacer()` is a child that grows."},
				prop{"Columns(n), Span(n)", "The columns of a `Grid`, and how many a child takes."},
				prop{"SM, MD, LG, XL", "The same properties from a breakpoint up, such as `.MD(ui.Columns(3))`."},
				prop{"Width, MinWidth, MaxWidth, Height…", "Sizes, as `ui.Px(n)`, `ui.Pct(n)`, `ui.VH(n)` or `ui.VW(n)`."},
			),
		),
		section("Related components", related("hbox", "vbox", "grid-layout", "stack", "card")),
	)
}

func hboxPage() ui.Component {
	return component("HBox",
		"A row: its children side by side, in the order they are given.",
		section("Basic usage",
			example(
				ui.HBox(
					ui.Text("Ana Lima").Bold(),
					ui.Spacer(),
					ui.Button("Edit"),
				).Gap(12).Align(ui.AlignCenter),
				imported(`
ui.HBox(
    ui.Text("Ana Lima").Bold(),
    ui.Spacer(), // pushes the button to the far end
    ui.Button("Edit"),
).Gap(12).Align(ui.AlignCenter)`, "ui")),
			rowsAndColumns(),
		),
		layoutPlayground(),
		section("Properties and methods",
			api("HBox Spacer",
				prop{"Layout", "What it returns: its methods are on the page of `Box`."},
			),
		),
		section("Related components", related("vbox", "grid-layout", "stack", "box")),
	)
}

func vboxPage() ui.Component {
	return component("VBox",
		"A column: its children one under the other, in the order they are given.",
		section("Basic usage",
			example(
				ui.VBox(
					ui.Text("Ana Lima").Bold(),
					ui.Text("ana@example.com").Muted(),
				).Gap(4),
				imported(`
ui.VBox(
    ui.Text("Ana Lima").Bold(),
    ui.Text("ana@example.com").Muted(),
).Gap(4)`, "ui")),
			rowsAndColumns(),
		),
		section("Properties and methods",
			api("VBox",
				prop{"Layout", "What it returns: its methods are on the page of `Box`."},
			),
		),
		section("Related components", related("hbox", "stack", "grid-layout", "box")),
	)
}

func gridLayoutPage() ui.Component {
	return component("Grid",
		"Columns of the same width, as many as the screen has room for. For rows of data, see `DataGrid` and `Table`.",
		section("Basic usage",
			example(
				ui.Grid(layoutSwatch("1"), layoutSwatch("2"), layoutSwatch("3"), layoutSwatch("4")).Columns(1).SM(ui.Columns(2)).LG(ui.Columns(4)).Gap(12),
				imported(`
ui.Grid(a, b, c, d).
    Columns(1).           // phones
    SM(ui.Columns(2)).    // from 640px
    LG(ui.Columns(4)).    // from 1024px
    Gap(12)`, "ui")),
			rowsAndColumns(),
		),
		section("Properties and methods",
			api("Grid Columns Span Gap GapOf Padding PaddingOf",
				prop{"Layout", "What it returns: its methods are on the page of `Box`."},
				prop{"Columns(n), Span(n)", "The columns of a `Grid`, and how many a child takes."},
				prop{"SM, MD, LG, XL", "The same properties from a breakpoint up, such as `.MD(ui.Columns(3))`."},
			),
		),
		section("Related components", related("hbox", "vbox", "stack", "box")),
	)
}

func stackPage() ui.Component {
	return component("Stack",
		"A column that already has the spacing of the scale, and that can become a row on a wide screen.",
		section("Basic usage", stackParts(imported(stackCode, "ui"))...),
		section("Properties and methods", api("Stack StackEl")),
		section("Related components", related("vbox", "hbox", "divider", "box")),
	)
}

func centerPage() ui.Component {
	return component("Center",
		"What it holds, in the middle of the room it has.",
		section("Basic usage",
			example(
				ui.Center(ui.Text("Nothing selected").Muted()).MinHeight(ui.Px(120)).Class("doc-swatch"),
				imported(`
ui.Center(ui.Text("Nothing selected").Muted()).MinHeight(ui.Px(120))`, "ui")),
		),
		section("Inside a proportion", ratioParts(ratioCode)...),
		section("Properties and methods",
			api("Center",
				prop{"Layout", "What it returns: its methods are on the page of `Box`."},
			),
		),
		section("Related components", related("aspect-ratio", "empty-state", "box")),
	)
}

func aspectRatioPage() ui.Component {
	return component("AspectRatio",
		"A box that keeps the proportion of its width to its height.",
		section("Basic usage", ratioParts(imported(ratioCode, "html", "ui"))...),
		section("Properties and methods",
			api("AspectRatio",
				prop{"Layout", "What it returns: its methods are on the page of `Box`."},
			),
		),
		section("Related components", related("center", "box")),
	)
}

func scrollAreaPage() ui.Component {
	return component("ScrollArea",
		"A box of a fixed size that scrolls what does not fit in it.",
		section("Basic usage", scrollParts(imported(scrollCode, "ui"))...),
		section("Properties and methods", api("ScrollArea ScrollEl")),
		section("Related components", related("split-pane", "box")),
	)
}

func splitPanePage() ui.Component {
	return component("SplitPane",
		"Two panes side by side, and a bar the user drags to give one more room.",
		section("Basic usage", splitParts(imported(splitCode, "reactive", "ui"))...),
		section("Properties and methods", api("SplitPane SplitEl")),
		section("Keyboard and accessibility", splitKeys()),
		section("Related components", related("scroll-area", "box")),
	)
}
