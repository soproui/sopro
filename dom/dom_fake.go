//go:build !(js && wasm)

package dom

import (
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type nodeKind uint8

const (
	kindElement nodeKind = iota + 1
	kindText
	kindComment
	kindFragment
)

type pair struct{ name, value string }

type listener struct {
	event   string
	handler func(Event)
}

type fakeNode struct {
	kind      nodeKind
	tag, text string
	attrs     []pair // insertion order, so serialization is deterministic
	styles    []pair
	props     map[string]string
	boolProps map[string]bool
	parent    *fakeNode
	children  []*fakeNode
	listeners []*listener
}

var (
	root           = &fakeNode{kind: kindElement, tag: "html"}
	body           = &fakeNode{kind: kindElement, tag: "body", parent: root}
	active         *fakeNode
	media          = map[string]bool{}
	mediaListeners = map[int]mediaListener{}
	mediaSeq       int
	liveCallbacks  int

	window       = &fakeNode{kind: kindElement, tag: "window"}
	path, search = "/", ""
	history      = []string{"/"}
	historyAt    int
	timers       []*timer
	now          int
	fetcher      func(Request, func(Response, error)) (abort func())
	storage      = map[string]string{}
)

type timer struct {
	at   int
	fn   func()
	done bool
}

func init() { root.children = []*fakeNode{body} }

// Node is a handle to a DOM node. The zero value is not a valid node.
type Node struct{ p *fakeNode }

// Valid reports whether the handle refers to a node.
func (n Node) Valid() bool { return n.p != nil }

// Equal reports whether both handles refer to the same node.
func (n Node) Equal(o Node) bool { return n.p == o.p }

// Body returns the document body.
func Body() Node { return Node{body} }

// Query returns the first element matching the selector. The fake supports
// only "#id" selectors.
func Query(selector string) (Node, bool) {
	id, ok := strings.CutPrefix(selector, "#")
	if !ok {
		panic("dom fake: Query supports only #id selectors, got " + selector)
	}
	found := root.find(func(c *fakeNode) bool { return c.attr("id") == id })
	return Node{found}, found != nil
}

// El creates a detached element.
func El(tag string) Node { return Node{&fakeNode{kind: kindElement, tag: tag}} }

// TextNode creates a detached text node.
func TextNode(text string) Node { return Node{&fakeNode{kind: kindText, text: text}} }

// Comment creates a detached comment node.
func Comment(text string) Node { return Node{&fakeNode{kind: kindComment, text: text}} }

// Fragment creates an empty document fragment.
func Fragment() Node { return Node{&fakeNode{kind: kindFragment}} }

// IsFragment reports whether the node is a document fragment.
func (n Node) IsFragment() bool { return n.p.kind == kindFragment }

// ChildNodes returns the node's children, in order.
func (n Node) ChildNodes() []Node {
	out := make([]Node, len(n.p.children))
	for i, c := range n.p.children {
		out[i] = Node{c}
	}
	return out
}

// Parent returns the parent node, if any.
func (n Node) Parent() (Node, bool) { return Node{n.p.parent}, n.p.parent != nil }

// NextSibling returns the node that follows n under the same parent, if any.
func (n Node) NextSibling() (Node, bool) {
	if p := n.p.parent; p != nil {
		if i := slices.Index(p.children, n.p); i+1 < len(p.children) {
			return Node{p.children[i+1]}, true
		}
	}
	return Node{}, false
}

// SetText sets the node's textContent.
func (n Node) SetText(text string) {
	if n.p.kind == kindText || n.p.kind == kindComment {
		n.p.text = text
		return
	}
	for _, c := range n.p.children {
		c.parent = nil
	}
	n.p.children = nil
	if text != "" {
		n.AppendChild(TextNode(text))
	}
}

// SetAttr sets an HTML attribute.
func (n Node) SetAttr(name, value string) { setPair(&n.p.attrs, name, value) }

// RemoveAttr removes an HTML attribute.
func (n Node) RemoveAttr(name string) { removePair(&n.p.attrs, name) }

// SetProp sets a string DOM property.
func (n Node) SetProp(name, value string) {
	if n.p.props == nil {
		n.p.props = map[string]string{}
	}
	n.p.props[name] = value
}

// SetBoolProp sets a boolean DOM property.
func (n Node) SetBoolProp(name string, value bool) {
	if n.p.boolProps == nil {
		n.p.boolProps = map[string]bool{}
	}
	n.p.boolProps[name] = value
}

// Prop reads a string DOM property.
func (n Node) Prop(name string) string { return n.p.props[name] }

// BoolProp reads a boolean DOM property.
func (n Node) BoolProp(name string) bool { return n.p.boolProps[name] }

// ToggleClass adds the class when on is true and removes it otherwise.
func (n Node) ToggleClass(name string, on bool) {
	classes := strings.Fields(n.p.attr("class"))
	i := slices.Index(classes, name)
	switch {
	case on && i < 0:
		classes = append(classes, name)
	case !on && i >= 0:
		classes = slices.Delete(classes, i, i+1)
	default:
		return
	}
	n.SetAttr("class", strings.Join(classes, " "))
}

// Style returns the value of an inline style property.
func (n Node) Style(property string) string { return pairValue(n.p.styles, property) }

// ComputedStyle returns the value set with SetComputed, or the inline one.
func (n Node) ComputedStyle(property string) string {
	if v := n.Style(property); v != "" {
		return v
	}
	return computed[property]
}

// SetStyle sets one inline style property. An empty value removes it.
func (n Node) SetStyle(property, value string) {
	if value == "" {
		removePair(&n.p.styles, property)
		return
	}
	setPair(&n.p.styles, property, value)
}

// AppendChild adds child as the last child of n.
func (n Node) AppendChild(child Node) { n.InsertBefore(child, Node{}) }

// InsertBefore inserts child into n before ref. An invalid ref appends.
func (n Node) InsertBefore(child, ref Node) {
	if child.p.kind == kindFragment {
		for _, c := range slices.Clone(child.p.children) {
			n.InsertBefore(Node{c}, ref)
		}
		return
	}
	child.Remove()
	i := len(n.p.children)
	if ref.Valid() {
		if i = slices.Index(n.p.children, ref.p); i < 0 {
			panic("dom fake: InsertBefore reference is not a child of the node")
		}
	}
	n.p.children = slices.Insert(n.p.children, i, child.p)
	child.p.parent = n.p
}

// Remove detaches the node from its parent. Detached nodes are left alone.
func (n Node) Remove() {
	p := n.p.parent
	if p == nil {
		return
	}
	i := slices.Index(p.children, n.p)
	p.children = slices.Delete(p.children, i, i+1)
	n.p.parent = nil
}

// Focus moves keyboard focus to the element.
func (n Node) Focus() { active = n.p }

// Root returns the document element (<html>).
func Root() Node { return Node{root} }

// SVG creates a detached element in the SVG namespace.
func SVG(tag string) Node { return El(tag) }

// ActiveElement returns the element that has keyboard focus, if any.
func ActiveElement() (Node, bool) { return Node{active}, active != nil }

// Contains reports whether o is n or a descendant of n.
func (n Node) Contains(o Node) bool {
	for p := o.p; p != nil; p = p.parent {
		if p == n.p {
			return true
		}
	}
	return false
}

type mediaListener struct {
	query   string
	handler func(matches bool)
}

// Focusables returns the descendants that can receive keyboard focus, in
// document order. Subtrees with the hidden or inert attribute are skipped.
func (n Node) Focusables() []Node {
	return n.collect(func(f *fakeNode) bool { return f.focusable() })
}

// ByRole returns the descendants with the given ARIA role that the user can
// reach, in document order.
func (n Node) ByRole(role string) []Node {
	return n.collect(func(f *fakeNode) bool { return f.attr("role") == role && !f.boolProps["disabled"] })
}

func (n Node) collect(match func(*fakeNode) bool) []Node {
	var out []Node
	var walk func(f *fakeNode)
	walk = func(f *fakeNode) {
		for _, c := range f.children {
			if c.kind != kindElement || c.has("hidden") || c.has("inert") {
				continue
			}
			if match(c) {
				out = append(out, Node{c})
			}
			walk(c)
		}
	}
	walk(n.p)
	return out
}

// Isolate marks everything outside n, except keep, with the inert
// attribute and returns the function that undoes it.
func (n Node) Isolate(keep Node) (release func()) {
	var changed []*fakeNode
	for node := n.p; node != body && node.parent != nil; node = node.parent {
		for _, sibling := range node.parent.children {
			if sibling != node && sibling != keep.p && sibling.kind == kindElement && !sibling.has("inert") {
				Node{sibling}.SetAttr("inert", "")
				changed = append(changed, sibling)
			}
		}
	}
	return func() {
		for _, sibling := range changed {
			Node{sibling}.RemoveAttr("inert")
		}
		changed = nil
	}
}

func (f *fakeNode) focusable() bool {
	switch f.tag {
	case "button", "input", "select", "textarea":
		return !f.boolProps["disabled"]
	case "a":
		return f.has("href")
	}
	return f.has("tabindex") && f.attr("tabindex") != "-1"
}

// Reveal does nothing in the fake: there is no scrolling.
func (n Node) Reveal() {}

// Point returns the X and Y of the event.
func (e Event) Point() (x, y int) { return e.X, e.Y }

// ScrollTop returns what SetScrollTop said.
func (n Node) ScrollTop() int {
	top, _ := strconv.Atoi(n.p.attr("data-fake-scroll-top"))
	return top
}

// ScrollEnd returns what SetScrollEnd said, or a distance no list reaches:
// there is no layout, so nothing is at its end until a test says so.
func (n Node) ScrollEnd() int {
	if end, err := strconv.Atoi(n.p.attr("data-fake-scroll-end")); err == nil {
		return end
	}
	return 1 << 30
}

// ScrollIntoView records that the element was scrolled to: Scrolled reports
// the last one.
func (n Node) ScrollIntoView() { scrolled = n }

// Scrolled returns the element ScrollIntoView was last called on, for
// tests.
func Scrolled() (Node, bool) { return scrolled, scrolled.p != nil }

var scrolled Node

// SetScrollEnd records how much content is below what the element shows
// and sends the scroll event a browser would.
func (n Node) SetScrollEnd(px int) {
	n.SetAttr("data-fake-scroll-end", strconv.Itoa(px))
	n.Dispatch("scroll", Event{})
}

// SetScrollTop records the position and sends the scroll event a browser
// would.
func (n Node) SetScrollTop(px int) {
	n.SetAttr("data-fake-scroll-top", strconv.Itoa(px))
	n.Dispatch("scroll", Event{})
}

// Extent returns what SetExtent said, or 0, 0: there is no layout.
func (n Node) Extent() (width, height int) {
	width, _ = strconv.Atoi(n.p.attr("data-fake-width"))
	height, _ = strconv.Atoi(n.p.attr("data-fake-height"))
	return width, height
}

// SetExtent says what Extent reports for the element from now on.
func (n Node) SetExtent(width, height int) {
	n.SetAttr("data-fake-width", strconv.Itoa(width))
	n.SetAttr("data-fake-height", strconv.Itoa(height))
}

// Box returns what SetBox said, or zeros.
func (n Node) Box() (left, top, width, height int) {
	var box [4]int
	for i, part := range strings.Split(n.p.attr("data-fake-box"), ",") {
		if i < 4 {
			box[i], _ = strconv.Atoi(part)
		}
	}
	return box[0], box[1], box[2], box[3]
}

// SetBox says what Box reports for the element from now on.
func (n Node) SetBox(left, top, width, height int) {
	n.SetAttr("data-fake-box", strconv.Itoa(left)+","+strconv.Itoa(top)+","+strconv.Itoa(width)+","+strconv.Itoa(height))
}

// RTL reports whether the root element has dir="rtl".
func (n Node) RTL() bool { return root.attr("dir") == "rtl" }

// Overflow reports what SetOverflow said; there is no layout to measure.
func (n Node) Overflow() (before, after bool) {
	return n.p.attr("data-fake-before") != "", n.p.attr("data-fake-after") != ""
}

// SetOverflow says what Overflow reports for the element from now on, and
// tells the handlers of OnResize, as a browser would when the box changes.
func (n Node) SetOverflow(before, after bool) {
	set := func(name string, on bool) {
		if on {
			n.SetAttr(name, "1")
		} else {
			n.RemoveAttr(name)
		}
	}
	set("data-fake-before", before)
	set("data-fake-after", after)
	for _, l := range slices.Clone(n.p.listeners) {
		if l.event == resizeEvent {
			l.handler(Event{})
		}
	}
}

const resizeEvent = "fake:resize"

// ScrollPage records the direction in the attribute data-fake-scrolled.
func (n Node) ScrollPage(dir int) { n.SetAttr("data-fake-scrolled", strconv.Itoa(dir)) }

// OnResize calls handler when SetOverflow is called for the element.
func (n Node) OnResize(handler func()) (off func()) {
	return n.On(resizeEvent, func(Event) { handler() })
}

// TrackPins does nothing in the fake: there is no layout to measure.
func (n Node) TrackPins() (release func()) { return func() {} }

// AnchorTo records the placement in the data-side attribute, which is what
// the browser build leaves on the element, until the release is called.
func (n Node) AnchorTo(anchor Node, placement string) (release func()) {
	n.SetAttr("data-side", placement)
	return func() { n.RemoveAttr("data-side") }
}

// AnchorAt records the placement in data-side and the point in data-at,
// as "x,y", until the release is called.
func (n Node) AnchorAt(x, y int, placement string) (release func()) {
	n.SetAttr("data-side", placement)
	n.SetAttr("data-at", strconv.Itoa(x)+","+strconv.Itoa(y))
	return func() { n.RemoveAttr("data-side"); n.RemoveAttr("data-at") }
}

// Raise counts, in the attribute data-raised, how many times n was brought
// over everything else.
func (n Node) Raise() {
	times, _ := strconv.Atoi(n.Attr("data-raised"))
	n.SetAttr("data-raised", strconv.Itoa(times+1))
}

// ShowModal opens a <dialog> element as a modal and focuses its first
// descendant with the attribute autofocus, or else the first focusable one.
func (n Node) ShowModal() {
	if n.p.has("open") {
		return
	}
	n.SetAttr("open", "")
	n.SetBoolProp("open", true)
	f := n.Focusables()
	for _, o := range f {
		if o.p.has("autofocus") {
			o.Focus()
			return
		}
	}
	if len(f) > 0 {
		f[0].Focus()
	}
}

// CloseDialog closes a <dialog> element and fires its "close" event. A test
// calls it for what Escape does in a browser.
func (n Node) CloseDialog() {
	if !n.p.has("open") {
		return
	}
	n.RemoveAttr("open")
	n.SetBoolProp("open", false)
	n.Dispatch("close", Event{})
}

var today = [3]int{2026, 1, 15}

// Today returns the date set with SetToday (2026-01-15 by default).
func Today() (year, month, day int) { return today[0], today[1], today[2] }

var moment int64

// Now returns the moment set with SetNow, or the current one.
func Now() (unix int64) {
	if moment != 0 {
		return moment
	}
	return time.Now().Unix()
}

// LocalTime returns the date and the time of a moment in the time zone of
// the test (time.Local).
func LocalTime(unix int64) (year, month, day, hour, minute, second int) {
	t := time.Unix(unix, 0)
	return t.Year(), int(t.Month()), t.Day(), t.Hour(), t.Minute(), t.Second()
}

// ParseTime reads a date or a time as servers write them in JSON.
func ParseTime(text string) (unix int64, ok bool) {
	text = isoTime(text)
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999999", "2006-01-02T15:04"} {
		if t, err := time.ParseInLocation(layout, text, time.Local); err == nil {
			return t.Unix(), true
		}
	}
	return 0, false
}

