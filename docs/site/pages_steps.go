//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

func stepperPage() ui.Component {
	// A task in three steps; the second has something to check.
	current := reactive.NewSignal(0)
	account, address := ui.NewForm(), ui.NewForm()
	name := ui.NewField(account, "name", "", ui.Required[string]("A name is required"))
	city := ui.NewField(address, "city", "", ui.Required[string]("A city is required"))
	cityMissing := reactive.NewSignal(false)
	done := reactive.NewSignal("")
	next := func() {
		switch current.Get() {
		case 0:
			if !account.Validate() {
				return
			}
		case 1:
			ok := address.Validate()
			cityMissing.Set(!ok)
			if !ok {
				return
			}
		case 2:
			done.Set("Sent: " + name.Get() + ", " + city.Get())
			return
		}
		current.Set(current.Get() + 1)
	}
	back := func() {
		if at := current.Get(); at > 0 {
			current.Set(at - 1)
		}
	}
	first := reactive.NewComputed(nil, func() bool { return current.Get() == 0 }, current)
	nextLabel := reactive.NewComputed(nil, func() string {
		if current.Get() == 2 {
			return "Send"
		}
		return "Next"
	}, current)

	// One button whose text changes, so that it keeps the focus.
	nextButton := ui.Button("").Variant(ui.Primary).OnClick(next)
	nextButton.Element().Add(html.TextOf(nextLabel))

	steps := ui.Stepper(current,
		ui.Step{Title: "Account", Description: "Who you are", Content: func() ui.Component {
			return ui.Input(name).Label("Name").Required()
		}},
		ui.Step{Title: "Address", Description: "Where to deliver", Invalid: cityMissing, Content: func() ui.Component {
			return ui.Input(city).Label("City").Required()
		}},
		ui.Step{Title: "Review", Content: func() ui.Component {
			return ui.VBox(ui.Text("Name: "+name.Get()), ui.Text("City: "+city.Get())).Gap(4)
		}},
	).Label("Sign up")

	// A free one, in a column.
	at := reactive.NewSignal(1)
	free := ui.Stepper(at,
		ui.Step{Title: "Company", Content: func() ui.Component { return ui.Text("The data of the company.") }},
		ui.Step{Title: "Taxes", Description: "Rates and codes", Content: func() ui.Component { return ui.Text("The taxes that apply.") }},
		ui.Step{Title: "Users", Content: func() ui.Component { return ui.Text("Who has access.") }},
	).Free().Vertical().Label("Settings")

	return page("Stepper",
		"The steps of a task, numbered and in order, with the content of the current one.",
		section("A task in steps",
			example(
				ui.VBox(
					steps,
					ui.HBox(
						ui.Button("Back").Disabled(first).OnClick(back),
						nextButton,
						ui.TextValue[string](done).Muted().Attr("data-testid", "stepper-done"),
					).Gap(8).Align(ui.AlignCenter),
				).Gap(16).Attr("data-testid", "stepper-demo"),
				`
current := reactive.NewSignal(0)

ui.VBox(
    ui.Stepper(current,
        ui.Step{Title: "Account", Description: "Who you are", Content: accountForm},
        ui.Step{Title: "Address", Description: "Where to deliver", Content: addressForm, Invalid: addressWrong},
        ui.Step{Title: "Review", Content: summary},
    ).Label("Sign up"),
    ui.HBox(
        ui.Button("Back").OnClick(func() { current.Set(current.Get() - 1) }),
        ui.Button("Next").Variant(ui.Primary).OnClick(func() {
            if form.Validate() { // the application decides when to go on
                current.Set(current.Get() + 1)
            }
        }),
    ),
)`),
			prose("The stepper shows where the user is; the application moves it. `current` is a signal with the position of the step, and the buttons that change it are the application's, which is where a step is checked before the next one. Press Next with the field empty, then fill it in."),
			list(
				"The steps before the current one are marked as completed. The user goes back to a step already visited by clicking it, and cannot click one not reached yet.",
				"`Invalid` marks a step that has something to correct, wherever the user is.",
				"The content of a step is mounted when it becomes the current one and unmounted when it stops being it. What the user types stays in the signals of the application, as the review shows.",
				"In a narrow place only the current step shows its title.",
			),
		),
		section("Any order, in a column",
			example(
				ui.Box(free).Attr("data-testid", "stepper-free"),
				`
ui.Stepper(current, steps...).Free().Vertical().Label("Settings")`),
			prose("`Free` lets the user go to any step, for settings in parts that do not depend on one another. `Vertical` puts the steps in a column beside the content."),
			props("Stepper",
				prop{"ui.Stepper(current, steps...)", "The steps and the signal with the position of the current one, from zero."},
				prop{"Step.Title, Step.Description", "The title of the step and a line under it."},
				prop{"Step.Content", "A function that renders the step while it is the current one."},
				prop{"Step.Invalid", "A value that marks the step as having something to correct."},
				prop{"Free()", "Lets the user go to any step, in any order."},
				prop{"Vertical()", "Puts the steps in a column beside the content."},
				prop{"Label(text)", "The name of the list of steps for assistive technology."},
			),
		),
	)
}

