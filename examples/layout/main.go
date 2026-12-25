//go:build js && wasm

// Command layout is the M1 demonstration: nested responsive containers, a
// keyed list whose rows keep their own state, a conditional region and an
// application-defined component, all built from the public API.
package main

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

type task struct {
	ID    int
	Title string
}

// metricCard is a component defined by the application.
func metricCard(label string, value reactive.Value[int]) ui.Component {
	return ui.VBox(
		ui.Text(label).Muted(),
		ui.TextValue(value).Class("metric"),
	).Gap(4).Padding(16).Class("card")
}

// taskRow has local state (done), so it is a core.Func: every mounted row
// gets its own signal, which survives reordering because the row is keyed.
func taskRow(t task, remove func(id int)) ui.Component {
	return core.Func(func(*core.Context) core.Component {
		done := reactive.NewSignal(false)
		return html.Li(
			ui.HBox(
				ui.Text(t.Title).Attr("data-testid", "title"),
				ui.Spacer(),
				ui.Button("Done").Attr("data-testid", "done").
					OnClick(func() { done.Set(!done.Get()) }),
				ui.Button("Remove").Attr("data-testid", "remove").
					OnClick(func() { remove(t.ID) }),
			).Gap(8).Align(ui.AlignCenter),
		).Attr("data-testid", "row").BindClass("done", done)
	})
}

func main() {
	root, ok := dom.Query("#app")
	if !ok {
		panic("layout: #app not found")
	}

	nextID := 4
	tasks := reactive.NewSignalFunc([]task{
		{1, "Write the spec"},
		{2, "Ship <b>less</b>"}, // must render as text, not markup
		{3, "Measure everything"},
	}, nil)
	showMetrics := reactive.NewSignal(true)
	clicks := reactive.NewSignal(0)
	diag := reactive.NewSignal("")

	total := reactive.NewComputed(nil, func() int { return len(tasks.Get()) }, tasks)

	// act wraps a handler so every action also refreshes the diagnostics.
	act := func(fn func()) func() {
		return func() {
			reactive.Batch(func() {
				fn()
				clicks.Set(clicks.Get() + 1)
			})
			diag.Set("callbacks=" + strconv.Itoa(dom.LiveCallbacks()))
		}
	}
	remove := func(id int) {
		act(func() {
			var kept []task
			for _, t := range tasks.Get() {
				if t.ID != id {
					kept = append(kept, t)
				}
			}
			tasks.Set(kept)
		})()
	}
	button := func(id, label string, fn func()) ui.Component {
		return ui.Button(label).Attr("data-testid", id).OnClick(act(fn))
	}

	app := ui.VBox(
		ui.Heading("Sopro layout").Level(1),
		ui.HBox(
			button("add", "Add", func() {
				tasks.Set(append(append([]task(nil), tasks.Get()...), task{nextID, "Task " + strconv.Itoa(nextID)}))
				nextID++
			}),
			button("reverse", "Reverse", func() {
				old := tasks.Get()
				next := make([]task, len(old))
				for i, t := range old {
					next[len(old)-1-i] = t
				}
				tasks.Set(next)
			}),
			button("rename", "Rename first", func() {
				next := append([]task(nil), tasks.Get()...)
				if len(next) > 0 {
					next[0].Title += "!"
					tasks.Set(next)
				}
			}),
			button("clear", "Clear", func() { tasks.Set(nil) }),
			button("toggle-metrics", "Toggle metrics", func() { showMetrics.Set(!showMetrics.Get()) }),
			ui.Spacer(),
			ui.TextValue(diag).Attr("data-testid", "diag"),
		).Gap(8).Align(ui.AlignCenter).Wrap().Attr("data-testid", "toolbar"),

		core.If(showMetrics,
			ui.Grid(
				metricCard("Tasks", total),
				metricCard("Actions", clicks),
				ui.Box(ui.Text("Spans two columns on large screens")).
					Padding(16).Class("card").LG(ui.Span(2)).Attr("data-testid", "wide"),
			).Columns(1).SM(ui.Columns(2)).LG(ui.Columns(4)).Gap(16).Attr("data-testid", "metrics"),
			ui.Text("Metrics hidden").Muted().Attr("data-testid", "metrics-hidden"),
		),

		html.Ul(
			core.For(tasks, func(t task) int { return t.ID }, func(t task) ui.Component {
				return taskRow(t, remove)
			}),
		).Attr("data-testid", "list"),
	).Gap(24).Padding(16).MaxWidth(ui.Px(960))

	core.Mount(root, app)
	diag.Set("callbacks=" + strconv.Itoa(dom.LiveCallbacks()))

	select {} // keep the program alive to receive events
}