var cookies string

// Cookie returns the value of a cookie given to SetCookies.
func Cookie(name string) (value string, ok bool) { return cookieIn(cookies, name) }

// SetCookies sets what the browser gives as the cookies of the page, such
// as "a=1; b=2". Reset forgets them.
func SetCookies(all string) { cookies = all }

// MatchMedia reports whether the media query matches; see SetMedia.
func MatchMedia(query string) bool { return media[query] }

// OnMediaChange calls handler when SetMedia changes the result of query.
func OnMediaChange(query string, handler func(matches bool)) (off func()) {
	mediaSeq++
	id := mediaSeq
	mediaListeners[id] = mediaListener{query, handler}
	liveCallbacks++
	return func() {
		if _, ok := mediaListeners[id]; ok {
			delete(mediaListeners, id)
			liveCallbacks--
		}
	}
}

// Event carries the minimum data handlers need from a DOM event. In the fake
// the exported fields are filled in by the test that dispatches it.
type Event struct {
	KeyName          string
	Shift            bool
	Alt              bool
	Ctrl, Meta       bool
	Finger           bool // what Touch returns
	TargetValue      string
	TargetChecked    bool
	Input            string // what InputType returns
	IsComposing      bool   // what Composing returns
	X, Y             int    // what Point returns
	TargetFiles      []File // what Files returns
	DefaultPrevented *bool  // set to true by PreventDefault when non-nil

	target  *fakeNode
	stopped *bool
}

