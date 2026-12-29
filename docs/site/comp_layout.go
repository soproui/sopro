//go:build js && wasm

package main

import (
	"strings"

	"github.com/soproui/sopro/html"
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
	own := func(a ui.Component) *ui.Layout { return ui.Box(a) }
	return component("Box",
		"A plain block that holds other components. Every container is one: what a `Box` can do, a row, a column, a grid and a card can do too.",
		section("Basic usage",
			example(
				ui.Box(ui.Text("Orders of the month").Muted(), ui.Heading("148")).Padding(16).MaxWidth(ui.Px(320)).Style("background", "var(--sopro-subtle)").Style("border-radius", "var(--sopro-radius-lg)"),
				imported(`
ui.Box(ui.Text("Orders of the month").Muted(), ui.Heading("148")).
    Padding(16).
    MaxWidth(ui.Px(320)).
    Style("background", "var(--sopro-subtle)").
    Style("border-radius", "var(--sopro-radius-lg)")`, "ui")),
		),
		boxPlayground(),
		section("Another tag",
			prose("`BoxAs` renders the box with the tag you name, such as `section`, `header` or `footer`, and keeps every property."),
			example(
				ui.BoxAs("section",
					ui.BoxAs("header", ui.Text("Order 1042").Bold()),
					ui.BoxAs("footer", ui.Text("Created today").Muted()),
				).Padding(12).Attr("aria-label", "Order 1042"),
				`
ui.BoxAs("section",
    ui.BoxAs("header", ui.Text("Order 1042").Bold()),
    ui.BoxAs("footer", ui.Text("Created today").Muted()),
).Padding(12).Attr("aria-label", "Order 1042")`),
		),
		layoutJoin(
			layoutOnRow("The properties that arrange children act on a row, a column or a grid: a plain block ignores `Gap`, `Align`, `Justify` and `Wrap`. They are shown here on a row."),
			layoutArrange("ui.HBox", ui.HBox, false),
			layoutSurface("ui.Box(a)", own),
		),
		fragmentExample(),
		section("Properties and methods",
			api("Box BoxAs Fragment Layout",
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
		section("Keyboard and accessibility",
			list(
				"A box has no role of its own. Use `BoxAs` when the tag says something, such as `section` or `header`.",
				"Children are read and focused in the order they are given.",
			),
		),
		section("Related components", related("hbox", "vbox", "grid-layout", "stack", "card")),
	)
}

func hboxPage() ui.Component {
	own := func(a ui.Component) *ui.Layout { return ui.HBox(a) }
	return component("HBox",
		"A row: its children side by side, in the order they are given.",
		section("Basic usage",
			example(
				ui.HBox(
					ui.Avatar("Ana Lima").Size(ui.Small), ui.Text("Ana Lima").Bold(),
					ui.Spacer(),
					ui.Badge("Active").Variant(ui.Success).Dot(),
				).Gap(12).Align(ui.AlignCenter).Wrap(),
				imported(`
ui.HBox(
    ui.Avatar("Ana Lima").Size(ui.Small), ui.Text("Ana Lima").Bold(),
    ui.Spacer(), // pushes the button to the far end
    ui.Badge("Active").Variant(ui.Success).Dot(),
).Gap(12).Align(ui.AlignCenter).Wrap()`, "ui")),
			rowsAndColumns(),
		),
		layoutPlayground(),
		layoutJoin(
			layoutArrange("ui.HBox", ui.HBox, false),
			layoutSurface("ui.HBox(a)", own),
		),
		section("Properties and methods",
			api("HBox Spacer Layout"),
		),
		section("Keyboard and accessibility",
			list("Children are read and focused from the start of the row to its end, in the order they are given."),
		),
		section("Related components", related("vbox", "grid-layout", "stack", "box")),
	)
}

func vboxPage() ui.Component {
	own := func(a ui.Component) *ui.Layout { return ui.VBox(a) }
	return component("VBox",
		"A column: its children one under the other, in the order they are given.",
		section("Basic usage",
			example(
				ui.VBox(
					ui.Text("Ana Lima").Bold(),
					ui.Text("ana@example.com").Muted(), ui.Badge("Active").Variant(ui.Success).Dot(),
				).Gap(4).Align(ui.AlignStart),
				imported(`
ui.VBox(
    ui.Text("Ana Lima").Bold(),
    ui.Text("ana@example.com").Muted(), ui.Badge("Active").Variant(ui.Success).Dot(),
).Gap(4).Align(ui.AlignStart)`, "ui")),
			rowsAndColumns(),
		),
		vboxPlayground(),
		layoutJoin(
			layoutArrange("ui.VBox", ui.VBox, true),
			layoutSurface("ui.VBox(a)", own),
		),
		section("Properties and methods",
			api("VBox Layout"),
		),
		section("Keyboard and accessibility",
			list("Children are read and focused from the top of the column to its end, in the order they are given."),
		),
		section("Related components", related("hbox", "stack", "grid-layout", "box")),
	)
}

func gridLayoutPage() ui.Component {
	own := func(a ui.Component) *ui.Layout { return ui.Grid(a) }
	cells := func() *ui.Layout {
		return ui.Grid(layoutSwatch("1"), layoutSwatch("2"), layoutSwatch("3"), layoutSwatch("4"), layoutSwatch("5"), layoutSwatch("6"))
	}
	return component("Grid",
		"Columns of the same width, as many as the screen has room for. For rows of data, see `DataGrid` and `Table`.",
		section("Basic usage",
			example(
				ui.Grid(
					ui.Card(ui.Text("Customer").Muted(), ui.Heading("Ana Lima")),
					ui.Card(ui.Text("City").Muted(), ui.Heading("Recife")),
					ui.Card(ui.Text("Plan").Muted(), ui.Heading("Team")),
					ui.Card(ui.Text("Orders").Muted(), ui.Heading("42")),
				).Columns(1).SM(ui.Columns(2)).LG(ui.Columns(4)).Gap(12),
				imported(`
ui.Grid(
    ui.Card(ui.Text("Customer").Muted(), ui.Heading("Ana Lima")),
    ui.Card(ui.Text("City").Muted(), ui.Heading("Recife")),
    ui.Card(ui.Text("Plan").Muted(), ui.Heading("Team")),
    ui.Card(ui.Text("Orders").Muted(), ui.Heading("42")),
).
    Columns(1).           // phones
    SM(ui.Columns(2)).    // from 640px
    LG(ui.Columns(4)).    // from 1024px
    Gap(12)`, "ui")),
			rowsAndColumns(),
		),
		gridLayoutPlayground(),
		section("Number of columns",
			prose("Every column has the same width. Without `Columns` there is one."),
			example(
				ui.VBox(
					layoutCase("Columns(2)", cells().Columns(2).Gap(8)),
					layoutCase("Columns(3)", cells().Columns(3).Gap(8)),
					layoutCase("Columns(6)", cells().Columns(6).Gap(4)),
				).Gap(12),
				`
ui.Grid(cells...).Columns(2).Gap(8)
ui.Grid(cells...).Columns(3).Gap(8)
ui.Grid(cells...).Columns(6).Gap(4)`),
		),
		section("A form in twelve columns",
			prose("A child takes several columns with `Span`, which can change with the width of the screen."),
			example(
				ui.Grid(
					ui.Box(ui.Text("Name")).Class("doc-swatch").Span(12).MD(ui.Span(8)),
					ui.Box(ui.Text("Code")).Class("doc-swatch").Span(12).MD(ui.Span(4)),
					ui.Box(ui.Text("City")).Class("doc-swatch").Span(8),
					ui.Box(ui.Text("State")).Class("doc-swatch").Span(4),
				).Columns(12).Gap(8),
				`
ui.Grid(
    ui.Box(name).Span(12).MD(ui.Span(8)),
    ui.Box(code).Span(12).MD(ui.Span(4)),
    ui.Box(city).Span(8),
    ui.Box(state).Span(4),
).Columns(12).Gap(8)`),
		),
		section("Cells of different heights",
			prose("The cells of a row are as tall as the tallest. `Align` changes that."),
			example(
				layoutOutline(ui.Grid(layoutTile("A", 32), layoutTile("B", 72), layoutTile("C", 48))).Columns(3).Gap(8).Align(ui.AlignStart),
				`
ui.Grid(a, b, c).Columns(3).Gap(8).Align(ui.AlignStart)`),
		),
		layoutJoin(
			layoutOnRow("A grid has `Gap` and `Align`; `Justify` and `Wrap` change nothing in it, since its columns take all the width. The rest of what arranges children is shown here on a row."),
			layoutArrange("ui.HBox", ui.HBox, false),
			layoutSurface("ui.Grid(a)", own),
		),
		section("Properties and methods",
			api("Grid Columns Span Gap GapOf Padding PaddingOf Layout",
				prop{"Columns(n), Span(n)", "The columns of a `Grid`, and how many a child takes."},
				prop{"SM, MD, LG, XL", "The same properties from a breakpoint up, such as `.MD(ui.Columns(3))`."},
			),
		),
		section("Keyboard and accessibility",
			list(
				"A grid is layout only: it is not a table and has no row or column for a screen reader.",
				"Children are read and focused row by row, in the order they are given.",
			),
		),
		section("Related components", related("hbox", "vbox", "stack", "box")),
	)
}

func stackPage() ui.Component {
	three := func() *ui.StackEl {
		return ui.Stack(layoutSwatch("Cash"), layoutSwatch("Card"), layoutSwatch("Credit"))
	}
	return component("Stack",
		"A column that already has the spacing of the scale, and that can become a row on a wide screen.",
		section("Basic usage", stackParts(imported(stackCode, "ui"))...),
		stackPlayground(),
		section("Column and row",
			example(
				ui.VBox(
					layoutCase("Stack", three()),
					layoutCase("Horizontal", three().Horizontal()),
				).Gap(16),
				`
ui.Stack(cash, card, credit)
ui.Stack(cash, card, credit).Horizontal()`),
		),
		section("A row from a breakpoint",
			example(
				ui.VBox(
					layoutCase("From 640px", three().HorizontalFrom(ui.SM)),
					layoutCase("From 768px", three().HorizontalFrom(ui.MD)),
					layoutCase("From 1024px", three().HorizontalFrom(ui.LG)),
					layoutCase("From 1280px", three().HorizontalFrom(ui.XL)),
				).Gap(16),
				`
ui.Stack(cash, card, credit).HorizontalFrom(ui.SM)
ui.Stack(cash, card, credit).HorizontalFrom(ui.MD)
ui.Stack(cash, card, credit).HorizontalFrom(ui.LG)
ui.Stack(cash, card, credit).HorizontalFrom(ui.XL)`),
		),
		section("Dividers and spacing",
			prose("Call the methods of the stack first: those of `Layout` return a `*ui.Layout`, which has no `Dividers`."),
			example(
				ui.VBox(
					three().Dividers(),
					three().Horizontal().Dividers().GapOf(ui.SpaceXL),
				).Gap(24),
				`
ui.Stack(cash, card, credit).Dividers()
ui.Stack(cash, card, credit).Horizontal().Dividers().GapOf(ui.SpaceXL)`),
		),
		section("Properties and methods", api("Stack StackEl")),
		section("Keyboard and accessibility",
			list("The dividers are borders: a screen reader does not announce them."),
		),
		section("Related components", related("vbox", "hbox", "divider", "box")),
	)
}

func centerPage() ui.Component {
	own := func(a ui.Component) *ui.Layout { return ui.Center(a) }
	return component("Center",
		"What it holds, in the middle of the room it has.",
		section("Basic usage",
			example(
				ui.Center(ui.Text("Nothing selected").Muted()).MinHeight(ui.Px(120)).Class("doc-swatch"),
				imported(`
ui.Center(ui.Text("Nothing selected").Muted()).MinHeight(ui.Px(120))`, "ui")),
		),
		centerPlayground(),
		section("Inside a proportion", ratioParts(ratioCode)...),
		section("Several children",
			prose("Several children go one under the other, each in the middle. `Gap` separates them."),
			example(
				layoutOutline(ui.Center(
					ui.Text("No customers").Bold(),
					ui.Text("Import a file or add the first one.").Muted(),
					ui.Button("Add a customer").Variant(ui.Primary),
				)).Gap(8).Padding(16).MinHeight(ui.Px(180)),
				`
ui.Center(
    ui.Text("No customers").Bold(),
    ui.Text("Import a file or add the first one.").Muted(),
    ui.Button("Add a customer").Variant(ui.Primary),
).Gap(8).Padding(16).MinHeight(ui.Px(180))`),
		),
		layoutJoin(
			layoutOnRow("`Center` returns a `Layout`, so it has every method of one. Those that arrange children are made for rows and columns and are shown here on a row."),
			layoutArrange("ui.HBox", ui.HBox, false),
			layoutSurface("ui.Center(a)", own),
		),
		section("Properties and methods",
			api("Center Layout"),
		),
		section("Related components", related("aspect-ratio", "empty-state", "box")),
	)
}

func aspectRatioPage() ui.Component {
	own := func(a ui.Component) *ui.Layout { return ui.AspectRatio(4, 1, ui.Center(a)) }
	const photo = "data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 200 100'%3E%3Crect width='200' height='100' fill='%2393c5fd'/%3E%3Ccircle cx='100' cy='50' r='40' fill='%23f59e0b'/%3E%3C/svg%3E"
	return component("AspectRatio",
		"A box that keeps the proportion of its width to its height.",
		section("Basic usage", ratioParts(imported(ratioCode, "html", "ui"))...),
		aspectPlayground(),
		section("Pictures",
			prose("A picture covers the box and is cut at the edges, never distorted. Here the same wide picture fills three proportions."),
			example(
				ui.Grid(
					ui.AspectRatio(2, 1, html.Img(photo, "A sun on a blue sky")),
					ui.AspectRatio(1, 1, html.Img(photo, "A sun on a blue sky")),
					ui.AspectRatio(3, 4, html.Img(photo, "A sun on a blue sky")),
				).Columns(3).Gap(8).Align(ui.AlignStart),
				`
ui.AspectRatio(2, 1, html.Img(photo, "A sun on a blue sky"))
ui.AspectRatio(1, 1, html.Img(photo, "A sun on a blue sky"))
ui.AspectRatio(3, 4, html.Img(photo, "A sun on a blue sky"))`),
		),
		layoutJoin(
			layoutOnRow("`AspectRatio` returns a `Layout`, so it has every method of one. Those that arrange children are made for rows and columns and are shown here on a row."),
			layoutArrange("ui.HBox", ui.HBox, false),
			layoutSurface("ui.AspectRatio(4, 1, ui.Center(a))", own),
		),
		section("Properties and methods",
			api("AspectRatio Layout"),
		),
		section("Keyboard and accessibility",
			list("The box adds nothing for a screen reader. Give every picture in it a text, or an empty one if it is decoration."),
		),
		section("Related components", related("center", "box")),
	)
}

func scrollAreaPage() ui.Component {
	return component("ScrollArea",
		"A box of a fixed size that scrolls what does not fit in it.",
		section("Basic usage", scrollParts(imported(scrollCode, "ui"))...),
		scrollPlayground(),
		section("Sideways",
			example(
				ui.ScrollArea(scrollSample(1, 8)).Horizontal().Label("Orders of today"),
				`
ui.ScrollArea(orders).Horizontal().Label("Orders of today")`),
		),
		section("Both directions",
			example(
				ui.ScrollArea(scrollSample(12, 6)).Both().Label("Orders of the week").MaxHeight(ui.Px(160)),
				`
ui.ScrollArea(orders).Both().Label("Orders of the week").MaxHeight(ui.Px(160))`),
		),
		section("Properties and methods", api("ScrollArea ScrollEl")),
		section("Keyboard and accessibility",
			list(
				"The area takes focus and shows a ring; the arrows, Page Up, Page Down, Home and End scroll it, as the browser does.",
				"`Label` makes it a named region. Without it a screen reader has no name to say when it takes focus.",
			),
		),
		section("Related components", related("split-pane", "box")),
	)
}

func splitPanePage() ui.Component {
	return component("SplitPane",
		"Two panes side by side, and a bar the user drags to give one more room.",
		section("Basic usage", splitParts(imported(splitCode, "reactive", "ui"))...),
		splitPlayground(),
		splitSections(),
		section("Properties and methods", api("SplitPane SplitEl")),
		section("Keyboard and accessibility", splitKeys()),
		section("Related components", related("scroll-area", "box")),
	)
}
