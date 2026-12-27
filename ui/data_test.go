package ui_test

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

type fieldErrors map[string]string

func (fieldErrors) Error() string                    { return "invalid" }
func (f fieldErrors) FieldErrors() map[string]string { return f }

func first(t *testing.T, n dom.Node, class string) dom.Node {
	t.Helper()
	found := n.ByClass(class)
	if len(found) == 0 {
		t.Fatalf("no element with class %s in %s", class, n.HTML())
	}
	return found[0]
}

func typeIn(n dom.Node, value string) {
	n.SetProp("value", value)
	n.Dispatch("input", dom.Event{TargetValue: value})
}

func TestFormValidationAndSubmit(t *testing.T) {
	form := ui.NewForm()
	name := ui.NewField(form, "name", "", ui.Required[string]("Name is required"), ui.MinLen(3, "Too short"))
	email := ui.NewField(form, "email", "", ui.Email("Invalid e-mail"))
	plan := ui.NewField(form, "plan", "free")
	terms := ui.NewField(form, "terms", false, ui.Required[bool]("Accept the terms"))

	var send func(error)
	sends := 0
	n := render(t, form.View(func(done func(error)) { sends++; send = done },
		ui.Input(name).Label("Name").Help("As on the contract").Required().Placeholder("Ana"),
		ui.Input(email).Label("E-mail").Type("email"),
		ui.Select(plan, ui.Option{Value: "free", Label: "Free"}, ui.Option{Value: "pro", Label: "Pro"}).Label("Plan"),
		ui.Checkbox(terms).Label("I accept the terms"),
		ui.SubmitButton(form, "Save"),
	))
	inputs := n.ByClass("sopro-input")
	nameIn, emailIn, planIn := inputs[0], inputs[1], inputs[2]
	termsIn := first(t, n, "sopro-checkbox")
	button := first(t, n, "sopro-btn")
	banner := first(t, n, "sopro-form-error")
	fields := n.ByClass("sopro-field")

	// Label, help and error are tied to the control.
	id := nameIn.Attr("id")
	label := first(t, fields[0], "sopro-label")
	if id == "" || label.Attr("for") != id || label.Text() != "Name *" ||
		nameIn.Attr("aria-describedby") != id+"-help "+id+"-error" ||
		nameIn.Attr("aria-required") != "true" || nameIn.Attr("aria-invalid") != "false" ||
		nameIn.Attr("placeholder") != "Ana" || emailIn.Attr("type") != "email" ||
		emailIn.Attr("aria-describedby") != emailIn.Attr("id")+"-error" {
		t.Fatalf("name field = %s", fields[0].HTML())
	}
	if planIn.Tag() != "select" || planIn.Prop("value") != "free" || len(planIn.ChildNodes()) != 2 {
		t.Fatalf("select = %s", planIn.HTML())
	}
	if n.Attr("novalidate") != "" || !n.HasAttr("novalidate") || button.Attr("type") != "submit" || !banner.HasAttr("hidden") {
		t.Fatalf("form = %s", n.HTML())
	}

	// Nothing is shown before the user interacts.
	errText := func(i int) string { return first(t, fields[i], "sopro-field-error").Text() }
	if errText(0) != "" || form.Dirty().Get() {
		t.Fatal("a pristine form must show no errors")
	}
	typeIn(nameIn, "An")
	if errText(0) != "" || name.Get() != "An" || !form.Dirty().Get() {
		t.Fatal("typing must not show the error before blur")
	}
	nameIn.Dispatch("blur", dom.Event{})
	if errText(0) != "Too short" || nameIn.Attr("aria-invalid") != "true" {
		t.Fatalf("after blur: %q", errText(0))
	}
	typeIn(nameIn, "")
	if errText(0) != "Name is required" {
		t.Fatalf("empty: %q", errText(0))
	}

	// Submitting an invalid form shows every error, focuses the first
	// invalid control and sends nothing.
	typeIn(emailIn, "ana@")
	prevented := false
	n.Dispatch("submit", dom.Event{DefaultPrevented: &prevented})
	active, _ := dom.ActiveElement()
	if !prevented || sends != 0 || errText(1) != "Invalid e-mail" || errText(3) != "Accept the terms" || !active.Equal(nameIn) {
		t.Fatalf("invalid submit: sends=%d errors=%q,%q", sends, errText(1), errText(3))
	}

	typeIn(nameIn, "Ana Lima")
	typeIn(emailIn, "ana@example.com")
	planIn.Dispatch("change", dom.Event{TargetValue: "pro"})
	termsIn.Dispatch("change", dom.Event{TargetChecked: true})
	if plan.Get() != "pro" || !terms.Get() || errText(0)+errText(1)+errText(3) != "" {
		t.Fatalf("values: plan=%q terms=%v", plan.Get(), terms.Get())
	}

	n.Dispatch("submit", dom.Event{})
	n.Dispatch("submit", dom.Event{}) // a double submit is ignored
	if sends != 1 || !form.Submitting().Get() || !button.BoolProp("disabled") {
		t.Fatalf("submit: sends=%d submitting=%v", sends, form.Submitting().Get())
	}

	// Server-side errors go to their fields; the rest to the form.
	send(fieldErrors{"email": "Already in use", "quota": "exceeded"})
	active, _ = dom.ActiveElement()
	if form.Submitting().Get() || button.BoolProp("disabled") || errText(1) != "Already in use" ||
		banner.HasAttr("hidden") || banner.Text() != "quota: exceeded" || !active.Equal(emailIn) {
		t.Fatalf("server errors: field=%q banner=%q", errText(1), banner.Text())
	}
	typeIn(emailIn, "ana@example.org") // editing clears the server message
	if errText(1) != "" {
		t.Fatalf("server error after edit: %q", errText(1))
	}

	n.Dispatch("submit", dom.Event{})
	if !banner.HasAttr("hidden") {
		t.Fatal("a new submission must clear the form error")
	}
	send(errors.New("network down"))
	if banner.Text() != "network down" || !form.Dirty().Get() {
		t.Fatalf("banner = %q", banner.Text())
	}
	n.Dispatch("submit", dom.Event{})
	send(nil)
	send(errors.New("late duplicate")) // done is honored once
	if form.Dirty().Get() || form.Submitting().Get() || !banner.HasAttr("hidden") {
		t.Fatal("a successful submission must leave the form pristine")
	}

	typeIn(nameIn, "x")
	form.Reset()
	if name.Get() != "Ana Lima" || nameIn.Prop("value") != "Ana Lima" || form.Dirty().Get() || errText(0) != "" {
		t.Fatalf("after reset: %q", name.Get())
	}
	name.Init("Bia")
	if nameIn.Prop("value") != "Bia" || form.Dirty().Get() {
		t.Fatal("Init must set a pristine value")
	}
}