// PreventDefault cancels the browser's default action for the event.
func (e Event) PreventDefault() {
	if e.DefaultPrevented != nil {
		*e.DefaultPrevented = true
	}
}

// StopPropagation stops the event from reaching listeners up the tree.
func (e Event) StopPropagation() {
	if e.stopped != nil {
		*e.stopped = true
	}
}

// Touch reports whether the event is said to come from a finger.
func (e Event) Touch() bool { return e.Finger }

// CtrlKey reports whether the event is said to carry Ctrl.
func (e Event) CtrlKey() bool { return e.Ctrl }

// MetaKey reports whether the event is said to carry Command.
func (e Event) MetaKey() bool { return e.Meta }

// Editable reports whether the event happened on a field, a text area or a
// select.
func (e Event) Editable() bool {
	return e.target != nil && (e.target.tag == "input" || e.target.tag == "textarea" || e.target.tag == "select")
}

// OnControl reports whether the event happened on, or inside, something the
// user presses or types in.
func (e Event) OnControl() bool {
	for n := e.target; n != nil; n = n.parent {
		switch n.tag {
		case "a", "button", "input", "select", "textarea", "label", "summary":
			return true
		}
		if role := n.attr("role"); role == "button" || role == "menu" {
			return true
		}
	}
	return false
}

