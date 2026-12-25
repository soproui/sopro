package ui

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
)

// Tab is one tab of Tabs. Content is called when the tab is shown and what
// it returns is unmounted when another tab is chosen.
type Tab struct {
	ID      string
	Label   string
	Content func() Component
}

// TabsEl is the result of Tabs.
type TabsEl struct {
	selected *reactive.Signal[string]
	tabs     []Tab
	label    string
	classes  []string
	manual   bool
}

// Tabs returns a row of tabs and the panel of the selected one. selected
// holds the ID of the tab shown; an ID that matches no tab shows the first,
// and of two tabs with the same ID only the first can be selected.
// The application can keep it in the URL, in a preference or nowhere.
//
// Keyboard: the selected tab is the only one in the Tab order; the left and
// right arrows, Home and End move between tabs and select as they go.
func Tabs(selected *reactive.Signal[string], tabs ...Tab) *TabsEl {
	return &TabsEl{selected: selected, tabs: tabs}
}

// Manual makes the arrow keys only move focus between tabs; Enter, Space or
// a click selects. Use it when showing a panel is expensive, for instance
// when each one loads from the server.
func (t *TabsEl) Manual() *TabsEl { t.manual = true; return t }

// Label sets the accessible name of the tab list.
func (t *TabsEl) Label(text string) *TabsEl { t.label = text; return t }

// Class adds CSS classes to the container.
func (t *TabsEl) Class(names ...string) *TabsEl {
	t.classes = append(t.classes, names...)
	return t
}

// Mount implements Component.
//
//go:noinline
func (t *TabsEl) Mount(ctx *core.Context) dom.Node {
	sc := ctx.Scope()
	prefix := NewID("sopro-tabs")
	index := func() int {
		id := t.selected.Get()
		for i, tab := range t.tabs {
			if tab.ID == id {
				return i
			}
		}
		return 0
	}
	current := reactive.NewComputed(sc, index, t.selected)
	labelledBy := reactive.NewComputed(sc, func() string {
		if len(t.tabs) == 0 {
			return ""
		}
		return prefix + "-" + strconv.Itoa(current.Get())
	}, current)

	refs := make([]html.Ref, len(t.tabs))
	// focused is the tab the arrows move from: the one with focus, which in
	// manual mode may not be the selected one.
	focused := func() int {
		if active, ok := dom.ActiveElement(); ok {
			for i := range refs {
				if n, ok := refs[i].Node(); ok && n.Equal(active) {
					return i
				}
			}
		}
		return current.Get()
	}
	choose := func(i int) {
		if len(t.tabs) == 0 {
			return
		}
		i = (i + len(t.tabs)) % len(t.tabs)
		if !t.manual {
			t.selected.Set(t.tabs[i].ID)
		}
		if n, ok := refs[i].Node(); ok {
			n.Focus()
		}
	}
	list := html.Div().Class("sopro-tablist").Attr("role", "tablist").
		On("keydown", func(e dom.Event) {
			switch e.Key() {
			case "ArrowRight":
				choose(focused() + 1)
			case "ArrowLeft":
				choose(focused() - 1)
			case "Home":
				choose(0)
			case "End":
				choose(len(t.tabs) - 1)
			default:
				return
			}
			e.PreventDefault()
		})
	if t.label != "" {
		list.Attr("aria-label", t.label)
	}
	for i, tab := range t.tabs {
		active := reactive.NewComputed(sc, func() bool { return current.Get() == i }, current)
		list.Add(html.Button(html.Text(tab.Label)).Class("sopro-tab").
			Attr("role", "tab").ID(prefix+"-"+strconv.Itoa(i)).Attr("aria-controls", prefix+"-panel").
			BindClass("is-active", active).
			BindAttr("aria-selected", reactive.NewComputed(sc, func() string {
				if active.Get() {
					return "true"
				}
				return "false"
			}, active)).
			BindAttr("tabindex", reactive.NewComputed(sc, func() string {
				if active.Get() {
					return "0"
				}
				return "-1"
			}, active)).
			OnClick(func() { t.selected.Set(tab.ID) }).Ref(&refs[i]))
	}

	panel := html.Div(core.Switch(current, func(i int) Component {
		if i >= len(t.tabs) || t.tabs[i].Content == nil {
			return nil
		}
		return t.tabs[i].Content()
	})).Class("sopro-tabpanel").Attr("role", "tabpanel").ID(prefix+"-panel").
		Attr("tabindex", "0").BindAttr("aria-labelledby", labelledBy)

	return html.Div(list, panel).Class("sopro-tabs").Class(t.classes...).Mount(ctx)
}
