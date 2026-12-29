// Package router is Sopro's client-side router. It maps the browser URL to
// components using the History API, entirely in Go.
//
// The server only has to answer every application path with index.html,
// which `sopro serve` does.
package router

import (
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/internal/num"
	"github.com/soproui/sopro/internal/urlenc"
	"github.com/soproui/sopro/reactive"
)

// Location is a URL inside the application.
type Location struct {
	Path  string // always starts with "/", no trailing slash except for the root
	Query string // raw query, without the leading "?"
}

// String returns the location as a URL.
func (l Location) String() string {
	if l.Query == "" {
		return l.Path
	}
	return l.Path + "?" + l.Query
}

// Parse splits a URL such as "/customers/3?tab=notes" into a Location.
func Parse(url string) Location {
	url, _, _ = strings.Cut(url, "#")
	path, query, _ := strings.Cut(url, "?")
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	if len(path) > 1 {
		path = strings.TrimRight(path, "/")
	}
	return Location{path, query}
}

// Params are the values a route receives: the named segments of its pattern
// and the query of the URL.
type Params struct {
	names, values []string
	query         string
}

// Get returns the value of the named path segment, or "".
func (p Params) Get(name string) string {
	for i, n := range p.names {
		if n == name {
			return p.values[i]
		}
	}
	return ""
}

// Int returns the named path segment as an integer and whether it is one.
// Prefer it to strconv.Atoi, which is costly under TinyGo.
func (p Params) Int(name string) (int, bool) { return num.Atoi(p.Get(name)) }

// Number returns the named path segment as an integer, or 0 when it is not
// one. It is for a segment the pattern says is a number, ":id(int)", which
// reaches the page only as one.
func (p Params) Number(name string) int {
	n, _ := num.Atoi(p.Get(name))
	return n
}

// Query returns the first value of a query parameter, or "".
func (p Params) Query(name string) string { return QueryValue(p.query, name) }

// QueryValue returns the first value of name in a raw query string.
func QueryValue(query, name string) string { return urlenc.Value(query, name) }

// Unescape decodes a URL path segment or query component: %XX sequences
// and, as browsers do in queries, "+" as a space. Malformed sequences are
// kept as they are.
func Unescape(s string) string { return urlenc.Unescape(s) }

// Escape encodes a string for use as a query component or path segment.
func Escape(s string) string { return urlenc.Escape(s) }

// RouteDef is one entry of a router: the result of Route, Redirect,
// NotFound or Layout.
type RouteDef struct {
	pattern  string
	segments []string
	render   func(Params) core.Component
	redirect string
	notFound bool
	// For a Layout: what goes around its routes, and the routes.
	around   func(Params, core.Component) core.Component
	children []RouteDef
	// layers are the layouts a route is inside, the outermost first. New
	// fills it in.
	layers []layer
	// remount are the parameters of the query the page is built again for.
	remount []string
}

// layer is one layout around a route.
type layer struct {
	id     int // which Layout it is, among the ones of the router
	params int // how many values of the route belong to the prefix of the layout
	render func(Params, core.Component) core.Component
}

// Route maps a path pattern to a page. A segment starting with ":" matches
// any single segment and is passed to render by name:
//
//	router.Route("/customers/:id", func(p router.Params) core.Component { ... })
//
// ":id(int)" matches only a whole number, so that /customers/new, or a
// link with a typo, does not reach the page of a customer: read it with
// p.Number("id"). A last segment starting with "*" matches the rest of the
// path, slashes included: "/files/*path".
func Route(pattern string, render func(Params) core.Component) RouteDef {
	return RouteDef{pattern: pattern, segments: split(pattern), render: render}
}

// RemountOn builds the page again when one of these parameters of the query
// changes, as it is when one of the path does. Without it a page stays
// mounted when only the query changes, and follows it with Router.Query.
//
//	router.Route("/dns", dnsPage).RemountOn("zone")
func (d RouteDef) RemountOn(names ...string) RouteDef {
	d.remount = append(append([]string(nil), d.remount...), names...)
	return d
}

