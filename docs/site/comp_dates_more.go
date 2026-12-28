//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/locale/es"
	"github.com/soproui/sopro/locale/ptbr"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

// The capabilities of the controls of dates and times, one section each.

// datesInLanguages shows one control in the three languages of the tutor.
func datesInLanguages(build func(l ui.DateLocale) ui.Component) ui.Component {
	return ui.Grid(build(ui.English.Date), build(ptbr.Locale.Date), build(es.Locale.Date)).
		Columns(1).MD(ui.Columns(3)).Gap(16)
}

func datePickerSections() ui.Component {
	day := func() *ui.Field[string] { return ui.NewField(ui.NewForm(), "day", "2026-03-21") }
	iso := ui.English.Date
	iso.Order, iso.Sep, iso.FirstDay = "ymd", "-", 1
	return sections(
		section("Format and language",
			prose("The names and the order of day, month and year come from the locale: the one of the application, set with `ui.SetLocale`, or the one given to this control with `Locale`."),
			example(
				datesInLanguages(func(l ui.DateLocale) ui.Component { return ui.DatePicker(day()).Label("Due date").Locale(l) }),
				`
ui.DatePicker(due).Label("Due date")                             // 03/21/2026
ui.DatePicker(due).Label("Vencimento").Locale(ptbr.Locale.Date)  // 21/03/2026
ui.DatePicker(due).Label("Vencimiento").Locale(es.Locale.Date)   // 21/03/2026`),
			prose("A `DateLocale` of your own sets the order of the parts, what separates them and the day the week starts on."),
			example(
				narrow(ui.DatePicker(day()).Label("Due date").Locale(iso)),
				`
iso := ui.English.Date
iso.Order, iso.Sep, iso.FirstDay = "ymd", "-", 1 // 2026-03-21, weeks from Monday

ui.DatePicker(due).Label("Due date").Locale(iso)`),
		),
		section("Limits and blocked dates",
			prose("`Min` and `Max` close what is outside them; `Disable` closes dates one by one, such as weekends or holidays. A closed date can be neither picked nor typed."),
			example(
				narrow(ui.DatePicker(day()).Label("Delivery").Min("2026-03-10").Max("2026-04-20").Disable(weekend)),
				`
ui.DatePicker(due).Label("Delivery").
	Min("2026-03-10").
	Max("2026-04-20").
	Disable(func(iso string) bool { return isWeekend(iso) })`),
		),
		section("Label, help and states",
			example(
				eachState(func(label string, s formState) ui.Component {
					return dress(ui.DatePicker(day()).Label(label), s, "The day the invoice is due.")
				}),
				`
ui.DatePicker(due).Label("With help").Help("The day the invoice is due.")
ui.DatePicker(due).Label("Required").Required()
ui.DatePicker(due).Label("Disabled").Disabled(reactive.NewSignal(true))
ui.DatePicker(due).Label("Label beside").LabelPosition(ui.LabelBeside)
ui.DatePicker(due).Label("Label inset").LabelPosition(ui.LabelInset)
ui.DatePicker(due).Label("Label floating").LabelPosition(ui.LabelFloating)`),
			prose("`Placeholder`, `Attr` and `Class` reach the control for what has no method of its own."),
			example(
				narrow(ui.DatePicker(ui.NewField(ui.NewForm(), "empty", "")).Label("Birthday").
					Placeholder("month, day, year").Attr("data-field", "birthday").Class("doc-wide")),
				`
ui.DatePicker(birthday).Label("Birthday").
	Placeholder("month, day, year").
	Attr("data-field", "birthday").
	Class("birthday")`),
		),
		section("Errors and validation",
			prose("The checks belong to the field. The message appears under the control once it was left or the form was validated."),
			example(
				checked(func(f *ui.Field[string]) ui.Component { return ui.DatePicker(f).Label("Due date").Required() }),
				`
due := ui.NewField(form, "due", "", ui.Required[string]("Fill this in"))

ui.DatePicker(due).Label("Due date").Required()
ui.Button("Check").OnClick(func() { form.Validate() })`),
		),
	)
}