func TestCheckSwitchRadioAndDisabled(t *testing.T) {
	form := ui.NewForm()
	on := ui.NewField(form, "on", true)
	kind := ui.NewField(form, "kind", "b", ui.Check(func(v string) bool { return v != "c" }, "Not C"))
	notes := ui.NewField(form, "notes", "hello")
	locked := reactive.NewSignal(true)
	n := render(t, ui.VBox(
		ui.Switch(on).Label("Active").Disabled(locked),
		ui.RadioGroup(kind, ui.Option{Value: "a", Label: "A"}, ui.Option{Value: "b", Label: "B"}, ui.Option{Value: "c", Label: "C"}).Label("Kind").Disabled(locked),
		ui.TextArea(notes).Label("Notes").Rows(4).Attr("maxlength", "200").Class("wide"),
	))
	sw := first(t, n, "sopro-switch")
	if sw.Attr("role") != "switch" || !sw.BoolProp("checked") || !sw.BoolProp("disabled") {
		t.Fatalf("switch = %s", sw.HTML())
	}
	locked.Set(false)
	sw.Dispatch("change", dom.Event{TargetChecked: false})
	on.Set(true)
	if !sw.BoolProp("checked") || sw.BoolProp("disabled") {
		t.Fatal("switch must follow the field")
	}

	group := first(t, n, "sopro-radio-group")
	radios := n.ByClass("sopro-radio")
	if group.Tag() != "fieldset" || group.Attr("role") != "radiogroup" || len(radios) != 3 ||
		radios[0].Attr("name") == "" || radios[0].Attr("name") != radios[2].Attr("name") ||
		!radios[1].BoolProp("checked") || radios[0].BoolProp("checked") || radios[0].BoolProp("disabled") {
		t.Fatalf("radio group = %s", group.HTML())
	}
	radios[2].Dispatch("change", dom.Event{})
	radios[2].Dispatch("focusout", dom.Event{})
	if kind.Get() != "c" || group.Attr("aria-invalid") != "true" || kind.Error().Get() != "Not C" {
		t.Fatalf("radio: %q invalid=%s", kind.Get(), group.Attr("aria-invalid"))
	}
	kind.Set("a")
	if !radios[0].BoolProp("checked") || radios[2].BoolProp("checked") {
		t.Fatal("radios must follow the field")
	}

	area := first(t, n, "sopro-textarea")
	if area.Tag() != "textarea" || area.Prop("value") != "hello" || area.Attr("rows") != "4" || area.Attr("maxlength") != "200" ||
		len(n.ByClass("wide")) != 1 {
		t.Fatalf("textarea = %s", area.HTML())
	}
}

