package ui

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui/icons"
)

// ChipEl is the result of Chip.
type ChipEl struct {
	label    string
	icon     Component
	count    reactive.Value[int]
	fixed    int
	counted  bool
	selected *reactive.Signal[bool]
	choice   *reactive.Signal[string]
	id       string
	click    func()
	remove   func()
	disabled reactive.Value[bool]
	classes  []string
	attrs    [][2]string
}

// Chip returns a short label in a box of its own: a kind, a permission, a
// filter, something picked. On its own it only shows. Selected, Choice and
// OnClick make it a button, and OnRemove gives it a button that takes it
// away.
//
// A Badge is a status or a count said in one word; a chip may carry an
// icon and a count, and may be pressed.
func Chip(label string) *ChipEl { return &ChipEl{label: label} }

// Variant sets the color of the chip: the tone of a status over a
// background that is almost the surface.
func (c *ChipEl) Variant(v Variant) *ChipEl { return c.Class("sopro-chip--" + string(v)) }

// Attr sets an attribute of the chip, such as "title".
func (c *ChipEl) Attr(name, value string) *ChipEl {
	c.attrs = append(c.attrs, [2]string{name, value})
	return c
}

// Icon shows an icon before the label.
func (c *ChipEl) Icon(icon Component) *ChipEl { c.icon = icon; return c }

// Count shows a number after the label, such as how many rows a filter
// leaves.
func (c *ChipEl) Count(n int) *ChipEl { c.fixed, c.counted, c.count = n, true, nil; return c }

// CountOf is Count with a number that changes.
func (c *ChipEl) CountOf(n reactive.Value[int]) *ChipEl { c.count, c.counted = n, true; return c }

// Selected makes the chip a button that turns on and off: a press inverts
// on, and the chip is drawn selected while on is true.
func (c *ChipEl) Selected(on *reactive.Signal[bool]) *ChipEl { c.selected = on; return c }

// Choice makes the chip one of a few among which one is picked: a press
// sets value to id, and the chip is drawn selected while value is id. Give
// the same value to the chips of a set, as the filters over a list are.
func (c *ChipEl) Choice(value *reactive.Signal[string], id string) *ChipEl {
	c.choice, c.id = value, id
	return c
}

// OnClick makes the chip a button and sets the function called when it is
// pressed. With Selected or Choice it is called after the value changed.
func (c *ChipEl) OnClick(fn func()) *ChipEl { c.click = fn; return c }

// OnRemove gives the chip a button that takes it away, and sets the
// function it calls. The chip does not remove itself: take it out of the
// list it is drawn from.
func (c *ChipEl) OnRemove(fn func()) *ChipEl { c.remove = fn; return c }

// Disabled makes a chip that is a button refuse a press while v is true.
func (c *ChipEl) Disabled(v reactive.Value[bool]) *ChipEl { c.disabled = v; return c }

// Class adds CSS classes.
func (c *ChipEl) Class(names ...string) *ChipEl {
	c.classes = append(c.classes, names...)
	return c
}

// Mount implements Component.
//
//go:noinline
func (c *ChipEl) Mount(ctx *core.Context) dom.Node {
	var parts []Component
	if c.icon != nil {
		parts = append(parts, c.icon)
	}
	parts = append(parts, html.Span(html.Text(c.label)).Class("sopro-chip-label"))
	if c.counted {
		number := html.Text(strconv.Itoa(c.fixed))
		if c.count != nil {
			number = html.TextFunc(c.count, strconv.Itoa)
		}
		parts = append(parts, html.Span(number).Class("sopro-chip-count"))
	}

	root := html.Span().Class("sopro-chip").Class(c.classes...)
	for _, a := range c.attrs {
		root.Attr(a[0], a[1])
	}
	if c.selected != nil || c.choice != nil || c.click != nil {
		face := html.Button(parts...).Class("sopro-chip-face").Attr("type", "button").OnClick(func() {
			switch {
			case c.choice != nil:
				c.choice.Set(c.id)
			case c.selected != nil:
				c.selected.Set(!c.selected.Get())
			}
			if c.click != nil {
				c.click()
			}
		})
		var on reactive.Value[bool]
		switch {
		case c.choice != nil:
			on = reactive.NewComputed(ctx.Scope(), func() bool { return c.choice.Get() == c.id }, c.choice)
		case c.selected != nil:
			on = c.selected
		}
		if on != nil {
			face.BindAttr("aria-pressed", reactive.NewComputed(ctx.Scope(), func() string {
				return strconv.FormatBool(on.Get())
			}, on))
			root.BindClass("is-selected", on)
		}
		if c.disabled != nil {
			face.BindBoolProp("disabled", c.disabled)
		}
		parts = []Component{face}
	}
	root.Add(parts...)
	if c.remove != nil {
		root.Add(html.Button(icons.Close()).Class("sopro-chip-remove").Attr("type", "button").
			Attr("aria-label", locale.Remove(c.label)).OnClick(c.remove))
	}
	return root.Mount(ctx)
}