func calendarSections() ui.Component {
	cal := func() *ui.CalendarEl {
		day := reactive.NewSignal("2026-03-21")
		return ui.Calendar(day, day.Set)
	}
	return sections(
		section("Format and language",
			example(
				datesInLanguages(func(l ui.DateLocale) ui.Component { return cal().Locale(l) }),
				`
ui.Calendar(day, day.Set)                           // the application's locale
ui.Calendar(day, day.Set).Locale(ptbr.Locale.Date)
ui.Calendar(day, day.Set).Locale(es.Locale.Date)`),
		),
		section("Limits and blocked dates",
			example(
				narrow(cal().Min("2026-03-10").Max("2026-04-20").Disable(weekend)),
				`
ui.Calendar(day, day.Set).
	Min("2026-03-10").
	Max("2026-04-20").
	Disable(func(iso string) bool { return isWeekend(iso) })`),
		),
		section("Classes",
			example(
				narrow(cal().Class("doc-wide")),
				`
ui.Calendar(day, day.Set).Class("agenda-calendar")`),
		),
	)
}

func dateRangeSections() ui.Component {
	period := func() (*ui.Field[string], *ui.Field[string]) {
		form := ui.NewForm()
		return ui.NewField(form, "from", "2026-03-09"), ui.NewField(form, "to", "2026-03-20")
	}
	return sections(
		section("Ready-made periods",
			prose("`Presets` lists periods beside the calendar. `LastDays`, `ThisMonth` and `LastMonth` are ready; a `DatePreset` of your own is a label and a function of today."),
			example(
				narrow(ui.DateRangePicker(period()).Label("Period").Presets(
					ui.LastDays("Last 7 days", 7), ui.ThisMonth("This month"), ui.LastMonth("Last month"),
					ui.DatePreset{Label: "Today only", Range: func(today string) (string, string) { return today, today }})),
				`
ui.DateRangePicker(from, to).Label("Period").Presets(
	ui.LastDays("Last 7 days", 7),
	ui.ThisMonth("This month"),
	ui.LastMonth("Last month"),
	ui.DatePreset{Label: "Today only", Range: func(today string) (string, string) { return today, today }},
)`),
		),
		section("Format and language",
			example(
				datesInLanguages(func(l ui.DateLocale) ui.Component { return ui.DateRangePicker(period()).Label("Period").Locale(l) }),
				`
ui.DateRangePicker(from, to).Label("Período").Locale(ptbr.Locale.Date)`),
		),
		section("Limits and blocked dates",
			example(
				narrow(ui.DateRangePicker(period()).Label("Period").Min("2026-03-01").Max("2026-04-30").Disable(weekend)),
				`
ui.DateRangePicker(from, to).Label("Period").
	Min("2026-03-01").
	Max("2026-04-30").
	Disable(func(iso string) bool { return isWeekend(iso) })`),
		),
		section("Label, help and states",
			example(
				eachState(func(label string, s formState) ui.Component {
					from, to := period()
					return dress(ui.DateRangePicker(from, to).Label(label), s, "Both ends are included.")
				}),
				statesSource("ui.DateRangePicker(from, to)")),
		),
		section("Placeholder, attributes and classes",
			example(
				narrow(ui.DateRangePicker(ui.NewField(ui.NewForm(), "a", ""), ui.NewField(ui.NewForm(), "b", "")).Label("Vacation").
					Placeholder("Nothing chosen yet").Attr("data-field", "vacation").Class("doc-wide")),
				`
ui.DateRangePicker(from, to).Label("Vacation").
	Placeholder("Nothing chosen yet").
	Attr("data-field", "vacation").
	Class("my-field")`),
		),
		section("Errors and validation",
			prose("The checks belong to the field. The message appears under the control once it was left or the form was validated."),
			example(
				checked(func(f *ui.Field[string]) ui.Component {
					return ui.DateRangePicker(f, ui.NewField(ui.NewForm(), "to", "")).Label("Period").Required()
				}),
				`
from := ui.NewField(form, "from", "", ui.Required[string]("Fill this in"))
ui.DateRangePicker(from, to).Label("Period").Required()
ui.Button("Check").OnClick(func() { form.Validate() })`),
		),
	)
}

