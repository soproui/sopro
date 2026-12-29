//go:build js && wasm

package main

import (
	"math"
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/internal/num"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/chart"
)

// The pages of each kind of chart and of the pager. The page of Chart is the
// overview; each of these shows everything one kind can do.

var chartMonths = []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun"}

func chartMoney(v float64) string { return "R$ " + strconv.Itoa(int(v)) }

// chartWide puts two charts side by side where there is room.
func chartWide(children ...ui.Component) ui.Component {
	return ui.Grid(children...).Columns(1).MD(ui.Columns(2)).Gap(24)
}

type lineChartState struct {
	area, ranged, two, named bool
	height, unit             string
}

func lineChartPlayground() ui.Component {
	k := newKnobs()
	area := k.flag("Area", false)
	ranged := k.flag("Fixed range", false)
	two := k.flag("Two series", true)
	named := k.flag("Names along the bottom", true)
	height := k.pick("Height", "200", "120", "300")
	unit := k.pick("Unit", "none", "%", "MB")
	return section("Playground",
		playground("line-chart-play", k,
			func() lineChartState {
				return lineChartState{area.Get(), ranged.Get(), two.Get(), named.Get(), height.Get(), unit.Get()}
			},
			func(s lineChartState) ui.Component {
				series := []chart.Series{chart.Fixed("Orders", 31, 40, 28, 51, 42, 63)}
				if s.two {
					series = append(series, chart.Fixed("Returns", 8, 12, 9, 14, 11, 10))
				}
				h, _ := num.Atoi(s.height)
				c := chart.Line(series...).Label("Orders by month").Height(h)
				if s.named {
					c.Labels(chartMonths...)
				}
				if s.area {
					c.Area()
				}
				if s.ranged {
					c.Range(0, 100)
				}
				if s.unit != "none" {
					c.Unit(" " + s.unit)
				}
				return c
			},
			func(s lineChartState) string {
				return lines(
					`chart.Line(`,
					`    chart.Fixed("Orders", 31, 40, 28, 51, 42, 63),`,
					when(s.two, `    chart.Fixed("Returns", 8, 12, 9, 14, 11, 10),`),
					`).Label("Orders by month").`,
					when(s.named, `    Labels("Jan", "Feb", "Mar", "Apr", "May", "Jun").`),
					when(s.area, `    Area().`),
					when(s.ranged, `    Range(0, 100).`),
					when(s.unit != "none", `    Unit(" `+s.unit+`").`),
					`    Height(`+s.height+`)`,
				)
			}),
	)
}

// lineChartLive is a line that receives a reading each second.
func lineChartLive() ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		load := reactive.NewSignalFunc([]float64{}, nil)
		r := &reading{5, 40, 5, 95}
		read := func() { chart.Push(load, r.next(), 30) }
		for range 30 {
			read()
		}
		ui.Every(ctx.Scope(), 1000, read)
		return chart.Line(chart.Of("Processor", load)).Label("Processor use now").Range(0, 100).Unit("%").Area().Height(160)
	})
}

