//go:build js && wasm

package main

import (
	"strconv"
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/internal/num"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

// More capabilities of what shows status and identity, after the first
// example of each page.

// ---- Card ----

type cardState struct {
	direction, gap, padding string
}

func cardSections() ui.Component {
	k := newKnobs()
	direction := k.pick("Direction", "Column", "Row")
	gap := k.pick("Gap", "12", "4", "24")
	padding := k.pick("Padding", "theme", "0", "8", "32")
	stat := func(label, value string) ui.Component {
		return ui.Card(ui.Text(label).Muted(), ui.Text(value).Bold()).Gap(4)
	}
	return sections(
		section("Title, content and actions",
			example(
				ui.Card(
					ui.HBox(ui.Heading("Invoice 1042").Level(3), ui.Spacer(), ui.Badge("overdue").Variant(ui.Danger)).Gap(8).Align(ui.AlignCenter).Wrap(),
					ui.Text("Aurora Mills, due on the 12th.").Muted(),
					ui.Divider(),
					ui.HBox(
						ui.Spacer(),
						ui.Button("Remind").Size(ui.Small),
						ui.Button("Receive").Size(ui.Small).Variant(ui.Primary),
					).Gap(8).Wrap(),
				).Gap(12).MaxWidth(ui.Px(420)),
				imported(`
ui.Card(
    ui.HBox(ui.Heading("Invoice 1042").Level(3), ui.Spacer(), ui.Badge("overdue").Variant(ui.Danger)),
    ui.Text("Aurora Mills, due on the 12th.").Muted(),
    ui.Divider(),
    ui.HBox(ui.Spacer(), ui.Button("Remind"), ui.Button("Receive").Variant(ui.Primary)).Gap(8),
).Gap(12).MaxWidth(ui.Px(420))`, "ui")),
			prose("A card has no parts of its own for a header or a footer: they are rows inside it."),
		),
		section("Cards side by side",
			example(
				ui.Grid(stat("Open", "14"), stat("Overdue", "3"), stat("Paid", "128")).Columns(1).SM(ui.Columns(3)).Gap(12),
				imported(`
stat := func(label, value string) ui.Component {
    return ui.Card(ui.Text(label).Muted(), ui.Text(value).Bold()).Gap(4)
}

ui.Grid(stat("Open", "14"), stat("Overdue", "3"), stat("Paid", "128")).
    Columns(1).SM(ui.Columns(3)).Gap(12)`, "ui")),
		),
		section("Playground",
			playground("card-play", k,
				func() cardState { return cardState{direction.Get(), gap.Get(), padding.Get()} },
				func(s cardState) ui.Component {
					c := ui.Card(ui.Avatar("Ana Lima"), ui.Text("Ana Lima").Bold(), ui.Badge("active").Variant(ui.Success))
					if s.direction == "Row" {
						c.Class("sopro-h").Align(ui.AlignCenter).Wrap()
					}
					n, _ := num.Atoi(s.gap)
					c.Gap(n)
					if s.padding != "theme" {
						p, _ := num.Atoi(s.padding)
						c.Padding(p)
					}
					return c
				},
				func(s cardState) string {
					return lines(
						`ui.Card(ui.Avatar("Ana Lima"), name, status).`,
						when(s.direction == "Row", `    Class("sopro-h").Align(ui.AlignCenter).Wrap().`),
						`    Gap(`+s.gap+`)`+when(s.padding != "theme", ".Padding("+s.padding+")"),
					)
				}),
		),
	)
}

// ---- Badge ----

type badgeState struct {
	variant, text string
	dot           bool
}

func badgeVariant(name string) ui.Variant {
	switch name {
	case "Neutral":
		return ""
	case "Primary":
		return ui.Primary
	}
	return variant(name)
}

func badgeElement() ui.Component {
	b := ui.Badge("12").Variant(ui.Primary).Class("doc-wide").Attr("title", "Twelve unread")
	b.Element().Attr("data-count", "12")
	return b
}

func badgeSections() ui.Component {
	k := newKnobs()
	kind := k.pick("Variant", "Neutral", "Primary", "Success", "Warning", "Danger", "Info")
	text := k.text("Text", "Active")
	dot := k.flag("Dot", false)
	return sections(
		section("Variants",
			example(
				ui.HBox(ui.Badge("Draft"), ui.Badge("New").Variant(ui.Primary), ui.Badge("Paid").Variant(ui.Success),
					ui.Badge("Due").Variant(ui.Warning), ui.Badge("Overdue").Variant(ui.Danger), ui.Badge("Note").Variant(ui.Info)).Gap(8).Wrap(),
				imported(`
ui.Badge("Draft")
ui.Badge("New").Variant(ui.Primary)
ui.Badge("Paid").Variant(ui.Success)
ui.Badge("Due").Variant(ui.Warning)
ui.Badge("Overdue").Variant(ui.Danger)
ui.Badge("Note").Variant(ui.Info)`, "ui")),
		),
		section("Attributes, class, element and size",
			example(
				ui.HBox(badgeElement(), ui.Badge("large").Size(ui.Large), ui.Badge("small").Size(ui.Small)).Gap(8).Wrap(),
				imported(`
b := ui.Badge("12").Variant(ui.Primary).Class("doc-wide").Attr("title", "Twelve unread")
b.Element().Attr("data-count", "12")

ui.Badge("large").Size(ui.Large) // no rule in the default stylesheet
ui.Badge("small").Size(ui.Small) // no rule in the default stylesheet`, "ui")),
			prose("`Size` adds a class that the default stylesheet does not style: the three look alike unless a theme does."),
		),
		section("In a button and a title",
			example(
				ui.HBox(
					badgeCounterButton(),
					ui.HBox(ui.Heading("Orders").Level(3), ui.Badge("128")).Gap(8).Align(ui.AlignCenter),
				).Gap(16).Wrap().Align(ui.AlignCenter),
				imported(`
inbox := ui.Button("Inbox")
inbox.Element().Add(ui.Badge("3").Variant(ui.Primary))

ui.HBox(ui.Heading("Orders").Level(3), ui.Badge("128")).Gap(8)`, "ui")),
		),
		section("Playground",
			playground("badge-play", k,
				func() badgeState { return badgeState{kind.Get(), text.Get(), dot.Get()} },
				func(s badgeState) ui.Component {
					b := ui.Badge(s.text)
					if v := badgeVariant(s.variant); v != "" {
						b.Variant(v)
					}
					if s.dot {
						b.Dot()
					}
					return b
				},
				func(s badgeState) string {
					return "// the badge on screen\n" + `ui.Badge(` + strconv.Quote(s.text) + `)` + when(s.variant != "Neutral", ".Variant(ui."+s.variant+")") + when(s.dot, ".Dot()")
				}),
		),
	)
}

func badgeCounterButton() ui.Component {
	b := ui.Button("Inbox")
	b.Element().Add(ui.Badge("3").Variant(ui.Primary))
	return b
}

// ---- Chip ----

type chipState struct {
	variant, behaviour    string
	icon, count, disabled bool
}

func chipSections() ui.Component {
	total := reactive.NewSignal(3)
	pressed := reactive.NewSignal("Not pressed")
	k := newKnobs()
	kind := k.pick("Variant", "Neutral", "Primary", "Success", "Warning", "Danger", "Info")
	behaviour := k.pick("Behaviour", "Label only", "On and off", "Takes a click", "Removable")
	icon := k.flag("Icon", true)
	count := k.flag("Count", false)
	disabled := k.flag("Disabled", false)
	return sections(
		section("Every variant",
			example(
				ui.HBox(ui.Chip("Neutral"), ui.Chip("Primary").Variant(ui.Primary), ui.Chip("Success").Variant(ui.Success),
					ui.Chip("Warning").Variant(ui.Warning), ui.Chip("Danger").Variant(ui.Danger), ui.Chip("Info").Variant(ui.Info)).Gap(8).Wrap(),
				imported(`
ui.Chip("Neutral")
ui.Chip("Primary").Variant(ui.Primary)
ui.Chip("Success").Variant(ui.Success)
ui.Chip("Warning").Variant(ui.Warning)
ui.Chip("Danger").Variant(ui.Danger)
ui.Chip("Info").Variant(ui.Info)`, "ui")),
		),
		section("A count that changes, a click, disabled",
			example(
				ui.VBox(
					ui.HBox(
						ui.Chip("In the queue").CountOf(total).Class("doc-wide"),
						ui.Chip("Add one").Icon(icons.Plus()).OnClick(func() {
							total.Set(total.Get() + 1)
							pressed.Set("Pressed")
						}),
						ui.Chip("Locked").Icon(icons.Users()).OnClick(func() {}).Disabled(reactive.NewSignal(true)),
					).Gap(8).Wrap(),
					ui.TextValue[string](pressed).Muted(),
				).Gap(10),
				imported(`
ui.Chip("In the queue").CountOf(total).Class("doc-wide")
ui.Chip("Add one").Icon(icons.Plus()).OnClick(func() { total.Set(total.Get() + 1) })
ui.Chip("Locked").Icon(icons.Users()).OnClick(open).Disabled(reactive.NewSignal(true))`, "reactive", "ui", "ui/icons")),
		),
		section("Playground",
			playground("chip-play", k,
				func() chipState {
					return chipState{kind.Get(), behaviour.Get(), icon.Get(), count.Get(), disabled.Get()}
				},
				func(s chipState) ui.Component {
					c := ui.Chip("Domain users")
					if v := badgeVariant(s.variant); v != "" {
						c.Variant(v)
					}
					if s.icon {
						c.Icon(icons.Users())
					}
					if s.count {
						c.Count(14)
					}
					switch s.behaviour {
					case "On and off":
						c.Selected(reactive.NewSignal(false))
					case "Takes a click":
						c.OnClick(func() { toasts.Info("Clicked") })
					case "Removable":
						c.OnRemove(func() { toasts.Info("Remove it from your list") })
					}
					if s.disabled {
						c.Disabled(reactive.NewSignal(true))
					}
					return c
				},
				func(s chipState) string {
					return lines(
						`ui.Chip("Domain users")`+when(s.variant != "Neutral", ".Variant(ui."+s.variant+")")+
							when(s.icon, ".Icon(icons.Users())")+when(s.count, ".Count(14)")+
							when(s.behaviour == "On and off", ".Selected(on)")+
							when(s.behaviour == "Takes a click", ".OnClick(open)")+
							when(s.behaviour == "Removable", ".OnRemove(remove)")+
							when(s.disabled, ".Disabled(locked)"),
						when(s.disabled, "// Disabled acts on a chip that is a button"),
					)
				}),
		),
	)
}

// ---- Avatar ----

type avatarState struct {
	name, size string
	image      bool
}

func avatarSized(a *ui.AvatarEl, size string) *ui.AvatarEl {
	switch size {
	case "Small":
		a.Size(ui.Small)
	case "Large":
		a.Size(ui.Large)
	}
	return a
}

func avatarElement() ui.Component {
	a := ui.Avatar("Lia Prado").Class("doc-wide")
	a.Element().Attr("title", "Lia Prado")
	return a
}

func avatarSections() ui.Component {
	picture := dom.Href("/static/icon-192.png")
	k := newKnobs()
	name := k.text("Name", "Ana Maria Lima")
	size := k.pick("Size", "Default", "Small", "Large")
	image := k.flag("Picture", false)
	return sections(
		section("Sizes",
			example(
				ui.HBox(ui.Avatar("Ana Lima").Size(ui.Small), ui.Avatar("Ana Lima"), ui.Avatar("Ana Lima").Size(ui.Large)).Gap(12).Align(ui.AlignCenter),
				imported(`
ui.Avatar("Ana Lima").Size(ui.Small)
ui.Avatar("Ana Lima")
ui.Avatar("Ana Lima").Size(ui.Large)`, "ui")),
		),
		section("A picture, and what shows without it",
			example(
				ui.HBox(
					ui.Avatar("Sopro UI").Image(picture).Size(ui.Large),
					ui.Avatar("Rui Costa").Image("data:,").Size(ui.Large),
					avatarElement(),
				).Gap(12).Align(ui.AlignCenter),
				imported(`
ui.Avatar("Sopro UI").Image(dom.Href("/static/icon-192.png")).Size(ui.Large)
ui.Avatar("Rui Costa").Image("data:,").Size(ui.Large) // does not load: the initials stay

a := ui.Avatar("Lia Prado").Class("doc-wide")
a.Element().Attr("title", "Lia Prado")`, "dom", "ui")),
			prose("The initials are those of the first and the last word of the name."),
		),
		section("In a row",
			example(
				ui.HBox(ui.Avatar("Ana Lima"), ui.VBox(ui.Text("Ana Lima").Bold(), ui.Text("ana@example.com").Muted())).Gap(12).Align(ui.AlignCenter),
				imported(`
ui.HBox(
    ui.Avatar("Ana Lima"),
    ui.VBox(ui.Text("Ana Lima").Bold(), ui.Text("ana@example.com").Muted()),
).Gap(12).Align(ui.AlignCenter)`, "ui")),
		),
		section("Playground",
			playground("avatar-play", k,
				func() avatarState { return avatarState{name.Get(), size.Get(), image.Get()} },
				func(s avatarState) ui.Component {
					a := avatarSized(ui.Avatar(s.name), s.size)
					if s.image {
						a.Image(picture)
					}
					return a
				},
				func(s avatarState) string {
					return `ui.Avatar(` + strconv.Quote(s.name) + `)` + when(s.size != "Default", ".Size(ui."+s.size+")") + when(s.image, ".Image(picture)")
				}),
		),
	)
}

// ---- Alert ----

func alertElement() ui.Component {
	a := ui.Alert(ui.Info, ui.Text("Changes are saved every minute.")).Class("doc-wide").Attr("title", "Autosave")
	a.Element().Attr("data-topic", "autosave")
	return a
}

func alertSections() ui.Component {
	shown := reactive.NewSignal(true)
	return sections(
		section("Every variant",
			example(
				ui.VBox(
					ui.Alert(ui.Info, ui.Text("Information.")),
					ui.Alert(ui.Success, ui.Text("The order was saved.")),
					ui.Alert(ui.Warning, ui.Text("The stock is low.")),
					ui.Alert(ui.Danger, ui.Text("The payment failed.")),
				).Gap(8),
				imported(`
ui.Alert(ui.Info, ui.Text("Information."))
ui.Alert(ui.Success, ui.Text("The order was saved."))
ui.Alert(ui.Warning, ui.Text("The stock is low."))
ui.Alert(ui.Danger, ui.Text("The payment failed."))`, "ui")),
		),
		section("With a title and actions",
			example(
				ui.Alert(ui.Warning, ui.VBox(
					ui.Text("Your plan ends in three days").Bold(),
					ui.Text("Renew it to keep the reports."),
					ui.HBox(ui.Button("Renew").Size(ui.Small).Variant(ui.Primary), ui.Button("See plans").Size(ui.Small)).Gap(8).Wrap(),
				).Gap(8)),
				imported(`
ui.Alert(ui.Warning, ui.VBox(
    ui.Text("Your plan ends in three days").Bold(),
    ui.Text("Renew it to keep the reports."),
    ui.HBox(ui.Button("Renew").Variant(ui.Primary), ui.Button("See plans")).Gap(8),
).Gap(8))`, "ui")),
		),
		section("One that is dismissed",
			example(
				ui.VBox(
					core.Switch(shown, func(is bool) core.Component {
						if !is {
							return nil
						}
						return ui.Alert(ui.Success, ui.HBox(ui.Text("The import finished."), ui.Spacer(),
							ui.IconButton(icons.Close()).Label("Dismiss the message").Size(ui.Small).Variant(ui.Ghost).OnClick(func() { shown.Set(false) }),
						).Gap(8).Align(ui.AlignCenter))
					}),
					ui.HBox(ui.Button("Show it again").Size(ui.Small).OnClick(func() { shown.Set(true) })),
				).Gap(8),
				imported(`
core.Switch(shown, func(is bool) core.Component {
    if !is {
        return nil
    }
    return ui.Alert(ui.Success, ui.HBox(ui.Text("The import finished."), ui.Spacer(),
        ui.IconButton(icons.Close()).Label("Dismiss the message").OnClick(func() { shown.Set(false) })))
})`, "core", "ui", "ui/icons")),
			prose("An alert has no button of its own to close it: the application adds one."),
		),
		section("Attributes, class, element, variant and size",
			example(
				ui.VBox(
					alertElement(),
					ui.Alert(ui.Info, ui.Text("A second variant class.")).Variant(ui.Info),
					ui.Alert(ui.Info, ui.Text("Large changes nothing.")).Size(ui.Large),
				).Gap(8),
				imported(`
a := ui.Alert(ui.Info, ui.Text("Changes are saved every minute.")).Class("doc-wide").Attr("title", "Autosave")
a.Element().Attr("data-topic", "autosave")

ui.Alert(ui.Info, message).Variant(ui.Info) // the variant is already given to Alert
ui.Alert(ui.Info, message).Size(ui.Large)   // no rule in the default stylesheet`, "ui")),
		),
	)
}

// ---- Spinner ----

type spinnerState struct{ size, beside string }

func spinnerElement() ui.Component {
	s := ui.Spinner("Loading the report").Class("doc-wide").Attr("title", "Loading")
	s.Element().Attr("data-job", "report")
	return s
}

func spinnerSections() ui.Component {
	saving := reactive.NewSignal(false)
	k := newKnobs()
	size := k.pick("Size", "Default", "Small", "Large")
	beside := k.pick("Beside it", "Nothing", "Text")
	return sections(
		section("Sizes",
			example(
				ui.HBox(ui.Spinner("Loading, small").Size(ui.Small), ui.Spinner("Loading"), ui.Spinner("Loading, large").Size(ui.Large)).Gap(16).Align(ui.AlignCenter),
				imported(`
ui.Spinner("Loading, small").Size(ui.Small)
ui.Spinner("Loading")
ui.Spinner("Loading, large").Size(ui.Large)`, "ui")),
		),
		section("While something runs",
			example(
				ui.HBox(
					ui.Button("Save").Variant(ui.Primary).Disabled(saving).OnClick(func() {
						saving.Set(true)
						dom.SetTimeout(1500, func() { saving.Set(false) })
					}),
					core.Switch(saving, func(is bool) core.Component {
						if !is {
							return nil
						}
						return ui.Spinner("Saving").Size(ui.Small)
					}),
				).Gap(10).Align(ui.AlignCenter),
				imported(`
ui.Button("Save").Variant(ui.Primary).Disabled(saving).OnClick(save)

core.Switch(saving, func(is bool) core.Component {
    if !is {
        return nil
    }
    return ui.Spinner("Saving").Size(ui.Small)
})`, "core", "ui")),
		),
		section("Attributes, class, element and variant",
			example(
				ui.HBox(spinnerElement(), ui.Spinner("Checking").Variant(ui.Danger)).Gap(16),
				imported(`
s := ui.Spinner("Loading the report").Class("doc-wide").Attr("title", "Loading")
s.Element().Attr("data-job", "report")

ui.Spinner("Checking").Variant(ui.Danger) // no rule in the default stylesheet`, "ui")),
		),
		section("Playground",
			playground("spinner-play", k,
				func() spinnerState { return spinnerState{size.Get(), beside.Get()} },
				func(s spinnerState) ui.Component {
					w := ui.Spinner("Loading")
					switch s.size {
					case "Small":
						w.Size(ui.Small)
					case "Large":
						w.Size(ui.Large)
					}
					if s.beside == "Text" {
						return ui.HBox(w, ui.Text("Loading…").Muted()).Gap(10).Align(ui.AlignCenter)
					}
					return w
				},
				func(s spinnerState) string {
					w := `ui.Spinner("Loading")` + when(s.size != "Default", ".Size(ui."+s.size+")")
					if s.beside == "Text" {
						return "ui.HBox(" + w + `, ui.Text("Loading…").Muted()).Gap(10)`
					}
					return w
				}),
		),
	)
}

// ---- ProgressBar ----

type progressState struct {
	value, max          string
	indeterminate, text bool
}

func progressSections() ui.Component {
	files := reactive.NewSignal(3)
	k := newKnobs()
	value := k.pick("Value", "40", "0", "75", "100", "250")
	top := k.pick("Max", "100", "8", "250")
	indeterminate := k.flag("Indeterminate", false)
	text := k.flag("Text beside it", true)
	return sections(
		section("Another maximum, with the number",
			example(
				ui.VBox(
					ui.TextFunc(files, func(n int) string { return strconv.Itoa(n) + " of 8 files" }).Muted(),
					ui.ProgressBar(files).Max(8).Label("Files sent").Class("doc-wide"),
					ui.HBox(ui.Button("Send one more").Size(ui.Small).OnClick(func() { files.Set((files.Get() + 1) % 9) })),
				).Gap(8),
				imported(`
files := reactive.NewSignal(3)

ui.TextFunc(files, func(n int) string { return strconv.Itoa(n) + " of 8 files" })
ui.ProgressBar(files).Max(8).Label("Files sent").Class("doc-wide")`, "reactive", "ui")),
			prose("The bar writes no number of its own. A value outside the range is held at its end."),
		),
		section("Playground",
			playground("progress-play", k,
				func() progressState {
					return progressState{value.Get(), top.Get(), indeterminate.Get(), text.Get()}
				},
				func(s progressState) ui.Component {
					v, _ := num.Atoi(s.value)
					m, _ := num.Atoi(s.max)
					var done reactive.Value[int]
					if !s.indeterminate {
						done = reactive.NewSignal(v)
					}
					bar := ui.ProgressBar(done).Max(m).Label("Importing")
					if !s.text || s.indeterminate {
						return bar
					}
					return ui.VBox(ui.Text(strconv.Itoa(min(v, m))+" of "+s.max).Muted(), bar).Gap(8)
				},
				func(s progressState) string {
					if s.indeterminate {
						return `ui.ProgressBar(nil).Label("Importing")`
					}
					return lines(
						"done := reactive.NewSignal("+s.value+")",
						when(s.text, "ui.Text(amount)"),
						`ui.ProgressBar(done).Max(`+s.max+`).Label("Importing")`,
					)
				}),
		),
	)
}

// ---- Skeleton ----

type skeletonState struct {
	lines, shape string
}

func skeletonSections() ui.Component {
	loading := reactive.NewSignal(true)
	k := newKnobs()
	count := k.pick("Lines", "3", "1", "5")
	shape := k.pick("Beside the lines", "Circle", "Square", "Nothing")
	return sections(
		section("Shapes",
			example(
				ui.VBox(
					ui.Skeleton(),
					ui.Skeleton().Width(ui.Px(180)).Height(ui.Px(28)),
					ui.Skeleton().Width(ui.Px(48)).Height(ui.Px(48)).Circle(),
					ui.Skeleton().Height(ui.Px(96)).Class("doc-wide"),
				).Gap(10),
				imported(`
ui.Skeleton() // one line, as wide as there is room
ui.Skeleton().Width(ui.Px(180)).Height(ui.Px(28))
ui.Skeleton().Width(ui.Px(48)).Height(ui.Px(48)).Circle()
ui.Skeleton().Height(ui.Px(96)).Class("doc-wide")`, "ui")),
		),
		section("Loading, then the content",
			example(
				ui.VBox(
					core.Switch(loading, func(is bool) core.Component {
						if is {
							return ui.Card(ui.Skeleton().Width(ui.Px(140)), ui.SkeletonText(2)).Gap(10).Attr("aria-busy", "true")
						}
						return ui.Card(ui.Text("Aurora Mills").Bold(), ui.Text("Lisbon. 42 orders.").Muted()).Gap(10)
					}),
					ui.HBox(ui.Button("Load again or finish").Size(ui.Small).OnClick(func() { loading.Set(!loading.Get()) })),
				).Gap(10),
				imported(`
core.Switch(loading, func(is bool) core.Component {
    if is {
        return ui.Card(ui.Skeleton().Width(ui.Px(140)), ui.SkeletonText(2)).Attr("aria-busy", "true")
    }
    return ui.Card(ui.Text("Aurora Mills").Bold(), ui.Text("Lisbon. 42 orders.").Muted())
})`, "core", "ui")),
		),
		section("Playground",
			playground("skeleton-play", k,
				func() skeletonState { return skeletonState{count.Get(), shape.Get()} },
				func(s skeletonState) ui.Component {
					n, _ := num.Atoi(s.lines)
					text := ui.Box(ui.SkeletonText(n)).Grow(1)
					if s.shape == "Nothing" {
						return ui.HBox(text)
					}
					mark := ui.Skeleton().Width(ui.Px(44)).Height(ui.Px(44))
					if s.shape == "Circle" {
						mark.Circle()
					}
					return ui.HBox(mark, text).Gap(12).Align(ui.AlignCenter)
				},
				func(s skeletonState) string {
					if s.shape == "Nothing" {
						return "// lines of text alone\nui.SkeletonText(" + s.lines + ")"
					}
					return "ui.HBox(\n    ui.Skeleton().Width(ui.Px(44)).Height(ui.Px(44))" + when(s.shape == "Circle", ".Circle()") +
						",\n    ui.Box(ui.SkeletonText(" + s.lines + ")).Grow(1),\n).Gap(12)"
				}),
		),
	)
}

// ---- EmptyState ----

type emptyState struct {
	description bool
	actions     string
}

func emptyElement() ui.Component {
	e := ui.EmptyState("No results", "Try another word.").Class("doc-wide").Attr("data-kind", "search")
	e.Element().Attr("title", "Search")
	return e.Variant(ui.Info).Size(ui.Large)
}

func emptyStateSections() ui.Component {
	k := newKnobs()
	description := k.flag("Description", true)
	actions := k.pick("Actions", "One", "None", "Two")
	none := reactive.NewSignalFunc([]account{}, nil)
	return sections(
		section("Title alone, or two actions",
			example(
				ui.VBox(
					ui.EmptyState("Nothing to approve", ""),
					ui.EmptyState("No customers yet", "Add one, or bring them from a file.",
						ui.Button("New customer").Variant(ui.Primary), ui.Button("Import").Icon(icons.Download())),
				).Gap(12),
				imported(`
ui.EmptyState("Nothing to approve", "")

ui.EmptyState("No customers yet", "Add one, or bring them from a file.",
    ui.Button("New customer").Variant(ui.Primary),
    ui.Button("Import").Icon(icons.Download()))`, "ui", "ui/icons")),
		),
		section("In a list with no rows",
			example(
				ui.Table(none, tableKey,
					ui.Column[account]{Title: "Customer", Cell: func(a account) ui.Component { return ui.Text(a.Name) }},
				).Caption("A list with no customers").Empty(ui.EmptyState("No customers", "They appear here after the first sale.")),
				`
ui.Table(customers, key, columns...).
    Empty(ui.EmptyState("No customers", "They appear here after the first sale."))`),
		),
		section("Attributes, class and element",
			example(emptyElement(),
				imported(`
e := ui.EmptyState("No results", "Try another word.").Class("doc-wide").Attr("data-kind", "search")
e.Element().Attr("title", "Search")
e.Variant(ui.Info).Size(ui.Large) // no rule in the default stylesheet`, "ui")),
		),
		section("Playground",
			playground("empty-play", k,
				func() emptyState { return emptyState{description.Get(), actions.Get()} },
				func(s emptyState) ui.Component {
					text := ""
					if s.description {
						text = "Invoices appear here after the first sale."
					}
					var list []ui.Component
					if s.actions != "None" {
						list = append(list, ui.Button("Create invoice").Variant(ui.Primary))
					}
					if s.actions == "Two" {
						list = append(list, ui.Button("Import"))
					}
					return ui.EmptyState("No invoices yet", text, list...)
				},
				func(s emptyState) string {
					args := []string{`"No invoices yet"`, `""`}
					if s.description {
						args[1] = `"Invoices appear here after the first sale."`
					}
					if s.actions != "None" {
						args = append(args, `ui.Button("Create invoice").Variant(ui.Primary)`)
					}
					if s.actions == "Two" {
						args = append(args, `ui.Button("Import")`)
					}
					return "ui.EmptyState(\n    " + strings.Join(args, ",\n    ") + ",\n)"
				}),
		),
	)
}

// ---- Divider ----

func dividerElement() ui.Component {
	d := ui.Divider().Class("doc-wide").Attr("data-part", "totals")
	d.Element().Attr("title", "Totals")
	return d
}

func dividerSections() ui.Component {
	return sections(
		section("In a card and between actions",
			example(
				ui.Card(
					ui.HBox(ui.Text("Subtotal"), ui.Spacer(), ui.Text("120")),
					ui.HBox(ui.Text("Freight"), ui.Spacer(), ui.Text("15")),
					ui.Divider(),
					ui.HBox(ui.Text("Total").Bold(), ui.Spacer(), ui.Text("135").Bold()),
				).Gap(8).MaxWidth(ui.Px(280)),
				imported(`
ui.Card(
    ui.HBox(ui.Text("Subtotal"), ui.Spacer(), ui.Text("120")),
    ui.HBox(ui.Text("Freight"), ui.Spacer(), ui.Text("15")),
    ui.Divider(),
    ui.HBox(ui.Text("Total").Bold(), ui.Spacer(), ui.Text("135").Bold()),
).Gap(8)`, "ui")),
		),
		section("Attributes, class and element",
			example(
				ui.VBox(ui.Text("Above"), dividerElement(), ui.Text("Below"),
					ui.Divider().Variant(ui.Danger).Size(ui.Large), ui.Text("Variant and size change nothing")).Gap(8),
				imported(`
d := ui.Divider().Class("doc-wide").Attr("data-part", "totals")
d.Element().Attr("title", "Totals")

ui.Divider().Variant(ui.Danger).Size(ui.Large) // no rule in the default stylesheet`, "ui")),
		),
	)
}

// ---- Accordion ----

// accordionExample is an example whose sections are not among those of the
// first example of the page, with its code always in view.
func accordionExample(live ui.Component, src string) ui.Component {
	return ui.VBox(
		ui.Box(live).Class("doc-demo").Attr("data-testid", "accordion-more"),
		code(src),
	).Gap(8)
}

func accordionSections() ui.Component {
	built := reactive.NewSignal(0)
	return sections(
		section("Several open at once, with rich content",
			accordionExample(
				ui.Accordion(
					ui.AccordionItem{Title: "Customer", Open: true, Content: func() ui.Component {
						return ui.HBox(ui.Avatar("Ana Lima"), ui.Text("Ana Lima"), ui.Badge("active").Variant(ui.Success)).Gap(8).Align(ui.AlignCenter).Wrap()
					}},
					ui.AccordionItem{Title: "Actions", Open: true, Content: func() ui.Component {
						return ui.HBox(ui.Button("Send the invoice").Size(ui.Small)).Gap(8)
					}},
					ui.AccordionItem{Title: "History", Content: func() ui.Component {
						built.Set(built.Get() + 1)
						return ui.TextFunc(built, func(n int) string { return "Built " + strconv.Itoa(n) + " times" })
					}},
				).Level(3).Class("doc-wide"),
				`
ui.Accordion(
    ui.AccordionItem{Title: "Customer", Open: true, Content: customer},
    ui.AccordionItem{Title: "Actions", Open: true, Content: actions},
    ui.AccordionItem{Title: "History", Content: history}, // called each time it opens
).Level(3).Class("doc-wide")`),
		),
	)
}

// ---- LogView ----

type logState struct {
	levels, height, search string
}

func logLevels(name string) []ui.LogLevel {
	switch name {
	case "Errors":
		return []ui.LogLevel{ui.LogError}
	case "Warnings and errors":
		return []ui.LogLevel{ui.LogWarning, ui.LogError}
	}
	return nil
}

func logSample() *ui.Log {
	log := ui.NewLog(200)
	log.Add(
		ui.LogLine{Time: "08:00:01", Text: "Service started"},
		ui.LogLine{Time: "08:00:02", Text: "Cache is cold", Level: ui.LogDebug},
		ui.LogLine{Time: "08:00:09", Text: "Disk above 80 percent", Level: ui.LogWarning},
		ui.LogLine{Time: "08:00:15", Text: "Backup failed: no space left", Level: ui.LogError},
		ui.LogLine{Time: "08:00:20", Text: "Backup retried"},
	)
	return log
}

func logSections() ui.Component {
	small := ui.NewLog(5)
	n := 0
	add := func(count int) func() {
		return func() {
			batch := make([]ui.LogLine, count)
			for i := range batch {
				n++
				batch[i] = ui.LogLine{Time: "09:00", Text: "Line " + strconv.Itoa(n)}
			}
			small.Add(batch...)
		}
	}
	add(3)()
	follow := reactive.NewSignal(true)
	long := ui.NewLog(100)
	for i := range 40 {
		long.Add(ui.LogLine{Time: "10:00", Text: "Request " + strconv.Itoa(i+1) + " answered"})
	}
	sample := logSample()

	k := newKnobs()
	levels := k.pick("Levels", "All", "Errors", "Warnings and errors")
	height := k.pick("Height", "200", "120", "320")
	search := k.text("Search", "")
	return sections(
		section("The four levels",
			example(
				ui.LogView(logSample()).Label("Log with every level").Height(ui.Px(160)).Class("doc-wide"),
				`
log := ui.NewLog(200)
log.Add(
    ui.LogLine{Time: "08:00:01", Text: "Service started"}, // LogInfo
    ui.LogLine{Time: "08:00:02", Text: "Cache is cold", Level: ui.LogDebug},
    ui.LogLine{Time: "08:00:09", Text: "Disk above 80 percent", Level: ui.LogWarning},
    ui.LogLine{Time: "08:00:15", Text: "Backup failed: no space left", Level: ui.LogError},
)

ui.LogView(log).Label("Log with every level").Height(ui.Px(160)).Class("doc-wide")`),
		),
		section("Adding, keeping the last lines, clearing",
			example(
				ui.VBox(
					ui.HBox(
						ui.Button("Add a line").Size(ui.Small).OnClick(add(1)),
						ui.Button("Add three at once").Size(ui.Small).OnClick(add(3)),
						ui.Button("Clear the log").Size(ui.Small).Variant(ui.Ghost).OnClick(small.Clear),
					).Gap(8).Wrap(),
					ui.LogView(small).Label("Log of five lines").Height(ui.Px(140)),
				).Gap(8),
				`
log := ui.NewLog(5) // the last five lines

log.Add(ui.LogLine{Time: "09:00", Text: "Line 1"})
log.Add(batch...) // the screen is updated once
log.Clear()`),
		),
		section("Following the end",
			example(
				ui.VBox(
					ui.HBox(
						ui.Chip("Follow").Selected(follow),
						ui.Button("Add a line below").Size(ui.Small).OnClick(func() {
							long.Add(ui.LogLine{Time: "10:01", Text: "A new request"})
						}),
					).Gap(8).Wrap(),
					ui.LogView(long).Label("Log that follows").Height(ui.Px(160)).Follow(follow),
				).Gap(8),
				`
follow := reactive.NewSignal(true)

ui.Chip("Follow").Selected(follow)
ui.LogView(log).Follow(follow) // false once the reader scrolls up; true goes to the end`),
		),
		section("Playground",
			playground("log-play", k,
				func() logState { return logState{levels.Get(), height.Get(), search.Get()} },
				func(s logState) ui.Component {
					h, _ := num.Atoi(s.height)
					return ui.LogView(sample).Label("Log, to try").Height(ui.Px(h)).
						Search(reactive.NewSignal(s.search)).Levels(reactive.NewSignalFunc(logLevels(s.levels), nil))
				},
				func(s logState) string {
					names := map[string]string{"All": "nil", "Errors": "[]ui.LogLevel{ui.LogError}", "Warnings and errors": "[]ui.LogLevel{ui.LogWarning, ui.LogError}"}
					return lines(
						"search := reactive.NewSignal("+strconv.Quote(s.search)+")",
						"levels := reactive.NewSignalFunc[[]ui.LogLevel]("+names[s.levels]+", nil)",
						" ",
						"ui.LogView(log).Height(ui.Px("+s.height+")).",
						"    Search(search).",
						"    Levels(levels)",
					)
				}),
		),
	)
}
