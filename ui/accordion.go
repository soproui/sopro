package ui

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui/icons"
)

// AccordionItem is one section of an Accordion. Content is called when the
// section opens and what it returns is unmounted when it closes.
type AccordionItem struct {
	Title   string
	Content func() Component
	// Open makes the section start open.
	Open bool
	// Subtitle is a second line under the title.
	Subtitle string
	// Leading and Trailing are shown before the title and at the end of its
	// line, such as an icon and a Badge. They are inside the button, so they
	// cannot be pressed on their own.
	Leading, Trailing Component
}

// AccordionEl is the result of Accordion.
type AccordionEl struct {
	items   []AccordionItem
	single  bool
	level   int
	classes []string
}

// Accordion returns a stack of sections that open and close under their
// headings. Each heading is a button: Enter or Space toggles its section.
func Accordion(items ...AccordionItem) *AccordionEl {
	return &AccordionEl{items: items, level: 3}
}

// Single keeps at most one section open: opening one closes the others.
func (a *AccordionEl) Single() *AccordionEl { a.single = true; return a }

// Level sets the heading level of the section titles, 1 to 6 (default 3).
// Choose the one that follows the heading above the accordion.
func (a *AccordionEl) Level(n int) *AccordionEl {
	a.level = min(max(n, 1), 6)
	return a
}

// Class adds CSS classes to the container.
func (a *AccordionEl) Class(names ...string) *AccordionEl {
	a.classes = append(a.classes, names...)
	return a
}

// Mount implements Component.
//
//go:noinline
func (a *AccordionEl) Mount(ctx *core.Context) dom.Node {
	sc := ctx.Scope()
	prefix := NewID("sopro-accordion")
	open := make([]*reactive.Signal[bool], len(a.items))
	seen := false
	for i, item := range a.items {
		// With Single, only the first item marked open starts open.
		open[i] = reactive.NewSignal(item.Open && !(a.single && seen))
		seen = seen || item.Open
	}
	toggle := func(i int) {
		reactive.Batch(func() {
			opening := !open[i].Get()
			if a.single && opening {
				for _, o := range open {
					o.Set(false)
				}
			}
			open[i].Set(opening)
		})
	}

	root := html.Div().Class("sopro-accordion").Class(a.classes...)
	for i, item := range a.items {
		id := prefix + "-" + strconv.Itoa(i)
		expanded := reactive.NewComputed(sc, func() string {
			if open[i].Get() {
				return "true"
			}
			return "false"
		}, open[i])
		closed := reactive.NewComputed(sc, func() bool { return !open[i].Get() }, open[i])
		content := item.Content
		title := html.Span(html.Text(item.Title))
		if item.Subtitle != "" {
			title.Class("sopro-accordion-title").Add(html.Span(html.Text(item.Subtitle)).Class("sopro-accordion-subtitle"))
		}
		root.Add(html.Div(
			html.El("h"+strconv.Itoa(a.level),
				html.Button(
					slot(item.Leading, "sopro-accordion-leading"),
					title,
					slot(item.Trailing, "sopro-accordion-trailing"),
					html.Span(icons.ChevronDown()).Class("sopro-accordion-chevron"),
				).Class("sopro-accordion-trigger").ID(id).
					Attr("type", "button").Attr("aria-controls", id+"-panel").
					BindAttr("aria-expanded", expanded).
					OnClick(func() { toggle(i) }),
			).Class("sopro-accordion-heading"),
			html.Div(core.If(open[i], core.Func(func(*core.Context) core.Component {
				if content == nil {
					return nil
				}
				return content()
			}), nil)).Class("sopro-accordion-panel").ID(id+"-panel").
				Attr("role", "region").Attr("aria-labelledby", id).
				BindAttrWhen("hidden", "", closed),
		).Class("sopro-accordion-item").BindClass("is-open", open[i]))
	}
	return root.Mount(ctx)
}

// slot returns c in an element of its own, or nothing when there is no c.
func slot(c Component, class string) Component {
	if c == nil {
		return nil
	}
	return html.Span(c).Class(class)
}
