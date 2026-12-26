package ui_test

import (
	"strings"
	"testing"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func TestEditRows(t *testing.T) {
	all := []gridRow{{1, "Ana", "Porto"}, {2, "Bia", "Lisbon"}}
	rows := reactive.NewSignalFunc(all, func(a, b []gridRow) bool { return false })
	g := ui.DataGrid(rows, func(r gridRow) int { return r.ID }, gridCols()...)
	var pending func(string)
	var saved []string
	editor := ui.EditRows(g, map[string]ui.RowField[gridRow]{
		"name": {Value: func(r gridRow) string { return r.Name }, Check: func(v string) string {
			if v == "" {
				return "A name is required"
			}
			return ""
		}},
		"city": {Value: func(r gridRow) string { return r.City }, Options: []ui.Option{{Value: "Porto", Label: "Porto"}, {Value: "Lisbon", Label: "Lisbon"}}},
	}, func(r gridRow, values map[string]string, done func(string)) {
		saved = append(saved, values["name"]+"/"+values["city"])
		pending = func(problem string) {
			if problem == "" {
				next := append([]gridRow(nil), rows.Get()...)
				if r.ID == 0 {
					next = append(next, gridRow{9, values["name"], values["city"]})
				}
				for i := range next {
					if next[i].ID == r.ID {
						next[i].Name, next[i].City = values["name"], values["city"]
					}
				}
				rows.Set(next)
			}
			done(problem)
		}
	})
	n := render(t, g)

	starts := func() []dom.Node { return n.ByClass("sopro-rowedit-start") }
	fields := func() []dom.Node { return n.ByClass("sopro-rowedit-input") }
	tools := func() []dom.Node {
		box := n.ByClass("sopro-rowedit-tools")
		if len(box) == 0 {
			return nil
		}
		return box[0].ByClass("sopro-btn")
	}
	if len(starts()) != 2 || len(fields()) != 0 {
		t.Fatalf("at rest: %d buttons, %d fields", len(starts()), len(fields()))
	}
	if got := starts()[0].Attr("aria-label"); got != "Edit the row" {
		t.Fatalf("the button says what it does: %q", got)
	}

	// One row at a time, with a field for each column that has one.
	starts()[0].Click()
	if len(fields()) != 2 || len(starts()) != 1 || !editor.Editing() {
		t.Fatalf("editing: %d fields, %d buttons left", len(fields()), len(starts()))
	}
	// Name is pinned to the start, so it comes first.
	if got := fields()[0].Prop("value"); got != "Ana" {
		t.Fatalf("a field starts with the value of the row: %q", got)
	}
	if got := fields()[0].Attr("aria-label"); got != "Name" {
		t.Fatalf("a field is named after its column: %q", got)
	}

	// What is wrong with a field stops the saving and is said under it.
	fields()[0].Dispatch("input", dom.Event{TargetValue: ""})
	tools()[0].Click()
	if len(saved) != 0 || !strings.Contains(n.Text(), "A name is required") || fields()[0].Attr("aria-invalid") != "true" {
		t.Fatalf("a field that is wrong: saved %v", saved)
	}

	// Saving waits for the answer, and what went wrong stays under the row.
	fields()[0].Dispatch("input", dom.Event{TargetValue: "Ana Lima"})
	fields()[0].Dispatch("keydown", dom.Event{KeyName: "Enter"})
	if len(saved) != 1 || saved[0] != "Ana Lima/Porto" || len(fields()) != 2 {
		t.Fatalf("saved %v, fields %d", saved, len(fields()))
	}
	tools()[0].Click() // while it waits, nothing is saved twice
	if len(saved) != 1 {
		t.Fatalf("saved twice: %v", saved)
	}
	pending("The server said no")
	if got := n.ByClass("sopro-rowedit-problem"); len(got) != 1 || got[0].Text() != "The server said no" || len(fields()) != 2 {
		t.Fatalf("the problem is shown and the row stays open: %d", len(got))
	}
	tools()[0].Click()
	pending("")
	if len(fields()) != 0 || len(starts()) != 2 || editor.Editing() || !strings.Contains(n.Text(), "Ana Lima") {
		t.Fatalf("after saving: %d fields, text %q", len(fields()), n.Text())
	}

	// Escape gives up, and another row takes the place of the one edited.
	starts()[0].Click()
	fields()[0].Dispatch("input", dom.Event{TargetValue: "Nobody"})
	fields()[0].Dispatch("keydown", dom.Event{KeyName: "Escape"})
	if len(fields()) != 0 || strings.Contains(n.Text(), "Nobody") {
		t.Fatal("Escape did not give up")
	}
	starts()[0].Click()
	starts()[0].Click() // the button of the other row
	if len(fields()) != 2 || fields()[0].Prop("value") != "Bia" {
		t.Fatalf("the other row: %d fields", len(fields()))
	}
	tools()[1].Click()

	// A new row opens at the top, and is saved as a row with no key.
	before := len(n.ByClass("sopro-datagrid-row"))
	editor.Add(gridRow{City: "Lisbon"})
	bodies := n.ByClass("sopro-datagrid-row")
	if len(bodies) != before+1 || len(bodies[0].ByClass("sopro-rowedit-input")) != 2 {
		t.Fatalf("the new row: %d rows, first has %d fields", len(bodies), len(bodies[0].ByClass("sopro-rowedit-input")))
	}
	fields()[0].Dispatch("input", dom.Event{TargetValue: "Caio"})
	tools()[0].Click()
	pending("")
	if len(n.ByClass("sopro-datagrid-row")) != before+1 || len(fields()) != 0 || !strings.Contains(n.Text(), "Caio") {
		t.Fatalf("after adding: %d rows, %q", len(n.ByClass("sopro-datagrid-row")), n.Text())
	}
	editor.Add(gridRow{})
	tools()[1].Click()
	if len(n.ByClass("sopro-datagrid-row")) != before+1 {
		t.Fatal("cancelling a new row leaves it")
	}
}
