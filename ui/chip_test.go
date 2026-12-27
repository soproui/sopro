package ui_test

import (
	"strings"
	"testing"

	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

func TestChipOnlyShows(t *testing.T) {
	n := render(t, ui.Chip("Read only").Variant(ui.Warning).Icon(icons.Folder()).Count(3))
	if n.Tag() != "span" || len(n.ByClass("sopro-chip-face")) != 0 || len(n.ByClass("sopro-chip-remove")) != 0 {
		t.Fatalf("a chip that only shows has a button: %s", n.HTML())
	}
	if !strings.Contains(n.Attr("class"), "sopro-chip--warning") || len(n.ByClass("sopro-icon")) != 1 {
		t.Fatalf("variant or icon missing: %s", n.HTML())
	}
	if got := n.ByClass("sopro-chip-label")[0].Text() + "|" + n.ByClass("sopro-chip-count")[0].Text(); got != "Read only|3" {
		t.Fatalf("label and count = %q", got)
	}
}

func TestChipCountFollowsAValue(t *testing.T) {
	rows := reactive.NewSignal(14)
	n := render(t, ui.Chip("Users").CountOf(rows))
	rows.Set(15)
	if got := n.ByClass("sopro-chip-count")[0].Text(); got != "15" {
		t.Fatalf("count = %q, want 15", got)
	}
}

func TestChipSelectedTurnsOnAndOff(t *testing.T) {
	on := reactive.NewSignal(false)
	calls := 0
	n := render(t, ui.Chip("System objects").Selected(on).OnClick(func() { calls++ }))
	face := n.ByClass("sopro-chip-face")[0]
	if face.Tag() != "button" || face.Attr("aria-pressed") != "false" {
		t.Fatalf("face = %s", face.HTML())
	}
	face.Click()
	if !on.Get() || face.Attr("aria-pressed") != "true" || !strings.Contains(n.Attr("class"), "is-selected") || calls != 1 {
		t.Fatalf("after a press: on = %v, calls = %d, chip = %s", on.Get(), calls, n.HTML())
	}
	face.Click()
	if on.Get() || face.Attr("aria-pressed") != "false" || strings.Contains(n.Attr("class"), "is-selected") {
		t.Fatalf("after another press: on = %v, chip = %s", on.Get(), n.HTML())
	}
}

func TestChipChoiceIsOneOfASet(t *testing.T) {
	kind := reactive.NewSignal("all")
	n := render(t, ui.HBox(
		ui.Chip("All").Choice(kind, "all"),
		ui.Chip("Users").Choice(kind, "users"),
	))
	faces := n.ByClass("sopro-chip-face")
	if faces[0].Attr("aria-pressed") != "true" || faces[1].Attr("aria-pressed") != "false" {
		t.Fatalf("at first: %s", n.HTML())
	}
	faces[1].Click()
	if kind.Get() != "users" || faces[0].Attr("aria-pressed") != "false" || faces[1].Attr("aria-pressed") != "true" {
		t.Fatalf("after picking the second: kind = %q, %s", kind.Get(), n.HTML())
	}
	faces[1].Click() // the one picked stays picked
	if kind.Get() != "users" {
		t.Fatalf("a press on the chip picked changed the value to %q", kind.Get())
	}
}

func TestChipRemoveAndDisabled(t *testing.T) {
	removed, pressed := 0, 0
	off := reactive.NewSignal(true)
	n := render(t, ui.Chip("Ana Lima").OnClick(func() { pressed++ }).OnRemove(func() { removed++ }).Disabled(off))
	remove := n.ByClass("sopro-chip-remove")[0]
	if remove.Attr("aria-label") != "Remove Ana Lima" || remove.Attr("type") != "button" {
		t.Fatalf("remove = %s", remove.HTML())
	}
	remove.Click()
	if removed != 1 || pressed != 0 {
		t.Fatalf("removed = %d, pressed = %d", removed, pressed)
	}
	face := n.ByClass("sopro-chip-face")[0]
	if !face.BoolProp("disabled") {
		t.Fatal("a disabled chip is not disabled")
	}
	off.Set(false)
	if face.BoolProp("disabled") {
		t.Fatal("the chip did not follow the value")
	}
}

func TestBadgeDotAndDot(t *testing.T) {
	n := render(t, ui.Badge("Active").Variant(ui.Success).Dot())
	dots := n.ByClass("sopro-dot")
	if len(dots) != 1 || dots[0].Attr("aria-hidden") != "true" || n.Text() != "Active" {
		t.Fatalf("badge = %s", n.HTML())
	}
	if first := n.ChildNodes()[0]; !first.Equal(dots[0]) {
		t.Fatalf("the dot is not before the text: %s", n.HTML())
	}
	wantHTML(t, render(t, ui.Dot(ui.Danger)), `<span class="sopro-dot sopro-dot--danger" aria-hidden="true"></span>`)
	wantHTML(t, render(t, ui.Dot("")), `<span class="sopro-dot" aria-hidden="true"></span>`)
}

func TestButtonOutlined(t *testing.T) {
	n := render(t, ui.Button("Restart now").Variant(ui.Danger).Outlined())
	if c := n.Attr("class"); !strings.Contains(c, "sopro-btn--danger") || !strings.Contains(c, "sopro-btn--outlined") {
		t.Fatalf("class = %q", c)
	}
}

func TestDialogHeaderTakesThePlaceOfTheTitle(t *testing.T) {
	open := reactive.NewSignal(true)
	n := render(t, ui.Drawer(open, "Ana Lima", ui.Text("Body")).
		Header(ui.Avatar("Ana Lima"), ui.Text("Ana Lima"), ui.Badge("Active").Dot()).
		Footer(ui.Button("Save")))
	if len(n.ByClass("sopro-dialog-title")) != 0 || n.Attr("aria-label") != "Ana Lima" || n.HasAttr("aria-labelledby") {
		t.Fatalf("a dialog with a header is named by its title, not drawn: %s", n.HTML())
	}
	head := n.ByClass("sopro-dialog-head")
	if len(head) != 1 || len(head[0].ByClass("sopro-dialog-lead")) != 1 || len(head[0].ByClass("sopro-avatar")) != 1 {
		t.Fatalf("head = %s", n.HTML())
	}
	if len(head[0].ByClass("sopro-btn")) != 1 {
		t.Fatalf("the close button left the head: %s", head[0].HTML())
	}
	panel := n.ByClass("sopro-dialog-panel")[0].ChildNodes()
	if len(panel) != 3 || !strings.Contains(panel[1].Attr("class"), "sopro-dialog-body") || !strings.Contains(panel[2].Attr("class"), "sopro-dialog-foot") {
		t.Fatalf("a dialog is a head, a body and a foot: %s", n.HTML())
	}
}
