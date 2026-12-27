package ui_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func treeItems(n dom.Node) map[string]dom.Node {
	out := map[string]dom.Node{}
	for _, it := range n.ByClass("sopro-tree-item") {
		out[it.Attr("data-id")] = it
	}
	return out
}

func clickItem(t *testing.T, n dom.Node, id string) {
	t.Helper()
	it, ok := treeItems(n)[id]
	if !ok {
		t.Fatalf("no item %q in %s", id, n.HTML())
	}
	first(t, it, "sopro-tree-row").Click()
}

// loads keeps what a tree asked for, to be answered by the test.
type loads struct {
	asked    []string
	answers  map[string]func([]ui.TreeNode, error)
	canceled []string
}

func (l *loads) load(id string, done func([]ui.TreeNode, error)) func() {
	if l.answers == nil {
		l.answers = map[string]func([]ui.TreeNode, error){}
	}
	l.asked = append(l.asked, id)
	l.answers[id] = done
	return func() { l.canceled = append(l.canceled, id) }
}

func TestTreeLoad(t *testing.T) {
	var l loads
	n := render(t, ui.Tree(
		ui.TreeNode{ID: "a", Label: "A", Lazy: true},
		ui.TreeNode{ID: "b", Label: "B", Lazy: true},
		ui.TreeNode{ID: "c", Label: "C", Lazy: true},
	).Load(l.load))
	it := treeItems(n)
	if len(l.asked) != 0 || it["a"].Attr("aria-expanded") != "false" {
		t.Fatalf("before opening: %v %s", l.asked, n.HTML())
	}

	clickItem(t, n, "a")
	it = treeItems(n)
	if it["a"].Attr("aria-busy") != "true" || it["a"].Attr("aria-expanded") != "true" || len(it["a"].ByClass("sopro-spinner")) != 1 {
		t.Fatalf("waiting: %s", it["a"].HTML())
	}
	clickItem(t, n, "a") // closed and open again while it waits
	clickItem(t, n, "a")
	l.answers["a"]([]ui.TreeNode{{ID: "a1", Label: "A1"}, {ID: "a2", Label: "A2", Lazy: true}}, nil)
	it = treeItems(n)
	if len(l.asked) != 1 || it["a"].HasAttr("aria-busy") || len(it) != 5 || it["a1"].Attr("aria-level") != "2" {
		t.Fatalf("loaded: %v %s", l.asked, n.HTML())
	}
	it["a"].Focus()
	n.Key("ArrowRight") // to the first child
	if active, _ := dom.ActiveElement(); active.Attr("data-id") != "a1" {
		t.Fatalf("focus: %s", active.HTML())
	}
	clickItem(t, n, "a")
	clickItem(t, n, "a")
	if len(l.asked) != 1 || len(treeItems(n)) != 5 {
		t.Fatalf("what was loaded is kept: %v", l.asked)
	}

	clickItem(t, n, "b")
	l.answers["b"](nil, errors.New("no access"))
	it = treeItems(n)
	if !strings.Contains(it["b"].Text(), "no access") || it["b"].HasAttr("aria-busy") {
		t.Fatalf("failed: %s", it["b"].HTML())
	}
	first(t, it["b"], "sopro-btn").Click()
	if !slices.Equal(l.asked, []string{"a", "b", "b"}) {
		t.Fatalf("try again: %v", l.asked)
	}
	l.answers["b"](nil, errors.New("still no"))
	treeItems(n)["b"].Focus()
	n.Key("ArrowRight") // the keyboard tries again too
	if len(l.asked) != 4 {
		t.Fatalf("right on a failed node: %v", l.asked)
	}
	l.answers["b"](nil, nil)
	it = treeItems(n)
	if it["b"].HasAttr("aria-expanded") || it["b"].HasAttr("aria-busy") || len(it["b"].ByClass("sopro-tree-failed")) != 0 {
		t.Fatalf("an empty answer makes a leaf: %s", it["b"].HTML())
	}
	clickItem(t, n, "b")
	clickItem(t, n, "c") // left waiting
	if len(l.asked) != 5 {
		t.Fatalf("a leaf asks nothing: %v", l.asked)
	}
}

