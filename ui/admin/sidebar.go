// Package admin provides independent building blocks for administrative
// interfaces: sidebar, app bar, navigation, user menu and notifications.
//
// The blocks do not form a fixed template. Each one is an ordinary component
// that can be placed in any container, and a shell is assembled with the
// same public HBox, VBox and Grid an application uses for everything else.
// The package needs the stylesheet in ui/admin/styles, which `sopro build`
// adds automatically to applications that import it.
package admin

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

// SidebarEl is the result of Sidebar.
type SidebarEl struct {
	children   []core.Component
	collapsed  reactive.Value[bool]
	drawer     *reactive.Signal[bool]
	right      bool
	width      ui.Length
	label      string
	onlyDrawer bool
	peek       bool
	remember   string
	dress      []func(*html.Element)
}

// Sidebar returns a vertical region for navigation. It accepts any children
// and scrolls on its own when they do not fit.
func Sidebar(children ...core.Component) *SidebarEl {
	return &SidebarEl{children: children, label: ui.CurrentLocale().Sidebar}
}

// Collapsed shows the sidebar in compact form, icons only, while v is true.
// Labels stay available to screen readers and as tooltips.
func (s *SidebarEl) Collapsed(v reactive.Value[bool]) *SidebarEl { s.collapsed = v; return s }

// MobileDrawer turns the sidebar into an off-canvas drawer on viewports
// narrower than ui.MD. It is shown, over a backdrop, while open is true.
// Opening moves focus into the drawer and makes the rest of the page inert;
// Escape or a click on the backdrop closes it and returns focus to where it
// was. A viewport that grows past ui.MD while the drawer is open closes it.
//
// On wider viewports the sidebar stays in the layout and open is ignored.
func (s *SidebarEl) MobileDrawer(open *reactive.Signal[bool]) *SidebarEl {
	s.drawer = open
	return s
}

// DrawerOnly removes the sidebar from the layout on viewports of ui.MD and
// wider, leaving only the mobile drawer. Use it with MobileDrawer when the
// wide layout has its navigation elsewhere, for instance in the app bar.
func (s *SidebarEl) DrawerOnly() *SidebarEl { s.onlyDrawer = true; return s }

// Right marks the sidebar as placed after the content, which moves its
// border and makes the mobile drawer slide in from the right. Where it sits
// is still decided by its position among its siblings.
func (s *SidebarEl) Right() *SidebarEl { s.right = true; return s }

// Width sets the expanded width (default 210px).
func (s *SidebarEl) Width(l ui.Length) *SidebarEl { s.width = l; return s }

// Class adds CSS classes to the sidebar.
func (s *SidebarEl) Class(names ...string) *SidebarEl {
	return s.with(func(el *html.Element) { el.Class(names...) })
}

// Attr sets an attribute of the sidebar.
func (s *SidebarEl) Attr(name, value string) *SidebarEl {
	return s.with(func(el *html.Element) { el.Attr(name, value) })
}

// Scheme gives the sidebar a color scheme of its own: ui.Dark keeps it dark
// beside a page that is light. With ui.SetThemes it has the colors of the
// theme of that scheme, and Theme changes some of them.
func (s *SidebarEl) Scheme(scheme ui.Scheme) *SidebarEl {
	return s.with(scheme.Apply)
}

// Theme gives the sidebar, and what is in it, a theme of its own. For the
// color of a brand under light text use it with Scheme:
//
//	admin.Sidebar(menu).Scheme(ui.Dark).Theme(ui.NewTheme().Background("#0b2545").Set("surface-hover", "#16365f"))
func (s *SidebarEl) Theme(t *ui.Theme) *SidebarEl { return s.with(t.Apply) }

func (s *SidebarEl) with(fn func(*html.Element)) *SidebarEl {
	s.dress = append(s.dress, fn)
	return s
}

// ExpandOnHover shows the whole of a collapsed sidebar while the pointer or
// the focus is in it, over the page, which does not move. It takes the place
// of the panels that show the items of each group.
func (s *SidebarEl) ExpandOnHover() *SidebarEl { s.peek = true; return s }

// Remember keeps in the storage of the browser, under this key, whether the
// sidebar is collapsed, and starts as it was left. It needs a Collapsed that
// is a signal.
func (s *SidebarEl) Remember(key string) *SidebarEl { s.remember = key; return s }

// Label sets the accessible name of the region (default "Sidebar").
func (s *SidebarEl) Label(text string) *SidebarEl { s.label = text; return s }

