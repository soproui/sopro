package ui

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui/icons"
)

// ---- Calendar ----

// CalendarEl is the result of Calendar.
type CalendarEl struct {
	value    reactive.Value[string]
	pick     func(iso string)
	locale   DateLocale
	min, max string
	disable  func(iso string) bool
	classes  []string
}

// Calendar returns a month shown in the page, not in a popover: for a
// booking screen or a filter that is always visible. value is the date
// marked, as YYYY-MM-DD or "", and pick is called with the date the user
// chooses. The keyboard is that of DatePicker.
func Calendar(value reactive.Value[string], pick func(iso string)) *CalendarEl {
	return &CalendarEl{value: value, pick: pick, locale: locale.Date}
}

// Locale sets the names, when they differ from the application's locale.
func (c *CalendarEl) Locale(l DateLocale) *CalendarEl { c.locale = l; return c }

// Min sets the earliest date that can be picked, as YYYY-MM-DD.
func (c *CalendarEl) Min(iso string) *CalendarEl { c.min = iso; return c }

// Max sets the latest date that can be picked, as YYYY-MM-DD.
func (c *CalendarEl) Max(iso string) *CalendarEl { c.max = iso; return c }

// Disable tells which dates cannot be picked, besides those outside Min
// and Max.
func (c *CalendarEl) Disable(fn func(iso string) bool) *CalendarEl { c.disable = fn; return c }

// Class adds CSS classes to the calendar.
func (c *CalendarEl) Class(names ...string) *CalendarEl {
	c.classes = append(c.classes, names...)
	return c
}

// Mount implements Component.
//
//go:noinline
func (c *CalendarEl) Mount(ctx *core.Context) dom.Node {
	return html.Div(calendarView(ctx, calendarOpts{
		locale:   c.locale,
		start:    parseISO(c.value.Get()),
		allowed:  func(v date) bool { return dateAllowed(v, c.min, c.max, c.disable) },
		selected: func() (date, date) { return parseISO(c.value.Get()), date{} },
		deps:     []reactive.Source{c.value},
		pick:     func(v date) { c.pick(v.iso()) },
	})).Class("sopro-calendar-inline").Class(c.classes...).Mount(ctx)
}

// ---- What the pickers without typing share ----

// pickerParts is a control that shows a value chosen in a popover: a
// read-only text, the button of the popover and, in it, a way to clear.
type pickerParts struct {
	text    reactive.Value[string] // what the control shows
	label   string                 // of the button
	class   string                 // of the panel
	content func(pctx *core.Context, done func()) core.Component
	clear   func()
	control *html.Ref
}

func pickerControl(p fieldFrame, parts pickerParts) core.Component {
	open := reactive.NewSignal(false)
	done := func() {
		open.Set(false)
		if n, ok := parts.control.Node(); ok {
			n.Focus()
		}
	}
	popover := Popover(icons.Calendar(), core.Func(func(pctx *core.Context) core.Component {
		return VBox(
			parts.content(pctx, done),
			HBox(Button(locale.Clear).Variant(Ghost).Size(Small).OnClick(func() {
				parts.clear()
				done()
			})).Justify(JustifyEnd),
		).Gap(8)
	})).Label(parts.label).Open(open).Class("sopro-calendar", parts.class)
	popover.focus = func(panel dom.Node) bool {
		for _, n := range panel.Focusables() {
			if n.Attr("data-cursor") == "true" || n.Attr("aria-pressed") == "true" {
				n.Focus()
				return true
			}
		}
		return false
	}
	// The text cannot be typed: the control opens the popover, as its
	// button does.
	input := p.decorate(html.Input("text").Class("sopro-input", "sopro-date-input").ID(p.id).
		Attr("readonly", "").Attr("autocomplete", "off").Ref(parts.control)).
		BindProp("value", parts.text).
		On("click", func(e dom.Event) {
			// The popover closes on a click outside it, and this control
			// is outside: the click that opens it must not get there.
			e.StopPropagation()
			open.Set(true)
		}).
		On("keydown", func(e dom.Event) {
			if k := e.Key(); k == "ArrowDown" || k == "Enter" {
				e.PreventDefault()
				open.Set(true)
			}
		})
	return html.Div(input, popover).Class("sopro-input-group", "sopro-date")
}

// ---- Range of dates ----

// DatePreset is a ready-made range offered beside the calendar of a
// DateRangePicker. Range receives today as YYYY-MM-DD.
type DatePreset struct {
	Label string
	Range func(today string) (from, to string)
}

