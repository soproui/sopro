//go:build js && wasm

package dom

import (
	"math"
	"syscall/js"
)

var (
	document      = js.Global().Get("document")
	liveCallbacks int
)

// Node is a handle to a DOM node. The zero value is not a valid node.
type Node struct{ v js.Value }

// Valid reports whether the handle refers to a node.
func (n Node) Valid() bool { return n.v.Truthy() }

// Equal reports whether both handles refer to the same node.
func (n Node) Equal(o Node) bool { return n.v.Equal(o.v) }

// Body returns the document body.
func Body() Node { return Node{document.Get("body")} }

// Query returns the first element matching the CSS selector.
func Query(selector string) (Node, bool) {
	v := document.Call("querySelector", selector)
	return Node{v}, v.Truthy()
}

// El creates a detached element.
func El(tag string) Node { return Node{document.Call("createElement", tag)} }

// TextNode creates a detached text node.
func TextNode(text string) Node { return Node{document.Call("createTextNode", text)} }

// Comment creates a detached comment node. Dynamic regions use comments as
// position anchors.
func Comment(text string) Node { return Node{document.Call("createComment", text)} }

// Fragment creates an empty document fragment. Inserting a fragment moves its
// children into the target and leaves the fragment empty.
func Fragment() Node { return Node{document.Call("createDocumentFragment")} }

// IsFragment reports whether the node is a document fragment.
func (n Node) IsFragment() bool { return n.v.Get("nodeType").Int() == 11 }

// ChildNodes returns the node's children, in order.
func (n Node) ChildNodes() []Node {
	list := n.v.Get("childNodes")
	out := make([]Node, list.Length())
	for i := range out {
		out[i] = Node{list.Index(i)}
	}
	return out
}

// Parent returns the parent node, if any.
func (n Node) Parent() (Node, bool) {
	v := n.v.Get("parentNode")
	return Node{v}, v.Truthy()
}

// NextSibling returns the node that follows n under the same parent, if any.
func (n Node) NextSibling() (Node, bool) {
	v := n.v.Get("nextSibling")
	return Node{v}, v.Truthy()
}

// SetText sets the node's textContent. The string is always treated as text,
// never parsed as markup.
func (n Node) SetText(text string) { n.v.Set("textContent", text) }

// Text returns the text content of the node and its descendants.
func (n Node) Text() string { return n.v.Get("textContent").String() }

// SetAttr sets an HTML attribute.
func (n Node) SetAttr(name, value string) { n.v.Call("setAttribute", name, value) }

// Attr returns the value of an attribute, or "" when it is not set.
func (n Node) Attr(name string) string {
	if v := n.v.Call("getAttribute", name); v.Type() == js.TypeString {
		return v.String()
	}
	return ""
}

// RemoveAttr removes an HTML attribute.
func (n Node) RemoveAttr(name string) { n.v.Call("removeAttribute", name) }

// SetProp sets a string DOM property, such as an input's "value". Properties
// are distinct from attributes: the attribute is the initial value, the
// property is the live one.
func (n Node) SetProp(name, value string) { n.v.Set(name, value) }

// SetBoolProp sets a boolean DOM property, such as "checked" or "disabled".
func (n Node) SetBoolProp(name string, value bool) { n.v.Set(name, value) }

// Prop reads a string DOM property.
func (n Node) Prop(name string) string { return n.v.Get(name).String() }

// BoolProp reads a boolean DOM property.
func (n Node) BoolProp(name string) bool { return n.v.Get(name).Bool() }

// ToggleClass adds the class when on is true and removes it otherwise.
func (n Node) ToggleClass(name string, on bool) {
	n.v.Get("classList").Call("toggle", name, on)
}

// Style returns the value of an inline style property, or "" when the
// element does not set it itself.
func (n Node) Style(property string) string {
	return n.v.Get("style").Call("getPropertyValue", property).String()
}

// ComputedStyle returns the value a style property has on the element,
// wherever it comes from.
func (n Node) ComputedStyle(property string) string {
	return js.Global().Call("getComputedStyle", n.v).Call("getPropertyValue", property).String()
}

// SetStyle sets one inline style property. An empty value removes it.
// Custom properties (--name) are supported.
func (n Node) SetStyle(property, value string) {
	style := n.v.Get("style")
	if value == "" {
		style.Call("removeProperty", property)
		return
	}
	style.Call("setProperty", property, value)
}

// AppendChild adds child as the last child of n.
func (n Node) AppendChild(child Node) { n.v.Call("appendChild", child.v) }

// InsertBefore inserts child into n before ref. An invalid ref appends.
func (n Node) InsertBefore(child, ref Node) {
	if !ref.Valid() {
		n.v.Call("appendChild", child.v)
		return
	}
	n.v.Call("insertBefore", child.v, ref.v)
}

// Remove detaches the node from its parent. Detached nodes are left alone.
func (n Node) Remove() {
	if p := n.v.Get("parentNode"); p.Truthy() {
		p.Call("removeChild", n.v)
	}
}

// Focus moves keyboard focus to the element.
func (n Node) Focus() { n.v.Call("focus") }

// Event carries the minimum data handlers need from a DOM event.
type Event struct{ v js.Value }

// PreventDefault cancels the browser's default action for the event.
func (e Event) PreventDefault() { e.v.Call("preventDefault") }

// StopPropagation stops the event from reaching other listeners up the tree.
func (e Event) StopPropagation() { e.v.Call("stopPropagation") }

// Key returns the key of a keyboard event, such as "Enter" or "Escape".
func (e Event) Key() string { return e.v.Get("key").String() }

