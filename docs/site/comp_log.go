//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func logPage() ui.Component {
	return component("LogView",
		"The last lines of a log: followed as they arrive, searched, filtered by level and copied.",
		section("Basic usage",
			example(logDemo(),
				`
log := ui.NewLog(5000) // the last 5000 lines
log.Add(ui.LogLine{Time: "08:00:01", Text: "Service started"})

ui.LogView(log).Label("Service log").Height(ui.Px(280))`),
			list(
				"Only the lines in view exist, so thousands cost what a screenful does. A long line is not wrapped: the box scrolls sideways.",
				"While the reader is at the end, the view follows the lines that arrive. Scrolled up, it stays, and a button leads back and counts the new lines.",
				"A line has a `Level`: `LogInfo`, `LogWarning`, `LogError` or `LogDebug`. It is written as text, not only as color.",
				"The lines come from the application, for instance with `ui.Every` and the client. Give `Add` at once the lines that arrived together.",
			),
		),
		section("Search, levels and following",
			code(`
form := ui.NewForm()
search := ui.NewField(form, "search", "")
errors := reactive.NewSignalFunc([]ui.LogLevel{ui.LogError}, nil)
follow := reactive.NewSignal(true)

ui.LogView(log).Search(search).Levels(errors).Follow(follow)`),
			prose("`Search` shows the lines that contain the text, whatever the case of its letters, and marks what was found. `Levels` shows the lines of the levels given, and all of them with an empty list. `Follow` is true while the view is at the end."),
		),
		logSections(),
		logWhole(),
		section("Properties and methods",
			api("LogView LogViewEl NewLog Log LogLine"),
		),
		section("Keyboard and accessibility",
			prose("The box of the lines takes the focus and scrolls with the arrows, Page Up, Page Down, Home and End. It has the role of a log with the reading out of new lines turned off, since it would not stop."),
		),
		section("Related components", related("virtual", "chart")),
	)
}

// logDemo adds a line now and then while the page is open.
func logDemo() ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		log := ui.NewLog(500)
		n := 0
		add := func() {
			n++
			line := ui.LogLine{Time: "08:" + strconv.Itoa(10+n/60%50) + ":" + strconv.Itoa(10+n%50), Text: "request " + strconv.Itoa(n) + " answered"}
			switch {
			case n%13 == 0:
				line.Text, line.Level = "request "+strconv.Itoa(n)+" failed", ui.LogError
			case n%7 == 0:
				line.Text, line.Level = "request "+strconv.Itoa(n)+" was slow", ui.LogWarning
			}
			log.Add(line)
		}
		for range 40 {
			add()
		}
		ui.Every(ctx.Scope(), 1500, add)
		form := ui.NewForm()
		search := ui.NewField(form, "search", "")
		errorsOnly := reactive.NewSignal(false)
		levels := reactive.NewComputedFunc(ctx.Scope(), func() []ui.LogLevel {
			if errorsOnly.Get() {
				return []ui.LogLevel{ui.LogError}
			}
			return nil
		}, nil, errorsOnly)
		return ui.VBox(
			ui.HBox(
				ui.Input(search).Label("Search the log"),
				ui.Chip("Errors").Selected(errorsOnly),
			).Gap(8).Wrap().Align(ui.AlignCenter),
			ui.LogView(log).Label("Example log").Height(ui.Px(240)).Search(search).Levels(levels),
		).Gap(8).Attr("data-testid", "log-demo")
	})
}
