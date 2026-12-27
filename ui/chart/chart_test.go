package chart

import (
	"strings"
	"testing"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
)

func render(t *testing.T, c core.Component) dom.Node {
	t.Helper()
	dom.Reset()
	h := core.Mount(dom.Body(), c)
	t.Cleanup(h.Unmount)
	return dom.Body().ChildNodes()[0]
}

func TestFitStartsAtZeroAndEndsAtARoundNumber(t *testing.T) {
	for _, c := range []struct {
		values []float64
		want   span
	}{
		{[]float64{12, 30, 87}, span{0, 100, 25}},
		{[]float64{3, 7}, span{0, 8, 2}},
		{[]float64{0.2, 0.9}, span{0, 1, 0.25}},
		{[]float64{1200, 4100}, span{0, 6000, 1500}},
		{[]float64{-30, 40}, span{-40, 40, 20}},
		{nil, span{0, 1, 0.25}},
		{[]float64{5, 5, 5}, span{0, 6, 1.5}},
		{[]float64{42, 9}, span{0, 60, 15}},
	} {
		got := fit([][]float64{c.values})
		if d := got.hi - c.want.hi; got.lo != c.want.lo || d > 1e-9 || d < -1e-9 {
			t.Errorf("fit(%v) = %v, want %v", c.values, got, c.want)
		}
	}
}

func TestNumbersAreWrittenWithoutFloatFormatting(t *testing.T) {
	for v, want := range map[float64]string{37: "37", 37.5: "37.5", 0.25: "0.25", -2.1: "-2.1", 1000: "1000", 0: "0", -0.001: "0"} {
		if got := plain(v); got != want {
			t.Errorf("plain(%v) = %q, want %q", v, got, want)
		}
	}
	if got := fixed(0.5, 2); got != "0.50" {
		t.Errorf("fixed(0.5, 2) = %q", got)
	}
	if d := (span{0, 1, 0.25}).decimals(); d != 2 {
		t.Errorf("decimals of a step of 0.25 = %d", d)
	}
	if d := (span{0, 100, 25}).decimals(); d != 0 {
		t.Errorf("decimals of a step of 25 = %d", d)
	}
}

func TestLineFollowsItsValues(t *testing.T) {
	cpu := reactive.NewSignalFunc([]float64{0, 50, 100}, nil)
	n := render(t, Line(Of("Processor", cpu)).Label("Processor use").Range(0, 100).Unit("%").Area())
	line := n.ByClass("sopro-chart-line")[0]
	if got := line.Attr("d"); got != "M0,1000L500,500L1000,0" {
		t.Fatalf("line = %q", got)
	}
	if got := n.ByClass("sopro-chart-area")[0].Attr("d"); got != "M0,1000L500,500L1000,0L1000,1000L0,1000Z" {
		t.Fatalf("area = %q", got)
	}
	plot := n.ByClass("sopro-chart-plot")[0]
	if got := plot.Attr("aria-label"); got != "Processor use. Processor: 100% (0% – 100%)" || plot.Attr("role") != "img" {
		t.Fatalf("said = %q", got)
	}
	if got := n.ByClass("sopro-chart-y")[0].Text(); got != "100%75%50%25%0%" {
		t.Fatalf("values of the lines = %q", got)
	}

	Push(cpu, 25, 3)
	if got := line.Attr("d"); got != "M0,500L500,0L1000,750" {
		t.Fatalf("after a point more, of three kept: %q", got)
	}
	if got := plot.Attr("aria-label"); !strings.Contains(got, "25% (25% – 100%)") {
		t.Fatalf("said = %q", got)
	}
}

func TestScaleFollowsTheValuesWithoutARange(t *testing.T) {
	v := reactive.NewSignalFunc([]float64{1, 3}, nil)
	n := render(t, Line(Of("", v)))
	if got := n.ByClass("sopro-chart-y")[0].Text(); got != "43210" {
		t.Fatalf("lines = %q", got)
	}
	v.Set([]float64{10, 900})
	if got := n.ByClass("sopro-chart-y")[0].Text(); got != "10007505002500" {
		t.Fatalf("lines after the values grew = %q", got)
	}
	if got := n.ByClass("sopro-chart-line")[0].Attr("d"); got != "M0,990L1000,100" {
		t.Fatalf("line = %q", got)
	}
}