// TextSelected is false: nothing is selected in the fake.
func TextSelected() bool { return false }

var apple bool

// Apple reports what SetApple said.
func Apple() bool { return apple }

// SetApple says whether the device is an Apple one from now on.
func SetApple(on bool) { apple = on }

var languages []string

// Languages returns what SetLanguages said.
func Languages() []string { return languages }

// SetLanguages says which languages the user asked the browser for.
func SetLanguages(tags ...string) { languages = tags }

// AltKey reports whether Alt was held during the event.
func (e Event) AltKey() bool { return e.Alt }

// ShiftKey reports whether Shift was held during the event.
func (e Event) ShiftKey() bool { return e.Shift }

// Modified reports whether the event carries a modifier key.
func (e Event) Modified() bool { return e.Shift }

// TargetIs reports whether the event was dispatched on n itself.
func (e Event) TargetIs(n Node) bool { return e.target == n.p }

// TargetWithin reports whether the event was dispatched on n or inside it.
func (e Event) TargetWithin(n Node) bool { return n.Contains(Node{e.target}) }

// Key returns the key of a keyboard event.
func (e Event) Key() string { return e.KeyName }

// Composing reports whether the event belongs to a text being composed.
func (e Event) Composing() bool { return e.IsComposing }

// Value returns the current value of the event target.
func (e Event) Value() string { return e.TargetValue }

// InputType returns what an "input" event did to the text.
func (e Event) InputType() string { return e.Input }

// Caret returns the position of the text cursor: what SetCaret or the
// property "selectionStart" last set, or -1.
func (n Node) Caret() int {
	if v, err := strconv.Atoi(n.p.props["selectionStart"]); err == nil {
		return v
	}
	return -1
}

// SetCaret moves the text cursor of an input to pos.
func (n Node) SetCaret(pos int) { n.SetProp("selectionStart", strconv.Itoa(pos)) }

// Checked returns the checked state of the event target.
func (e Event) Checked() bool { return e.TargetChecked }

// On listens for an event and returns a function that removes the listener.
func (n Node) On(event string, handler func(Event)) (off func()) {
	l := &listener{event, handler}
	n.p.listeners = append(n.p.listeners, l)
	liveCallbacks++
	released := false
	return func() {
		if released {
			return
		}
		released = true
		i := slices.Index(n.p.listeners, l)
		n.p.listeners = slices.Delete(n.p.listeners, i, i+1)
		liveCallbacks--
	}
}

// LiveCallbacks reports how many listeners have not been released.
func LiveCallbacks() int { return liveCallbacks }

// Path returns the path of the current URL.
func Path() string { return path }

// Search returns the query of the current URL without the leading "?".
func Search() string { return search }

func setURL(url string) {
	path, search, _ = strings.Cut(url, "?")
}

// Anchor returns what SetAnchor said: the part of the URL after "#".
func Anchor() string {
	if hashRoutes {
		return ""
	}
	return anchor
}

// SetAnchor sets the part of the URL after "#", for tests.
func SetAnchor(id string) { anchor = id }

