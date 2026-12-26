// Package core defines Sopro's component contract: how a description of UI
// is mounted into the DOM, owns its resources and is unmounted.
//
// A Component is a reusable description. Mounting it creates DOM nodes and
// registers everything that must be released (effects, listeners) in the
// Context's scope. Nothing is diffed afterwards: reactive bindings patch the
// nodes they own, and If and For replace only their own region.
package core

import (
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
)

// Component is a description of a piece of UI.
//
// Mount creates the DOM for one instance and returns its root: an element, a
// text node, or a document fragment when the component produces zero or
// several nodes. Mount must not attach the node anywhere; the caller does.
// Resources are registered on ctx and released when its scope is disposed.
//
// The same Component may be mounted more than once. State created inside
// Mount (see Func) belongs to one instance; state captured when the
// description was built is shared by every instance of that description.
type Component interface {
	Mount(ctx *Context) dom.Node
}

// Func adapts a function to a Component. The function runs on every mount,
// so signals created inside it are local to that instance.
type Func func(ctx *Context) Component

// Mount implements Component.
//
//go:noinline
func (f Func) Mount(ctx *Context) dom.Node {
	return MountChild(ctx, f(ctx))
}

// MountChild mounts c, treating a nil Component as empty.
func MountChild(ctx *Context, c Component) dom.Node {
	if c == nil {
		return dom.Fragment()
	}
	return c.Mount(ctx)
}

// Nodes returns the top-level nodes produced by a Mount call: the children
// of a fragment, or the node itself. Call it before inserting the node,
// because insertion empties a fragment.
func Nodes(n dom.Node) []dom.Node {
	if n.IsFragment() {
		return n.ChildNodes()
	}
	return []dom.Node{n}
}

// Handle is a mounted application or subtree.
type Handle struct {
	scope *reactive.Scope
	nodes []dom.Node
}

// Mount mounts c as the last child of root and returns a handle to unmount it.
func Mount(root dom.Node, c Component) *Handle {
	scope := reactive.NewScope()
	rt := &runtime{}
	rt.begin()
	n := MountChild(&Context{scope: scope, rt: rt}, c)
	h := &Handle{scope: scope, nodes: Nodes(n)}
	root.AppendChild(n)
	rt.attached = true
	rt.end()
	if !ready {
		// The first thing mounted is the application: the page can take
		// away what it showed while waiting for it.
		ready = true
		dom.Ready()
	}
	return h
}

var ready bool

// Unmount removes the nodes and releases every resource of the instance.
// Unmounting twice is safe.
func (h *Handle) Unmount() {
	// Detach first, so cleanups that remove nested nodes work on a detached
	// tree and do not trigger layout.
	for _, n := range h.nodes {
		n.Remove()
	}
	h.nodes = nil
	h.scope.Dispose()
}

// runtime is shared by every Context of one mounted tree. It delays OnMount
// callbacks until the nodes being built are attached to the document.
type runtime struct {
	depth    int  // mount operations in progress
	attached bool // the tree's root is in the document
	pending  []pendingMount
}

type pendingMount struct {
	scope *reactive.Scope
	fn    func()
}

func (r *runtime) begin() { r.depth++ }

func (r *runtime) end() {
	r.depth--
	for r.depth == 0 && r.attached && len(r.pending) > 0 {
		pending := r.pending
		r.pending = nil
		for _, p := range pending {
			if !p.scope.Disposed() {
				p.fn()
			}
		}
	}
}