// Redirect sends a path pattern to another URL, replacing the history entry.
func Redirect(pattern, to string) RouteDef {
	return RouteDef{pattern: pattern, segments: split(pattern), redirect: to}
}

// NotFound sets the page shown when no route matches. It receives the
// unmatched path as the parameter "path".
func NotFound(render func(Params) core.Component) RouteDef {
	return RouteDef{render: render, notFound: true}
}

// Layout puts routes inside a layout: around receives the component that
// shows the route of the moment, the outlet, and returns what goes around
// it, such as a title and a row of tabs.
//
//	router.Layout("/customers/:id(int)", customerShell,
//		router.Route("/", customerOverview),
//		router.Route("/orders", customerOrders),
//	)
//
// The patterns of the routes come after the prefix: "/orders" above is
// /customers/:id/orders. The layout stays mounted, with its state, while
// the user moves between its routes, and only the outlet changes; it is
// built again when a parameter of its prefix changes. It receives the
// parameters of the prefix, and each route receives all of them. Layouts
// can be inside layouts, and a prefix can be "" for routes that share a
// layout and no path.
func Layout(prefix string, around func(p Params, outlet core.Component) core.Component, routes ...RouteDef) RouteDef {
	return RouteDef{pattern: prefix, around: around, children: routes}
}

// flatten returns the routes with the ones inside layouts in their place,
// each with its whole pattern and the layouts around it.
func flatten(routes []RouteDef, prefix string, layers []layer, next *int) []RouteDef {
	var out []RouteDef
	for _, def := range routes {
		if def.around == nil {
			if !def.notFound || len(layers) > 0 {
				def.pattern = join(prefix, def.pattern)
				if def.notFound {
					// Inside a layout: whatever else is under its prefix.
					def.pattern, def.notFound = join(def.pattern, "*path"), false
				}
				def.segments = split(def.pattern)
			}
			def.layers = layers
			out = append(out, def)
			continue
		}
		*next++
		inner := join(prefix, def.pattern)
		params := 0
		for _, s := range split(inner) {
			if s[0] == ':' || s[0] == '*' {
				params++
			}
		}
		// A copy, so that two layouts side by side do not share one list.
		around := append(append([]layer(nil), layers...), layer{*next, params, def.around})
		out = append(out, flatten(def.children, inner, around, next)...)
	}
	return out
}

func join(prefix, pattern string) string {
	return "/" + strings.Trim(strings.Trim(prefix, "/")+"/"+strings.Trim(pattern, "/"), "/")
}

func split(path string) []string {
	path = strings.Trim(path, "/")
	if path == "" {
		return nil
	}
	return strings.Split(path, "/")
}

func (r *RouteDef) match(segments []string) ([]string, bool) {
	if r.notFound {
		return nil, false
	}
	rest := len(r.segments) > 0 && r.segments[len(r.segments)-1][0] == '*'
	if len(segments) != len(r.segments) && !(rest && len(segments) >= len(r.segments)-1) {
		return nil, false
	}
	var values []string
	for i, want := range r.segments {
		switch {
		case want[0] == '*' && i == len(r.segments)-1:
			var parts []string
			for _, s := range segments[i:] {
				parts = append(parts, urlenc.UnescapePath(s))
			}
			values = append(values, strings.Join(parts, "/"))
		case want[0] == ':':
			if strings.HasSuffix(want, "(int)") && !digits(segments[i]) {
				return nil, false
			}
			values = append(values, urlenc.UnescapePath(segments[i]))
		case want != segments[i]:
			return nil, false
		}
	}
	return values, true
}

