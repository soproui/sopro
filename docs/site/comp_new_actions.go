//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

func iconButtonPage() ui.Component {
	busy := reactive.NewSignal(false)
	starred := reactive.NewSignal(false)
	return component("IconButton", "A button that shows only an icon, with a name for who cannot see it.",
		section("Basic usage",
			example(
				ui.IconButton(icons.Pencil()).Label("Edit").OnClick(func() { toasts.Info("Edit") }),
				imported(`
ui.IconButton(icons.Pencil()).
    Label("Edit").
    OnClick(func() { toasts.Info("Edit") })`, "ui", "ui/icons")),
			prose("`Label` is the accessible name and the tooltip of the browser. Always give it."),
		),
		iconButtonPlayground(),
		section("Variants",
			prose("Only `ui.Primary`, `ui.Danger` and `ui.Ghost` change a button."),
			example(
				ui.HBox(
					ui.IconButton(icons.Pencil()).Label("Edit"),
					ui.IconButton(icons.Plus()).Label("Add").Variant(ui.Primary),
					ui.IconButton(icons.Trash()).Label("Delete").Variant(ui.Danger),
					ui.IconButton(icons.MoreVertical()).Label("More").Variant(ui.Ghost),
					ui.IconButton(icons.Plus()).Label("Add another").Variant(ui.Primary).Outlined(),
					ui.IconButton(icons.Trash()).Label("Remove").Variant(ui.Danger).Outlined(),
				).Gap(8).Wrap(),
				`
ui.IconButton(icons.Pencil()).Label("Edit")
ui.IconButton(icons.Plus()).Label("Add").Variant(ui.Primary)
ui.IconButton(icons.Trash()).Label("Delete").Variant(ui.Danger)
ui.IconButton(icons.MoreVertical()).Label("More").Variant(ui.Ghost)
ui.IconButton(icons.Plus()).Label("Add another").Variant(ui.Primary).Outlined()
ui.IconButton(icons.Trash()).Label("Remove").Variant(ui.Danger).Outlined()`),
		),
		section("Sizes and shape",
			example(
				ui.HBox(
					ui.IconButton(icons.Search()).Label("Search, small").Size(ui.Small),
					ui.IconButton(icons.Search()).Label("Search"),
					ui.IconButton(icons.Search()).Label("Search, large").Size(ui.Large),
					ui.IconButton(icons.Search()).Label("Search, round").BorderRadius(99),
					ui.IconButton(icons.Search()).Label("Search, square").BorderRadius(0),
				).Gap(8).Wrap().Align(ui.AlignCenter),
				`
ui.IconButton(icons.Search()).Label("Search, small").Size(ui.Small)
ui.IconButton(icons.Search()).Label("Search")
ui.IconButton(icons.Search()).Label("Search, large").Size(ui.Large)
ui.IconButton(icons.Search()).Label("Search, round").BorderRadius(99)
ui.IconButton(icons.Search()).Label("Search, square").BorderRadius(0)`),
		),
		section("Icon and state",
			prose("The icon can follow a signal. `Icon` puts one more before the one the button has, and the button widens to hold both."),
			example(
				ui.HBox(
					ui.IconButton(core.If(starred, icons.Check(), icons.Plus())).Label("Follow").
						OnClick(func() { starred.Set(!starred.Get()) }),
					ui.IconButton(icons.ChevronDown()).Icon(icons.Calendar()).Label("Choose a date"),
					ui.IconButton(icons.Download()).Label("Export").Disabled(busy),
					ui.Button("Toggle export").Variant(ui.Ghost).OnClick(func() { busy.Set(!busy.Get()) }),
				).Gap(8).Wrap().Align(ui.AlignCenter),
				`
ui.IconButton(core.If(followed, icons.Check(), icons.Plus())).Label("Follow").
    OnClick(func() { followed.Set(!followed.Get()) })
ui.IconButton(icons.ChevronDown()).Icon(icons.Calendar()).Label("Choose a date")
ui.IconButton(icons.Download()).Label("Export").Disabled(busy) // busy is a reactive.Value[bool]`),
		),
		section("In a row of a list",
			example(
				ui.HBox(
					ui.Text("Ana Lima"),
					ui.Spacer(),
					ui.IconButton(icons.Pencil()).Label("Edit Ana Lima").Variant(ui.Ghost).Size(ui.Small),
					ui.IconButton(icons.Trash()).Label("Delete Ana Lima").Variant(ui.Ghost).Size(ui.Small),
				).Gap(4).Align(ui.AlignCenter),
				`
ui.HBox(
    ui.Text(name),
    ui.Spacer(),
    ui.IconButton(icons.Pencil()).Label("Edit "+name).Variant(ui.Ghost).Size(ui.Small),
    ui.IconButton(icons.Trash()).Label("Delete "+name).Variant(ui.Ghost).Size(ui.Small),
).Gap(4).Align(ui.AlignCenter)`),
		),
		section("Classes, attributes and the element",
			example(
				iconButtonElement(ui.IconButton(icons.Copy()).Label("Copy the number").Class("doc-wide").Attr("data-action", "copy")),
				`
b := ui.IconButton(icons.Copy()).Label("Copy the number").
    Class("copy-number").
    Attr("data-action", "copy")
b.Element().Attr("aria-keyshortcuts", "Control+C")`),
		),
		section("Properties and methods", api("IconButton ButtonEl",
			prop{"Label(text)", "The accessible name and the tooltip. An icon button needs it."},
			prop{"Icon(icon)", "Puts an icon before what the button shows."},
		)),
		section("Events",
			events("ButtonEl",
				prop{"OnClick(fn)", "Called on click, and on Enter and Space, as a native button is."},
			),
		),
		section("Keyboard and accessibility",
			list(
				"It is a native `button`: Tab reaches it, Enter and Space press it, and a disabled one is skipped.",
				"The icon is hidden from screen readers; the name is the one of `Label`.",
				"The tooltip of `Label` is the one of the browser: it does not show on touch screens nor on keyboard focus.",
			),
		),
		section("Related components", related("button", "tooltip", "dropdown")),
	)
}