func lineChartPage() ui.Component {
	many := make([]float64, 30)
	days := make([]string, 30)
	for i := range many {
		many[i] = float64(20 + (i*17)%31)
		days[i] = "Day " + strconv.Itoa(i+1)
	}
	names := reactive.NewSignalFunc([]string{"Jan", "Feb", "Mar"}, nil)
	return component("LineChart", "Lines and areas of values over a sequence.",
		section("Basic usage",
			example(
				chart.Line(chart.Fixed("Orders", 31, 40, 28, 51, 42, 63)).Label("Orders by month").Labels(chartMonths...),
				imported(`
chart.Line(chart.Fixed("Orders", 31, 40, 28, 51, 42, 63)).
    Label("Orders by month").
    Labels("Jan", "Feb", "Mar", "Apr", "May", "Jun")`, "ui/chart")),
		),
		section("Several series",
			example(
				chart.Line(
					chart.Fixed("2025", 24, 30, 22, 38, 35, 47),
					chart.Fixed("2026", 31, 40, 28, 51, 42, 63),
				).Label("Orders by year").Labels(chartMonths...),
				imported(`
chart.Line(
    chart.Fixed("2025", 24, 30, 22, 38, 35, 47),
    chart.Fixed("2026", 31, 40, 28, 51, 42, 63),
).Label("Orders by year").Labels("Jan", "Feb", "Mar", "Apr", "May", "Jun")`, "ui/chart")),
			prose("With more than one series the names are written above the chart. Pointing at a name leaves the others faded. The colors repeat after the sixth series."),
		),
		section("Area",
			example(
				chart.Line(chart.Fixed("Revenue", 120, 180, 150, 210, 190, 260)).Label("Revenue").Labels(chartMonths...).Area(),
				imported(`
chart.Line(chart.Fixed("Revenue", 120, 180, 150, 210, 190, 260)).
    Label("Revenue").
    Labels("Jan", "Feb", "Mar", "Apr", "May", "Jun").
    Area() // fills the space under each line`, "ui/chart")),
		),
		section("Values that follow a signal",
			example(lineChartLive(),
				imported(`
load := reactive.NewSignalFunc([]float64{}, nil)

ui.Every(ctx.Scope(), 1000, func() {
    chart.Push(load, readProcessor(), 30) // keeps the last 30 readings
})

chart.Line(chart.Of("Processor", load)).
    Label("Processor use now").
    Range(0, 100).Unit("%").Area().Height(160)`, "reactive", "ui", "ui/chart")),
			prose("`chart.Fixed` is a series that never changes. `chart.Of` follows a signal, and `chart.Push` adds a value and drops the oldest beyond what is kept."),
		),
		section("Scale and how values are written",
			example(
				chartWide(
					chart.Line(chart.Fixed("Uptime", 99, 97, 100, 98, 99, 100)).Label("Uptime").Labels(chartMonths...).Range(90, 100).Unit("%"),
					chart.Line(chart.Fixed("Sales", 1200, 1800, 1500, 2100, 1900, 2600)).Label("Sales").Labels(chartMonths...).Format(chartMoney),
				),
				imported(`
chart.Line(uptime).Label("Uptime").Range(90, 100).Unit("%")

money := func(v float64) string { return "R$ " + strconv.Itoa(int(v)) }
chart.Line(sales).Label("Sales").Format(money)

chart.Line(load).AtLeast(10) // the scale reaches 10 even when every value is lower
chart.Line(load.Color("var(--sopro-danger)")).Window(30) // room for 30 points`, "ui/chart")),
			prose("Without `Range` the scale starts at zero, or below it for negative values, and ends at a round number. `Format` takes the place of `Unit`."),
		),
		section("Names along the bottom",
			example(
				chartWide(
					chart.Line(chart.Fixed("Visits", many...)).Label("Visits by day").Labels(days...),
					ui.VBox(
						chart.Line(chart.Fixed("Visits", 14, 22, 18)).Label("Visits by month").LabelsOf(names),
						ui.HBox(
							ui.Button("Months").Size(ui.Small).OnClick(func() { names.Set([]string{"Jan", "Feb", "Mar"}) }),
							ui.Button("Weeks").Size(ui.Small).OnClick(func() { names.Set([]string{"W1", "W2", "W3"}) }),
						).Gap(8),
					).Gap(8),
				),
				imported(`
chart.Line(visits).Label("Visits by day").Labels(days...) // 30 names, six are written

names := reactive.NewSignalFunc([]string{"Jan", "Feb", "Mar"}, nil)
chart.Line(months).Label("Visits by month").LabelsOf(names)

ui.Button("Weeks").OnClick(func() { names.Set([]string{"W1", "W2", "W3"}) })`, "reactive", "ui", "ui/chart")),
		),
		section("Height and class",
			example(
				chart.Line(chart.Fixed("Orders", 31, 40, 28, 51, 42, 63)).Label("Orders, a low chart").Height(100).Class("doc-wide"),
				imported(`
chart.Line(orders).Label("Orders, a low chart").
    Height(100). // of the area of the values, in pixels; the width is the room given
    Class("doc-wide")`, "ui/chart")),
		),
		section("Missing values",
			example(
				chart.Line(chart.Fixed("Readings", 12, 18, math.NaN(), 24, 20, 28)).Label("Readings with one missing").Labels(chartMonths...),
				imported(`
chart.Line(chart.Fixed("Readings", 12, 18, math.NaN(), 24, 20, 28)).
    Label("Readings with one missing")`, "ui/chart")),
			prose("A value that is not a number is not drawn and is written as a dash when pointed at. The line goes straight from the point before it to the point after it."),
		),
		section("What is for bars only",
			example(
				chartWide(
					chart.Line(chart.Fixed("A", 3, 5, 4), chart.Fixed("B", 2, 3, 6)).Label("A line ignores the options of bars").Stacked().Horizontal().Height(140),
					chart.Bar(chart.Fixed("A", 3, 5, 4), chart.Fixed("B", 2, 3, 6)).Label("The same values as bars").Stacked().Horizontal().Height(140),
				),
				imported(`
chart.Line(a, b).Stacked().Horizontal() // no effect on lines
chart.Bar(a, b).Stacked().Horizontal()  // stacked bars on their side`, "ui/chart")),
		),
		lineChartPlayground(),
		section("Properties and methods",
			api("Line El"),
			api("Of Fixed Push Series"),
			api("Every"),
		),
		section("Keyboard and accessibility",
			prose("The chart takes the focus. The arrows, Home and End show the values of one point and Escape hides them. A screen reader is told the `Label` and, for each series, its last, lowest and highest value."),
		),
		section("Related components", related("chart", "bar-chart", "spark-chart", "pie-chart", "radar-chart")),
	)
}