func monthSections() ui.Component {
	month := func() *ui.Field[string] { return ui.NewField(ui.NewForm(), "month", "2026-03") }
	return sections(
		section("Format and language",
			example(
				datesInLanguages(func(l ui.DateLocale) ui.Component { return ui.MonthPicker(month()).Label("Competence").Locale(l) }),
				`
ui.MonthPicker(month).Label("Competência").Locale(ptbr.Locale.Date)`),
		),
		section("Limits and blocked dates",
			prose("`Min` and `Max` are months, as `YYYY-MM`."),
			example(
				narrow(ui.MonthPicker(month()).Label("Competence").Min("2026-02").Max("2026-09")),
				`
ui.MonthPicker(month).Label("Competence").Min("2026-02").Max("2026-09")`),
		),
		section("Label, help and states",
			example(
				eachState(func(label string, s formState) ui.Component {
					return dress(ui.MonthPicker(month()).Label(label), s, "The month the amount belongs to.")
				}),
				statesSource("ui.MonthPicker(field)")),
		),
		section("Placeholder, attributes and classes",
			prose("`Placeholder`, `Attr` and `Class` reach the control for what has no method of its own."),
			example(
				narrow(ui.MonthPicker(ui.NewField(ui.NewForm(), "none", "")).Label("Competence").Placeholder("Nothing chosen yet").Attr("data-field", "extra").Class("doc-wide")),
				`
ui.MonthPicker(field).Label("Competence").
	Placeholder("Nothing chosen yet").
	Attr("data-field", "extra").
	Class("my-field")`),
		),
		section("Errors and validation",
			prose("The checks belong to the field. The message appears under the control once it was left or the form was validated."),
			example(
				checked(func(f *ui.Field[string]) ui.Component { return ui.MonthPicker(f).Label("Competence").Required() }),
				`
month := ui.NewField(form, "month", "", ui.Required[string]("Fill this in"))
ui.MonthPicker(month).Label("Competence").Required()
ui.Button("Check").OnClick(func() { form.Validate() })`),
		),
	)
}

func yearSections() ui.Component {
	year := func() *ui.Field[int] { return ui.NewField(ui.NewForm(), "year", 2026) }
	form := ui.NewForm()
	required := ui.NewField(form, "year", 0, ui.Required[int]("Fill this in"))
	return sections(
		section("Limits and blocked dates",
			example(
				narrow(ui.YearPicker(year()).Label("Fiscal year").Min(2020).Max(2030)),
				`
ui.YearPicker(year).Label("Fiscal year").Min(2020).Max(2030)`),
		),
		section("Label, help and states",
			example(
				eachState(func(label string, s formState) ui.Component {
					return dress(ui.YearPicker(year()).Label(label), s, "The year of the books.")
				}),
				statesSource("ui.YearPicker(field)")),
		),
		section("Placeholder, attributes and classes",
			prose("`Placeholder`, `Attr` and `Class` reach the control for what has no method of its own."),
			example(
				narrow(ui.YearPicker(ui.NewField(ui.NewForm(), "none", 0)).Label("Fiscal year").Placeholder("Nothing chosen yet").Attr("data-field", "extra").Class("doc-wide")),
				`
ui.YearPicker(field).Label("Fiscal year").
	Placeholder("Nothing chosen yet").
	Attr("data-field", "extra").
	Class("my-field")`),
		),
		section("Errors and validation",
			prose("The checks belong to the field. The message appears under the control once it was left or the form was validated."),
			example(
				narrow(ui.YearPicker(required).Label("Fiscal year").Required(),
					ui.HBox(button("Check").OnClick(func() { form.Validate() }),
						button("Start over").Variant(ui.Ghost).OnClick(func() { form.Reset() })).Gap(8)),
				`
year := ui.NewField(form, "year", 0, ui.Required[int]("Fill this in"))
ui.YearPicker(year).Label("Fiscal year").Required()
ui.Button("Check").OnClick(func() { form.Validate() })`),
		),
	)
}

