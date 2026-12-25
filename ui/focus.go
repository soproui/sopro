package ui

import (
	"strconv"

	"github.com/soproui/sopro/dom"
)

var idSeq int

// NewID returns a document-unique id with the given prefix, for attributes
// that reference another element, such as aria-labelledby.
func NewID(prefix string) string {
	idSeq++
	return prefix + "-" + strconv.Itoa(idSeq)
}

// FocusFirst moves focus to the first focusable descendant of container and
// reports whether there was one.
func FocusFirst(container dom.Node) bool {
	f := container.Focusables()
	if len(f) == 0 {
		return false
	}
	f[0].Focus()
	return true
}

// MoveFocus moves focus delta positions among the focusable descendants of
// container, wrapping at the ends. With no focused descendant it goes to the
// first one (or the last, for a negative delta).
func MoveFocus(container dom.Node, delta int) { moveFocus(container.Focusables(), delta) }

func moveFocus(f []dom.Node, delta int) {
	if len(f) == 0 {
		return
	}
	next := 0
	if delta < 0 {
		next = len(f) - 1
	}
	if active, ok := dom.ActiveElement(); ok {
		for i, n := range f {
			if n.Equal(active) {
				next = ((i+delta)%len(f) + len(f)) % len(f)
				break
			}
		}
	}
	f[next].Focus()
}

// TrapTab keeps keyboard focus inside container. Call it from a keydown
// handler when the key is "Tab": at either end of the container it wraps
// focus around and cancels the browser's default move.
func TrapTab(e dom.Event, container dom.Node) {
	f := container.Focusables()
	if len(f) == 0 {
		e.PreventDefault()
		return
	}
	active, ok := dom.ActiveElement()
	first, last := f[0], f[len(f)-1]
	switch {
	case !ok || !container.Contains(active):
		first.Focus()
	case e.ShiftKey() && active.Equal(first):
		last.Focus()
	case !e.ShiftKey() && active.Equal(last):
		first.Focus()
	default:
		return
	}
	e.PreventDefault()
}
