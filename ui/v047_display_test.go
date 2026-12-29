package ui_test

import (
	"strings"
	"testing"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

func TestCardParts(t *testing.T) {
	n := render(t, ui.Card(ui.Text("body")).Subtitle("Two of them").Title("Shares").Icon(icons.Folder()).
		Actions(ui.Button("Add")).Footer(ui.Text("foot")).Level(2).Flush())
	head := n.ChildNodes()[0]
	if !head.HasClass("sopro-card-head") || len(n.ChildNodes()) != 3 || !n.ChildNodes()[2].HasClass("sopro-card-foot") {
		t.Fatal(n.HTML())
	}
	order := []string{"sopro-card-icon", "sopro-card-lead", "sopro-card-actions"}
	for i, c := range head.ChildNodes() {
		if !c.HasClass(order[i]) {
			t.Fatalf("%d: %s", i, head.HTML())
		}
	}
	lead := first(t, n, "sopro-card-lead")
	if lead.ChildNodes()[0].Tag() != "h2" || lead.Text() != "SharesTwo of them" {
		t.Fatal("the title is a heading, over the subtitle: " + lead.HTML())
	}
	if plain := render(t, ui.Card(ui.Text("body"))); len(plain.ByClass("sopro-card-head")) != 0 {
		t.Fatal(plain.HTML())
	}
}

func TestCardCollapsible(t *testing.T) {
	dom.Reset()
	narrow := ui.MediaBelow(ui.LG)
	n := render(t, ui.Card(ui.Text("body")).Title("Shares").Collapsible(ui.LG))
	toggle := first(t, n, "sopro-card-toggle")
	if n.HasClass("sopro-card--closed") || !toggle.HasAttr("hidden") {
		t.Fatal("wide, it is open and has no button: " + n.HTML())
	}
	dom.SetMedia(narrow, true)
	if !n.HasClass("sopro-card--closed") || toggle.HasAttr("hidden") || toggle.Attr("aria-expanded") != "false" {
		t.Fatal("narrow, it starts closed: " + n.HTML())
	}
	if toggle.Attr("aria-labelledby") != first(t, n, "sopro-card-lead").Attr("id") {
		t.Fatal("the button has the name of the card")
	}
	toggle.Click()
	if n.HasClass("sopro-card--closed") || toggle.Attr("aria-expanded") != "true" {
		t.Fatal(n.HTML())
	}
}

func TestCardPressed(t *testing.T) {
	pressed := 0
	n := render(t, ui.Card(ui.Text("12")).OnClick(func() { pressed++ }))
	n.Click()
	n.Dispatch("keydown", dom.Event{KeyName: "Enter"})
	n.Dispatch("keydown", dom.Event{KeyName: " "})
	n.Dispatch("keydown", dom.Event{KeyName: "a"})
	if pressed != 3 || n.Attr("role") != "button" || n.Attr("tabindex") != "0" {
		t.Fatalf("pressed %d: %s", pressed, n.HTML())
	}

	var went []string
	visit := func(p string) { went = append(went, p) }
	n = render(t, ui.VBox(
		ui.Card(ui.Text("12")).Href("/orders", visit),
		ui.List(ui.ListItem("Ana").Href("/ana", visit), ui.ListItem("Out").Href("/out", nil)),
	))
	for _, a := range append(n.ByClass("sopro-card"), n.ByClass("sopro-list-face")...) {
		if a.Tag() != "a" || !strings.HasPrefix(a.Attr("href"), "/") {
			t.Fatal(a.HTML())
		}
		a.Click()
	}
	if strings.Join(went, ",") != "/orders,/ana" {
		t.Fatal(went)
	}
}

func TestList(t *testing.T) {
	picked, trailing := 0, 0
	on, off, text := reactive.NewSignal(false), reactive.NewSignal(false), reactive.NewSignal("one")
	n := render(t, ui.List(
		ui.ListItem("Ana").TextOf(text).Leading(ui.Avatar("Ana")).Selected(on).Disabled(off).
			OnClick(func() { picked++ }).Trailing(ui.Button("Remove").OnClick(func() { trailing++ })),
		ui.ListItem("Bia").Text("two"),
	).Label("People"))
	face := n.ByClass("sopro-list-face")
	if face[0].Tag() != "button" || face[1].Tag() != "div" || n.Attr("aria-label") != "People" {
		t.Fatal(n.HTML())
	}
	if len(face[0].ByClass("sopro-btn")) != 0 {
		t.Fatal("a button inside a button: " + face[0].HTML())
	}
	face[0].Click()
	first(t, n, "sopro-btn").Click()
	if picked != 1 || trailing != 1 {
		t.Fatal(picked, trailing)
	}
	on.Set(true)
	off.Set(true)
	text.Set("1")
	if face[0].Attr("aria-current") != "true" || !face[0].BoolProp("disabled") || first(t, n, "sopro-list-text").Text() != "1" {
		t.Fatal(face[0].HTML())
	}
}

func TestKeyValues(t *testing.T) {
	n := render(t, ui.KeyValues(ui.KV("Limit", ui.Text("$450.00")), ui.KV("Status", ui.Badge("Active"))).Columns(2))
	if n.Tag() != "dl" || len(n.ChildNodes()) != 2 || n.ChildNodes()[0].HTML() !=
		`<div class="sopro-kv-pair"><dt>Limit</dt><dd><span>$450.00</span></dd></div>` {
		t.Fatal(n.HTML())
	}
}

func TestSegmented(t *testing.T) {
	period, off := reactive.NewSignal("month"), reactive.NewSignal(false)
	var changes []string
	n := render(t, ui.Segmented(period, ui.Option{Value: "month", Label: "Month"}, ui.Option{Value: "week", Label: "Week"}).
		Label("Period").Icon("week", icons.Calendar()).Disabled(off).OnChange(func(v string) { changes = append(changes, v+"="+period.Get()) }))
	radios := n.ByClass("sopro-segmented-input")
	if !radios[0].BoolProp("checked") || radios[1].BoolProp("checked") || radios[0].Attr("name") != radios[1].Attr("name") {
		t.Fatal(n.HTML())
	}
	radios[1].Dispatch("change", dom.Event{})
	radios[1].Dispatch("change", dom.Event{})
	if period.Get() != "week" || strings.Join(changes, ",") != "week=week" {
		t.Fatal(period.Get(), changes)
	}
	period.Set("month")
	off.Set(true)
	if !radios[0].BoolProp("checked") || !radios[1].BoolProp("disabled") || len(changes) != 1 {
		t.Fatal(n.HTML())
	}
}

func TestProgressStates(t *testing.T) {
	used, unknown := reactive.NewSignal(10), reactive.NewSignal(true)
	n := render(t, ui.ProgressBar(used).Label("Disk").Thresholds(70, 90).Indeterminate(unknown))
	if !n.HasClass("sopro-progress--indeterminate") || n.HasAttr("aria-valuenow") {
		t.Fatal(n.HTML())
	}
	unknown.Set(false)
	for value, tone := range map[int]string{10: "", 70: "warning", 95: "danger"} {
		used.Set(value)
		for _, v := range []string{"warning", "danger"} {
			if n.HasClass("sopro-progress--"+v) != (v == tone) {
				t.Fatalf("%d: %s", value, n.HTML())
			}
		}
	}
	if n.Attr("aria-valuenow") == "" || n.HasClass("sopro-progress--indeterminate") {
		t.Fatal(n.HTML())
	}
}

func TestFilterText(t *testing.T) {
	find := reactive.NewSignal("ana")
	if n := render(t, ui.FilterText(find, "Search")); n.Tag() != "input" {
		t.Fatal("alone it is the input: " + n.HTML())
	}
	n := render(t, ui.FilterText(find, "Search").Icon(icons.Search()).Clearable().MaxWidth(ui.Px(300)).Grow(1))
	input, clear := first(t, n, "sopro-filter"), first(t, n, "sopro-input-clear")
	clear.Click()
	if a, _ := dom.ActiveElement(); find.Get() != "" || !clear.HasAttr("hidden") || !a.Equal(input) {
		t.Fatal(n.HTML())
	}
	find.Set("bia")
	input.Dispatch("keydown", dom.Event{KeyName: "Escape"})
	if find.Get() != "" {
		t.Fatal("Escape empties it")
	}
}

func TestDisplayDetails(t *testing.T) {
	n := render(t, ui.VBox(
		ui.Alert(ui.Warning, ui.Text("In 12 days")).Title("The certificate expires").Icon(icons.Warning()),
		ui.Heading("Small").Size(4),
		ui.Text("Not a heading").Size(4),
		ui.Avatar("Finance").Icon(icons.Users()).Square().Variant(ui.Info),
		ui.Button("Remove").Variant(ui.Ghost).Tone(ui.Danger).Block().AlignStart(),
		ui.Accordion(ui.AccordionItem{Title: "Taxes", Subtitle: "Two rates", Leading: icons.File(), Trailing: ui.Badge("Set")}),
		ui.MenuLabel("Domain administrator"),
	))
	alert := first(t, n, "sopro-alert")
	if alert.ChildNodes()[0].Text() != "The certificate expires" || alert.Attr("role") != "alert" {
		t.Fatal(alert.HTML())
	}
	if len(n.ByClass("sopro-heading--4")) != 1 || first(t, n, "sopro-avatar").Attr("aria-label") != "Finance" {
		t.Fatal(n.HTML())
	}
	if first(t, n, "sopro-accordion-trigger").Text() != "TaxesTwo ratesSet" {
		t.Fatal(first(t, n, "sopro-accordion-trigger").HTML())
	}
	if first(t, n, "sopro-menu-title").Attr("role") == "menuitem" {
		t.Fatal("it is not an item")
	}
}