func timeSections() ui.Component {
	at := func() *ui.Field[string] { return ui.NewField(ui.NewForm(), "time", "09:30") }
	return sections(
		section("Interval and limits",
			prose("`Step` is the interval of the list, in minutes; any minute can still be typed. `Min` and `Max` are the first and the last time accepted."),
			example(
				ui.Grid(
					ui.TimePicker(at()).Label("Every 30 minutes"),
					ui.TimePicker(at()).Label("Every 5 minutes").Step(5),
					ui.TimePicker(at()).Label("Office hours").Step(60).Min("08:00").Max("18:00"),
				).Columns(1).MD(ui.Columns(3)).Gap(16),
				`
ui.TimePicker(at).Label("Every 30 minutes")
ui.TimePicker(at).Label("Every 5 minutes").Step(5)
ui.TimePicker(at).Label("Office hours").Step(60).Min("08:00").Max("18:00")`),
		),
		section("Label, help and states",
			example(
				eachState(func(label string, s formState) ui.Component {
					return dress(ui.TimePicker(at()).Label(label), s, "When the doors open.")
				}),
				statesSource("ui.TimePicker(field)")),
		),
		section("Placeholder, attributes and classes",
			prose("`Placeholder`, `Attr` and `Class` reach the control for what has no method of its own."),
			example(
				narrow(ui.TimePicker(ui.NewField(ui.NewForm(), "none", "")).Label("Opens at").Placeholder("Nothing chosen yet").Attr("data-field", "extra").Class("doc-wide")),
				`
ui.TimePicker(field).Label("Opens at").
	Placeholder("Nothing chosen yet").
	Attr("data-field", "extra").
	Class("my-field")`),
		),
		section("Errors and validation",
			prose("The checks belong to the field. The message appears under the control once it was left or the form was validated."),
			example(
				checked(func(f *ui.Field[string]) ui.Component { return ui.TimePicker(f).Label("Opens at").Required() }),
				`
at := ui.NewField(form, "at", "", ui.Required[string]("Fill this in"))
ui.TimePicker(at).Label("Opens at").Required()
ui.Button("Check").OnClick(func() { form.Validate() })`),
		),
	)
}

func dateTimeSections() ui.Component {
	at := func() *ui.Field[string] { return ui.NewField(ui.NewForm(), "when", "2026-03-20T14:30") }
	return sections(
		section("Format and language",
			example(
				datesInLanguages(func(l ui.DateLocale) ui.Component { return ui.DateTimePicker(at()).Label("Appointment").Locale(l) }),
				`
ui.DateTimePicker(when).Label("Agendamento").Locale(ptbr.Locale.Date)`),
		),
		section("Interval and limits",
			prose("`Min`, `Max` and `Disable` apply to the date; `Step` is the interval of the list of times."),
			example(
				narrow(ui.DateTimePicker(at()).Label("Visit").Step(15).Min("2026-03-10").Max("2026-04-20").Disable(weekend)),
				`
ui.DateTimePicker(when).Label("Visit").
	Step(15).
	Min("2026-03-10").
	Max("2026-04-20").
	Disable(func(iso string) bool { return isWeekend(iso) })`),
		),
		section("Label, help and states",
			example(
				eachState(func(label string, s formState) ui.Component {
					return dress(ui.DateTimePicker(at()).Label(label), s, "Local time of the office.")
				}),
				statesSource("ui.DateTimePicker(field)")),
		),
		section("Placeholder, attributes and classes",
			prose("`Placeholder`, `Attr` and `Class` reach the control for what has no method of its own."),
			example(
				narrow(ui.DateTimePicker(ui.NewField(ui.NewForm(), "none", "")).Label("Visit").Placeholder("Nothing chosen yet").Attr("data-field", "extra").Class("doc-wide")),
				`
ui.DateTimePicker(field).Label("Visit").
	Placeholder("Nothing chosen yet").
	Attr("data-field", "extra").
	Class("my-field")`),
		),
		section("Errors and validation",
			prose("The checks belong to the field. The message appears under the control once it was left or the form was validated."),
			example(
				checked(func(f *ui.Field[string]) ui.Component { return ui.DateTimePicker(f).Label("Visit").Required() }),
				`
when := ui.NewField(form, "when", "", ui.Required[string]("Fill this in"))
ui.DateTimePicker(when).Label("Visit").Required()
ui.Button("Check").OnClick(func() { form.Validate() })`),
		),
	)
}
