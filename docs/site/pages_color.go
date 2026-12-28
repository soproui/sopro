//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func colorPage() ui.Component {
	color := reactive.NewSignal("#00726e")
	return component("ColorPicker",
		"A color chosen by eye, by its code or among a few that are offered. The color is a signal, and follows every movement.",
		section("Basic usage",
			example(
				core.Func(func(ctx *core.Context) ui.Component {
					text := reactive.NewComputed(ctx.Scope(), func() string { return ui.ReadableOn(color.Get()) }, color)
					return ui.HBox(
						ui.Box(ui.ColorPicker(color).Label("Brand color").
							Swatches("#00726e", "#1d4ed8", "#7c3aed", "#be185d", "#b91c1c", "#c2410c", "#15803d", "#334155")).
							Attr("data-testid", "color-demo"),
						ui.VBox(ui.Text("Order #1042").Bold(), html.Div(ui.Text("Ready for dispatch")).Class("doc-color-sample").Attr("data-testid", "color-status").
							BindStyle("background-color", color).BindStyle("color", text),
							html.Div(html.TextOf(color)).Class("doc-color-code").
								Attr("data-testid", "color-sample")).Gap(8).Padding(12),
					).Gap(20).Align(ui.AlignStart).Wrap()
				}),
				`
import (
    "github.com/soproui/sopro/html"
    "github.com/soproui/sopro/reactive"
    "github.com/soproui/sopro/ui"
)

brand := reactive.NewSignal("#00726e")

ui.ColorPicker(brand).Label("Brand color").
    Swatches("#00726e", "#1d4ed8", "#7c3aed", "#be185d")

// What is painted with it changes while one chooses.
text := reactive.NewComputed(scope, func() string { return ui.ReadableOn(brand.Get()) }, brand)
ui.VBox(ui.Text("Order #1042").Bold(),
    html.Div(ui.Text("Ready for dispatch")).
    BindStyle("background-color", brand).
    BindStyle("color", text),
    ui.TextValue[string](brand),
).Gap(8).Padding(12)`),
			list(
				"The area is how vivid the color is, from left to right, and how light, from bottom to top. The bar under it is the hue.",
				"Keyboard: the area takes the focus and the arrows move its mark, ten steps at a time with Shift; the bar of the hue is a range, with the keys of one.",
				"The field shows the code of the color and takes one typed or pasted, as `#rrggbb` or `#rgb`. What is not a color is left out.",
				"A gray has no hue, and black is not vivid: the picker remembers where the bar and the mark were, so that going through a gray does not lose the color one was making.",
			),
		),
		section("In a popover",
			prose("The picker is a panel. To open it from a button, put it in a `Popover`: the choice of colors at the top of this page is made this way, and sets the primary color of the theme while one looks."),
			code(`ui.Popover(icons.Drop(), ui.ColorPicker(brand)).Label("Brand color")

reactive.NewEffect(scope, func() {
    c := brand.Get()
    ui.SetTheme(ui.NewTheme().Primary(c).PrimaryForeground(ui.ReadableOn(c)))
}, brand)`),
			note(ui.Info, "`ReadableOn` gives black or white, the one that contrasts more with the color. It does not make a color readable that is not: a mid-tone under small text stays hard to read with either."),
		),
		colorSections(),
		section("Properties and methods",
			api("ColorPicker ColorPickerEl ParseColor FormatColor ReadableOn",
				prop{"ColorPicker(color)", "The signal that holds the color, as `#rrggbb`."},
				prop{"Label(text)", "The name of the picker for assistive technology."},
				prop{"Swatches(colors...)", "Colors to pick with one click, each as `#rrggbb`."},
				prop{"ParseColor(text)", "The red, green and blue of a color written as `#rrggbb` or `#rgb`, and whether it is one."},
				prop{"FormatColor(r, g, b)", "A color written as `#rrggbb`."},
				prop{"ReadableOn(background)", "The text color to use over a background: black or white."},
			),
		),
		colorKeys(),
		section("Related components", related("input", "combobox")),
	)
}
