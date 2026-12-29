// Package chart draws line, area and bar charts as SVG built by Sopro
// itself: no library is loaded, and an application that does not import
// this package does not pay for it.
//
// A chart follows its values. Give it a signal with the points and change
// the signal: only the shape that changed is written again, so a chart
// that receives a point every few seconds costs little.
//
//	cpu := reactive.NewSignalFunc([]float64{12, 30, 24, 41}, nil)
//
//	chart.Line(chart.Of("Processor", cpu)).Label("Processor use").Range(0, 100).Unit("%")
//
// The colors come from the theme: --sopro-chart-1 to --sopro-chart-6.
package chart

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
)

// Series is one line, or one set of bars, of a chart.
type Series struct {
	// Name is shown in the legend and beside a value.
	Name string
	// Values are the points, in order.
	Values reactive.Value[[]float64]

	color string
}

// Of returns the series of the values that v holds, which the chart
// follows.
func Of(name string, v reactive.Value[[]float64]) Series { return Series{Name: name, Values: v} }

// Color draws the series in a color of its own, in the place of the one the
// theme has for its position: a color of CSS, or a token of the theme such
// as "var(--sopro-danger)", which follows the light and the dark. The slices of a Pie have the colors of
// the theme.
func (s Series) Color(css string) Series { s.color = css; return s }

// paint gives an element the color of the series, when it has one.
func (s Series) paint(el *html.Element) *html.Element {
	if s.color != "" {
		el.Style("color", s.color)
	}
	return el
}

// Fixed returns a series of values that do not change.
func Fixed(name string, values ...float64) Series {
	return Of(name, reactive.NewSignalFunc(values, nil))
}

// Push adds v at the end of the points that s holds and drops the oldest
// ones beyond keep, as a reading taken every few seconds is kept.
func Push(s *reactive.Signal[[]float64], v float64, keep int) {
	old := s.Get()
	if drop := len(old) + 1 - keep; drop > 0 && keep > 0 {
		old = old[min(drop, len(old)):]
	}
	next := make([]float64, 0, len(old)+1)
	s.Set(append(append(next, old...), v))
}

// El is the result of Line and Bar.
type El struct {
	series  []Series
	bars    bool
	across  bool
	stacked bool
	area    bool
	label   string
	unit    string
	format  func(float64) string
	ranged  bool
	lo, hi  float64
	least   float64
	window  int
	names   reactive.Value[[]string]
	height  int
	classes []string
}

// Line returns a chart with one line for each series. The points of a
// series are spread over the width, the first at the start edge and the
// last at the end.
func Line(series ...Series) *El { return &El{series: series, height: 200} }

// Bar returns a chart with one bar for each value, the bars of several
// series side by side.
func Bar(series ...Series) *El { return &El{series: series, bars: true, height: 200} }

// Horizontal lays the bars of a bar chart on their side, the names at the
// start and the values along the bottom: the way to show a ranking, or
// names too long to fit under a bar.
func (c *El) Horizontal() *El { c.across = true; return c }

// Stacked puts the bars of the series of a bar chart one on top of the
// other, so that the height of the whole is their sum. Use it for the parts
// of a total; values below zero are taken as zero.
func (c *El) Stacked() *El { c.stacked = true; return c }

// Label names the chart for assistive technology. What a screen reader
// says is this name and, for each series, its last, lowest and highest
// value.
func (c *El) Label(text string) *El { c.label = text; return c }

// Area fills the space under each line.
func (c *El) Area() *El { c.area = true; return c }

// Range fixes the lowest and the highest value shown, as 0 and 100 are for
// a percentage. Without it the chart starts at zero and ends at a round
// number above the highest value, and changes as the values do.
func (c *El) Range(lo, hi float64) *El {
	if hi > lo {
		c.ranged, c.lo, c.hi = true, lo, hi
	}
	return c
}

// AtLeast makes the scale reach top even when every value is lower, and go
// past it when one is higher: a chart of what is nearly still does not look
// like one that jumps.
func (c *El) AtLeast(top float64) *El { c.least = top; return c }

