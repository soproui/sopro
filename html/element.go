// Package html provides low-level semantic HTML elements as components.
//
// An Element is a description built with chained methods. Static settings
// are applied once on mount; Bind* methods keep one attribute, class, style
// or property in sync with a reactive value, touching nothing else.
package html

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
)

type opKind uint8

const (
	opAttr opKind = iota
	opStyle
	opProp
	opBoolProp
	opFunc
)

// op is one thing to do to the node on mount. Static settings are stored as
// data rather than closures to keep descriptions small.
type op struct {
	kind        opKind
	name, value string
	on          bool
	fn          func(ctx *core.Context, n dom.Node)
}

// Element describes an HTML element.
type Element struct {
	tag      string
	svg      bool
	class    string
	ops      []op
	children []core.Component
}

// El returns an element with the given tag. Prefer the named constructors
// (Div, Button, ...); El is the escape hatch for any other tag.
func El(tag string, children ...core.Component) *Element {
	return &Element{tag: tag, children: children}
}

// SVG returns an element in the SVG namespace, such as "svg" or "path".
func SVG(tag string, children ...core.Component) *Element {
	return &Element{tag: tag, svg: true, children: children}
}

// Mount implements core.Component.
//
// Mounting is recursive, and under TinyGo the stack of a goroutine has a
// fixed size (docs/adr/0006). What is on the stack while the children are
// mounted is therefore kept to this small function: the node is created and
// configured by create, whose much larger frame is gone before the first
// child is mounted.
//
//go:noinline
func (e *Element) Mount(ctx *core.Context) dom.Node {
	n := e.create(ctx)
	for _, c := range e.children {
		if c != nil {
			appendChild(n, c.Mount(ctx))
		}
	}
	return n
}

//go:noinline
func appendChild(parent, child dom.Node) { parent.AppendChild(child) }

// create makes the node and applies everything but the children.
//
//go:noinline
func (e *Element) create(ctx *core.Context) dom.Node {
	var n dom.Node
	if e.svg {
		n = dom.SVG(e.tag)
	} else {
		n = dom.El(e.tag)
	}
	if e.class != "" {
		n.SetAttr("class", e.class)
	}
	for i := range e.ops {
		o := &e.ops[i]
		switch o.kind {
		case opAttr:
			n.SetAttr(o.name, o.value)
		case opStyle:
			n.SetStyle(o.name, o.value)
		case opProp:
			n.SetProp(o.name, o.value)
		case opBoolProp:
			n.SetBoolProp(o.name, o.on)
		case opFunc:
			o.fn(ctx, n)
		}
	}
	return n
}

// As changes the tag the element is rendered with, keeping everything else.
func (e *Element) As(tag string) *Element {
	e.tag = tag
	return e
}

// Prepend inserts children before the existing ones.
func (e *Element) Prepend(children ...core.Component) *Element {
	e.children = append(append([]core.Component(nil), children...), e.children...)
	return e
}

// Add appends children.
func (e *Element) Add(children ...core.Component) *Element {
	e.children = append(e.children, children...)
	return e
}

// Attr sets an attribute.
func (e *Element) Attr(name, value string) *Element {
	e.ops = append(e.ops, op{kind: opAttr, name: name, value: value})
	return e
}

// ID sets the id attribute.
func (e *Element) ID(id string) *Element { return e.Attr("id", id) }

// Class adds CSS classes.
func (e *Element) Class(names ...string) *Element {
	for _, name := range names {
		if name == "" {
			continue
		}
		if e.class != "" {
			e.class += " "
		}
		e.class += name
	}
	return e
}

// Style sets one inline style property. Custom properties are supported.
func (e *Element) Style(property, value string) *Element {
	e.ops = append(e.ops, op{kind: opStyle, name: property, value: value})
	return e
}

// Prop sets a string DOM property (for example an input's "value").
func (e *Element) Prop(name, value string) *Element {
	e.ops = append(e.ops, op{kind: opProp, name: name, value: value})
	return e
}

// BoolProp sets a boolean DOM property (for example "disabled").
func (e *Element) BoolProp(name string, value bool) *Element {
	e.ops = append(e.ops, op{kind: opBoolProp, name: name, on: value})
	return e
}

// Use registers fn to run on every mount with the created node. It is the
// escape hatch for anything the other methods do not cover; resources must
// be registered on ctx.
func (e *Element) Use(fn func(ctx *core.Context, n dom.Node)) *Element {
	e.ops = append(e.ops, op{kind: opFunc, fn: fn})
	return e
}

// On listens for a DOM event while the element is mounted.
func (e *Element) On(event string, handler func(dom.Event)) *Element {
	return e.Use(func(ctx *core.Context, n dom.Node) {
		ctx.OnCleanup(n.On(event, handler))
	})
}

// OnClick listens for clicks.
func (e *Element) OnClick(handler func()) *Element {
	return e.On("click", func(dom.Event) { handler() })
}

// Ref makes the mounted node available through r.
func (e *Element) Ref(r *Ref) *Element {
	return e.Use(func(ctx *core.Context, n dom.Node) {
		r.node = n
		ctx.OnCleanup(func() { r.node = dom.Node{} })
	})
}

// BindAttr keeps an attribute equal to v.
func (e *Element) BindAttr(name string, v reactive.Value[string]) *Element {
	return e.Use(func(ctx *core.Context, n dom.Node) {
		reactive.NewEffect(ctx.Scope(), func() { n.SetAttr(name, v.Get()) }, v)
	})
}

// BindAttrWhen sets the attribute to value while on is true and removes it
// otherwise. Use it for attributes whose presence matters, such as
// aria-current or hidden.
func (e *Element) BindAttrWhen(name, value string, on reactive.Value[bool]) *Element {
	return e.Use(func(ctx *core.Context, n dom.Node) {
		reactive.NewEffect(ctx.Scope(), func() {
			if on.Get() {
				n.SetAttr(name, value)
			} else {
				n.RemoveAttr(name)
			}
		}, on)
	})
}

// BindClass adds the class while on is true.
func (e *Element) BindClass(name string, on reactive.Value[bool]) *Element {
	return e.Use(func(ctx *core.Context, n dom.Node) {
		reactive.NewEffect(ctx.Scope(), func() { n.ToggleClass(name, on.Get()) }, on)
	})
}

// BindStyle keeps one inline style property equal to v. An empty value
// removes the property.
func (e *Element) BindStyle(property string, v reactive.Value[string]) *Element {
	return e.Use(func(ctx *core.Context, n dom.Node) {
		reactive.NewEffect(ctx.Scope(), func() { n.SetStyle(property, v.Get()) }, v)
	})
}

// BindProp keeps a string DOM property equal to v.
func (e *Element) BindProp(name string, v reactive.Value[string]) *Element {
	return e.Use(func(ctx *core.Context, n dom.Node) {
		reactive.NewEffect(ctx.Scope(), func() { n.SetProp(name, v.Get()) }, v)
	})
}

// BindBoolProp keeps a boolean DOM property equal to v.
func (e *Element) BindBoolProp(name string, v reactive.Value[bool]) *Element {
	return e.Use(func(ctx *core.Context, n dom.Node) {
		reactive.NewEffect(ctx.Scope(), func() { n.SetBoolProp(name, v.Get()) }, v)
	})
}

// Ref gives controlled access to a mounted element, for cases such as moving
// focus. It is valid only while the element is mounted, and tracks a single
// instance: do not share one Ref between elements.
type Ref struct{ node dom.Node }

// Node returns the mounted node, if any.
func (r *Ref) Node() (dom.Node, bool) { return r.node, r.node.Valid() }
