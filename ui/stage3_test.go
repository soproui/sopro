package ui_test

import (
	"strings"
	"testing"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/locale/ptbr"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func TestNumberInput(t *testing.T) {
	form := ui.NewForm()
	qty := ui.NewField(form, "qty", 3)
	n := render(t, ui.NumberInput(qty).Label("Quantity").Min(1).Max(10).Step(2).Required().Help("Units"))
	in := first(t, n, "sopro-input")
	label := first(t, n, "sopro-label")
	if in.Prop("value") != "3" || in.Attr("min") != "1" || in.Attr("max") != "10" || in.Attr("step") != "2" ||
		label.Attr("for") != in.Attr("id") || label.Text() != "Quantity *" || in.Attr("aria-required") != "true" ||
		!strings.Contains(in.Attr("aria-describedby"), "-help") {
		t.Fatalf("number input: %s", n.HTML())
	}
	typeIn(in, "42")
	if qty.Get() != 42 || !form.Dirty().Get() {
		t.Fatalf("typed value = %d", qty.Get())
	}
	in.Dispatch("blur", dom.Event{})
	if qty.Get() != 10 || in.Prop("value") != "10" {
		t.Fatalf("blur clamps to the range: %d, %q", qty.Get(), in.Prop("value"))
	}
	typeIn(in, "")
	if qty.Get() != 0 || in.Prop("value") != "" {
		t.Fatalf("empty is zero and is not rewritten while typing: %d, %q", qty.Get(), in.Prop("value"))
	}
	qty.Set(7) // from the application
	if in.Prop("value") != "7" {
		t.Fatalf("a value set by the application is shown: %q", in.Prop("value"))
	}
}

func TestCurrencyInput(t *testing.T) {
	form := ui.NewForm()
	price := ui.NewField(form, "price", int64(123450))
	control := ui.CurrencyInput(price).Label("Price").Format(",", ".").Symbol("R$")
	n := render(t, control)
	in := first(t, n, "sopro-input")
	if in.Prop("value") != "1.234,50" || first(t, n, "sopro-input-prefix").Text() != "R$" {
		t.Fatalf("formatted value: %s", n.HTML())
	}
	typeIn(in, "99,9")
	if price.Get() != 9990 || in.Prop("value") != "99,9" {
		t.Fatalf("typing: %d, %q", price.Get(), in.Prop("value"))
	}
	in.Dispatch("blur", dom.Event{})
	if in.Prop("value") != "99,90" {
		t.Fatalf("blur formats: %q", in.Prop("value"))
	}
	for text, want := range map[string]int64{"": 0, "5": 500, "1.000": 100000, "R$ 1.234,567": 123456, "-0,05": -5, ",5": 50, "99.999.999.999,99": 9999999999999} {
		if got := control.ParseAmount(text); got != want {
			t.Errorf("ParseAmount(%q) = %d, want %d", text, got, want)
		}
	}
	plain := ui.CurrencyInput(price)
	for amount, want := range map[int64]string{0: "0.00", 5: "0.05", 100000000: "1,000,000.00", -1250: "-12.50"} {
		if got := plain.FormatAmount(amount); got != want {
			t.Errorf("FormatAmount(%d) = %q, want %q", amount, got, want)
		}
	}
	if got := ui.CurrencyInput(price).Decimals(0).FormatAmount(1500); got != "1,500" {
		t.Errorf("no decimals: %q", got)
	}
}

var cities = []ui.Option{{Value: "lis", Label: "Lisbon"}, {Value: "opo", Label: "Porto"}, {Value: "rec", Label: "Recife"}, {Value: "lua", Label: "Luanda"}}

func optionTexts(n dom.Node) string {
	var out []string
	for _, o := range n.ByClass("sopro-combo-option") {
		text := o.Text()
		if o.HasClass("is-active") {
			text = "[" + text + "]"
		}
		if o.Attr("aria-selected") == "true" {
			text += "*"
		}
		out = append(out, text)
	}
	return strings.Join(out, " ")
}

