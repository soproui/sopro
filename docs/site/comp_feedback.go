//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

// The pages of what answers the user: a message that goes away and a
// question that waits.

func toasterPage() ui.Component {
	return component("Toaster",
		"Short messages that appear over the page and go away on their own. An application has one, and anything in it can show a message.",
		section("Basic usage",
			example(
				ui.HBox(
					ui.Button("Success").Attr("data-testid", "toast-success").OnClick(func() { toasts.Success("Changes saved") }),
					ui.Button("Error").OnClick(func() { toasts.Error("Could not save the changes") }),
					ui.Button("Info").OnClick(func() { toasts.Info("A new version is available") }),
				).Gap(8).Wrap(),
				imported(`
var toasts = ui.NewToaster() // one for the application

core.Mount(root, ui.Box(App(), toasts.View())) // mounted once

ui.Button("Success").OnClick(func() { toasts.Success("Changes saved") })
ui.Button("Error").OnClick(func() { toasts.Error("Could not save the changes") })
ui.Button("Info").OnClick(func() { toasts.Info("A new version is available") })`, "core", "ui")),
			prose("A message stays for five seconds (`Duration` changes it) and can be dismissed. Do not put in a toast anything the user must read or act on."),
		),
		section("Kinds of message",
			example(toasterKinds(), `
toasts.Success("Invoice issued")
toasts.Info("The report is being prepared")
toasts.Show(ui.Warning, "The stock is running low")
toasts.Error("The payment was refused")`),
			prose("`Show` takes the variant. A warning and an error interrupt a screen reader; the others are announced when it is idle."),
		),
		section("A message that stays",
			example(toasterKept(), `
import "github.com/soproui/sopro/ui"

kept := ui.NewToaster()
kept.Duration = 0             // until dismissed
kept.CloseLabel = "Dispensar" // the name of the close button

core.Mount(root, ui.Box(App(), kept.View())) // View is where the messages appear

kept.Show(ui.Info, "Still here")
kept.Clear() // removes every message`),
			prose("`Duration` is in milliseconds; zero or less keeps the messages until they are dismissed. `Clear` removes all of them at once."),
		),
		feedbackPlayground(),
		section("Properties and methods", api("NewToaster Toaster",
			prop{"Duration", "How long a message stays, in milliseconds (default 5000); zero or less keeps it."},
			prop{"CloseLabel", "The accessible name of the dismiss button."},
		)),
		section("Keyboard and accessibility",
			list(
				"Each message has a button that dismisses it, reached with Tab.",
				"A message is not taken away while the pointer is over it or the focus is inside it.",
			),
		),
		section("Related components",
			prose("Short messages that go away on their own, and a dialog that asks before something irreversible."), related("confirm-dialog", "alert")),
	)
}

func confirmDialogPage() ui.Component {
	confirming := reactive.NewSignal(false)
	return component("ConfirmDialog",
		"A dialog that asks before something that cannot be undone.",
		section("Basic usage",
			example(
				ui.Box(
					ui.Button("Delete account").Variant(ui.Danger).OnClick(func() { confirming.Set(true) }),
					ui.ConfirmDialog(confirming, "Delete this account?", func() { toasts.Info("Deleted (not really)") },
						ui.Text("All of its data will be removed. This cannot be undone."),
					).Labels("Delete", "Keep").Danger(),
				),
				imported(`
confirming := reactive.NewSignal(false)

ui.Button("Delete account").Variant(ui.Danger).
    OnClick(func() { confirming.Set(true) })

ui.ConfirmDialog(confirming, "Delete this account?", remove, // remove is a func()
    ui.Text("All of its data will be removed. This cannot be undone."),
).Labels("Delete", "Keep").Danger()`, "reactive", "ui")),
			prose("Focus starts on the cancel button. Name the action in the confirm button: \"Delete\", not \"OK\"."),
		),
		section("A question that destroys nothing",
			example(confirmPlain(), `
ui.ConfirmDialog(open, "Send the invoices?", send,
    ui.Text("Twelve customers will receive an e-mail."),
).Labels("Send", "Not now")`),
			prose("Without `Danger` the confirming button is the primary one. Without `Labels` the two texts are those of the locale."),
		),
		section("What the question shows",
			example(confirmBody(), `
ui.ConfirmDialog(open, "Delete 3 products?", remove,
    ui.VBox(
        ui.Text("Keyboard, Mouse and Monitor will be removed."),
        ui.Alert(ui.Warning, ui.Text("Open orders keep a copy of them.")),
    ).Gap(12),
).Labels("Delete", "Keep").Danger()`),
		),
		confirmWait(),
		confirmTyped(),
		confirmTexts(),
		confirmPlayground(),
		section("Properties and methods", api("ConfirmDialog ConfirmEl")),
		section("Keyboard and accessibility",
			list(
				"The focus starts on the button that cancels, so Enter pressed by reflex destroys nothing.",
				"Escape and the backdrop cancel; the focus returns to where it was.",
			),
		),
		section("Related components", related("form-dialog", "toaster", "button")),
	)
}