// Composing reports whether a keyboard event belongs to a text being
// composed, as Enter that accepts a word in Japanese does.
func (e Event) Composing() bool { return e.v.Get("isComposing").Truthy() }

// Value returns the current value of the event target (inputs, selects).
func (e Event) Value() string { return e.v.Get("target").Get("value").String() }

// InputType returns what an "input" event did to the text, such as
// "insertText" or "deleteContentBackward"; empty when the browser does not
// say.
func (e Event) InputType() string {
	if t := e.v.Get("inputType"); t.Type() == js.TypeString {
		return t.String()
	}
	return ""
}

// Caret returns the position of the text cursor in an input, in UTF-16
// units, or -1 when the control has none (a checkbox, an e-mail input).
func (n Node) Caret() int {
	if p := n.v.Get("selectionStart"); p.Type() == js.TypeNumber {
		return p.Int()
	}
	return -1
}

// SetCaret moves the text cursor of an input to pos.
func (n Node) SetCaret(pos int) { n.v.Call("setSelectionRange", pos, pos) }

// Checked returns the checked state of the event target (checkbox, radio).
func (e Event) Checked() bool { return e.v.Get("target").Get("checked").Bool() }

// On listens for an event and returns a function that removes the listener
// and releases the underlying JavaScript callback. The caller must invoke it
// on unmount (usually via Scope.OnCleanup); calling it twice is safe.
func (n Node) On(event string, handler func(Event)) (off func()) {
	cb := js.FuncOf(func(_ js.Value, args []js.Value) any {
		handler(Event{args[0]})
		return nil
	})
	n.v.Call("addEventListener", event, cb)
	liveCallbacks++
	released := false
	return func() {
		if released {
			return
		}
		released = true
		n.v.Call("removeEventListener", event, cb)
		cb.Release()
		liveCallbacks--
	}
}

// LiveCallbacks reports how many callbacks registered through this package
// have not been released. It exists to detect listener leaks.
func LiveCallbacks() int { return liveCallbacks }

// Root returns the document element (<html>).
func Root() Node { return Node{document.Get("documentElement")} }

// SVG creates a detached element in the SVG namespace.
func SVG(tag string) Node {
	return Node{document.Call("createElementNS", "http://www.w3.org/2000/svg", tag)}
}

// ActiveElement returns the element that has keyboard focus, if any.
func ActiveElement() (Node, bool) {
	v := document.Get("activeElement")
	return Node{v}, v.Truthy()
}

// Contains reports whether o is n or a descendant of n.
func (n Node) Contains(o Node) bool { return n.v.Call("contains", o.v).Bool() }

const focusable = `a[href],button:not([disabled]),input:not([disabled]),select:not([disabled]),textarea:not([disabled]),[tabindex]:not([tabindex="-1"])`

// Focusables returns the descendants that can receive keyboard focus, in
// document order. Elements that are hidden, disabled through a fieldset or
// inside an inert subtree are left out.
func (n Node) Focusables() []Node { return n.reachable(focusable) }

// ByRole returns the descendants with the given ARIA role that the user can
// reach, in document order. Unlike Focusables it includes elements with
// tabindex="-1", which is how composite widgets keep one tab stop.
func (n Node) ByRole(role string) []Node { return n.reachable(`[role="` + role + `"]`) }

func (n Node) reachable(selector string) []Node {
	var list js.Value
	if helper := js.Global().Get("soproDom"); helper.Truthy() {
		list = helper.Call("reachable", n.v, selector)
	} else {
		list = n.v.Call("querySelectorAll", selector)
	}
	out := make([]Node, list.Length())
	for i := range out {
		out[i] = Node{list.Index(i)}
	}
	return out
}

// Isolate makes everything in the document outside n inert, so that neither
// focus nor assistive technology can reach it, and returns the function
// that undoes it. keep, when valid, is left usable too: a backdrop that
// closes the overlay on click, for example.
func (n Node) Isolate(keep Node) (release func()) {
	helper := js.Global().Get("soproDom")
	if !helper.Truthy() {
		return func() {}
	}
	keepValue := js.Null()
	if keep.Valid() {
		keepValue = keep.v
	}
	undo := helper.Call("isolate", n.v, keepValue)
	return func() {
		if undo.Truthy() {
			undo.Invoke()
			undo = js.Undefined()
		}
	}
}

// Reveal scrolls n into view inside its scrolling ancestor, moving as
// little as possible.
func (n Node) Reveal() {
	if helper := js.Global().Get("soproDom"); helper.Truthy() {
		helper.Call("reveal", n.v)
	}
}

// Point returns where the pointer was for a mouse, touch or pen event, in
// pixels from the corner of the viewport.
func (e Event) Point() (x, y int) {
	return e.v.Get("clientX").Int(), e.v.Get("clientY").Int()
}

// ScrollTop returns how far the element is scrolled down, in whole pixels.
func (n Node) ScrollTop() int { return n.v.Get("scrollTop").Int() }

// ScrollEnd returns how many pixels of the element's content are below
// what it shows: 0 at the end, and 0 for content that fits.
func (n Node) ScrollEnd() int {
	return n.v.Get("scrollHeight").Int() - n.v.Get("scrollTop").Int() - n.v.Get("clientHeight").Int()
}

// ScrollIntoView scrolls what holds the element so that its start is in
// view.
func (n Node) ScrollIntoView() { n.v.Call("scrollIntoView") }

// SetScrollTop scrolls the element so that px pixels are above what it
// shows.
func (n Node) SetScrollTop(px int) { n.v.Set("scrollTop", px) }

