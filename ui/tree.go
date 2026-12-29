package ui

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui/icons"
)

// TreeNode is one item of a Tree. IDs must be unique in the tree.
type TreeNode struct {
	ID    string
	Label string
	// Icon is shown before the label. It is optional.
	Icon     func() Component
	Children []TreeNode
	// Open makes a node with children start expanded. It is not looked at
	// in a tree with Opened.
	Open bool
	// Lazy marks a node whose children are not loaded yet: the tree asks
	// for them with the function given to Load when the node first opens.
	// It has no effect on a node that has Children, or without Load.
	Lazy bool
}

// TreeEl is the result of Tree.
type TreeEl struct {
	nodes    []TreeNode
	selected *reactive.Signal[string]
	activate func(id string)
	label    string
	classes  []string
	// Set by Load, Opened and Menu, so that a tree without them does not
	// ship what they do.
	load   func(*treeState)
	follow func(*treeState, *core.Context)
	menu   func(tree core.Component, ref *html.Ref) core.Component
	// again draws the tree of each value of a TreeOf, and past is what one
	// of them leaves to the next.
	again func(ctx *core.Context) dom.Node
	past  *treePast
}

type treePast struct {
	open    map[string]bool
	at      string // the item in the Tab order
	focused bool   // the user was in the tree
	now     *treeState
}

// Tree returns a hierarchy of items that expand and collapse: folders,
// categories, an organization chart.
//
// The tree is one stop in the Tab order. Inside it the up and down arrows
// move between the visible items, the right arrow expands an item or goes
// to its first child, the left arrow collapses it or goes to its parent,
// Home and End go to the ends, and Enter or Space selects.
func Tree(nodes ...TreeNode) *TreeEl { return &TreeEl{nodes: nodes} }

// TreeOf is Tree with items that change. When they do, the items that were
// open stay open, the selection stays, and the focus stays on its item when
// that is still there. What Load had brought is asked for again.
//
// A signal of a list of nodes is made without an equality, which they do
// not have: reactive.NewSignalFunc[[]ui.TreeNode](nil, nil).
func TreeOf(nodes reactive.Value[[]TreeNode]) *TreeEl {
	t := &TreeEl{}
	t.again = func(ctx *core.Context) dom.Node {
		one := *t
		one.again, one.past = nil, &treePast{open: map[string]bool{}}
		if one.selected == nil {
			one.selected = reactive.NewSignal("")
		}
		reactive.NewEffect(ctx.Scope(), one.past.keep, nodes) // before the switch follows it
		return core.SwitchFunc(nodes, func(a, b []TreeNode) bool { return false }, func(now []TreeNode) Component {
			next := one
			next.nodes = now
			return &next
		}).Mount(ctx)
	}
	return t
}

// remember starts s as the tree before it was, and keeps what it becomes
// for the next.
func (p *treePast) remember(s *treeState) {
	own := s.startsOpen
	s.startsOpen = func(n TreeNode) bool {
		if open, ok := p.open[n.ID]; ok {
			return open
		}
		return own(n)
	}
	p.now = s
}

// refocus puts the focus back on its item. It is called when the tree is
// mounted, so that it runs after the items have said where they are.
func (p *treePast) refocus(ctx *core.Context, s *treeState) {
	ctx.OnMount(func() {
		if p.focused && p.at == s.focus.Get() {
			s.focusItem(p.at)
		}
	})
}

// keep takes from the tree on the page what the next one starts from. It
// runs before that tree leaves: the focus goes with it.
func (p *treePast) keep() {
	s := p.now
	if s == nil {
		return
	}
	for id, open := range s.open {
		p.open[id] = open.Get()
	}
	p.at = s.focus.Get()
	root, ok := s.root.Node()
	active, has := dom.ActiveElement()
	p.focused = ok && has && root.Contains(active)
}

// Selected binds the ID of the selected item to s. Without it the tree
// keeps the selection to itself.
func (t *TreeEl) Selected(s *reactive.Signal[string]) *TreeEl { t.selected = s; return t }

// OnActivate sets a function called when the user selects an item, with
// its ID: by a click, Enter or Space.
func (t *TreeEl) OnActivate(fn func(id string)) *TreeEl { t.activate = fn; return t }

// Label sets the accessible name of the tree. Always set it.
func (t *TreeEl) Label(text string) *TreeEl { t.label = text; return t }

// Class adds CSS classes.
func (t *TreeEl) Class(names ...string) *TreeEl {
	t.classes = append(t.classes, names...)
	return t
}

