package ui

import (
	"slices"
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui/icons"
)

// Tab is one tab of Tabs. Content is called when the tab is shown and what
// it returns is unmounted when another tab is chosen, unless the tabs keep
// their panels (KeepAlive, Eager).
type Tab struct {
	ID      string
	Label   string
	Content func() Component
	// Icon is drawn before the label.
	Icon Component
	// Badge is a short text after the label, such as a count.
	Badge string
	// Disabled leaves the tab in the row but out of reach.
	Disabled bool
	// Unsaved, when not empty, marks the tab with a dot. The text is what
	// assistive technology reads for it, such as "unsaved".
	Unsaved string
	// Closable adds a button that closes the tab; see TabsEl.OnClose.
	Closable bool
}

// TabsPosition is the side of the panel the tabs are on.
type TabsPosition string

// Positions of the tabs. On the sides the tabs are a column, and a row
// again on a phone.
const (
	TabsTop    TabsPosition = ""
	TabsBottom TabsPosition = "sopro-tabs--bottom"
	TabsStart  TabsPosition = "sopro-tabs--start"
	TabsEnd    TabsPosition = "sopro-tabs--end"
)

// TabsVariant is the look of the tabs.
type TabsVariant string

// Looks of the tabs: a line under the selected one, a filled pill, or tabs
// with a border that open onto the panel.
const (
	TabsLine     TabsVariant = ""
	TabsPills    TabsVariant = "sopro-tabs--pills"
	TabsEnclosed TabsVariant = "sopro-tabs--enclosed"
)

// TabsEl is the result of Tabs and TabsOf.
type TabsEl struct {
	selected *reactive.Signal[string]
	tabs     []Tab
	source   reactive.Value[[]Tab]
	label    string
	classes  []string
	manual   bool
	eager    bool
	position TabsPosition
	variant  TabsVariant
	onClose  func(id string)

	// Set by the methods that turn a feature on, so that tabs without it
	// do not carry its code.
	row    func(t *TabsEl, v *tabsView) Component
	panels func(t *TabsEl, v *tabsView) Component
	bar    func(t *TabsEl, ctx *core.Context, list *html.Element, ref *html.Ref) Component
}

// Tabs returns a row of tabs and the panel of the selected one. selected
// holds the ID of the tab shown; an ID that matches no tab shows the first,
// and of two tabs with the same ID only the first can be selected.
// The application can keep it in the URL, in a preference or nowhere.
//
// Keyboard: the selected tab is the only one in the Tab order; the left and
// right arrows, Home and End move between tabs and select as they go. Tabs
// on a side also take the up and down arrows. Delete closes a closable tab.
func Tabs(selected *reactive.Signal[string], tabs ...Tab) *TabsEl {
	return &TabsEl{selected: selected, tabs: tabs}
}

// TabsOf is Tabs for a list that changes while it is shown: tabs that are
// opened and closed. A tab that stays in the list keeps its place, its
// focus and, with KeepAlive, its panel. IDs must be unique and not empty;
// NewTabList makes the list and CloseTab removes from it.
func TabsOf(selected *reactive.Signal[string], tabs reactive.Value[[]Tab]) *TabsEl {
	return &TabsEl{selected: selected, source: tabs, row: tabsRow}
}

// NewTabList returns a list of tabs for TabsOf.
func NewTabList(tabs ...Tab) *reactive.Signal[[]Tab] {
	return reactive.NewSignalFunc(tabs, func(a, b []Tab) bool { return false })
}

// CloseTab removes the tab from the list. If it was the selected one, the
// tab after it is selected, or the one before when it was the last.
func CloseTab(tabs *reactive.Signal[[]Tab], selected *reactive.Signal[string], id string) {
	old := tabs.Get()
	at := slices.IndexFunc(old, func(t Tab) bool { return t.ID == id })
	if at < 0 {
		return
	}
	left := slices.Delete(slices.Clone(old), at, at+1)
	// As one change: between the two the selected tab would be one that
	// is not there, and the first would be shown, and mounted, in its place.
	reactive.Batch(func() {
		tabs.Set(left)
		if selected.Get() == id && len(left) > 0 {
			selected.Set(left[min(at, len(left)-1)].ID)
		}
	})
}

// Manual makes the arrow keys only move focus between tabs; Enter, Space or
// a click selects. Use it when showing a panel is expensive, for instance
// when each one loads from the server.
func (t *TabsEl) Manual() *TabsEl { t.manual = true; return t }

// Label sets the accessible name of the tab list.
func (t *TabsEl) Label(text string) *TabsEl { t.label = text; return t }