// Extent returns the width and the height of the room inside the element,
// within its border, in whole pixels.
func (n Node) Extent() (width, height int) {
	return n.v.Get("clientWidth").Int(), n.v.Get("clientHeight").Int()
}

// Box returns where the element is in the viewport and its size with its
// borders, in whole pixels.
func (n Node) Box() (left, top, width, height int) {
	r := n.v.Call("getBoundingClientRect")
	return r.Get("left").Int(), r.Get("top").Int(), r.Get("width").Int(), r.Get("height").Int()
}

// RTL reports whether the element is laid out from right to left.
func (n Node) RTL() bool {
	return js.Global().Call("getComputedStyle", n.v).Get("direction").String() == "rtl"
}

// Overflow reports whether the element, which scrolls sideways, hides part
// of its content before and after what it shows.
func (n Node) Overflow() (before, after bool) {
	at := n.v.Get("scrollLeft").Float()
	if at < 0 { // right to left
		at = -at
	}
	hidden := n.v.Get("scrollWidth").Float() - n.v.Get("clientWidth").Float()
	return at > 1, at < hidden-1
}

// ScrollPage scrolls the element sideways by most of its width: forward
// when dir is positive, back when it is negative.
func (n Node) ScrollPage(dir int) {
	// An int on purpose: a float64 passed to JavaScript anywhere makes
	// TinyGo keep the code that converts one in every application.
	by := n.v.Get("clientWidth").Int() * 4 / 5 * dir
	if n.RTL() {
		by = -by
	}
	n.v.Call("scrollBy", by, 0)
}

// OnResize calls handler whenever the box of the element changes size. The
// returned function stops it.
func (n Node) OnResize(handler func()) (off func()) {
	class := js.Global().Get("ResizeObserver")
	if !class.Truthy() {
		return func() {}
	}
	cb := js.FuncOf(func(js.Value, []js.Value) any {
		handler()
		return nil
	})
	observer := class.New(cb)
	observer.Call("observe", n.v)
	liveCallbacks++
	released := false
	return func() {
		if released {
			return
		}
		released = true
		observer.Call("disconnect")
		cb.Release()
		liveCallbacks--
	}
}

// TrackPins keeps the pinned columns of a <table> at the right offsets as
// its columns change width: for each header cell with data-pin="start" or
// "end" it sets --sopro-pin-<index> on the table to the width of the pinned
// columns before it. The returned function stops following.
func (n Node) TrackPins() (release func()) {
	helper := js.Global().Get("soproDom")
	if !helper.Truthy() {
		return func() {}
	}
	undo := helper.Call("pins", n.v)
	return func() {
		if undo.Truthy() {
			undo.Invoke()
			undo = js.Undefined()
		}
	}
}

// AnchorTo shows n, which must have the attribute popover="manual", next to
// anchor and keeps it there while the page scrolls or resizes. placement is
// a side, "top", "bottom", "start" or "end", which centers n on that side of
// the anchor, or a side and an edge of the anchor to line n up with, such
// as "bottom-start" for a menu under its button and "end-start" for a menu
// beside its item. The other side and the other edge are used when there
// is no room. The attribute data-gap of n is the distance between the two,
// in pixels (6 without it), and data-shift moves n past the edge it is
// lined up with. The returned function hides n and stops
// following.
func (n Node) AnchorTo(anchor Node, placement string) (release func()) {
	return n.anchor(placement, anchor.v, 0, 0)
}

// AnchorAt is AnchorTo for a point of the viewport in place of an element,
// as for a menu opened where the user clicked.
func (n Node) AnchorAt(x, y int, placement string) (release func()) {
	return n.anchor(placement, js.Null(), x, y)
}

func (n Node) anchor(placement string, anchor js.Value, x, y int) (release func()) {
	undo := js.Global().Call("soproAnchor", anchor, n.v, placement, x, y)
	return func() {
		if undo.Truthy() {
			undo.Invoke()
			undo = js.Undefined()
		}
	}
}

// ShowModal opens a <dialog> element as a modal: the browser moves focus
// into it, makes the rest of the page inert and closes it on Escape. The
// element must be attached to the document.
func (n Node) ShowModal() {
	if !n.v.Get("open").Bool() {
		n.v.Call("showModal")
	}
}

// Raise shows n, which must have the attribute popover="manual", over
// everything else in the page, a dialog that is open included.
func (n Node) Raise() { js.Global().Call("soproRaise", n.v) }

// CloseDialog closes a <dialog> element; the browser returns focus to the
// element that had it before and fires a "close" event.
func (n Node) CloseDialog() {
	if n.v.Get("open").Bool() {
		n.v.Call("close")
	}
}

// Today returns the current date in the user's time zone.
func Today() (year, month, day int) {
	now := js.Global().Get("Date").New()
	return now.Call("getFullYear").Int(), now.Call("getMonth").Int() + 1, now.Call("getDate").Int()
}

// Now returns the current moment, in seconds since 1970. It costs nothing;
// package time, for the same number, weighs on the application.
func Now() (unix int64) { return int64(js.Global().Get("Date").Call("now").Float() / 1000) }

// LocalTime returns the date and the time of a moment, in seconds since
// 1970, where the user is.
func LocalTime(unix int64) (year, month, day, hour, minute, second int) {
	t := js.Global().Get("Date").New(float64(unix) * 1000)
	return t.Call("getFullYear").Int(), t.Call("getMonth").Int() + 1, t.Call("getDate").Int(),
		t.Call("getHours").Int(), t.Call("getMinutes").Int(), t.Call("getSeconds").Int()
}

