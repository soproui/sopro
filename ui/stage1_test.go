package ui_test

import (
	"testing"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func TestAccordion(t *testing.T) {
	builds := 0
	item := func(title string, open bool) ui.AccordionItem {
		return ui.AccordionItem{Title: title, Open: open, Content: func() core.Component {
			builds++
			return ui.Text("body of " + title)
		}}
	}
	n := render(t, ui.Accordion(item("One", true), item("Two", true), item("Three", false)).Single().Level(2))
	triggers := n.ByClass("sopro-accordion-trigger")
	panels := n.ByClass("sopro-accordion-panel")
	state := func() string {
		s := ""
		for _, tr := range triggers {
			s += tr.Attr("aria-expanded")[:1]
		}
		return s
	}
	if len(triggers) != 3 || state() != "tff" || builds != 1 {
		t.Fatalf("Single starts with only the first open item: state = %s, builds = %d", state(), builds)
	}
	heading, _ := triggers[0].Parent()
	if heading.Tag() != "h2" || triggers[0].Attr("aria-controls") != panels[0].Attr("id") ||
		panels[0].Attr("aria-labelledby") != triggers[0].Attr("id") || panels[0].Attr("role") != "region" {
		t.Fatalf("heading and panel wiring: %s", n.HTML())
	}
	if panels[0].HasAttr("hidden") || !panels[1].HasAttr("hidden") || panels[0].Text() != "body of One" {
		t.Fatalf("panels: %s", n.HTML())
	}
	triggers[2].Click()
	if state() != "fft" || panels[0].Text() != "" || panels[2].Text() != "body of Three" {
		t.Fatalf("opening another closes the first: state = %s, %s", state(), n.HTML())
	}
	triggers[2].Click()
	if state() != "fff" {
		t.Fatalf("an open section can be closed: %s", state())
	}

	many := render(t, ui.Accordion(item("A", false), item("B", false)))
	tr := many.ByClass("sopro-accordion-trigger")
	tr[0].Click()
	tr[1].Click()
	if tr[0].Attr("aria-expanded") != "true" || tr[1].Attr("aria-expanded") != "true" {
		t.Fatal("without Single several sections stay open")
	}
}

func TestProgressBarAndSkeleton(t *testing.T) {
	value := reactive.NewSignal(30)
	n := render(t, ui.Box(
		ui.ProgressBar(value).Max(60).Label("Uploading"),
		ui.ProgressBar(nil).Label("Working"),
		ui.Skeleton().Width(ui.Px(40)).Height(ui.Px(40)).Circle(),
		ui.SkeletonText(3),
	))
	bars := n.ByClass("sopro-progress")
	fill := first(t, bars[0], "sopro-progress-bar")
	if bars[0].Attr("role") != "progressbar" || bars[0].Attr("aria-label") != "Uploading" ||
		bars[0].Attr("aria-valuenow") != "30" || bars[0].Attr("aria-valuemax") != "60" {
		t.Fatalf("determinate bar: %s", bars[0].HTML())
	}
	value.Set(600)
	if bars[0].Attr("aria-valuenow") != "60" {
		t.Fatalf("the value is clamped: %s", bars[0].HTML())
	}
	_ = fill
	if !bars[1].HasClass("sopro-progress--indeterminate") || bars[1].HasAttr("aria-valuenow") {
		t.Fatalf("indeterminate bar: %s", bars[1].HTML())
	}
	sk := n.ByClass("sopro-skeleton")
	if len(sk) != 4 || sk[0].Attr("aria-hidden") != "true" || !sk[0].HasClass("sopro-skeleton--circle") ||
		first(t, n, "sopro-skeleton-text").Attr("aria-hidden") != "true" {
		t.Fatalf("skeletons: %s", n.HTML())
	}
}

func TestPopover(t *testing.T) {
	open := reactive.NewSignal(false)
	n := render(t, ui.Box(
		ui.Popover(ui.Text("Filters"), ui.Button("Apply"), ui.Button("Clear")).Open(open).Placement(ui.PlaceEnd),
		ui.Button("Elsewhere"),
	))
	host := n.ChildNodes()[0]
	trigger := host.ChildNodes()[0]
	focused := func() string {
		a, _ := dom.ActiveElement()
		return a.Text()
	}
	if trigger.Attr("aria-haspopup") != "dialog" || trigger.Attr("aria-expanded") != "false" || len(n.ByClass("sopro-popover")) != 0 {
		t.Fatalf("closed popover: %s", n.HTML())
	}
	trigger.Click()
	panel := first(t, n, "sopro-popover")
	if !open.Get() || panel.Attr("role") != "dialog" || panel.Attr("aria-labelledby") != trigger.Attr("id") ||
		panel.Attr("data-side") != "end" || focused() != "Apply" {
		t.Fatalf("open popover: focus = %q, %s", focused(), n.HTML())
	}
	// Tab wraps inside the panel.
	clear := panel.ChildNodes()[1]
	clear.Focus()
	clear.Dispatch("keydown", dom.Event{KeyName: "Tab"})
	if focused() != "Apply" {
		t.Fatalf("Tab from the last element: focus = %q", focused())
	}
	clear.Key("Escape")
	if open.Get() || focused() != "Filters" || len(n.ByClass("sopro-popover")) != 0 {
		t.Fatalf("Escape: open = %v, focus = %q", open.Get(), focused())
	}
	open.Set(true) // the application opens it
	n.ChildNodes()[1].Click()
	if open.Get() {
		t.Fatal("a click outside closes the popover")
	}
}

func TestTooltip(t *testing.T) {
	n := render(t, ui.Tooltip("Remove the filter", ui.Button("Clear")).Placement(ui.PlaceBottom))
	host := n
	tip := first(t, n, "sopro-tooltip")
	button := first(t, n, "sopro-btn")
	if tip.Attr("role") != "tooltip" || button.Attr("aria-describedby") != tip.Attr("id") || tip.HasClass("is-open") {
		t.Fatalf("tooltip at rest: %s", n.HTML())
	}
	host.Dispatch("focusin", dom.Event{})
	host.Dispatch("mouseenter", dom.Event{})
	if !tip.HasClass("is-open") || tip.Attr("data-side") != "bottom" {
		t.Fatalf("shown tooltip: %s", n.HTML())
	}
	host.Key("Escape")
	if tip.HasClass("is-open") || tip.HasAttr("data-side") {
		t.Fatal("Escape hides the tooltip")
	}
	host.Dispatch("mouseenter", dom.Event{})
	host.Dispatch("mouseleave", dom.Event{})
	if tip.HasClass("is-open") {
		t.Fatal("leaving hides the tooltip")
	}
}

func TestDrawer(t *testing.T) {
	open := reactive.NewSignal(false)
	n := render(t, ui.Box(
		ui.Button("Edit").OnClick(func() { open.Set(true) }),
		ui.Drawer(open, "Edit customer", ui.Button("Field")).Start().Width(ui.Px(520)).
			Footer(ui.Button("Save")).CloseLabel("Close panel"),
	))
	dialog := first(t, n, "sopro-drawer")
	if dialog.Tag() != "dialog" || !dialog.HasClass("sopro-dialog") || !dialog.HasClass("sopro-drawer--start") ||
		dialog.HasAttr("open") || dialog.Text() != "" {
		t.Fatalf("closed drawer: %s", n.HTML())
	}
	open.Set(true)
	if !dialog.HasAttr("open") || len(dialog.ByClass("sopro-dialog-body")) != 1 ||
		first(t, dialog, "sopro-dialog-title").Text() != "Edit customer" {
		t.Fatalf("open drawer: %s", n.HTML())
	}
	dialog.Dispatch("close", dom.Event{}) // Escape
	if open.Get() {
		t.Fatal("closing the dialog must reset open")
	}
}