func TestCombobox(t *testing.T) {
	form := ui.NewForm()
	city := ui.NewField(form, "city", "opo", ui.Required[string]("Pick a city"))
	n := render(t, ui.Combobox(city, cities...).Label("City").Placeholder("Search"))
	in := first(t, n, "sopro-combo-input")
	list := first(t, n, "sopro-combo-list")
	if in.Prop("value") != "Porto" || in.Attr("role") != "combobox" || in.Attr("aria-expanded") != "false" ||
		in.Attr("aria-controls") != list.Attr("id") || list.Attr("role") != "listbox" ||
		list.Attr("aria-labelledby") != first(t, n, "sopro-label").Attr("id") || list.HasClass("is-open") {
		t.Fatalf("closed combobox: %s", n.HTML())
	}
	in.Key("ArrowDown")
	if in.Attr("aria-expanded") != "true" || !list.HasClass("is-open") || list.Attr("data-side") != "bottom" ||
		optionTexts(n) != "[Lisbon] Porto* Recife Luanda" {
		t.Fatalf("open: %q %s", optionTexts(n), n.HTML())
	}
	in.Key("ArrowDown")
	in.Key("ArrowDown")
	if !strings.HasSuffix(in.Attr("aria-activedescendant"), "-2") || optionTexts(n) != "Lisbon Porto* [Recife] Luanda" {
		t.Fatalf("arrows: %q, %q", in.Attr("aria-activedescendant"), optionTexts(n))
	}
	in.Key("ArrowUp")
	in.Key("ArrowUp")
	in.Key("ArrowUp") // wraps
	if optionTexts(n) != "Lisbon Porto* Recife [Luanda]" {
		t.Fatalf("wrap: %q", optionTexts(n))
	}

	typeIn(in, "re")
	if optionTexts(n) != "[Recife]" {
		t.Fatalf("filter: %q", optionTexts(n))
	}
	prevented := false
	in.Dispatch("keydown", dom.Event{KeyName: "Enter", DefaultPrevented: &prevented})
	if city.Get() != "rec" || in.Prop("value") != "Recife" || in.Attr("aria-expanded") != "false" || !prevented {
		t.Fatalf("Enter picks: %q %q", city.Get(), in.Prop("value"))
	}

	// Text that matches nothing: the list says so and blur restores the choice.
	typeIn(in, "zzz")
	if first(t, n, "sopro-combo-empty").Text() != "No results" {
		t.Fatalf("empty list: %s", list.HTML())
	}
	in.Dispatch("blur", dom.Event{})
	if city.Get() != "rec" || in.Prop("value") != "Recife" || list.HasClass("is-open") {
		t.Fatalf("blur restores: %q %q", city.Get(), in.Prop("value"))
	}
	// Escape closes without choosing; an emptied control clears the field.
	in.Key("ArrowDown")
	in.Key("Escape")
	if in.Attr("aria-expanded") != "false" || city.Get() != "rec" {
		t.Fatal("Escape closes and keeps the value")
	}
	typeIn(in, "")
	in.Dispatch("blur", dom.Event{})
	if city.Get() != "" || first(t, n, "sopro-field-error").Text() != "Pick a city" {
		t.Fatalf("cleared: %q, error %q", city.Get(), first(t, n, "sopro-field-error").Text())
	}
	// A click picks too, and a value set by the application shows its label.
	in.Click()
	n.ByClass("sopro-combo-option")[0].Click()
	if city.Get() != "lis" || in.Prop("value") != "Lisbon" {
		t.Fatalf("click: %q", city.Get())
	}
	city.Set("lua")
	if in.Prop("value") != "Luanda" {
		t.Fatalf("set by the application: %q", in.Prop("value"))
	}
}

