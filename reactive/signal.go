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

// subscribers is the list of who follows a source. It is not generic, so
// that its code exists once and not once per type of signal.
//
// Subscribing appends and canceling only marks, so both cost the same
// however many subscribers there are; the marked ones are swept when they
// are more than half of the list. Neither disturbs a notification that is
// going through the list: it has its length from before, an append does not
// touch what is before that, and nothing is swept while it runs.
type subscribers struct {
	list      []*subscriber
	dead      int // marked, not yet swept
	notifying int // notifications going through the list
}

func (l *subscribers) add(notify func()) (cancel func()) {
	sub := &subscriber{notify: notify}
	l.list = append(l.list, sub)
	return func() {
		if sub.dead {
			return
		}
		sub.dead, sub.notify = true, nil
		l.dead++
		l.sweep()
	}
}

// sweep takes the canceled subscribers out, in place and keeping the order
// of the others, when it is worth it and safe.
func (l *subscribers) sweep() {
	if l.notifying > 0 || l.dead*2 <= len(l.list) {
		return
	}
	live := l.list[:0]
	for _, sub := range l.list {
		if !sub.dead {
			live = append(live, sub)
		}
	}
	clear(l.list[len(live):]) // let go of the ones swept
	l.list, l.dead = live, 0
	if len(live) == 0 {
		l.list = nil
	}
}

// notify calls every subscriber there was when it began, inside a batch.
func (l *subscribers) notify() {
	if len(l.list) == l.dead {
		return
	}
	l.notifying++
	batchDepth++
	defer l.notified()
	for _, sub := range l.list {
		if !sub.dead {
			sub.notify()
		}
	}
}

func (l *subscribers) notified() {
	l.notifying--
	l.sweep()
	endBatch()
}

// Signal holds a value of type T and notifies subscribers when it changes.
type Signal[T any] struct {
	value T
	equal func(a, b T) bool
	subs  subscribers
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
	s.subs.notify()
}

// Update sets the signal to fn applied to its current value.
func (s *Signal[T]) Update(fn func(T) T) { s.Set(fn(s.value)) }

// Subscribe implements Source.
func (s *Signal[T]) Subscribe(notify func()) (cancel func()) { return s.subs.add(notify) }

// Observers reports how many subscriptions are active. It exists so tests can
// assert that disposal leaves nothing behind.
func (s *Signal[T]) Observers() int { return len(s.subs.list) - s.subs.dead }