func TestBarsShareThePlaceOfAValue(t *testing.T) {
	n := render(t, Bar(Fixed("2025", 10, 20), Fixed("2026", 20, 0)).Labels("Jan", "Feb").Range(0, 20))
	bars := n.ByClass("sopro-chart-bar")
	if len(bars) != 2 || len(n.ByClass("sopro-chart-legend")) != 1 {
		t.Fatalf("two series and a legend: %s", n.HTML())
	}
	if got := bars[0].Attr("d"); got != "M75,1000V500H248V1000ZM575,1000V0H748V1000Z" {
		t.Fatalf("bars of the first = %q", got)
	}
	if !strings.HasPrefix(bars[1].Attr("d"), "M250,1000V0H") {
		t.Fatalf("bars of the second = %q", bars[1].Attr("d"))
	}
	if got := n.ByClass("sopro-chart-x")[0].Text(); got != "JanFeb" {
		t.Fatalf("names = %q", got)
	}
}

func TestPointerAndArrowsPointAtAValue(t *testing.T) {
	n := render(t, Line(Fixed("In", 10, 20, 30), Fixed("Out", 3, 2, 1)).Labels("9h", "10h", "11h").Unit(" MB"))
	plot := n.ByClass("sopro-chart-plot")[0]
	plot.SetBox(100, 0, 400, 200)
	tip := n.ByClass("sopro-chart-tip")[0]
	if strings.Contains(plot.Attr("class"), "is-on") {
		t.Fatal("something is pointed at before any pointer")
	}
	plot.Dispatch("pointermove", dom.Event{X: 310})
	if !strings.Contains(plot.Attr("class"), "is-on") || tip.Text() != "10hIn20 MBOut2 MB" {
		t.Fatalf("at the middle: %s", tip.HTML())
	}
	plot.Key("ArrowRight")
	if tip.Text() != "11hIn30 MBOut1 MB" || !strings.Contains(tip.Attr("class"), "is-end") {
		t.Fatalf("after the arrow: %s", tip.HTML())
	}
	plot.Key("ArrowRight") // stays at the last
	plot.Key("Home")
	if tip.Text() != "9hIn10 MBOut3 MB" {
		t.Fatalf("at the first: %s", tip.HTML())
	}
	plot.Dispatch("pointerleave", dom.Event{})
	if strings.Contains(plot.Attr("class"), "is-on") {
		t.Fatal("the pointer left and the value is still shown")
	}
}

func TestALineChartShowsAFewOfManyNames(t *testing.T) {
	names := make([]string, 61)
	values := make([]float64, 61)
	for i := range names {
		names[i] = string(rune('A' + i%26))
	}
	n := render(t, Line(Fixed("", values...)).Labels(names...))
	got := 0
	for _, c := range n.ByClass("sopro-chart-x")[0].ChildNodes() {
		if c.Tag() == "span" {
			got++
		}
	}
	if got != 6 {
		t.Fatalf("%d names along the bottom, want 6", got)
	}
}

func TestSpark(t *testing.T) {
	v := reactive.NewSignalFunc([]float64{1, 2, 3}, nil)
	n := render(t, Spark(v).Label("Orders, last three months"))
	if n.Tag() != "svg" || n.Attr("role") != "img" || n.Attr("aria-label") != "Orders, last three months" {
		t.Fatalf("spark = %s", n.HTML())
	}
	if got := n.ByClass("sopro-chart-line")[0].Attr("d"); got != "M0,917L500,500L1000,83" {
		t.Fatalf("line = %q", got)
	}
	if n := render(t, Spark(v)); n.Attr("aria-hidden") != "true" {
		t.Fatal("a spark with no label is decoration")
	}
}

