// Package reactive implements Sopro's reactive core: typed signals, effects
// with explicit dependencies, batching and scopes that own cleanup.
//
// It has no browser dependency and is tested with the native Go toolchain.
// It is not safe for concurrent use; see the scheduler notes.
package reactive

// Source is anything an effect can depend on.
//
// Subscribe registers notify to be called after the source changes and
// returns a function that removes the registration. Cancelling twice is safe.
type Source interface {
	Subscribe(notify func()) (cancel func())
}

type subscriber struct {
	notify func()
	dead   bool
}

// Signal holds a value of type T and notifies subscribers when it changes.
type Signal[T any] struct {
	value T
	equal func(a, b T) bool
	subs  []*subscriber // copy-on-write, so notification can iterate safely
}

func equalComparable[T comparable](a, b T) bool { return a == b }

// NewSignal returns a signal that skips notification when the new value
// equals the current one.
func NewSignal[T comparable](initial T) *Signal[T] {
	return &Signal[T]{value: initial, equal: equalComparable[T]}
}

// NewSignalFunc returns a signal for any type with a custom equality
// function. A nil equal makes every Set notify.
func NewSignalFunc[T any](initial T, equal func(a, b T) bool) *Signal[T] {
	return &Signal[T]{value: initial, equal: equal}
}

// Get returns the current value.
func (s *Signal[T]) Get() T { return s.value }

// Set stores v and notifies subscribers unless v equals the current value.
func (s *Signal[T]) Set(v T) {
	if s.equal != nil && s.equal(s.value, v) {
		return
	}
	s.value = v
	if len(s.subs) == 0 {
		return
	}
	batchDepth++
	defer endBatch()
	for _, sub := range s.subs {
		if !sub.dead {
			sub.notify()
		}
	}
}

// Update sets the signal to fn applied to its current value.
func (s *Signal[T]) Update(fn func(T) T) { s.Set(fn(s.value)) }

// Subscribe implements Source.
func (s *Signal[T]) Subscribe(notify func()) (cancel func()) {
	sub := &subscriber{notify: notify}
	next := make([]*subscriber, len(s.subs)+1)
	copy(next, s.subs)
	next[len(s.subs)] = sub
	s.subs = next
	return func() {
		if sub.dead {
			return
		}
		sub.dead = true
		next := make([]*subscriber, 0, len(s.subs)-1)
		for _, other := range s.subs {
			if other != sub {
				next = append(next, other)
			}
		}
		s.subs = next
	}
}

// Observers reports how many subscriptions are active. It exists so tests can
// assert that disposal leaves nothing behind.
func (s *Signal[T]) Observers() int { return len(s.subs) }
