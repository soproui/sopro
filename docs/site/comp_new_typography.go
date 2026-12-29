//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func headingPage() ui.Component {
	return component("Heading", "Titles of a page and of its parts.",
		section("Basic usage",
			example(
				ui.Heading("Customers"),
				imported(`
ui.Heading("Customers") // a level 2 heading`, "ui")),
		),
		headingPlayground(),
		section("Levels",
			prose("`Level` sets the tag, from `h1` to `h6`, and the size that goes with it. A page has one level 1, its title, so it is not repeated here. Do not skip levels."),
			example(
				ui.VBox(
					ui.Heading("Level 2"),
					ui.Heading("Level 3").Level(3),
					ui.Heading("Level 4").Level(4),
					ui.Heading("Level 5").Level(5),
					ui.Heading("Level 6").Level(6),
				).Gap(8),
				`
ui.Heading("Customers").Level(1) // the title of the page
ui.Heading("Level 2")
ui.Heading("Level 3").Level(3)
ui.Heading("Level 4").Level(4)
ui.Heading("Level 5").Level(5)
ui.Heading("Level 6").Level(6)`),
		),
		headingSized(),
		headingFollows(),
		section("Weight and color",
			prose("A heading is already bold, so `Bold` changes nothing in it. `Muted` gives it the secondary text color, and `Caption` the size of a small text."),
			example(
				ui.VBox(
					ui.Heading("Invoices").Bold(),
					ui.Heading("Archived invoices").Muted(),
					ui.Heading("Under a value").Level(3).Caption(),
				).Gap(8),
				`
ui.Heading("Invoices").Bold()
ui.Heading("Archived invoices").Muted()
ui.Heading("Under a value").Level(3).Caption()`),
		),
		section("A title over its part",
			example(
				ui.VBox(
					ui.Heading("Billing address").Level(3),
					ui.Text("The address printed on the invoices.").Muted(),
				).Gap(4),
				`
ui.VBox(
    ui.Heading("Billing address").Level(3),
    ui.Text("The address printed on the invoices.").Muted(),
).Gap(4)`),
		),
		section("Long titles",
			example(
				ui.Box(ui.Heading("Purchase orders awaiting the approval of the financial department").Level(3)).MaxWidth(ui.Px(280)),
				`
ui.Heading("Purchase orders awaiting the approval of the financial department").Level(3)`),
		),
		section("Classes, attributes and the element",
			example(
				headingElement(ui.Heading("Payments").Level(3).Class("doc-wide").Attr("data-part", "payments")),
				`
h := ui.Heading("Payments").Level(3).
    Class("payments").
    Attr("data-part", "payments")
h.Element().Attr("tabindex", "-1") // so that code can move focus to it`),
		),
		section("Properties and methods", api("Heading HeadingOf Label",
			prop{"Level(n)", "The level of the heading, from 1 to 6. Any other number panics."},
		)),
		section("Keyboard and accessibility",
			list(
				"Screen reader users move through a page by its headings: give one to each part, one level under the part that holds it.",
				"A heading does not take focus.",
			),
		),
		section("Related components", related("text", "page-header", "card")),
	)
}

func headingElement(h *ui.Label) ui.Component {
	h.Element().Attr("tabindex", "-1")
	return h
}

type headingState struct {
	text, level string
	muted       bool
}

func headingPlayground() ui.Component {
	k := newKnobs()
	text := k.text("Text", "Customers")
	level := k.pick("Level", "2", "3", "4", "5", "6")
	muted := k.flag("Muted", false)
	return section("Playground",
		playground("heading-demo", k,
			func() headingState { return headingState{text.Get(), level.Get(), muted.Get()} },
			func(s headingState) ui.Component {
				n, _ := strconv.Atoi(s.level)
				h := ui.Heading(s.text).Level(n)
				if s.muted {
					h.Muted()
				}
				return h
			},
			func(s headingState) string {
				return `ui.Heading("` + s.text + `")` +
					when(s.level != "2", ".Level("+s.level+")") +
					when(s.muted, ".Muted()")
			}),
	)
}