func TestComboboxRemoteSearch(t *testing.T) {
	form := ui.NewForm()
	city := ui.NewField(form, "city", "")
	var queries []string
	var answer func([]ui.Option)
	canceled := 0
	n := render(t, ui.Combobox(city).Label("City").Search(func(q string, done func([]ui.Option)) func() {
		queries = append(queries, q)
		answer = done
		return func() { canceled++ }
	}))
	in := first(t, n, "sopro-combo-input")
	typeIn(in, "l")
	typeIn(in, "li")
	if len(queries) != 0 {
		t.Fatalf("the search waits for a pause: %v", queries)
	}
	dom.Advance(200)
	if len(queries) != 1 || queries[0] != "li" {
		t.Fatalf("one search with the last text: %v", queries)
	}
	typeIn(in, "lis")
	if canceled != 1 {
		t.Fatalf("a newer search cancels the one in flight: %d", canceled)
	}
	dom.Advance(200)
	answer([]ui.Option{{Value: "lis", Label: "Lisbon"}})
	if optionTexts(n) != "[Lisbon]" {
		t.Fatalf("results: %q", optionTexts(n))
	}
	in.Key("Enter")
	if city.Get() != "lis" || in.Prop("value") != "Lisbon" {
		t.Fatalf("picked: %q %q", city.Get(), in.Prop("value"))
	}
}

func TestMultiSelect(t *testing.T) {
	form := ui.NewForm()
	picked := ui.NewListField(form, "cities", []string{"opo"}, ui.NotEmpty[string]("Pick at least one"))
	n := render(t, ui.MultiSelect(picked, cities...).Label("Cities").
		RemoveLabel(func(l string) string { return "Remover " + l }))
	in := first(t, n, "sopro-combo-input")
	chips := func() string {
		var out []string
		for _, c := range n.ByClass("sopro-chip") {
			out = append(out, c.Text())
		}
		return strings.Join(out, ",")
	}
	if chips() != "Porto" || first(t, n, "sopro-combo-list").Attr("aria-multiselectable") != "true" ||
		first(t, n, "sopro-chip-remove").Attr("aria-label") != "Remover Porto" || form.Dirty().Get() {
		t.Fatalf("initial: %s", n.HTML())
	}
	in.Key("ArrowDown")
	in.Key("Enter") // Lisbon
	if chips() != "Porto,Lisbon" || in.Attr("aria-expanded") != "true" || optionTexts(n) != "[Lisbon]* Porto* Recife Luanda" || !form.Dirty().Get() {
		t.Fatalf("after picking: chips %q, options %q", chips(), optionTexts(n))
	}
	in.Key("Enter") // picking again removes
	if chips() != "Porto" {
		t.Fatalf("toggle: %q", chips())
	}
	in.Key("Backspace")
	if chips() != "" || len(picked.Get()) != 0 {
		t.Fatalf("Backspace removes the last: %q", chips())
	}
	in.Dispatch("blur", dom.Event{})
	if first(t, n, "sopro-field-error").Text() != "Pick at least one" {
		t.Fatal("the list validator runs")
	}
	picked.Set([]string{"rec", "lua"})
	first(t, n, "sopro-chip-remove").Click()
	if chips() != "Luanda" {
		t.Fatalf("chip removed: %q", chips())
	}
	picked.Set([]string{"opo"})
	if form.Dirty().Get() {
		t.Fatal("back to the initial list is not dirty")
	}
}

func TestComboboxLearnsLabelsLater(t *testing.T) {
	form := ui.NewForm()
	customer := ui.NewField(form, "customer", "12")
	team := ui.NewListField(form, "team", []string{"7"})
	known := reactive.NewSignalFunc[[]ui.Option](nil, nil)
	search := func(string, func([]ui.Option)) func() { return func() {} }
	n := render(t, ui.Box(
		ui.Combobox(customer).Label("Customer").Search(search).Known(known),
		ui.MultiSelect(team).Label("Team").Search(search).Known(known),
	))
	in := first(t, n, "sopro-combo-input")
	if in.Prop("value") != "12" || first(t, n, "sopro-chip").Text() != "7" {
		t.Fatalf("unknown values are shown as they are: %s", n.HTML())
	}
	known.Set([]ui.Option{{Value: "12", Label: "Ana Lima"}, {Value: "7", Label: "Rui"}})
	if in.Prop("value") != "Ana Lima" || first(t, n, "sopro-chip").Text() != "Rui" ||
		first(t, n, "sopro-chip-remove").Attr("aria-label") != "Remove Rui" {
		t.Fatalf("labels learned later: %q, %s", in.Prop("value"), n.HTML())
	}
}

var _ = reactive.Batch

