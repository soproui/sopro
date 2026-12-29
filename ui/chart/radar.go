package chart

import (
	"math"
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
)

// RadarEl is the result of Radar.
type RadarEl struct {
	series  []Series
	names   reactive.Value[[]string]
	label   string
	unit    string
	format  func(float64) string
	ranged  bool
	lo, hi  float64
	size    int
	classes []string
}

// Radar returns a web: an axis for each name, all leaving the same center,
// and for each series a shape that reaches along each axis as far as its
// value. It shows at a glance where something is strong and where it is
// weak, and how two things compare over the same few measures.
//
// Labels names the axes; every series has one value for each. The axes
// share one scale, so use it for measures of the same kind, such as scores
// from 0 to 10. A web wants at least three axes.
func Radar(series ...Series) *RadarEl { return &RadarEl{series: series, size: 280} }

// Labels names the axes, clockwise from the top.
func (r *RadarEl) Labels(names ...string) *RadarEl {
	return r.LabelsOf(reactive.NewSignalFunc(names, nil))
}

// LabelsOf is Labels with names that change.
func (r *RadarEl) LabelsOf(names reactive.Value[[]string]) *RadarEl { r.names = names; return r }

// Label names the chart for assistive technology. What a screen reader
// says is this name and, for each series, its value on each axis.
func (r *RadarEl) Label(text string) *RadarEl { r.label = text; return r }

// Range fixes the value at the center and the value at the edge, as 0 and
// 10 are for a score. Without it the web starts at zero and ends at a round
// number above the highest value.
func (r *RadarEl) Range(lo, hi float64) *RadarEl {
	if hi > lo {
		r.ranged, r.lo, r.hi = true, lo, hi
	}
	return r
}

// Unit is written after every value.
func (r *RadarEl) Unit(text string) *RadarEl { r.unit = text; return r }

// Format sets how a value is written, in the place of digits followed by
// the unit.
func (r *RadarEl) Format(fn func(float64) string) *RadarEl { r.format = fn; return r }

// Size sets the width and the height of the web, in pixels (default 280).
// The names of the axes are written around it.
func (r *RadarEl) Size(px int) *RadarEl { r.size = max(px, 80); return r }

// Class adds CSS classes.
func (r *RadarEl) Class(names ...string) *RadarEl { r.classes = append(r.classes, names...); return r }

func (r *RadarEl) write(v float64) string {
	if r.format != nil {
		return r.format(v)
	}
	return plain(v) + r.unit
}

// axes is how many axes the web has: one for each name, or for each value
// of the longest series when there are no names.
func (r *RadarEl) axes() int {
	n := 0
	if r.names != nil {
		n = len(r.names.Get())
	}
	if n == 0 {
		for _, s := range r.series {
			n = max(n, len(s.Values.Get()))
		}
	}
	return n
}

// spoke is the point at a part of the way (0 at the center, 1 at the edge)
// along the axis i of n, in the units of the drawing. The first axis points
// up and the others follow clockwise.
func spoke(i, n int, part float64) (x, y int) {
	angle := 2 * math.Pi * float64(i) / float64(max(n, 1))
	reach := part * box / 2
	return box/2 + int(math.Round(reach*math.Sin(angle))), box/2 - int(math.Round(reach*math.Cos(angle)))
}

// shape is the closed path through the points that part gives for each of
// the n axes.
func shape(n int, part func(i int) float64) string {
	var d []byte
	for i := 0; i < n; i++ {
		x, y := spoke(i, n, part(i))
		if i == 0 {
			d = append(d, 'M')
		} else {
			d = append(d, 'L')
		}
		d = strconv.AppendInt(d, int64(x), 10)
		d = append(d, ',')
		d = strconv.AppendInt(d, int64(y), 10)
	}
	if n > 0 {
		d = append(d, 'Z')
	}
	return string(d)
}

// part is how far along an axis the value v is, for a span.
func (s span) part(v float64) float64 {
	if v != v {
		return 0
	}
	return min(max((v-s.lo)/(s.hi-s.lo), 0), 1)
}

