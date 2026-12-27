//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/internal/num"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

// The pages of what shows status and identity.

func cardPage() ui.Component {
	return component("Card",
		"A surface with a border and padding, for what belongs together.",
		section("Basic usage",
			example(
				ui.Card(
					ui.Avatar("Ana Lima"),
					ui.VBox(ui.Text("Ana Lima").Bold(), ui.Text("ana@example.com").Muted()),
					ui.Spacer(),
					ui.Badge("active").Variant(ui.Success),
					ui.Badge("pro"),
				).Class("sopro-h").Gap(12).Align(ui.AlignCenter),
				imported(`
ui.Card(
    ui.Avatar("Ana Lima"),
    ui.VBox(ui.Text("Ana Lima").Bold(), ui.Text("ana@example.com").Muted()),
    ui.Spacer(),
    ui.Badge("active").Variant(ui.Success),
    ui.Badge("pro"),
).Class("sopro-h").Gap(12).Align(ui.AlignCenter)`, "ui")),
		),
		section("Properties and methods",
			api("Card",
				prop{"Layout", "What it returns: its methods are on the page of `Box`."},
			),
		),
		section("Related components", related("box", "badge", "avatar")),
	)
}

func badgePage() ui.Component {
	return component("Badge",
		"A small label for a status or a count.",
		section("Basic usage",
			example(
				ui.HBox(ui.Badge("active").Variant(ui.Success), ui.Badge("pro")).Gap(8),
				imported(`
ui.Badge("active").Variant(ui.Success)
ui.Badge("pro")`, "ui")),
		),
		section("Properties and methods",
			api("Badge Widget",
				prop{"Badge(text).Variant(v)", "A short status. Without a variant it is neutral."},
			),
		),
		section("Related components", related("alert", "avatar", "card")),
	)
}

func avatarPage() ui.Component {
	return component("Avatar",
		"A person, as a round mark with the initials of the name or a picture.",
		section("Basic usage",
			example(
				ui.HBox(ui.Avatar("Ana Lima"), ui.Avatar("Rui Costa").Size(ui.Large)).Gap(12).Align(ui.AlignCenter),
				imported(`
ui.Avatar("Ana Lima")
ui.Avatar("Rui Costa").Size(ui.Large)`, "ui")),
		),
		section("Properties and methods",
			api("Avatar AvatarEl",
				prop{"Avatar(name).Size(s), Image(src)", "Initials on a color derived from the name, or a picture."},
			),
		),
		section("Related components", related("badge", "card")),
	)
}

// alertPlayground is the playground of what takes a variant: an alert, a
// badge and a progress bar.
func alertPlayground() ui.Component {
	k := newKnobs()
	kind := k.pick("Variant", "Info", "Success", "Warning", "Danger")
	message := k.text("Message", "The report is being prepared.")
	value := k.pick("Progress", "40", "0", "75", "100")
	indeterminate := k.flag("Indeterminate progress", false)
	return section("Playground",
		playground("display-demo", k,
			func() displayState {
				return displayState{kind.Get(), message.Get(), value.Get(), indeterminate.Get()}
			},
			func(s displayState) ui.Component {
				var progress reactive.Value[int]
				if !s.indeterminate {
					n, _ := num.Atoi(s.value)
					progress = reactive.NewSignal(n)
				}
				return ui.VBox(
					ui.Alert(variant(s.variant), ui.Text(s.message)),
					ui.HBox(ui.Badge(s.variant).Variant(variant(s.variant)), ui.Badge("neutral")).Gap(8),
					ui.ProgressBar(progress).Label("Preparing the report"),
				).Gap(16)
			},
			func(s displayState) string {
				return lines(
					"ui.Alert(ui."+s.variant+`, ui.Text("`+s.message+`"))`,
					" ",
					`ui.Badge("`+s.variant+`").Variant(ui.`+s.variant+")",
					" ",
					when(s.indeterminate, `ui.ProgressBar(nil).Label("Preparing the report") // no value: indeterminate`),
					when(!s.indeterminate, `ui.ProgressBar(done).Label("Preparing the report")  // done is a reactive.Value[int], now `+s.value),
				)
			}),
	)
}