func TestDatePicker(t *testing.T) {
	dom.SetToday(2026, 3, 10)
	form := ui.NewForm()
	due := ui.NewField(form, "due", "2026-03-21")
	n := render(t, ui.DatePicker(due).Label("Due date").Locale(ptbr.Locale.Date).Min("2026-03-05").Max("2026-04-20"))
	dom.SetToday(2026, 3, 10) // render resets the fake document
	in := first(t, n, "sopro-date-input")
	trigger := first(t, n, "sopro-popover-trigger")
	if in.Prop("value") != "21/03/2026" || trigger.Attr("aria-label") != "Escolher data" || in.Attr("placeholder") != "31/12/2026" {
		t.Fatalf("closed picker: %s", n.HTML())
	}
	// Typing a date sets the field; what is not a date is undone on blur.
	typeIn(in, "07/04/2026")
	if due.Get() != "2026-04-07" {
		t.Fatalf("typed date: %q", due.Get())
	}
	typeIn(in, "31/02/2026")
	typeIn(in, "01/01/2026") // before Min
	if due.Get() != "2026-04-07" {
		t.Fatalf("invalid and out-of-range text leave the field alone: %q", due.Get())
	}
	in.Dispatch("blur", dom.Event{})
	if in.Prop("value") != "07/04/2026" {
		t.Fatalf("blur restores the text: %q", in.Prop("value"))
	}
	due.Set("2026-03-21")
	if in.Prop("value") != "21/03/2026" {
		t.Fatalf("set by the application: %q", in.Prop("value"))
	}

	trigger.Click()
	cal := first(t, n, "sopro-calendar")
	title := func() string { return first(t, cal, "sopro-calendar-title").Text() }
	focused := func() string {
		a, _ := dom.ActiveElement()
		return a.Attr("aria-label")
	}
	days := cal.ByClass("sopro-day")
	if title() != "Março 2026" || len(days) != 31 || focused() != "21 Março 2026" ||
		!days[20].HasClass("is-selected") || days[9].Attr("aria-current") != "date" ||
		!days[3].BoolProp("disabled") || days[4].BoolProp("disabled") {
		t.Fatalf("calendar: title %q, focus %q, %s", title(), focused(), cal.HTML())
	}
	// March 2026 starts on a Sunday: no leading blanks with Sunday first.
	firstRow := first(t, cal, "sopro-calendar-grid").ChildNodes()[1].ChildNodes()[0]
	if len(firstRow.ChildNodes()) != 7 || firstRow.ChildNodes()[0].Text() != "1" {
		t.Fatalf("first week: %s", firstRow.HTML())
	}
	// The grid is drawn again for each month: ask for the one on screen.
	grid := func() dom.Node { return first(t, cal, "sopro-calendar-grid") }
	grid().Key("ArrowRight")
	grid().Key("ArrowDown")
	if focused() != "29 Março 2026" {
		t.Fatalf("arrows: %q", focused())
	}
	grid().Key("Home")
	if focused() != "29 Março 2026" { // a Sunday, already the start of the week
		t.Fatalf("Home: %q", focused())
	}
	grid().Key("End")
	grid().Key("ArrowDown") // 4 April + 7
	if title() != "Abril 2026" || focused() != "11 Abril 2026" {
		t.Fatalf("crossing the month: title %q, focus %q", title(), focused())
	}
	grid().Key("PageUp")
	if title() != "Março 2026" || focused() != "11 Março 2026" {
		t.Fatalf("PageUp: %q %q", title(), focused())
	}
	a, _ := dom.ActiveElement()
	a.Click()
	if due.Get() != "2026-03-11" || in.Prop("value") != "11/03/2026" || len(n.ByClass("sopro-calendar")) != 0 {
		t.Fatalf("picked: %q %q", due.Get(), in.Prop("value"))
	}
	if a, _ := dom.ActiveElement(); !a.Equal(in) {
		t.Fatal("focus returns to the text control")
	}

	// The month buttons, and a week that starts on Monday.
	other := ui.English.Date
	other.FirstDay = 1
	empty := ui.NewField(form, "start", "")
	m := render(t, ui.DatePicker(empty).Label("Start").Locale(other))
	dom.SetToday(2026, 3, 10)
	first(t, m, "sopro-popover-trigger").Click()
	cal = first(t, m, "sopro-calendar")
	if title() != "March 2026" || focused() != "10 March 2026" {
		t.Fatalf("an empty field opens on today: %q %q", title(), focused())
	}
	week := first(t, cal, "sopro-calendar-grid").ChildNodes()[1].ChildNodes()[0]
	if week.ChildNodes()[6].Text() != "1" || week.ChildNodes()[0].Text() != "" {
		t.Fatalf("Monday first puts Sunday the 1st last: %s", week.HTML())
	}
	cal.ByClass("sopro-btn")[1].Click() // next month
	if title() != "April 2026" {
		t.Fatalf("next month: %q", title())
	}
}