var anchor string

// PushState adds a history entry for url.
func PushState(url string) {
	history = append(history[:historyAt+1], url)
	historyAt++
	setURL(url)
}

// ReplaceState replaces the current history entry with url.
func ReplaceState(url string) {
	history[historyAt] = url
	setURL(url)
}

// OnPopState calls handler when the user moves through the history.
func OnPopState(handler func()) (off func()) {
	return Node{window}.On("popstate", func(Event) { handler() })
}

// OnBeforeUnload calls ask when the page is about to be left; see Unload.
func OnBeforeUnload(ask func() bool) (off func()) {
	return Node{window}.On("beforeunload", func(e Event) {
		if ask() {
			e.PreventDefault()
		}
	})
}

// Unload does what closing the tab does and reports whether the browser
// would have asked the user to confirm.
func Unload() (asked bool) {
	Node{window}.Dispatch("beforeunload", Event{DefaultPrevented: &asked})
	return asked
}

// SetTimeout calls fn once after ms milliseconds of fake time; see Advance.
func SetTimeout(ms int, fn func()) (cancel func()) {
	t := &timer{at: now + ms, fn: fn}
	timers = append(timers, t)
	liveCallbacks++
	return func() {
		if !t.done {
			t.done = true
			liveCallbacks--
		}
	}
}

// PendingFetches is always zero in the fake: requests are owned by the
// function installed with SetFetch.
func PendingFetches() int { return 0 }

// Fetch hands the request to the function installed with SetFetch.
func Fetch(req Request, done func(Response, error)) (abort func()) {
	if fetcher == nil {
		panic("dom fake: Fetch called without SetFetch")
	}
	return fetcher(req, done)
}

// EventStream is a call of Events: what was asked, and the function the test
// calls to play the server.
type EventStream struct {
	Request Request
	Say     func(kind, a, b, c string)
	Closed  bool
}

var eventStreams []*EventStream

// EventStreams returns the calls of Events since the last Reset.
func EventStreams() []*EventStream { return eventStreams }

// Events keeps the request where EventStreams returns it, for the test to
// answer.
func Events(req Request, on func(kind, a, b, c string)) (close func()) {
	s := &EventStream{Request: req}
	s.Say = func(kind, a, b, c string) {
		if s.Closed {
			return
		}
		if kind == "end" {
			s.Closed = true
		}
		on(kind, a, b, c)
	}
	eventStreams = append(eventStreams, s)
	return func() { s.Closed = true }
}

// Save asks the function installed with SetFetch and keeps a 2xx answer
// where Downloads returns it.
func Save(req Request, name string, done func(Response, error)) (abort func()) {
	return Fetch(req, func(res Response, err error) {
		if err == nil && res.Status >= 200 && res.Status <= 299 {
			downloads = append(downloads, Saved{Name: name, Content: res.Body})
			res.Body = ""
		}
		done(res, err)
	})
}

// SendFile keeps the request where Uploads returns it, for the test to
// answer.
func SendFile(req Request, fields [][2]string, name string, file File, progress func(sent, total int64), done func(Response, error)) (abort func()) {
	u := &Sent{Request: req, Fields: fields, Name: name, File: file, Progress: progress, Done: done}
	uploads = append(uploads, u)
	return func() { u.Aborted = true }
}

// File is a file the user chose. Tests make one with NewFile.
type File struct{ name, mime, content string }

// Name is the name of the file, without its folder.
func (f File) Name() string { return f.name }

// Size is the size of the file in bytes.
func (f File) Size() int64 { return int64(len(f.content)) }

// Type is the MIME type of the file, empty when unknown.
func (f File) Type() string { return f.mime }

// URL returns an address for the content of the file; see LiveURLs.
func (f File) URL() string {
	liveURLs++
	return "blob:" + f.name
}

// RevokeURL gives back an address made by File.URL.
func RevokeURL(string) { liveURLs-- }

// Text reads the file as UTF-8 and calls done once, at once.
func (f File) Text(done func(text string, err error)) (cancel func()) {
	return f.TextAs("utf-8", done)
}

// TextAs reads the file as text in an encoding. The fake knows UTF-8 and
// takes any other as one byte for each letter.
func (f File) TextAs(encoding string, done func(text string, err error)) (cancel func()) {
	cancel = func() {}
	if strings.EqualFold(encoding, "utf-8") {
		if !utf8.ValidString(f.content) {
			done("", ErrEncoding)
			return cancel
		}
		done(strings.TrimPrefix(f.content, "\uFEFF"), nil)
		return cancel
	}
	var b strings.Builder
	for i := 0; i < len(f.content); i++ {
		b.WriteRune(rune(f.content[i]))
	}
	done(b.String(), nil)
	return cancel
}

// Bytes reads the file and calls done once, at once.
func (f File) Bytes(done func(data []byte, err error)) (cancel func()) {
	done([]byte(f.content), nil)
	return func() {}
}

// Files returns the files of the event.
func (e Event) Files() []File { return e.TargetFiles }

// ---- Test-only helpers: these do not exist in the browser build. ----

// NewFile returns a file as a user would choose it.
func NewFile(name, mime, content string) File { return File{name, mime, content} }

// Content is what the file holds.
func (f File) Content() string { return f.content }

// Sent is a call of SendFile: what was asked, and the two functions the
// test calls to play the browser.
type Sent struct {
	Request  Request
	Fields   [][2]string
	Name     string
	File     File
	Progress func(sent, total int64)
	Done     func(Response, error)
	Aborted  bool
}