// Position puts the tabs on another side of the panel.
func (t *TabsEl) Position(p TabsPosition) *TabsEl { t.position = p; return t }

// Variant changes the look of the tabs.
func (t *TabsEl) Variant(v TabsVariant) *TabsEl { t.variant = v; return t }

// Fill makes the tabs share the whole width in equal parts.
func (t *TabsEl) Fill() *TabsEl { return t.Class("sopro-tabs--fill") }

// KeepAlive keeps the panel of a tab once it has been shown: going back to
// it finds what was typed, scrolled and loaded. Panels of tabs never opened
// are not built.
func (t *TabsEl) KeepAlive() *TabsEl { t.panels = keptPanels; return t }

// Eager builds every panel at once and keeps them all, so that a form
// spread over tabs has all its controls from the start.
func (t *TabsEl) Eager() *TabsEl { t.eager = true; return t.KeepAlive() }

// OnClose is called with the ID of a closable tab when its button or Delete
// is pressed. The tab closes when the application takes it out of the list
// (CloseTab), which it may do after asking about unsaved work.
func (t *TabsEl) OnClose(fn func(id string)) *TabsEl { t.onClose = fn; return t }

// ScrollButtons adds, to tabs at the top or the bottom, a button at each
// end of the row that appears while tabs are hidden on that side. Without
// it the row still scrolls, by touch, wheel or keyboard.
func (t *TabsEl) ScrollButtons() *TabsEl { t.bar = tabsBar; return t }

// Class adds CSS classes to the container.
func (t *TabsEl) Class(names ...string) *TabsEl {
	t.classes = append(t.classes, names...)
	return t
}

// tabsView is what the parts of one mounted Tabs share.
type tabsView struct {
	sc     *reactive.Scope
	prefix string
	shown  *reactive.Computed[string] // the ID of the tab on screen
	ids    map[string]int
}

func (t *TabsEl) list() []Tab {
	if t.source != nil {
		return t.source.Get()
	}
	return t.tabs
}

func (t *TabsEl) find(id string) (Tab, bool) {
	for _, tab := range t.list() {
		if tab.ID == id {
			return tab, true
		}
	}
	return Tab{}, false
}

// tabID is the id of the element of a tab. It does not change while the
// tab is in the list, whatever opens or closes around it.
func (v *tabsView) tabID(id string) string {
	n, ok := v.ids[id]
	if !ok {
		n = len(v.ids)
		v.ids[id] = n
	}
	return v.prefix + "-" + strconv.Itoa(n)
}

func (v *tabsView) panelID(t *TabsEl, id string) string {
	if t.panels == nil {
		return v.prefix + "-panel"
	}
	return v.tabID(id) + "-panel"
}

// tabItem is what a tab shows in the row. It can be compared, so a row
// that changes redraws only the tabs that differ.
type tabItem struct {
	id, label, badge   string
	unsaved            string
	disabled, closable bool
	dup                int // above 0 for a tab whose ID an earlier one has
}

func itemOf(tab Tab) tabItem {
	return tabItem{id: tab.ID, label: tab.Label, badge: tab.Badge, unsaved: tab.Unsaved, disabled: tab.Disabled, closable: tab.Closable}
}

// tab renders one tab of the row.
func (t *TabsEl) tab(sc *reactive.Scope, v *tabsView, it tabItem, icon Component) Component {
	active := reactive.NewComputed(sc, func() bool { return it.dup == 0 && v.shown.Get() == it.id }, v.shown)
	id := v.tabID(it.id)
	if it.dup > 0 {
		id += "-" + strconv.Itoa(it.dup)
	}
	var ref html.Ref
	b := html.Button().Class("sopro-tab").Attr("type", "button").
		Attr("role", "tab").ID(id).Attr("aria-controls", v.panelID(t, it.id)).Attr("data-tab", it.id).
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
		OnClick(func() {
			t.selected.Set(it.id)
			if n, ok := ref.Node(); ok {
				n.Reveal()
			}
		}).Ref(&ref)
	if icon == nil && it.badge == "" && it.unsaved == "" {
		b.Add(html.Text(it.label))
	} else {
		if icon != nil {
			b.Add(icon)
		}
		b.Add(html.Span(html.Text(it.label)).Class("sopro-tab-label"))
		if it.badge != "" {
			b.Add(html.Span(html.Text(it.badge)).Class("sopro-tab-badge"))
		}
		if it.unsaved != "" {
			b.Add(html.Span(html.Span(html.Text(it.unsaved)).Class("sopro-sr-only")).Class("sopro-tab-unsaved"))
		}
	}
	if it.disabled {
		b.Attr("disabled", "").Attr("aria-disabled", "true")
	}
	if !it.closable {
		return b
	}
	b.Attr("data-closable", "1")
	return html.Span(b, html.Button(icons.Close()).Class("sopro-tab-close").Attr("type", "button").
		Attr("tabindex", "-1").Attr("aria-label", locale.Close+" "+it.label).
		OnClick(func() { t.close(it.id) })).
		Class("sopro-tab-wrap").Attr("role", "presentation").BindClass("is-active", active)
}