func TestValuesThatAreNotNumbersAreLeftOut(t *testing.T) {
	nan := 0.0
	nan = nan / nan
	n := render(t, Line(Fixed("", 0, nan, 10)).Range(0, 10))
	if got := n.ByClass("sopro-chart-line")[0].Attr("d"); got != "M0,1000L1000,0" {
		t.Fatalf("line = %q", got)
	}
}

func TestBarsOnTheirSide(t *testing.T) {
	n := render(t, Bar(Fixed("Orders", 10, 20)).Labels("Lisbon", "Porto").Range(0, 20).Horizontal())
	if !strings.Contains(n.Attr("class"), "sopro-chart--across") {
		t.Fatalf("class = %q", n.Attr("class"))
	}
	if got := n.ByClass("sopro-chart-bar")[0].Attr("d"); got != "M0,75H500V425H0ZM0,575H1000V925H0Z" {
		t.Fatalf("bars = %q", got)
	}
	if got := n.ByClass("sopro-chart-grid")[0].Attr("d"); !strings.HasPrefix(got, "M0,0V1000M250,0V1000") {
		t.Fatalf("the lines stand: %q", got)
	}
	if got := n.ByClass("sopro-chart-x")[0].Text(); got != "05101520" {
		t.Fatalf("values along the bottom, from the lowest: %q", got)
	}
	if got := n.ByClass("sopro-chart-names")[0].Text(); got != "LisbonPorto" {
		t.Fatalf("names at the start: %q", got)
	}
	plot := n.ByClass("sopro-chart-plot")[0]
	plot.SetBox(0, 100, 400, 200)
	plot.Dispatch("pointermove", dom.Event{X: 30, Y: 260})
	if got := n.ByClass("sopro-chart-tip")[0].Text(); got != "PortoOrders20" {
		t.Fatalf("the pointer is read down the plot: %q", got)
	}
}

func TestBarsStacked(t *testing.T) {
	n := render(t, Bar(Fixed("Paid", 30, 10), Fixed("Open", 50, 10)).Stacked())
	if got := n.ByClass("sopro-chart-y")[0].Text(); got != "806040200" {
		t.Fatalf("the lines hold the sums: %q", got)
	}
	bars := n.ByClass("sopro-chart-bar")
	if got := bars[0].Attr("d"); got != "M75,1000V625H425V1000ZM575,1000V875H925V1000Z" {
		t.Fatalf("first series = %q", got)
	}
	if got := bars[1].Attr("d"); got != "M75,625V0H425V625ZM575,875V750H925V875Z" {
		t.Fatalf("second series, on top of the first = %q", got)
	}
}

func TestPieCutsTheCircleByShare(t *testing.T) {
	v := reactive.NewSignalFunc([]float64{50, 25, 0, 25}, nil)
	n := render(t, Pie(Of("", v)).Labels("Enterprise", "Team", "Trial", "Free").Label("Customers by plan").Unit(" k"))
	if n.Attr("role") != "group" || n.Attr("aria-label") != "Customers by plan" {
		t.Fatalf("pie = %s", n.HTML())
	}
	cuts := n.ByClass("sopro-pie-slice")
	if len(cuts) != 3 {
		t.Fatalf("%d slices, want 3: a value of zero has none", len(cuts))
	}
	for i, want := range [][3]string{{"497 1000", "0", "sopro-chart-s1"}, {"247 1000", "-500", "sopro-chart-s2"}, {"247 1000", "-750", "sopro-chart-s4"}} {
		c := cuts[i]
		if c.Attr("stroke-dasharray") != want[0] || c.Attr("stroke-dashoffset") != want[1] || !strings.Contains(c.Attr("class"), want[2]) {
			t.Errorf("slice %d = %s", i, c.HTML())
		}
		if c.Attr("r") != "25" || c.Attr("stroke-width") != "50" || c.Attr("pathLength") != "1000" {
			t.Errorf("slice %d is not of a whole pie: %s", i, c.HTML())
		}
	}
	if got := n.ByClass("sopro-pie-list")[0].Text(); got != "Enterprise50 k50%Team25 k25%Free25 k25%" {
		t.Fatalf("list = %q", got)
	}
	if len(n.ByClass("sopro-pie-total")) != 0 {
		t.Fatal("a pie has no sum in the middle")
	}

	v.Set([]float64{1, 2})
	if got := n.ByClass("sopro-pie-list")[0].Text(); got != "Enterprise1 k33.3%Team2 k66.7%" {
		t.Fatalf("list after the values changed = %q", got)
	}
}