// Mount implements core.Component.
//
//go:noinline
func (s *SidebarEl) Mount(ctx *core.Context) dom.Node {
	aside := html.Aside(s.children...).Class("sopro-sidebar").Attr("aria-label", s.label)
	if s.right {
		aside.Class("sopro-sidebar--right")
	}
	if s.width != "" {
		aside.Style("--sopro-sidebar-width", string(s.width))
	}
	for _, fn := range s.dress {
		fn(aside)
	}
	if state, ok := s.collapsed.(*reactive.Signal[bool]); ok && s.remember != "" {
		if kept, ok := dom.StorageGet(s.remember); ok {
			state.Set(kept == "collapsed")
		}
		ctx.OnCleanup(state.Subscribe(func() {
			kept := "expanded"
			if state.Get() {
				kept = "collapsed"
			}
			dom.StorageSet(s.remember, kept)
		}))
	}
	switch {
	case s.collapsed != nil && s.peek:
		s.hover(ctx, aside)
	case s.collapsed != nil:
		aside.BindClass("is-collapsed", s.collapsed)
	}
	if s.drawer == nil {
		return aside.Mount(ctx)
	}

	open := s.drawer
	var node dom.Node
	isDrawer := func() bool { return open.Get() && ui.ViewportBelow(ui.MD) }
	if s.onlyDrawer {
		aside.Class("sopro-sidebar--drawer-only")
	}
	aside.Class("sopro-sidebar--drawer").BindClass("is-open", open).
		On("keydown", func(e dom.Event) {
			if !isDrawer() {
				return
			}
			switch e.Key() {
			case "Escape":
				open.Set(false)
			case "Tab":
				ui.TrapTab(e, node)
			}
		})
	backdrop := html.Div().Class("sopro-backdrop").BindClass("is-open", open).
		OnClick(func() { open.Set(false) })

	frag := dom.Fragment()
	shade := backdrop.Mount(ctx)
	frag.AppendChild(shade)
	node = aside.Mount(ctx)
	frag.AppendChild(node)

	// While shown as a drawer the sidebar is a modal dialog: focus moves in,
	// the rest of the page is inert, and both are undone when it closes.
	var returnTo dom.Node
	var release func()
	sync := func() {
		switch {
		case isDrawer() && release == nil:
			returnTo, _ = dom.ActiveElement()
			node.SetAttr("role", "dialog")
			node.SetAttr("aria-modal", "true")
			release = node.Isolate(shade)
			ui.FocusFirst(node)
		case !isDrawer() && release != nil:
			release()
			release = nil
			node.RemoveAttr("role")
			node.RemoveAttr("aria-modal")
			if returnTo.Valid() {
				returnTo.Focus()
			}
			returnTo = dom.Node{}
		}
	}
	first := true
	reactive.NewEffect(ctx.Scope(), func() {
		if first {
			// The nodes are not in the document yet; OnMount handles a
			// drawer that starts open.
			first = false
			return
		}
		sync()
	}, open)
	ctx.OnMount(sync)
	// Past the breakpoint the sidebar is part of the layout again: a drawer
	// left open would keep the page inert.
	ctx.OnCleanup(dom.OnMediaChange(ui.MediaBelow(ui.MD), func(below bool) {
		if !below && open.Get() {
			open.Set(false)
		}
		sync()
	}))
	ctx.OnCleanup(func() {
		if release != nil {
			release()
			release = nil
		}
	})
	return frag
}

// hover collapses the sidebar except while the pointer or the focus is in it.
func (s *SidebarEl) hover(ctx *core.Context, aside *html.Element) {
	sc := ctx.Scope()
	pointer, focus := reactive.NewSignal(false), reactive.NewSignal(false)
	var self html.Ref
	in := reactive.NewComputed(sc, func() bool { return pointer.Get() || focus.Get() }, pointer, focus)
	aside.Ref(&self).
		BindClass("is-collapsed", reactive.NewComputed(sc, func() bool { return s.collapsed.Get() && !in.Get() }, s.collapsed, in)).
		BindClass("is-peeking", reactive.NewComputed(sc, func() bool { return s.collapsed.Get() && in.Get() }, s.collapsed, in)).
		On("mouseenter", func(dom.Event) { pointer.Set(true) }).
		On("mouseleave", func(dom.Event) { pointer.Set(false) }).
		On("focusin", func(dom.Event) { focus.Set(true) }).
		On("focusout", func(dom.Event) {
			// The focus may be going to something else in the sidebar.
			dom.SetTimeout(0, func() {
				n, ok := self.Node()
				active, has := dom.ActiveElement()
				focus.Set(ok && has && n.Contains(active))
			})
		})
}