type barChartState struct {
	across, stacked, two, named bool
	height, unit                string
}

func barChartPlayground() ui.Component {
	k := newKnobs()
	across := k.flag("Horizontal", false)
	stacked := k.flag("Stacked", false)
	two := k.flag("Two series", true)
	named := k.flag("Names", true)
	height := k.pick("Height", "200", "140", "300")
	unit := k.pick("Unit", "none", "%", "k")
	return section("Playground",
		playground("bar-chart-play", k,
			func() barChartState {
				return barChartState{across.Get(), stacked.Get(), two.Get(), named.Get(), height.Get(), unit.Get()}
			},
			func(s barChartState) ui.Component {
				series := []chart.Series{chart.Fixed("Paid", 30, 45, 38, 52)}
				if s.two {
					series = append(series, chart.Fixed("Open", 12, 8, 20, 6))
				}
				h, _ := num.Atoi(s.height)
				c := chart.Bar(series...).Label("Invoices by quarter").Height(h)
				if s.named {
					c.Labels("Q1", "Q2", "Q3", "Q4")
				}
				if s.across {
					c.Horizontal()
				}
				if s.stacked {
					c.Stacked()
				}
				if s.unit != "none" {
					c.Unit(" " + s.unit)
				}
				return c
			},
			func(s barChartState) string {
				return lines(
					`chart.Bar(`,
					`    chart.Fixed("Paid", 30, 45, 38, 52),`,
					when(s.two, `    chart.Fixed("Open", 12, 8, 20, 6),`),
					`).Label("Invoices by quarter").`,
					when(s.named, `    Labels("Q1", "Q2", "Q3", "Q4").`),
					when(s.across, `    Horizontal().`),
					when(s.stacked, `    Stacked().`),
					when(s.unit != "none", `    Unit(" `+s.unit+`").`),
					`    Height(`+s.height+`)`,
				)
			}),
	)
}

// barChartLive follows a signal that a button changes.
func barChartLive() ui.Component {
	stock := reactive.NewSignalFunc([]float64{14, 32, 21, 9}, nil)
	names := reactive.NewSignalFunc([]string{"North", "South", "East", "West"}, nil)
	step := 0
	return ui.VBox(
		chart.Bar(chart.Of("Stock", stock)).Label("Stock by warehouse").LabelsOf(names).Height(160),
		ui.HBox(
			ui.Button("Receive goods").Size(ui.Small).OnClick(func() {
				next := append([]float64(nil), stock.Get()...)
				next[step%len(next)] += 10
				step++
				stock.Set(next)
			}),
			ui.Button("Add a reading").Size(ui.Small).OnClick(func() {
				chart.Push(stock, 18, 4)
			}),
		).Gap(8).Wrap(),
	).Gap(8)
}