// Mount implements Component.
//
//go:noinline
func (r *RadarEl) Mount(ctx *core.Context) dom.Node {
	sc := ctx.Scope()
	var deps []reactive.Source
	for _, s := range r.series {
		deps = append(deps, s.Values)
	}
	if r.names != nil {
		deps = append(deps, r.names)
	}
	scale := reactive.NewComputed(sc, func() span {
		if r.ranged {
			return span{r.lo, r.hi, (r.hi - r.lo) / lines}
		}
		sets := make([][]float64, len(r.series))
		for i, s := range r.series {
			sets[i] = s.Values.Get()
		}
		return fit(sets)
	}, deps...)
	moved := append(append([]reactive.Source{}, deps...), scale)
	count := reactive.NewComputed(sc, r.axes, deps...)

	focus := reactive.NewSignal(-1) // the series pointed at in the legend
	at := reactive.NewSignal(-1)    // the axis pointed at
	on := reactive.NewComputed(sc, func() bool { return at.Get() >= 0 && at.Get() < count.Get() }, at, count)

	svg := html.SVG("svg").Class("sopro-radar-svg").
		Attr("viewBox", "0 0 "+strconv.Itoa(box)+" "+strconv.Itoa(box)).
		Attr("aria-hidden", "true").Attr("focusable", "false")
	// The web: a ring at each line of the scale, and the axes.
	svg.Add(html.SVG("path").Class("sopro-chart-grid").BindAttr("d", reactive.NewComputed(sc, func() string {
		n := count.Get()
		d := ""
		for ring := 1; ring <= lines; ring++ {
			d += shape(n, func(int) float64 { return float64(ring) / lines })
		}
		for i := 0; i < n; i++ {
			x, y := spoke(i, n, 1)
			d += "M" + strconv.Itoa(box/2) + "," + strconv.Itoa(box/2) + "L" + strconv.Itoa(x) + "," + strconv.Itoa(y)
		}
		return d
	}, count)))
	// The axis pointed at, drawn stronger.
	svg.Add(html.SVG("path").Class("sopro-radar-axis").BindAttr("d", reactive.NewComputed(sc, func() string {
		if !on.Get() {
			return ""
		}
		x, y := spoke(at.Get(), count.Get(), 1)
		return "M" + strconv.Itoa(box/2) + "," + strconv.Itoa(box/2) + "L" + strconv.Itoa(x) + "," + strconv.Itoa(y)
	}, on, at, count)))
	for k, s := range r.series {
		svg.Add(s.paint(html.SVG("path")).Class("sopro-radar-shape", "sopro-chart-s"+strconv.Itoa(k%6+1)).
			BindClass("is-dim", reactive.NewComputed(sc, func() bool { return focus.Get() >= 0 && focus.Get() != k }, focus)).
			BindClass("is-hot", reactive.NewComputed(sc, func() bool { return focus.Get() == k }, focus)).
			BindAttr("d", reactive.NewComputed(sc, func() string {
				values, sp := s.Values.Get(), scale.Get()
				return shape(count.Get(), func(i int) float64 {
					if i < len(values) {
						return sp.part(values[i])
					}
					return 0
				})
			}, append(moved, count)...)))
	}

	// tenths of the way across the web, for what is placed over it.
	place := func(i int, part float64) (left, top string) {
		x, y := spoke(i, count.Get(), part)
		return tenths(x), tenths(y)
	}
	web := html.Div(svg).Class("sopro-radar-web").BindClass("is-on", on)
	// A point on each series, where it meets the axis pointed at.
	for k, s := range r.series {
		where := func(left bool) reactive.Value[string] {
			return reactive.NewComputed(sc, func() string {
				values := s.Values.Get()
				if !on.Get() || at.Get() >= len(values) {
					return "-100%"
				}
				l, t := place(at.Get(), scale.Get().part(values[at.Get()]))
				if left {
					return l
				}
				return t
			}, append(moved, on, at, count)...)
		}
		web.Add(s.paint(html.Div()).Class("sopro-chart-dot", "sopro-chart-s"+strconv.Itoa(k%6+1)).
			BindStyle("left", where(true)).BindStyle("top", where(false)))
	}
	// The names of the axes, around the web.
	if r.names != nil {
		type name struct {
			i, n int
			text string
		}
		shown := reactive.NewComputedFunc(sc, func() []name {
			names := r.names.Get()
			out := make([]name, len(names))
			for i, t := range names {
				out[i] = name{i, len(names), t}
			}
			return out
		}, nil, r.names)
		web.Add(core.For(shown, func(n name) name { return n }, func(n name) core.Component {
			return core.Func(func(ic *core.Context) core.Component {
				x, y := spoke(n.i, n.n, 1.08)
				el := html.Span(html.Text(n.text)).Class("sopro-radar-name").
					Style("left", tenths(x)).Style("top", tenths(y)).
					BindClass("is-hot", reactive.NewComputed(ic.Scope(), func() bool { return at.Get() == n.i }, at))
				// A name leans away from the web: to the side it is on.
				switch {
				case x > box/2+box/20:
					el.Class("is-after")
				case x < box/2-box/20:
					el.Class("is-before")
				}
				if y > box/2+box/20 {
					el.Class("is-under")
				} else if y < box/2-box/20 {
					el.Class("is-over")
				}
				return el
			})
		}))
	}
	// The values on the axis pointed at, written under the web so that
	// they cover nothing of it.
	tip := html.Div().Class("sopro-chart-tip", "sopro-radar-tip").Attr("aria-hidden", "true")
	if r.names != nil {
		tip.Add(html.Div(html.TextFunc(reactive.NewComputed(sc, func() string {
			if names := r.names.Get(); on.Get() && at.Get() < len(names) {
				return names[at.Get()]
			}
			return ""
		}, on, at, r.names), func(s string) string { return s })).Class("sopro-chart-tip-title"))
	}
	for k, s := range r.series {
		value := reactive.NewComputed(sc, func() string {
			if v := s.Values.Get(); on.Get() && at.Get() < len(v) && v[at.Get()] == v[at.Get()] {
				return r.write(v[at.Get()])
			}
			return "–"
		}, append(moved, on, at)...)
		tip.Add(html.Div(
			s.paint(html.Span()).Class("sopro-chart-key", "sopro-chart-s"+strconv.Itoa(k%6+1)),
			html.Span(html.Text(s.Name)).Class("sopro-chart-tip-name"),
			html.Span(html.TextFunc(value, func(s string) string { return s })).Class("sopro-chart-tip-value"),
		).Class("sopro-chart-tip-row"))
	}

	// The web is read as a picture, and answers the pointer and the arrows:
	// the pointer picks the axis it is nearest to, by its angle.
	var node dom.Node
	point := func(e dom.Event) {
		n := count.Get()
		x, y := e.Point()
		l, t, w, h := node.Box()
		if n == 0 || w <= 0 || h <= 0 {
			return
		}
		dx, dy := float64(x-l)-float64(w)/2, float64(y-t)-float64(h)/2
		if dx*dx+dy*dy < 16 { // at the very center no axis is nearer
			return
		}
		turn := math.Atan2(dx, -dy) / (2 * math.Pi) // 0 up, clockwise, in turns
		if turn < 0 {
			turn++
		}
		at.Set(int(turn*float64(n)+0.5) % n)
	}
	web.Attr("role", "img").Attr("tabindex", "0").
		Style("width", strconv.Itoa(r.size)+"px").
		BindAttr("aria-label", reactive.NewComputed(sc, r.said, deps...)).
		On("pointermove", point).On("pointerdown", point).
		On("pointerleave", func(dom.Event) { at.Set(-1) }).
		On("blur", func(dom.Event) { at.Set(-1) }).
		On("keydown", func(e dom.Event) {
			n, i := count.Get(), at.Get()
			if n == 0 {
				return
			}
			switch e.Key() {
			case "ArrowRight", "ArrowDown":
				i = (i + 1) % n
			case "ArrowLeft", "ArrowUp":
				i = (max(i, 0) + n - 1) % n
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

	root := html.El("figure").Class("sopro-chart", "sopro-radar").Class(r.classes...)
	if len(r.series) > 1 {
		legend := html.Div().Class("sopro-chart-legend").Attr("aria-hidden", "true")
		for k, s := range r.series {
			legend.Add(html.Span(s.paint(html.Span()).Class("sopro-chart-key", "sopro-chart-s"+strconv.Itoa(k%6+1)), html.Text(s.Name)).
				BindClass("is-dim", reactive.NewComputed(sc, func() bool { return focus.Get() >= 0 && focus.Get() != k }, focus)).
				On("pointerenter", func(dom.Event) { focus.Set(k) }).
				On("pointerleave", func(dom.Event) { focus.Set(-1) }))
		}
		root.Add(legend)
	}
	return root.Add(html.Div(web).Class("sopro-radar-room"), tip).Mount(ctx)
}

// said is what a screen reader says of the web: its name and, for each
// series, its value on each axis.
func (r *RadarEl) said() string {
	out := r.label
	var names []string
	if r.names != nil {
		names = r.names.Get()
	}
	for _, s := range r.series {
		if out != "" {
			out += ". "
		}
		if s.Name != "" {
			out += s.Name + ": "
		}
		for i, v := range s.Values.Get() {
			if i > 0 {
				out += ", "
			}
			if i < len(names) {
				out += names[i] + " "
			}
			if v != v {
				out += "–"
				continue
			}
			out += r.write(v)
		}
	}
	return out
}
