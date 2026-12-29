//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/internal/num"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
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
		cardParts(),
		cardBound(),
		cardSections(),
		section("Properties and methods",
			api("Card CardEl",
				prop{"Layout", "Every property of `Box` is also there, on its page."},
			),
		),
		section("Events", events("CardEl")),
		section("Keyboard and accessibility",
			prose("A card is a plain block: it has no role and takes no focus. With `Href` it is a link and with `OnClick` a button, pressed with Enter or Space. The button of `Collapsible` has the title as its name and says if the card is open."),
		),
		section("Related components", related("box", "list", "key-values", "badge")),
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
		section("A point of state",
			example(
				ui.VBox(
					ui.HBox(ui.Badge("Running").Variant(ui.Success).Dot(), ui.Badge("Stopped").Variant(ui.Danger).Dot(), ui.Badge("Unknown").Dot()).Gap(8).Wrap(),
					ui.HBox(ui.Dot(ui.Success), ui.Text("File service").Bold(), ui.Text("running").Muted()).Gap(8).Align(ui.AlignCenter),
				).Gap(12).Attr("data-testid", "badge-dots"),
				imported(`
ui.Badge("Running").Variant(ui.Success).Dot()
ui.Badge("Stopped").Variant(ui.Danger).Dot()
ui.Badge("Unknown").Dot()

// The point alone, beside the words that say the state.
ui.HBox(ui.Dot(ui.Success), ui.Text("File service").Bold(), ui.Text("running").Muted()).
    Gap(8).Align(ui.AlignCenter)`, "ui")),
			prose("A point is not announced to a screen reader, and a color alone says nothing to who does not tell colors apart: write the state beside it."),
		),
		badgeSections(),
		section("Properties and methods",
			api("Badge BadgeEl Dot",
				prop{"Badge(text).Variant(v)", "A short status. Without a variant it is neutral."},
				prop{"Dot()", "A point of the color of the badge before its text."},
				prop{"Dot(v)", "The point alone, of the color of a variant; `\"\"` gives a neutral one."},
			),
		),
		section("Keyboard and accessibility",
			prose("A badge is text in the flow of the page. It takes no focus and is read where it stands. Its dot is not announced."),
		),
		section("Related components", related("chip", "alert", "avatar", "card")),
	)
}