// ParseTime reads a date or a time as servers write them in JSON, such as
// "2026-03-01T14:30:00Z", and returns the moment in seconds since 1970. A
// text without a time zone is a time where the user is.
func ParseTime(text string) (unix int64, ok bool) {
	ms := js.Global().Get("Date").Call("parse", isoTime(text)).Float()
	if ms != ms {
		return 0, false
	}
	return int64(math.Floor(ms / 1000)), true
}

// Cookie returns the value of a cookie the page may read, with its percent
// encoding undone, such as the token a server wants back in a header. A
// cookie marked HttpOnly is not visible to the page.
func Cookie(name string) (value string, ok bool) {
	return cookieIn(js.Global().Get("document").Get("cookie").String(), name)
}

// MatchMedia reports whether the media query matches right now. Use it for
// one-off decisions in event handlers; responsive layout belongs in CSS.
func MatchMedia(query string) bool {
	return js.Global().Call("matchMedia", query).Get("matches").Bool()
}

// OnMediaChange calls handler whenever the media query starts or stops
// matching. The returned function removes the listener.
func OnMediaChange(query string, handler func(matches bool)) (off func()) {
	return Node{js.Global().Call("matchMedia", query)}.On("change", func(e Event) {
		handler(e.v.Get("matches").Bool())
	})
}

// Touch reports whether a pointer event came from a finger on a touch
// screen, and not from a mouse or a pen.
func (e Event) Touch() bool { return e.v.Get("pointerType").String() == "touch" }

// CtrlKey reports whether Ctrl was held during a keyboard or mouse event.
func (e Event) CtrlKey() bool { return e.v.Get("ctrlKey").Bool() }

// MetaKey reports whether the Command key of an Apple keyboard, or the
// Windows key, was held during a keyboard or mouse event.
func (e Event) MetaKey() bool { return e.v.Get("metaKey").Bool() }

// Editable reports whether the event happened where the user types text:
// a field, a text area, a select or an element with contenteditable.
func (e Event) Editable() bool {
	target := e.v.Get("target")
	switch target.Get("tagName").String() {
	case "INPUT", "TEXTAREA", "SELECT":
		return true
	}
	return target.Get("isContentEditable").Truthy()
}

// OnControl reports whether the event happened on, or inside, something the
// user presses or types in: a link, a button, a field or its label. Who
// makes a whole row or card answer a click uses it to leave those alone.
func (e Event) OnControl() bool {
	target := e.v.Get("target")
	return target.Get("closest").Truthy() && target.Call("closest",
		"a,button,input,select,textarea,label,summary,[role=button],[role=menu],[contenteditable]").Truthy()
}

// TextSelected reports whether some text of the page is selected: a click
// that ends a selection is not one that presses.
func TextSelected() bool {
	s := js.Global().Call("getSelection")
	return s.Truthy() && !s.Get("isCollapsed").Bool()
}

// Apple reports whether the device is a Mac, an iPhone or an iPad, where
// the shortcuts of applications use Command instead of Ctrl.
func Apple() bool {
	platform := js.Global().Get("navigator").Get("platform").String()
	return len(platform) >= 3 && (platform[:3] == "Mac" || platform[:2] == "iP")
}

// Languages returns the languages the user asked the browser for, the one
// they prefer first, as tags such as "pt-BR" and "en".
func Languages() []string {
	nav := js.Global().Get("navigator")
	list := nav.Get("languages")
	var out []string
	if list.Truthy() {
		for i := 0; i < list.Length(); i++ {
			out = append(out, list.Index(i).String())
		}
	}
	if len(out) == 0 {
		if one := nav.Get("language"); one.Type() == js.TypeString {
			out = append(out, one.String())
		}
	}
	return out
}

// AltKey reports whether Alt was held during a keyboard or mouse event.
func (e Event) AltKey() bool { return e.v.Get("altKey").Bool() }

// ShiftKey reports whether Shift was held during a keyboard or mouse event.
func (e Event) ShiftKey() bool { return e.v.Get("shiftKey").Bool() }

// TargetIs reports whether the event was dispatched on n itself.
func (e Event) TargetIs(n Node) bool { return e.v.Get("target").Equal(n.v) }

// TargetWithin reports whether the event was dispatched on n or inside it.
func (e Event) TargetWithin(n Node) bool {
	return n.v.Call("contains", e.v.Get("target")).Bool()
}

// Modified reports whether the event carries a modifier key or a non-primary
// mouse button. Link handlers use it to leave "open in new tab" to the
// browser.
func (e Event) Modified() bool {
	return e.v.Get("ctrlKey").Truthy() || e.v.Get("metaKey").Truthy() ||
		e.v.Get("shiftKey").Truthy() || e.v.Get("altKey").Truthy() ||
		e.v.Get("button").Truthy()
}

// base is the path the application is served from, without a trailing
// slash: "" at the root of a site, "/docs" under /docs/. `sopro build -base`
// records it in index.html.
var base = func() string {
	b := js.Global().Get("document").Get("documentElement").Call("getAttribute", "data-sopro-base")
	if !b.Truthy() {
		return ""
	}
	s := b.String()
	for len(s) > 0 && s[len(s)-1] == '/' {
		s = s[:len(s)-1]
	}
	return s
}()

// hashRoutes is whether the address of a page of the application is kept
// after a "#", as `sopro build -routes hash` records in index.html: for a
// host that answers only for the files it has.
var hashRoutes = js.Global().Get("document").Get("documentElement").Call("getAttribute", "data-sopro-routes").Equal(js.ValueOf("hash"))

