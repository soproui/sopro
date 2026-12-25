package ui_test

import (
	"strings"
	"testing"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

// styleOf returns the inline style of the element as it is serialized.
func styleOf(n dom.Node) string {
	tag, _, _ := strings.Cut(n.HTML(), ">")
	_, style, ok := strings.Cut(tag, ` style="`)
	if !ok {
		return ""
	}
	style, _, _ = strings.Cut(style, `"`)
	return style
}

func TestSpacingScale(t *testing.T) {
	n := render(t, ui.VBox().GapOf(ui.SpaceSM).PaddingOf(ui.SpaceLG).MD(ui.GapOf(ui.SpaceXL), ui.PaddingOf(ui.SpaceNone)))
	style := styleOf(n)
	for _, want := range []string{
		"--_gap: calc(var(--sopro-space, 4px) * 2 * var(--sopro-density))",
		"--_pad: calc(var(--sopro-space, 4px) * 4 * var(--sopro-density))",
		"--_gap-md: calc(var(--sopro-space, 4px) * 6 * var(--sopro-density))",
		"--_pad-md: 0",
	} {
		if !strings.Contains(style, want) {
			t.Errorf("style %q has no %q", style, want)
		}
	}
	if v, ok := ui.NewTheme().Space(5).Get("space"); !ok || v != "5px" {
		t.Errorf("the unit of the theme = %q", v)
	}
}

func TestStackCenterRatioAndScroll(t *testing.T) {
	n := render(t, ui.Stack(ui.Text("a"), ui.Text("b")).HorizontalFrom(ui.LG).Dividers().GapOf(ui.SpaceSM))
	for _, class := range []string{"sopro-box", "sopro-stack", "sopro-stack--h-lg", "sopro-stack--divided"} {
		if !n.HasClass(class) {
			t.Errorf("stack has no class %s: %s", class, n.HTML())
		}
	}
	if n = render(t, ui.Stack().Horizontal()); !n.HasClass("sopro-stack--h") {
		t.Errorf("horizontal stack = %s", n.HTML())
	}
	if n = render(t, ui.Center(ui.Text("x")).Height(ui.Px(200))); !n.HasClass("sopro-center") || n.Text() != "x" {
		t.Errorf("center = %s", n.HTML())
	}
	n = render(t, ui.AspectRatio(16, 9, ui.Text("video")))
	if !n.HasClass("sopro-ratio") || !strings.Contains(styleOf(n), "aspect-ratio: 16 / 9") {
		t.Errorf("ratio = %s", n.HTML())
	}

	n = render(t, ui.ScrollArea(ui.Text("long")).Label("Log").MaxHeight(ui.Px(120)))
	if !n.HasClass("sopro-scroll") || n.Attr("tabindex") != "0" || n.Attr("role") != "region" || n.Attr("aria-label") != "Log" {
		t.Errorf("scroll area = %s", n.HTML())
	}
	if n = render(t, ui.ScrollArea().Both()); !n.HasClass("sopro-scroll--both") || n.HasAttr("role") {
		t.Errorf("scroll area in both directions = %s", n.HTML())
	}
	if n = render(t, ui.ScrollArea().Horizontal()); !n.HasClass("sopro-scroll--x") {
		t.Errorf("horizontal scroll area = %s", n.HTML())
	}
}

func TestSplitPane(t *testing.T) {
	size := reactive.NewSignal(0)
	base := dom.LiveCallbacks()
	n := render(t, ui.SplitPane(ui.Text("list"), ui.Text("detail")).Initial(300).Min(100).Max(600).Bind(size).Label("Resize the list"))
	n.SetExtent(1009, 400) // 1000 for the panes and 9 for the bar
	kids := n.ChildNodes()
	first, bar, second := kids[0], kids[1], kids[2]
	if !first.HasClass("sopro-split-pane--sized") || second.HasClass("sopro-split-pane--sized") || first.Text() != "list" {
		t.Fatalf("panes = %s", n.HTML())
	}
	if bar.Attr("role") != "separator" || bar.Attr("tabindex") != "0" || bar.Attr("aria-orientation") != "vertical" ||
		bar.Attr("aria-label") != "Resize the list" || bar.Attr("aria-controls") != first.Attr("id") {
		t.Fatalf("bar = %s", bar.HTML())
	}
	width := func() string {
		for _, part := range strings.Split(styleOf(n), ";") {
			if name, value, ok := strings.Cut(strings.TrimSpace(part), ": "); ok && name == "--split" {
				return value
			}
		}
		return ""
	}
	if size.Get() != 300 || width() != "300px" {
		t.Fatalf("at first: size %d, width %q", size.Get(), width())
	}

	// Dragging: the pane follows the pointer, within its limits.
	bar.Dispatch("pointermove", dom.Event{X: 900})
	if size.Get() != 300 {
		t.Fatal("the pointer moved the bar without pressing it")
	}
	prevented := false
	bar.Dispatch("pointerdown", dom.Event{X: 304, DefaultPrevented: &prevented})
	if !prevented || !n.HasClass("is-dragging") {
		t.Fatal("pressing the bar does not start a drag")
	}
	bar.Dispatch("pointermove", dom.Event{X: 404})
	if size.Get() != 400 || width() != "400px" || bar.Attr("aria-valuenow") != "400" ||
		bar.Attr("aria-valuemin") != "100" || bar.Attr("aria-valuemax") != "600" {
		t.Fatalf("after dragging 100 px: size %d, bar %s", size.Get(), bar.HTML())
	}
	bar.Dispatch("pointermove", dom.Event{X: 2000})
	if size.Get() != 600 {
		t.Fatalf("past the largest size: %d", size.Get())
	}
	bar.Dispatch("pointermove", dom.Event{X: -50})
	if size.Get() != 100 {
		t.Fatalf("under the least size: %d", size.Get())
	}
	bar.Dispatch("pointerup", dom.Event{})
	bar.Dispatch("pointermove", dom.Event{X: 500})
	if size.Get() != 100 || n.HasClass("is-dragging") {
		t.Fatal("the drag did not end when the pointer was released")
	}

	// Keyboard.
	for _, step := range []struct {
		key  string
		want int
	}{{"ArrowRight", 116}, {"ArrowDown", 132}, {"ArrowLeft", 116}, {"End", 600}, {"Home", 100}} {
		bar.Dispatch("keydown", dom.Event{KeyName: step.key})
		if size.Get() != step.want {
			t.Errorf("%s: size %d, want %d", step.key, size.Get(), step.want)
		}
	}
	bar.Dispatch("dblclick", dom.Event{})
	if size.Get() != 300 {
		t.Errorf("a double click goes back to the first size, got %d", size.Get())
	}

	// A narrow container leaves room for the other pane.
	n.SetExtent(409, 400)
	bar.Dispatch("keydown", dom.Event{KeyName: "End"})
	if size.Get() != 300 || bar.Attr("aria-valuemax") != "300" {
		t.Errorf("in 400 px the pane can have 300: size %d, max %s", size.Get(), bar.Attr("aria-valuemax"))
	}
	if dom.LiveCallbacks() <= base {
		t.Fatal("the split registered no listeners")
	}

	// The second pane sized, one above the other, and right to left.
	n = render(t, ui.SplitPane(ui.Text("page"), ui.Text("inspector")).End().Vertical().Initial(200))
	n.SetExtent(600, 809)
	kids = n.ChildNodes()
	bar = kids[1]
	if !n.HasClass("sopro-split--v") || !kids[2].HasClass("sopro-split-pane--sized") || bar.Attr("aria-orientation") != "horizontal" ||
		bar.Attr("aria-label") != "Resize" || bar.Attr("aria-controls") != kids[2].Attr("id") {
		t.Fatalf("vertical split with the end sized = %s", n.HTML())
	}
	bar.Dispatch("pointerdown", dom.Event{Y: 600})
	bar.Dispatch("pointermove", dom.Event{Y: 550, X: 999})
	bar.Dispatch("pointerup", dom.Event{})
	if !strings.Contains(styleOf(n), "--split: 250px") {
		t.Fatalf("moving the bar up makes the pane under it larger: %q", styleOf(n))
	}
	bar.Dispatch("keydown", dom.Event{KeyName: "ArrowDown"})
	if !strings.Contains(styleOf(n), "--split: 234px") {
		t.Fatalf("the down arrow moves the bar down: %q", styleOf(n))
	}

	n = render(t, ui.SplitPane(ui.Text("a"), ui.Text("b")))
	if strings.Contains(styleOf(n), "--split") {
		t.Fatalf("without a size each pane has half: %q", styleOf(n))
	}
	dom.Root().SetAttr("dir", "rtl")
	n.SetExtent(1009, 300)
	n.ChildNodes()[0].SetExtent(500, 300)
	bar = n.ChildNodes()[1]
	bar.Dispatch("pointerdown", dom.Event{X: 504})
	bar.Dispatch("pointermove", dom.Event{X: 404})
	if !strings.Contains(styleOf(n), "--split: 600px") {
		t.Fatalf("right to left, moving the bar left makes the first pane larger: %q", styleOf(n))
	}
}