func alertPage() ui.Component {
	return component("Alert",
		"A message in the flow of the page, colored by what it says.",
		section("Basic usage",
			example(
				ui.VBox(
					ui.Alert(ui.Info, ui.Text("The report is being prepared.")),
					ui.Alert(ui.Danger, ui.Text("The report could not be generated.")),
					ui.HBox(ui.Spinner("Loading"), ui.Text("Loading…").Muted()).Gap(10).Align(ui.AlignCenter),
				).Gap(10),
				imported(`
ui.Alert(ui.Info, ui.Text("The report is being prepared."))
ui.Alert(ui.Danger, ui.Text("The report could not be generated."))
ui.Spinner("Loading")`, "ui")),
		),
		alertPlayground(),
		section("Properties and methods",
			api("Alert Widget",
				prop{"Alert(variant, children...)", "`ui.Info`, `ui.Success`, `ui.Warning` or `ui.Danger`. Warnings and errors are announced at once (`role=\"alert\"`); the others politely."},
			),
		),
		section("Keyboard and accessibility",
			prose("Danger and warning alerts use `role=\"alert\"` and interrupt a screen reader; the others use `role=\"status\"`. A spinner takes its accessible name as its argument."),
		),
		section("Related components",
			prose("Small pieces for showing status and identity: card, badge, avatar, alert, spinner, progress, skeleton, divider and empty state."), related("toaster", "badge", "spinner", "progress-bar")),
	)
}

func spinnerPage() ui.Component {
	return component("Spinner",
		"A sign that work is going on, when how much of it is left is not known.",
		section("Basic usage",
			example(
				ui.HBox(ui.Spinner("Loading"), ui.Text("Loading…").Muted()).Gap(10).Align(ui.AlignCenter),
				imported(`
ui.HBox(ui.Spinner("Loading"), ui.Text("Loading…").Muted()).
    Gap(10).Align(ui.AlignCenter)`, "ui")),
		),
		section("Properties and methods", api("Spinner Widget")),
		section("Keyboard and accessibility",
			prose("Danger and warning alerts use `role=\"alert\"` and interrupt a screen reader; the others use `role=\"status\"`. A spinner takes its accessible name as its argument."),
		),
		section("Related components", related("progress-bar", "skeleton", "alert")),
	)
}

func emptyStatePage() ui.Component {
	return component("EmptyState",
		"What a list or a page shows when it has nothing to show: a title, an explanation and what to do next.",
		section("Basic usage",
			example(
				ui.EmptyState("No invoices yet", "Invoices appear here after the first sale.", ui.Button("Create invoice").Variant(ui.Primary)),
				imported(`
ui.EmptyState("No invoices yet", "Invoices appear here after the first sale.",
    ui.Button("Create invoice").Variant(ui.Primary))`, "ui")),
		),
		section("Properties and methods", api("EmptyState")),
		section("Related components", related("center", "skeleton", "button")),
	)
}

func progressBarPage() ui.Component {
	progress := reactive.NewSignal(40)
	return component("ProgressBar",
		"A bar that fills as work advances, or that only says that work is going on.",
		section("Basic usage",
			example(
				ui.VBox(
					ui.ProgressBar(progress).Label("Importing customers"),
					ui.ProgressBar(nil).Label("Working"),
					ui.HBox(
						ui.Button("Advance").Size(ui.Small).OnClick(func() { progress.Set((progress.Get() + 20) % 120) }),
					),
				).Gap(12),
				imported(`
done := reactive.NewSignal(40)

ui.ProgressBar(done).Label("Importing customers") // 0 to 100, or Max(n)
ui.ProgressBar(nil).Label("Working")              // length not known

ui.Button("Advance").Size(ui.Small).
    OnClick(func() { done.Set((done.Get() + 20) % 120) })`, "reactive", "ui")),
			prose("Always give it a `Label`: it is what a screen reader announces with the value."),
		),
		section("Properties and methods",
			api("ProgressBar ProgressEl",
				prop{"ProgressBar(value)", "Follows a `reactive.Value[int]` from 0 to `Max` (100 by default). With `nil` it shows that work is going on without saying how much."},
				prop{"Label(text)", "The accessible name: what is progressing."},
			),
		),
		section("Related components", related("spinner", "skeleton", "alert")),
	)
}