func barChartPage() ui.Component {
	return component("BarChart", "Bars, side by side or stacked, standing or lying.",
		section("Basic usage",
			example(
				chart.Bar(chart.Fixed("Orders", 42, 28, 17, 33)).Label("Orders by quarter").Labels("Q1", "Q2", "Q3", "Q4"),
				imported(`
chart.Bar(chart.Fixed("Orders", 42, 28, 17, 33)).
    Label("Orders by quarter").
    Labels("Q1", "Q2", "Q3", "Q4")`, "ui/chart")),
		),
		section("Side by side and stacked",
			example(
				chartWide(
					chart.Bar(chart.Fixed("2025", 120, 180, 150), chart.Fixed("2026", 160, 170, 220)).Label("Revenue side by side").Labels("Q1", "Q2", "Q3"),
					chart.Bar(chart.Fixed("Paid", 30, 45, 38), chart.Fixed("Open", 12, 8, 20)).Label("Invoices stacked").Labels("Q1", "Q2", "Q3").Stacked(),
				),
				imported(`
chart.Bar(last, this).Label("Revenue side by side").Labels("Q1", "Q2", "Q3")

chart.Bar(paid, open).Label("Invoices stacked").Labels("Q1", "Q2", "Q3").Stacked()`, "ui/chart")),
			prose("`Stacked` is for the parts of a total; values below zero count as zero there."),
		),
		section("Horizontal",
			example(
				chartWide(
					chart.Bar(chart.Fixed("Orders", 42, 28, 17, 9)).Label("Orders by city").Labels("Lisbon", "Porto", "Recife", "Luanda").Horizontal().Height(180),
					chart.Bar(chart.Fixed("Paid", 30, 45, 38), chart.Fixed("Open", 12, 8, 20)).Label("Invoices by client").Labels("Aurora", "Brisa", "Cais").Horizontal().Stacked().Height(180),
				),
				imported(`
chart.Bar(orders).Label("Orders by city").Labels(cities...).Horizontal().Height(180)

chart.Bar(paid, open).Label("Invoices by client").Labels(clients...).Horizontal().Stacked()`, "ui/chart")),
		),
		section("Values that follow a signal",
			example(barChartLive(),
				imported(`
stock := reactive.NewSignalFunc([]float64{14, 32, 21, 9}, nil)
names := reactive.NewSignalFunc([]string{"North", "South", "East", "West"}, nil)

chart.Bar(chart.Of("Stock", stock)).Label("Stock by warehouse").LabelsOf(names).Height(160)

ui.Button("Add a reading").OnClick(func() { chart.Push(stock, 18, 4) }) // keeps four`, "reactive", "ui", "ui/chart")),
		),
		section("Scale and how values are written",
			example(
				chartWide(
					chart.Bar(chart.Fixed("Score", 62, 81, 74)).Label("Score").Labels("A", "B", "C").Range(0, 100).Unit("%"),
					chart.Bar(chart.Fixed("Balance", 800, -300, 500)).Label("Balance").Labels("Jan", "Feb", "Mar").Format(chartMoney),
				),
				imported(`
chart.Bar(score).Label("Score").Range(0, 100).Unit("%")

money := func(v float64) string { return "R$ " + strconv.Itoa(int(v)) }
chart.Bar(balance).Label("Balance").Format(money) // negative values go below zero

chart.Bar(visits.Color("var(--sopro-info)")).Window(7).AtLeast(10) // the last seven, on a scale up to 10 at least`, "ui/chart")),
		),
		section("Height and class",
			example(
				chart.Bar(chart.Fixed("Orders", 4, 7, 5, 9, 6, 8)).Label("Orders, a low chart").Labels(chartMonths...).Height(100).Class("doc-wide"),
				imported(`
chart.Bar(orders).Label("Orders, a low chart").Height(100).Class("doc-wide")`, "ui/chart")),
		),
		section("What is for lines only",
			example(
				chartWide(
					chart.Bar(chart.Fixed("A", 3, 5, 4)).Label("Bars ignore the area").Area().Height(140),
					chart.Line(chart.Fixed("A", 3, 5, 4)).Label("A line with its area").Area().Height(140),
				),
				imported(`
chart.Bar(a).Area()  // no effect on bars
chart.Line(a).Area() // fills the space under the line`, "ui/chart")),
		),
		barChartPlayground(),
		section("Properties and methods",
			api("Bar El"),
			api("Of Fixed Push Series"),
		),
		section("Keyboard and accessibility",
			prose("The chart takes the focus. The arrows, Home and End show the values of one place and Escape hides them. A screen reader is told the `Label` and, for each series, its last, lowest and highest value."),
		),
		section("Related components", related("chart", "line-chart", "pie-chart", "progress-bar")),
	)
}

type pieChartState struct {
	donut        bool
	size, writes string
}

func pieChartPlayground() ui.Component {
	k := newKnobs()
	donut := k.flag("Donut", true)
	size := k.pick("Size", "160", "120", "220")
	writes := k.pick("Values written", "Plain", "With a unit", "Formatted")
	return section("Playground",
		playground("pie-chart-play", k,
			func() pieChartState { return pieChartState{donut.Get(), size.Get(), writes.Get()} },
			func(s pieChartState) ui.Component {
				n, _ := num.Atoi(s.size)
				p := chart.Pie(chart.Fixed("", 42, 17, 9)).Label("Customers by plan").Labels("Enterprise", "Team", "Free").Size(n)
				if s.donut {
					p.Donut()
				}
				switch s.writes {
				case "With a unit":
					p.Unit(" users")
				case "Formatted":
					p.Format(chartMoney)
				}
				return p
			},
			func(s pieChartState) string {
				return lines(
					`chart.Pie(chart.Fixed("", 42, 17, 9)).`,
					`    Label("Customers by plan").`,
					`    Labels("Enterprise", "Team", "Free").`,
					when(s.donut, `    Donut().`),
					when(s.writes == "With a unit", `    Unit(" users").`),
					when(s.writes == "Formatted", `    Format(money).`),
					`    Size(`+s.size+`)`,
				)
			}),
	)
}

