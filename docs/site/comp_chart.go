//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/chart"
)

// reading is a number that wanders between two limits, in the place of
// what a server would answer.
type reading struct{ seed, value, lo, hi float64 }

func (r *reading) next() float64 {
	r.seed = float64(int(r.seed*1103+12345) % 2048)
	r.value = min(max(r.value+(r.seed/2048-0.5)*(r.hi-r.lo)/4, r.lo), r.hi)
	return float64(int(r.value*10)) / 10
}

func chartPage() ui.Component {
	months := []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun"}
	trend := reactive.NewSignalFunc([]float64{31, 40, 28, 51, 42, 63}, nil)
	return component("Chart",
		"Lines, areas, bars, pies and radar webs drawn as SVG by Sopro itself, with no library loaded. A chart follows its values and answers the pointer: change the values and it moves, point at it and it says what is there.",
		section("Basic usage",
			example(
				ui.Box(chart.Line(chart.Fixed("Orders", 31, 40, 28, 51, 42, 63)).
					Label("Orders by month").Labels(months...)).Attr("data-testid", "chart-basic"),
				imported(`
chart.Line(chart.Fixed("Orders", 31, 40, 28, 51, 42, 63)).
    Label("Orders by month").
    Labels("Jan", "Feb", "Mar", "Apr", "May", "Jun")`, "ui/chart")),
			prose("Charts are in a package of their own, `ui/chart`: an application that does not import it does not pay for it. Without `Range` a chart starts at zero and ends at a round number above its highest value."),
		),
		section("A chart that moves",
			example(
				core.Func(func(ctx *core.Context) core.Component {
					cpu := reactive.NewSignalFunc([]float64{}, nil)
					in, out := reactive.NewSignalFunc([]float64{}, nil), reactive.NewSignalFunc([]float64{}, nil)
					a, b, c := &reading{7, 35, 5, 95}, &reading{3, 40, 0, 120}, &reading{11, 18, 0, 60}
					read := func() {
						chart.Push(cpu, a.next(), 30)
						chart.Push(in, b.next(), 30)
						chart.Push(out, c.next(), 30)
					}
					for i := 0; i < 30; i++ {
						read()
					}
					ui.Every(ctx.Scope(), 1000, read)
					return ui.Grid(
						ui.Card(ui.Text("Processor").Bold(), chart.Line(chart.Of("Processor", cpu)).Label("Processor use").Range(0, 100).Unit("%").Area().Height(140)),
						ui.Card(ui.Text("Network").Bold(), chart.Line(chart.Of("In", in), chart.Of("Out", out)).Label("Network traffic").Unit(" MB/s").Height(140)),
					).Columns(1).MD(ui.Columns(2)).Gap(16).Attr("data-testid", "chart-live")
				}),
				imported(`
cpu := reactive.NewSignalFunc([]float64{}, nil)

// Every reads again each five seconds, until the screen is left.
ui.Every(ctx.Scope(), 5000, func() {
    api.Get("/api/load").Into(&load).Then(func() {
        chart.Push(cpu, load.Processor, 60) // keeps the last 60 readings
    })
})

chart.Line(chart.Of("Processor", cpu)).
    Label("Processor use").
    Range(0, 100).Unit("%").
    Area().Height(140)`, "reactive", "ui", "ui/chart")),
			prose("`chart.Of` gives a chart a signal to follow, and `chart.Push` adds a reading and drops the oldest beyond what is kept. When the values change, only the shape of the line is written again. `ui.Every` calls a function again and again until its scope ends, and not while the page is out of sight."),
		),
		section("Bars and several series",
			example(
				ui.Box(chart.Bar(
					chart.Fixed("2025", 120, 180, 150, 210),
					chart.Fixed("2026", 160, 170, 220, 260),
				).Label("Revenue by quarter").Labels("Q1", "Q2", "Q3", "Q4").Unit(" k")).Attr("data-testid", "chart-bars"),
				imported(`
chart.Bar(
    chart.Fixed("2025", 120, 180, 150, 210),
    chart.Fixed("2026", 160, 170, 220, 260),
).Label("Revenue by quarter").Labels("Q1", "Q2", "Q3", "Q4").Unit(" k")`, "ui/chart")),
			prose("Each series takes the next of six colors, `--sopro-chart-1` to `--sopro-chart-6`, which a theme may change. With more than one series the chart shows their names above it."),
		),
		section("Bars on their side, and stacked",
			example(
				ui.Grid(
					ui.Box(chart.Bar(chart.Fixed("Orders", 42, 28, 17, 9)).
						Label("Orders by city").Labels("Lisbon", "Porto", "Recife", "Luanda").Horizontal().Height(180)).Attr("data-testid", "chart-across"),
					ui.Box(chart.Bar(
						chart.Fixed("Paid", 30, 45, 38, 52),
						chart.Fixed("Open", 12, 8, 20, 6),
					).Label("Invoices by quarter").Labels("Q1", "Q2", "Q3", "Q4").Stacked().Height(180)).Attr("data-testid", "chart-stacked"),
				).Columns(1).MD(ui.Columns(2)).Gap(24),
				imported(`
chart.Bar(chart.Fixed("Orders", 42, 28, 17, 9)).
    Label("Orders by city").
    Labels("Lisbon", "Porto", "Recife", "Luanda").
    Horizontal()

chart.Bar(
    chart.Fixed("Paid", 30, 45, 38, 52),
    chart.Fixed("Open", 12, 8, 20, 6),
).Label("Invoices by quarter").Labels("Q1", "Q2", "Q3", "Q4").Stacked()`, "ui/chart")),
			prose("`Horizontal` lays the bars on their side, for a ranking or for names too long to fit under a bar. `Stacked` puts the series one on top of the other, for the parts of a total. The two can be used together."),
		),
		section("Pie and donut",
			example(
				ui.Grid(
					ui.Box(chart.Pie(chart.Fixed("", 42, 17, 9)).
						Label("Customers by plan").Labels("Enterprise", "Team", "Free")).Attr("data-testid", "chart-pie"),
					ui.Box(chart.Pie(chart.Fixed("", 310, 120, 45, 25)).
						Label("Disk use").Labels("Documents", "Media", "Backups", "Other").Unit(" GB").Donut()).Attr("data-testid", "chart-donut"),
				).Columns(1).MD(ui.Columns(2)).Gap(24),
				imported(`
chart.Pie(chart.Fixed("", 42, 17, 9)).
    Label("Customers by plan").
    Labels("Enterprise", "Team", "Free")

chart.Pie(chart.Fixed("", 310, 120, 45, 25)).
    Label("Disk use").
    Labels("Documents", "Media", "Backups", "Other").
    Unit(" GB").
    Donut() // the middle open, with the sum in it`, "ui/chart")),
			prose("A pie shows the parts of one whole. Each slice is written beside the circle with its value and its share, so nobody has to compare angles to know a number, and a screen reader reads that list. Use it for a few parts; for many, or to compare parts that are close, bars say more."),
		),
		section("Radar",
			example(
				ui.Box(chart.Radar(
					chart.Fixed("This year", 8, 6, 9, 5, 7, 8),
					chart.Fixed("Last year", 6, 7, 6, 7, 5, 6),
				).Label("Service quality").Labels("Speed", "Quality", "Price", "Support", "Delivery", "Trust").Range(0, 10)).Attr("data-testid", "chart-radar"),
				imported(`
chart.Radar(
    chart.Fixed("This year", 8, 6, 9, 5, 7, 8),
    chart.Fixed("Last year", 6, 7, 6, 7, 5, 6),
).Label("Service quality").
    Labels("Speed", "Quality", "Price", "Support", "Delivery", "Trust").
    Range(0, 10)`, "ui/chart")),
			prose("A radar is a web with an axis for each name, and for each series a shape that reaches along each axis as far as its value: where something is strong and where it is weak, and how two things compare over the same few measures. The axes share one scale, so give it measures of the same kind, and at least three."),
		),
		section("What the pointer shows",
			prose("Every chart answers the pointer. Over lines, a rule follows it with a point on each series and the values of that moment. Over bars, the bars of a value stand on a band. Over a pie, the slice comes forward lit by its color, its row in the list too, and a donut writes it in its middle. Over a radar, the nearest axis is the one read. In the legend of a chart with several series, pointing at a name leaves the others faded. A chart also comes in moving, once: a line is drawn, bars grow, a circle opens, unless the reader asked the system for less motion."),
		),
		section("A line beside a number",
			example(
				ui.Card(
					ui.Text("Orders").Muted(),
					ui.HBox(ui.Text("63").Level(2), ui.Box(chart.Spark(trend).Label("Orders, last six months")).Width(ui.Px(120))).Gap(16).Align(ui.AlignCenter),
				).Attr("data-testid", "chart-spark"),
				imported(`
ui.Card(
    ui.Text("Orders").Muted(),
    ui.HBox(
        ui.Text("63").Level(2),
        ui.Box(chart.Spark(trend).Label("Orders, last six months")).Width(ui.Px(120)),
    ).Gap(16).Align(ui.AlignCenter),
)`, "ui", "ui/chart")),
			prose("`Spark` is the line alone, with no axes, drawn between its lowest and its highest value: it shows a trend, and the number beside it says how much."),
		),
		chartMonitor(),
		chartOptionsSection(),
		section("Properties and methods",
			api("Line Bar El",
				prop{"Label(text)", "The name of the chart for assistive technology."},
				prop{"Range(lo, hi)", "The lowest and the highest value shown, fixed. Without it the chart fits its values."},
				prop{"Unit(text), Format(fn)", "What is written after a value, or the whole way a value is written."},
				prop{"Labels(names...), LabelsOf(v)", "The names of the points along the bottom."},
				prop{"Area()", "Fills the space under each line."},
				prop{"Horizontal()", "Bars on their side, the names at the start."},
				prop{"Stacked()", "The bars of the series one on top of the other."},
				prop{"Height(px)", "The height of the area of the values (default 200). The width is the room given."},
			),
			api("Of Fixed Push Series"),
			api("Pie PieEl",
				prop{"Donut()", "The middle open, with the sum written in it."},
				prop{"Labels(names...), LabelsOf(v)", "The names of the slices."},
				prop{"Size(px)", "The width and the height of the circle (default 160)."},
			),
			api("Radar RadarEl",
				prop{"Labels(names...), LabelsOf(v)", "The names of the axes, clockwise from the top."},
				prop{"Range(lo, hi)", "The value at the center and the value at the edge, fixed."},
				prop{"Size(px)", "The width and the height of the web (default 280)."},
			),
			api("Spark SparkEl"),
			api("Every"),
		),
		section("Keyboard and accessibility",
			prose("A chart of lines or of bars is read as a picture, named by `Label` and by the last, the lowest and the highest value of each series: a screen reader says the summary, not each point. A pie is read by the list beside it, and a radar by the value of each series on each axis. Moving the pointer over it, or the Left and Right arrows, Home and End when it has the focus, show the values of one point; Escape hides them. Do not let a chart be the only place where a number that matters is written."),
		),
		section("Related components", related("line-chart", "bar-chart", "pie-chart", "radar-chart", "spark-chart", "grid", "progress-bar", "card")),
	)
}

// chartOptionsSection shows the options of the overview that no other
// example of the page calls.
func chartOptionsSection() ui.Component {
	quarters := reactive.NewSignalFunc([]string{"Q1", "Q2", "Q3"}, nil)
	return section("Written values, names, size and class",
		example(
			chartWide(
				chart.Bar(chart.Fixed("Sales", 1200, 1800, 1500)).Label("Sales by quarter").LabelsOf(quarters).Format(chartMoney).Class("doc-wide"),
				chart.Pie(chart.Fixed("", 3, 1)).Label("Tickets").Labels("Closed", "Open").Size(120),
			),
			imported(`
money := func(v float64) string { return "R$ " + strconv.Itoa(int(v)) }
quarters := reactive.NewSignalFunc([]string{"Q1", "Q2", "Q3"}, nil)

chart.Bar(sales).Label("Sales by quarter").LabelsOf(quarters).Format(money).Class("doc-wide")
chart.Pie(tickets).Label("Tickets").Labels("Closed", "Open").Size(120)`, "reactive", "ui/chart")),
		prose("Each kind has a page of its own with all of its options."),
	)
}
