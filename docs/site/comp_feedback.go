//go:build js && wasm

package main

import (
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
		feedbackPlayground(),
		section("Properties and methods", api("NewToaster Toaster")),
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
		section("Properties and methods", api("ConfirmDialog ConfirmEl")),
		section("Related components", related("toaster", "button")),
	)
}
