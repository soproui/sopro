package core

import (
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
)

type provided struct {
	ctx   *Context
	child Component
}

//go:noinline
func (p provided) Mount(*Context) dom.Node { return MountChild(p.ctx, p.child) }

// If mounts then while cond is true and otherwise while it is false. Either
// may be nil. Only this region changes when cond flips: the outgoing branch
// is unmounted and its resources released, and the incoming one is mounted
// fresh at the same position.
func If(cond reactive.Value[bool], then, otherwise Component) Component {
	return Switch(cond, func(on bool) Component {
		if on {
			return then
		}
		return otherwise
	})
}

// Switch mounts render(value) and replaces it whenever value changes: the
// outgoing content is unmounted and its resources released, and the new
// content is mounted fresh at the same position. render may return nil.
func Switch[T comparable](value reactive.Value[T], render func(T) Component) Component {
	return SwitchFunc(value, equal[T], render)
}

// SwitchFunc is Switch for a value that cannot be compared with ==, such as
// a struct with a slice in it: same tells whether two values are the same,
// and the content is replaced when they are not.
func SwitchFunc[T any](value reactive.Value[T], same func(a, b T) bool, render func(T) Component) Component {
	return &switchComponent[T]{value, same, render}
}

func equal[T comparable](a, b T) bool { return a == b }

type switchComponent[T any] struct {
	value  reactive.Value[T]
	same   func(a, b T) bool
	render func(T) Component
}

//go:noinline
func (c *switchComponent[T]) Mount(ctx *Context) dom.Node {
	frag := dom.Fragment()
	anchor := dom.Comment("") // marks where the content goes
	frag.AppendChild(anchor)

	var (
		mounted bool
		last    T
		branch  *Context
		nodes   []dom.Node
	)
	hide := func() {
		for _, n := range nodes {
			n.Remove()
		}
		nodes = nil
		if branch != nil {
			branch.Dispose()
			branch = nil
		}
	}
	reactive.NewEffect(ctx.scope, settled(func() {
		v := c.value.Get()
		if mounted && c.same(v, last) {
			return
		}
		mounted, last = true, v
		hide()
		comp := c.render(v)
		if comp == nil {
			return
		}
		ctx.rt.begin()
		defer ctx.rt.end()
		branch = ctx.Child()
		n := comp.Mount(branch)
		nodes = Nodes(n)
		// The anchor sits in frag during Mount and in the real parent later.
		parent, _ := anchor.Parent()
		parent.InsertBefore(n, anchor)
	}), c.value)
	ctx.OnCleanup(func() {
		hide()
		anchor.Remove()
	})
	return frag
}

// settled returns fn made safe against itself: what fn mounts may change
// the very value fn follows, which would run fn again in the middle of its
// own work. That run waits for the one going on to end, and happens then.
func settled(fn func()) func() {
	running, again := false, false
	return func() {
		if running {
			again = true
			return
		}
		running = true
		defer func() { running = false }()
		for {
			again = false
			fn()
			if !again {
				return
			}
		}
	}
}

// For mounts one instance of render(item) per element of items, keyed by
// key(item). When the list changes:
//
//   - items whose key is still present keep their DOM node, state and focus,
//     and are moved if their position changed;
//   - an item whose key is present but whose value differs (!=) is
//     re-rendered in place;
//   - new keys are mounted and missing keys unmounted.
//
// Keys must be unique within the list: of two items with the same key the
// second is left out, and the console says so. Each item must render exactly one
// node (an element), so it can be moved as a unit.
func For[T comparable, K comparable](items reactive.Value[[]T], key func(T) K, render func(T) Component) Component {
	return ForFunc(items, key, equal[T], render)
}

// ForFunc is For for items that cannot be compared with ==, such as a
// struct with a slice in it: same tells whether an item is what it was, and
// one that is not is rendered again. Comparing a version is enough when the
// data has one:
//
//	core.ForFunc(groups, groupID, func(a, b Group) bool { return a.Version == b.Version }, groupRow)
func ForFunc[T any, K comparable](items reactive.Value[[]T], key func(T) K, same func(a, b T) bool, render func(T) Component) Component {
	return &forComponent[T, K]{items, key, same, render}
}

type forComponent[T any, K comparable] struct {
	items  reactive.Value[[]T]
	key    func(T) K
	same   func(a, b T) bool
	render func(T) Component
}