// Menu gives each item a menu of its own, opened as a ContextMenu is: with
// the secondary button, a long press, Shift+F10 or the menu key. items is
// called at each opening with the ID of the item; when it returns none, the
// browser's menu is left alone. label names the menu for assistive
// technology.
func (t *TreeEl) Menu(label string, items func(id string) []Component) *TreeEl {
	t.menu = func(tree core.Component, ref *html.Ref) core.Component {
		return ContextMenu(label, tree).Items(func(e dom.Event) []Component {
			root, ok := ref.Node()
			if !ok {
				return nil
			}
			list := root.ByRole("treeitem")
			for i := len(list) - 1; i >= 0; i-- { // the innermost first
				if e.TargetWithin(list[i]) {
					return items(list[i].Attr("data-id"))
				}
			}
			return nil
		})
	}
	return t
}

// Opened binds the IDs of the open items to ids: the tree opens and closes
// them as ids changes, and writes there what the user opens and closes.
// An ID that is not in the tree yet opens when its item arrives from Load,
// so a list kept in the address restores a deep path.
//
// A signal of a list is made with its equality:
//
//	open := reactive.NewSignalFunc([]string{"src"}, slices.Equal[[]string])
func (t *TreeEl) Opened(ids *reactive.Signal[[]string]) *TreeEl {
	t.follow = func(s *treeState, ctx *core.Context) {
		has := func(id string) bool {
			for _, v := range ids.Get() {
				if v == id {
					return true
				}
			}
			return false
		}
		s.startsOpen = func(n TreeNode) bool { return has(n.ID) }
		s.setOpen = func(id string, on bool) {
			var next []string
			for _, v := range ids.Get() {
				if v != id {
					next = append(next, v)
				}
			}
			if on {
				next = append(next, id)
			}
			ids.Set(next)
		}
		s.watch = func() {
			reactive.NewEffect(ctx.Scope(), func() {
				reactive.Batch(func() {
					for id, o := range s.open {
						o.Set(has(id))
					}
				})
				s.keepInSight()
			}, ids)
		}
	}
	return t
}

// treeState is a mounted tree.
type treeState struct {
	nodes []TreeNode
	// open has an entry for each item that can be expanded.
	open     map[string]*reactive.Signal[bool]
	kids     map[string][]TreeNode
	parent   map[string]string
	items    map[string]dom.Node
	focus    *reactive.Signal[string]
	selected *reactive.Signal[string]
	activate func(id string)
	root     html.Ref

	startsOpen func(TreeNode) bool
	setOpen    func(id string, on bool)
	watch      func()
	// lazy fills the item of a node that is not loaded, and retry asks
	// again for what failed. Both are nil without Load.
	lazy  func(ctx *core.Context, id string, level int, li, chevron *html.Element, self *html.Ref, group func() core.Component)
	retry func(id string)
	close func()
}

// add indexes nodes, the children of up.
func (s *treeState) add(nodes []TreeNode, up string) {
	for _, n := range nodes {
		s.parent[n.ID] = up
		if len(n.Children) > 0 || n.Lazy && s.lazy != nil {
			s.open[n.ID] = reactive.NewSignal(s.startsOpen(n))
		}
		if len(n.Children) > 0 {
			s.kids[n.ID] = n.Children
			s.add(n.Children, n.ID)
		}
	}
}

// visible lists the IDs the user can reach, in the order shown.
func (s *treeState) visible() []string {
	var out []string
	var walk func(nodes []TreeNode)
	walk = func(nodes []TreeNode) {
		for _, n := range nodes {
			out = append(out, n.ID)
			if o := s.open[n.ID]; o != nil && o.Get() {
				walk(s.kids[n.ID])
			}
		}
	}
	walk(s.nodes)
	return out
}

// keepInSight moves the one item in the Tab order to an ancestor when it was
// closed away by something other than the tree.
func (s *treeState) keepInSight() {
	list := s.visible()
	for id := s.focus.Get(); id != ""; id = s.parent[id] {
		for _, v := range list {
			if v == id {
				s.focus.Set(id)
				return
			}
		}
	}
}

func (s *treeState) focusItem(id string) {
	s.focus.Set(id)
	if n, ok := s.items[id]; ok {
		n.Focus()
	}
}

func (s *treeState) choose(id string) {
	s.selected.Set(id)
	if s.activate != nil {
		s.activate(id)
	}
}

//go:noinline
func (s *treeState) render(nodes []TreeNode, level int) []core.Component {
	out := make([]core.Component, len(nodes))
	for i, n := range nodes {
		out[i] = core.Func(func(ictx *core.Context) core.Component {
			return s.item(ictx, n, level, i+1, len(nodes))
		})
	}
	return out
}