func chipPage() ui.Component {
	kind := reactive.NewSignal("all")
	system := reactive.NewSignal(false)
	people := reactive.NewSignalFunc([]string{"Ana Lima", "Rui Costa", "Lia Prado"}, func(a, b []string) bool { return false })
	counts := map[string]int{"all": 27, "users": 14, "groups": 13, "computers": 0}
	return component("Chip",
		"A short label in a box of its own, which may carry an icon and a count, be pressed as a filter and be taken away.",
		section("Basic usage",
			example(
				ui.HBox(
					ui.Chip("Read and write").Variant(ui.Success).Icon(icons.Pencil()),
					ui.Chip("Read only").Variant(ui.Warning),
					ui.Chip("Domain Users").Icon(icons.Users()),
					ui.Chip("System"),
				).Gap(8).Wrap().Attr("data-testid", "chip-basic"),
				imported(`
ui.Chip("Read and write").Variant(ui.Success).Icon(icons.Pencil())
ui.Chip("Read only").Variant(ui.Warning)
ui.Chip("Domain Users").Icon(icons.Users())
ui.Chip("System").Attr("title", "It cannot be removed")`, "ui", "ui/icons")),
			prose("Use a `Badge` for a status said in one word or for a count on its own, and a chip for what has an icon, a count beside a name, or answers a press."),
		),
		section("Filters with a count",
			example(
				ui.VBox(
					ui.HBox(
						ui.Chip("All").Count(counts["all"]).Choice(kind, "all"),
						ui.Chip("Users").Count(counts["users"]).Choice(kind, "users"),
						ui.Chip("Groups").Count(counts["groups"]).Choice(kind, "groups"),
						ui.Chip("Computers").Count(counts["computers"]).Choice(kind, "computers"),
						ui.Chip("System objects").Selected(system),
					).Gap(8).Wrap(),
					ui.TextFunc(kind, func(k string) string { return "Showing: " + k }).Muted(),
				).Gap(12).Attr("data-testid", "chip-filters"),
				imported(`
kind := reactive.NewSignal("all")   // one of a few
system := reactive.NewSignal(false) // on or off

ui.HBox(
    ui.Chip("All").Count(27).Choice(kind, "all"),
    ui.Chip("Users").Count(14).Choice(kind, "users"),
    ui.Chip("Groups").Count(13).Choice(kind, "groups"),
    ui.Chip("Computers").Count(0).Choice(kind, "computers"),
    ui.Chip("System objects").Selected(system),
).Gap(8).Wrap()`, "reactive", "ui")),
			prose("Chips given the same value with `Choice` are a set of which one is picked: a press on another moves the choice, a press on the one picked leaves it. `Selected` is a chip that turns on and off by itself. `CountOf` takes a number that changes, such as how many rows each filter leaves."),
		),
		section("A chip that is taken away",
			example(
				ui.HBox(core.For(people, func(p string) string { return p }, func(p string) core.Component {
					return ui.Chip(p).OnRemove(func() {
						var rest []string
						for _, other := range people.Get() {
							if other != p {
								rest = append(rest, other)
							}
						}
						people.Set(rest)
					})
				})).Gap(8).Wrap().Attr("data-testid", "chip-remove"),
				imported(`
core.For(people, func(p string) string { return p }, func(p string) core.Component {
    return ui.Chip(p).OnRemove(func() { people.Set(without(people.Get(), p)) })
})`, "core", "ui")),
			prose("The chip does not remove itself: `OnRemove` is told, and the list the chips are drawn from is what changes."),
		),
		chipSections(),
		section("Properties and methods",
			api("Chip ChipEl",
				prop{"Variant(v)", "The tone of a status. Without one the chip is neutral."},
				prop{"Icon(icon)", "An icon before the label."},
				prop{"Count(n), CountOf(v)", "A number after the label, fixed or following a value."},
				prop{"Selected(on)", "A button that turns on and off."},
				prop{"Choice(value, id)", "One of a set: selected while `value` is `id`."},
				prop{"Disabled(v)", "A chip that is a button refuses a press while `v` is true."},
			),
		),
		section("Events",
			events("ChipEl",
				prop{"OnClick(fn)", "Makes the chip a button. With `Selected` or `Choice`, called after the value changed."},
				prop{"OnRemove(fn)", "Shows a button that takes the chip away, and is what it calls."},
			),
		),
		section("Keyboard and accessibility",
			prose("A chip that is pressed is a native button with `aria-pressed`, reached with Tab and pressed with Enter or Space; on a touch screen it answers on 44px around its center. The button that removes is named after the chip: \"Remove Ana Lima\"."),
		),
		section("Related components", related("badge", "multi-select", "switch")),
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
		avatarParts(),
		avatarSections(),
		section("Properties and methods",
			api("Avatar AvatarEl",
				prop{"Avatar(name).Size(s), Image(src)", "Initials on a color derived from the name, or a picture."},
			),
		),
		section("Keyboard and accessibility",
			prose("An avatar is an image named by the name given to it. It takes no focus."),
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
					ui.Alert(ui.Info, ui.VBox(ui.Text("Preparing report").Bold(), ui.Text("The download will start automatically.")).Gap(4)),
					ui.Alert(ui.Danger, ui.Text("The report could not be generated.")),
					ui.HBox(ui.Spinner("Loading"), ui.Text("Loading…").Muted()).Gap(10).Align(ui.AlignCenter),
				).Gap(10),
				imported(`
ui.Alert(ui.Info, ui.VBox(ui.Text("Preparing report").Bold(), ui.Text("The download will start automatically.")).Gap(4))
ui.Alert(ui.Danger, ui.Text("The report could not be generated."))
ui.Spinner("Loading")`, "ui")),
		),
		alertPlayground(),
		alertParts(),
		alertFollows(),
		alertSections(),
		section("Properties and methods",
			api("Alert AlertEl",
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
		spinnerSections(),
		section("Properties and methods", api("Spinner Widget")),
		section("Keyboard and accessibility",
			prose("A spinner has the role of a status, named by its argument. It takes no focus. It turns more slowly when the reader asked the system for less motion."),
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
		emptyStateSections(),
		section("Properties and methods", api("EmptyState Widget")),
		section("Keyboard and accessibility",
			prose("The title and the description are paragraphs; the actions are reached with Tab. An empty state is not announced when it appears."),
		),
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
		progressParts(),
		progressSections(),
		section("Properties and methods",
			api("ProgressBar ProgressEl",
				prop{"ProgressBar(value)", "Follows a `reactive.Value[int]` from 0 to `Max` (100 by default). With `nil` it shows that work is going on without saying how much."},
				prop{"Label(text)", "The accessible name: what is progressing."},
			),
		),
		section("Keyboard and accessibility",
			prose("The bar has the role of a progress bar, named by `Label`, with its value and maximum. Without a value it says none. It takes no focus."),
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
					ui.VBox(ui.Skeleton().Height(ui.Px(12)), ui.Skeleton().Height(ui.Px(12)).Width(ui.Pct(70))).Gap(8).Grow(1),
				).Gap(12).Align(ui.AlignCenter),
				imported(`
ui.HBox(
    ui.Skeleton().Width(ui.Px(44)).Height(ui.Px(44)).Circle(),
    ui.VBox(ui.Skeleton().Height(ui.Px(12)), ui.Skeleton().Height(ui.Px(12)).Width(ui.Pct(70))).Gap(8).Grow(1),
).Gap(12).Align(ui.AlignCenter)`, "ui")),
		),
		skeletonSections(),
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
		dividerSections(),
		section("Properties and methods", api("Divider Widget")),
		section("Keyboard and accessibility",
			prose("A divider is a horizontal rule, which assistive technology reads as a separator."),
		),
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
		accordionParts(),
		accordionSections(),
		section("Properties and methods",
			api("Accordion AccordionEl",
				prop{"Single()", "Opening a section closes the others."},
				prop{"Level(n)", "The heading level of the titles, so that they fit the outline of the page."},
				prop{"AccordionItem.Open", "The section starts open. Content is built each time a section opens, and removed when it closes."},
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
