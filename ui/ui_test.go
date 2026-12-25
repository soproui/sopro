package ui_test

import (
	"strconv"
	"testing"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func render(t *testing.T, c ui.Component) dom.Node {
	t.Helper()
	dom.Reset()
	h := core.Mount(dom.Body(), c)
	t.Cleanup(h.Unmount)
	return dom.Body().ChildNodes()[0]
}

func wantHTML(t *testing.T, n dom.Node, want string) {
	t.Helper()
	if got := n.HTML(); got != want {
		t.Fatalf("HTML mismatch\n got: %s\nwant: %s", got, want)
	}
}

// MetricCard is an application-defined component built only from the public
// API, as in the specification's example.
func MetricCard(label, value string) ui.Component {
	return ui.VBox(
		ui.Text(label).Muted(),
		ui.Heading(value).Level(3),
	).Gap(8).Padding(16)
}

func TestNestedResponsiveLayout(t *testing.T) {
	n := render(t, ui.VBox(
		ui.Heading("Dashboard"),
		ui.Grid(
			MetricCard("Customers", "248"),
			ui.Box(ui.Text("wide")).Span(1).LG(ui.Span(2)),
		).Columns(1).SM(ui.Columns(2)).LG(ui.Columns(3), ui.Gap(24)).Gap(16),
	).Gap(24))
	wantHTML(t, n, `<div class="sopro-box sopro-v" style="--_gap: 24px">`+
		`<h2 class="sopro-heading">Dashboard</h2>`+
		`<div class="sopro-box sopro-grid" style="--_cols: 1; --_cols-sm: 2; --_cols-lg: 3; --_gap-lg: 24px; --_gap: 16px">`+
		`<div class="sopro-box sopro-v" style="--_gap: 8px; --_pad: 16px">`+
		`<span class="sopro-muted">Customers</span><h3 class="sopro-heading">248</h3></div>`+
		`<div class="sopro-box" style="--_span: 1; --_span-lg: 2"><span>wide</span></div>`+
		`</div></div>`)
}

func TestLayoutProperties(t *testing.T) {
	n := render(t, ui.HBox(ui.Spacer()).
		Width(ui.Pct(100)).MinHeight(ui.VH(100)).MaxWidth(ui.Px(960)).Height(ui.Auto).
		Grow(1).Shrink(0).Align(ui.AlignCenter).Justify(ui.JustifyBetween).
		Wrap().Overflow(ui.OverflowAuto).Margin(4).
		Class("shell").ID("root").Attr("role", "group").Style("outline", "none"))
	wantHTML(t, n, `<div class="sopro-box sopro-h shell" id="root" role="group" style="`+
		`width: 100%; min-height: 100vh; max-width: 960px; height: auto; `+
		`flex-grow: 1; flex-shrink: 0; align-items: center; justify-content: space-between; `+
		`flex-wrap: wrap; overflow: auto; margin: 4px; outline: none">`+
		`<div class="sopro-box sopro-spacer"></div></div>`)
}

func TestCounterFromTheSpecification(t *testing.T) {
	count := reactive.NewSignal(0)
	n := render(t, ui.HBox(
		ui.TextValue(count),
		ui.Button("Increment").OnClick(func() { count.Set(count.Get() + 1) }),
	))
	value, button := n.ChildNodes()[0], n.ChildNodes()[1]
	button.Click()
	button.Click()
	wantHTML(t, n, `<div class="sopro-box sopro-h"><span>2</span><button class="sopro-btn" type="button">Increment</button></div>`)
	if !n.ChildNodes()[0].Equal(value) {
		t.Fatal("the value element was replaced instead of patched")
	}
}

func TestTextValueTypesAndDisabledButton(t *testing.T) {
	name := reactive.NewSignal("ana")
	ok := reactive.NewSignal(true)
	big := reactive.NewSignal(uint64(18446744073709551615))
	price := reactive.NewSignal(1250)
	n := render(t, ui.Box(
		ui.TextValue(name), ui.TextValue(ok), ui.TextValue(big),
		ui.TextFunc(price, func(cents int) string {
			return "$" + strconv.Itoa(cents/100) + "." + strconv.Itoa(cents%100)
		}),
		ui.Button("Save").Disabled(ok).Class("primary").Attr("data-testid", "save"),
	))
	wantHTML(t, n, `<div class="sopro-box"><span>ana</span><span>true</span><span>18446744073709551615</span>`+
		`<span>$12.50</span><button class="sopro-btn primary" type="button" data-testid="save">Save</button></div>`)
	save, _ := n.Find("save")
	if !save.BoolProp("disabled") {
		t.Fatal("button should start disabled")
	}
	ok.Set(false)
	if save.BoolProp("disabled") {
		t.Fatal("button should follow the signal")
	}
}