func iconButtonElement(b *ui.ButtonEl) ui.Component {
	b.Element().Attr("aria-keyshortcuts", "Control+C")
	return ui.HBox(b)
}

type iconButtonState struct {
	icon, variant, size, radius string
	outlined, disabled          bool
}

func iconButtonPlayground() ui.Component {
	k := newKnobs()
	icon := k.pick("Icon", "Pencil", "Trash", "Plus", "Search")
	variant := k.pick("Variant", "Default", "Primary", "Danger", "Ghost")
	size := k.pick("Size", "Medium", "Small", "Large")
	radius := k.pick("Corner radius", "theme", "0", "99")
	outlined := k.flag("Outlined", false)
	k.only(variant, "Primary", "Danger")
	disabled := k.flag("Disabled", false)
	drawn := map[string]func() core.Component{
		"Pencil": func() core.Component { return icons.Pencil() },
		"Trash":  func() core.Component { return icons.Trash() },
		"Plus":   func() core.Component { return icons.Plus() },
		"Search": func() core.Component { return icons.Search() },
	}
	return section("Playground",
		playground("icon-button-demo", k,
			func() iconButtonState {
				return iconButtonState{icon.Get(), variant.Get(), size.Get(), radius.Get(), outlined.Get(), disabled.Get()}
			},
			func(s iconButtonState) ui.Component {
				b := ui.IconButton(drawn[s.icon]()).Label(s.icon).OnClick(func() { toasts.Info("Clicked") })
				buttonLook(b, s.variant, s.size, s.radius)
				if s.outlined && (s.variant == "Primary" || s.variant == "Danger") {
					b.Outlined()
				}
				if s.disabled {
					b.Disabled(reactive.NewSignal(true))
				}
				return ui.HBox(b)
			},
			func(s iconButtonState) string {
				return "ui.IconButton(icons." + s.icon + "()).Label(\"" + s.icon + "\")" +
					buttonLookSource(s.variant, s.size, s.radius) +
					when(s.outlined && (s.variant == "Primary" || s.variant == "Danger"), ".Outlined()") +
					when(s.disabled, ".Disabled(saving)") +
					".\n    OnClick(run)"
			}),
	)
}