//go:noinline
func (s *treeState) item(ictx *core.Context, n TreeNode, level, position, size int) core.Component {
	sc := ictx.Scope()
	id := n.ID
	chevron := html.Span().Class("sopro-tree-chevron")
	row := html.Div(chevron).Class("sopro-tree-row").
		Style("--sopro-tree-level", strconv.Itoa(level-1))
	if n.Icon != nil {
		row.Add(html.Span(n.Icon()).Class("sopro-tree-icon"))
	}
	row.Add(html.Span(html.Text(n.Label)).Class("sopro-tree-label"))

	self := &html.Ref{}
	li := html.Li(row).Class("sopro-tree-item").Attr("role", "treeitem").Attr("data-id", id).Ref(self).
		Attr("aria-level", strconv.Itoa(level)).
		Attr("aria-posinset", strconv.Itoa(position)).Attr("aria-setsize", strconv.Itoa(size)).
		BindAttr("aria-selected", reactive.NewComputed(sc, func() string { return boolText(s.selected.Get() == id) }, s.selected)).
		BindAttr("tabindex", reactive.NewComputed(sc, func() string {
			if s.focus.Get() == id {
				return "0"
			}
			return "-1"
		}, s.focus))
	ictx.OnMount(func() { s.items[id], _ = self.Node() })
	ictx.OnCleanup(func() { delete(s.items, id) })

	row.OnClick(func() {
		s.focusItem(id)
		if o := s.open[id]; o != nil {
			s.setOpen(id, !o.Get())
		}
		s.choose(id)
	})
	o := s.open[id]
	if o == nil {
		return li
	}
	li.BindAttr("aria-expanded", reactive.NewComputed(sc, func() string { return boolText(o.Get()) }, o)).
		BindClass("is-open", o)
	group := func() core.Component {
		return html.Ul(s.render(s.kids[id], level+1)...).Class("sopro-tree-group").Attr("role", "group")
	}
	if n.Lazy && len(n.Children) == 0 && s.lazy != nil {
		s.lazy(ictx, id, level, li, chevron, self, group)
		return li
	}
	chevron.Add(icons.ChevronRight())
	return li.Add(core.If(o, core.Func(func(*core.Context) core.Component { return group() }), nil))
}

func (s *treeState) key(e dom.Event) {
	id := s.focus.Get()
	list := s.visible()
	if len(list) == 0 {
		return
	}
	at := 0
	for i, v := range list {
		if v == id {
			at = i
		}
	}
	o := s.open[id]
	switch e.Key() {
	case "ArrowDown":
		s.focusItem(list[min(at+1, len(list)-1)])
	case "ArrowUp":
		s.focusItem(list[max(at-1, 0)])
	case "Home":
		s.focusItem(list[0])
	case "End":
		s.focusItem(list[len(list)-1])
	case "ArrowRight":
		switch {
		case o == nil:
		case !o.Get():
			s.setOpen(id, true)
		case len(s.kids[id]) > 0:
			s.focusItem(s.kids[id][0].ID)
		case s.retry != nil:
			s.retry(id)
		}
	case "ArrowLeft":
		switch {
		case o != nil && o.Get():
			s.setOpen(id, false)
		case s.parent[id] != "":
			s.focusItem(s.parent[id])
		}
	case "Enter", " ":
		s.choose(id)
	default:
		return
	}
	e.PreventDefault()
}

// Mount implements Component.
//
//go:noinline
func (t *TreeEl) Mount(ctx *core.Context) dom.Node {
	if t.again != nil {
		return t.again(ctx)
	}
	s := &treeState{
		nodes: t.nodes, selected: t.selected, activate: t.activate,
		open: map[string]*reactive.Signal[bool]{}, kids: map[string][]TreeNode{},
		parent: map[string]string{}, items: map[string]dom.Node{},
		startsOpen: func(n TreeNode) bool { return n.Open },
	}
	if s.selected == nil {
		s.selected = reactive.NewSignal("")
	}
	s.setOpen = func(id string, on bool) { s.open[id].Set(on) }
	at := s.selected.Get()
	if t.past != nil {
		t.past.remember(s)
		if t.past.at != "" {
			at = t.past.at
		}
	}
	if t.follow != nil {
		t.follow(s, ctx)
	}
	if t.load != nil {
		t.load(s)
		ctx.OnCleanup(s.close)
	}
	s.add(s.nodes, "")

	// The one item in the Tab order: the selected one when it can be seen,
	// otherwise the first.
	start := ""
	if len(s.nodes) > 0 {
		start = s.nodes[0].ID
	}
	for _, id := range s.visible() {
		if id == at {
			start = id
		}
	}
	s.focus = reactive.NewSignal(start)
	if s.watch != nil {
		s.watch()
	}

	root := html.Ul(s.render(s.nodes, 1)...).Class("sopro-tree").Class(t.classes...).Attr("role", "tree").
		Ref(&s.root).On("keydown", s.key)
	if t.label != "" {
		root.Attr("aria-label", t.label)
	}
	var tree core.Component = root
	if t.menu != nil {
		tree = t.menu(root, &s.root)
	}
	n := tree.Mount(ctx)
	if t.past != nil {
		t.past.refocus(ctx, s)
	}
	return n
}
