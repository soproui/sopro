package admin

import (
	"slices"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

// Workspace is the set of screens a user has open, each in a tab that
// keeps its state while the user works in another. Create one with
// NewWorkspace, open screens from the menu of the application and show it
// with WorkspaceTabs.
type Workspace struct {
	tabs     *reactive.Signal[[]ui.Tab]
	selected *reactive.Signal[string]
}

// NewWorkspace returns a workspace with no screen open.
func NewWorkspace() *Workspace {
	return &Workspace{tabs: ui.NewTabList(), selected: reactive.NewSignal("")}
}

// Open shows the screen with this ID, in a new tab the first time and in
// the tab it already has after that, with everything as the user left it.
// content builds the screen and is called once, when its tab is first
// shown.
func (w *Workspace) Open(id, title string, content func() core.Component) {
	w.OpenTab(ui.Tab{ID: id, Label: title, Content: content, Closable: true})
}

// Pin is Open for a screen the user cannot close, such as the home of the
// application.
func (w *Workspace) Pin(id, title string, content func() core.Component) {
	w.OpenTab(ui.Tab{ID: id, Label: title, Content: content})
}

// OpenTab is Open with every property of a tab: an icon, a badge, and
// whether it can be closed.
func (w *Workspace) OpenTab(tab ui.Tab) {
	if !w.IsOpen(tab.ID) {
		w.tabs.Set(append(slices.Clone(w.tabs.Get()), tab))
	}
	w.selected.Set(tab.ID)
}

// IsOpen reports whether the screen has a tab.
func (w *Workspace) IsOpen(id string) bool {
	return slices.ContainsFunc(w.tabs.Get(), func(t ui.Tab) bool { return t.ID == id })
}

// Select shows a screen that is open; it does nothing for one that is not.
func (w *Workspace) Select(id string) {
	if w.IsOpen(id) {
		w.selected.Set(id)
	}
}

// Close closes the tab of a screen, unless it is pinned. When it was the
// one shown, the tab after it is shown, or the one before.
func (w *Workspace) Close(id string) {
	if w.closable(id) {
		ui.CloseTab(w.tabs, w.selected, id)
	}
}

// CloseOthers closes every tab but this one and the pinned ones.
func (w *Workspace) CloseOthers(id string) {
	w.keep(func(t ui.Tab) bool { return t.ID == id || !t.Closable }, id)
}

// CloseAll closes every tab but the pinned ones.
func (w *Workspace) CloseAll() {
	w.keep(func(t ui.Tab) bool { return !t.Closable }, "")
}

// Current is the ID of the screen shown, or "" when none is open. An
// application can follow it, to mark its menu or to remember where the
// user was.
func (w *Workspace) Current() reactive.Value[string] { return w.selected }

// Tabs is the list of open screens, in the order of their tabs.
func (w *Workspace) Tabs() reactive.Value[[]ui.Tab] { return w.tabs }

func (w *Workspace) closable(id string) bool {
	return slices.ContainsFunc(w.tabs.Get(), func(t ui.Tab) bool { return t.ID == id && t.Closable })
}

// keep leaves only the tabs that pass, and shows the one asked for, or the
// one that was shown when it stays, or the first.
func (w *Workspace) keep(pass func(ui.Tab) bool, show string) {
	var left []ui.Tab
	for _, t := range w.tabs.Get() {
		if pass(t) {
			left = append(left, t)
		}
	}
	current := w.selected.Get()
	stays := func(id string) bool {
		return slices.ContainsFunc(left, func(t ui.Tab) bool { return t.ID == id })
	}
	switch {
	case show != "" && stays(show):
	case stays(current):
		show = current
	case len(left) > 0:
		show = left[0].ID
	default:
		show = ""
	}
	w.tabs.Set(left)
	w.selected.Set(show)
}

// WorkspaceTabsEl is the result of WorkspaceTabs.
type WorkspaceTabsEl struct {
	ws      *Workspace
	label   string
	empty   core.Component
	classes []string
}

// WorkspaceTabs returns the tabs of a workspace and the screen of the one
// shown. A screen is built when its tab is first shown and kept, hidden,
// while the user is in another: a form half filled in is still there on
// the way back.
//
// A tab closes with its button or with Delete. The secondary button of the
// mouse on a tab, or Shift+F10 with the focus on it, opens a menu that
// closes it, the others or all of them. When the tabs do not fit, buttons
// at the ends scroll them.
func WorkspaceTabs(ws *Workspace) *WorkspaceTabsEl { return &WorkspaceTabsEl{ws: ws} }

// Label names the row of tabs for assistive technology.
func (w *WorkspaceTabsEl) Label(text string) *WorkspaceTabsEl { w.label = text; return w }

// Empty sets what is shown while no screen is open.
func (w *WorkspaceTabsEl) Empty(c core.Component) *WorkspaceTabsEl { w.empty = c; return w }

// Class adds CSS classes to the workspace.
func (w *WorkspaceTabsEl) Class(names ...string) *WorkspaceTabsEl {
	w.classes = append(w.classes, names...)
	return w
}

// Mount implements core.Component.
//
//go:noinline
func (w *WorkspaceTabsEl) Mount(ctx *core.Context) dom.Node {
	sc := ctx.Scope()
	ws := w.ws
	texts := ui.CurrentLocale()
	var root html.Ref
	// The tab the menu was opened on.
	target := reactive.NewSignal("")

	tabs := ui.TabsOf(ws.selected, ws.tabs).KeepAlive().ScrollButtons().
		Variant(ui.TabsEnclosed).OnClose(ws.Close).Label(w.label)

	pinned := reactive.NewComputed(sc, func() bool { return !ws.closable(target.Get()) }, target, ws.tabs)
	alone := reactive.NewComputed(sc, func() bool {
		return !slices.ContainsFunc(ws.tabs.Get(), func(t ui.Tab) bool { return t.Closable && t.ID != target.Get() })
	}, target, ws.tabs)
	none := reactive.NewComputed(sc, func() bool {
		return !slices.ContainsFunc(ws.tabs.Get(), func(t ui.Tab) bool { return t.Closable })
	}, ws.tabs)

	// After the menu closes a tab, the focus goes to the tab shown: the one
	// it would go back to may be gone.
	then := func(do func()) func() {
		return func() {
			do()
			dom.SetTimeout(0, func() {
				n, ok := root.Node()
				if !ok {
					return
				}
				for _, tab := range n.ByRole("tab") {
					if tab.Attr("data-tab") == ws.selected.Get() {
						tab.Focus()
						return
					}
				}
			})
		}
	}
	name := w.label
	if name == "" {
		name = texts.Close
	}
	menu := ui.ContextMenu(name, tabs,
		ui.MenuItem(texts.Close).Disabled(pinned).OnClick(then(func() { ws.Close(target.Get()) })),
		ui.MenuItem(texts.CloseOthers).Disabled(alone).OnClick(then(func() { ws.CloseOthers(target.Get()) })),
		ui.MenuItem(texts.CloseAll).Disabled(none).OnClick(then(ws.CloseAll)),
	).OnOpen(func(e dom.Event) bool {
		// Only over a tab of the row: the screens keep the browser's menu.
		n, ok := root.Node()
		if !ok {
			return false
		}
		rows := n.ByRole("tablist")
		if len(rows) == 0 || !e.TargetWithin(rows[0]) {
			return false
		}
		for _, tab := range rows[0].ByRole("tab") {
			if e.TargetWithin(tab) {
				target.Set(tab.Attr("data-tab"))
				return true
			}
		}
		return false
	}).Class("sopro-workspace-tabs")

	any := reactive.NewComputed(sc, func() bool { return len(ws.tabs.Get()) > 0 }, ws.tabs)
	var empty core.Component
	if w.empty != nil {
		empty = html.Div(w.empty).Class("sopro-workspace-empty")
	}
	return html.Div(core.If(any, menu, empty)).Class("sopro-workspace").Class(w.classes...).Ref(&root).Mount(ctx)
}
