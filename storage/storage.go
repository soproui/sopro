// Package storage keeps what an application wants to find again: a Box for
// small things read at once, in the memory of the page, in localStorage or
// in sessionStorage, and a Database, in IndexedDB, for what is large or
// must not make the page wait.
//
// The two do not pretend to be one: a Box answers on the spot and holds a
// few megabytes of text at most; a Database answers later, through a
// callback, and holds as much as the browser grants the origin.
//
// Everything kept here can be read by every script of the origin, and by
// whoever uses the machine. Never keep credentials or tokens.
package storage

import (
	"errors"
	"strconv"
	"strings"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/json"
	"github.com/soproui/sopro/reactive"
)

var (
	// ErrFull means the browser has no room left for the origin.
	ErrFull = errors.New("storage: no room left")
	// ErrUnavailable means the browser refuses to store, as some do in
	// private windows or when the user blocked the site's data.
	ErrUnavailable = errors.New("storage: unavailable")
)

const (
	inMemory = iota
	inLocal
	inSession
)

// Box is a small store of texts under keys that answers at once.
type Box struct {
	kind   int
	prefix string
	memory map[string]string
	marks  map[string]string // of a box in memory: what Migrate keeps
}

// Local returns the box of a namespace in localStorage, which stays until
// it is cleared and is shared by the tabs of the origin. The namespace
// keeps the keys of one application, or of one part of it, apart from the
// others on the same origin.
//
//	prefs := storage.Local("billing")
//	prefs.Set("density", "compact")
func Local(namespace string) *Box { return &Box{kind: inLocal, prefix: namespace + ":"} }

// Session returns the box of a namespace in sessionStorage, which belongs
// to one tab and ends with it.
func Session(namespace string) *Box { return &Box{kind: inSession, prefix: namespace + ":"} }

// Memory returns a box that lives in the page and is gone with it: for
// tests, and for the place of a box where nothing should be left behind.
func Memory() *Box { return &Box{memory: map[string]string{}} }

// Get reads the text under key, and reports whether there is one.
func (b *Box) Get(key string) (string, bool) {
	if b.kind == inMemory {
		v, ok := b.memory[b.prefix+key]
		return v, ok
	}
	return dom.BoxGet(b.kind == inSession, b.prefix+key)
}

// Set keeps a text under key. It fails with ErrFull or ErrUnavailable, and
// then what was under the key is still there.
func (b *Box) Set(key, value string) error {
	if b.kind == inMemory {
		b.memory[b.prefix+key] = value
		return nil
	}
	switch dom.BoxSet(b.kind == inSession, b.prefix+key, value) {
	case dom.BoxKept:
		return nil
	case dom.BoxFull:
		return ErrFull
	}
	return ErrUnavailable
}

// Delete forgets a key.
func (b *Box) Delete(key string) {
	if b.kind == inMemory {
		delete(b.memory, b.prefix+key)
		return
	}
	dom.BoxDelete(b.kind == inSession, b.prefix+key)
}

// Keys lists the keys of the namespace, in no particular order.
func (b *Box) Keys() []string {
	var keys []string
	if b.kind == inMemory {
		for k := range b.memory {
			if strings.HasPrefix(k, b.prefix) {
				keys = append(keys, k)
			}
		}
	} else {
		keys = dom.BoxKeys(b.kind == inSession, b.prefix)
	}
	for i, k := range keys {
		keys[i] = k[len(b.prefix):]
	}
	return keys
}

// Clear forgets every key of the namespace, and nothing of the others.
func (b *Box) Clear() {
	for _, k := range b.Keys() {
		b.Delete(k)
	}
}

// Migrate brings what an older release of the application left in the box
// to the layout of this one. version is the layout the code expects, 1 or
// more; when the box holds an older one, change is called with it, 0 for a
// box that never had a version, and then the box is marked as current. A
// box that is already current, or newer, is left alone.
//
//	prefs.Migrate(2, func(from int) {
//		if v, ok := prefs.Get("dense"); ok { // 1 kept a yes or no
//			prefs.Set("density", map[string]string{"true": "compact"}[v])
//			prefs.Delete("dense")
//		}
//	})
func (b *Box) Migrate(version int, change func(from int)) {
	mark := &Box{kind: b.kind, memory: b.memory, prefix: strings.TrimSuffix(b.prefix, ":") + "#"}
	if b.kind == inMemory {
		// A box in memory has no namespace to keep the mark apart from
		// its keys: the mark has a place of its own.
		if b.marks == nil {
			b.marks = map[string]string{}
		}
		mark.memory = b.marks
	}
	from := 0
	if v, ok := mark.Get("version"); ok {
		from, _ = strconv.Atoi(v)
	}
	if from < version {
		change(from)
		mark.Set("version", strconv.Itoa(version))
	}
}

// Read decodes the JSON under key into a T. It reports false when the key
// is absent or what is there does not decode.
func Read[T any, P interface {
	*T
	json.Unmarshaler
}](b *Box, key string) (T, bool) {
	var v T
	text, ok := b.Get(key)
	if !ok || json.Unmarshal(text, P(&v)) != nil {
		var zero T
		return zero, false
	}
	return v, true
}

// Write keeps v under key as JSON.
func Write(b *Box, key string, v json.Marshaler) error { return b.Set(key, json.Marshal(v)) }

// Keep ties a signal to a key of a box: the signal takes what is stored,
// when something is, and from then on what the signal becomes is stored.
// It is how a preference survives the page.
//
//	density := reactive.NewSignal("comfortable")
//	storage.Keep(sc, prefs, "density", density)
func Keep(sc *reactive.Scope, b *Box, key string, s *reactive.Signal[string]) {
	if v, ok := b.Get(key); ok {
		s.Set(v)
	}
	first := true
	reactive.NewEffect(sc, func() {
		if first {
			first = false
			return
		}
		b.Set(key, s.Get())
	}, s)
}
