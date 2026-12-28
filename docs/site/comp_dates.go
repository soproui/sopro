//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/locale/ptbr"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

// The pages of the controls of dates and times: one for each. They share a
// playground, which shows one control with the properties that apply to it.

// dateDemo builds one of the controls of dates beside the value it holds.
func dateDemo(s datesState) ui.Component {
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
}

// dateSource is the code of what dateDemo builds.
func dateSource(s datesState) string {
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
}

// datesPlayground is the playground of one control, with the properties
// that apply to it: the names of a locale, the days that cannot be picked
// and the ready-made periods.
func datesPlayground(control string, locales, weekends, presets bool) ui.Component {
	k := newKnobs()
	loc := func() string { return "English" }
	noWeekends := func() bool { return false }
	withPresets := noWeekends
	if locales {
		loc = k.pick("Names and format", "English", "locale/ptbr").Get
	}
	if weekends {
		noWeekends = k.flag("No weekends", false).Get
	}
	if presets {
		withPresets = k.flag("Presets (range)", true).Get
	}
	return section("Playground",
		playground("dates-demo", k,
			func() datesState { return datesState{control, loc(), noWeekends(), withPresets()} },
			dateDemo, dateSource),
	)
}

// dateFixed is a control of dates with nothing to choose about it, beside
// the value it holds.
func dateFixed(control string) ui.Component {
	return ui.Box(dateDemo(datesState{control: control, locale: "English"})).Attr("data-testid", "dates-demo")
}

func calendarPage() ui.Component {
	day := reactive.NewSignal("2026-03-21")
	return component("Calendar",
		"A month shown in the page, not in a popover: for a booking screen or a filter that is always visible.",
		section("Basic usage",
			example(
				ui.Calendar(day, day.Set),
				`
import (
    "github.com/soproui/sopro/reactive"
    "github.com/soproui/sopro/ui"
)

day := reactive.NewSignal("2026-03-21") // YYYY-MM-DD, or "" for none

ui.Calendar(day, day.Set) // day.Set receives the date chosen`),
		),
		datesPlayground("Calendar", true, true, false),
		section("Dates and times",
			prose("A calendar in the page, and controls for a date, a period, a month, a year, a time and a date with a time. Every one of them holds its value in the same form whatever the language: 2026-03-21, 2026-03, 14:30."),
		),
		calendarSections(),
		section("Properties and methods",
			api("Calendar CalendarEl",
				prop{"Calendar(value, pick)", "A month in the page. `value` is the date marked, as `YYYY-MM-DD`; `pick` receives the date chosen."},
				prop{"Disable(fn)", "Dates that cannot be picked: `fn` receives each one as `YYYY-MM-DD`. Weekends, holidays, days already taken."},
				prop{"Locale(l)", "Names and format, when they differ from the application's locale (`ui.SetLocale`)."},
			),
		),
		section("Keyboard and accessibility", list("The title of a calendar is a button: it opens the months of the year, and then the years, so a date ten years away is three clicks.", "In the days, the arrows move by day and week, Home and End go to the ends of the week, Page Up and Page Down change the month.")),
		section("Related components", related("date-picker", "date-range-picker", "month-picker", "year-picker", "time-picker", "date-time-picker")),
	)
}