// Window gives the chart room for this many points from the start: the ones
// there are stand at the end edge, and each new one pushes them, as in a
// monitor. Of more points only the last ones are shown.
func (c *El) Window(points int) *El { c.window = points; return c }

// lastOf returns the last n items of all, with fill in the place of the
// ones that are missing before them.
func lastOf[T any](all []T, n int, fill T) []T {
	if len(all) >= n {
		return all[len(all)-n:]
	}
	out := make([]T, 0, n)
	for len(out) < n-len(all) {
		out = append(out, fill)
	}
	return append(out, all...)
}

// Unit is written after every value: "%", " MB".
func (c *El) Unit(text string) *El { c.unit = text; return c }

// Format sets how a value is written, in the place of digits followed by
// the unit: a currency, a size in bytes, a duration.
func (c *El) Format(fn func(float64) string) *El { c.format = fn; return c }

// Labels names the points along the bottom: the months of a year, the
// hours of a day. A line chart with many points shows a few of the names,
// evenly spread.
func (c *El) Labels(names ...string) *El { return c.LabelsOf(reactive.NewSignalFunc(names, nil)) }

// LabelsOf is Labels with names that change, as the times of the readings
// of a chart that moves do.
func (c *El) LabelsOf(names reactive.Value[[]string]) *El { c.names = names; return c }

// Height sets the height of the area where the values are drawn, in pixels
// (default 200). The width is the room the chart is given.
func (c *El) Height(px int) *El { c.height = max(px, 40); return c }

// Class adds CSS classes.
func (c *El) Class(names ...string) *El { c.classes = append(c.classes, names...); return c }

// box is the size of the drawing in its own units. The drawing is
// stretched to the room it has, so the units are not pixels.
const box = 1000

// write says how the chart writes a value.
func (c *El) write(v float64) string {
	if c.format != nil {
		return c.format(v)
	}
	return plain(v) + c.unit
}

// at is where a value is in the height of the drawing, from the top.
func (s span) at(v float64) int {
	y := box - int((v-s.lo)/(s.hi-s.lo)*box+0.5)
	return min(max(y, 0), box)
}

// count is how many points the longest series has.
func (c *El) count() int {
	n := 0
	for _, s := range c.series {
		n = max(n, len(s.Values.Get()))
	}
	return n
}

// x is where the point i of n is in the width of the drawing: at the edges
// in a line chart, in the middle of its place in a bar chart.
func (c *El) x(i, n int) int {
	if c.bars {
		return (2*i + 1) * box / (2 * max(n, 1))
	}
	if n < 2 {
		return box / 2
	}
	return i * box / (n - 1)
}

// line is the path of a series as a line, and under is the same with the
// space down to zero closed.
func (c *El) line(values []float64, s span, under bool) string {
	var d []byte
	n, first, last := len(values), -1, 0
	for i, v := range values {
		if v != v {
			continue
		}
		x := c.x(i, n)
		if first < 0 {
			first = x
			d = append(d, 'M')
		} else {
			d = append(d, 'L')
		}
		last = x
		d = strconv.AppendInt(d, int64(x), 10)
		d = append(d, ',')
		d = strconv.AppendInt(d, int64(s.at(v)), 10)
	}
	if under && first >= 0 {
		zero := int64(s.at(0))
		d = append(d, 'L')
		d = strconv.AppendInt(d, int64(last), 10)
		d = append(d, ',')
		d = strconv.AppendInt(d, zero, 10)
		d = append(d, 'L')
		d = strconv.AppendInt(d, int64(first), 10)
		d = append(d, ',')
		d = strconv.AppendInt(d, zero, 10)
		d = append(d, 'Z')
	}
	return string(d)
}

