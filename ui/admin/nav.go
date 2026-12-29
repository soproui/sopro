package admin

import (
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

// navState is what a NavMenu or Breadcrumb shares with the links inside it.
type navState struct {
	current  reactive.Value[string]
	navigate func(href string)
}

var navKey = core.NewKey[*navState]("admin.nav")

// link builds an <a> that reports clicks to navigate instead of loading the
// page, unless the user asked for a new tab or window.
func link(st *navState, href string, children ...core.Component) *html.Element {
	a := html.A(children...).Attr("href", dom.Href(href))
	if st != nil && st.navigate != nil {
		a.On("click", func(e dom.Event) {
			if e.Modified() {
				return
			}
			e.PreventDefault()
			st.navigate(href)
		})
	}
	return a
}

// iconSlot shows the icon, or the first letter of the label when there is
// none, so an item stays recognizable in a collapsed sidebar. The letter is
// shown only there.
func iconSlot(icon core.Component, label string) core.Component {
	slot := html.Span().Class("sopro-nav-icon").Attr("aria-hidden", "true")
	if icon == nil {
		// The first letter stands for the icon in a collapsed menu.
		for _, r := range label {
			icon = html.Text(string(r))
			break
		}
		slot.Class("sopro-nav-icon--letter")
	}
	return slot.Add(icon)
}

// NavMenuEl is the result of NavMenu.
type NavMenuEl struct {
	items []core.Component
	state navState
	label string

	horizontal bool
	bottom     bool
	size       ui.Size
}

// NavMenu returns a navigation landmark holding NavItem and NavGroup
// components (or anything else).
func NavMenu(items ...core.Component) *NavMenuEl {
	return &NavMenuEl{items: items, label: ui.CurrentLocale().MainNavigation}
}

// Current marks as active the item whose href equals the value of path
// (aria-current="page") and the item whose href is a parent of it, such as
// /customers for /customers/3 (aria-current="true"). router.Router.Path
// provides the value.
func (m *NavMenuEl) Current(path reactive.Value[string]) *NavMenuEl {
	m.state.current = path
	return m
}

// OnNavigate makes the items call fn with their href instead of loading a
// new page. Without it they are plain links.
func (m *NavMenuEl) OnNavigate(fn func(href string)) *NavMenuEl {
	m.state.navigate = fn
	return m
}

// Label sets the accessible name of the landmark (default "Main").
func (m *NavMenuEl) Label(text string) *NavMenuEl { m.label = text; return m }

// Horizontal lays the items out in a row, for navigation placed in an app
// bar. It is meant for a flat list of NavItem; a NavGroup opens below its
// button and pushes the row down.
func (m *NavMenuEl) Horizontal() *NavMenuEl { m.horizontal = true; return m }

// Size makes the items taller, with a larger text (ui.Large), or shorter
// (ui.Small).
func (m *NavMenuEl) Size(s ui.Size) *NavMenuEl { m.size = s; return m }

// BottomNav returns the navigation of a phone: a bar at the bottom of the
// window, where the thumb is, with three to five NavItem or NavAction side
// by side, each with an icon over a short label. It is there only on
// viewports narrower than ui.MD, and the page leaves room for it. Current
// and OnNavigate are those of a NavMenu.
//
//	admin.BottomNav(
//		admin.NavItem("Orders", "/orders").Icon(icons.Cart()),
//		admin.NavAction("Menu", func() { drawer.Set(true) }).Icon(icons.Menu()),
//	).Current(r.Path()).OnNavigate(r.Navigate)
func BottomNav(items ...core.Component) *NavMenuEl {
	m := NavMenu(items...)
	m.bottom = true
	return m
}

// Mount implements core.Component.
//
//go:noinline
func (m *NavMenuEl) Mount(ctx *core.Context) dom.Node {
	nav := html.Nav(html.Ul(m.items...).Class("sopro-nav-list")).
		Class("sopro-nav").Attr("aria-label", m.label)
	if m.horizontal {
		nav.Class("sopro-nav--horizontal")
	}
	if m.bottom {
		nav.Class("sopro-bottom-nav")
	}
	if m.size != "" {
		nav.Class("sopro-nav--" + string(m.size))
	}
	return core.Provide(navKey, &m.state, nav).Mount(ctx)
}

// NavItemEl is the result of NavItem.
type NavItemEl struct {
	label, href string
	icon        core.Component
}

// NavItem returns a navigation link. Inside a NavMenu it follows the menu's
// Current and OnNavigate settings.
func NavItem(label, href string) *NavItemEl { return &NavItemEl{label: label, href: href} }

// Icon sets the icon shown before the label.
func (i *NavItemEl) Icon(icon core.Component) *NavItemEl { i.icon = icon; return i }

// Mount implements core.Component.
//
//go:noinline
func (i *NavItemEl) Mount(ctx *core.Context) dom.Node {
	st, _ := core.Use(ctx, navKey)
	a := link(st, i.href,
		iconSlot(i.icon, i.label),
		html.Span(html.Text(i.label)).Class("sopro-nav-label"),
	).Class("sopro-nav-item").Attr("title", i.label)
	if st != nil && st.current != nil {
		// "page" on the item for the current URL; "true" on the item whose
		// section contains it, e.g. /customers while at /customers/3.
		current := reactive.NewComputed(ctx.Scope(), func() string {
			switch path := st.current.Get(); {
			case path == i.href:
				return "page"
			case i.href != "/" && strings.HasPrefix(path, i.href+"/"):
				return "true"
			}
			return ""
		}, st.current)
		a.Use(func(ctx *core.Context, n dom.Node) {
			reactive.NewEffect(ctx.Scope(), func() {
				v := current.Get()
				n.ToggleClass("is-active", v != "")
				if v == "" {
					n.RemoveAttr("aria-current")
				} else {
					n.SetAttr("aria-current", v)
				}
			}, current)
		})
	}
	return html.Li(a).Mount(ctx)
}

// NavActionEl is the result of NavAction.
type NavActionEl struct {
	label string
	icon  core.Component
	do    func()
}

// NavAction returns an item of a NavMenu or BottomNav that does something
// instead of going somewhere, such as opening the whole menu.
func NavAction(label string, do func()) *NavActionEl { return &NavActionEl{label: label, do: do} }

// Icon sets the icon shown before the label.
func (a *NavActionEl) Icon(icon core.Component) *NavActionEl { a.icon = icon; return a }

// Mount implements core.Component.
//
//go:noinline
func (a *NavActionEl) Mount(ctx *core.Context) dom.Node {
	return html.Li(html.Button(
		iconSlot(a.icon, a.label),
		html.Span(html.Text(a.label)).Class("sopro-nav-label"),
	).Class("sopro-nav-item").Attr("type", "button").Attr("title", a.label).OnClick(a.do)).Mount(ctx)
}

// NavGroupEl is the result of NavGroup.
type NavGroupEl struct {
	label  string
	icon   core.Component
	items  []core.Component
	closed bool
	open   *reactive.Signal[bool]
}

// NavGroup returns a labelled, collapsible group of navigation items.
func NavGroup(label string, items ...core.Component) *NavGroupEl {
	return &NavGroupEl{label: label, items: items}
}

// Icon sets the icon shown before the label.
func (g *NavGroupEl) Icon(icon core.Component) *NavGroupEl { g.icon = icon; return g }

// Closed makes the group start collapsed.
func (g *NavGroupEl) Closed() *NavGroupEl { g.closed = true; return g }

// Open keeps whether the group is open in a signal of the application,
// which can then open it (the group of the current page, say) and remember
// what the user opened. The button of the group changes the signal.
func (g *NavGroupEl) Open(open *reactive.Signal[bool]) *NavGroupEl { g.open = open; return g }

// Mount implements core.Component. Whether the group is open is state of the
// mounted instance, unless Open gave it a signal.
//
//go:noinline
func (g *NavGroupEl) Mount(ctx *core.Context) dom.Node {
	open := g.open
	if open == nil {
		open = reactive.NewSignal(!g.closed)
	}
	expanded := reactive.NewComputed(ctx.Scope(), func() string {
		if open.Get() {
			return "true"
		}
		return "false"
	}, open)
	toggle := html.Button(
		iconSlot(g.icon, g.label),
		html.Span(html.Text(g.label)).Class("sopro-nav-label"),
		html.Span(icons.ChevronDown()).Class("sopro-nav-chevron").Attr("aria-hidden", "true"),
	).Class("sopro-nav-item", "sopro-nav-group").Attr("title", g.label).
		BindAttr("aria-expanded", expanded).
		OnClick(func() { open.Set(!open.Get()) })
	// The items are always there, not displayed while the group is closed: a
	// collapsed sidebar shows them beside it when the pointer or the focus
	// is on the group, whether it is open or not.
	closed := reactive.NewComputed(ctx.Scope(), func() bool { return !open.Get() }, open)
	return html.Li(
		toggle,
		html.Ul(g.items...).Class("sopro-nav-list", "sopro-nav-sub").Attr("data-label", g.label).
			BindClass("is-closed", closed),
	).Mount(ctx)
}

// CrumbEl is one step of a Breadcrumb.
type CrumbEl struct{ label, href string }

// Crumb returns a breadcrumb step. A step with no address ("") is shown as
// text: a level that has no page of its own.
func Crumb(label, href string) CrumbEl { return CrumbEl{label, href} }

// BreadcrumbEl is the result of Breadcrumb.
type BreadcrumbEl struct {
	crumbs []CrumbEl
	state  navState
	label  string
}

// Breadcrumb returns the trail of pages leading to the current one. The
// last step is the current page and is not a link.
func Breadcrumb(crumbs ...CrumbEl) *BreadcrumbEl {
	return &BreadcrumbEl{crumbs: crumbs, label: ui.CurrentLocale().Breadcrumb}
}

// OnNavigate makes the links call fn with their href instead of loading a
// new page.
func (b *BreadcrumbEl) OnNavigate(fn func(href string)) *BreadcrumbEl {
	b.state.navigate = fn
	return b
}

// Label sets the accessible name of the landmark (default "Breadcrumb").
func (b *BreadcrumbEl) Label(text string) *BreadcrumbEl { b.label = text; return b }

// Mount implements core.Component.
//
//go:noinline
func (b *BreadcrumbEl) Mount(ctx *core.Context) dom.Node {
	list := html.Ol().Class("sopro-breadcrumb-list")
	for i, c := range b.crumbs {
		if i == len(b.crumbs)-1 {
			list.Add(html.Li(html.Span(html.Text(c.label)).Attr("aria-current", "page")))
		} else if c.href == "" {
			list.Add(html.Li(html.Span(html.Text(c.label))))
		} else {
			list.Add(html.Li(link(&b.state, c.href, html.Text(c.label))))
		}
	}
	return html.Nav(list).Class("sopro-breadcrumb").Attr("aria-label", b.label).Mount(ctx)
}
