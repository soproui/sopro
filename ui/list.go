package ui

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
)

// ListEl is the result of List.
type ListEl struct{ el *html.Element }

// List shows records one under the other, each with up to two lines, an
// icon before them and actions after. Its children are ListItems, or a
// core.For that returns them.
//
//	ui.Card(ui.List(
//	    ui.ListItem("Ana Lima").Text("Finance").Leading(ui.Avatar("Ana Lima")).OnClick(open),
//	)).Flush()
//
// For columns that line up use a Table, and for thousands of rows a
// VirtualList.
func List(items ...Component) *ListEl {
	return &ListEl{html.Ul(items...).Class("sopro-list").Attr("role", "list")}
}

// Label names the list for assistive technology.
func (l *ListEl) Label(text string) *ListEl { return l.Attr("aria-label", text) }

// Class adds CSS classes.
func (l *ListEl) Class(names ...string) *ListEl { l.el.Class(names...); return l }

// Attr sets an attribute.
func (l *ListEl) Attr(name, value string) *ListEl { l.el.Attr(name, value); return l }

// Element returns the underlying element, as an escape hatch.
func (l *ListEl) Element() *html.Element { return l.el }

// Mount implements Component.
//
//go:noinline
func (l *ListEl) Mount(ctx *core.Context) dom.Node { return l.el.Mount(ctx) }

// ListItemEl is the result of ListItem.
type ListItemEl struct {
	el, face, body, head *html.Element
}

// ListItem returns an item of a List. On its own it only shows; OnClick or
// Href makes it something to press.
func ListItem(title string) *ListItemEl {
	head := html.Span(html.Span(html.Text(title)).Class("sopro-list-title"))
	body := html.Span(head).Class("sopro-list-body")
	face := html.Div(body).Class("sopro-list-face")
	return &ListItemEl{html.Li(face).Class("sopro-list-item"), face, body, head}
}

// Text shows a second line under the title.
func (i *ListItemEl) Text(text string) *ListItemEl { return i.second(html.Text(text)) }

// TextOf is Text with a value that changes.
func (i *ListItemEl) TextOf(text reactive.Value[string]) *ListItemEl {
	return i.second(html.TextOf(text))
}

// Beside shows components after the title, on its line: who it was done to,
// in Muted; a mark. They are part of what OnClick makes a button, so nothing
// in them can be pressed.
func (i *ListItemEl) Beside(c ...Component) *ListItemEl {
	i.head.Class("sopro-list-head").Add(c...)
	return i
}

// Under is Text with components: a second line where one part has a color,
// or follows a value of its own.
func (i *ListItemEl) Under(c ...Component) *ListItemEl {
	return i.second(Fragment(c...))
}

// End shows components at the end of the item and inside what is pressed: a
// time, a Badge, an arrow. Trailing is for what is pressed on its own.
func (i *ListItemEl) End(c ...Component) *ListItemEl {
	i.face.Add(html.Span(c...).Class("sopro-list-end"))
	return i
}

func (i *ListItemEl) second(text Component) *ListItemEl {
	i.body.Add(html.Span(text).Class("sopro-list-text"))
	return i
}

// Leading shows a component before the text: an icon, an Avatar.
func (i *ListItemEl) Leading(c Component) *ListItemEl {
	i.face.Prepend(html.Span(c).Class("sopro-list-leading"))
	return i
}

// Trailing shows components at the end: a Badge, a value, a button. They
// are beside what OnClick makes a button, and not inside it, so they can be
// pressed on their own.
func (i *ListItemEl) Trailing(c ...Component) *ListItemEl {
	i.el.Add(html.Span(c...).Class("sopro-list-trailing"))
	return i
}

// OnClick makes the text of the item a button.
func (i *ListItemEl) OnClick(fn func()) *ListItemEl {
	i.face.As("button").Attr("type", "button").OnClick(fn)
	return i
}

// Href makes the text of the item a link; see CardEl.Href.
func (i *ListItemEl) Href(path string, visit func(path string)) *ListItemEl {
	linkTo(i.face, path, visit)
	return i
}

// Selected marks the item while v is true, as the one whose detail is
// shown.
func (i *ListItemEl) Selected(v reactive.Value[bool]) *ListItemEl {
	i.face.BindAttrWhen("aria-current", "true", v)
	return i
}

// Disabled makes an item with OnClick refuse a press while v is true.
func (i *ListItemEl) Disabled(v reactive.Value[bool]) *ListItemEl {
	i.face.BindBoolProp("disabled", v)
	return i
}

// Class adds CSS classes.
func (i *ListItemEl) Class(names ...string) *ListItemEl { i.el.Class(names...); return i }

// Attr sets an attribute.
func (i *ListItemEl) Attr(name, value string) *ListItemEl { i.el.Attr(name, value); return i }

// Element returns the underlying element, as an escape hatch.
func (i *ListItemEl) Element() *html.Element { return i.el }

// Mount implements Component.
//
//go:noinline
func (i *ListItemEl) Mount(ctx *core.Context) dom.Node { return i.el.Mount(ctx) }
