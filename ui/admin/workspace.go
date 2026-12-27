package admin

import (
	"slices"
	"strconv"
	"strings"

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
	limit    int
	onFull   func()
	screens  func(id string) (ui.Tab, bool)
	texts    WorkspaceTexts
	// watching holds, for each screen with a mark of unsaved work, what
	// stops following its value.
	watching map[string]func()
	// leaving is what waits for the user to confirm, and asking shows the
	// question.
	leaving *reactive.Signal[closing]
	asking  *reactive.Signal[bool]
}

// closing is a set of tabs about to be closed and the one to show after.
type closing struct {
	ids  []string
	show string
}

// WorkspaceTexts are the texts of a workspace about unsaved work. The ones
// of its menu are in ui.Locale.
type WorkspaceTexts struct {
	// Unsaved is read after the title of a tab with unsaved work.
	Unsaved string
	// CloseUnsaved is the title of the question asked before such a tab
	// is closed.
	CloseUnsaved string
	// UnsavedIn and UnsavedCount are the body of the question, for one
	// screen and for several.
	UnsavedIn    func(title string) string
	UnsavedCount func(screens int) string
}

// EnglishWorkspace are the texts of a workspace in English, the ones it has
// until Texts sets others.
var EnglishWorkspace = WorkspaceTexts{
	Unsaved:      "unsaved",
	CloseUnsaved: "Close without saving?",
	UnsavedIn:    func(title string) string { return title + " has changes that were not saved." },
	UnsavedCount: func(n int) string { return strconv.Itoa(n) + " screens have changes that were not saved." },
}

// NewWorkspace returns a workspace with no screen open.
func NewWorkspace() *Workspace {
	return &Workspace{
		tabs: ui.NewTabList(), selected: reactive.NewSignal(""), texts: EnglishWorkspace,
		watching: map[string]func(){},
		leaving:  reactive.NewSignalFunc(closing{}, func(a, b closing) bool { return false }),
		asking:   reactive.NewSignal(false),
	}
}

// Limit sets how many screens can be open at once, the pinned ones
// included. Opening one more does nothing but call what OnFull was given.
// Zero, the default, is no limit.
func (w *Workspace) Limit(screens int) *Workspace { w.limit = screens; return w }

// OnFull sets what is called when a screen is not opened because the limit
// was reached: the place to tell the user to close one.
func (w *Workspace) OnFull(fn func()) *Workspace { w.onFull = fn; return w }

// Texts sets the texts about unsaved work, for an application that is not
// in English.
func (w *Workspace) Texts(texts WorkspaceTexts) *Workspace { w.texts = texts; return w }

// Screens tells the workspace how to build the tab of a screen from its ID
// alone, which is what Restore and Remember need. It reports false for an
// ID the application no longer has.
func (w *Workspace) Screens(of func(id string) (ui.Tab, bool)) *Workspace {
	w.screens = of
	return w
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
		if w.full() {
			if w.onFull != nil {
				w.onFull()
			}
			return
		}
		reactive.Batch(func() {
			w.tabs.Set(append(slices.Clone(w.tabs.Get()), tab))
			w.selected.Set(tab.ID)
		})
		return
	}
	w.selected.Set(tab.ID)
}

func (w *Workspace) full() bool { return w.limit > 0 && len(w.tabs.Get()) >= w.limit }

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

// Unsaved marks the tab of a screen while the value is true, such as the
// Dirty of its form. A marked tab is not closed before the user confirms,
// and the browser asks before the page is left. Call it where the screen
// is built; it lasts until the tab is closed.
func (w *Workspace) Unsaved(id string, unsaved reactive.Value[bool]) {
	if stop := w.watching[id]; stop != nil {
		stop()
	}
	follow := func() { w.mark(id, unsaved.Get()) }
	w.watching[id] = unsaved.Subscribe(follow)
	follow()
}

// mark writes or clears the mark of unsaved work on a tab.
func (w *Workspace) mark(id string, on bool) {
	text := ""
	if on {
		text = w.texts.Unsaved
	}
	tabs := w.tabs.Get()
	at := slices.IndexFunc(tabs, func(t ui.Tab) bool { return t.ID == id })
	if at < 0 || tabs[at].Unsaved == text {
		return
	}
	tabs = slices.Clone(tabs)
	tabs[at].Unsaved = text
	w.tabs.Set(tabs)
}

// HasUnsaved reports whether any open screen is marked as having unsaved
// work.
func (w *Workspace) HasUnsaved() bool {
	return slices.ContainsFunc(w.tabs.Get(), func(t ui.Tab) bool { return t.Unsaved != "" })
}

// Close closes the tab of a screen, unless it is pinned. When it was the
// one shown, the tab after it is shown, or the one before. A screen with
// unsaved work is closed only after the user confirms.
func (w *Workspace) Close(id string) {
	if w.closable(id) {
		w.leave(func(t ui.Tab) bool { return t.ID != id }, "")
	}
}

// Discard is Close without the question: for a screen whose work was just
// saved, or that the user already chose to give up.
func (w *Workspace) Discard(id string) {
	if w.closable(id) {
		w.drop(closing{ids: []string{id}})
	}
}

// CloseOthers closes every tab but this one and the pinned ones.
func (w *Workspace) CloseOthers(id string) {
	w.leave(func(t ui.Tab) bool { return t.ID == id || !t.Closable }, id)
}

