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
		section("Related components", related("source", "virtual", "chart")),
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

func sourcePage() ui.Component {
	answer := reactive.NewSignal("")
	return component("SourceView",
		"A text as it is written, such as a configuration file, to read, select and copy.",
		section("Basic usage",
			example(
				ui.SourceView(reactive.NewSignal(sourceSample)).Label("app.conf").Height(ui.Px(220)),
				`
config := reactive.NewSignal("")

ui.SourceView(config).Label("app.conf").Height(ui.Px(420))`),
			list(
				"The letters have one width and the lines are not wrapped: the box scrolls both ways.",
				"The button copies the whole text and says so for two seconds. Without a text it is disabled.",
				"The text follows its value. It is shown as it is: nothing in it is taken for HTML.",
				"There are no line numbers and no colors for the syntax.",
			),
		),
		section("When the copy fails",
			prose("A browser may refuse to copy. The component then does not say that it copied, and the application is told, to say it in its own way."),
			example(
				ui.VBox(
					ui.SourceView(reactive.NewSignal("sopro build -o dist ./app")).Label("Command to build").Height(ui.Px(64)).
						Class("doc-command").OnCopy(func(ok bool) {
						if ok {
							answer.Set("copied")
						} else {
							answer.Set("refused")
						}
					}),
					ui.Box(core.Switch(answer, func(a string) core.Component {
						switch a {
						case "copied":
							return said(tr0("The text was copied."))
						case "refused":
							return said(tr0("The text could not be copied. Select it and copy with the keyboard."))
						}
						return ui.Fragment()
					})).Attr("role", "status"),
				).Gap(8),
				`
ui.SourceView(command).Label("Command to build").Height(ui.Px(64)).
    Class("doc-command").
    OnCopy(func(ok bool) {
        if !ok {
            toasts.Error("The text could not be copied.")
        }
    })`),
		),
		section("Properties and methods",
			api("SourceView SourceViewEl"),
		),
		section("Keyboard and accessibility",
			list(
				"The text is a read-only control: Tab reaches it, the arrows move in it, and Ctrl+A or Command+A selects this text and nothing else of the page.",
				"`Label` is its name for a screen reader. The button and the word that says it copied come from the language of the components.",
			),
		),
		section("Related components", related("log", "textarea")),
	)
}

const sourceSample = `[server]
listen  = 0.0.0.0:8080
workers = 4

[storage]
path      = /var/lib/app
retention = 90 days
exclude   = *.tmp, *.bak, .cache, node_modules, .DS_Store, Thumbs.db, *.swp, *.partial, *.crdownload

[log]
level = info
file  = /var/log/app.log
`
