package chart

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
)

// PieEl is the result of Pie.
type PieEl struct {
	values  reactive.Value[[]float64]
	names   reactive.Value[[]string]
	label   string
	unit    string
	format  func(float64) string
	donut   bool
	size    int
	classes []string
}

// Pie returns a circle cut in slices, one for each value, each as large as
// its share of the sum. Beside it, each slice is named with its value and
// its share: that list is what is read, by eyes and by a screen reader, so
// a pie never asks anyone to compare angles to know a number.
//
// The values come from a series: chart.Fixed for values that do not
// change, chart.Of for a signal the pie follows. The name of the series is
// not shown; Labels names the slices. Values that are not above zero have
// no slice.
func Pie(series Series) *PieEl { return &PieEl{values: series.Values, size: 160} }

// Donut leaves the middle of the pie open and writes the sum there.
func (p *PieEl) Donut() *PieEl { p.donut = true; return p }

// Labels names the slices, in the order of the values.
func (p *PieEl) Labels(names ...string) *PieEl { return p.LabelsOf(reactive.NewSignalFunc(names, nil)) }

// LabelsOf is Labels with names that change.
func (p *PieEl) LabelsOf(names reactive.Value[[]string]) *PieEl { p.names = names; return p }

// Label names the chart for assistive technology.
func (p *PieEl) Label(text string) *PieEl { p.label = text; return p }

// Unit is written after every value: "%", " MB".
func (p *PieEl) Unit(text string) *PieEl { p.unit = text; return p }

// Format sets how a value is written, in the place of digits followed by
// the unit.
func (p *PieEl) Format(fn func(float64) string) *PieEl { p.format = fn; return p }

// Size sets the width and the height of the circle, in pixels (default
// 160).
func (p *PieEl) Size(px int) *PieEl { p.size = max(px, 40); return p }

// Class adds CSS classes.
func (p *PieEl) Class(names ...string) *PieEl { p.classes = append(p.classes, names...); return p }

func (p *PieEl) write(v float64) string {
	if p.format != nil {
		return p.format(v)
	}
	return plain(v) + p.unit
}

// round is the length of the circle in the units the slices are measured
// in: the browser is told so, and no angle is ever calculated.
const round = 1000

// slice is one part of a pie: which value it is of, where it starts along
// the circle and how long it is, and what is written of it.
type slice struct {
	i, start, length  int
	name, value, part string
}

// slices cuts the circle among the values that are above zero.
func (p *PieEl) slices() []slice {
	values := p.values.Get()
	var names []string
	if p.names != nil {
		names = p.names.Get()
	}
	sum := 0.0
	for _, v := range values {
		if v > 0 {
			sum += v
		}
	}
	var out []slice
	done := 0.0
	for i, v := range values {
		if !(v > 0) {
			continue
		}
		s := slice{i: i, start: int(done/sum*round + 0.5), value: p.write(v), part: share(v, sum)}
		done += v
		s.length = int(done/sum*round+0.5) - s.start
		if i < len(names) {
			s.name = names[i]
		}
		out = append(out, s)
	}
	return out
}

// share writes what part v is of sum, as a percentage with at most one
// digit after the point.
func share(v, sum float64) string {
	out := fixed(v*100/sum, 1)
	if out[len(out)-1] == '0' {
		out = out[:len(out)-2]
	}
	return out + "%"
}

// Mount implements Component.
//
//go:noinline
func (p *PieEl) Mount(ctx *core.Context) dom.Node {
	sc := ctx.Scope()
	deps := []reactive.Source{p.values}
	if p.names != nil {
		deps = append(deps, p.names)
	}
	parts := reactive.NewComputedFunc(sc, p.slices, nil, deps...)

	// A slice is a piece of the line of a circle, as thick as the pie: the
	// whole radius for a pie, a part of it for a donut.
	radius, thick := "25", "50"
	if p.donut {
		radius, thick = "40", "20"
	}
	svg := html.SVG("svg").Class("sopro-pie-svg").Attr("viewBox", "0 0 100 100").
		Attr("aria-hidden", "true").Attr("focusable", "false").
		Style("width", strconv.Itoa(p.size)+"px") // as tall as wide, by the style sheet
	// The slice the pointer is on, in the circle or in the list: -1 is none.
	// It comes forward and the others step back.
	hot := reactive.NewSignal(-1)
	lit := func(el *html.Element, ic *core.Context, i int) *html.Element {
		return el.
			BindClass("is-hot", reactive.NewComputed(ic.Scope(), func() bool { return hot.Get() == i }, hot)).
			BindClass("is-dim", reactive.NewComputed(ic.Scope(), func() bool { return hot.Get() >= 0 && hot.Get() != i }, hot)).
			On("pointerenter", func(dom.Event) { hot.Set(i) }).
			On("pointerleave", func(dom.Event) {
				if hot.Get() == i {
					hot.Set(-1)
				}
			})
	}
	svg.Add(core.For(parts, func(s slice) slice { return s }, func(s slice) core.Component {
		return core.Func(func(ic *core.Context) core.Component {
			length := s.length
			if len(parts.Get()) > 1 {
				length = max(length-3, 1) // a line of air between two slices
			}
			return lit(html.SVG("circle"), ic, s.i).
				Class("sopro-pie-slice", "sopro-chart-s"+strconv.Itoa(s.i%6+1)).
				Attr("cx", "50").Attr("cy", "50").Attr("r", radius).Attr("stroke-width", thick).
				Attr("pathLength", strconv.Itoa(round)).
				Attr("stroke-dasharray", strconv.Itoa(length)+" "+strconv.Itoa(round)).
				Attr("stroke-dashoffset", strconv.Itoa(-s.start))
		})
	}))
	circle := html.Div(svg).Class("sopro-pie-circle")
	if p.donut {
		// The middle says the sum, or the slice pointed at.
		shown := append([]reactive.Source{hot}, deps...)
		pointed := func() (slice, bool) {
			for _, s := range parts.Get() {
				if s.i == hot.Get() {
					return s, true
				}
			}
			return slice{}, false
		}
		circle.Add(html.Div(
			html.Span(html.TextFunc(reactive.NewComputed(sc, func() string {
				if s, ok := pointed(); ok {
					return s.value
				}
				sum := 0.0
				for _, v := range p.values.Get() {
					if v > 0 {
						sum += v
					}
				}
				return p.write(sum)
			}, shown...), func(s string) string { return s })).Class("sopro-pie-total"),
			html.Span(html.TextFunc(reactive.NewComputed(sc, func() string {
				if s, ok := pointed(); ok {
					return s.name + " · " + s.part
				}
				return ""
			}, shown...), func(s string) string { return s })).Class("sopro-pie-about"),
		).Class("sopro-pie-middle").Attr("aria-hidden", "true"))
	}

	list := html.Ul(core.For(parts, func(s slice) slice { return s }, func(s slice) core.Component {
		return core.Func(func(ic *core.Context) core.Component {
			return lit(html.Li(
				html.Span().Class("sopro-chart-key", "sopro-chart-s"+strconv.Itoa(s.i%6+1)),
				html.Span(html.Text(s.name)).Class("sopro-pie-name"),
				html.Span(html.Text(s.value)).Class("sopro-pie-value"),
				html.Span(html.Text(s.part)).Class("sopro-pie-part"),
			), ic, s.i)
		})
	})).Class("sopro-pie-list")

	root := html.El("figure", circle, list).Class("sopro-chart", "sopro-pie").Class(p.classes...)
	if p.label != "" {
		root.Attr("role", "group").Attr("aria-label", p.label)
	}
	return root.Mount(ctx)
}