// CloseAll closes every tab but the pinned ones.
func (w *Workspace) CloseAll() {
	w.leave(func(t ui.Tab) bool { return !t.Closable }, "")
}

// Current is the ID of the screen shown, or "" when none is open. An
// application can follow it, to mark its menu or to remember where the
// user was.
func (w *Workspace) Current() reactive.Value[string] { return w.selected }

// Tabs is the list of open screens, in the order of their tabs.
func (w *Workspace) Tabs() reactive.Value[[]ui.Tab] { return w.tabs }

// Restore opens the screens with these IDs, in this order, after the ones
// already open, and shows the one that was current. The tabs come from
// what Screens was given; an ID it does not know is left out. Use it with
// Tabs and Current to keep the open screens somewhere of your own; Remember
// does it with the storage of the browser.
func (w *Workspace) Restore(ids []string, current string) {
	if w.screens == nil {
		return
	}
	tabs := slices.Clone(w.tabs.Get())
	for _, id := range ids {
		if w.limit > 0 && len(tabs) >= w.limit {
			break
		}
		if slices.ContainsFunc(tabs, func(t ui.Tab) bool { return t.ID == id }) {
			continue
		}
		if tab, ok := w.screens(id); ok {
			tab.ID = id
			tabs = append(tabs, tab)
		}
	}
	reactive.Batch(func() {
		w.tabs.Set(tabs)
		switch {
		case w.IsOpen(current):
			w.selected.Set(current)
		case w.selected.Get() == "" && len(tabs) > 0:
			w.selected.Set(tabs[0].ID)
		}
	})
}

// Remember keeps the open screens and the one shown in the storage of the
// browser, under this key, and opens them again now if they were kept
// before: after a reload the user finds the same tabs. Call it after
// Screens and after pinning. Only which screens were open is kept, not
// what was typed in them.
func (w *Workspace) Remember(key string) *Workspace {
	if kept, ok := dom.StorageGet(key); ok {
		lines := strings.Split(kept, "\n")
		w.Restore(lines[1:], lines[0])
	}
	keep := func() {
		lines := []string{w.selected.Get()}
		for _, t := range w.tabs.Get() {
			lines = append(lines, t.ID)
		}
		dom.StorageSet(key, strings.Join(lines, "\n"))
	}
	w.tabs.Subscribe(keep)
	w.selected.Subscribe(keep)
	return w
}

func (w *Workspace) closable(id string) bool {
	return slices.ContainsFunc(w.tabs.Get(), func(t ui.Tab) bool { return t.ID == id && t.Closable })
}

// leave closes the tabs that do not pass and shows the one asked for. When
// one of them has unsaved work, it asks first.
func (w *Workspace) leave(pass func(ui.Tab) bool, show string) {
	c := closing{show: show}
	unsaved := false
	for _, t := range w.tabs.Get() {
		if !pass(t) {
			c.ids = append(c.ids, t.ID)
			unsaved = unsaved || t.Unsaved != ""
		}
	}
	if unsaved {
		w.leaving.Set(c)
		w.asking.Set(true)
		return
	}
	w.drop(c)
}

// question is the body of the question about the tabs waiting to close.
func (w *Workspace) question(c closing) string {
	count, title := 0, ""
	for _, t := range w.tabs.Get() {
		if t.Unsaved != "" && slices.Contains(c.ids, t.ID) {
			count++
			title = t.Label
		}
	}
	if count == 1 {
		return w.texts.UnsavedIn(title)
	}
	return w.texts.UnsavedCount(count)
}

// drop closes tabs. The screen shown after is the one asked for, or the
// one that was shown when it stays, or the tab after it, or the last.
func (w *Workspace) drop(c closing) {
	old := w.tabs.Get()
	current := w.selected.Get()
	var left []ui.Tab
	next := ""
	passed := false
	for _, t := range old {
		passed = passed || t.ID == current
		if slices.Contains(c.ids, t.ID) {
			if stop := w.watching[t.ID]; stop != nil {
				stop()
				delete(w.watching, t.ID)
			}
			continue
		}
		left = append(left, t)
		if passed && next == "" {
			next = t.ID
		}
	}
	stays := func(id string) bool {
		return slices.ContainsFunc(left, func(t ui.Tab) bool { return t.ID == id })
	}
	show := c.show
	switch {
	case show != "" && stays(show):
	case stays(current):
		show = current
	case next != "":
		show = next
	case len(left) > 0:
		show = left[len(left)-1].ID
	default:
		show = ""
	}
	reactive.Batch(func() {
		w.tabs.Set(left)
		w.selected.Set(show)
	})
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

	// Leaving the page with unsaved work: the browser asks, in its words.
	sc.OnCleanup(dom.OnBeforeUnload(ws.HasUnsaved))
	question := ui.ConfirmDialog(ws.asking, ws.texts.CloseUnsaved, then(func() { ws.drop(ws.leaving.Get()) }),
		ui.TextFunc[closing](ws.leaving, ws.question)).Labels(texts.Close, texts.Cancel).Danger()

	any := reactive.NewComputed(sc, func() bool { return len(ws.tabs.Get()) > 0 }, ws.tabs)
	var empty core.Component
	if w.empty != nil {
		empty = html.Div(w.empty).Class("sopro-workspace-empty")
	}
	return html.Div(core.If(any, menu, empty), question).Class("sopro-workspace").Class(w.classes...).Ref(&root).Mount(ctx)
}