type forItem[T any] struct {
	value T
	ctx   *Context
	node  dom.Node
	pos   int // index among the items kept from the previous list; -1 if new
}

//go:noinline
func (c *forComponent[T, K]) Mount(ctx *Context) dom.Node {
	frag := dom.Fragment()
	anchor := dom.Comment("") // marks the end of the list
	frag.AppendChild(anchor)

	var current []*forItem[T]
	byKey := map[K]*forItem[T]{}

	create := func(v T) *forItem[T] {
		ictx := ctx.Child()
		n := MountChild(ictx, c.render(v))
		if n.IsFragment() {
			panic("core.For: each item must render exactly one node")
		}
		return &forItem[T]{v, ictx, n, -1}
	}
	destroy := func(it *forItem[T]) {
		it.node.Remove()
		it.ctx.Dispose()
	}

	reactive.NewEffect(ctx.scope, settled(func() {
		ctx.rt.begin()
		defer ctx.rt.end()
		list := c.items.Get()
		parent, _ := anchor.Parent()

		next := make([]*forItem[T], 0, len(list))
		nextByKey := make(map[K]*forItem[T], len(list))
		for _, v := range list {
			k := c.key(v)
			if _, dup := nextByKey[k]; dup {
				// Data that repeats a key, as a server may send, does not
				// take the screen down: the first item of the key stays
				// and the console says so.
				println("sopro: core.For: an item with a key that is already in the list was left out")
				continue
			}
			it := byKey[k]
			switch {
			case it == nil:
				it = create(v) // placed below
			case !c.same(it.value, v):
				fresh := create(v)
				parent.InsertBefore(fresh.node, it.node)
				destroy(it)
				it = fresh
			}
			next, nextByKey[k] = append(next, it), it
		}

		// Unmount what is gone. What remains keeps its relative DOM order,
		// which is recorded in pos so that no DOM read is needed below.
		kept := current[:0]
		for _, it := range current {
			if now := nextByKey[c.key(it.value)]; now != nil {
				now.pos = len(kept)
				kept = append(kept, now)
			} else {
				destroy(it)
			}
		}

		// Items in the common prefix and suffix are already in place.
		start, end, keptEnd := 0, len(next), len(kept)
		for start < keptEnd && start < end && kept[start] == next[start] {
			start++
		}
		for end > start && keptEnd > start && kept[keptEnd-1] == next[end-1] {
			end--
			keptEnd--
		}
		if start < end {
			// Among the rest, the longest run of items that are already in
			// the right relative order stays where it is; only the others
			// are moved (or, for new items, inserted). Swapping two rows
			// moves two nodes, whatever the length of the list.
			order := make([]int, end-start)
			for i := range order {
				order[i] = next[start+i].pos
			}
			stay := longestIncreasing(order)
			ref := anchor
			if end < len(next) {
				ref = next[end].node
			}
			for i := end - 1; i >= start; i-- {
				node := next[i].node
				if !stay[i-start] {
					parent.InsertBefore(node, ref)
				}
				ref = node
			}
		}

		clear(current)
		current, byKey = next, nextByKey
	}), c.items)

	ctx.OnCleanup(func() {
		// Item scopes are children of ctx's scope and are already disposed.
		for _, it := range current {
			it.node.Remove()
		}
		anchor.Remove()
	})
	return frag
}

// longestIncreasing marks the elements of seq that belong to one longest
// strictly increasing subsequence. Negative elements never belong to it.
func longestIncreasing(seq []int) []bool {
	tails := make([]int, 0, len(seq)) // tails[k]: index of the smallest tail of a run of length k+1
	prev := make([]int, len(seq))
	for i, v := range seq {
		if v < 0 {
			continue
		}
		lo, hi := 0, len(tails)
		for lo < hi {
			if mid := (lo + hi) / 2; seq[tails[mid]] < v {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		prev[i] = -1
		if lo > 0 {
			prev[i] = tails[lo-1]
		}
		if lo == len(tails) {
			tails = append(tails, i)
		} else {
			tails[lo] = i
		}
	}
	in := make([]bool, len(seq))
	if len(tails) > 0 {
		for i := tails[len(tails)-1]; i >= 0; i = prev[i] {
			in[i] = true
		}
	}
	return in
}