// rects is the path of the bars of the series k of the chart. Each value
// has a place, of which the bars take seven tenths: shared by the series
// side by side, or whole for each when they are stacked.
func (c *El) rects(sets [][]float64, k int, s span) string {
	var d []byte
	n := c.count()
	if n == 0 {
		return ""
	}
	place := box * 10 / n // in tenths, so that many bars do not drift
	wide := place * 7 / 10
	if !c.stacked {
		wide /= len(c.series)
	}
	for i, v := range sets[k] {
		if v != v {
			continue
		}
		from, slot := 0.0, k
		if c.stacked {
			slot = 0
			if v < 0 {
				v = 0
			}
			for _, under := range sets[:k] {
				if i < len(under) && under[i] > 0 {
					from += under[i]
				}
			}
		}
		left := (i*place + place*15/100 + slot*wide) / 10
		right := (i*place + place*15/100 + (slot+1)*wide) / 10
		if len(c.series) > 1 && !c.stacked {
			right -= min(2, (right-left)/4) // a line of air between two series
		}
		a, b := s.at(from), s.at(from+v)
		if c.across {
			// The same bar on its side: values run from the start edge.
			d = bar(d, 'H', 'V', box-a, left, box-b, right)
			continue
		}
		d = bar(d, 'V', 'H', left, a, b, right)
	}
	return string(d)
}

// bar adds a rectangle to a path: from a corner, along one axis, then the
// other, and back.
func bar(d []byte, first, second byte, x, y, to, side int) []byte {
	d = append(d, 'M')
	d = strconv.AppendInt(d, int64(x), 10)
	d = append(d, ',')
	d = strconv.AppendInt(d, int64(y), 10)
	d = append(d, first)
	d = strconv.AppendInt(d, int64(to), 10)
	d = append(d, second)
	d = strconv.AppendInt(d, int64(side), 10)
	d = append(d, first)
	if first == 'V' {
		d = strconv.AppendInt(d, int64(y), 10)
	} else {
		d = strconv.AppendInt(d, int64(x), 10)
	}
	return append(d, 'Z')
}

// tenths writes v, which is in thousandths, as a percentage with one digit
// after the point.
func tenths(v int) string {
	return strconv.Itoa(v/10) + "." + strconv.Itoa(v%10) + "%"
}

// label is a name along the bottom and the point it is of.
type label struct {
	i    int
	text string
}

// shown picks the names written along the bottom: all of them under the
// bars, and in a line chart at most six, evenly spread, the first and the
// last among them.
func (c *El) shown() []label {
	names := c.names.Get()
	var out []label
	if c.bars || len(names) <= 6 {
		for i, t := range names {
			out = append(out, label{i, t})
		}
		return out
	}
	for k := 0; k < 6; k++ {
		i := k * (len(names) - 1) / 5
		out = append(out, label{i, names[i]})
	}
	return out
}