// hashURL returns what is after the "#" of the address: the URL of the page
// of the application, in hash mode.
func hashURL() string {
	h := js.Global().Get("location").Get("hash").String()
	if len(h) > 0 && h[0] == '#' {
		h = h[1:]
	}
	return h
}

// Base returns the path the application is served from, without a trailing
// slash, or "" when it is served from the root of its site. Path, PushState
// and ReplaceState already account for it; use Href for the href of a link.
func Base() string { return base }

// Href returns the address to put in a link to a path of the application:
// the path after the base. Other URLs are returned unchanged.
//
// In hash mode the address of a page goes after a "#"; a file of the
// directory static is addressed as before.
func Href(path string) string {
	if hashRoutes && isPage(path) {
		return "#" + path
	}
	return withBase(path)
}

// isPage reports whether a path is one of a page of the application, and
// not of a file in its directory static or a URL of somewhere else.
func isPage(path string) bool {
	return len(path) > 0 && path[0] == '/' && !(len(path) > 1 && path[1] == '/') &&
		!(len(path) >= 8 && path[:8] == "/static/")
}

func withBase(url string) string {
	if base == "" || len(url) == 0 || url[0] != '/' || (len(url) > 1 && url[1] == '/') {
		return url
	}
	return base + url
}

func withoutBase(path string) string {
	if base != "" && len(path) >= len(base) && path[:len(base)] == base &&
		(len(path) == len(base) || path[len(base)] == '/') {
		path = path[len(base):]
	}
	if path == "" {
		return "/"
	}
	return path
}

// Path returns the path of the current URL inside the application, such as
// "/customers/3": the base the application is served from is left out.
func Path() string {
	if hashRoutes {
		h := hashURL()
		for i := 0; i < len(h); i++ {
			if h[i] == '?' {
				h = h[:i]
				break
			}
		}
		if h == "" || h[0] != '/' {
			return "/"
		}
		return h
	}
	return withoutBase(js.Global().Get("location").Get("pathname").String())
}

// Search returns the query of the current URL without the leading "?".
func Search() string {
	if hashRoutes {
		h := hashURL()
		for i := 0; i < len(h); i++ {
			if h[i] == '?' {
				return h[i+1:]
			}
		}
		return ""
	}
	s := js.Global().Get("location").Get("search").String()
	if len(s) > 0 && s[0] == '?' {
		return s[1:]
	}
	return s
}

// Anchor returns what is after the "#" of the current URL: the place
// inside the page that a link pointed at. In hash mode, where the "#" holds
// the address of the page, there is none.
func Anchor() string {
	if hashRoutes {
		return ""
	}
	return hashURL()
}

// PushState adds a history entry for url without loading a page. A browser
// may refuse: Safari does after a hundred changes in thirty seconds. The
// address then stays as it was, and the application goes on.
func PushState(url string) { setHistory("pushState", url) }

// ReplaceState replaces the current history entry with url. See PushState
// for when the browser refuses.
func ReplaceState(url string) { setHistory("replaceState", url) }

func setHistory(method, url string) {
	url = Href(url)
	// The bridge catches the refusal, which would otherwise stop the program.
	if helper := js.Global().Get("soproHistory"); helper.Truthy() {
		helper.Invoke(method, url)
		return
	}
	js.Global().Get("history").Call(method, js.Null(), "", url)
}

// OnPopState calls handler when the user moves through the history (back and
// forward buttons). The returned function removes the listener.
func OnPopState(handler func()) (off func()) {
	return Node{js.Global()}.On("popstate", func(Event) { handler() })
}

// Online reports what the browser knows of the network: false means there
// is none, true only that there may be one. A network without a way out, or
// a server that is down, still reads true.
func Online() bool { return js.Global().Get("navigator").Get("onLine").Bool() }

// OnOnline calls handler when what Online reports changes. The returned
// function removes the listeners.
func OnOnline(handler func(online bool)) (off func()) {
	window := Node{js.Global()}
	on := window.On("online", func(Event) { handler(true) })
	gone := window.On("offline", func(Event) { handler(false) })
	return func() { on(); gone() }
}

// Reload loads the page again, as the reload button of the browser does.
func Reload() { js.Global().Get("location").Call("reload") }

// PWA connects the application to what the page knows about being
// installed and about its versions, for package pwa. notify is called with
// each thing that happens, and with what happened before the call; the
// function returned asks for something: "install", "apply" or "check".
func PWA(notify func(kind string, a, b int, text string)) (send func(command string)) {
	liveCallbacks++
	ask := js.Global().Call("soproPWA", js.FuncOf(func(_ js.Value, args []js.Value) any {
		notify(args[0].String(), args[1].Int(), args[2].Int(), args[3].String())
		return nil
	}))
	return func(command string) { ask.Invoke(command) }
}

// Hidden reports whether the page is out of sight: in a tab that is not
// the chosen one, or in a window that is minimized.
func Hidden() bool { return js.Global().Get("document").Get("hidden").Truthy() }

// OnBeforeUnload calls ask when the page is about to be closed, reloaded or
// taken to another site. While ask returns true the browser asks the user
// to confirm, in its own words: no page can set that text.
func OnBeforeUnload(ask func() bool) (off func()) {
	return Node{js.Global()}.On("beforeunload", func(e Event) {
		if ask() {
			e.PreventDefault()
			e.v.Set("returnValue", "") // what older engines look at
		}
	})
}

