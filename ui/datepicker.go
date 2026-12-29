package ui

import (
	"strconv"
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/internal/num"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui/icons"
)

// DateLocale is how a DatePicker writes and names dates.
type DateLocale struct {
	Months   [12]string
	Weekdays [7]string // short names, Sunday first
	DayNames [7]string // whole names, Sunday first
	// FirstDay is the day the week starts on: 0 for Sunday, 1 for Monday.
	FirstDay int
	// Order is the order of the parts in the text control: "dmy", "mdy"
	// or "ymd". Sep separates them.
	Order string
	Sep   string
	// Names of the buttons, for screen readers.
	Open, Previous, Next string
}

// date is a calendar date. The zero value is "no date".
type date struct{ y, m, d int }

func (d date) valid() bool {
	return d.y >= 1 && d.y <= 9999 && d.m >= 1 && d.m <= 12 && d.d >= 1 && d.d <= daysIn(d.y, d.m)
}

func daysIn(y, m int) int {
	switch m {
	case 4, 6, 9, 11:
		return 30
	case 2:
		if y%4 == 0 && (y%100 != 0 || y%400 == 0) {
			return 29
		}
		return 28
	}
	return 31
}

// days converts to a day count and back (the civil calendar algorithms of
// Howard Hinnant), which is what adding days and finding weekdays need.
func (d date) days() int {
	y, m := d.y, d.m
	if m <= 2 {
		y--
	}
	era := y / 400
	if y < 0 {
		era = (y - 399) / 400
	}
	yoe := y - era*400
	mp := (m + 9) % 12
	doy := (153*mp+2)/5 + d.d - 1
	doe := yoe*365 + yoe/4 - yoe/100 + doy
	return era*146097 + doe - 719468
}

func fromDays(z int) date {
	z += 719468
	era := z / 146097
	if z < 0 {
		era = (z - 146096) / 146097
	}
	doe := z - era*146097
	yoe := (doe - doe/1460 + doe/36524 - doe/146096) / 365
	y := yoe + era*400
	doy := doe - (365*yoe + yoe/4 - yoe/100)
	mp := (5*doy + 2) / 153
	d := doy - (153*mp+2)/5 + 1
	m := mp + 3
	if m > 12 {
		m -= 12
	}
	if m <= 2 {
		y++
	}
	return date{y, m, d}
}

// weekday is 0 for Sunday.
func (d date) weekday() int { return ((d.days()+4)%7 + 7) % 7 }

func (d date) addMonths(n int) date {
	total := d.y*12 + d.m - 1 + n
	out := date{total / 12, total%12 + 1, d.d}
	if max := daysIn(out.y, out.m); out.d > max {
		out.d = max
	}
	return out
}

func pad(n, width int) string {
	s := strconv.Itoa(n)
	for len(s) < width {
		s = "0" + s
	}
	return s
}

// iso writes the date as the field holds it: YYYY-MM-DD.
func (d date) iso() string {
	if !d.valid() {
		return ""
	}
	return pad(d.y, 4) + "-" + pad(d.m, 2) + "-" + pad(d.d, 2)
}

func parseParts(text, sep, order string) date {
	parts := strings.Split(strings.TrimSpace(text), sep)
	if len(parts) != 3 || len(order) != 3 {
		return date{}
	}
	var out date
	for i, part := range parts {
		n, ok := num.Atoi(strings.TrimSpace(part))
		if !ok {
			return date{}
		}
		switch order[i] {
		case 'y':
			out.y = n
		case 'm':
			out.m = n
		case 'd':
			out.d = n
		}
	}
	if !out.valid() {
		return date{}
	}
	return out
}

func parseISO(text string) date { return parseParts(text, "-", "ymd") }

func (l DateLocale) format(d date) string {
	if !d.valid() {
		return ""
	}
	parts := make([]string, 0, 3)
	for i := 0; i < len(l.Order); i++ {
		switch l.Order[i] {
		case 'y':
			parts = append(parts, pad(d.y, 4))
		case 'm':
			parts = append(parts, pad(d.m, 2))
		case 'd':
			parts = append(parts, pad(d.d, 2))
		}
	}
	return strings.Join(parts, l.Sep)
}