// Mount implements Component.
//
//go:noinline
func (c *El) Mount(ctx *core.Context) dom.Node {
	sc := ctx.Scope()
	if c.window > 0 {
		own := *c // the chart itself keeps its values, to be mounted again
		c = &own
		zero := 0.0
		none := zero / zero // not a number: a point that is not drawn
		series := make([]Series, len(c.series))
		for i, s := range c.series {
			values := s.Values
			s.Values = reactive.NewComputedFunc(sc, func() []float64 { return lastOf(values.Get(), c.window, none) }, nil, values)
			series[i] = s
		}
		c.series = series
		if names := c.names; names != nil {
			c.names = reactive.NewComputedFunc(sc, func() []string { return lastOf(names.Get(), c.window, "") }, nil, names)
		}
	}
	var deps []reactive.Source
	for _, s := range c.series {
		deps = append(deps, s.Values)
	}
	sets := func() [][]float64 {
		out := make([][]float64, len(c.series))
		for i, s := range c.series {
			out[i] = s.Values.Get()
		}
		return out
	}
	scale := reactive.NewComputed(sc, func() span {
		if c.ranged {
			return span{c.lo, c.hi, (c.hi - c.lo) / lines}
		}
		if c.bars && c.stacked {
			// What must fit is the sum at each place.
			sums := make([]float64, c.count())
			for _, set := range sets() {
				for i, v := range set {
					if v > 0 {
						sums[i] += v
					}
				}
			}
			return fit([][]float64{sums, {c.least}})
		}
		return fit(append(sets(), []float64{c.least}))
	}, deps...)
	moved := append(append([]reactive.Source{}, deps...), scale)

	// The series the pointer is on in the legend: the others step back.
	focus := reactive.NewSignal(-1)
	dim := func(k int) reactive.Value[bool] {
		return reactive.NewComputed(sc, func() bool { return focus.Get() >= 0 && focus.Get() != k }, focus)
	}

	// The drawing: the lines across, then each series.
	svg := html.SVG("svg").Class("sopro-chart-svg").
		Attr("viewBox", "0 0 "+strconv.Itoa(box)+" "+strconv.Itoa(box)).
		Attr("preserveAspectRatio", "none").Attr("aria-hidden", "true").Attr("focusable", "false")
	grid := ""
	for i := 0; i <= lines; i++ {
		if c.bars && c.across {
			grid += "M" + strconv.Itoa(i*box/lines) + ",0V" + strconv.Itoa(box)
			continue
		}
		grid += "M0," + strconv.Itoa(i*box/lines) + "H" + strconv.Itoa(box)
	}
	svg.Add(html.SVG("path").Class("sopro-chart-grid").Attr("d", grid))
	for k, s := range c.series {
		tone := "sopro-chart-s" + strconv.Itoa(k%6+1)
		switch {
		case c.bars:
			svg.Add(s.paint(html.SVG("path")).Class("sopro-chart-bar", tone).BindClass("is-dim", dim(k)).
				BindAttr("d", reactive.NewComputed(sc, func() string { return c.rects(sets(), k, scale.Get()) }, moved...)))
		default:
			if c.area {
				svg.Add(s.paint(html.SVG("path")).Class("sopro-chart-area", tone).BindClass("is-dim", dim(k)).
					BindAttr("d", reactive.NewComputed(sc, func() string { return c.line(s.Values.Get(), scale.Get(), true) }, moved...)))
			}
			svg.Add(s.paint(html.SVG("path")).Class("sopro-chart-line", tone).BindClass("is-dim", dim(k)).
				BindAttr("d", reactive.NewComputed(sc, func() string { return c.line(s.Values.Get(), scale.Get(), false) }, moved...)))
		}
	}

	// What the pointer or the arrows point at: -1 is nothing.
	at := reactive.NewSignal(-1)
	on := reactive.NewComputed(sc, func() bool { return at.Get() >= 0 && at.Get() < c.count() }, append(moved, at)...)
	left := reactive.NewComputed(sc, func() string {
		if !on.Get() {
			return "0%"
		}
		return tenths(c.x(at.Get(), c.count()))
	}, on, at)
	side := "left" // the edge the place of a value is measured from
	if c.bars && c.across {
		side = "top"
	}
	tip := html.Div().Class("sopro-chart-tip").
		BindStyle(side, left).
		BindClass("is-end", reactive.NewComputed(sc, func() bool { return on.Get() && c.x(at.Get(), c.count()) > box/2 }, on, at))
	if c.names != nil {
		tip.Add(html.Div(html.TextFunc(reactive.NewComputed(sc, func() string {
			if names := c.names.Get(); on.Get() && at.Get() < len(names) {
				return names[at.Get()]
			}
			return ""
		}, on, at, c.names), func(s string) string { return s })).Class("sopro-chart-tip-title"))
	}
	// Behind the bars of the value pointed at, a band as wide as its place.
	mark := html.Div().Class("sopro-chart-rule").BindStyle("left", left)
	if c.bars {
		length := "width"
		if c.across {
			length = "height"
		}
		mark = html.Div().Class("sopro-chart-band").
			BindStyle(side, reactive.NewComputed(sc, func() string {
				if !on.Get() {
					return "0%"
				}
				return tenths(at.Get() * box / c.count())
			}, on, at)).
			BindStyle(length, reactive.NewComputed(sc, func() string { return tenths(box / max(c.count(), 1)) }, deps...))
	}
	plot := html.Div(mark, svg).Class("sopro-chart-plot").
		Style("height", strconv.Itoa(c.height)+"px").
		BindClass("is-on", on)
	for k, s := range c.series {
		tone := "sopro-chart-s" + strconv.Itoa(k%6+1)
		value := reactive.NewComputed(sc, func() string {
			if v := s.Values.Get(); on.Get() && at.Get() < len(v) && v[at.Get()] == v[at.Get()] {
				return c.write(v[at.Get()])
			}
			return "–"
		}, on, at)
		tip.Add(html.Div(
			s.paint(html.Span()).Class("sopro-chart-key", tone),
			html.Span(html.Text(s.Name)).Class("sopro-chart-tip-name"),
			html.Span(html.TextFunc(value, func(s string) string { return s })).Class("sopro-chart-tip-value"),
		).Class("sopro-chart-tip-row"))
		if !c.bars {
			plot.Add(s.paint(html.Div()).Class("sopro-chart-dot", tone).BindStyle("left", left).
				BindStyle("top", reactive.NewComputed(sc, func() string {
					if v := s.Values.Get(); on.Get() && at.Get() < len(v) && v[at.Get()] == v[at.Get()] {
						return tenths(scale.Get().at(v[at.Get()]))
					}
					return "-100%"
				}, on, at, scale)))
		}
	}
	plot.Add(tip)

	// The plot is read as a picture, and answers the pointer and the arrows.
	plot.Attr("role", "img").Attr("tabindex", "0").
		BindAttr("aria-label", reactive.NewComputed(sc, func() string { return c.said() }, deps...))
	var node dom.Node
	point := func(e dom.Event) {
		n := c.count()
		x, y := e.Point()
		l, top, w, h := node.Box()
		if c.bars && c.across {
			x, l, w = y, top, h
		}
		if n == 0 || w <= 0 {
			return
		}
		var i int
		if c.bars {
			i = (x - l) * n / w
		} else {
			i = ((x-l)*(n-1)*2 + w) / (2 * w)
		}
		at.Set(min(max(i, 0), n-1))
	}
	plot.On("pointermove", point).On("pointerdown", point).
		On("pointerleave", func(dom.Event) { at.Set(-1) }).
		On("blur", func(dom.Event) { at.Set(-1) }).
		On("keydown", func(e dom.Event) {
			n, i := c.count(), at.Get()
			if n == 0 {
				return
			}
			switch e.Key() {
			case "ArrowRight", "ArrowDown":
				i = min(i+1, n-1)
			case "ArrowLeft", "ArrowUp":
				if i < 0 {
					i = n
				}
				i = max(i-1, 0)
			case "Home":
				i = 0
			case "End":
				i = n - 1
			case "Escape":
				i = -1
			default:
				return
			}
			e.PreventDefault()
			at.Set(i)
		}).
		Use(func(_ *core.Context, n dom.Node) { node = n })

	// The values of the lines: from the highest down beside the plot, or
	// from the lowest on under bars that lie on their side.
	across := c.bars && c.across
	ticks := html.Div().Attr("aria-hidden", "true")
	for i := 0; i <= lines; i++ {
		ticks.Add(html.Span(html.TextFunc(scale, func(s span) string {
			v := s.hi - float64(i)*(s.hi-s.lo)/lines
			if across {
				v = s.lo + float64(i)*(s.hi-s.lo)/lines
			}
			if c.format != nil {
				return c.format(v)
			}
			return fixed(v, s.decimals()) + c.unit
		})))
	}
	names := html.Div().Attr("aria-hidden", "true")
	if c.names != nil {
		shown := reactive.NewComputedFunc(sc, c.shown, nil, c.names)
		names.Add(core.For(shown, func(l label) label { return l }, func(l label) core.Component {
			return html.Span(html.Text(l.text))
		}))
	}
	var frame *html.Element
	switch {
	case across:
		frame = html.Div(names.Class("sopro-chart-names"), plot, ticks.Class("sopro-chart-x")).Class("sopro-chart-frame")
	case c.names != nil:
		frame = html.Div(ticks.Class("sopro-chart-y"), plot, names.Class("sopro-chart-x")).Class("sopro-chart-frame")
	default:
		frame = html.Div(ticks.Class("sopro-chart-y"), plot).Class("sopro-chart-frame")
	}

	root := html.El("figure").Class("sopro-chart").Class(c.classes...)
	if c.bars {
		root.Class("sopro-chart--bar")
	}
	if across {
		root.Class("sopro-chart--across")
	}
	if len(c.series) > 1 {
		legend := html.Div().Class("sopro-chart-legend").Attr("aria-hidden", "true")
		for k, s := range c.series {
			legend.Add(html.Span(s.paint(html.Span()).Class("sopro-chart-key", "sopro-chart-s"+strconv.Itoa(k%6+1)), html.Text(s.Name)).
				BindClass("is-dim", dim(k)).
				On("pointerenter", func(dom.Event) { focus.Set(k) }).
				On("pointerleave", func(dom.Event) { focus.Set(-1) }))
		}
		root.Add(legend)
	}
	return root.Add(frame).Mount(ctx)
}

