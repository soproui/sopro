package reactive

// Value is a readable reactive value: a Signal or a Computed.
type Value[T any] interface {
	Source
	Get() T
}

// Computed is a read-only value derived from other sources.
type Computed[T any] struct {
	s     Signal[T]
	level int
}

// NewComputed returns a value that is recalculated by fn whenever one of
// deps changes. Dependents are notified only when the result differs.
//
// It is evaluated eagerly. When sc is non-nil the computation stops when the
// scope is disposed.
func NewComputed[T comparable](sc *Scope, fn func() T, deps ...Source) *Computed[T] {
	return NewComputedFunc(sc, fn, equalComparable[T], deps...)
}

// NewComputedFunc is NewComputed for any type, with a custom equality
// function. A nil equal notifies dependents on every recalculation.
func NewComputedFunc[T any](sc *Scope, fn func() T, equal func(a, b T) bool, deps ...Source) *Computed[T] {
	c := &Computed[T]{}
	c.s.value = fn()
	c.s.equal = equal
	// Created without the initial run: the value was just calculated.
	c.level = newEffect(sc, func() { c.s.Set(fn()) }, deps).level
	return c
}

// Get returns the current value.
func (c *Computed[T]) Get() T { return c.s.value }

func (c *Computed[T]) depth() int { return c.level }

// Subscribe implements Source.
func (c *Computed[T]) Subscribe(notify func()) (cancel func()) { return c.s.Subscribe(notify) }

// Observers reports how many subscriptions are active.
func (c *Computed[T]) Observers() int { return c.s.Observers() }