// SetTimeout calls fn once after ms milliseconds, unless the returned
// function is called first.
func SetTimeout(ms int, fn func()) (cancel func()) {
	done := false
	var cb js.Func
	cb = js.FuncOf(func(js.Value, []js.Value) any {
		if !done {
			done = true
			cb.Release()
			liveCallbacks--
			fn()
		}
		return nil
	})
	liveCallbacks++
	id := js.Global().Call("setTimeout", cb, ms)
	return func() {
		if !done {
			done = true
			js.Global().Call("clearTimeout", id)
			cb.Release()
			liveCallbacks--
		}
	}
}

var pendingFetches int

// PendingFetches reports how many requests started by Fetch have neither
// completed nor been aborted.
func PendingFetches() int { return pendingFetches }

// Fetch sends an HTTP request with the browser's fetch and calls done once
// with the response or an error. It never blocks. Cookies are sent to the
// same origin only.
//
// The returned function aborts the request; after an abort, done is not
// called.
func Fetch(req Request, done func(Response, error)) (abort func()) {
	if req.WantHeaders {
		answer := done
		done = func(res Response, err error) {
			if err == nil {
				res.Headers = pairs(lastHeaders)
			}
			answer(res, err)
		}
	}
	return ask(done, func(answer js.Func) js.Value {
		return js.Global().Call("soproFetch", req.URL, fetchOptions(req), answer)
	})
}

// Events opens a stream of server-sent events and calls on for what happens
// to it, in order: "open"; "event" with the name, the data and the ID;
// "retry" with the milliseconds the server asks to wait before trying again;
// and, once, "end" with the status, the body of an answer that is not a
// stream, and what went wrong. It does not connect again: package client
// does. After close, on is never called.
func Events(req Request, on func(kind, a, b, c string)) (close func()) {
	var tell js.Func
	over := false
	end := func() {
		over = true
		pendingFetches--
		tell.Release()
	}
	tell = js.FuncOf(func(_ js.Value, args []js.Value) any {
		kind := args[0].String()
		if kind == "end" {
			end()
		}
		on(kind, args[1].String(), args[2].String(), args[3].String())
		return nil
	})
	pendingFetches++
	stop := js.Global().Call("soproEvents", req.URL, fetchOptions(req), tell)
	return func() {
		if !over {
			stop.Invoke()
			end()
		}
	}
}

// Save sends a request as Fetch does and gives the answer to the user as a
// file called name, through the browser's own downloads. The body of the
// response is empty then; an answer outside 2xx is not saved and comes with
// its body, which is how an API says what went wrong.
//
// The whole file goes through the memory of the page.
func Save(req Request, name string, done func(Response, error)) (abort func()) {
	return ask(done, func(answer js.Func) js.Value {
		return js.Global().Call("soproSave", req.URL, fetchOptions(req), name, answer)
	})
}

// SendFile sends a file as a form (multipart/form-data): the pairs of
// fields first, then the file in the field called name. progress is called
// as the browser sends it, with the bytes that have gone and the total;
// done once at the end, as in Fetch. The body of req is not used.
func SendFile(req Request, fields [][2]string, name string, file File, progress func(sent, total int64), done func(Response, error)) (abort func()) {
	global := js.Global()
	method := req.Method
	if method == "" {
		method = "POST"
	}
	headers := global.Get("Object").New()
	for _, h := range req.Headers {
		headers.Set(h[0], h[1])
	}
	form := global.Get("Object").New()
	for _, f := range fields {
		form.Set(f[0], f[1])
	}
	report := js.FuncOf(func(_ js.Value, args []js.Value) any {
		progress(int64(args[0].Float()), int64(args[1].Float()))
		return nil
	})
	return ask(done, func(answer js.Func) js.Value {
		return global.Call("soproUpload", method, req.URL, headers, form, name, file.v, report, answer)
	}, report)
}

func fetchOptions(req Request) js.Value {
	global := js.Global()
	opts := global.Get("Object").New()
	if req.Method != "" {
		opts.Set("method", req.Method)
	}
	if len(req.Headers) > 0 {
		headers := global.Get("Object").New()
		for _, h := range req.Headers {
			headers.Set(h[0], h[1])
		}
		opts.Set("headers", headers)
	}
	if req.Body != "" {
		opts.Set("body", req.Body)
	}
	if req.NoStore {
		opts.Set("cache", "no-store")
	}
	return opts
}

// ask has the bridge make a request. The bridge calls back once, or never
// after the request is aborted, so the callbacks can be released at the
// abort itself: not every browser tells an aborted request that it ended
// (Safari kept the callbacks of each one). also are the other callbacks the
// request holds, released with the answer.
func ask(done func(Response, error), start func(answer js.Func) js.Value, also ...js.Func) (abort func()) {
	var answer js.Func
	finished := false
	end := func() {
		finished = true
		pendingFetches--
		answer.Release()
		for _, f := range also {
			f.Release()
		}
	}
	answer = js.FuncOf(func(_ js.Value, args []js.Value) any {
		end()
		if args[2].Type() == js.TypeString {
			done(Response{}, fetchError(args[2].String()))
		} else {
			if len(args) > 3 {
				lastHeaders = args[3]
			}
			done(Response{Status: args[0].Int(), Body: args[1].String()}, nil)
		}
		return nil
	})
	pendingFetches++
	stop := start(answer)
	return func() {
		if !finished {
			stop.Invoke()
			end()
		}
	}
}

// lastHeaders are the headers of the answer being given, for the one
// request that asked for them to read.
var lastHeaders js.Value

// pairs reads what iterates as pairs of texts, as the headers of a response.
func pairs(v js.Value) [][2]string {
	list := js.Global().Get("Array").Call("from", v)
	out := make([][2]string, list.Length())
	for i := range out {
		pair := list.Index(i)
		out[i] = [2]string{pair.Index(0).String(), pair.Index(1).String()}
	}
	return out
}