// said is what a screen reader says of the chart: its name and, for each
// series, the last value and the range it moved in.
func (c *El) said() string {
	out := c.label
	for _, s := range c.series {
		values := s.Values.Get()
		lo, hi, last, any := 0.0, 0.0, 0.0, false
		for _, v := range values {
			if v != v {
				continue
			}
			if !any || v < lo {
				lo = v
			}
			if !any || v > hi {
				hi = v
			}
			last, any = v, true
		}
		if out != "" {
			out += ". "
		}
		if s.Name != "" {
			out += s.Name + ": "
		}
		if !any {
			out += "–"
			continue
		}
		out += c.write(last) + " (" + c.write(lo) + " – " + c.write(hi) + ")"
	}
	return out
}

// SparkEl is the result of Spark.
type SparkEl struct {
	values  reactive.Value[[]float64]
	label   string
	classes []string
}

// Spark returns a line with no axes and no names, as wide as its room and
// as tall as a line of text and a half: the trend of a number, beside the
// number. It is drawn between the lowest and the highest of its values.
func Spark(values reactive.Value[[]float64]) *SparkEl { return &SparkEl{values: values} }

// Label names the line for assistive technology. Without it the line is
// decoration, and the number beside it says what matters.
func (s *SparkEl) Label(text string) *SparkEl { s.label = text; return s }