func TestTree(t *testing.T) {
	selected := reactive.NewSignal("b1")
	var activated []string
	n := render(t, ui.Tree(
		ui.TreeNode{ID: "a", Label: "Alpha", Children: []ui.TreeNode{{ID: "a1", Label: "Alpha one"}}},
		ui.TreeNode{ID: "b", Label: "Beta", Open: true, Children: []ui.TreeNode{
			{ID: "b1", Label: "Beta one"},
			{ID: "b2", Label: "Beta two", Children: []ui.TreeNode{{ID: "b2x", Label: "Deep"}}},
		}},
		ui.TreeNode{ID: "c", Label: "Gamma"},
	).Selected(selected).Label("Folders").OnActivate(func(id string) { activated = append(activated, id) }))
	items := func() map[string]dom.Node {
		out := map[string]dom.Node{}
		for _, it := range n.ByClass("sopro-tree-item") {
			out[first(t, it, "sopro-tree-label").Text()] = it
		}
		return out
	}
	focused := func() string {
		a, _ := dom.ActiveElement()
		return first(t, a, "sopro-tree-label").Text()
	}
	it := items()
	if n.Attr("role") != "tree" || n.Attr("aria-label") != "Folders" || len(it) != 5 ||
		it["Alpha"].Attr("aria-expanded") != "false" || it["Beta"].Attr("aria-expanded") != "true" ||
		it["Gamma"].HasAttr("aria-expanded") || it["Beta one"].Attr("aria-level") != "2" ||
		it["Beta two"].Attr("aria-posinset") != "2" || it["Beta two"].Attr("aria-setsize") != "2" ||
		it["Beta one"].Attr("aria-selected") != "true" || it["Beta one"].Attr("tabindex") != "0" ||
		it["Alpha"].Attr("tabindex") != "-1" {
		t.Fatalf("tree: %s", n.HTML())
	}
	it["Beta one"].Focus()
	n.Key("ArrowDown") // Beta two
	n.Key("ArrowRight")
	if items()["Beta two"].Attr("aria-expanded") != "true" || focused() != "Beta two" || len(items()) != 6 {
		t.Fatalf("right expands: focus %q", focused())
	}
	n.Key("ArrowRight") // to the first child
	if focused() != "Deep" || items()["Deep"].Attr("aria-level") != "3" {
		t.Fatalf("right again goes to the child: %q", focused())
	}
	n.Key("ArrowLeft") // a leaf: to the parent
	n.Key("ArrowLeft") // open: collapse
	if focused() != "Beta two" || items()["Beta two"].Attr("aria-expanded") != "false" || len(items()) != 5 {
		t.Fatalf("left: focus %q", focused())
	}
	n.Key("End")
	n.Key("Enter")
	if focused() != "Gamma" || selected.Get() != "c" || items()["Gamma"].Attr("aria-selected") != "true" ||
		items()["Gamma"].Attr("tabindex") != "0" || len(activated) != 1 || activated[0] != "c" {
		t.Fatalf("End and Enter: focus %q, selected %q, %v", focused(), selected.Get(), activated)
	}
	n.Key("Home")
	n.Key("ArrowUp") // stays
	if focused() != "Alpha" {
		t.Fatalf("Home: %q", focused())
	}
	first(t, items()["Alpha"], "sopro-tree-row").Click()
	if items()["Alpha"].Attr("aria-expanded") != "true" || selected.Get() != "a" || len(items()) != 6 {
		t.Fatalf("a click expands and selects: %q", selected.Get())
	}
}
