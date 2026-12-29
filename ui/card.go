package ui

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui/icons"
)

// CardEl is the result of Card. It has every property of a Layout; call the
// methods of the card first, since those of Layout return a *Layout.
type CardEl struct {
	*Layout
	head, lead *html.Element
	title      *Label
	level      int
	open       *reactive.Signal[bool] // set by Open
}

// Card returns a container drawn as a surface with a border. It has padding
// by default; Padding overrides it, and Flush takes it away.
//
//	ui.Card(rows).Title("Shares").Icon(icons.Folder()).Actions(add)
func Card(children ...Component) *CardEl {
	return &CardEl{Layout: newBox("sopro-card", children), level: 3}
}

// band returns the header, which exists from the first method that needs it.
func (c *CardEl) band() *html.Element {
	if c.head == nil {
		c.lead = html.Div().Class("sopro-card-lead")
		c.head = html.Div(c.lead).Class("sopro-card-head")
		c.el.Prepend(c.head)
	}
	return c.head
}

// Title shows a header with a title, a heading of level 3 unless Level says
// otherwise.
func (c *CardEl) Title(text string) *CardEl { return c.titled(Heading(text)) }

// TitleOf is Title with a text that changes.
func (c *CardEl) TitleOf(text reactive.Value[string]) *CardEl { return c.titled(HeadingOf(text)) }

func (c *CardEl) titled(h *Label) *CardEl {
	c.band()
	c.title = h.Level(c.level).Size(3)
	c.lead.Prepend(h)
	return c
}

// Level sets the heading level of the title, 1 to 6. The size stays: choose
// the level that follows the heading above the card.
func (c *CardEl) Level(n int) *CardEl {
	c.level = n
	if c.title != nil {
		c.title.Level(n)
	}
	return c
}

// Subtitle shows a line under the title.
func (c *CardEl) Subtitle(text string) *CardEl { return c.under(html.Text(text)) }

// SubtitleOf is Subtitle with a text that changes.
func (c *CardEl) SubtitleOf(text reactive.Value[string]) *CardEl { return c.under(html.TextOf(text)) }

func (c *CardEl) under(text Component) *CardEl {
	c.band()
	c.lead.Add(html.Div(text).Class("sopro-card-subtitle"))
	return c
}

// Icon shows an icon, or an Avatar, before the title.
func (c *CardEl) Icon(icon Component) *CardEl {
	c.band().Prepend(html.Span(icon).Class("sopro-card-icon"))
	return c
}

// Actions shows components at the end of the header, such as buttons or a
// Badge.
func (c *CardEl) Actions(actions ...Component) *CardEl {
	c.band().Add(html.Div(actions...).Class("sopro-card-actions"))
	return c
}

// Footer shows a band under the content, on a background of its own.
func (c *CardEl) Footer(children ...Component) *CardEl {
	c.el.Add(html.Div(children...).Class("sopro-card-foot"))
	return c
}

// Flush takes away the padding of the content, so that a List or a table
// goes from edge to edge. The header and the footer keep theirs.
func (c *CardEl) Flush() *CardEl { c.Layout.Padding(0); return c }

// Gap puts the children one under the other with a space between them, in
// pixels.
func (c *CardEl) Gap(px int) *CardEl {
	c.Layout.Gap(px).Class("sopro-card--stack")
	return c
}

// GapOf is Gap with a step of the spacing scale.
func (c *CardEl) GapOf(s Space) *CardEl {
	c.Layout.GapOf(s).Class("sopro-card--stack")
	return c
}

// Collapsible gives the header, on viewports narrower than below, a button
// that shows and hides the rest, which starts hidden. From there on the card
// is open and has no button. The card needs a Title. Open says how it
// starts, and opens and closes it from outside.
func (c *CardEl) Collapsible(below Breakpoint) *CardEl {
	if c.open == nil {
		c.open = reactive.NewSignal(false)
	}
	open := c.open
	var narrow reactive.Value[bool]
	id := NewID("sopro-card")
	c.band().Add(html.Button(icons.ChevronDown()).Class("sopro-card-toggle").Attr("type", "button").
		Attr("aria-labelledby", id).
		OnClick(func() { open.Set(!open.Get()) }).
		Use(func(ctx *core.Context, n dom.Node) {
			reactive.NewEffect(ctx.Scope(), func() {
				n.SetAttr("aria-expanded", boolText(open.Get()))
				if narrow.Get() {
					n.RemoveAttr("hidden")
				} else {
					n.SetAttr("hidden", "")
				}
			}, open, narrow)
		}))
	c.lead.ID(id)
	c.el.Use(func(ctx *core.Context, n dom.Node) { // before the button, which is inside
		narrow = Below(ctx.Scope(), below)
		reactive.NewEffect(ctx.Scope(), func() {
			n.ToggleClass("sopro-card--closed", narrow.Get() && !open.Get())
		}, open, narrow)
	})
	return c
}

