//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/locale/ptbr"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

type buttonState struct {
	label, variant, size string
	icon, disabled       bool
	outlined             bool
	radius               string
}

func buttonPage() ui.Component {
	k := newKnobs()
	label := k.text("Label", "Save changes")
	variant := k.pick("Variant", "Default", "Primary", "Danger", "Success", "Warning", "Info", "Ghost")
	size := k.pick("Size", "Medium", "Small", "Large")
	icon := k.flag("Icon", false)
	disabled := k.flag("Disabled", false)
	outlined := k.flag("Outlined", false)
	k.only(variant, "Primary", "Danger", "Success", "Warning", "Info")
	radius := k.pick("Corner radius", "theme", "0", "99")
	busy := reactive.NewSignal(false)
	return component("Button",
		"A native button with variants, sizes, an optional icon and a disabled state that follows a signal. Use it for what the user presses to make something happen; a link is for going somewhere.",
		section("Basic usage",
			example(
				ui.Button("Save changes").Variant(ui.Primary).OnClick(func() { toasts.Success("Saved") }),
				`
import "github.com/soproui/sopro/ui"

ui.Button("Save changes").
    Variant(ui.Primary).
    OnClick(func() { toasts.Success("Saved") }) // toasts is a ui.NewToaster()`),
		),
		section("Playground",
			playground("button-demo", k,
				func() buttonState {
					return buttonState{label.Get(), variant.Get(), size.Get(), icon.Get(), disabled.Get(), outlined.Get(), radius.Get()}
				},
				func(s buttonState) ui.Component {
					b := ui.Button(s.label).OnClick(func() { toasts.Info("Clicked") })
					buttonLook(b, s.variant, s.size, s.radius)
					if s.outlined && s.variant != "Default" && s.variant != "Ghost" {
						b.Outlined()
					}
					if s.icon {
						b.Icon(icons.Plus())
					}
					if s.disabled {
						b.Disabled(reactive.NewSignal(true))
					}
					return b
				},
				func(s buttonState) string {
					return `ui.Button("` + s.label + `")` +
						buttonLookSource(s.variant, s.size, s.radius) +
						when(s.outlined && s.variant != "Default" && s.variant != "Ghost", ".Outlined()") +
						when(s.icon, ".Icon(icons.Plus())") +
						when(s.disabled, ".Disabled(saving)") +
						".\n    OnClick(save)"
				}),
		),
		buttonBare(),
		section("Icon buttons and state",
			example(
				ui.HBox(
					ui.Button("New customer").Variant(ui.Primary).Icon(icons.Plus()),
					ui.IconButton(icons.Trash()).Label("Delete"),
					ui.Button("Save").Disabled(busy),
					ui.Button("Toggle disabled").Variant(ui.Ghost).OnClick(func() { busy.Set(!busy.Get()) }),
				).Gap(8).Wrap().Align(ui.AlignCenter),
				`
ui.Button("New customer").Variant(ui.Primary).Icon(icons.Plus())
ui.IconButton(icons.Trash()).Label("Delete") // Label is the accessible name
ui.Button("Save").Disabled(busy)             // busy is a reactive.Value[bool]`),
			prose("An icon button has no text, so `Label` is required: it becomes the accessible name and the tooltip."),
		),
		buttonBusy(),
		buttonTones(),
		section("Outlined",
			example(
				ui.HBox(
					ui.Button("Schedule restart").Variant(ui.Primary),
					ui.Button("Restart now").Variant(ui.Danger).Outlined(),
					ui.Button("Details").Variant(ui.Primary).Outlined(),
				).Gap(8).Wrap().Align(ui.AlignCenter).Attr("data-testid", "button-outlined"),
				`
ui.Button("Schedule restart").Variant(ui.Primary)
ui.Button("Restart now").Variant(ui.Danger).Outlined()
ui.Button("Details").Variant(ui.Primary).Outlined()`),
			prose("An outlined button says its intent with a line and a text of its color. Put the action that destroys in it when a safer one is beside it, so that the safer one weighs more."),
		),
		buttonSections(),
		section("Properties and methods",
			api("Button IconButton ButtonEl",
				prop{"Outlined()", "The variant as a line and a text over the surface, instead of a filled shape. For `ui.Primary` and `ui.Danger`."},
				prop{"Variant(v)", "`ui.Primary` for the main action of a page, `ui.Danger` for what destroys something, `ui.Ghost` for actions that should not draw attention."},
				prop{"Size(s)", "`ui.Small` or `ui.Large`. The default follows the density of the theme."},
				prop{"Icon(icon)", "An icon before the label, from `ui/icons` or any component."},
				prop{"Disabled(v)", "Follows a `reactive.Value[bool]`, so a button can be disabled while a request is in flight."},
				prop{"Label(text)", "The accessible name. Required for `ui.IconButton`, which has no text."},
				prop{"Class, Attr", "Extra classes and attributes on the `<button>`."},
			),
		),
		section("Events",
			events("ButtonEl",
				prop{"OnClick(fn)", "Called on click, and on Enter and Space, as a native button is."},
			),
		),
		section("Keyboard and accessibility",
			list(
				"It is a native `button`: Tab reaches it, Enter and Space press it, and a disabled one is skipped.",
				"An icon beside the text is hidden from screen readers; the name is the text, or the one of `Label`.",
			),
		),
		section("Related components", related("icon-button", "confirm-dialog", "toaster", "spinner")),
	)
}

type product struct {
	ID    int
	Name  string
	Stock int
}

// dateInForm is the date picker beside the value its field holds.
func dateInForm() ui.Component {
	form := ui.NewForm()
	due := ui.NewField(form, "due", "2026-03-21")
	return section("A date in a form",
		example(
			ui.VBox(
				ui.DatePicker(due).Label("Due date").Locale(ptbr.Locale.Date).Min("2026-01-01"),
				ui.TextFunc(due, func(v string) string { return "Field value: " + v }).Muted().Attr("data-testid", "due-value"),
			).Gap(8).MaxWidth(ui.Px(260)),
			`
due := ui.NewField(form, "due", "2026-03-21") // always YYYY-MM-DD

ui.DatePicker(due).Label("Due date").Locale(ptbr.Locale.Date).Min("2026-01-01")`),
		prose("The date can be typed or picked in the calendar. Whatever the format shown, the field holds `YYYY-MM-DD`, which sorts and travels well. `DateEN` and `DatePT` are ready; a `DateLocale` of your own sets the names, the order of the parts and the first day of the week."),
	)
}

type account struct {
	ID                        int
	Name, Plan, City, Contact string
	Orders                    int
}

type gridState struct {
	layout, actions                                  string
	pinName, selection, detail, sortable, busy, rows bool
	striped, lines                                   bool
}