func pieChartPage() ui.Component {
	disk := reactive.NewSignalFunc([]float64{310, 120, 45}, nil)
	kinds := reactive.NewSignalFunc([]string{"Documents", "Media", "Backups"}, nil)
	return component("PieChart", "The parts of a whole, as a pie or a donut.",
		section("Basic usage",
			example(
				chart.Pie(chart.Fixed("", 42, 17, 9)).Label("Customers by plan").Labels("Enterprise", "Team", "Free"),
				imported(`
chart.Pie(chart.Fixed("", 42, 17, 9)).
    Label("Customers by plan").
    Labels("Enterprise", "Team", "Free")`, "ui/chart")),
			prose("Each slice is listed beside the circle with its value and its share."),
		),
		section("Donut",
			example(
				chart.Pie(chart.Fixed("", 310, 120, 45, 25)).Label("Disk use").Labels("Documents", "Media", "Backups", "Other").Unit(" GB").Donut(),
				imported(`
chart.Pie(chart.Fixed("", 310, 120, 45, 25)).
    Label("Disk use").
    Labels("Documents", "Media", "Backups", "Other").
    Unit(" GB").
    Donut() // the middle open, with the sum in it`, "ui/chart")),
		),
		section("How values are written, size and class",
			example(
				chartWide(
					chart.Pie(chart.Fixed("", 1200, 800)).Label("Sales by channel").Labels("Web", "Store").Format(chartMoney).Size(120),
					chart.Pie(chart.Fixed("", 3, 2, 1)).Label("Tickets by state").Labels("Open", "Waiting", "Closed").Size(200).Class("doc-wide"),
				),
				imported(`
money := func(v float64) string { return "R$ " + strconv.Itoa(int(v)) }
chart.Pie(sales).Label("Sales by channel").Labels("Web", "Store").Format(money).Size(120)

chart.Pie(tickets).Label("Tickets by state").Labels("Open", "Waiting", "Closed").
    Size(200). // width and height of the circle; 160 without it
    Class("doc-wide")`, "ui/chart")),
		),
		section("Values and names that change",
			example(
				ui.VBox(
					chart.Pie(chart.Of("", disk)).Label("Disk use now").LabelsOf(kinds).Unit(" GB").Donut(),
					ui.HBox(
						ui.Button("Add a backup").Size(ui.Small).OnClick(func() {
							next := append([]float64(nil), disk.Get()...)
							next[2] += 60
							disk.Set(next)
						}),
						ui.Button("Rename the slices").Size(ui.Small).OnClick(func() {
							kinds.Set([]string{"Files", "Videos", "Copies"})
						}),
					).Gap(8).Wrap(),
				).Gap(10),
				imported(`
disk := reactive.NewSignalFunc([]float64{310, 120, 45}, nil)
kinds := reactive.NewSignalFunc([]string{"Documents", "Media", "Backups"}, nil)

chart.Pie(chart.Of("", disk)).Label("Disk use now").LabelsOf(kinds).Unit(" GB").Donut()`, "reactive", "ui/chart")),
		),
		section("Zero and negative values",
			example(
				chart.Pie(chart.Fixed("", 5, 0, -2, 3)).Label("Only values above zero have a slice").Labels("New", "Empty", "Refunds", "Paid"),
				imported(`
chart.Pie(chart.Fixed("", 5, 0, -2, 3)).
    Labels("New", "Empty", "Refunds", "Paid") // Empty and Refunds are left out`, "ui/chart")),
		),
		pieChartPlayground(),
		section("Properties and methods",
			api("Pie PieEl"),
			api("Of Fixed"),
		),
		section("Keyboard and accessibility",
			prose("A pie is read by the list beside it: name, value and share of each slice. The circle itself is hidden from screen readers and does not take the focus."),
		),
		section("Related components", related("chart", "bar-chart", "radar-chart")),
	)
}

type radarChartState struct {
	two, ranged bool
	size        string
}