func TestValidators(t *testing.T) {
	email := ui.Email("bad")
	for in, ok := range map[string]bool{
		"": true, "a@b.co": true, "ana.lima+tag@mail.example.com": true,
		"a": false, "@b.co": false, "a@b": false, "a@.co": false, "a@b.": false, "a b@c.de": false, "a@b@c.de": false,
	} {
		if (email(in) == "") != ok {
			t.Errorf("Email(%q) valid = %v, want %v", in, !ok, ok)
		}
	}
	if ui.Required[string]("r")("  ") != "r" || ui.Required[int]("r")(0) != "r" || ui.Required[int]("r")(3) != "" {
		t.Error("Required")
	}
	if ui.MinLen(3, "m")("é€") != "m" || ui.MinLen(3, "m")("é€x") != "" || ui.MinLen(3, "m")("") != "" {
		t.Error("MinLen counts characters and ignores the empty string")
	}
	if ui.MaxLen(2, "m")("é€x") != "m" || ui.MaxLen(2, "m")("é€") != "" {
		t.Error("MaxLen")
	}
}

type row struct {
	ID   int
	Name string
}

func TestTableSortEmptyAndBusy(t *testing.T) {
	rows := reactive.NewSignalFunc([]row{{1, "Ana"}, {2, "Bia"}}, nil)
	busy := reactive.NewSignal(false)
	sort := reactive.NewSignal(ui.SortBy{})
	n := render(t, ui.Table(rows, func(r row) int { return r.ID },
		ui.Column[row]{Title: "Name", Sort: "name", Cell: func(r row) ui.Component { return ui.Text(r.Name) }},
		ui.Column[row]{Title: "ID", End: true, Width: "80px", Cell: func(r row) ui.Component { return ui.Badge("#") }},
	).Caption("Customers").Busy(busy).Sort(sort).Empty(ui.EmptyState("Nothing here", "Try another search", ui.Button("Clear"))))

	table := first(t, n, "sopro-table")
	ths := table.ChildNodes()[0].ChildNodes()[0].ChildNodes()
	body := table.ChildNodes()[1]
	trs := func() []dom.Node {
		var out []dom.Node
		for _, c := range body.ChildNodes() {
			if c.Valid() && c.Tag() == "tr" {
				out = append(out, c)
			}
		}
		return out
	}
	if table.Attr("aria-label") != "Customers" || table.Attr("aria-busy") != "false" || len(ths) != 2 ||
		ths[0].Attr("scope") != "col" || ths[0].Attr("aria-sort") != "none" || ths[1].Text() != "ID" ||
		!ths[1].HasClass("sopro-cell--end") || !strings.Contains(ths[1].HTML(), "width: 80px") {
		t.Fatalf("head = %s", table.ChildNodes()[0].HTML())
	}
	if len(trs()) != 2 || trs()[1].ChildNodes()[0].Text() != "Bia" {
		t.Fatalf("body = %s", body.HTML())
	}

	header := first(t, ths[0], "sopro-sort")
	header.Click()
	if sort.Get() != (ui.SortBy{Field: "name"}) || ths[0].Attr("aria-sort") != "ascending" {
		t.Fatalf("sort = %+v", sort.Get())
	}
	header.Click()
	if !sort.Get().Desc || ths[0].Attr("aria-sort") != "descending" {
		t.Fatalf("sort = %+v", sort.Get())
	}
	header.Click()
	if sort.Get().Desc {
		t.Fatal("a third click must go back to ascending")
	}

	// Rows that stay keep their nodes; a changed row is rendered again.
	keep := trs()[1]
	rows.Set([]row{{2, "Bia"}, {1, "Ana Maria"}, {3, "Caio"}})
	if got := trs(); len(got) != 3 || !got[0].Equal(keep) || got[1].ChildNodes()[0].Text() != "Ana Maria" {
		t.Fatalf("after update = %s", body.HTML())
	}

	busy.Set(true)
	rows.Set(nil)
	if table.Attr("aria-busy") != "true" || len(n.ByClass("sopro-empty")) != 0 {
		t.Fatal("the empty state must wait for the load to finish")
	}
	busy.Set(false)
	empty := first(t, n, "sopro-table-empty")
	if empty.Attr("colspan") != "2" || !strings.Contains(empty.Text(), "Nothing here") || len(empty.ByClass("sopro-btn")) != 1 {
		t.Fatalf("empty = %s", empty.HTML())
	}
	rows.Set([]row{{4, "Duda"}})
	if len(n.ByClass("sopro-empty")) != 0 || len(trs()) != 1 {
		t.Fatal("the empty state must go away when rows arrive")
	}
}