func datePickerPage() ui.Component {
	form := ui.NewForm()
	due := ui.NewField(form, "due", "2026-03-21")
	return component("DatePicker",
		"A date that can be typed or picked in a calendar. The field holds `YYYY-MM-DD`, whatever the format shown.",
		section("Basic usage",
			example(
				ui.Box(ui.DatePicker(due).Label("Due date")).MaxWidth(ui.Px(260)),
				`
import "github.com/soproui/sopro/ui"

form := ui.NewForm()
due := ui.NewField(form, "due", "2026-03-21") // always YYYY-MM-DD

ui.DatePicker(due).Label("Due date")`),
		),
		datesPlayground("DatePicker", true, true, false),
		dateInForm(),
		datePickerSections(),
		section("Properties and methods",
			api("DatePicker DateEl",
				prop{"DatePicker(field)", "A date that can be typed or picked. The field holds `YYYY-MM-DD`."},
				prop{"Disable(fn)", "Dates that cannot be picked: `fn` receives each one as `YYYY-MM-DD`. Weekends, holidays, days already taken."},
				prop{"Locale(l)", "Names and format, when they differ from the application's locale (`ui.SetLocale`)."},
			),
		),
		section("Keyboard and accessibility", list("The title of a calendar is a button: it opens the months of the year, and then the years, so a date ten years away is three clicks.", "In the days, the arrows move by day and week, Home and End go to the ends of the week, Page Up and Page Down change the month.")),
		section("Related components", related("calendar", "date-range-picker", "date-time-picker")),
	)
}

func dateRangePickerPage() ui.Component {
	form := ui.NewForm()
	from := ui.NewField(form, "from", "2026-03-09")
	to := ui.NewField(form, "to", "2026-03-20")
	return component("DateRangePicker",
		"Choose both dates in one calendar. One input displays the range and two fields store its start and end.",
		section("Basic usage",
			example(
				ui.Box(ui.DateRangePicker(from, to).Label("Period")).MaxWidth(ui.Px(360)),
				`
import "github.com/soproui/sopro/ui"

form := ui.NewForm()
from := ui.NewField(form, "from", "2026-03-09") // each end is YYYY-MM-DD
to := ui.NewField(form, "to", "2026-03-20")

ui.DateRangePicker(from, to).Label("Period")`),
		),
		datesPlayground("DateRangePicker", true, true, true),
		dateRangeSections(),
		section("Properties and methods",
			api("DateRangePicker DateRangeEl LastDays ThisMonth LastMonth",
				prop{"DateRangePicker(from, to)", "One input displays the two dates. The first click is one end and the second the other, in either order. `Presets` offers ready-made periods: `LastDays`, `ThisMonth`, `LastMonth` or a `DatePreset` of your own."},
				prop{"Disable(fn)", "Dates that cannot be picked: `fn` receives each one as `YYYY-MM-DD`. Weekends, holidays, days already taken."},
				prop{"Locale(l)", "Names and format, when they differ from the application's locale (`ui.SetLocale`)."},
			),
		),
		section("Keyboard and accessibility", list("A period, a month and a year are chosen, not typed: the control is read-only, opens with a click, Enter or the down arrow, and has a button to clear it.")),
		section("Related components", related("date-picker", "calendar", "month-picker")),
	)
}

func monthPickerPage() ui.Component {
	form := ui.NewForm()
	month := ui.NewField(form, "month", "2026-03")
	return component("MonthPicker",
		"A month of a year, such as a competence or a billing period. The field holds `YYYY-MM`.",
		section("Basic usage",
			example(
				ui.Box(ui.MonthPicker(month).Label("Competence")).MaxWidth(ui.Px(260)),
				`
import "github.com/soproui/sopro/ui"

form := ui.NewForm()
month := ui.NewField(form, "month", "2026-03") // YYYY-MM, or "" for none

ui.MonthPicker(month).Label("Competence")`),
		),
		datesPlayground("MonthPicker", true, false, false),
		monthSections(),
		section("Properties and methods",
			api("MonthPicker MonthEl",
				prop{"MonthPicker(field)", "A month of a year, as `YYYY-MM`."},
				prop{"Locale(l)", "Names and format, when they differ from the application's locale (`ui.SetLocale`)."},
			),
		),
		section("Keyboard and accessibility", list("A period, a month and a year are chosen, not typed: the control is read-only, opens with a click, Enter or the down arrow, and has a button to clear it.")),
		section("Related components", related("year-picker", "date-picker", "date-range-picker")),
	)
}

