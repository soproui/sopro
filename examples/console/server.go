//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

func serverPage() ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		sc := ctx.Scope()
		ctx.OnCleanup(func() { restarting.Set(false) })
		form := ui.NewForm()
		search := ui.NewField(form, "search", "")
		follow := reactive.NewSignal(true)
		warnings := reactive.NewSignal(false)
		errors := reactive.NewSignal(false)
		levels := reactive.NewComputedFunc(sc, func() []ui.LogLevel {
			var out []ui.LogLevel
			if warnings.Get() {
				out = append(out, ui.LogWarning)
			}
			if errors.Get() {
				out = append(out, ui.LogError)
			}
			return out
		}, nil, warnings, errors)
		used := reactive.NewSignal(82)

		service := func(name, detail string, tone ui.Variant) ui.Component {
			return ui.Card(
				ui.HBox(ui.Dot(tone), ui.Text(name).Bold()).Gap(8).Align(ui.AlignCenter),
				ui.Text(detail).Muted(),
			).Gap(6)
		}
		return ui.VBox(
			heading("Server",
				ui.Button("Schedule restart…").Variant(ui.Primary).Icon(icons.Calendar()).
					OnClick(func() { toasts.Success("Restart scheduled for tonight at 23:00") }),
				ui.Button("Restart now…").Outlined().Variant(ui.Danger).Attr(testID("restart")).
					OnClick(func() { restarting.Set(true) }),
			),
			ui.Alert(ui.Warning, ui.Text("The support license ends in 12 days.")),
			ui.Grid(
				service("Directory", "Running for 41 days", ui.Success),
				service("File sharing", "7 sessions", ui.Success),
				service("Name resolution", "Running", ui.Success),
				service("Updates", "Repository unreachable", ui.Danger),
			).Columns(1).SM(ui.Columns(2)).LG(ui.Columns(4)).Gap(16),
			ui.Card(
				ui.Heading("Volume data").Level(2),
				ui.ProgressBar(used).Label("Space used in the volume data"),
				ui.Text("82% of 2 TB used").Muted(),
			).Gap(8),
			ui.Heading("Service log").Level(2),
			ui.HBox(
				ui.Input(search).Label("Search the log"),
				ui.Chip("Warnings").Selected(warnings),
				ui.Chip("Errors").Selected(errors),
				ui.Chip("Follow").Selected(follow),
				ui.Button("Run check").Size(ui.Small).Attr(testID("check")).OnClick(func() { logEvents(40) }),
			).Gap(8).Wrap().Align(ui.AlignEnd),
			ui.LogView(serverLog).Label("Service log").Height(ui.Px(360)).Search(search).Levels(levels).Follow(follow),
			ui.ConfirmDialog(restarting, "Restart the server now?", func() {
				serverLog.Add(ui.LogLine{Time: stamp(), Text: "system: restart requested by Sam Reyes", Level: ui.LogWarning})
				toasts.Info("The server is restarting")
			}, ui.Text("Seven people have files open. What they did not save is lost.")).
				Labels("Restart now", "Cancel").Danger(),
		).Gap(16)
	})
}