// File is a file the user chose, as the browser hands it over: the content
// stays with the browser until the file is sent.
type File struct{ v js.Value }

// Name is the name of the file, without its folder.
func (f File) Name() string { return f.v.Get("name").String() }

// Size is the size of the file in bytes.
func (f File) Size() int64 { return int64(f.v.Get("size").Float()) }

// Type is the MIME type the browser found for the file, empty when it
// found none.
func (f File) Type() string { return f.v.Get("type").String() }

// URL returns an address for the content of the file, good for the src of
// an image in this page and for nothing outside it. The browser keeps the
// file reachable until the address is given to RevokeURL.
func (f File) URL() string {
	return js.Global().Get("URL").Call("createObjectURL", f.v).String()
}

// RevokeURL gives back an address made by File.URL.
func RevokeURL(url string) { js.Global().Get("URL").Call("revokeObjectURL", url) }

// Text reads the file as UTF-8, which is what most programs write, and
// calls done once. A file in another encoding gives ErrEncoding, and no text
// with letters lost; TextAs reads it.
//
// The function returned gives up: done is then not called. Call it when the
// user chooses another file before this one is read.
func (f File) Text(done func(text string, err error)) (cancel func()) {
	return f.TextAs("utf-8", done)
}

// TextAs reads the file as text in an encoding known by its name on the web,
// such as "windows-1252", which spreadsheets still write:
//
//	file.Text(func(text string, err error) {
//		if err == dom.ErrEncoding {
//			file.TextAs("windows-1252", load)
//			return
//		}
//		load(text, err)
//	})
func (f File) TextAs(encoding string, done func(text string, err error)) (cancel func()) {
	return f.read(encoding, func(v js.Value, err error) {
		if err != nil {
			done("", err)
			return
		}
		done(v.String(), nil)
	})
}

// Bytes reads the whole file into the memory of the application and calls
// done once. The function returned gives up, as that of Text.
func (f File) Bytes(done func(data []byte, err error)) (cancel func()) {
	return f.read("", func(v js.Value, err error) {
		if err != nil {
			done(nil, err)
			return
		}
		data := make([]byte, v.Get("length").Int())
		js.CopyBytesToGo(data, v)
		done(data, nil)
	})
}

func (f File) read(encoding string, done func(js.Value, error)) (cancel func()) {
	canceled := false
	var answer js.Func
	answer = js.FuncOf(func(_ js.Value, args []js.Value) any {
		answer.Release()
		liveCallbacks--
		if canceled {
			return nil
		}
		if problem := args[1]; problem.Type() == js.TypeString {
			if text := problem.String(); text != "encoding" {
				done(js.Null(), readError(text))
			} else {
				done(js.Null(), ErrEncoding)
			}
			return nil
		}
		done(args[0], nil)
		return nil
	})
	liveCallbacks++
	js.Global().Call("soproRead", f.v, encoding, answer)
	return func() { canceled = true }
}

type readError string

func (e readError) Error() string { return "file: " + string(e) }

// Files returns the files of the event: the ones chosen in a file input
// for "change", the ones dropped for "drop".
func (e Event) Files() []File {
	list := e.v.Get("dataTransfer")
	if list.Truthy() {
		list = list.Get("files")
	} else {
		list = e.v.Get("target").Get("files")
	}
	if !list.Truthy() {
		return nil
	}
	files := make([]File, list.Length())
	for i := range files {
		files[i] = File{list.Index(i)}
	}
	return files
}

type fetchError string

func (e fetchError) Error() string { return "fetch: " + string(e) }

// StorageGet reads a value kept by StorageSet in the browser's localStorage.
// It reports false when the key is absent or storage is unavailable.
//
// Use it for interface preferences only. Anything stored this way can be
// read by every script of the origin: never store credentials or tokens.
func StorageGet(key string) (string, bool) {
	store := js.Global().Get("soproStore")
	if !store.Truthy() {
		return "", false
	}
	v := store.Call("get", key)
	if v.Type() != js.TypeString {
		return "", false
	}
	return v.String(), true
}

// StorageSet keeps a value in the browser's localStorage and reports
// whether it was stored. See StorageGet for what not to store.
func StorageSet(key, value string) bool {
	store := js.Global().Get("soproStore")
	return store.Truthy() && store.Call("set", key, value).Truthy()
}

// What BoxSet answers.
const (
	BoxKept        = 0
	BoxFull        = 1 // the browser has no room left for this origin
	BoxUnavailable = 2 // the browser refuses to store, as some do in private windows
)

func box(session bool, op, key, value string) js.Value {
	return js.Global().Call("soproBox", session, op, key, value)
}

// BoxGet reads a text from localStorage or, with session, from
// sessionStorage, which lasts as long as the tab. It reports false when the
// key is absent or the browser refuses.
//
// Every script of the origin reads what is kept there: never credentials.
func BoxGet(session bool, key string) (string, bool) {
	v := box(session, "get", key, "")
	if v.Type() != js.TypeString {
		return "", false
	}
	return v.String(), true
}

// BoxSet keeps a text and answers BoxKept, BoxFull or BoxUnavailable.
func BoxSet(session bool, key, value string) int { return box(session, "set", key, value).Int() }

// BoxDelete forgets a key.
func BoxDelete(session bool, key string) { box(session, "delete", key, "") }

// BoxKeys lists the keys that start with prefix.
func BoxKeys(session bool, prefix string) []string {
	list := box(session, "keys", prefix, "")
	keys := make([]string, list.Length())
	for i := range keys {
		keys[i] = list.Index(i).String()
	}
	return keys
}