func yearPickerPage() ui.Component {
	return component("YearPicker",
		"A year, held as a whole number.",
		section("Basic usage",
			example(
				dateFixed("YearPicker"),
				`
import "github.com/soproui/sopro/ui"

form := ui.NewForm()
year := ui.NewField(form, "year", 2026) // a *ui.Field[int]; 0 is none

ui.YearPicker(year).Label("Fiscal year").Min(2020)`),
		),
		yearSections(),
		section("Properties and methods",
			api("YearPicker YearEl",
				prop{"YearPicker(field)", "A year, in a `*ui.Field[int]`; 0 is none."},
			),
		),
		section("Keyboard and accessibility", list("A period, a month and a year are chosen, not typed: the control is read-only, opens with a click, Enter or the down arrow, and has a button to clear it.")),
		section("Related components", related("month-picker", "date-picker")),
	)
}

func timePickerPage() ui.Component {
	return component("TimePicker",
		"A time of day, typed or picked from a list. The field holds `HH:MM`.",
		section("Basic usage",
			example(
				dateFixed("TimePicker"),
				`
import "github.com/soproui/sopro/ui"

form := ui.NewForm()
opens := ui.NewField(form, "opens", "09:30") // HH:MM, or "" for none

ui.TimePicker(opens).Label("Opens at").Step(15).Min("06:00").Max("22:00")`),
			list("Times are in 24 hours. There is no AM and PM yet."),
		),
		timeSections(),
		section("Properties and methods",
			api("TimePicker TimeEl",
				prop{"TimePicker(field)", "A time of day in 24 hours, as `HH:MM`. It can be typed as `930` or `9:30`; `Step` is the interval of the list."},
			),
		),
		section("Related components", related("date-time-picker", "date-picker")),
	)
}

func dateTimePickerPage() ui.Component {
	form := ui.NewForm()
	appointment := ui.NewField(form, "when", "2026-03-21T14:30")
	applied := reactive.NewSignal(appointment.Get())
	return component("DateTimePicker",
		"A date and a time joined on one field, which holds `YYYY-MM-DDTHH:MM`.",
		section("Basic usage",
			example(
				ui.VBox(ui.DateTimePicker(appointment).Label("Appointment"),
					ui.HBox(ui.TextFunc(applied, func(v string) string {
						if len(v) < 16 {
							return "No appointment"
						}
						return "Scheduled: " + v[:10] + " " + v[11:]
					}).Muted(),
						ui.Button("Apply").Variant(ui.Primary).OnClick(func() { applied.Set(appointment.Get()) })).Wrap().Gap(12).Align(ui.AlignCenter),
				).Gap(12).MaxWidth(ui.Px(360)),
				`
import (
    "github.com/soproui/sopro/reactive"
    "github.com/soproui/sopro/ui"
)

form := ui.NewForm()
when := ui.NewField(form, "when", "2026-03-21T14:30") // or "" for none

applied := reactive.NewSignal(when.Get())
ui.VBox(ui.DateTimePicker(when).Label("Appointment"),
    ui.TextValue[string](applied),
    ui.Button("Apply").Variant(ui.Primary).OnClick(func() { applied.Set(when.Get()) }),
).Gap(12)`),
			list("Times are in 24 hours. There is no AM and PM yet."),
		),
		datesPlayground("DateTimePicker", true, true, false),
		dateTimeSections(),
		section("Properties and methods",
			api("DateTimePicker DateTimeEl",
				prop{"DateTimePicker(field)", "A date and a time on one field, as `YYYY-MM-DDTHH:MM`."},
				prop{"Disable(fn)", "Dates that cannot be picked: `fn` receives each one as `YYYY-MM-DD`. Weekends, holidays, days already taken."},
				prop{"Locale(l)", "Names and format, when they differ from the application's locale (`ui.SetLocale`)."},
			),
		),
		section("Related components", related("date-picker", "time-picker")),
	)
}