// ---- Toaster ----

func toasterKinds() ui.Component {
	return ui.HBox(
		ui.Button("Issued").OnClick(func() { toasts.Success("Invoice issued") }),
		ui.Button("Preparing").OnClick(func() { toasts.Info("The report is being prepared") }),
		ui.Button("Low stock").OnClick(func() { toasts.Show(ui.Warning, "The stock is running low") }),
		ui.Button("Refused").OnClick(func() { toasts.Error("The payment was refused") }),
	).Gap(8).Wrap()
}

// toasterKept is a toaster of its own, whose messages stay. It is emptied
// when the page is left.
func toasterKept() ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		kept := ui.NewToaster()
		kept.Duration = 0
		kept.CloseLabel = "Dispensar"
		ctx.OnCleanup(kept.Clear)
		return ui.HBox(
			ui.Button("Show a message that stays").OnClick(func() { kept.Show(ui.Info, "Still here") }),
			ui.Button("Clear them").Variant(ui.Ghost).OnClick(func() { kept.Clear() }),
			kept.View(),
		).Gap(8).Wrap()
	})
}

// ---- ConfirmDialog ----

func confirmPlain() ui.Component {
	open := reactive.NewSignal(false)
	return overlayOpener("Send the invoices", open,
		ui.ConfirmDialog(open, "Send the invoices?", func() { toasts.Success("Sent (not really)") },
			ui.Text("Twelve customers will receive an e-mail."),
		).Labels("Send", "Not now"))
}

func confirmBody() ui.Component {
	open := reactive.NewSignal(false)
	return overlayOpener("Delete the products", open,
		ui.ConfirmDialog(open, "Delete 3 products?", func() { toasts.Info("Deleted (not really)") },
			ui.VBox(
				ui.Text("Keyboard, Mouse and Monitor will be removed."),
				ui.Alert(ui.Warning, ui.Text("Open orders keep a copy of them.")),
			).Gap(12),
		).Labels("Delete", "Keep").Danger())
}

type confirmPlayState struct {
	title         string
	danger, named bool
}

func confirmPlayground() ui.Component {
	open := reactive.NewSignal(false)
	k := newKnobs()
	title := k.text("Question", "Cancel the order?")
	danger := k.flag("Destructive", true)
	named := k.flag("Name the buttons", true)
	return section("Playground",
		playground("confirm-play", k,
			func() confirmPlayState { return confirmPlayState{title.Get(), danger.Get(), named.Get()} },
			func(s confirmPlayState) ui.Component {
				c := ui.ConfirmDialog(open, s.title, func() { toasts.Success("Confirmed") }, ui.Text("The customer will be told."))
				if s.named {
					c.Labels("Cancel the order", "Keep it")
				}
				if s.danger {
					c.Danger()
				}
				return overlayOpener("Ask", open, c)
			},
			func(s confirmPlayState) string {
				return `ui.ConfirmDialog(open, "` + s.title + `", confirmed, body)` +
					when(s.named, `.Labels("Cancel the order", "Keep it")`) + when(s.danger, ".Danger()")
			}),
	)
}
