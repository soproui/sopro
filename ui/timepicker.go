package ui

import (
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui/icons"
)

// parseTime reads a time of day typed with or without the colon: "9",
// "930", "9:30", "09:30". It returns minutes since midnight.
func parseTime(text string) (minutes int, ok bool) {
	text = strings.TrimSpace(text)
	h, m, digits, colon := 0, 0, 0, -1
	for i := 0; i < len(text); i++ {
		switch ch := text[i]; {
		case ch == ':' && colon < 0 && digits > 0:
			colon = digits
		case ch >= '0' && ch <= '9' && digits < 4:
			digits++
			if colon >= 0 {
				m = m*10 + int(ch-'0')
			} else {
				h = h*10 + int(ch-'0')
			}
		default:
			return 0, false
		}
	}
	switch {
	case digits == 0:
		return 0, false
	case colon < 0 && digits > 2: // "930", "0930"
		h, m = h/100, h%100
	case colon >= 0 && digits-colon != 2:
		return 0, false
	}
	if h > 23 || m > 59 {
		return 0, false
	}
	return h*60 + m, true
}

func formatTime(minutes int) string { return pad(minutes/60, 2) + ":" + pad(minutes%60, 2) }

// TimeEl is the result of TimePicker.
type TimeEl struct {
	fieldBase[*TimeEl]
	f        *Field[string]
	step     int
	min, max string
}

// TimePicker returns a control for a time of day, in 24 hours: a text
// control where it can be typed, with or without the colon, and a button
// that opens a list of times. The field holds HH:MM, or "".
func TimePicker(f *Field[string]) *TimeEl {
	t := &TimeEl{f: f, step: 30}
	t.self = t
	return t
}

// Step sets the interval between the times of the list, in minutes
// (default 30). Any minute can still be typed.
func (t *TimeEl) Step(minutes int) *TimeEl { t.step = max(minutes, 1); return t }

// Min sets the earliest time accepted, as HH:MM.
func (t *TimeEl) Min(hhmm string) *TimeEl { t.min = hhmm; return t }

// Max sets the latest time accepted, as HH:MM.
func (t *TimeEl) Max(hhmm string) *TimeEl { t.max = hhmm; return t }

func (t *TimeEl) allowed(v string) bool {
	return (t.min == "" || v >= t.min) && (t.max == "" || v <= t.max)
}

// Mount implements Component.
//
//go:noinline
func (t *TimeEl) Mount(ctx *core.Context) dom.Node {
	f := t.f
	var control html.Ref
	open := reactive.NewSignal(false)
	setText := func() {
		if n, ok := control.Node(); ok {
			n.SetProp("value", f.Get())
		}
	}
	popover := Popover(icons.Clock(), core.Func(func(*core.Context) core.Component {
		list := html.Div().Class("sopro-time-list").Attr("role", "group")
		for m := 0; m < 24*60; m += t.step {
			v := formatTime(m)
			if !t.allowed(v) {
				continue
			}
			b := html.Button(html.Text(v)).Class("sopro-menu-item", "sopro-time").Attr("type", "button").
				OnClick(func() {
					f.Set(v)
					setText()
					open.Set(false)
					if n, ok := control.Node(); ok {
						n.Focus()
					}
				})
			if v == f.Get() {
				b.Attr("aria-pressed", "true")
			}
			list.Add(b)
		}
		return list
	})).Label(locale.ChooseTime).Open(open).Class("sopro-times")
	popover.focus = func(panel dom.Node) bool {
		// The time of the field, or the first one after it.
		var target dom.Node
		for _, n := range panel.Focusables() {
			if !target.Valid() || n.Text() <= f.Get() {
				target = n
			}
		}
		if target.Valid() {
			target.Focus()
			target.Reveal() // Safari does not scroll a list to what gets focus
		}
		return target.Valid()
	}
	root := t.frame(ctx, f.shown, func(p fieldFrame) core.Component {
		input := p.decorate(html.Input("text").Class("sopro-input", "sopro-date-input").ID(p.id).
			Attr("inputmode", "numeric").Attr("autocomplete", "off").Attr("maxlength", "5").Ref(&control)).
			On("input", func(e dom.Event) {
				text := strings.TrimSpace(e.Value())
				if text == "" {
					f.Set("")
				} else if m, ok := parseTime(text); ok && t.allowed(formatTime(m)) {
					f.Set(formatTime(m))
				}
			}).
			On("blur", func(dom.Event) {
				setText() // "930" becomes "09:30"; what is not a time goes back
				f.Touch()
			})
		if !t.hasAttr("placeholder") {
			input.Attr("placeholder", "09:30")
		}
		return html.Div(input, popover).Class("sopro-input-group", "sopro-date")
	})
	attach(ctx, f, &control, t.disabled)
	ctx.OnMount(func() {
		setText()
		node, _ := control.Node()
		reactive.NewEffect(ctx.Scope(), func() {
			if m, ok := parseTime(node.Prop("value")); !ok && f.Get() != "" || ok && formatTime(m) != f.Get() {
				setText()
			}
		}, f)
	})
	return root.Mount(ctx)
}

