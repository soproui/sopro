package ui_test

import (
	"strings"
	"testing"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func TestMatchText(t *testing.T) {
	for _, c := range []struct {
		text, query string
		want        bool
	}{
		{"São Paulo", "sao", true},
		{"São Paulo", "^sao", true},
		{"São Paulo", "^paulo", false},
		{"São Paulo", "$PAULO", true},
		{"São Paulo", "=sao paulo", true},
		{"São Paulo", "=sao", false},
		{"São Paulo", "!rio", true},
		{"São Paulo", "!paulo", false},
		{"a^b", "^", true}, // a lone sign is text
		{"2 = 2", "=", true},
	} {
		if got := ui.MatchText(c.text, c.query); got != c.want {
			t.Errorf("MatchText(%q, %q) = %v", c.text, c.query, got)
		}
	}
}

func TestHeaderFilters(t *testing.T) {
	rows := reactive.NewSignalFunc(gridRows(1, 2), nil)
	name, city := reactive.NewSignal(""), reactive.NewSignal("")
	g := ui.DataGrid(rows, func(r gridRow) int { return r.ID }, gridCols()...)
	n := render(t, ui.HeaderFilters(g, map[string]ui.HeaderFilter{
		"name": ui.FilterByText(name),
		"city": ui.FilterByNumber(city),
	}))
	tools := n.ByClass("sopro-head-tool--filter")
	if len(tools) != 2 {
		t.Fatalf("filters in the titles: %d, want 2", len(tools))
	}
	// The pinned column of names comes first.
	trigger := first(t, tools[0], "sopro-popover-trigger")
	if got := trigger.Attr("aria-label"); got != "Filter Name" {
		t.Fatalf("name of the button = %q", got)
	}
	mark := func(i int) dom.Node { return first(t, n.ByClass("sopro-head-tool--filter")[i], "sopro-head-mark") }
	if mark(0).HasClass("is-active") {
		t.Fatal("marked before any filter")
	}
	trigger.Click()
	form := first(t, n, "sopro-head-filter")
	fields := form.ByClass("sopro-filter")
	if len(fields) != 2 {
		t.Fatalf("a condition and a value: %s", form.HTML())
	}
	fields[0].Dispatch("change", dom.Event{TargetValue: "^"})
	fields[1].Dispatch("input", dom.Event{TargetValue: " na "})
	form.Dispatch("submit", dom.Event{})
	if name.Get() != "^na" || !mark(0).HasClass("is-active") || len(n.ByClass("sopro-head-filter")) != 0 {
		t.Fatalf("after Filter: value %q, marked %v, open %d", name.Get(), mark(0).HasClass("is-active"), len(n.ByClass("sopro-head-filter")))
	}
	// Opened again, it shows what is in use, and Clear ends it.
	trigger.Click()
	form = first(t, n, "sopro-head-filter")
	if got := form.ByClass("sopro-filter")[1].Prop("value"); got != "na" {
		t.Fatalf("the value in use = %q", got)
	}
	buttons := form.ByClass("sopro-btn")
	buttons[len(buttons)-1].Click()
	if name.Get() != "" || mark(0).HasClass("is-active") {
		t.Fatalf("after Clear: %q", name.Get())
	}

	// A number between two.
	first(t, n.ByClass("sopro-head-tool--filter")[1], "sopro-popover-trigger").Click()
	form = first(t, n, "sopro-head-filter")
	form.ByClass("sopro-filter")[0].Dispatch("change", dom.Event{TargetValue: ".."})
	fields = form.ByClass("sopro-filter")
	if len(fields) != 3 {
		t.Fatalf("between asks for two values: %s", form.HTML())
	}
	fields[1].Dispatch("input", dom.Event{TargetValue: "100"})
	fields[2].Dispatch("input", dom.Event{TargetValue: "200"})
	form.Dispatch("submit", dom.Event{})
	if city.Get() != "100..200" {
		t.Fatalf("between = %q", city.Get())
	}
}

func TestColumnMenu(t *testing.T) {
	rows := reactive.NewSignalFunc(gridRows(1, 2), nil)
	sort := reactive.NewSignal(ui.SortBy{})
	g := ui.DataGrid(rows, func(r gridRow) int { return r.ID }, gridCols()...).Sort(sort)
	n := render(t, ui.ColumnMenu(g))
	menu := func(title string) []dom.Node {
		t.Helper()
		for _, b := range n.ByClass("sopro-dropdown-trigger") {
			if b.Attr("aria-label") == "Options of "+title {
				b.Click()
				return n.ByRole("menuitem")
			}
		}
		t.Fatalf("no menu for %s", title)
		return nil
	}
	labels := func(items []dom.Node) string {
		var out []string
		for _, it := range items {
			out = append(out, it.Text())
		}
		return strings.Join(out, " | ")
	}
	choose := func(title, label string) {
		t.Helper()
		for _, it := range menu(title) {
			if it.Text() == label {
				it.Click()
				return
			}
		}
		t.Fatalf("no %q in the menu of %s", label, title)
	}
	// Name is pinned at the start, locked and sorts; City is free.
	if got := labels(menu("Name")); got != "Sort ascending | Sort descending | Pin to the end | Unpin" {
		t.Fatalf("menu of Name = %s", got)
	}
	n.ByRole("menuitem")[1].Click()
	if sort.Get() != (ui.SortBy{Field: "name", Desc: true}) {
		t.Fatalf("sort = %+v", sort.Get())
	}
	if got := labels(menu("City")); got != "Pin to the start | Pin to the end | Hide the column" {
		t.Fatalf("menu of City = %s", got)
	}
	n.ByRole("menuitem")[0].Click()
	pinned := func(title string) string {
		for _, chunk := range strings.Split(n.HTML(), "<th")[1:] {
			head, _, _ := strings.Cut(chunk, "</th>")
			attrs, body, _ := strings.Cut(head, ">")
			if !strings.Contains(">"+body, ">"+title) {
				continue
			}
			if _, pin, ok := strings.Cut(attrs, `data-pin="`); ok {
				return pin[:strings.Index(pin, `"`)]
			}
			return ""
		}
		return "absent"
	}
	if pinned("City") != "start" {
		t.Fatalf("City after pinning: %q", pinned("City"))
	}
	choose("City", "Unpin")
	if pinned("City") != "" {
		t.Fatalf("City after letting go: %q", pinned("City"))
	}
	choose("City", "Hide the column")
	if pinned("City") != "absent" {
		t.Fatal("City is still there after hiding it")
	}
}