func TestPagination(t *testing.T) {
	page := reactive.NewSignal(0)
	pages := reactive.NewSignal(3)
	n := render(t, ui.Pagination(page, pages))
	buttons := n.ByClass("sopro-btn")
	status := first(t, n, "sopro-pagination-status")
	if n.Tag() != "nav" || n.Attr("aria-label") != "Pagination" || buttons[0].Attr("aria-label") != "Previous page" ||
		status.Text() != "Page 1 of 3" || !buttons[0].BoolProp("disabled") || buttons[1].BoolProp("disabled") {
		t.Fatalf("pagination = %s", n.HTML())
	}
	buttons[1].Click()
	buttons[1].Click()
	if page.Get() != 3 || status.Text() != "Page 3 of 3" || !buttons[1].BoolProp("disabled") || buttons[0].BoolProp("disabled") {
		t.Fatalf("at the end: page=%d %q", page.Get(), status.Text())
	}
	buttons[0].Click()
	pages.Set(0) // an empty list still has one page
	page.Set(1)
	if status.Text() != "Page 1 of 1" || !buttons[1].BoolProp("disabled") {
		t.Fatalf("empty list: %q", status.Text())
	}

	n = render(t, ui.Pagination(page, pages).Labels("Paginação", "Anterior", "Próxima", func(p, total int) string { return "p" }))
	if n.Attr("aria-label") != "Paginação" || n.ByClass("sopro-btn")[1].Attr("aria-label") != "Próxima" {
		t.Fatalf("labels = %s", n.HTML())
	}
}

func TestDebounce(t *testing.T) {
	dom.Reset()
	sc := reactive.NewScope()
	src := reactive.NewSignal("a")
	out := ui.Debounce(sc, src, 300)
	changes := 0
	reactive.NewEffect(sc, func() { changes++ }, out)

	src.Set("ab")
	dom.Advance(200)
	src.Set("abc")
	dom.Advance(299)
	if out.Get() != "a" || dom.LiveCallbacks() != 1 {
		t.Fatalf("too early: %q with %d timers", out.Get(), dom.LiveCallbacks())
	}
	dom.Advance(1)
	if out.Get() != "abc" || changes != 2 || dom.LiveCallbacks() != 0 {
		t.Fatalf("after quiet period: %q, %d changes", out.Get(), changes)
	}
	src.Set("abcd")
	sc.Dispose()
	dom.Advance(1000)
	if out.Get() != "abc" || dom.LiveCallbacks() != 0 || src.Observers() != 0 {
		t.Fatal("disposing the scope must cancel the pending update")
	}
}

func TestToaster(t *testing.T) {
	toasts := ui.NewToaster()
	n := render(t, toasts.View())
	toasts.Success("Saved")
	dom.Advance(2000)
	toasts.Error("Failed")
	items := n.ByClass("sopro-toast")
	if len(items) != 2 || items[0].Attr("role") != "status" || items[1].Attr("role") != "alert" ||
		!items[0].HasClass("sopro-toast--success") || items[1].Text() != "Failed" {
		t.Fatalf("toasts = %s", n.HTML())
	}
	dom.Advance(3000) // the first one expires, the second has 2 s left
	if items = n.ByClass("sopro-toast"); len(items) != 1 || items[0].Text() != "Failed" {
		t.Fatalf("after 5 s = %s", n.HTML())
	}
	first(t, items[0], "sopro-btn").Click()
	if len(n.ByClass("sopro-toast")) != 0 {
		t.Fatal("dismiss must remove the toast")
	}

	toasts.Duration = 0
	toasts.Info("Sticky")
	dom.Advance(60000)
	if len(n.ByClass("sopro-toast")) != 1 {
		t.Fatal("a toast without duration must stay")
	}
	toasts.Duration = 100
	toasts.Info("Short")
	toasts.Clear()
	if len(n.ByClass("sopro-toast")) != 0 {
		t.Fatal("Clear must remove everything")
	}
}