// Open binds whether a Collapsible card shows its content to a signal of the
// application: filters that start open and close when there is an answer.
// Call it before Collapsible.
//
//	ui.Card(filters).Title("Filters").Open(open).Collapsible(ui.MD)
func (c *CardEl) Open(open *reactive.Signal[bool]) *CardEl { c.open = open; return c }

// Href makes the whole card a link to an address of the application. visit
// is what a click calls, usually the Navigate of the router; with nil the
// browser follows the link and loads the page again. A click with Ctrl, or
// with another button, is left to the browser, which opens a new tab.
//
// Put nothing that can be pressed inside such a card.
//
//	ui.Card(ui.Text("12 orders")).Href("/orders", r.Navigate)
func (c *CardEl) Href(path string, visit func(path string)) *CardEl {
	linkTo(c.el.Class("sopro-card--press"), path, visit)
	return c
}

// OnClick makes the whole card a button, pressed by the pointer, Enter or
// Space. Use Href for what goes somewhere, and put nothing that can be
// pressed inside.
func (c *CardEl) OnClick(fn func()) *CardEl {
	var self dom.Node
	c.el.Class("sopro-card--press").Attr("role", "button").Attr("tabindex", "0").OnClick(fn).
		Use(func(_ *core.Context, n dom.Node) { self = n }).
		On("keydown", func(e dom.Event) {
			if e.TargetIs(self) && (e.Key() == "Enter" || e.Key() == " ") {
				e.PreventDefault()
				fn()
			}
		})
	return c
}

// linkTo makes el an <a> to an address of the application.
func linkTo(el *html.Element, path string, visit func(string)) {
	el.As("a").Attr("href", dom.Href(path))
	if visit != nil {
		el.On("click", func(e dom.Event) {
			if !e.Modified() {
				e.PreventDefault()
				visit(path)
			}
		})
	}
}

// ---- Values with their names ----

// KeyValue is one pair of KeyValues. Create it with KV.
type KeyValue struct {
	name  string
	value Component
}

// KV returns a name with its value, for KeyValues.
func KV(name string, value Component) KeyValue { return KeyValue{name, value} }

// KeyValuesEl is the result of KeyValues.
type KeyValuesEl struct{ el *html.Element }

// KeyValues shows the facts of a record, each a name and a value, one under
// the other. It only shows: to edit, use a Form.
//
//	ui.KeyValues(
//	    ui.KV("Status", ui.Badge("Active").Variant(ui.Success)),
//	    ui.KV("Limit", ui.Text("$450.00")),
//	).Columns(3)
func KeyValues(pairs ...KeyValue) *KeyValuesEl {
	el := html.El("dl").Class("sopro-kv")
	for _, p := range pairs {
		el.Add(html.Div(html.El("dt", html.Text(p.name)), html.El("dd", p.value)).Class("sopro-kv-pair"))
	}
	return &KeyValuesEl{el}
}

// Columns puts the pairs side by side, n in a line, with the name over the
// value. Where they do not fit there are fewer.
func (k *KeyValuesEl) Columns(n int) *KeyValuesEl {
	k.el.Class("sopro-kv--columns").Style("--kv", strconv.Itoa(max(n, 1)))
	return k
}

// Class adds CSS classes.
func (k *KeyValuesEl) Class(names ...string) *KeyValuesEl { k.el.Class(names...); return k }

// Attr sets an attribute.
func (k *KeyValuesEl) Attr(name, value string) *KeyValuesEl { k.el.Attr(name, value); return k }

// Element returns the underlying element, as an escape hatch.
func (k *KeyValuesEl) Element() *html.Element { return k.el }

// Mount implements Component.
//
//go:noinline
func (k *KeyValuesEl) Mount(ctx *core.Context) dom.Node { return k.el.Mount(ctx) }