func (t *TabsEl) close(id string) {
	if t.onClose != nil {
		t.onClose(id)
	}
}

// tabsRow is the row of TabsOf: it follows the list.
func tabsRow(t *TabsEl, v *tabsView) Component {
	items := reactive.NewComputedFunc(v.sc, func() []tabItem {
		var out []tabItem
		for _, tab := range t.source.Get() {
			if !slices.ContainsFunc(out, func(it tabItem) bool { return it.id == tab.ID }) {
				out = append(out, itemOf(tab))
			}
		}
		return out
	}, slices.Equal[[]tabItem], t.source)
	return core.For(items, func(it tabItem) string { return it.id }, func(it tabItem) Component {
		return core.Func(func(c *core.Context) Component {
			tab, _ := t.find(it.id)
			return t.tab(c.Scope(), v, it, tab.Icon)
		})
	})
}

// keptPanels is one panel for each tab, built when the tab is first shown,
// or at once when eager, and hidden while another is.
func keptPanels(t *TabsEl, v *tabsView) Component {
	one := func(id string) Component {
		return core.Func(func(c *core.Context) Component {
			visited := reactive.NewSignal(t.eager)
			away := reactive.NewComputed(c.Scope(), func() bool { return v.shown.Get() != id }, v.shown)
			reactive.NewEffect(c.Scope(), func() {
				if !away.Get() {
					visited.Set(true)
				}
			}, away)
			var content Component
			if tab, ok := t.find(id); ok && tab.Content != nil {
				content = core.Func(func(*core.Context) Component { return tab.Content() })
			}
			return html.Div(core.If(visited, content, nil)).Class("sopro-tabpanel").
				Attr("role", "tabpanel").ID(v.panelID(t, id)).Attr("tabindex", "0").
				Attr("aria-labelledby", v.tabID(id)).BindAttrWhen("hidden", "", away)
		})
	}
	box := html.Div().Class("sopro-tabpanels")
	if t.source == nil {
		seen := map[string]bool{}
		for _, tab := range t.tabs {
			if !seen[tab.ID] {
				seen[tab.ID] = true
				box.Add(one(tab.ID))
			}
		}
		return box
	}
	ids := reactive.NewComputedFunc(v.sc, func() []string {
		var out []string
		for _, tab := range t.source.Get() {
			if !slices.Contains(out, tab.ID) {
				out = append(out, tab.ID)
			}
		}
		return out
	}, slices.Equal[[]string], t.source)
	return box.Add(core.For(ids, func(id string) string { return id }, one))
}

// tabsBar puts a button at each end of the row, shown while the row hides
// tabs on that side. The buttons are for the pointer: the keyboard reaches
// every tab with the arrows, and focus brings a tab into view.
func tabsBar(t *TabsEl, ctx *core.Context, list *html.Element, ref *html.Ref) Component {
	noBefore, noAfter := reactive.NewSignal(true), reactive.NewSignal(true)
	measure := func() {
		if n, ok := ref.Node(); ok {
			before, after := n.Overflow()
			noBefore.Set(!before)
			noAfter.Set(!after)
		}
	}
	list.On("scroll", func(dom.Event) { measure() })
	ctx.OnMount(func() {
		if n, ok := ref.Node(); ok {
			ctx.OnCleanup(n.OnResize(measure))
		}
		measure()
	})
	if t.source != nil {
		// The row can gain and lose tabs without changing size itself.
		reactive.NewEffect(ctx.Scope(), measure, t.source)
	}
	arrow := func(dir int, icon Component, hidden reactive.Value[bool]) Component {
		return html.Button(icon).Class("sopro-tabs-scroll").Attr("type", "button").
			Attr("tabindex", "-1").Attr("aria-hidden", "true").BindAttrWhen("hidden", "", hidden).
			OnClick(func() {
				if n, ok := ref.Node(); ok {
					n.ScrollPage(dir)
				}
			})
	}
	return html.Div(arrow(-1, icons.ChevronLeft(), noBefore), list, arrow(1, icons.ChevronRight(), noAfter)).
		Class("sopro-tabs-bar")
}