func radarChartPlayground() ui.Component {
	k := newKnobs()
	two := k.flag("Two series", true)
	ranged := k.flag("Range from 0 to 10", true)
	size := k.pick("Size", "280", "200", "360")
	return section("Playground",
		playground("radar-chart-play", k,
			func() radarChartState { return radarChartState{two.Get(), ranged.Get(), size.Get()} },
			func(s radarChartState) ui.Component {
				series := []chart.Series{chart.Fixed("This year", 8, 6, 9, 5, 7)}
				if s.two {
					series = append(series, chart.Fixed("Last year", 6, 7, 6, 7, 5))
				}
				n, _ := num.Atoi(s.size)
				r := chart.Radar(series...).Label("Service quality").Labels("Speed", "Quality", "Price", "Support", "Delivery").Size(n)
				if s.ranged {
					r.Range(0, 10)
				}
				return r
			},
			func(s radarChartState) string {
				return lines(
					`chart.Radar(`,
					`    chart.Fixed("This year", 8, 6, 9, 5, 7),`,
					when(s.two, `    chart.Fixed("Last year", 6, 7, 6, 7, 5),`),
					`).Label("Service quality").`,
					`    Labels("Speed", "Quality", "Price", "Support", "Delivery").`,
					when(s.ranged, `    Range(0, 10).`),
					`    Size(`+s.size+`)`,
				)
			}),
	)
}

func radarChartPage() ui.Component {
	score := reactive.NewSignalFunc([]float64{4, 8, 6}, nil)
	axes := reactive.NewSignalFunc([]string{"Sales", "Support", "Stock"}, nil)
	return component("RadarChart", "Several measures of a few subjects, drawn as a web.",
		section("Basic usage",
			example(
				chart.Radar(chart.Fixed("Team", 8, 6, 9, 5, 7)).Label("Skills").Labels("Speed", "Quality", "Price", "Support", "Delivery"),
				imported(`
chart.Radar(chart.Fixed("Team", 8, 6, 9, 5, 7)).
    Label("Skills").
    Labels("Speed", "Quality", "Price", "Support", "Delivery")`, "ui/chart")),
		),
		section("Comparing two",
			example(
				chart.Radar(
					chart.Fixed("This year", 8, 6, 9, 5, 7, 8),
					chart.Fixed("Last year", 6, 7, 6, 7, 5, 6),
				).Label("Service by year").Labels("Speed", "Quality", "Price", "Support", "Delivery", "Trust").Range(0, 10),
				imported(`
chart.Radar(
    chart.Fixed("This year", 8, 6, 9, 5, 7, 8),
    chart.Fixed("Last year", 6, 7, 6, 7, 5, 6),
).Label("Service by year").
    Labels("Speed", "Quality", "Price", "Support", "Delivery", "Trust").
    Range(0, 10)`, "ui/chart")),
		),
		section("Unit, format, size and class",
			example(
				chartWide(
					chart.Radar(chart.Fixed("Goal reached", 80, 60, 95).Color("var(--sopro-success)")).Label("Goals").Labels("Sales", "Support", "Stock").Unit("%").Size(200),
					chart.Radar(chart.Fixed("Budget", 800, 600, 950)).Label("Budget").Labels("Sales", "Support", "Stock").Format(chartMoney).Size(200).Class("doc-wide"),
				),
				imported(`
chart.Radar(goals.Color("var(--sopro-success)")).Label("Goals").Labels(areas...).Unit("%").Size(200)

money := func(v float64) string { return "R$ " + strconv.Itoa(int(v)) }
chart.Radar(budget).Label("Budget").Labels(areas...).Format(money).Size(200).Class("doc-wide")`, "ui/chart")),
		),
		section("Values and names that change",
			example(
				ui.VBox(
					chart.Radar(chart.Of("Now", score)).Label("Score now").LabelsOf(axes).Range(0, 10).Size(220),
					ui.HBox(ui.Button("Change the scores").Size(ui.Small).OnClick(func() {
						old := score.Get()
						score.Set([]float64{old[2], old[0], old[1]})
					})),
				).Gap(10),
				imported(`
score := reactive.NewSignalFunc([]float64{4, 8, 6}, nil)
axes := reactive.NewSignalFunc([]string{"Sales", "Support", "Stock"}, nil)

chart.Radar(chart.Of("Now", score)).Label("Score now").LabelsOf(axes).Range(0, 10).Size(220)`, "reactive", "ui/chart")),
		),
		radarChartPlayground(),
		section("Properties and methods",
			api("Radar RadarEl"),
			api("Of Fixed Series"),
		),
		section("Keyboard and accessibility",
			prose("The web takes the focus. The arrows, Home and End choose an axis and Escape leaves it. A screen reader is told the `Label` and the value of each series on each axis."),
		),
		section("Related components", related("chart", "bar-chart", "pie-chart")),
	)
}