// buttonLook applies the variant, the size and the radius of a playground.
func buttonLook(b *ui.ButtonEl, variant, size, radius string) {
	switch variant {
	case "Primary":
		b.Variant(ui.Primary)
	case "Danger":
		b.Variant(ui.Danger)
	case "Ghost":
		b.Variant(ui.Ghost)
	}
	switch size {
	case "Small":
		b.Size(ui.Small)
	case "Large":
		b.Size(ui.Large)
	}
	if radius != "theme" {
		b.BorderRadius(layoutNumber(radius))
	}
}

func buttonLookSource(variant, size, radius string) string {
	return when(variant != "Default", ".Variant(ui."+variant+")") +
		when(size != "Medium", ".Size(ui."+size+")") +
		when(radius != "theme", ".BorderRadius("+radius+")")
}

// buttonSections is what a Button can be, one section each.
func buttonSections() ui.Component {
	saving := reactive.NewSignal(false)
	return sections(
		section("Variants",
			prose("`ui.Primary`, `ui.Danger` and `ui.Ghost` change a button. `ui.Success`, `ui.Warning` and `ui.Info` draw the default one."),
			example(
				ui.HBox(
					ui.Button("Default"),
					ui.Button("Primary").Variant(ui.Primary),
					ui.Button("Danger").Variant(ui.Danger),
					ui.Button("Ghost").Variant(ui.Ghost),
					ui.Button("Success").Variant(ui.Success),
				).Gap(8).Wrap(),
				`
ui.Button("Default")
ui.Button("Primary").Variant(ui.Primary)
ui.Button("Danger").Variant(ui.Danger)
ui.Button("Ghost").Variant(ui.Ghost)
ui.Button("Success").Variant(ui.Success) // looks like the default`),
		),
		section("Sizes and shape",
			example(
				ui.HBox(
					ui.Button("Small").Size(ui.Small),
					ui.Button("Medium"),
					ui.Button("Large").Size(ui.Large),
					ui.Button("Square").BorderRadius(0),
					ui.Button("Pill").BorderRadius(99),
				).Gap(8).Wrap().Align(ui.AlignCenter),
				`
ui.Button("Small").Size(ui.Small)
ui.Button("Medium")
ui.Button("Large").Size(ui.Large)
ui.Button("Square").BorderRadius(0)
ui.Button("Pill").BorderRadius(99)`),
		),
		section("While a request runs",
			prose("A button has no busy state of its own. A spinner as its icon and `Disabled` make one."),
			example(
				ui.HBox(
					ui.Button("Save order").Variant(ui.Primary).
						Icon(core.If(saving, ui.Spinner("Saving"), icons.Check())).
						Disabled(saving).
						OnClick(func() {
							saving.Set(true)
							dom.SetTimeout(1500, func() { saving.Set(false) })
						}),
				),
				`
saving := reactive.NewSignal(false)

ui.Button("Save order").Variant(ui.Primary).
    Icon(core.If(saving, ui.Spinner("Saving"), icons.Check())).
    Disabled(saving).
    OnClick(func() {
        saving.Set(true)
        dom.SetTimeout(1500, func() { saving.Set(false) })
    })`),
		),
		section("Full width and long text",
			prose("A button is as wide as its text, which does not wrap. In a column it is stretched; elsewhere the style of its element does it."),
			example(
				ui.VBox(
					ui.Button("Confirm the order").Variant(ui.Primary),
					ui.HBox(buttonFull(ui.Button("Full width"))),
				).Gap(8),
				`
ui.VBox(ui.Button("Confirm the order").Variant(ui.Primary)) // stretched by the column

b := ui.Button("Full width")
b.Element().Style("width", "100%")`),
		),
		section("Classes, attributes and the element",
			prose("`Label` changes the name a screen reader says, and adds a tooltip: keep the text of the button in it."),
			example(
				ui.HBox(
					ui.Button("Export").Label("Export the customers to a file").Class("doc-wide").Attr("data-action", "export"),
				),
				`
ui.Button("Export").
    Label("Export the customers to a file").
    Class("export").
    Attr("data-action", "export")`),
		),
	)
}

func buttonFull(b *ui.ButtonEl) ui.Component {
	b.Element().Style("width", "100%")
	return b
}
