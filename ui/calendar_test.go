package ui_test

import (
	"strings"
	"testing"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func button(t *testing.T, n dom.Node, label string) dom.Node {
	t.Helper()
	for _, class := range []string{"sopro-day", "sopro-btn"} {
		for _, b := range n.ByClass(class) {
			if b.Attr("aria-label") == label || b.Text() == label {
				return b
			}
		}
	}
	t.Fatalf("no button %q", label)
	return dom.Node{}
}

func pressed(n dom.Node) string {
	var out []string
	for _, b := range n.ByClass("sopro-day") {
		if b.Attr("aria-pressed") == "true" {
			out = append(out, b.Attr("aria-label"))
		}
	}
	return strings.Join(out, ",")
}

func TestInlineCalendar(t *testing.T) {
	dom.Reset()
	dom.SetToday(2026, 3, 10)
	value := reactive.NewSignal("2026-03-21")
	n := render(t, ui.Calendar(value, value.Set).Min("2026-03-05").
		Disable(func(iso string) bool { return iso == "2026-03-22" }))
	dom.SetToday(2026, 3, 10) // render resets the fake document
	if pressed(n) != "21 March 2026" {
		t.Fatalf("marked: %q", pressed(n))
	}
	if !button(t, n, "4 March 2026").BoolProp("disabled") || !button(t, n, "22 March 2026").BoolProp("disabled") ||
		button(t, n, "23 March 2026").BoolProp("disabled") {
		t.Fatal("Min and Disable decide what can be picked")
	}
	day := button(t, n, "23 March 2026")
	day.Click()
	if value.Get() != "2026-03-23" || pressed(n) != "23 March 2026" {
		t.Fatalf("value %q, marked %q", value.Get(), pressed(n))
	}
	if len(n.ByClass("sopro-day")) == 0 || button(t, n, "23 March 2026") != day {
		t.Fatal("marking the selection must not draw the days again")
	}

	// Up to the months, up to the years, and back down.
	title := first(t, n, "sopro-calendar-up")
	title.Click()
	if title.Text() != "2026" || len(n.ByClass("sopro-calendar-cell")) != 12 {
		t.Fatalf("months: title %q", title.Text())
	}
	title.Click()
	if title.Text() != "2016 – 2027" {
		t.Fatalf("years: title %q", title.Text())
	}
	button(t, n, "2024").Click()
	if title.Text() != "2024" {
		t.Fatalf("a year opens its months: %q", title.Text())
	}
	button(t, n, "February 2024").Click()
	if title.Text() != "February 2024" || value.Get() != "2026-03-23" {
		t.Fatalf("a month opens its days and picks nothing: %q %q", title.Text(), value.Get())
	}
	if button(t, n, "29 February 2024").Text() != "29" {
		t.Fatal("2024 is a leap year")
	}
}

func TestDateRangePicker(t *testing.T) {
	dom.Reset()
	dom.SetToday(2026, 3, 10)
	form := ui.NewForm()
	from := ui.NewField(form, "from", "", ui.Required[string]("Choose a period"))
	to := ui.NewField(form, "to", "")
	n := render(t, ui.DateRangePicker(from, to).Label("Period").
		Presets(ui.LastDays("Last 7 days", 7), ui.ThisMonth("This month"), ui.LastMonth("Last month")))
	dom.SetToday(2026, 3, 10) // render resets the fake document
	in := first(t, n, "sopro-date-input")
	if !in.HasAttr("readonly") || in.Prop("value") != "" {
		t.Fatal("an empty, read-only control")
	}
	in.Click()
	cal := first(t, n, "sopro-calendar")
	button(t, cal, "20 March 2026").Click()
	if from.Get() != "" || pressed(cal) != "20 March 2026" || len(n.ByClass("sopro-calendar")) != 1 {
		t.Fatalf("the first click marks one end and keeps the calendar open: %q", pressed(cal))
	}
	button(t, cal, "12 March 2026").Click() // earlier than the first: the ends are put in order
	if from.Get() != "2026-03-12" || to.Get() != "2026-03-20" || in.Prop("value") != "2026-03-12 – 2026-03-20" {
		t.Fatalf("range %q..%q shown %q", from.Get(), to.Get(), in.Prop("value"))
	}
	if len(n.ByClass("sopro-calendar")) != 0 {
		t.Fatal("the second click closes the calendar")
	}
	if active, _ := dom.ActiveElement(); active != in {
		t.Fatal("focus goes back to the control")
	}

	in.Key("ArrowDown")
	cal = first(t, n, "sopro-calendar")
	if pressed(cal) != "12 March 2026,20 March 2026" || len(cal.ByClass("is-in-range")) != 7 {
		t.Fatalf("reopened: %q, %d in range", pressed(cal), len(cal.ByClass("is-in-range")))
	}
	button(t, cal, "Last 7 days").Click()
	if from.Get() != "2026-03-04" || to.Get() != "2026-03-10" {
		t.Fatalf("last 7 days: %q..%q", from.Get(), to.Get())
	}
	in.Click()
	button(t, first(t, n, "sopro-calendar"), "Last month").Click()
	if from.Get() != "2026-02-01" || to.Get() != "2026-02-28" {
		t.Fatalf("last month: %q..%q", from.Get(), to.Get())
	}
	in.Click()
	button(t, first(t, n, "sopro-calendar"), "Clear").Click()
	if from.Get() != "" || to.Get() != "" || in.Prop("value") != "" {
		t.Fatal("Clear empties both")
	}
	if form.Validate() || first(t, n, "sopro-field-error").Text() != "Choose a period" {
		t.Fatal("the message of the first field is shown")
	}
}

func TestMonthAndYearPickers(t *testing.T) {
	dom.Reset()
	dom.SetToday(2026, 3, 10)
	form := ui.NewForm()
	month := ui.NewField(form, "month", "2026-01")
	n := render(t, ui.MonthPicker(month).Label("Competence").Max("2026-03"))
	dom.SetToday(2026, 3, 10) // render resets the fake document
	in := first(t, n, "sopro-date-input")
	if in.Prop("value") != "January 2026" {
		t.Fatalf("shown %q", in.Prop("value"))
	}
	in.Click()
	cal := first(t, n, "sopro-calendar")
	if !button(t, cal, "April 2026").BoolProp("disabled") {
		t.Fatal("Max")
	}
	if button(t, cal, "January 2026").Attr("aria-pressed") != "true" {
		t.Fatal("the month of the field is marked")
	}
	button(t, cal, "March 2026").Click()
	if month.Get() != "2026-03" || in.Prop("value") != "March 2026" || len(n.ByClass("sopro-calendar")) != 0 {
		t.Fatalf("month %q shown %q", month.Get(), in.Prop("value"))
	}

	year := ui.NewField(form, "year", 0)
	y := render(t, ui.YearPicker(year).Label("Year").Min(2020))
	dom.SetToday(2026, 3, 10) // render resets the fake document
	yin := first(t, y, "sopro-date-input")
	yin.Click()
	ycal := first(t, y, "sopro-calendar")
	if !button(t, ycal, "2019").BoolProp("disabled") {
		t.Fatal("Min")
	}
	button(t, ycal, "2025").Click()
	if year.Get() != 2025 || yin.Prop("value") != "2025" {
		t.Fatalf("year %d shown %q", year.Get(), yin.Prop("value"))
	}
}

func TestTimePicker(t *testing.T) {
	form := ui.NewForm()
	at := ui.NewField(form, "at", "")
	n := render(t, ui.TimePicker(at).Label("Starts at").Step(15).Min("08:00").Max("18:00"))
	in := first(t, n, "sopro-date-input")
	typed := func(text string) {
		in.SetProp("value", text)
		in.Dispatch("input", dom.Event{TargetValue: text})
	}
	for text, want := range map[string]string{"9": "09:00", "930": "09:30", "9:45": "09:45", "17:05": "17:05", "": ""} {
		typed(text)
		if at.Get() != want {
			t.Errorf("typed %q: field %q, want %q", text, at.Get(), want)
		}
	}
	typed("1215")
	for _, bad := range []string{"25", "12:7", "ab", "07:59", "18:01", "12:60"} {
		typed(bad)
		if at.Get() != "12:15" {
			t.Errorf("typed %q: field %q; what is not an accepted time changes nothing", bad, at.Get())
		}
	}
	in.Dispatch("blur", dom.Event{})
	if in.Prop("value") != "12:15" {
		t.Fatalf("leaving the control writes the time of the field: %q", in.Prop("value"))
	}
	first(t, n, "sopro-popover-trigger").Click()
	times := first(t, n, "sopro-times").ByClass("sopro-time")
	if len(times) != 41 || times[0].Text() != "08:00" || times[40].Text() != "18:00" {
		t.Fatalf("%d times, from %q", len(times), times[0].Text())
	}
	if active, _ := dom.ActiveElement(); active.Text() != "12:15" || active.Attr("aria-pressed") != "true" {
		t.Fatalf("the list opens on the time of the field: %q", active.Text())
	}
	times[2].Click()
	if at.Get() != "08:30" || in.Prop("value") != "08:30" || len(n.ByClass("sopro-times")) != 0 {
		t.Fatalf("picked %q shown %q", at.Get(), in.Prop("value"))
	}
}

func TestDateTimePicker(t *testing.T) {
	form := ui.NewForm()
	when := ui.NewField(form, "when", "2026-03-21T14:30", ui.Required[string]("Say when"))
	n := render(t, ui.DateTimePicker(when).Label("Appointment"))
	inputs := n.ByClass("sopro-date-input")
	if len(inputs) != 2 || inputs[0].Prop("value") != "2026-03-21" || inputs[1].Prop("value") != "14:30" {
		t.Fatalf("parts: %d", len(inputs))
	}
	if inputs[0].Attr("aria-label") != "Date" || inputs[1].Attr("aria-label") != "Time" || n.Attr("role") != "group" {
		t.Fatal("each part is named, inside a group")
	}
	inputs[1].SetProp("value", "9")
	inputs[1].Dispatch("input", dom.Event{TargetValue: "9"})
	if when.Get() != "2026-03-21T09:00" {
		t.Fatalf("time changed: %q", when.Get())
	}
	when.Set("2026-04-01T08:15")
	if inputs[0].Prop("value") != "2026-04-01" || inputs[1].Prop("value") != "08:15" {
		t.Fatalf("a value set by the program reaches both parts: %q %q", inputs[0].Prop("value"), inputs[1].Prop("value"))
	}
	inputs[0].SetProp("value", "")
	inputs[0].Dispatch("input", dom.Event{TargetValue: ""})
	if when.Get() != "" || inputs[1].Prop("value") != "" {
		t.Fatalf("clearing the date clears both: %q %q", when.Get(), inputs[1].Prop("value"))
	}
	errs := n.ByClass("sopro-field-error") // the last is that of the whole control
	if form.Validate() || errs[len(errs)-1].Text() != "Say when" {
		t.Fatal("the field is validated as one")
	}
	if active, _ := dom.ActiveElement(); active != inputs[0] {
		t.Fatal("focus goes to the date")
	}
	inputs[0].SetProp("value", "2026-05-02")
	inputs[0].Dispatch("input", dom.Event{TargetValue: "2026-05-02"})
	if when.Get() != "2026-05-02T00:00" || inputs[1].Prop("value") != "00:00" {
		t.Fatalf("a date without a time is midnight: %q %q", when.Get(), inputs[1].Prop("value"))
	}
}