// Mount implements Component.
//
//go:noinline
func (t *TabsEl) Mount(ctx *core.Context) dom.Node {
	sc := ctx.Scope()
	deps := []reactive.Source{t.selected}
	if t.source != nil {
		deps = append(deps, t.source)
	}
	v := &tabsView{sc: sc, prefix: NewID("sopro-tabs"), ids: map[string]int{}}
	v.shown = reactive.NewComputed(sc, func() string {
		tabs := t.list()
		if id := t.selected.Get(); slices.ContainsFunc(tabs, func(tab Tab) bool { return tab.ID == id }) || len(tabs) == 0 {
			return id
		}
		return tabs[0].ID
	}, deps...)
	vertical := t.position == TabsStart || t.position == TabsEnd

	var listRef html.Ref
	// reach returns the tabs the keyboard can go to and the one it is on:
	// the tab with focus, which in manual mode may not be the selected one.
	reach := func() (tabs []dom.Node, at int) {
		n, ok := listRef.Node()
		if !ok {
			return nil, 0
		}
		active, focused := dom.ActiveElement()
		found := false
		for _, tab := range n.ByRole("tab") {
			if tab.Attr("aria-disabled") == "true" {
				continue
			}
			if focused && tab.Equal(active) {
				at, found = len(tabs), true
			} else if !found && tab.Attr("aria-selected") == "true" {
				at = len(tabs)
			}
			tabs = append(tabs, tab)
		}
		return tabs, at
	}
	choose := func(tabs []dom.Node, i int) {
		if len(tabs) == 0 {
			return
		}
		tab := tabs[(i+len(tabs))%len(tabs)]
		if !t.manual {
			t.selected.Set(tab.Attr("data-tab"))
		}
		tab.Focus()
		tab.Reveal()
	}
	list := html.Div().Class("sopro-tablist").Attr("role", "tablist").Ref(&listRef).
		On("keydown", func(e dom.Event) {
			tabs, at := reach()
			key := e.Key()
			if vertical {
				switch key {
				case "ArrowDown":
					key = "ArrowRight"
				case "ArrowUp":
					key = "ArrowLeft"
				}
			}
			switch key {
			case "ArrowRight":
				choose(tabs, at+1)
			case "ArrowLeft":
				choose(tabs, at-1)
			case "Home":
				choose(tabs, 0)
			case "End":
				choose(tabs, len(tabs)-1)
			case "Delete":
				if len(tabs) == 0 || tabs[at].Attr("data-closable") == "" {
					return
				}
				t.close(tabs[at].Attr("data-tab"))
				// Focus was on the tab that is gone: it goes to the one
				// now selected.
				if left, now := reach(); len(left) > 0 {
					left[now].Focus()
				}
			default:
				return
			}
			e.PreventDefault()
		})
	if t.label != "" {
		list.Attr("aria-label", t.label)
	}
	if vertical {
		list.Attr("aria-orientation", "vertical")
	}
	if t.row != nil {
		list.Add(t.row(t, v))
	} else {
		seen := map[string]int{}
		for _, tab := range t.tabs {
			it := itemOf(tab)
			if n := seen[tab.ID]; n > 0 {
				it.dup = n
			}
			seen[tab.ID]++
			list.Add(t.tab(sc, v, it, tab.Icon))
		}
	}

	var panel Component
	if t.panels != nil {
		panel = t.panels(t, v)
	} else {
		panel = html.Div(core.Switch(v.shown, func(id string) Component {
			if tab, ok := t.find(id); ok && tab.Content != nil {
				return tab.Content()
			}
			return nil
		})).Class("sopro-tabpanel").Attr("role", "tabpanel").ID(v.prefix+"-panel").
			Attr("tabindex", "0").BindAttr("aria-labelledby", reactive.NewComputed(sc, func() string {
			if len(t.list()) == 0 {
				return ""
			}
			return v.tabID(v.shown.Get())
		}, deps...))
	}

	var row Component = list
	if t.bar != nil && !vertical {
		row = t.bar(t, ctx, list, &listRef)
	}
	root := html.Div().Class("sopro-tabs").Class(t.classes...)
	if t.position != "" {
		root.Class(string(t.position))
	}
	if t.variant != "" {
		root.Class(string(t.variant))
	}
	if t.position == TabsBottom || t.position == TabsEnd {
		return root.Add(panel, row).Mount(ctx)
	}
	return root.Add(row, panel).Mount(ctx)
}
