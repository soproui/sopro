package reactive

// Effect re-runs a function whenever one of its declared sources changes.
type Effect struct {
	fn       func()
	cancels  []func()
	queued   bool
	disposed bool
	gen      uint32
	runs     int
}

// NewEffect runs fn once immediately and again after any of deps changes.
// Dependencies are explicit: reading a signal inside fn does not subscribe.
//
// When sc is non-nil the effect is disposed with the scope. Several changes
// inside one Batch cause a single re-run.
func NewEffect(sc *Scope, fn func(), deps ...Source) *Effect {
	e := newEffect(sc, fn, deps)
	fn()
	return e
}

// newEffect subscribes an effect without running it.
func newEffect(sc *Scope, fn func(), deps []Source) *Effect {
	e := &Effect{fn: fn}
	notify := e.schedule
	for _, d := range deps {
		e.cancels = append(e.cancels, d.Subscribe(notify))
	}
	if sc != nil {
		sc.OnCleanup(e.Dispose)
	}
	return e
}

func (e *Effect) schedule() { enqueue(e) }

// Dispose unsubscribes the effect from its sources. A pending run is dropped.
// Disposing twice is safe.
func (e *Effect) Dispose() {
	if e.disposed {
		return
	}
	e.disposed = true
	for _, cancel := range e.cancels {
		cancel()
	}
	e.cancels = nil
	e.fn = nil
}