// sparkChartRow is one line of the table of trends.
type sparkChartRow struct {
	Name   string
	Total  int
	Values [6]float64
}

func sparkChartPage() ui.Component {
	trend := reactive.NewSignalFunc([]float64{31, 40, 28, 51, 42, 63}, nil)
	step := 0
	rows := reactive.NewSignalFunc([]sparkChartRow{
		{"Anchor bolt", 320, [6]float64{12, 18, 15, 22, 30, 34}},
		{"Bracket", 14, [6]float64{30, 26, 24, 18, 16, 14}},
		{"Cable tie", 90, [6]float64{10, 14, 9, 16, 11, 15}},
	}, nil)
	return component("SparkChart", "A small line beside a number.",
		section("Basic usage",
			example(
				ui.Box(chart.Spark(trend).Label("Orders, last six months")).Width(ui.Px(160)),
				imported(`
trend := reactive.NewSignalFunc([]float64{31, 40, 28, 51, 42, 63}, nil)

ui.Box(chart.Spark(trend).Label("Orders, last six months")).Width(ui.Px(160))`, "reactive", "ui", "ui/chart")),
			prose("`Spark` has no axes and no values of its own, and takes the width it is given."),
		),
		section("Beside a number",
			example(
				ui.Card(
					ui.Text("Orders").Muted(),
					ui.HBox(ui.Text("63").Bold(), ui.Box(chart.Spark(trend)).Width(ui.Px(120))).Gap(16).Align(ui.AlignCenter),
				).MaxWidth(ui.Px(260)),
				imported(`
ui.Card(
    ui.Text("Orders").Muted(),
    ui.HBox(
        ui.Text("63").Bold(),
        ui.Box(chart.Spark(trend)).Width(ui.Px(120)), // no Label: decoration
    ).Gap(16).Align(ui.AlignCenter),
)`, "ui", "ui/chart")),
		),
		section("In the rows of a table",
			example(
				ui.Table(rows, func(r sparkChartRow) string { return r.Name },
					ui.Column[sparkChartRow]{Title: "Product", Cell: func(r sparkChartRow) ui.Component { return ui.Text(r.Name) }},
					ui.Column[sparkChartRow]{Title: "Trend", Width: "120px", Cell: func(r sparkChartRow) ui.Component {
						return ui.Box(chart.Spark(chart.Fixed("", r.Values[:]...).Values).Label("Trend of " + r.Name)).Width(ui.Px(96))
					}},
					ui.Column[sparkChartRow]{Title: "Stock", End: true, Cell: func(r sparkChartRow) ui.Component { return ui.Text(strconv.Itoa(r.Total)) }},
				).Caption("Stock and trend"),
				imported(`
ui.Column[Product]{Title: "Trend", Width: "120px", Cell: func(p Product) ui.Component {
    values := chart.Fixed("", p.Sales...).Values
    return ui.Box(chart.Spark(values).Label("Trend of " + p.Name)).Width(ui.Px(96))
}}`, "ui", "ui/chart")),
		),
		section("Following a signal, and a class",
			example(
				ui.VBox(
					ui.Box(chart.Spark(chart.Of("Trend", trend).Values).Label("Live trend").Class("doc-wide")).Width(ui.Px(200)),
					ui.HBox(ui.Button("New reading").Size(ui.Small).OnClick(func() {
						step++
						chart.Push(trend, float64(30+(step*23)%37), 12)
					})),
				).Gap(10),
				imported(`
chart.Spark(chart.Of("Trend", trend).Values).Label("Live trend").Class("doc-wide")

ui.Button("New reading").OnClick(func() { chart.Push(trend, read(), 12) })`, "ui", "ui/chart")),
		),
		section("Properties and methods",
			api("Spark SparkEl"),
			api("Of Fixed Push"),
		),
		section("Keyboard and accessibility",
			prose("With a `Label` the line is an image with that name. Without one it is hidden from screen readers. It does not take the focus and does not answer the pointer."),
		),
		section("Related components", related("chart", "line-chart", "card")),
	)
}

type pagerState struct {
	items, sizes bool
	count        string
}

// pagerDemo is a pager over count items with its own page and size.
func pagerDemo(count int, sizes, items bool) ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		page := reactive.NewSignal(1)
		size := reactive.NewSignal(10)
		total := reactive.NewSignal(count)
		pages := reactive.NewComputed(ctx.Scope(), func() int { return (count + size.Get() - 1) / size.Get() }, size)
		p := ui.Pager(page, pages)
		if sizes {
			p.Sizes(size, 10, 20, 50)
		}
		if items {
			p.Items(total, size)
		}
		return p
	})
}