func palettePage() ui.Component {
	open := reactive.NewSignal(false)
	last := reactive.NewSignal("Nothing run yet")
	run := func(what string) func() { return func() { last.Set("Ran: " + what) } }
	heard := reactive.NewSignal("No shortcut heard yet")

	palette := ui.CommandPalette(open, "Type a command or search",
		ui.Command{Label: "New customer", Group: "Customers", Icon: icons.Plus(), Keys: ui.ShortcutLabel("alt+c"), Run: run("New customer")},
		ui.Command{Label: "Import customers", Group: "Customers", Icon: icons.Users(), Keywords: "csv upload", Run: run("Import customers")},
		ui.Command{Label: "Go to orders", Group: "Navigation", Icon: icons.Wallet(), Keywords: "sales", Run: run("Go to orders")},
		ui.Command{Label: "Go to reports", Group: "Navigation", Icon: icons.Chart(), Run: run("Go to reports")},
		ui.Command{Label: "Open the calendar", Group: "Navigation", Icon: icons.Calendar(), Keywords: "agenda schedule", Run: run("Open the calendar")},
		ui.Command{Label: "Switch to the dark theme", Group: "Preferences", Icon: icons.Moon(), Keywords: "night colors", Run: run("Switch to the dark theme")},
		ui.Command{Label: "Sign out", Icon: icons.User(), Run: run("Sign out")},
	)

	return page("Command palette",
		"A dialog where the user types to find a command, and shortcuts heard anywhere in the page.",
		section("Command palette",
			example(
				ui.VBox(
					ui.HBox(
						ui.Button("Open the palette").Icon(icons.Search()).OnClick(func() { open.Set(true) }),
						ui.Text(ui.ShortcutLabel("mod+j")).Muted(),
					).Gap(12).Align(ui.AlignCenter),
					ui.TextValue[string](last).Muted().Attr("data-testid", "palette-ran"),
					palette,
					ui.Shortcut("mod+j", func() { open.Set(true) }),
				).Gap(12).Attr("data-testid", "palette-demo"),
				`
open := reactive.NewSignal(false)

ui.CommandPalette(open, "Type a command or search",
    ui.Command{Label: "New customer", Group: "Customers", Icon: icons.Plus(), Run: newCustomer},
    ui.Command{Label: "Go to orders", Group: "Navigation", Keywords: "sales", Run: goToOrders},
    ui.Command{Label: "Sign out", Run: signOut},
)
ui.Shortcut("mod+j", func() { open.Set(true) }) // Command+J on Apple devices, Ctrl+J on the others
ui.Button("Open the palette").OnClick(func() { open.Set(true) })`),
			prose("Every word typed has to be in the label, the group or the keywords of a command, whatever the case and the accents: `cust imp` finds \"Import customers\" and `sales` finds \"Go to orders\". The up and down arrows move over the results, Enter or a click runs one and Escape closes the dialog."),
			list(
				"A command runs after the palette closes, so it can open a dialog of its own or go to another page.",
				"Give the palette a button as well as a shortcut: a shortcut is not announced by anything on the screen, and a phone has no keyboard.",
				"At most fifty commands are shown at once; the user types to narrow them down.",
			),
			props("CommandPalette",
				prop{"ui.CommandPalette(open, label, commands...)", "The signal that shows it, the name and placeholder of its field, and the commands."},
				prop{"Command.Label, Command.Group", "The text of the command and the title it is listed under."},
				prop{"Command.Keywords", "Other words the command is found by."},
				prop{"Command.Icon, Command.Keys", "An icon before the label and the text of a shortcut after it."},
				prop{"Command.Detail", "A second line under the label, smaller: where the thing is, or a few words about it. Shown, not searched."},
				prop{"Command.Run", "What the command does, called after the palette closes."},
			),
		),
		section("Results that come from a search",
			prose("A palette can show what a function finds instead of looking in a fixed list: customers, orders, pages. `Source` hands it that function, which is asked for what to show at each thing typed, and with nothing typed when the palette opens."),
			code(`
ui.CommandPalette(open, "Search customers").Source(func(query string) []ui.Command {
    var found []ui.Command
    for _, c := range customers.Get() {
        if ui.ContainsFold(c.Name, query) {
            found = append(found, ui.Command{
                Label: c.Name, Detail: c.City, Group: "Customers",
                Run:   func() { app.Navigate("/customers/" + c.ID) },
            })
        }
    }
    return found
}, customers)`),
			list(
				"The commands are shown in the order they come, with a title above each run of the same group: the function decides what comes first.",
				"The signals given after the function are what the results depend on. When one of them changes while the palette is open, the function is asked again, for what is typed: this is how results that arrive later, from a server or from a file, get shown.",
				"The search of this tutor is made this way. Press Ctrl+K, Command+K on an Apple device, or the button at the top of the page: it looks in an index of the pages, their sections and their tables, a file asked for the first time the search opens.",
			),
			props("Source",
				prop{"Source(find, deps...)", "The function asked for what to show, and the signals its results depend on."},
			),
		),
		section("Shortcuts",
			example(
				ui.VBox(
					ui.TextValue[string](heard).Attr("data-testid", "shortcut-heard"),
					ui.Box(ui.Input(ui.NewField(ui.NewForm(), "note", "")).Label("A field, to try typing the same keys")).Width(ui.Px(360)),
					ui.Shortcut("alt+c", func() { heard.Set("Heard " + ui.ShortcutLabel("alt+c")) }),
					ui.Shortcut("g", func() { heard.Set("Heard G") }),
					ui.Shortcut("?", func() { heard.Set("Heard ?") }),
					ui.Shortcut("f2", func() { heard.Set("Heard F2") }),
					ui.Shortcut("mod+shift+e", func() { heard.Set("Heard " + ui.ShortcutLabel("mod+shift+e")) }),
				).Gap(12).Attr("data-testid", "shortcut-demo"),
				`
ui.Shortcut("g", goHome)              // a key alone: not heard while typing in a field
ui.Shortcut("?", showHelp)
ui.Shortcut("f2", rename)             // F1 to F12 are heard in a field too
ui.Shortcut("mod+shift+e", export)    // and so is anything with Ctrl or Command

ui.MenuItemKeys("Export", ui.ShortcutLabel("mod+shift+e")) // "⇧⌘E" or "Ctrl+Shift+E"`),
			prose("A `Shortcut` is a component that shows nothing: it listens while it is mounted, so the shortcuts of a page come and go with the page, and those of the whole application are placed beside its layout. Try G, ?, F2 and "+ui.ShortcutLabel("mod+shift+e")+" here, then again with the focus in the field."),
			list(
				"`mod` is Command on Apple devices and Ctrl on the others. `ShortcutLabel` writes the keys as the user reads them on the device.",
				"The browser's own action for the keys is canceled. Some combinations never reach a page, such as the ones that close a tab or open a window: choose others.",
				"On a Mac, Option with a letter writes another character, so a shortcut with `alt` and a letter is not heard there. Prefer `mod`.",
			),
			props("Shortcut",
				prop{"ui.Shortcut(keys, fn)", "Calls `fn` when the keys are pressed anywhere, while the component is mounted."},
				prop{"ui.ShortcutLabel(keys)", "The keys as text for this device, for a menu, a command or a tooltip."},
			),
		),
	)
}
