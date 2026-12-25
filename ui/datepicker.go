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
	// FirstDay is the day the week starts on: 0 for Sunday, 1 for Monday.
	FirstDay int
	// Order is the order of the parts in the text control: "dmy", "mdy"
	// or "ymd". Sep separates them.
	Order string
	Sep   string
	// Names of the buttons, for screen readers.
	Open, Previous, Next string
}

// DateEN writes dates as 2026-03-21, with English names.
var DateEN = DateLocale{
	Months:   [12]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
	Weekdays: [7]string{"Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"},
	Order:    "ymd", Sep: "-",
	Open: "Choose date", Previous: "Previous month", Next: "Next month",
}

// DatePT writes dates as 21/03/2026, with Portuguese names.
var DatePT = DateLocale{
	Months:   [12]string{"Janeiro", "Fevereiro", "Março", "Abril", "Maio", "Junho", "Julho", "Agosto", "Setembro", "Outubro", "Novembro", "Dezembro"},
	Weekdays: [7]string{"Dom", "Seg", "Ter", "Qua", "Qui", "Sex", "Sáb"},
	Order:    "dmy", Sep: "/",
	Open: "Escolher data", Previous: "Mês anterior", Next: "Próximo mês",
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
}

// DatePicker returns a control for a date: a text control where the date
// can be typed and a button that opens a calendar. The field holds the date
// as YYYY-MM-DD, or "" when there is none, whatever the format shown.
//
// Calendar keyboard: the arrows move by day and week, Home and End go to
// the ends of the week, Page Up and Page Down change the month, Enter picks
// and Escape closes. A text that is not a date is undone on leaving the
// control.
func DatePicker(f *Field[string]) *DateEl {
	d := &DateEl{f: f, locale: DateEN}
	d.self = d
	return d
}

// Locale sets the format and the names (default DateEN).
func (d *DateEl) Locale(l DateLocale) *DateEl { d.locale = l; return d }

// Min sets the earliest date that can be picked, as YYYY-MM-DD.
func (d *DateEl) Min(iso string) *DateEl { d.min = iso; return d }

// Max sets the latest date that can be picked, as YYYY-MM-DD.
func (d *DateEl) Max(iso string) *DateEl { d.max = iso; return d }

func (d *DateEl) allowed(v date) bool {
	iso := v.iso()
	return iso != "" && (d.min == "" || iso >= d.min) && (d.max == "" || iso <= d.max)
}

// Mount implements Component.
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
		return d.calendar(pctx, pick)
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

// calendar is the content of the popover: one month, with the buttons to
// change it.
func (d *DateEl) calendar(ctx *core.Context, pick func(date)) core.Component {
	sc := ctx.Scope()
	l := d.locale
	ty, tm, td := dom.Today()
	today := date{ty, tm, td}
	selected := parseISO(d.f.Get())
	start := selected
	if !start.valid() {
		start = today
	}
	// cursor is the day the arrow keys are on: the one tab stop of the grid.
	cursor := reactive.NewSignal(start.days())
	view := reactive.NewComputed(sc, func() int {
		c := fromDays(cursor.Get())
		return c.y*12 + c.m - 1
	}, cursor)
	title := reactive.NewComputed(sc, func() string {
		v := view.Get()
		return l.Months[v%12] + " " + strconv.Itoa(v/12)
	}, view)

	var grid html.Ref
	refocus := false
	focusCursor := func() {
		if n, ok := grid.Node(); ok {
			for _, b := range n.Focusables() {
				if b.Attr("data-cursor") == "true" {
					b.Focus()
					return
				}
			}
		}
	}
	// move puts the cursor on another day and focus with it, also when
	// that draws another month.
	move := func(days int) {
		refocus = true
		cursor.Set(days)
		focusCursor()
		refocus = false
	}
	shiftMonth := func(n int) { cursor.Set(fromDays(cursor.Get()).addMonths(n).days()) }

	month := core.Switch(view, func(v int) Component {
		return core.Func(func(mctx *core.Context) core.Component {
			y, m := v/12, v%12+1
			body := html.Tbody()
			first := date{y, m, 1}
			lead := ((first.weekday()-l.FirstDay)%7 + 7) % 7
			row := html.Tr()
			for i := 0; i < lead; i++ {
				row.Add(html.Td())
			}
			for day := 1; day <= daysIn(y, m); day++ {
				it := date{y, m, day}
				n := it.days()
				onCursor := reactive.NewComputed(mctx.Scope(), func() bool { return cursor.Get() == n }, cursor)
				button := html.Button(html.Text(strconv.Itoa(day))).Class("sopro-day").Attr("type", "button").
					Attr("aria-label", strconv.Itoa(day)+" "+l.Months[m-1]+" "+strconv.Itoa(y)).
					BindAttr("tabindex", reactive.NewComputed(mctx.Scope(), func() string {
						if onCursor.Get() {
							return "0"
						}
						return "-1"
					}, onCursor)).
					BindAttr("data-cursor", reactive.NewComputed(mctx.Scope(), func() string {
						if onCursor.Get() {
							return "true"
						}
						return "false"
					}, onCursor)).
					OnClick(func() { pick(it) })
				if it == selected {
					button.Class("is-selected").Attr("aria-pressed", "true")
				}
				if it == today {
					button.Attr("aria-current", "date")
				}
				if !d.allowed(it) {
					button.BoolProp("disabled", true)
				}
				row.Add(html.Td(button))
				if (lead+day)%7 == 0 {
					body.Add(row)
					row = html.Tr()
				}
			}
			if (lead+daysIn(y, m))%7 != 0 {
				body.Add(row)
			}
			mctx.OnMount(func() {
				if refocus {
					focusCursor()
				}
			})
			return body
		})
	})

	head := html.Tr()
	for i := 0; i < 7; i++ {
		head.Add(html.Th(html.Text(l.Weekdays[(l.FirstDay+i)%7])).Attr("scope", "col"))
	}
	return VBox(
		HBox(
			IconButton(icons.ChevronLeft()).Label(l.Previous).Variant(Ghost).Size(Small).OnClick(func() { shiftMonth(-1) }),
			html.Span(html.TextOf(title)).Class("sopro-calendar-title").Attr("aria-live", "polite"),
			IconButton(icons.ChevronRight()).Label(l.Next).Variant(Ghost).Size(Small).OnClick(func() { shiftMonth(1) }),
		).Align(AlignCenter).Justify(JustifyBetween),
		html.Table(html.Thead(head), month).Class("sopro-calendar-grid").Ref(&grid).
			BindAttr("aria-label", title).
			On("keydown", func(e dom.Event) {
				c := cursor.Get()
				at := fromDays(c)
				switch e.Key() {
				case "ArrowLeft":
					move(c - 1)
				case "ArrowRight":
					move(c + 1)
				case "ArrowUp":
					move(c - 7)
				case "ArrowDown":
					move(c + 7)
				case "Home":
					move(c - ((at.weekday()-l.FirstDay)%7+7)%7)
				case "End":
					move(c + 6 - ((at.weekday()-l.FirstDay)%7+7)%7)
				case "PageUp":
					move(at.addMonths(-1).days())
				case "PageDown":
					move(at.addMonths(1).days())
				default:
					return
				}
				e.PreventDefault()
			}),
	).Gap(8)
}