var uploads []*Sent

var liveURLs int

// LiveURLs reports how many addresses made by File.URL were not given back.
func LiveURLs() int { return liveURLs }

// Uploads returns the calls of SendFile since the last Reset.
func Uploads() []*Sent { return uploads }

// SetFetch installs the function that answers Fetch calls.
func SetFetch(fn func(req Request, done func(Response, error)) (abort func())) { fetcher = fn }

// Advance moves fake time forward by ms and runs the timers that are due,
// in order.
func Advance(ms int) {
	now += ms
	for {
		var next *timer
		for _, t := range timers {
			if !t.done && t.at <= now && (next == nil || t.at < next.at) {
				next = t
			}
		}
		if next == nil {
			break
		}
		next.done = true
		liveCallbacks--
		next.fn()
	}
	timers = slices.DeleteFunc(timers, func(t *timer) bool { return t.done })
}

// Back moves one entry back in the fake history and fires popstate.
func Back() {
	if historyAt > 0 {
		historyAt--
		setURL(history[historyAt])
		Node{window}.Dispatch("popstate", Event{})
	}
}

// URL returns the current fake URL, with its query.
func URL() string {
	if search == "" {
		return path
	}
	return path + "?" + search
}

// Reset restores the fake document to its initial, empty state.
func Reset() {
	Node{body}.SetText("")
	root.attrs, root.styles, body.attrs = nil, nil, nil
	active = nil
	clear(media)
	today = [3]int{2026, 1, 15}
	base = ""
	hashRoutes, clipboardRefused = false, false
	anchor, scrolled = "", Node{}
	liveCallbacks -= len(mediaListeners)
	clear(mediaListeners)
	clear(storage)
	clear(boxes[0])
	clear(boxes[1])
	clear(databases)
	BoxRoom, BoxesOff, DatabaseError, Hide = 0, false, "", false
	HoldDatabases, heldDatabases, OpenDatabases = false, nil, 0
	pwaNotify, pwaAsked = nil, nil
	Reloads = 0
	online = true
	liveCallbacks -= len(onlineFns)
	clear(onlineFns)
	downloads, uploads, liveURLs = nil, nil, 0
	cookies, eventStreams = "", nil
	apple, languages = false, nil
	for _, t := range timers {
		if !t.done {
			liveCallbacks--
		}
	}
	timers, now, fetcher = nil, 0, nil
	history, historyAt = []string{"/"}, 0
	setURL("/")
}

// What BoxSet answers.
const (
	BoxKept        = 0
	BoxFull        = 1
	BoxUnavailable = 2
)

var (
	boxes     = [2]map[string]string{{}, {}}
	databases = map[string]map[string]string{}
	online    = true
	onlineSeq int
	onlineFns = map[int]func(bool){}

	// BoxRoom, when positive, is how many bytes of keys and values a box
	// holds before BoxSet answers BoxFull.
	BoxRoom int
	// BoxesOff makes the boxes refuse everything, as a browser that blocks
	// storage does.
	BoxesOff bool
	// DatabaseError, when set, is what every database answers.
	DatabaseError string
	// HoldDatabases makes OpenDatabase wait for OpenHeldDatabases, as a
	// browser that takes its time does.
	HoldDatabases bool
	heldDatabases []func()
	// OpenDatabases counts the databases opened and not closed.
	OpenDatabases int
	// Hide is what Hidden reports.
	Hide bool
)

func boxOf(session bool) map[string]string {
	if session {
		return boxes[1]
	}
	return boxes[0]
}

// BoxGet reads a text kept by BoxSet.
func BoxGet(session bool, key string) (string, bool) {
	if BoxesOff {
		return "", false
	}
	v, ok := boxOf(session)[key]
	return v, ok
}

// BoxSet keeps a text and answers BoxKept, BoxFull or BoxUnavailable.
func BoxSet(session bool, key, value string) int {
	if BoxesOff {
		return BoxUnavailable
	}
	b := boxOf(session)
	if BoxRoom > 0 {
		used := len(key) + len(value)
		for k, v := range b {
			if k != key {
				used += len(k) + len(v)
			}
		}
		if used > BoxRoom {
			return BoxFull
		}
	}
	b[key] = value
	return BoxKept
}

// BoxDelete forgets a key.
func BoxDelete(session bool, key string) { delete(boxOf(session), key) }

// BoxKeys lists, in order, the keys that start with prefix.
func BoxKeys(session bool, prefix string) []string {
	var keys []string
	if !BoxesOff {
		for k := range boxOf(session) {
			if strings.HasPrefix(k, prefix) {
				keys = append(keys, k)
			}
		}
	}
	slices.Sort(keys)
	return keys
}

// Database is a store of texts under keys. The fake answers at once.
type Database struct{ name string }

type storeError string

func (e storeError) Error() string { return string(e) }

// OpenDatabase opens the database called name, making it when it is new.
func OpenDatabase(name string, done func(Database, error)) {
	if HoldDatabases {
		heldDatabases = append(heldDatabases, func() { OpenDatabase(name, done) })
		return
	}
	if DatabaseError != "" {
		done(Database{}, storeError(DatabaseError))
		return
	}
	if databases[name] == nil {
		databases[name] = map[string]string{}
	}
	OpenDatabases++
	done(Database{name}, nil)
}

