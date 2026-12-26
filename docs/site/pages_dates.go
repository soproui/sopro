//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/locale/ptbr"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

type datesState struct {
	control, locale   string
	weekends, presets bool
}

// weekend reports whether a date as YYYY-MM-DD is a Saturday or a Sunday.
func weekend(iso string) bool {
	y, _ := strconv.Atoi(iso[:4])
	m, _ := strconv.Atoi(iso[5:7])
	d, _ := strconv.Atoi(iso[8:])
	// Zeller's congruence: 0 is Saturday and 1 is Sunday.
	if m < 3 {
		m += 12
		y--
	}
	h := (d + 13*(m+1)/5 + y + y/4 - y/100 + y/400) % 7
	return h < 2
}

func datesPage() ui.Component {
	k := newKnobs()
	control := k.pick("Control", "DateRangePicker", "Calendar", "DatePicker", "MonthPicker", "YearPicker", "TimePicker", "DateTimePicker")
	loc := k.pick("Names and format", "English", "locale/ptbr")
	weekends := k.flag("No weekends", false)
	presets := k.flag("Presets (range)", true)
	return page("Dates and times",
		"A calendar in the page, and controls for a date, a period, a month, a year, a time and a date with a time. Every one of them holds its value in the same form whatever the language: 2026-03-21, 2026-03, 14:30.",
		section("Playground",
			playground("dates-demo", k,
				func() datesState { return datesState{control.Get(), loc.Get(), weekends.Get(), presets.Get()} },
				func(s datesState) ui.Component {
					form := ui.NewForm()
					l := ui.English.Date
					if s.locale != "English" {
						l = ptbr.Locale.Date
					}
					var disable func(string) bool
					if s.weekends {
						disable = weekend
					}
					value := reactive.NewSignal("")
					show := func(read func() string, deps ...reactive.Source) ui.Component {
						reactive.NewEffect(nil, func() { value.Set(read()) }, deps...)
						return ui.TextFunc[string](value, func(v string) string { return "value = " + strconv.Quote(v) }).Muted()
					}
					var live, held ui.Component
					switch s.control {
					case "Calendar":
						day := reactive.NewSignal("2026-03-21")
						live = ui.Calendar(day, day.Set).Locale(l).Disable(disable)
						held = show(day.Get, day)
					case "DatePicker":
						f := ui.NewField(form, "day", "2026-03-21")
						live = ui.DatePicker(f).Label("Due date").Locale(l).Disable(disable)
						held = show(f.Get, f)
					case "MonthPicker":
						f := ui.NewField(form, "month", "2026-03")
						live = ui.MonthPicker(f).Label("Competence").Locale(l).Max("2026-12")
						held = show(f.Get, f)
					case "YearPicker":
						f := ui.NewField(form, "year", 2026)
						live = ui.YearPicker(f).Label("Fiscal year").Min(2020)
						held = show(func() string { return strconv.Itoa(f.Get()) }, f)
					case "TimePicker":
						f := ui.NewField(form, "time", "09:30")
						live = ui.TimePicker(f).Label("Opens at").Step(15).Min("06:00").Max("22:00")
						held = show(f.Get, f)
					case "DateTimePicker":
						f := ui.NewField(form, "when", "2026-03-21T14:30")
						live = ui.DateTimePicker(f).Label("Appointment").Locale(l).Disable(disable)
						held = show(f.Get, f)
					default:
						from := ui.NewField(form, "from", "2026-03-09")
						to := ui.NewField(form, "to", "2026-03-20")
						r := ui.DateRangePicker(from, to).Label("Period").Locale(l).Disable(disable)
						if s.presets {
							r.Presets(ui.LastDays("Last 7 days", 7), ui.LastDays("Last 30 days", 30), ui.ThisMonth("This month"), ui.LastMonth("Last month"))
						}
						live = r
						held = show(func() string { return from.Get() + ".." + to.Get() }, from, to)
					}
					return ui.VBox(live, held).Gap(12).MaxWidth(ui.Px(360))
				},
				func(s datesState) string {
					locale := when(s.locale != "English", ".Locale(ptbr.Locale.Date)")
					off := when(s.weekends, ".Disable(weekend)")
					switch s.control {
					case "Calendar":
						return "day := reactive.NewSignal(\"2026-03-21\")\nui.Calendar(day, day.Set)" + locale + off
					case "DatePicker":
						return `ui.DatePicker(due).Label("Due date")` + locale + off
					case "MonthPicker":
						return `ui.MonthPicker(month).Label("Competence").Max("2026-12")` + locale
					case "YearPicker":
						return `ui.YearPicker(year).Label("Fiscal year").Min(2020)`
					case "TimePicker":
						return `ui.TimePicker(opens).Label("Opens at").Step(15).Min("06:00").Max("22:00")`
					case "DateTimePicker":
						return `ui.DateTimePicker(when).Label("Appointment")` + locale + off
					}
					return lines(
						`from := ui.NewField(form, "from", "2026-03-09")`,
						`to := ui.NewField(form, "to", "2026-03-20")`,
						`ui.DateRangePicker(from, to).Label("Period")`+locale+off+when(s.presets, ".\n\tPresets(ui.LastDays(\"Last 7 days\", 7), ui.LastDays(\"Last 30 days\", 30),\n\t\tui.ThisMonth(\"This month\"), ui.LastMonth(\"Last month\"))"),
					)
				}),
			props("The controls",
				prop{"Calendar(value, pick)", "A month in the page. `value` is the date marked, as `YYYY-MM-DD`; `pick` receives the date chosen."},
				prop{"DatePicker(field)", "A date that can be typed or picked. The field holds `YYYY-MM-DD`."},
				prop{"DateRangePicker(from, to)", "Two dates in two fields. The first click is one end and the second the other, in either order. `Presets` offers ready-made periods: `LastDays`, `ThisMonth`, `LastMonth` or a `DatePreset` of your own."},
				prop{"MonthPicker(field)", "A month of a year, as `YYYY-MM`."},
				prop{"YearPicker(field)", "A year, in a `*ui.Field[int]`; 0 is none."},
				prop{"TimePicker(field)", "A time of day in 24 hours, as `HH:MM`. It can be typed as `930` or `9:30`; `Step` is the interval of the list."},
				prop{"DateTimePicker(field)", "A date and a time on one field, as `YYYY-MM-DDTHH:MM`."},
			),
			props("Shared",
				prop{"Min, Max", "The first and the last value accepted, in the form the field holds."},
				prop{"Disable(fn)", "Dates that cannot be picked: `fn` receives each one as `YYYY-MM-DD`. Weekends, holidays, days already taken."},
				prop{"Locale(l)", "Names and format, when they differ from the application's locale (`ui.SetLocale`)."},
				prop{"Label, Help, Required, Disabled, LabelPosition", "As in every control."},
			),
			list(
				"The title of a calendar is a button: it opens the months of the year, and then the years, so a date ten years away is three clicks.",
				"In the days, the arrows move by day and week, Home and End go to the ends of the week, Page Up and Page Down change the month.",
				"A period, a month and a year are chosen, not typed: the control is read-only, opens with a click, Enter or the down arrow, and has a button to clear it.",
				"Times are in 24 hours. There is no AM and PM yet.",
			),
		),
		dateInForm(),
	)
}
