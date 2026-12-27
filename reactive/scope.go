package reactive

// Scope owns the resources of one mounted instance: effects, event listeners,
// timers and anything else that must be released on unmount.
//
// Scopes form a tree. Disposing a scope disposes its children first.
type Scope struct {
	cleanups []func()
	disposed bool

	parent     *Scope
	lastChild  *Scope
	prev, next *Scope // siblings
}

// NewScope returns an empty root scope.
func NewScope() *Scope { return &Scope{} }

// NewChild returns a scope that is disposed together with s. Disposing the
// child on its own detaches it from s, so long-lived parents do not
// accumulate dead children.
func (s *Scope) NewChild() *Scope {
	c := &Scope{parent: s, prev: s.lastChild}
	if s.disposed {
		c.parent, c.prev, c.disposed = nil, nil, true
		return c
	}
	if s.lastChild != nil {
		s.lastChild.next = c
	}
	s.lastChild = c
	return c
}

// OnCleanup registers fn to run when the scope is disposed. If the scope is
// already disposed, fn runs immediately so the resource cannot leak.
func (s *Scope) OnCleanup(fn func()) {
	if s.disposed {
		fn()
		return
	}
	s.cleanups = append(s.cleanups, fn)
}

// Dispose disposes child scopes, newest first, then runs the registered
// cleanups in reverse order of registration. Disposing twice is safe.
//
// It is a batch: an effect that a cleanup triggers runs when everything was
// released, and not at all when it belongs to what is being disposed.
func (s *Scope) Dispose() {
	if s.disposed {
		return
	}
	s.disposed = true
	// Unlinked first, so a cleanup that panics does not leave a disposed
	// scope where its parent looks for the next one to dispose.
	if p := s.parent; p != nil {
		if s.prev != nil {
			s.prev.next = s.next
		}
		if s.next != nil {
			s.next.prev = s.prev
		} else {
			p.lastChild = s.prev
		}
		s.parent, s.prev, s.next = nil, nil, nil
	}
	batchDepth++
	done := false
	defer func() { leave(done) }()
	for s.lastChild != nil {
		s.lastChild.Dispose() // unlinks itself
	}
	cleanups := s.cleanups
	s.cleanups = nil
	for i := len(cleanups) - 1; i >= 0; i-- {
		cleanups[i]()
	}
	done = true
}

// Disposed reports whether Dispose has been called.
func (s *Scope) Disposed() bool { return s.disposed }
