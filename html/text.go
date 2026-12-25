package html

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
)

type text string

//go:noinline
func (t text) Mount(*core.Context) dom.Node { return dom.TextNode(string(t)) }

// Text returns a text node. The string is never parsed as markup.
func Text(s string) core.Component { return text(s) }

// TextOf returns a text node that follows v.
func TextOf(v reactive.Value[string]) core.Component {
	return TextFunc(v, func(s string) string { return s })
}

// TextFunc returns a text node that shows format(v) and follows v.
func TextFunc[T any](v reactive.Value[T], format func(T) string) core.Component {
	return core.Func(func(ctx *core.Context) core.Component {
		n := dom.TextNode("")
		reactive.NewEffect(ctx.Scope(), func() { n.SetText(format(v.Get())) }, v)
		return mounted{n}
	})
}

// mounted wraps a node that already exists.
type mounted struct{ n dom.Node }

//go:noinline
func (m mounted) Mount(*core.Context) dom.Node { return m.n }
