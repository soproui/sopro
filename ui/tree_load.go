package ui

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui/icons"
)

// Where the children of a lazy node are.
const (
	treeIdle = iota
	treeLoading
	treeFailed
	treeLoaded
	treeLeaf // the answer was empty
)

// Load sets the function that gets the children of a node marked Lazy. It is
// called when the node first opens; it answers by calling done, now or
// later, and returns a function that cancels, which may be nil. The tree
// calls it when it is taken off the page.
//
// While it waits the node shows a spinner. An error is shown under the node
// with a button that tries again. An empty answer makes the node a leaf.
// What was loaded is kept as long as the tree is on the page: to read
// everything again, build the tree again.
//
//	ui.Tree(ui.TreeNode{ID: "logs", Label: "Logs", Lazy: true}).
//		Load(func(id string, done func([]ui.TreeNode, error)) (cancel func()) {
//			return client.Get(api, "/folders/"+id, func(f Folder, err error) {
//				done(f.Nodes(), err)
//			})
//		})
func (t *TreeEl) Load(fn func(id string, done func([]TreeNode, error)) (cancel func())) *TreeEl {
	t.load = func(s *treeState) { loadTree(s, fn) }
	return t
}

// loadTree gives s what it needs to fill lazy nodes.
func loadTree(s *treeState, fn func(id string, done func([]TreeNode, error)) (cancel func())) {
	states := map[string]*reactive.Signal[int]{}
	failures := map[string]string{}
	cancels := map[string]func(){}
	gone := false

	stateOf := func(id string) *reactive.Signal[int] {
		st := states[id]
		if st == nil {
			st = reactive.NewSignal(treeIdle)
			states[id] = st
		}
		return st
	}
	start := func(id string) {
		st := stateOf(id)
		if gone || st.Get() != treeIdle && st.Get() != treeFailed {
			return
		}
		st.Set(treeLoading)
		cancel := fn(id, func(children []TreeNode, err error) {
			if gone || st.Get() != treeLoading {
				return
			}
			delete(cancels, id)
			switch {
			case err != nil:
				failures[id] = err.Error()
				st.Set(treeFailed)
			case len(children) == 0:
				delete(s.open, id)
				st.Set(treeLeaf)
			default:
				s.kids[id] = children
				s.add(children, id)
				st.Set(treeLoaded)
				// The selected item may be one of them: it takes the
				// place in the Tab order, unless the user is in the tree.
				if n, ok := s.root.Node(); ok {
					if active, has := dom.ActiveElement(); !has || !n.Contains(active) {
						for _, c := range children {
							if c.ID == s.selected.Get() {
								s.focus.Set(c.ID)
							}
						}
					}
				}
			}
		})
		if cancel != nil && st.Get() == treeLoading {
			cancels[id] = cancel
		}
	}
	s.retry = func(id string) {
		if st := states[id]; st != nil && st.Get() == treeFailed {
			start(id)
		}
	}
	s.lazy = func(ctx *core.Context, id string, level int, li, chevron *html.Element, self *html.Ref, group func() core.Component) {
		if gone {
			return
		}
		sc := ctx.Scope()
		st, o := stateOf(id), s.open[id]
		busy := reactive.NewComputed(sc, func() bool { return st.Get() == treeLoading }, st)
		chevron.Add(core.If(busy,
			core.Func(func(*core.Context) core.Component {
				return Spinner(CurrentLocale().Loading).Class("sopro-spinner--sm")
			}),
			core.Func(func(*core.Context) core.Component {
				if st.Get() == treeLeaf {
					return nil
				}
				return icons.ChevronRight()
			})))
		li.Add(core.If(o, core.Func(func(*core.Context) core.Component {
			return core.Switch[int](st, func(v int) core.Component {
				switch v {
				case treeLoaded:
					return group()
				case treeFailed:
					button := Button(CurrentLocale().Retry).Size(Small).OnClick(func() {
						s.focusItem(id) // the button is about to go
						start(id)
					})
					return html.Div(html.Span(html.Text(failures[id])).Class("sopro-tree-error"), button).
						Class("sopro-tree-failed").
						Style("--sopro-tree-level", strconv.Itoa(level)).
						// The keys of the button are not those of the tree.
						On("keydown", func(e dom.Event) { e.StopPropagation() })
				}
				return nil
			})
		}), nil))

		ctx.OnMount(func() {
			reactive.NewEffect(sc, func() {
				if o.Get() {
					start(id)
				}
			}, o)
			reactive.NewEffect(sc, func() {
				n, ok := self.Node()
				if !ok {
					return
				}
				switch st.Get() {
				case treeLoading:
					n.SetAttr("aria-busy", "true")
				case treeLeaf:
					n.RemoveAttr("aria-busy")
					n.RemoveAttr("aria-expanded")
				default:
					n.RemoveAttr("aria-busy")
				}
			}, st)
		})
	}
	s.close = func() {
		gone = true
		for _, cancel := range cancels {
			cancel()
		}
	}
}