// Class adds CSS classes.
func (s *SparkEl) Class(names ...string) *SparkEl { s.classes = append(s.classes, names...); return s }

// Mount implements Component.
//
//go:noinline
func (s *SparkEl) Mount(ctx *core.Context) dom.Node {
	c := &El{}
	svg := html.SVG("svg").Class("sopro-spark").Class(s.classes...).
		Attr("viewBox", "0 0 "+strconv.Itoa(box)+" "+strconv.Itoa(box)).
		Attr("preserveAspectRatio", "none").Attr("focusable", "false")
	if s.label != "" {
		svg.Attr("role", "img").Attr("aria-label", s.label)
	} else {
		svg.Attr("aria-hidden", "true")
	}
	svg.Add(html.SVG("path").Class("sopro-chart-line", "sopro-chart-s1").
		BindAttr("d", reactive.NewComputed(ctx.Scope(), func() string {
			values := s.values.Get()
			lo, hi, any := 0.0, 0.0, false
			for _, v := range values {
				if v != v {
					continue
				}
				if !any || v < lo {
					lo = v
				}
				if !any || v > hi {
					hi = v
				}
				any = true
			}
			if hi == lo {
				lo, hi = lo-1, hi+1
			}
			// A tenth of air above and below, so that the line is not cut.
			pad := (hi - lo) / 10
			return c.line(values, span{lo - pad, hi + pad, 0}, false)
		}, s.values)))
	return svg.Mount(ctx)
}
