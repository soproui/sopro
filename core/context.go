package core

import "github.com/soproui/sopro/reactive"

// Context is what a component receives when it is mounted: the scope that
// owns its resources and the values provided by its ancestors.
type Context struct {
	scope  *reactive.Scope
	rt     *runtime
	parent *Context
	key    any
	value  any
}

// Scope returns the scope that owns this instance's resources.
func (c *Context) Scope() *reactive.Scope { return c.scope }

// OnCleanup registers fn to run when the instance is unmounted.
func (c *Context) OnCleanup(fn func()) { c.scope.OnCleanup(fn) }

// OnMount registers fn to run once the nodes being mounted are attached to
// the document, which is when focus can be moved and sizes can be read. It
// does not run if the instance is unmounted first.
func (c *Context) OnMount(fn func()) {
	c.rt.pending = append(c.rt.pending, pendingMount{c.scope, fn})
	if c.rt.depth == 0 {
		c.rt.begin()
		c.rt.end()
	}
}

// Child returns a context with its own scope, nested in c's. Dynamic regions
// use it so a part of the tree can be disposed on its own.
func (c *Context) Child() *Context {
	return &Context{scope: c.scope.NewChild(), rt: c.rt, parent: c}
}

// Dispose releases the context's scope.
func (c *Context) Dispose() { c.scope.Dispose() }

// Key identifies a value of type T provided through the Context. Keys are
// compared by identity: declare each one once, as a package-level variable.
type Key[T any] struct{ name string }

// NewKey returns a new key. The name is only for debugging.
func NewKey[T any](name string) *Key[T] { return &Key[T]{name} }

// Provide returns a component that mounts child with value available to it
// and its descendants under key.
func Provide[T any](key *Key[T], value T, child Component) Component {
	return Func(func(ctx *Context) Component {
		return provided{&Context{scope: ctx.scope, rt: ctx.rt, parent: ctx, key: key, value: value}, child}
	})
}

// Use returns the nearest value provided under key.
func Use[T any](ctx *Context, key *Key[T]) (T, bool) {
	for c := ctx; c != nil; c = c.parent {
		if c.key == any(key) {
			return c.value.(T), true
		}
	}
	var zero T
	return zero, false
}