// Database is a store of texts under keys in IndexedDB, opened by
// OpenDatabase. It holds far more than a box and never makes the page wait.
type Database struct{ v js.Value }

// storeError is what IndexedDB said, starting with the name of the error.
type storeError string

func (e storeError) Error() string { return string(e) }

// OpenDatabase opens the database called name, making it when it is new,
// and calls done once.
func OpenDatabase(name string, done func(Database, error)) {
	var answer js.Func
	answer = js.FuncOf(func(_ js.Value, args []js.Value) any {
		answer.Release()
		liveCallbacks--
		if args[1].Type() == js.TypeString {
			done(Database{}, storeError(args[1].String()))
		} else {
			done(Database{args[0]}, nil)
		}
		return nil
	})
	liveCallbacks++
	js.Global().Call("soproDatabase", name, answer)
}

// Ask does one thing in one transaction and calls done once: "get" answers
// the value of key, or nothing; "keys" the keys that start with key; "put"
// keeps every pair, all or none; "delete" forgets key; "clear" forgets
// everything.
func (d Database) Ask(op, key string, put [][2]string, done func(values []string, err error)) {
	var answer js.Func
	answer = js.FuncOf(func(_ js.Value, args []js.Value) any {
		answer.Release()
		liveCallbacks--
		if args[1].Type() == js.TypeString {
			done(nil, storeError(args[1].String()))
			return nil
		}
		values := make([]string, args[0].Length())
		for i := range values {
			values[i] = args[0].Index(i).String()
		}
		done(values, nil)
		return nil
	})
	liveCallbacks++
	flat := js.Global().Get("Array").New()
	for _, pair := range put {
		flat.Call("push", pair[0], pair[1])
	}
	js.Global().Call("soproDatabaseAsk", d.v, op, key, flat, answer)
}

// Close lets go of the database. What was asked before still ends.
func (d Database) Close() { d.v.Call("close") }

// CopyText puts text on the clipboard and then calls done, which may be nil,
// with whether the browser allowed it. Browsers usually allow it only in
// response to a user's action. A page that is not in a secure context (HTTPS
// or localhost), such as one over plain HTTP in a local network, copies in
// an older way that browsers still keep.
func CopyText(text string, done func(ok bool)) {
	finish := func(ok bool) {
		if done != nil {
			done(ok)
		}
	}
	clipboard := js.Global().Get("navigator").Get("clipboard")
	if !clipboard.Truthy() {
		finish(js.Global().Call("soproCopy", text).Bool())
		return
	}
	var onOK, onError js.Func
	settle := func(ok bool) any {
		onOK.Release()
		onError.Release()
		liveCallbacks -= 2
		finish(ok)
		return nil
	}
	onOK = js.FuncOf(func(js.Value, []js.Value) any { return settle(true) })
	onError = js.FuncOf(func(js.Value, []js.Value) any { return settle(false) })
	liveCallbacks += 2
	clipboard.Call("writeText", text).Call("then", onOK, onError)
}

// Download gives the user content as a file with the given name and MIME
// type, through the browser's own downloads. Browsers allow it in response
// to a user's action.
func Download(name, mime, content string) {
	global := js.Global()
	parts := global.Get("Array").New()
	// A byte order mark at the start of a Go string is dropped on its way
	// to JavaScript, so it is put back from this side.
	if len(content) >= 3 && content[:3] == "\xEF\xBB\xBF" {
		parts.Call("push", global.Get("String").Call("fromCharCode", 0xFEFF))
		content = content[3:]
	}
	parts.Call("push", content)
	options := global.Get("Object").New()
	options.Set("type", mime)
	url := global.Get("URL").Call("createObjectURL", global.Get("Blob").New(parts, options))
	link := document.Call("createElement", "a")
	link.Set("href", url)
	link.Set("download", name)
	document.Get("body").Call("appendChild", link)
	link.Call("click")
	link.Call("remove")
	// The browser reads the content after the click, so the address is
	// given back a while later.
	SetTimeout(30000, func() { global.Get("URL").Call("revokeObjectURL", url) })
}

// Ready tells the page that the application is on it: the script that
// started it removes the splash screen, when there is one, and whoever
// listens to the start of the application learns that it ended. core.Mount
// calls it; an application has no need to.
func Ready() {
	if boot := js.Global().Get("soproBoot"); boot.Truthy() {
		boot.Call("ready")
	}
}

// BootPreview shows, in a splash screen that is only being looked at, a
// moment of the start of an application: the state ("loading", "starting",
// "ready" or "failed"), how many bytes arrived of how many, what failed
// ("load", "start" or "unsupported") and the language of its texts. It is
// the function that shows the real one, so a playground cannot differ.
func (n Node) BootPreview(state string, loaded, total int, failure, lang string) {
	if show := js.Global().Get("soproBootPreview"); show.Truthy() {
		show.Invoke(n.v, state, loaded, total, failure, lang)
	}
}

// AdoptStyles adds a stylesheet to the page from its text and returns the
// function that removes it. The text is parsed as CSS and nothing else:
// a policy that forbids style elements written in the page allows it.
func AdoptStyles(css string) (remove func()) {
	doc := js.Global().Get("document")
	sheet := js.Global().Get("CSSStyleSheet").New()
	sheet.Call("replaceSync", css)
	list := doc.Get("adoptedStyleSheets")
	list.Call("push", sheet)
	return func() {
		list := doc.Get("adoptedStyleSheets")
		if i := list.Call("indexOf", sheet).Int(); i >= 0 {
			list.Call("splice", i, 1)
		}
	}
}