// LastDays is the preset of the n days that end today.
func LastDays(label string, n int) DatePreset {
	return DatePreset{label, func(today string) (string, string) {
		return fromDays(parseISO(today).days() - n + 1).iso(), today
	}}
}

// ThisMonth is the preset from the first to the last day of this month.
func ThisMonth(label string) DatePreset {
	return DatePreset{label, func(today string) (string, string) { return monthRange(parseISO(today)) }}
}

// LastMonth is the preset of the whole month before this one.
func LastMonth(label string) DatePreset {
	return DatePreset{label, func(today string) (string, string) {
		t := parseISO(today)
		t.d = 1
		return monthRange(t.addMonths(-1))
	}}
}

func monthRange(d date) (string, string) {
	return date{d.y, d.m, 1}.iso(), date{d.y, d.m, daysIn(d.y, d.m)}.iso()
}

// DateRangeEl is the result of DateRangePicker.
type DateRangeEl struct {
	fieldBase[*DateRangeEl]
	from, to *Field[string]
	locale   DateLocale
	min, max string
	disable  func(iso string) bool
	presets  []DatePreset
}

// DateRangePicker returns a control for two dates, the start and the end
// of a period, each in its own field as YYYY-MM-DD. The control shows both
// and opens a calendar: the first click is one end, the second the other,
// in either order. The message shown is that of from, or else that of to.
func DateRangePicker(from, to *Field[string]) *DateRangeEl {
	d := &DateRangeEl{from: from, to: to, locale: locale.Date}
	d.self = d
	return d
}

// Locale sets the format and the names, when they differ from those of the
// application's locale.
func (d *DateRangeEl) Locale(l DateLocale) *DateRangeEl { d.locale = l; return d }

// Min sets the earliest date that can be picked, as YYYY-MM-DD.
func (d *DateRangeEl) Min(iso string) *DateRangeEl { d.min = iso; return d }

// Max sets the latest date that can be picked, as YYYY-MM-DD.
func (d *DateRangeEl) Max(iso string) *DateRangeEl { d.max = iso; return d }

// Disable tells which dates cannot be an end of the range. Days inside a
// range are not checked.
func (d *DateRangeEl) Disable(fn func(iso string) bool) *DateRangeEl { d.disable = fn; return d }

// Presets offers ready-made ranges beside the calendar: LastDays,
// ThisMonth, LastMonth or your own.
func (d *DateRangeEl) Presets(presets ...DatePreset) *DateRangeEl { d.presets = presets; return d }

// Mount implements Component.
//
//go:noinline
func (d *DateRangeEl) Mount(ctx *core.Context) dom.Node {
	from, to, l := d.from, d.to, d.locale
	sc := ctx.Scope()
	shown := reactive.NewComputed(sc, func() string {
		if msg := from.shown.Get(); msg != "" {
			return msg
		}
		return to.shown.Get()
	}, from.shown, to.shown)
	text := reactive.NewComputed(sc, func() string {
		a, b := parseISO(from.Get()), parseISO(to.Get())
		if !a.valid() && !b.valid() {
			return ""
		}
		return l.format(a) + " – " + l.format(b)
	}, from, to)
	set := func(a, b string) {
		reactive.Batch(func() {
			from.Set(a)
			to.Set(b)
		})
	}
	var control html.Ref
	root := d.frame(ctx, shown, func(p fieldFrame) core.Component {
		return pickerControl(p, pickerParts{
			text: text, label: l.Open, class: "sopro-calendar--range", control: &control,
			clear: func() { set("", "") },
			content: func(pctx *core.Context, done func()) core.Component {
				// first is the end already clicked, as a day number; 0 before it.
				first := reactive.NewSignal(0)
				cal := calendarView(pctx, calendarOpts{
					locale:  l,
					start:   parseISO(from.Get()),
					allowed: func(v date) bool { return dateAllowed(v, d.min, d.max, d.disable) },
					selected: func() (date, date) {
						if n := first.Get(); n != 0 {
							return fromDays(n), date{}
						}
						return parseISO(from.Get()), parseISO(to.Get())
					},
					deps: []reactive.Source{first, from, to},
					pick: func(v date) {
						n := first.Get()
						if n == 0 {
							first.Set(v.days())
							return
						}
						a, b := fromDays(n), v
						if b.days() < a.days() {
							a, b = b, a
						}
						set(a.iso(), b.iso())
						done()
					},
				})
				if len(d.presets) == 0 {
					return cal
				}
				list := html.Div().Class("sopro-calendar-presets")
				ty, tm, td := dom.Today()
				today := date{ty, tm, td}.iso()
				for _, preset := range d.presets {
					list.Add(Button(preset.Label).Variant(Ghost).Size(Small).OnClick(func() {
						set(preset.Range(today))
						done()
					}))
				}
				return HBox(list, cal).Gap(12).Wrap()
			},
		})
	})
	attach(ctx, from, &control, d.disabled)
	attach(ctx, to, &control, d.disabled)
	return root.Mount(ctx)
}