func pagerPlayground() ui.Component {
	k := newKnobs()
	count := k.pick("Items in the list", "77", "0", "40", "5000")
	sizes := k.flag("Choice of the page size", true)
	items := k.flag("Count of the items", true)
	return section("Playground",
		playground("pager-play", k,
			func() pagerState { return pagerState{items.Get(), sizes.Get(), count.Get()} },
			func(s pagerState) ui.Component {
				n, _ := num.Atoi(s.count)
				return pagerDemo(n, s.sizes, s.items)
			},
			func(s pagerState) string {
				return lines(
					"count := reactive.NewSignal("+s.count+")",
					"pages := reactive.NewComputed(ctx.Scope(), func() int { return (count.Get() + size.Get() - 1) / size.Get() }, count, size)",
					" ",
					"ui.Pager(page, pages)"+when(s.sizes || s.items, "."),
					when(s.sizes, "    Sizes(size, 10, 20, 50)"+when(s.items, ".")),
					when(s.items, "    Items(count, size)"),
				)
			}),
	)
}

func pagerPage() ui.Component {
	page := reactive.NewSignal(1)
	pages := reactive.NewSignal(20)
	slots := func(n int) string {
		out := ""
		for _, v := range ui.PageSlots(n, 20) {
			if v == 0 {
				out += "… "
			} else {
				out += strconv.Itoa(v) + " "
			}
		}
		return out
	}
	return component("Pager", "The pages of a long list, with their size and the count of items.",
		section("Basic usage",
			example(
				ui.Pager(page, pages),
				imported(`
page := reactive.NewSignal(1)   // 1-based; the buttons change it
pages := reactive.NewSignal(20) // how many pages there are

ui.Pager(page, pages)`, "reactive", "ui")),
			prose("It shows the first and the last page, the page shown with its neighbors, and buttons for the first, previous, next and last page. Up to seven pages are shown whole."),
		),
		section("Count of items",
			example(
				pagerDemo(77, false, true),
				imported(`
ui.Pager(page, pages).Items(count, size) // “1 - 10 of 77 items”`, "ui")),
		),
		section("Choice of the page size",
			example(
				pagerDemo(77, true, true),
				imported(`
ui.Pager(page, pages).
    Sizes(size, 10, 20, 50). // choosing one goes back to the first page
    Items(count, size)`, "ui")),
		),
		section("Under a table",
			example(
				pagerTableDemo(),
				imported(`
ui.VBox(
    ui.Table(rows, key, columns...).Caption("Items"), // rows is the page shown
    ui.Pager(page, pages).Items(count, size),
)`, "ui")),
			prose("Inside a `DataGrid`, give the pager to `Footer` and it closes the frame of the grid."),
		),
		section("The numbers on their own",
			example(
				ui.TextFunc(page, func(n int) string { return "Slots of page " + strconv.Itoa(n) + " of 20: " + slots(n) }),
				imported(`
ui.PageSlots(page.Get(), 20) // [1 2 3 4 5 0 20] on the first pages; 0 is what is left out`, "ui")),
			prose("`PageSlots` is what the pager draws, for a row of numbers of your own. It follows the pager of the first example."),
		),
		pagerPlayground(),
		section("Properties and methods",
			api("Pager PagerEl PageSlots"),
		),
		section("Keyboard and accessibility",
			prose("The pager is a navigation region. Each button and number is reached with Tab and pressed with Enter or Space; the page shown is marked with `aria-current`, and a change is announced as a sentence. The texts come from the locale."),
		),
		section("Related components", related("pagination", "grid", "table", "dataview", "remote")),
	)
}

func pagerTableDemo() ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		page := reactive.NewSignal(1)
		size := reactive.NewSignal(3)
		count := reactive.NewSignal(11)
		pages := reactive.NewSignal(4)
		rows := reactive.NewComputedFunc(ctx.Scope(), func() []int {
			var out []int
			for n := (page.Get()-1)*3 + 1; n <= min(page.Get()*3, 11); n++ {
				out = append(out, n)
			}
			return out
		}, nil, page)
		return ui.VBox(
			ui.Table(rows, func(n int) int { return n },
				ui.Column[int]{Title: "Item", Cell: func(n int) ui.Component { return ui.Text("Item " + strconv.Itoa(n)) }},
			).Caption("Items"),
			ui.Pager(page, pages).Items(count, size),
		).Gap(10)
	})
}
