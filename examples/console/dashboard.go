//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/chart"
	"github.com/soproui/sopro/ui/icons"
)

func status(name, value string, tone ui.Variant) ui.Component {
	return ui.Card(
		ui.HBox(ui.Dot(tone), ui.Text(name).Muted()).Gap(8).Align(ui.AlignCenter),
		ui.Heading(value).Level(2),
	).Gap(6).Attr(testID("status"))
}

func graph(name string, values *reactive.Signal[[]float64]) ui.Component {
	return ui.Card(
		ui.Heading(name).Level(2),
		chart.Line(chart.Of(name, values)).Area().Range(0, 100).Unit("%").Height(140).Label(name+" in the last minute"),
	).Gap(8)
}

// line is a row of a card: what it is about, its name and where.
func line(mark ui.Component, name, detail string) ui.Component {
	return ui.HBox(mark, ui.Text(name), ui.Spacer(), ui.Text(detail).Muted()).Gap(10).Align(ui.AlignCenter)
}

func person(name, detail string) ui.Component {
	return line(ui.Avatar(name).Size(ui.Small), name, detail)
}

func openFile(name, share string) ui.Component { return line(icons.File(), name, share) }

func dashboardPage() ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		// Made in the scope of the page: accounts outlives it, and a computed
		// without a scope would stay subscribed after each visit.
		total := reactive.NewComputed(ctx.Scope(), func() string { return itoa(len(accounts.Get())) }, accounts)
		return dashboard(total)
	})
}

func dashboard(total reactive.Value[string]) ui.Component {
	return ui.VBox(
		heading("Dashboard"),
		ui.Grid(
			status("Directory service", "Running", ui.Success),
			status("Free space", "18%", ui.Warning),
			ui.Card(ui.HBox(ui.Dot(ui.Info), ui.Text("Accounts").Muted()).Gap(8).Align(ui.AlignCenter),
				core.Switch(total, func(n string) ui.Component { return ui.Heading(n).Level(2) })).Gap(6).Attr(testID("accounts")),
			status("Updates", "2 pending", ui.Danger),
		).Columns(1).SM(ui.Columns(2)).LG(ui.Columns(4)).Gap(16),
		ui.Accordion(
			ui.AccordionItem{Title: "Volume data is almost full", Content: func() ui.Component {
				return ui.VBox(ui.Text("82% used. Remove old snapshots or add a disk."),
					ui.Button("Open the shares").Size(ui.Small).OnClick(func() { navigate("/shares") })).Gap(8)
			}},
			ui.AccordionItem{Title: "Two updates are waiting", Content: func() ui.Component {
				return ui.Text("Schedule a restart in the server screen.")
			}},
		),
		ui.Grid(graph("Processor", processor), graph("Memory", memory), graph("Network", network)).
			Columns(1).LG(ui.Columns(3)).Gap(16),
		ui.Grid(
			ui.Card(ui.Heading("People on the network").Level(2), person("Ana Lima", "RECEPTION-01"), person("Carla Dias", "DESIGN-02")).Gap(10),
			ui.Card(ui.Heading("Open files").Level(2), openFile("budget.xlsx", "Accounting"), openFile("plan.pdf", "Projects"), openFile("stock.ods", "Warehouse")).Gap(10),
		).Columns(1).MD(ui.Columns(2)).Gap(16),
	).Gap(20)
}