func TestConfirmDialog(t *testing.T) {
	open := reactive.NewSignal(false)
	confirmed := 0
	n := render(t, ui.ConfirmDialog(open, "Delete customer?", func() { confirmed++ }, ui.Text("This cannot be undone.")).
		Labels("Delete", "Keep").Danger())
	if n.HasAttr("open") || len(n.ByClass("sopro-btn")) != 0 {
		t.Fatalf("closed dialog = %s", n.HTML())
	}
	open.Set(true)
	buttons := n.ByClass("sopro-btn") // close, cancel, confirm
	if !n.HasAttr("open") || len(buttons) != 3 || buttons[1].Text() != "Keep" || !buttons[1].HasAttr("autofocus") ||
		buttons[2].Text() != "Delete" || !buttons[2].HasClass("sopro-btn--danger") || !strings.Contains(n.Text(), "cannot be undone") {
		t.Fatalf("open dialog = %s", n.HTML())
	}
	buttons[1].Click()
	if open.Get() || confirmed != 0 {
		t.Fatal("cancel must close without confirming")
	}
	open.Set(true)
	n.ByClass("sopro-btn")[2].Click()
	if open.Get() || confirmed != 1 || n.HasAttr("open") {
		t.Fatalf("confirm: open=%v confirmed=%d", open.Get(), confirmed)
	}
}

func TestPageSlots(t *testing.T) {
	for _, c := range []struct {
		current, total int
		want           string
	}{
		{1, 1, "1"},
		{3, 7, "1 2 3 4 5 6 7"},
		{1, 8, "1 2 3 4 5 … 8"},
		{4, 8, "1 2 3 4 5 … 8"},
		{5, 8, "1 … 4 5 6 7 8"},
		{8, 8, "1 … 4 5 6 7 8"},
		{10, 20, "1 … 9 10 11 … 20"},
		{17, 20, "1 … 16 17 18 19 20"},
	} {
		var got []string
		for _, n := range ui.PageSlots(c.current, c.total) {
			if n == 0 {
				got = append(got, "…")
			} else {
				got = append(got, strconv.Itoa(n))
			}
		}
		if s := strings.Join(got, " "); s != c.want {
			t.Errorf("PageSlots(%d, %d) = %s, want %s", c.current, c.total, s, c.want)
		}
	}
}