func TestDonutWritesTheSum(t *testing.T) {
	v := reactive.NewSignalFunc([]float64{30, 12.5}, nil)
	n := render(t, Pie(Of("", v)).Donut())
	if got := n.ByClass("sopro-pie-total")[0].Text(); got != "42.5" {
		t.Fatalf("sum = %q", got)
	}
	if c := n.ByClass("sopro-pie-slice")[0]; c.Attr("r") != "40" || c.Attr("stroke-width") != "20" {
		t.Fatalf("slice of a donut = %s", c.HTML())
	}
	v.Set([]float64{1})
	if got := n.ByClass("sopro-pie-total")[0].Text(); got != "1" {
		t.Fatalf("sum after a change = %q", got)
	}
	if got := n.ByClass("sopro-pie-slice")[0].Attr("stroke-dasharray"); got != "1000 1000" {
		t.Fatalf("one slice is the whole circle: %q", got)
	}
}

func TestTheBarsPointedAtStandOnABand(t *testing.T) {
	n := render(t, Bar(Fixed("Orders", 1, 2, 3, 4)))
	plot := n.ByClass("sopro-chart-plot")[0]
	plot.SetBox(0, 0, 400, 200)
	band := n.ByClass("sopro-chart-band")[0]
	if len(n.ByClass("sopro-chart-rule")) != 0 {
		t.Fatal("a bar chart has a band, not a line")
	}
	plot.Dispatch("pointermove", dom.Event{X: 250})
	if got := band.HTML(); !strings.Contains(got, "left: 50.0%") || !strings.Contains(got, "width: 25.0%") {
		t.Fatalf("band = %q", got)
	}
}

func TestTheLegendBringsASeriesForward(t *testing.T) {
	n := render(t, Line(Fixed("In", 1, 2), Fixed("Out", 2, 1)))
	names := n.ByClass("sopro-chart-legend")[0].ChildNodes()
	lines := n.ByClass("sopro-chart-line")
	names[1].Dispatch("pointerenter", dom.Event{})
	if !strings.Contains(lines[0].Attr("class"), "is-dim") || strings.Contains(lines[1].Attr("class"), "is-dim") ||
		!strings.Contains(names[0].Attr("class"), "is-dim") {
		t.Fatalf("the other series did not step back: %s", n.HTML())
	}
	names[1].Dispatch("pointerleave", dom.Event{})
	if strings.Contains(lines[0].Attr("class"), "is-dim") {
		t.Fatal("the series stayed back after the pointer left")
	}
}

func TestASliceComesForwardFromTheCircleAndFromTheList(t *testing.T) {
	n := render(t, Pie(Fixed("", 30, 10)).Labels("Paid", "Open").Donut())
	cuts, rows := n.ByClass("sopro-pie-slice"), n.ByClass("sopro-pie-list")[0].ByClass("sopro-pie-name")
	total, about := n.ByClass("sopro-pie-total")[0], n.ByClass("sopro-pie-about")[0]
	row := func(i int) dom.Node { r, _ := rows[i].Parent(); return r }
	if total.Text() != "40" || about.Text() != "" {
		t.Fatalf("middle = %q %q", total.Text(), about.Text())
	}
	cuts[1].Dispatch("pointerenter", dom.Event{})
	if !strings.Contains(cuts[1].Attr("class"), "is-hot") || !strings.Contains(cuts[0].Attr("class"), "is-dim") ||
		!strings.Contains(row(1).Attr("class"), "is-hot") || !strings.Contains(row(0).Attr("class"), "is-dim") {
		t.Fatalf("pointing at a slice: %s", n.HTML())
	}
	if total.Text() != "10" || about.Text() != "Open · 25%" {
		t.Fatalf("the middle says the slice: %q %q", total.Text(), about.Text())
	}
	cuts[1].Dispatch("pointerleave", dom.Event{})
	row(0).Dispatch("pointerenter", dom.Event{})
	if !strings.Contains(cuts[0].Attr("class"), "is-hot") || total.Text() != "30" {
		t.Fatalf("pointing at a row of the list: %s", n.HTML())
	}
	row(0).Dispatch("pointerleave", dom.Event{})
	if total.Text() != "40" || strings.Contains(cuts[1].Attr("class"), "is-dim") {
		t.Fatalf("after the pointer left: %s", n.HTML())
	}
}

