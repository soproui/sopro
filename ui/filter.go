package ui

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui/icons"
)

// FilterEl is the result of FilterText.
type FilterEl struct {
	input, el *html.Element // el is the input, or what holds it
	value     *reactive.Signal[string]
}

// FilterText returns a small search box bound to value, for the filter of
// a column (ColumnFilters) or a search above a table. label names it
// for assistive technology and is its placeholder. Call Icon and Clearable
// before the other methods.
func FilterText(value *reactive.Signal[string], label string) *FilterEl {
	input := html.Input("search").Class("sopro-input", "sopro-filter").
		Attr("aria-label", label).Attr("placeholder", label).Attr("autocomplete", "off").
		BindProp("value", value).
		On("input", func(e dom.Event) { value.Set(e.Value()) })
	return &FilterEl{input, input, value}
}

// box returns the element around the input, for what is drawn over it.
func (f *FilterEl) box() *html.Element {
	if f.el == f.input {
		f.el = html.Span(f.input).Class("sopro-input-wrap", "sopro-filter-box")
	}
	return f.el
}

// Icon shows an icon at the start of the box, such as icons.Search.
func (f *FilterEl) Icon(icon Component) *FilterEl {
	f.box().Add(html.Span(icon).Class("sopro-filter-icon"))
	f.input.Class("sopro-filter--icon")
	return f
}

// Clearable shows, while there is a text, a button that empties it. Escape
// empties it too.
func (f *FilterEl) Clearable() *FilterEl {
	var input html.Ref
	clear := func() {
		f.value.Set("")
		if n, ok := input.Node(); ok {
			n.Focus()
		}
	}
	f.input.Class("has-tools").Ref(&input).On("keydown", func(e dom.Event) {
		if e.Key() == "Escape" && f.value.Get() != "" {
			e.PreventDefault()
			e.StopPropagation() // the dialog around it stays
			clear()
		}
	})
	f.box().Add(html.Span(
		html.Button(icons.Close()).Class("sopro-input-clear").Attr("type", "button").Attr("aria-label", locale.Clear).
			OnClick(clear).
			Use(func(ctx *core.Context, n dom.Node) {
				reactive.NewEffect(ctx.Scope(), func() {
					if f.value.Get() == "" {
						n.SetAttr("hidden", "")
					} else {
						n.RemoveAttr("hidden")
					}
				}, f.value)
			}),
	).Class("sopro-input-tools"))
	return f
}

// Width sets the width.
func (f *FilterEl) Width(l Length) *FilterEl { return f.style("width", string(l)) }

// MinWidth sets the minimum width.
func (f *FilterEl) MinWidth(l Length) *FilterEl { return f.style("min-width", string(l)) }

// MaxWidth sets the maximum width.
func (f *FilterEl) MaxWidth(l Length) *FilterEl { return f.style("max-width", string(l)) }

// Grow sets how much of the free space it takes inside an HBox.
func (f *FilterEl) Grow(factor int) *FilterEl { return f.style("flex-grow", strconv.Itoa(factor)) }

func (f *FilterEl) style(property, value string) *FilterEl { f.el.Style(property, value); return f }

// Class adds CSS classes.
func (f *FilterEl) Class(names ...string) *FilterEl { f.el.Class(names...); return f }

// Attr sets an attribute of the input.
func (f *FilterEl) Attr(name, value string) *FilterEl { f.input.Attr(name, value); return f }

// Mount implements Component.
//
//go:noinline
func (f *FilterEl) Mount(ctx *core.Context) dom.Node { return f.el.Mount(ctx) }