func skeletonPage() ui.Component {
	return component("Skeleton",
		"A grey shape in the place of what is still loading.",
		section("Basic usage",
			example(
				ui.HBox(
					ui.Skeleton().Width(ui.Px(44)).Height(ui.Px(44)).Circle(),
					ui.Box(ui.SkeletonText(3)).Grow(1),
				).Gap(12).Align(ui.AlignCenter),
				imported(`
ui.HBox(
    ui.Skeleton().Width(ui.Px(44)).Height(ui.Px(44)).Circle(),
    ui.Box(ui.SkeletonText(3)).Grow(1),
).Gap(12).Align(ui.AlignCenter)`, "ui")),
		),
		section("Properties and methods",
			api("Skeleton SkeletonText SkeletonEl",
				prop{"Skeleton().Width, Height, Circle", "A placeholder with the shape of content that is loading. `SkeletonText(n)` is n lines."},
			),
		),
		section("Keyboard and accessibility",
			prose("A placeholder with the shape of what is loading. It is hidden from screen readers; announce the loading once, with `aria-busy` on the region or a labelled `Spinner`."),
		),
		section("Related components", related("spinner", "progress-bar", "empty-state")),
	)
}

func dividerPage() ui.Component {
	return component("Divider",
		"A horizontal line between two parts of a page.",
		section("Basic usage",
			example(
				ui.VBox(
					ui.Text("Billing"),
					ui.Divider(),
					ui.Text("Shipping"),
				).Gap(12),
				imported(`
ui.VBox(
    ui.Text("Billing"),
    ui.Divider(),
    ui.Text("Shipping"),
).Gap(12)`, "ui")),
		),
		section("Properties and methods", api("Divider")),
		section("Related components", related("stack", "card")),
	)
}

func accordionModelPage() ui.Component {
	return component("Accordion",
		"Sections that open and close under their headings, for content the user reads a part at a time.",
		section("Basic usage",
			example(
				ui.Accordion(
					ui.AccordionItem{Title: "Billing", Open: true, Content: func() ui.Component {
						return ui.Text("Invoices are issued on the first day of the month.")
					}},
					ui.AccordionItem{Title: "Shipping", Content: func() ui.Component {
						return ui.Text("Orders leave the warehouse within two working days.")
					}},
					ui.AccordionItem{Title: "Returns", Content: func() ui.Component {
						return ui.Text("A return can be requested up to thirty days after delivery.")
					}},
				).Single(),
				imported(`
billing := func() ui.Component {
    return ui.Text("Invoices are issued on the first day of the month.")
}
shipping := func() ui.Component {
    return ui.Text("Orders leave the warehouse within two working days.")
}
returns := func() ui.Component {
    return ui.Text("A return can be requested up to thirty days after delivery.")
}

ui.Accordion(
    ui.AccordionItem{Title: "Billing", Open: true, Content: billing},
    ui.AccordionItem{Title: "Shipping", Content: shipping},
    ui.AccordionItem{Title: "Returns", Content: returns},
).Single()`, "ui")),
		),
		accordionKnobs(),
		section("Properties and methods",
			api("Accordion AccordionEl",
				prop{"Single()", "Opening a section closes the others."},
				prop{"Level(n)", "The heading level of the titles, so that they fit the outline of the page."},
				prop{"AccordionItem.Open", "The section starts open. Content is built when a section is first opened."},
			),
		),
		section("Keyboard and accessibility",
			prose("Each title is a button inside a heading, so screen reader users find the sections by heading and toggle them with Enter or Space. `Level` sets the heading level; `Single` keeps one section open at a time. The content of a section is mounted only while it is open."),
		),
		section("Related components", related("tabs", "card")),
	)
}

// accordionKnobs is the playground of the accordion.
func accordionKnobs() ui.Component {
	k := newKnobs()
	single := k.flag("One section at a time", false)
	level := k.pick("Heading level", "3", "2", "4")
	item := func(title, text string, open bool) ui.AccordionItem {
		return ui.AccordionItem{Title: title, Open: open, Content: func() ui.Component { return ui.Text(text) }}
	}
	return section("Playground",
		playground("accordion-demo", k,
			func() accordionState { return accordionState{single.Get(), level.Get()} },
			func(s accordionState) ui.Component {
				n, _ := num.Atoi(s.level)
				a := ui.Accordion(
					item("Billing", "Invoices are issued on the first day of the month.", true),
					item("Shipping", "Orders leave the warehouse within two working days.", false),
					item("Returns", "A return can be requested up to thirty days after delivery.", false),
				).Level(n)
				if s.single {
					a.Single()
				}
				return a
			},
			func(s accordionState) string {
				return lines(
					"ui.Accordion(",
					`    ui.AccordionItem{Title: "Billing", Open: true, Content: billing},`,
					`    ui.AccordionItem{Title: "Shipping", Content: shipping},`,
					`    ui.AccordionItem{Title: "Returns", Content: returns},`,
					").Level("+s.level+")"+when(s.single, ".Single()"),
				)
			}),
	)
}
