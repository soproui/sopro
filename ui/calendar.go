package ui

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui/icons"
)

// The three things a calendar can show, and what a picker can ask for.
const (
	calDays = iota
	calMonths
	calYears
)

// calendarOpts is what the pickers ask of the calendar they share.
type calendarOpts struct {
	locale DateLocale
	// depth is what is picked: a day, a month (the day is 1) or a year.
	depth int
	// start is where the calendar opens; today when it is not a date.
	start date
	// allowed tells whether a day can be picked; nil allows every day.
	// months and years do the same for a picker of months or of years.
	allowed func(date) bool
	months  func(y, m int) bool
	years   func(y int) bool
	// selected returns what to mark: one date, or the two ends of a range.
	// The calendar draws it again when one of deps changes.
	selected func() (from, to date)
	deps     []reactive.Source
	pick     func(date)
}

// short returns the first three letters of a name.
func short(name string) string {
	n := 0
	for i := range name {
		if n == 3 {
			return name[:i]
		}
		n++
	}
	return name
}

// calendarView is one month with the buttons to change it. The title
// opens the months of the year, and then the years.
func calendarView(ctx *core.Context, o calendarOpts) core.Component {
	sc := ctx.Scope()
	l := o.locale
	ty, tm, td := dom.Today()
	today := date{ty, tm, td}
	start := o.start
	if !start.valid() {
		start = today
	}
	// cursor is the day the arrow keys are on: the one tab stop of the grid.
	cursor := reactive.NewSignal(start.days())
	mode := reactive.NewSignal(o.depth)
	view := reactive.NewComputed(sc, func() int {
		c := fromDays(cursor.Get())
		return c.y*12 + c.m - 1
	}, cursor)
	title := reactive.NewComputed(sc, func() string {
		v := view.Get()
		y := v / 12
		switch mode.Get() {
		case calMonths:
			return strconv.Itoa(y)
		case calYears:
			from := y - y%12
			return strconv.Itoa(from) + " – " + strconv.Itoa(from+11)
		}
		return l.Months[v%12] + " " + strconv.Itoa(y)
	}, view, mode)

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
		// A day that cannot be picked cannot have focus either: the
		// cursor goes on, the same way, to the next one that can, and
		// stays where it is when there is none in a year.
		if o.allowed != nil {
			step, tries := 1, 0
			if days < cursor.Get() {
				step = -1
			}
			for ; !o.allowed(fromDays(days)); days += step {
				if tries++; tries > 366 {
					return
				}
			}
		}
		refocus = true
		cursor.Set(days)
		focusCursor()
		refocus = false
	}
	shift := func(n int) {
		switch mode.Get() {
		case calMonths:
			n *= 12
		case calYears:
			n *= 144
		}
		cursor.Set(fromDays(cursor.Get()).addMonths(n).days())
	}
	// choose is a click on a month or a year: one step closer to the days.
	choose := func(v date) {
		if mode.Get() == o.depth {
			o.pick(v)
			return
		}
		reactive.Batch(func() {
			cursor.Set(v.days())
			mode.Set(mode.Get() - 1)
		})
	}

	days := func(v int) core.Component {
		return core.Func(func(mctx *core.Context) core.Component {
			y, m := v/12, v%12+1
			body := html.Tbody()
			// The selection is marked on the buttons that exist, without
			// drawing them again: a button that goes away under a click
			// takes focus with it.
			marks := make([]html.Ref, daysIn(y, m))
			mctx.OnMount(func() {
				reactive.NewEffect(mctx.Scope(), func() {
					from, to := o.selected()
					for i := range marks {
						b, ok := marks[i].Node()
						if !ok {
							continue
						}
						n := date{y, m, i + 1}.days()
						ends := from.valid() && n == from.days() || to.valid() && n == to.days()
						b.ToggleClass("is-selected", ends)
						b.ToggleClass("is-in-range", !ends && to.valid() && n > from.days() && n < to.days())
						if ends {
							b.SetAttr("aria-pressed", "true")
						} else {
							b.RemoveAttr("aria-pressed")
						}
					}
				}, o.deps...)
			})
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
					OnClick(func() {
						cursor.Set(n)
						o.pick(it)
					}).Ref(&marks[day-1])
				if it == today {
					button.Attr("aria-current", "date")
				}
				if o.allowed != nil && !o.allowed(it) {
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
			head := html.Tr()
			for i := 0; i < 7; i++ {
				head.Add(html.Th(html.Text(l.Weekdays[(l.FirstDay+i)%7])).Attr("scope", "col"))
			}
			return html.Table(html.Thead(head), body).Class("sopro-calendar-grid").Ref(&grid).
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
				})
		})
	}
	// cells is the grid of the months of a year or of twelve years.
	cells := func(v, m int) core.Component {
		y := v / 12
		from, to := o.selected()
		box := html.Div().Class("sopro-calendar-cells").Attr("role", "group").BindAttr("aria-label", title)
		for i := 0; i < 12; i++ {
			var (
				it      date
				text    string
				ok, sel bool
			)
			if m == calMonths {
				it, text = date{y, i + 1, 1}, short(l.Months[i])
				ok = o.months == nil || o.months(y, i+1)
				sel = from.valid() && (from.y == y && from.m == i+1 || to.y == y && to.m == i+1)
			} else {
				year := y - y%12 + i
				// Keep the month the calendar was on.
				it, text = date{year, v%12 + 1, 1}, strconv.Itoa(year)
				ok = o.years == nil || o.years(year)
				sel = from.valid() && (from.y == year || to.y == year)
			}
			b := html.Button(html.Text(text)).Class("sopro-day", "sopro-calendar-cell").Attr("type", "button").
				OnClick(func() { choose(it) })
			if m == calMonths {
				b.Attr("aria-label", l.Months[i]+" "+strconv.Itoa(y))
			}
			if sel {
				b.Class("is-selected").Attr("aria-pressed", "true")
			}
			if it.y == today.y && (m == calYears || it.m == today.m) {
				b.Attr("aria-current", "date")
			}
			if !ok {
				b.BoolProp("disabled", true)
			}
			box.Add(b)
		}
		return box
	}

	// What is drawn depends on the month in view, on what is being
	// chosen and on the selection: one number tells them apart.
	key := reactive.NewComputed(sc, func() int {
		v := view.Get()
		switch mode.Get() {
		case calMonths:
			v = v / 12 * 12
		case calYears:
			v = v/144*144 + v%12
		}
		return v*4 + mode.Get()
	}, view, mode)
	body := core.Switch(key, func(k int) Component {
		if m := k % 4; m != calDays {
			return cells(k/4, m)
		}
		return days(k / 4)
	})

	titleEl := html.Span(html.TextOf(title)).Class("sopro-calendar-title").Attr("aria-live", "polite")
	var heading Component = titleEl
	if o.depth < calYears {
		// The title is the way up: from the days to the months, to the years.
		heading = html.Button(titleEl).Attr("type", "button").Class("sopro-calendar-up").
			OnClick(func() {
				if m := mode.Get(); m < calYears {
					mode.Set(m + 1)
				}
			})
	}
	return VBox(
		HBox(
			IconButton(icons.ChevronLeft()).Label(l.Previous).Variant(Ghost).Size(Small).OnClick(func() { shift(-1) }),
			heading,
			IconButton(icons.ChevronRight()).Label(l.Next).Variant(Ghost).Size(Small).OnClick(func() { shift(1) }),
		).Align(AlignCenter).Justify(JustifyBetween),
		body,
	).Gap(8)
}
