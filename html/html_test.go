package html

import (
	"strconv"
	"testing"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
)

func mount(t *testing.T, c core.Component) dom.Node {
	t.Helper()
	dom.Reset()
	before := dom.LiveCallbacks()
	h := core.Mount(dom.Body(), c)
	t.Cleanup(func() {
		h.Unmount()
		if got := dom.LiveCallbacks(); got != before {
			t.Errorf("after Unmount, LiveCallbacks = %d, want %d", got, before)
		}
	})
	return dom.Body().ChildNodes()[0]
}

func TestStaticElement(t *testing.T) {
	n := mount(t, Div(
		H1(Text("Title <b>")),
		nil,
		A(Text("home")).Attr("href", "/").Class("link", "", "active").Class("big"),
		Button(Text("ok")).ID("ok").Style("--gap", "4px").Style("color", "red"),
	).Class("page"))
	want := `<div class="page"><h1>Title &lt;b&gt;</h1>` +
		`<a class="link active big" href="/">home</a>` +
		`<button type="button" id="ok" style="--gap: 4px; color: red">ok</button></div>`
	if got := n.HTML(); got != want {
		t.Fatalf("HTML mismatch\n got: %s\nwant: %s", got, want)
	}
}

func TestBindings(t *testing.T) {
	title := reactive.NewSignal("a")
	active := reactive.NewSignal(false)
	width := reactive.NewSignal("10px")
	value := reactive.NewSignal("x")
	disabled := reactive.NewSignal(true)
	count := reactive.NewSignal(1)

	n := mount(t, Div(
		TextOf(title),
		TextFunc(count, strconv.Itoa),
		Input("text").BindProp("value", value).BindBoolProp("disabled", disabled),
	).Class("box").BindAttr("title", title).BindClass("active", active).BindStyle("width", width))
	input := n.ChildNodes()[2]

	if got, want := n.HTML(), `<div class="box" title="a" style="width: 10px">a1<input type="text"></input></div>`; got != want {
		t.Fatalf("initial\n got: %s\nwant: %s", got, want)
	}
	if input.Prop("value") != "x" || !input.BoolProp("disabled") {
		t.Fatal("initial properties not applied")
	}

	reactive.Batch(func() {
		title.Set("b")
		active.Set(true)
		width.Set("")
		value.Set("y")
		disabled.Set(false)
		count.Set(2)
	})
	if got, want := n.HTML(), `<div class="box active" title="b">b2<input type="text"></input></div>`; got != want {
		t.Fatalf("updated\n got: %s\nwant: %s", got, want)
	}
	if input.Prop("value") != "y" || input.BoolProp("disabled") {
		t.Fatal("updated properties not applied")
	}
}

func TestEventsAndRef(t *testing.T) {
	var ref Ref
	var keys []string
	clicks := 0
	prevented := false
	n := mount(t, Div(
		Button().OnClick(func() { clicks++ }),
		Input("text").Ref(&ref).On("keydown", func(e dom.Event) {
			keys = append(keys, e.Key()+"="+e.Value())
			e.PreventDefault()
		}),
	))
	n.ChildNodes()[0].Click()
	input, ok := ref.Node()
	if !ok || !input.Equal(n.ChildNodes()[1]) {
		t.Fatal("Ref does not point at the mounted input")
	}
	input.Dispatch("keydown", dom.Event{KeyName: "Enter", TargetValue: "hi", DefaultPrevented: &prevented})
	if clicks != 1 || len(keys) != 1 || keys[0] != "Enter=hi" || !prevented {
		t.Fatalf("clicks = %d, keys = %v, prevented = %v", clicks, keys, prevented)
	}
}

func TestRefIsClearedOnUnmount(t *testing.T) {
	var ref Ref
	dom.Reset()
	h := core.Mount(dom.Body(), Div().Ref(&ref))
	h.Unmount()
	if _, ok := ref.Node(); ok {
		t.Fatal("Ref still valid after unmount")
	}
}

func TestSameDescriptionMountedTwice(t *testing.T) {
	clicks := 0
	btn := Button(Text("x")).OnClick(func() { clicks++ })
	n := mount(t, Div(btn, btn))
	n.ChildNodes()[0].Click()
	n.ChildNodes()[1].Click()
	if clicks != 2 || n.ChildNodes()[0].Equal(n.ChildNodes()[1]) {
		t.Fatalf("clicks = %d; the two mounts must be distinct nodes", clicks)
	}
}