// DateTimeEl is the result of DateTimePicker.
type DateTimeEl struct {
	fieldBase[*DateTimeEl]
	f        *Field[string]
	locale   DateLocale
	step     int
	min, max string
	disable  func(iso string) bool
}

// DateTimePicker returns a control for a date with a time: a DatePicker
// and a TimePicker joined, on one field that holds YYYY-MM-DDTHH:MM, or "".
// A date picked without a time gets 00:00; clearing the date clears both.
func DateTimePicker(f *Field[string]) *DateTimeEl {
	d := &DateTimeEl{f: f, locale: locale.Date, step: 30}
	d.self = d
	return d
}

// Locale sets the format and the names of the date, when they differ from
// those of the application's locale.
func (d *DateTimeEl) Locale(l DateLocale) *DateTimeEl { d.locale = l; return d }

// Step sets the interval between the times of the list, in minutes.
func (d *DateTimeEl) Step(minutes int) *DateTimeEl { d.step = minutes; return d }

// Min sets the earliest date that can be picked, as YYYY-MM-DD.
func (d *DateTimeEl) Min(iso string) *DateTimeEl { d.min = iso; return d }

// Max sets the latest date that can be picked, as YYYY-MM-DD.
func (d *DateTimeEl) Max(iso string) *DateTimeEl { d.max = iso; return d }

// Disable tells which dates cannot be picked.
func (d *DateTimeEl) Disable(fn func(iso string) bool) *DateTimeEl { d.disable = fn; return d }

// Mount implements Component.
//
//go:noinline
func (d *DateTimeEl) Mount(ctx *core.Context) dom.Node {
	f := d.f
	// The two parts are fields of their own, outside the form of f: only f
	// is validated and sent.
	parts := NewForm()
	split := func() (string, string) {
		v := f.Get()
		if i := strings.IndexByte(v, 'T'); i > 0 {
			return v[:i], v[i+1:]
		}
		return "", ""
	}
	day, clock := split()
	date := NewField(parts, "date", day)
	time := NewField(parts, "time", clock)
	sc := ctx.Scope()
	// From the field to the parts, and from the parts to the field. Each
	// direction writes only what differs, so they settle.
	reactive.NewEffect(sc, func() {
		day, clock := split()
		date.Set(day)
		time.Set(clock)
	}, f)
	reactive.NewEffect(sc, func() {
		day, clock := date.Get(), time.Get()
		want := ""
		if day != "" {
			if clock == "" {
				clock = "00:00"
			}
			want = day + "T" + clock
		}
		if f.Get() != want {
			f.Set(want)
		}
	}, date, time)

	id := NewID("sopro-field")
	described, help, _ := d.described(id)
	disabled := withinFieldset(ctx, d.disabled)
	dateCtl := DatePicker(date).Locale(d.locale).Min(d.min).Max(d.max).Attr("aria-label", locale.DatePart)
	dateCtl.disable = d.disable
	timeCtl := TimePicker(time).Step(d.step).Attr("aria-label", locale.TimePart)
	if d.disabled != nil {
		dateCtl.Disabled(d.disabled)
		timeCtl.Disabled(d.disabled)
	}
	root := html.Div().Attr("role", "group").Attr("aria-describedby", described).
		Class("sopro-field", "sopro-datetime").Class(d.classes...).
		On("focusout", func(e dom.Event) { f.Touch() })
	if d.label != "" {
		root.Attr("aria-labelledby", id+"-label").Add(html.Span(d.labelParts()...).ID(id + "-label").Class("sopro-label"))
	}
	root.Add(
		html.Div(dateCtl, timeCtl).Class("sopro-datetime-row"),
		help,
		html.P(html.TextOf(f.shown)).ID(id+"-error").Class("sopro-field-error").Attr("aria-live", "polite"),
	)
	root.Use(func(uctx *core.Context, n dom.Node) {
		uctx.OnMount(func() {
			if inputs := n.Focusables(); len(inputs) > 0 {
				f.node = inputs[0]
			}
		})
	})
	f.disabled = disabled
	ctx.OnCleanup(func() { f.node, f.disabled = dom.Node{}, nil })
	return root.Mount(ctx)
}
