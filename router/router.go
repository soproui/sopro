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

// RouteDef is one entry of a router: the result of Route, Redirect or
// NotFound.
type RouteDef struct {
	pattern  string
	segments []string
	render   func(Params) core.Component
	redirect string
	notFound bool
}

// Route maps a path pattern to a page. A segment starting with ":" matches
// any single segment and is passed to render by name:
//
//	router.Route("/customers/:id", func(p router.Params) core.Component { ... })
func Route(pattern string, render func(Params) core.Component) RouteDef {
	return RouteDef{pattern: pattern, segments: split(pattern), render: render}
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

func split(path string) []string {
	path = strings.Trim(path, "/")
	if path == "" {
		return nil
	}
	return strings.Split(path, "/")
}

func (r *RouteDef) match(segments []string) ([]string, bool) {
	if r.notFound || len(segments) != len(r.segments) {
		return nil, false
	}
	var values []string
	for i, want := range r.segments {
		if strings.HasPrefix(want, ":") {
			values = append(values, Unescape(segments[i]))
		} else if want != segments[i] {
			return nil, false
		}
	}
	return values, true
}

func (r *RouteDef) names() []string {
	var names []string
	for _, s := range r.segments {
		if strings.HasPrefix(s, ":") {
			names = append(names, s[1:])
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
	key      *reactive.Computed[string]
	off      func()
}

// New returns a router for the given routes, positioned at the browser's
// current URL. Routes are tried in order. It listens to the back and forward
// buttons until Close is called.
func New(routes ...RouteDef) *Router {
	r := &Router{routes: routes}
	r.location = reactive.NewSignal(Location{})
	r.path = reactive.NewComputed(nil, func() string { return r.location.Get().Path }, r.location)
	// The outlet remounts when the matched route or its path parameters
	// change, not when only the query does.
	r.key = reactive.NewComputed(nil, func() string {
		route, values := r.find(r.location.Get().Path)
		if route == nil {
			return "\x00"
		}
		return route.pattern + "\x00" + strings.Join(values, "\x00")
	}, r.location)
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

// held asks the blockers about a navigation to to.
func (r *Router) held(to Location, proceed func()) bool {
	for _, b := range r.blockers {
		done := false
		once := func() {
			if !done {
				done = true
				proceed()
			}
		}
		if (*b)(to, once) {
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
			// The browser has already moved: put the address back, and
			// go there again if the navigation is let through.
			dom.PushState(from.String())
			if r.held(to, func() { r.commit(to, false) }) {
				return
			}
			r.commit(to, false)
			return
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

// Outlet returns the component that shows the page for the current URL.
func (r *Router) Outlet() core.Component {
	return core.Switch[string](r.key, func(string) core.Component {
		loc := r.location.Get()
		if route, values := r.find(loc.Path); route != nil && route.render != nil {
			return route.render(Params{route.names(), values, loc.Query})
		}
		for i := range r.routes {
			if r.routes[i].notFound {
				return r.routes[i].render(Params{[]string{"path"}, []string{loc.Path}, loc.Query})
			}
		}
		return nil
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
