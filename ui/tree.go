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
	// Open makes a node with children start expanded.
	Open bool
}

// TreeEl is the result of Tree.
type TreeEl struct {
	nodes    []TreeNode
	selected *reactive.Signal[string]
	activate func(id string)
	label    string
	classes  []string
}

// Tree returns a hierarchy of items that expand and collapse: folders,
// categories, an organization chart.
//
// The tree is one stop in the Tab order. Inside it the up and down arrows
// move between the visible items, the right arrow expands an item or goes
// to its first child, the left arrow collapses it or goes to its parent,
// Home and End go to the ends, and Enter or Space selects.
func Tree(nodes ...TreeNode) *TreeEl { return &TreeEl{nodes: nodes} }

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

// Mount implements Component.
//
//go:noinline
func (t *TreeEl) Mount(ctx *core.Context) dom.Node {
	selected := t.selected
	if selected == nil {
		selected = reactive.NewSignal("")
	}
	open := map[string]*reactive.Signal[bool]{}
	parent := map[string]string{}
	byID := map[string]*TreeNode{}
	var index func(nodes []TreeNode, up string)
	index = func(nodes []TreeNode, up string) {
		for i := range nodes {
			n := &nodes[i]
			byID[n.ID] = n
			parent[n.ID] = up
			if len(n.Children) > 0 {
				open[n.ID] = reactive.NewSignal(n.Open)
				index(n.Children, n.ID)
			}
		}
	}
	index(t.nodes, "")

	// visible lists the IDs the user can reach, in the order shown.
	visible := func() []string {
		var out []string
		var walk func(nodes []TreeNode)
		walk = func(nodes []TreeNode) {
			for _, n := range nodes {
				out = append(out, n.ID)
				if o := open[n.ID]; o != nil && o.Get() {
					walk(n.Children)
				}
			}
		}
		walk(t.nodes)
		return out
	}
	// The one item in the Tab order: the selected one when it can be seen,
	// otherwise the first.
	start := ""
	if len(t.nodes) > 0 {
		start = t.nodes[0].ID
	}
	for _, id := range visible() {
		if id == selected.Get() {
			start = id
		}
	}
	focus := reactive.NewSignal(start)
	items := map[string]dom.Node{}
	focusItem := func(id string) {
		focus.Set(id)
		if n, ok := items[id]; ok {
			n.Focus()
		}
	}
	choose := func(id string) {
		selected.Set(id)
		if t.activate != nil {
			t.activate(id)
		}
	}

	var render func(nodes []TreeNode, level int) []core.Component
	render = func(nodes []TreeNode, level int) []core.Component {
		out := make([]core.Component, len(nodes))
		for i, n := range nodes {
			out[i] = core.Func(func(ictx *core.Context) core.Component {
				sc := ictx.Scope()
				id := n.ID
				text := func(on bool) string {
					if on {
						return "true"
					}
					return "false"
				}
				chevron := html.Span().Class("sopro-tree-chevron")
				row := html.Div(chevron).Class("sopro-tree-row").
					Style("--sopro-tree-level", strconv.Itoa(level-1))
				if n.Icon != nil {
					row.Add(html.Span(n.Icon()).Class("sopro-tree-icon"))
				}
				row.Add(html.Span(html.Text(n.Label)).Class("sopro-tree-label"))

				var self html.Ref
				li := html.Li(row).Class("sopro-tree-item").Attr("role", "treeitem").Attr("data-id", id).Ref(&self).
					Attr("aria-level", strconv.Itoa(level)).
					Attr("aria-posinset", strconv.Itoa(i+1)).Attr("aria-setsize", strconv.Itoa(len(nodes))).
					BindAttr("aria-selected", reactive.NewComputed(sc, func() string { return text(selected.Get() == id) }, selected)).
					BindAttr("tabindex", reactive.NewComputed(sc, func() string {
						if focus.Get() == id {
							return "0"
						}
						return "-1"
					}, focus))
				ictx.OnMount(func() { items[id], _ = self.Node() })
				ictx.OnCleanup(func() { delete(items, id) })

				o := open[id]
				row.OnClick(func() {
					focusItem(id)
					if o != nil {
						o.Set(!o.Get())
					}
					choose(id)
				})
				if o == nil {
					return li
				}
				chevron.Add(icons.ChevronRight())
				li.BindAttr("aria-expanded", reactive.NewComputed(sc, func() string { return text(o.Get()) }, o)).
					BindClass("is-open", o)
				children := n.Children
				return li.Add(core.If(o, core.Func(func(*core.Context) core.Component {
					return html.Ul(render(children, level+1)...).Class("sopro-tree-group").Attr("role", "group")
				}), nil))
			})
		}
		return out
	}

	root := html.Ul(render(t.nodes, 1)...).Class("sopro-tree").Class(t.classes...).Attr("role", "tree").
		On("keydown", func(e dom.Event) {
			id := focus.Get()
			list := visible()
			at := 0
			for i, v := range list {
				if v == id {
					at = i
				}
			}
			if len(list) == 0 {
				return
			}
			o := open[id]
			switch e.Key() {
			case "ArrowDown":
				focusItem(list[min(at+1, len(list)-1)])
			case "ArrowUp":
				focusItem(list[max(at-1, 0)])
			case "Home":
				focusItem(list[0])
			case "End":
				focusItem(list[len(list)-1])
			case "ArrowRight":
				switch {
				case o == nil:
				case !o.Get():
					o.Set(true)
				default:
					focusItem(byID[id].Children[0].ID)
				}
			case "ArrowLeft":
				switch {
				case o != nil && o.Get():
					o.Set(false)
				case parent[id] != "":
					focusItem(parent[id])
				}
			case "Enter", " ":
				choose(id)
			default:
				return
			}
			e.PreventDefault()
		})
	if t.label != "" {
		root.Attr("aria-label", t.label)
	}
	return root.Mount(ctx)
}