// ToggleSidebar returns a handler for a "toggle menu" button that does the
// right thing for the current viewport: it opens or closes the mobile drawer
// on narrow viewports and collapses or expands the sidebar on wider ones.
func ToggleSidebar(collapsed, drawer *reactive.Signal[bool]) func() {
	return func() {
		if ui.ViewportBelow(ui.MD) {
			drawer.Set(!drawer.Get())
		} else {
			collapsed.Set(!collapsed.Get())
		}
	}
}

// AppBarEl is the result of AppBar. It has every ui.Layout property.
type AppBarEl struct{ *ui.Layout }

// AppBar returns a horizontal bar that lays out any children in a row.
func AppBar(children ...core.Component) *AppBarEl {
	return &AppBarEl{ui.BoxAs("header", children...).Class("sopro-h", "sopro-appbar")}
}

// Sticky keeps the bar at the top of the viewport while the page scrolls.
func (a *AppBarEl) Sticky() *AppBarEl { a.Class("sopro-appbar--sticky"); return a }

// Busy shows a thin bar that moves along the edge of the app bar while v is
// true: the page is waiting for the server. It appears only after a moment,
// so that what is quick does not flash. Client.Busy says when the requests
// of a client are on their way.
//
//	admin.AppBar(children...).Busy(api.Busy())
func (a *AppBarEl) Busy(v reactive.Value[bool]) *AppBarEl {
	a.Element().Add(html.Div().Class("sopro-appbar-busy").Attr("role", "progressbar").
		Attr("aria-label", ui.CurrentLocale().Loading).
		Use(func(ctx *core.Context, n dom.Node) {
			reactive.NewEffect(ctx.Scope(), func() { n.SetBoolProp("hidden", !v.Get()) }, v)
		}))
	return a
}

// contentID is the id of the main region, the target of SkipLink.
const contentID = "sopro-main"

// Content returns the main content region of the page. A page must have
// only one. With Gap its children are stacked, that far from one another.
func Content(children ...core.Component) *ui.Layout {
	return ui.BoxAs("main", children...).Class("sopro-content").ID(contentID).Attr("tabindex", "-1")
}

// Footer returns a horizontal region for the end of the page or of the
// content column: version, links, status. It accepts any children.
func Footer(children ...core.Component) *ui.Layout {
	return ui.BoxAs("footer", children...).Class("sopro-h", "sopro-footer")
}

// PageHeaderEl is the result of PageHeader.
type PageHeaderEl struct {
	title, description string
	actions            []core.Component
}

// PageHeader returns the heading of a page: its title as the level-1
// heading and, at the other end, the actions that apply to the whole page.
// On narrow viewports the actions wrap below the title.
func PageHeader(title string, actions ...core.Component) *PageHeaderEl {
	return &PageHeaderEl{title: title, actions: actions}
}

// Description sets a line of supporting text shown under the title.
func (p *PageHeaderEl) Description(text string) *PageHeaderEl { p.description = text; return p }

// Mount implements core.Component.
//
//go:noinline
func (p *PageHeaderEl) Mount(ctx *core.Context) dom.Node {
	heading := html.Div(html.H1(html.Text(p.title)).Class("sopro-page-title")).Class("sopro-page-heading")
	if p.description != "" {
		heading.Add(html.P(html.Text(p.description)).Class("sopro-page-description"))
	}
	header := html.Div(heading).Class("sopro-page-header")
	if len(p.actions) > 0 {
		header.Add(html.Div(p.actions...).Class("sopro-page-actions"))
	}
	return header.Mount(ctx)
}

// SkipLink returns a link that moves keyboard focus straight to Content,
// past the navigation. It is invisible until it receives focus, so place it
// first in the page: it is then the first stop of the Tab key.
func SkipLink(label string) core.Component {
	return html.A(html.Text(label)).Class("sopro-skip-link").Attr("href", "#"+contentID).
		On("click", func(e dom.Event) {
			e.PreventDefault() // keep the URL, which belongs to the router
			if main, ok := dom.Query("#" + contentID); ok {
				main.Focus()
			}
		})
}