// digits reports whether s is a whole number an int holds, whatever the
// compiler: under TinyGo an int has 32 bits.
func digits(s string) bool {
	if s == "" || len(s) > 10 || len(s) == 10 && s > "2147483647" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func (r *RouteDef) names() []string {
	var names []string
	for _, s := range r.segments {
		if s[0] == ':' || s[0] == '*' {
			names = append(names, strings.TrimSuffix(s[1:], "(int)"))
		}
	}
	return names
}

// Router holds the routes and the current location.
type Router struct {
	routes   []RouteDef
	guards   []func(to Location) string
	blockers []*func(to Location, proceed func()) bool
	// Set by the first Block, so that an application without one does not
	// ship the holding of navigations.
	hold     func(to Location, replace bool) bool
	pop      func()
	location *reactive.Signal[Location]
	path     *reactive.Computed[string]
	off      func()
}

// New returns a router for the given routes, positioned at the browser's
// current URL. Routes are tried in order. It listens to the back and forward
// buttons until Close is called.
func New(routes ...RouteDef) *Router {
	layouts := 0
	r := &Router{routes: flatten(routes, "", nil, &layouts)}
	r.location = reactive.NewSignal(Location{})
	r.path = reactive.NewComputed(nil, func() string { return r.location.Get().Path }, r.location)
	r.off = dom.OnPopState(func() {
		if r.pop != nil {
			r.pop()
		} else {
			r.sync()
		}
	})
	r.sync()
	return r
}

// Close stops listening to the browser history.
func (r *Router) Close() { r.off() }

// Guard adds a function consulted before every navigation, including the
// first one and the back button. It returns "" to allow the navigation or a
// URL to go to instead.
//
// Guards only decide what the interface shows. They are not access control:
// the server must authorize every request on its own.
func (r *Router) Guard(fn func(to Location) (redirect string)) {
	r.guards = append(r.guards, fn)
	r.sync()
}

// Location returns the current location as a reactive value.
func (r *Router) Location() reactive.Value[Location] { return r.location }

// Path returns the current path as a reactive value. It is what
// admin.NavMenu.Current expects.
func (r *Router) Path() reactive.Value[string] { return r.path }

// Navigate goes to url, adding a history entry. Going to the current URL
// does nothing.
func (r *Router) Navigate(url string) { r.go_(url, false) }

// Replace goes to url, replacing the current history entry.
func (r *Router) Replace(url string) { r.go_(url, true) }

func (r *Router) go_(url string, replace bool) {
	to, redirected := r.resolve(Parse(url))
	if to == r.location.Get() && !redirected {
		return
	}
	if r.hold != nil && r.hold(to, replace) {
		return
	}
	r.commit(to, replace)
}

func (r *Router) commit(to Location, replace bool) {
	if replace {
		dom.ReplaceState(to.String())
	} else {
		dom.PushState(to.String())
	}
	r.location.Set(to)
}

// Block adds a function asked before the application leaves the current
// location, by a link, Navigate or the back button. It returns false to let
// the navigation go, or true to hold it; proceed then completes it, now or
// later, for instance from the button of a dialog that asks about unsaved
// changes:
//
//	remove := r.Block(func(to router.Location, proceed func()) bool {
//	    if !form.Dirty().Get() {
//	        return false
//	    }
//	    leave = proceed
//	    asking.Set(true) // a ConfirmDialog whose confirmation calls leave
//	    return true
//	})
//
// Call remove when the page that added it goes away (ctx.OnCleanup). A
// navigation held after the back button is completed as a new history
// entry: the browser had already moved, and the address is put back.
// Closing the tab is not a navigation of the router; see ui.LeaveGuard.
func (r *Router) Block(fn func(to Location, proceed func()) (hold bool)) (remove func()) {
	entry := &fn
	r.blockers = append(r.blockers, entry)
	r.pop = r.popped
	r.hold = func(to Location, replace bool) bool {
		return r.held(to, func() { r.commit(to, replace) })
	}
	return func() {
		for i, b := range r.blockers {
			if b == entry {
				r.blockers = append(r.blockers[:i:i], r.blockers[i+1:]...)
				return
			}
		}
	}
}

// held asks the blockers about a navigation to to, one after the other: a
// blocker that lets it through hands it to the next one.
func (r *Router) held(to Location, proceed func()) bool { return r.heldFrom(0, to, proceed) }

func (r *Router) heldFrom(i int, to Location, proceed func()) bool {
	for ; i < len(r.blockers); i++ {
		next, done := i+1, false
		once := func() {
			if !done {
				done = true
				if !r.heldFrom(next, to, proceed) {
					proceed()
				}
			}
		}
		if (*r.blockers[i])(to, once) {
			return true
		}
	}
	return false
}

// popped handles the back and forward buttons.
func (r *Router) popped() {
	if len(r.blockers) > 0 {
		from := r.location.Get()
		shown := Location{Parse(dom.Path()).Path, dom.Search()}
		if to, _ := r.resolve(shown); to != from {
			// The browser has already moved. Only a navigation that is
			// held puts the address back, to go there again when it is
			// let through; one that nobody holds leaves the history as
			// the browser has it.
			back, through := false, false
			hold := r.held(to, func() {
				if back {
					r.commit(to, false)
				}
				through = true
			})
			if hold && !through {
				dom.PushState(from.String())
				back = true
				return
			}
		}
	}
	r.sync()
}

// sync adopts the URL the browser is showing.
func (r *Router) sync() {
	shown := Location{Parse(dom.Path()).Path, dom.Search()}
	to, _ := r.resolve(shown)
	if to != shown {
		dom.ReplaceState(to.String())
	}
	r.location.Set(to)
}

// resolve applies redirects and guards until the location settles.
func (r *Router) resolve(to Location) (Location, bool) {
	redirected := false
	for range 10 { // a redirect loop ends here instead of hanging the tab
		next := ""
		if route, _ := r.find(to.Path); route != nil && route.redirect != "" {
			next = route.redirect
		}
		for _, guard := range r.guards {
			if next != "" {
				break
			}
			next = guard(to)
		}
		if next == "" || Parse(next) == to {
			break
		}
		to, redirected = Parse(next), true
	}
	return to, redirected
}

func (r *Router) find(path string) (*RouteDef, []string) {
	segments := split(path)
	for i := range r.routes {
		if values, ok := r.routes[i].match(segments); ok {
			return &r.routes[i], values
		}
	}
	return nil, nil
}

// Outlet returns the component that shows the page for the current URL,
// inside the layouts of its route.
func (r *Router) Outlet() core.Component { return r.outlet(0) }

// outlet shows what is at one depth of the layouts: the layout of that
// depth, with the outlet of the next inside it, or the page. It is built
// again when what it shows changes, not when only the query does, nor, for
// a layout, when the user moves between its routes.
func (r *Router) outlet(depth int) core.Component {
	return core.Func(func(ctx *core.Context) core.Component {
		key := reactive.NewComputed(ctx.Scope(), func() string {
			at := r.location.Get()
			path := at.Path
			route, values := r.find(path)
			switch {
			case route == nil:
				return "\x00" + path // the page for what is not found says the path
			case depth < len(route.layers):
				l := route.layers[depth]
				return "\x01" + string(rune(l.id)) + "\x00" + strings.Join(values[:l.params], "\x00")
			}
			key := route.pattern + "\x00" + strings.Join(values, "\x00")
			for _, name := range route.remount {
				key += "\x00" + QueryValue(at.Query, name)
			}
			return key
		}, r.location)
		return core.Switch[string](key, func(string) core.Component {
			loc := r.location.Get()
			route, values := r.find(loc.Path)
			switch {
			case route != nil && depth < len(route.layers):
				l := route.layers[depth]
				return l.render(Params{route.names()[:l.params], values[:l.params], loc.Query}, r.outlet(depth+1))
			case route != nil && route.render != nil:
				return route.render(Params{route.names(), values, loc.Query})
			}
			for i := range r.routes {
				if r.routes[i].notFound {
					return r.routes[i].render(Params{[]string{"path"}, []string{loc.Path}, loc.Query})
				}
			}
			return nil
		})
	})
}

// Link returns an <a> that navigates through the router. A click with a
// modifier key or a non-primary button is left to the browser, so "open in
// new tab" keeps working.
func (r *Router) Link(href string, children ...core.Component) *html.Element {
	return html.A(children...).Attr("href", dom.Href(href)).On("click", func(e dom.Event) {
		if e.Modified() {
			return
		}
		e.PreventDefault()
		r.Navigate(href)
	})
}