func TestTreeLoadIsCanceledWithTheTree(t *testing.T) {
	var l loads
	shown := reactive.NewSignal(true)
	n := render(t, ui.Box(core.If(shown, ui.Tree(ui.TreeNode{ID: "a", Label: "A", Lazy: true}).Load(l.load), nil)))
	clickItem(t, n, "a")
	shown.Set(false)
	if !slices.Equal(l.canceled, []string{"a"}) {
		t.Fatalf("canceled: %v", l.canceled)
	}
	l.answers["a"]([]ui.TreeNode{{ID: "late", Label: "Late"}}, nil) // is ignored
}

func TestTreeOpened(t *testing.T) {
	var l loads
	open := reactive.NewSignalFunc([]string{"a", "a2"}, slices.Equal[[]string])
	selected := reactive.NewSignal("a2x")
	n := render(t, ui.Tree(
		ui.TreeNode{ID: "a", Label: "A", Lazy: true},
		ui.TreeNode{ID: "b", Label: "B", Open: true, Children: []ui.TreeNode{{ID: "b1", Label: "B1"}}},
	).Load(l.load).Opened(open).Selected(selected))
	if treeItems(n)["b"].Attr("aria-expanded") != "false" || !slices.Equal(l.asked, []string{"a"}) {
		t.Fatalf("the list wins and what is open loads: %v %s", l.asked, n.HTML())
	}
	l.answers["a"]([]ui.TreeNode{{ID: "a2", Label: "A2", Lazy: true}}, nil)
	l.answers["a2"]([]ui.TreeNode{{ID: "a2x", Label: "Deep"}}, nil)
	it := treeItems(n)
	if it["a2x"].Attr("aria-selected") != "true" || it["a2x"].Attr("tabindex") != "0" {
		t.Fatalf("a deep path is restored: %s", n.HTML())
	}

	clickItem(t, n, "b")
	if !slices.Equal(open.Get(), []string{"a", "a2", "b"}) {
		t.Fatalf("opening writes: %v", open.Get())
	}
	clickItem(t, n, "b1")
	open.Set(nil) // closed from outside, with the focus inside
	it = treeItems(n)
	if len(it) != 2 || it["b"].Attr("tabindex") != "0" {
		t.Fatalf("closed from outside: %s", n.HTML())
	}
}

func TestTreeMenu(t *testing.T) {
	var picked []string
	n := render(t, ui.Tree(
		ui.TreeNode{ID: "a", Label: "A", Open: true, Children: []ui.TreeNode{{ID: "a1", Label: "A1"}}},
		ui.TreeNode{ID: "b", Label: "B"},
	).Menu("Actions", func(id string) []ui.Component {
		if id == "b" {
			return nil
		}
		return []ui.Component{ui.MenuItem("Open " + id).OnClick(func() { picked = append(picked, id) })}
	}))
	menu := func() []dom.Node { return dom.Body().ByClass("sopro-context-menu") }
	prevented := false
	treeItems(n)["a1"].Dispatch("contextmenu", dom.Event{DefaultPrevented: &prevented})
	if !prevented || len(menu()) != 1 || menu()[0].Text() != "Open a1" {
		t.Fatalf("the menu of the innermost item: %s", dom.Body().HTML())
	}
	press("Escape")
	prevented = false
	treeItems(n)["b"].Dispatch("contextmenu", dom.Event{DefaultPrevented: &prevented})
	if prevented || len(menu()) != 0 {
		t.Fatal("an item without items keeps the menu of the browser")
	}
	treeItems(n)["a"].Focus()
	n.Key("F10")
	treeItems(n)["a"].Dispatch("keydown", dom.Event{KeyName: "F10", Shift: true})
	if len(menu()) != 1 || menu()[0].Text() != "Open a" {
		t.Fatalf("with the keyboard: %s", dom.Body().HTML())
	}
	menu()[0].ByRole("menuitem")[0].Click()
	if !slices.Equal(picked, []string{"a"}) {
		t.Fatalf("picked: %v", picked)
	}
}