func TestRadarReachesAlongEachAxis(t *testing.T) {
	v := reactive.NewSignalFunc([]float64{10, 5, 0, 5}, nil)
	n := render(t, Radar(Of("Ana", v), Fixed("Rui", 5, 5, 5, 5)).
		Labels("Speed", "Care", "Reach", "Cost").Range(0, 10).Label("Skills"))
	shapes := n.ByClass("sopro-radar-shape")
	if got := shapes[0].Attr("d"); got != "M500,0L750,500L500,500L250,500Z" {
		t.Fatalf("shape = %q", got)
	}
	if got := shapes[1].Attr("d"); got != "M500,250L750,500L500,750L250,500Z" {
		t.Fatalf("second shape = %q", got)
	}
	if got := n.ByClass("sopro-chart-grid")[0].Attr("d"); !strings.HasPrefix(got, "M500,375L625,500L500,625L375,500Z") || !strings.HasSuffix(got, "M500,500L0,500") {
		t.Fatalf("rings and axes = %q", got)
	}
	web := n.ByClass("sopro-radar-web")[0]
	if got := web.Attr("aria-label"); got != "Skills. Ana: Speed 10, Care 5, Reach 0, Cost 5. Rui: Speed 5, Care 5, Reach 5, Cost 5" {
		t.Fatalf("said = %q", got)
	}
	names := n.ByClass("sopro-radar-name")
	if len(names) != 4 || !strings.Contains(names[1].Attr("class"), "is-after") || !strings.Contains(names[3].Attr("class"), "is-before") {
		t.Fatalf("names = %s", n.HTML())
	}

	v.Set([]float64{10, 10, 10, 10})
	if got := shapes[0].Attr("d"); got != "M500,0L1000,500L500,1000L0,500Z" {
		t.Fatalf("shape after the values changed = %q", got)
	}
}

func TestRadarPointsAtTheNearestAxis(t *testing.T) {
	n := render(t, Radar(Fixed("Ana", 10, 5, 2, 5)).Labels("Speed", "Care", "Reach", "Cost").Range(0, 10))
	web := n.ByClass("sopro-radar-web")[0]
	web.SetBox(0, 0, 200, 200)
	tip := n.ByClass("sopro-chart-tip")[0]
	web.Dispatch("pointermove", dom.Event{X: 190, Y: 110}) // to the right: the second axis
	if tip.Text() != "CareAna5" || !strings.Contains(web.Attr("class"), "is-on") {
		t.Fatalf("to the right: %s", tip.HTML())
	}
	if got := n.ByClass("sopro-radar-axis")[0].Attr("d"); got != "M500,500L1000,500" {
		t.Fatalf("the axis pointed at = %q", got)
	}
	if got := n.ByClass("sopro-chart-dot")[0].HTML(); !strings.Contains(got, "left: 75.0%") || !strings.Contains(got, "top: 50.0%") {
		t.Fatalf("the point on the series = %q", got)
	}
	web.Dispatch("pointermove", dom.Event{X: 100, Y: 10})
	if tip.Text() != "SpeedAna10" {
		t.Fatalf("up: %s", tip.HTML())
	}
	web.Key("ArrowLeft") // around, to the last
	if tip.Text() != "CostAna5" {
		t.Fatalf("the arrows go around: %s", tip.HTML())
	}
	web.Key("Escape")
	if strings.Contains(web.Attr("class"), "is-on") {
		t.Fatal("Escape did not hide the values")
	}
}