// ---- Month ----

// MonthEl is the result of MonthPicker.
type MonthEl struct {
	fieldBase[*MonthEl]
	f        *Field[string]
	locale   DateLocale
	min, max string
}

// MonthPicker returns a control for a month of a year: a competence, a
// billing period. The field holds it as YYYY-MM, or "".
func MonthPicker(f *Field[string]) *MonthEl {
	m := &MonthEl{f: f, locale: locale.Date}
	m.self = m
	return m
}

// Locale sets the names, when they differ from the application's locale.
func (m *MonthEl) Locale(l DateLocale) *MonthEl { m.locale = l; return m }

// Min sets the earliest month that can be picked, as YYYY-MM.
func (m *MonthEl) Min(month string) *MonthEl { m.min = month; return m }

// Max sets the latest month that can be picked, as YYYY-MM.
func (m *MonthEl) Max(month string) *MonthEl { m.max = month; return m }

// Mount implements Component.
//
//go:noinline
func (m *MonthEl) Mount(ctx *core.Context) dom.Node {
	f, l := m.f, m.locale
	value := func() date { return parseISO(f.Get() + "-01") }
	text := reactive.NewComputed(ctx.Scope(), func() string {
		v := value()
		if !v.valid() {
			return ""
		}
		return l.Months[v.m-1] + " " + strconv.Itoa(v.y)
	}, f)
	var control html.Ref
	root := m.frame(ctx, f.shown, func(p fieldFrame) core.Component {
		return pickerControl(p, pickerParts{
			text: text, label: l.Open, control: &control,
			clear: func() { f.Set("") },
			content: func(pctx *core.Context, done func()) core.Component {
				return calendarView(pctx, calendarOpts{
					locale: l, depth: calMonths, start: value(),
					months: func(y, mo int) bool {
						v := pad(y, 4) + "-" + pad(mo, 2)
						return (m.min == "" || v >= m.min) && (m.max == "" || v <= m.max)
					},
					selected: func() (date, date) { return value(), date{} },
					pick: func(v date) {
						f.Set(pad(v.y, 4) + "-" + pad(v.m, 2))
						done()
					},
				})
			},
		})
	})
	attach(ctx, f, &control, m.disabled)
	return root.Mount(ctx)
}

// ---- Year ----

// YearEl is the result of YearPicker.
type YearEl struct {
	fieldBase[*YearEl]
	f        *Field[int]
	locale   DateLocale
	min, max int
}

// YearPicker returns a control for a year. The field holds the year, or 0
// when there is none.
func YearPicker(f *Field[int]) *YearEl {
	y := &YearEl{f: f, locale: locale.Date}
	y.self = y
	return y
}

// Min sets the earliest year that can be picked.
func (y *YearEl) Min(year int) *YearEl { y.min = year; return y }

// Max sets the latest year that can be picked.
func (y *YearEl) Max(year int) *YearEl { y.max = year; return y }

// Mount implements Component.
//
//go:noinline
func (y *YearEl) Mount(ctx *core.Context) dom.Node {
	f := y.f
	value := func() date {
		if v := f.Get(); v > 0 {
			return date{v, 1, 1}
		}
		return date{}
	}
	text := reactive.NewComputed(ctx.Scope(), func() string {
		if v := f.Get(); v > 0 {
			return strconv.Itoa(v)
		}
		return ""
	}, f)
	var control html.Ref
	root := y.frame(ctx, f.shown, func(p fieldFrame) core.Component {
		return pickerControl(p, pickerParts{
			text: text, label: y.locale.Open, control: &control,
			clear: func() { f.Set(0) },
			content: func(pctx *core.Context, done func()) core.Component {
				return calendarView(pctx, calendarOpts{
					locale: y.locale, depth: calYears, start: value(),
					years:    func(v int) bool { return (y.min == 0 || v >= y.min) && (y.max == 0 || v <= y.max) },
					selected: func() (date, date) { return value(), date{} },
					pick: func(v date) {
						f.Set(v.y)
						done()
					},
				})
			},
		})
	})
	attach(ctx, f, &control, y.disabled)
	return root.Mount(ctx)
}