// DateEl is the result of DatePicker.
type DateEl struct {
	fieldBase[*DateEl]
	f        *Field[string]
	locale   DateLocale
	min, max string
	disable  func(iso string) bool
}

// DatePicker returns a control for a date: a text control where the date
// can be typed and a button that opens a calendar. The field holds the date
// as YYYY-MM-DD, or "" when there is none, whatever the format shown.
//
// Calendar keyboard: the arrows move by day and week, Home and End go to
// the ends of the week, Page Up and Page Down change the month, Enter picks
// and Escape closes. The title of the calendar opens the months of the
// year, and then the years, for a date that is far away. A text that is not a date is undone on leaving the
// control.
func DatePicker(f *Field[string]) *DateEl {
	d := &DateEl{f: f, locale: locale.Date}
	d.self = d
	return d
}

// Locale sets the format and the names, when they differ from those of the
// application's locale (see SetLocale).
func (d *DateEl) Locale(l DateLocale) *DateEl { d.locale = l; return d }

// Min sets the earliest date that can be picked, as YYYY-MM-DD.
func (d *DateEl) Min(iso string) *DateEl { d.min = iso; return d }

// Max sets the latest date that can be picked, as YYYY-MM-DD.
func (d *DateEl) Max(iso string) *DateEl { d.max = iso; return d }

// Disable tells which dates cannot be picked, besides those outside Min
// and Max: weekends, holidays, days already taken. It receives each date
// as YYYY-MM-DD.
func (d *DateEl) Disable(fn func(iso string) bool) *DateEl { d.disable = fn; return d }

func (d *DateEl) allowed(v date) bool { return dateAllowed(v, d.min, d.max, d.disable) }

func dateAllowed(v date, min, max string, disable func(string) bool) bool {
	iso := v.iso()
	return iso != "" && (min == "" || iso >= min) && (max == "" || iso <= max) && (disable == nil || !disable(iso))
}

// Mount implements Component.
//
//go:noinline
func (d *DateEl) Mount(ctx *core.Context) dom.Node {
	f, l := d.f, d.locale
	var control html.Ref
	open := reactive.NewSignal(false)
	setText := func() {
		if n, ok := control.Node(); ok {
			n.SetProp("value", l.format(parseISO(f.Get())))
		}
	}
	pick := func(v date) {
		f.Set(v.iso())
		setText()
		open.Set(false)
		if n, ok := control.Node(); ok {
			n.Focus()
		}
	}
	popover := Popover(icons.Calendar(), core.Func(func(pctx *core.Context) core.Component {
		return calendarView(pctx, calendarOpts{locale: l, start: parseISO(f.Get()), allowed: d.allowed, pick: pick,
			selected: func() (date, date) { return parseISO(f.Get()), date{} }})
	})).Label(l.Open).Open(open).Class("sopro-calendar")
	popover.focus = func(panel dom.Node) bool {
		for _, n := range panel.Focusables() {
			if n.Attr("data-cursor") == "true" {
				n.Focus()
				return true
			}
		}
		return false
	}

	root := d.frame(ctx, f.shown, func(p fieldFrame) core.Component {
		input := p.decorate(html.Input("text").Class("sopro-input", "sopro-date-input").ID(p.id).
			Attr("inputmode", "numeric").Attr("autocomplete", "off").Ref(&control)).
			On("input", func(e dom.Event) {
				text := strings.TrimSpace(e.Value())
				if v := parseParts(text, l.Sep, l.Order); text == "" || (v.valid() && d.allowed(v)) {
					f.Set(v.iso())
				}
			}).
			On("blur", func(dom.Event) {
				setText() // what is not a date goes back to the last one
				f.Touch()
			})
		if len(d.attrs) == 0 {
			input.Attr("placeholder", l.format(date{2026, 12, 31}))
		}
		return html.Div(input, popover).Class("sopro-input-group", "sopro-date")
	})
	attach(ctx, f, &control, d.disabled)
	ctx.OnMount(func() {
		setText()
		node, _ := control.Node()
		reactive.NewEffect(ctx.Scope(), func() {
			if parseParts(node.Prop("value"), l.Sep, l.Order).iso() != f.Get() {
				setText()
			}
		}, f)
	})
	return root.Mount(ctx)
}