func TestPaginationWithNumbersEndsSizesAndItems(t *testing.T) {
	page, pages := reactive.NewSignal(1), reactive.NewSignal(6)
	size, count := reactive.NewSignal(15), reactive.NewSignal(77)
	n := render(t, ui.Pager(page, pages).Sizes(size, 15, 30, 60).Items(count, size))
	numbers := func() string {
		var out []string
		for _, b := range n.ByClass("sopro-pagination-page") {
			text := b.Text()
			if b.Attr("aria-current") == "page" {
				text = "[" + text + "]"
			}
			out = append(out, text)
		}
		return strings.Join(out, " ")
	}
	items := func() string { return first(t, n, "sopro-pagination-items").Text() }
	if numbers() != "[1] 2 3 4 5 6" || items() != "1 - 15 of 77 items" {
		t.Fatalf("at the start: %s; %s", numbers(), items())
	}
	if got := first(t, n, "sopro-pagination-page").Attr("aria-label"); got != "Page 1" {
		t.Fatalf("name of a page = %q", got)
	}
	buttons := n.ByClass("sopro-btn")
	if len(buttons) != 4 || buttons[0].Attr("aria-label") != "First page" || buttons[3].Attr("aria-label") != "Last page" {
		t.Fatalf("buttons: %s", n.HTML())
	}
	if !buttons[0].BoolProp("disabled") || buttons[3].BoolProp("disabled") {
		t.Fatal("on the first page, the first is off and the last is on")
	}
	n.ByClass("sopro-pagination-page")[3].Dispatch("click", dom.Event{})
	if page.Get() != 4 || numbers() != "1 2 3 [4] 5 6" || items() != "46 - 60 of 77 items" {
		t.Fatalf("after a number: page %d; %s; %s", page.Get(), numbers(), items())
	}
	n.ByClass("sopro-btn")[3].Dispatch("click", dom.Event{})
	if page.Get() != 6 || items() != "76 - 77 of 77 items" {
		t.Fatalf("the last page: %d; %s", page.Get(), items())
	}
	// Another size starts over.
	choice := first(t, n, "sopro-pagination-size").ChildNodes()[0]
	choice.Dispatch("change", dom.Event{TargetValue: "30"})
	pages.Set(3)
	if size.Get() != 30 || page.Get() != 1 || numbers() != "[1] 2 3" || items() != "1 - 30 of 77 items" {
		t.Fatalf("after a size: size %d, page %d; %s; %s", size.Get(), page.Get(), numbers(), items())
	}
	count.Set(0)
	pages.Set(1)
	if items() != "No items" {
		t.Fatalf("an empty list: %s", items())
	}
	// The sentence is still there for who hears the page.
	if status := first(t, n, "sopro-pagination-status"); !status.HasClass("sopro-sr-only") || status.Text() != "Page 1 of 1" {
		t.Fatalf("status = %s", status.HTML())
	}
}

func TestDataGridFrameHoldsItsBands(t *testing.T) {
	rows := reactive.NewSignalFunc(gridRows(3), nil)
	busy := reactive.NewSignal(false)
	n := render(t, ui.DataGrid(rows, func(r gridRow) int { return r.ID }, gridCols()...).
		Toolbar(ui.Text("tools")).Footer(ui.Text("pages")).Striped().Lines().MaxHeight(ui.Px(300)).Busy(busy))
	kids := n.ChildNodes()
	if !n.HasClass("sopro-datagrid-frame") || len(kids) != 3 ||
		!kids[0].HasClass("sopro-datagrid-bar--top") || !kids[1].HasClass("sopro-datagrid-wrap") || !kids[2].HasClass("sopro-datagrid-bar--bottom") {
		t.Fatalf("frame = %s", n.HTML())
	}
	wrap := kids[1]
	for _, class := range []string{"sopro-datagrid--striped", "sopro-datagrid--lines", "sopro-datagrid--scroll"} {
		if !wrap.HasClass(class) {
			t.Fatalf("no %s: %s", class, strings.SplitN(wrap.HTML(), ">", 2)[0])
		}
	}
	if !strings.Contains(styleOf(wrap), "max-height: 300px") {
		t.Fatalf("style = %s", styleOf(wrap))
	}
	busy.Set(true)
	if !n.HasClass("is-busy") {
		t.Fatal("a busy grid says so on its frame")
	}
	plain := render(t, ui.DataGrid(rows, func(r gridRow) int { return r.ID }, gridCols()...))
	if len(plain.ChildNodes()) != 1 {
		t.Fatalf("a grid without bands has only its table: %s", plain.HTML())
	}
}

func TestEveryReadsAgainUntilTheScopeEnds(t *testing.T) {
	dom.Reset()
	sc := reactive.NewScope()
	calls := 0
	ui.Every(sc, 5000, func() { calls++ })
	dom.Advance(4999)
	if calls != 0 {
		t.Fatalf("called before its time: %d", calls)
	}
	dom.Advance(1)
	dom.Advance(5000)
	if calls != 2 {
		t.Fatalf("calls after two periods = %d", calls)
	}
	dom.Hide = true
	dom.Advance(5000)
	if calls != 2 {
		t.Fatalf("called while the page is out of sight: %d", calls)
	}
	dom.Hide = false
	dom.Advance(5000)
	if calls != 3 {
		t.Fatalf("did not go on when the page came back: %d", calls)
	}
	sc.Dispose()
	dom.Advance(20000)
	if calls != 3 {
		t.Fatalf("called after its scope ended: %d", calls)
	}

	stop := ui.Every(nil, 1000, func() { calls++ })
	dom.Advance(1000)
	stop()
	dom.Advance(5000)
	if calls != 4 {
		t.Fatalf("called after stop: %d", calls)
	}
}