// OpenHeldDatabases opens the databases that HoldDatabases held back.
func OpenHeldDatabases() {
	held := heldDatabases
	HoldDatabases, heldDatabases = false, nil
	for _, open := range held {
		open()
	}
}

// Ask does one thing and calls done; see the real one for what.
func (d Database) Ask(op, key string, put [][2]string, done func(values []string, err error)) {
	if DatabaseError != "" {
		done(nil, storeError(DatabaseError))
		return
	}
	kv := databases[d.name]
	var values []string
	switch op {
	case "get":
		if v, ok := kv[key]; ok {
			values = []string{v}
		}
	case "keys":
		for k := range kv {
			if strings.HasPrefix(k, key) {
				values = append(values, k)
			}
		}
		slices.Sort(values)
	case "put":
		for _, pair := range put {
			kv[pair[0]] = pair[1]
		}
	case "delete":
		delete(kv, key)
	default:
		clear(kv)
	}
	done(values, nil)
}

// Close lets go of the database.
func (d Database) Close() { OpenDatabases-- }

// Reload counts one more in Reloads: a fake page is not loaded again.
func Reload() { Reloads++ }

// Reloads is how many times Reload was called since the last Reset.
var Reloads int

// PWA keeps notify for PWASay and returns a function that records what is
// asked for PWAAsked.
func PWA(notify func(kind string, a, b int, text string)) (send func(command string)) {
	pwaNotify = notify
	return func(command string) { pwaAsked = append(pwaAsked, command) }
}

// PWASay tells the application something about its installation or its
// versions, as the page would.
func PWASay(kind string, a, b int, text string) {
	if pwaNotify != nil {
		pwaNotify(kind, a, b, text)
	}
}

// PWAAsked returns what the application asked for since the last Reset.
func PWAAsked() []string { return pwaAsked }

var (
	pwaNotify func(kind string, a, b int, text string)
	pwaAsked  []string
)

// Online reports what SetOnline said last; true at the start.
func Online() bool { return online }

// SetOnline changes what Online reports and tells who listens.
func SetOnline(v bool) {
	if online == v {
		return
	}
	online = v
	ids := make([]int, 0, len(onlineFns))
	for id := range onlineFns {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		if fn, ok := onlineFns[id]; ok {
			fn(v)
		}
	}
}

// OnOnline calls handler when SetOnline changes what Online reports.
func OnOnline(handler func(online bool)) (off func()) {
	onlineSeq++
	id := onlineSeq
	onlineFns[id] = handler
	liveCallbacks++
	return func() {
		if _, ok := onlineFns[id]; ok {
			delete(onlineFns, id)
			liveCallbacks--
		}
	}
}

// Hidden reports Hide.
func Hidden() bool { return Hide }

// StorageGet reads a value kept by StorageSet.
func StorageGet(key string) (string, bool) { v, ok := storage[key]; return v, ok }

// StorageSet keeps a value and reports whether it was stored.
func StorageSet(key, value string) bool { storage[key] = value; return true }

var computed = map[string]string{}

// SetComputed sets what a stylesheet would give to a property on every
// element; "" takes it away.
func SetComputed(property, value string) { computed[property] = value }

// SetNow sets the moment Now returns; 0 is the real one again.
func SetNow(unix int64) { moment = unix }

// SetToday sets the date Today returns.
func SetToday(year, month, day int) { today = [3]int{year, month, day} }

// SetMedia sets the result MatchMedia returns for a query.
func SetMedia(query string, matches bool) {
	changed := media[query] != matches
	media[query] = matches
	if !changed {
		return
	}
	for _, l := range mediaListeners {
		if l.query == query {
			l.handler(matches)
		}
	}
}

// Dispatch calls the listeners for the event on the node and then on each
// ancestor, like a bubbling DOM event.
func (n Node) Dispatch(event string, e Event) {
	e.target, e.stopped = n.p, new(bool)
	for f := n.p; f != nil && !*e.stopped; f = f.parent {
		for _, l := range slices.Clone(f.listeners) {
			if l.event == event {
				l.handler(e)
			}
		}
	}
}

// Key dispatches a keydown event for the given key.
func (n Node) Key(key string) { n.Dispatch("keydown", Event{KeyName: key}) }

// Click dispatches a click event.
func (n Node) Click() { n.Dispatch("click", Event{}) }

// Find returns the first descendant element whose data-testid equals id.
func (n Node) Find(id string) (Node, bool) {
	found := n.p.find(func(c *fakeNode) bool { return c.attr("data-testid") == id })
	return Node{found}, found != nil
}

// ByClass returns the descendant elements that have the CSS class, in
// document order.
func (n Node) ByClass(class string) []Node {
	var out []Node
	var walk func(f *fakeNode)
	walk = func(f *fakeNode) {
		for _, c := range f.children {
			if c.kind == kindElement && slices.Contains(strings.Fields(c.attr("class")), class) {
				out = append(out, Node{c})
			}
			walk(c)
		}
	}
	walk(n.p)
	return out
}

// HasClass reports whether the element has the CSS class.
func (n Node) HasClass(class string) bool {
	return slices.Contains(strings.Fields(n.p.attr("class")), class)
}

// Tag returns the element's tag name.
func (n Node) Tag() string { return n.p.tag }

// HasAttr reports whether the element has the attribute, even if empty.
func (n Node) HasAttr(name string) bool { return n.p.has(name) }

// Attr returns the value of an HTML attribute, or "".
func (n Node) Attr(name string) string { return n.p.attr(name) }