func textPage() ui.Component {
	count := reactive.NewSignal(3)
	open := reactive.NewSignal(true)
	total := reactive.NewSignal(12850)
	return component("Text", "A piece of text, fixed or following a value.",
		section("Basic usage",
			example(
				ui.Text("128 orders this month"),
				imported(`
ui.Text("128 orders this month")`, "ui")),
		),
		textPlayground(),
		section("Weight and color",
			example(
				ui.VBox(
					ui.Text("Ana Lima"),
					ui.Text("Ana Lima").Bold(),
					ui.Text("ana@example.com").Muted(),
					ui.Text("Overdue").Bold().Muted(),
				).Gap(4),
				`
ui.Text("Ana Lima")
ui.Text("Ana Lima").Bold()
ui.Text("ana@example.com").Muted()
ui.Text("Overdue").Bold().Muted()`),
		),
		textCaption(),
		section("Following a value",
			prose("`TextValue` follows a signal of a string, a boolean or an integer: only the text changes."),
			example(
				ui.HBox(
					ui.Text("In the cart:"),
					ui.TextValue[int](count).Bold(),
					ui.Text("Open:"),
					ui.TextValue[bool](open).Bold(),
					ui.Button("Add one").OnClick(func() {
						count.Set(count.Get() + 1)
						open.Set(!open.Get())
					}),
				).Gap(8).Wrap().Align(ui.AlignCenter),
				`
count := reactive.NewSignal(3)
open := reactive.NewSignal(true)

ui.TextValue[int](count).Bold()
ui.TextValue[bool](open).Bold()`),
		),
		section("Your own format",
			prose("`TextFunc` takes a value of any type and the function that writes it."),
			example(
				ui.HBox(
					ui.TextFunc(total, func(cents int) string {
						return "Total: " + strconv.Itoa(cents/100) + "." + strconv.Itoa(100 + cents%100)[1:]
					}).Bold(),
					ui.Button("Add 9.90").OnClick(func() { total.Set(total.Get() + 990) }),
				).Gap(8).Wrap().Align(ui.AlignCenter),
				`
total := reactive.NewSignal(12850) // cents

ui.TextFunc(total, func(cents int) string {
    return "Total: " + strconv.Itoa(cents/100) + "." + strconv.Itoa(100 + cents%100)[1:]
}).Bold()`),
		),
		section("Long text",
			prose("Text wraps at the words. There is no method to cut it: the style of its element does."),
			example(
				ui.VBox(
					ui.Text("Delivery to the warehouse at the back of the building, on working days, from eight to five."),
					textCut(ui.Text("Delivery to the warehouse at the back of the building, on working days, from eight to five.")),
				).Gap(8).MaxWidth(ui.Px(240)),
				`
note := ui.Text(delivery)
note.Element().
    Style("display", "block").
    Style("overflow", "hidden").
    Style("text-overflow", "ellipsis").
    Style("white-space", "nowrap")`),
		),
		section("Classes, attributes and the element",
			prose("`Level` is of headings: on a text it does nothing."),
			example(
				ui.Text("Last access yesterday").Level(2).Size(2).Class("doc-wide").Attr("title", "Yesterday at 17:40"),
				`
ui.Text("Last access yesterday").
    Level(2). // ignored: this is not a heading
    Size(2).  // and so is this
    Class("last-access").
    Attr("title", "Yesterday at 17:40")`),
		),
		section("Properties and methods", api("Text TextValue TextFunc Label")),
		section("Keyboard and accessibility",
			list(
				"Text is a `span` with no role: a change of it is not announced. For a message that must be heard, use `Alert` or a toast.",
				"Do not say something by color or weight alone.",
			),
		),
		section("Related components", related("heading", "badge", "card")),
	)
}

func textCut(t *ui.Label) ui.Component {
	t.Element().
		Style("display", "block").
		Style("overflow", "hidden").
		Style("text-overflow", "ellipsis").
		Style("white-space", "nowrap")
	return t
}

type textState struct {
	text        string
	bold, muted bool
}

func textPlayground() ui.Component {
	k := newKnobs()
	text := k.text("Text", "128 orders this month")
	bold := k.flag("Bold", false)
	muted := k.flag("Muted", false)
	return section("Playground",
		playground("text-demo", k,
			func() textState { return textState{text.Get(), bold.Get(), muted.Get()} },
			func(s textState) ui.Component {
				t := ui.Text(s.text)
				if s.bold {
					t.Bold()
				}
				if s.muted {
					t.Muted()
				}
				return t
			},
			func(s textState) string {
				return `ui.Text("` + s.text + `")` + when(s.bold, ".Bold()") + when(s.muted, ".Muted()")
			}),
	)
}