// Text returns the concatenated text of the node and its descendants.
func (n Node) Text() string {
	var b strings.Builder
	n.p.writeText(&b)
	return b.String()
}

// HTML serializes the node the way outerHTML would.
func (n Node) HTML() string {
	var b strings.Builder
	n.p.writeHTML(&b)
	return b.String()
}

func (f *fakeNode) has(name string) bool {
	return slices.ContainsFunc(f.attrs, func(a pair) bool { return a.name == name })
}

func (f *fakeNode) attr(name string) string {
	for _, a := range f.attrs {
		if a.name == name {
			return a.value
		}
	}
	return ""
}

func (f *fakeNode) find(match func(*fakeNode) bool) *fakeNode {
	for _, c := range f.children {
		if c.kind == kindElement && match(c) {
			return c
		}
		if found := c.find(match); found != nil {
			return found
		}
	}
	return nil
}

func (f *fakeNode) writeText(b *strings.Builder) {
	if f.kind == kindText {
		b.WriteString(f.text)
	}
	for _, c := range f.children {
		c.writeText(b)
	}
}

var escaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")

func (f *fakeNode) writeHTML(b *strings.Builder) {
	switch f.kind {
	case kindText:
		b.WriteString(escaper.Replace(f.text))
		return
	case kindComment:
		b.WriteString("<!--" + f.text + "-->")
		return
	case kindElement:
		b.WriteString("<" + f.tag)
		for _, a := range f.attrs {
			b.WriteString(" " + a.name + `="` + escaper.Replace(a.value) + `"`)
		}
		if len(f.styles) > 0 {
			b.WriteString(` style="`)
			for i, s := range f.styles {
				if i > 0 {
					b.WriteString("; ")
				}
				b.WriteString(s.name + ": " + escaper.Replace(s.value))
			}
			b.WriteString(`"`)
		}
		b.WriteString(">")
	}
	for _, c := range f.children {
		c.writeHTML(b)
	}
	if f.kind == kindElement {
		b.WriteString("</" + f.tag + ">")
	}
}

func setPair(list *[]pair, name, value string) {
	for i := range *list {
		if (*list)[i].name == name {
			(*list)[i].value = value
			return
		}
	}
	*list = append(*list, pair{name, value})
}

func pairValue(list []pair, name string) string {
	for _, p := range list {
		if p.name == name {
			return p.value
		}
	}
	return ""
}

func removePair(list *[]pair, name string) {
	*list = slices.DeleteFunc(*list, func(p pair) bool { return p.name == name })
}

var (
	clipboard        string
	clipboardRefused bool
)

// CopyText keeps text where Clipboard returns it and calls done, which may
// be nil, with true, or only calls it with false after RefuseClipboard.
func CopyText(text string, done func(ok bool)) {
	if !clipboardRefused {
		clipboard = text
	}
	if done != nil {
		done(!clipboardRefused)
	}
}

// RefuseClipboard makes CopyText fail, as in a browser that does not let the
// page write to the clipboard, until Reset.
func RefuseClipboard() { clipboardRefused = true }

// Clipboard returns the last text given to CopyText.
func Clipboard() string { return clipboard }

var base string

var hashRoutes bool

// SetHashRoutes says whether the addresses of the pages are kept after a
// "#", as in an application built with -routes hash. Path, PushState and
// ReplaceState work with paths inside the application either way; Href is
// what changes.
func SetHashRoutes(on bool) { hashRoutes = on }

// Base returns the path set with SetBase.
func Base() string { return base }

// SetBase sets the path the application is served from, without a trailing
// slash ("" for the root). Path, PushState and ReplaceState work with paths
// inside the application either way, as they do in the browser.
func SetBase(path string) { base = path }

// Href returns the address to put in a link to a path of the application:
// the path after the base. Other URLs are returned unchanged.
func Href(path string) string {
	if hashRoutes && len(path) > 0 && path[0] == '/' && !strings.HasPrefix(path, "//") && !strings.HasPrefix(path, "/static/") {
		return "#" + path
	}
	if base == "" || len(path) == 0 || path[0] != '/' || (len(path) > 1 && path[1] == '/') {
		return path
	}
	return base + path
}

// Saved is a file given to the user by Download or Save.
type Saved struct{ Name, MIME, Content string }

var downloads []Saved

// Download keeps the file where Downloads returns it.
func Download(name, mime, content string) {
	downloads = append(downloads, Saved{name, mime, content})
}

// Downloads returns the files given to the user since the last Reset.
func Downloads() []Saved { return downloads }

// ReadyCalls counts the calls of Ready.
var ReadyCalls int

// Ready tells the page that the application is on it.
func Ready() { ReadyCalls++ }

// BootPreview shows a moment of the start of an application in a splash
// screen that is only being looked at. The fake keeps it in attributes.
func (n Node) BootPreview(state string, loaded, total int, failure, lang string) {
	n.SetAttr("data-state", state)
	n.SetAttr("data-preview", strconv.Itoa(loaded)+"/"+strconv.Itoa(total)+" "+failure+" "+lang)
}

// Adopted holds the stylesheets added with AdoptStyles and not removed.
var Adopted []string

// AdoptStyles adds a stylesheet to the page from its text and returns the
// function that removes it.
func AdoptStyles(css string) (remove func()) {
	Adopted = append(Adopted, css)
	return func() {
		for i, s := range Adopted {
			if s == css {
				Adopted = append(Adopted[:i], Adopted[i+1:]...)
				return
			}
		}
	}
}
