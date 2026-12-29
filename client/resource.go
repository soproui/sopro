package client

import "github.com/soproui/sopro/reactive"

// State is where a Resource is in its life.
type State int

const (
	Loading State = iota // a load is in flight; Data still holds the previous value
	Ready                // the last load succeeded
	Failed               // the last load failed; see Err
)

// Resource is a reactive view of an asynchronous load.
type Resource[T any] struct {
	load   func(done func(T, error)) (cancel func())
	state  *reactive.Signal[State]
	data   *reactive.Signal[T]
	err    *reactive.Signal[error]
	quiet  *reactive.Signal[bool]
	seq    int
	cancel func()
	closed bool
	still  bool          // set by Quiet
	after  []func(error) // waiting for the load in flight
	fail   func(error)   // set by OnRefreshError
}

// NewResource starts load and tracks its outcome. It loads again whenever
// one of deps changes and whenever Reload is called.
//
// load receives the callback to call with the result and returns the
// function that cancels the request, which is what Get and Send return:
//
//	customers := client.NewResource(ctx.Scope(), func(done func(client.Page[Customer], error)) func() {
//		return client.Get(api, "/customers?"+query.Get().Encode(), done)
//	}, query)
//
// Starting a load cancels the one in flight, and a response that arrives
// for a superseded load is discarded, so results cannot land out of order.
// Disposing sc cancels the load in flight and stops the resource.
func NewResource[T any](sc *reactive.Scope, load func(done func(T, error)) (cancel func()), deps ...reactive.Source) *Resource[T] {
	var zero T
	r := &Resource[T]{
		load:  load,
		state: reactive.NewSignal(Loading),
		data:  reactive.NewSignalFunc(zero, nil),
		quiet: reactive.NewSignal(false),
		err:   reactive.NewSignalFunc[error](nil, nil),
	}
	if sc != nil {
		sc.OnCleanup(r.Close)
	}
	reactive.NewEffect(sc, func() {
		if r.still {
			r.Refresh()
		} else {
			r.Reload()
		}
	}, deps...)
	return r
}

// Quiet makes a change of a dependency load again as Refresh does, with what
// is shown staying until the answer arrives:
//
//	files := client.NewResource(sc, load, folder).Quiet()
func (r *Resource[T]) Quiet() *Resource[T] { r.still = true; return r }

// OnRefreshError sets what is called when a Refresh fails, which the state
// does not tell: a message that what is on screen is old. A failure of the
// load that fills the screen is of the state.
func (r *Resource[T]) OnRefreshError(fn func(err error)) *Resource[T] { r.fail = fn; return r }

// State returns the load state as a reactive value.
func (r *Resource[T]) State() reactive.Value[State] { return r.state }

// Data returns the last successfully loaded value as a reactive value.
// It keeps the previous value while a new load is in flight or has failed.
func (r *Resource[T]) Data() reactive.Value[T] { return r.data }

// Err returns the error of the last load when the state is Failed, or that of
// the last Refresh when it failed; it is nil after one that did not.
func (r *Resource[T]) Err() error { return r.err.Get() }

// LastError is Err as a reactive value.
func (r *Resource[T]) LastError() reactive.Value[error] { return r.err }

// Reload starts a new load, canceling the one in flight.
func (r *Resource[T]) Reload() { r.start(false) }

// Refresh loads again without leaving the state Ready, for a screen that
// asks from time to time: nothing flickers, and what is shown changes when
// the answer arrives. When it fails, what is shown stays and Err says why.
// Before the first load has succeeded it does what Reload does.
//
//	ui.Every(ctx.Scope(), 5000, metrics.Refresh)
func (r *Resource[T]) Refresh() { r.start(r.state.Get() == Ready) }

// RefreshThen is Refresh with a function called once when the answer is in,
// after Data has it, to free a button or say what changed. When another load
// takes the place of this one, done gets the outcome of that one; a resource
// that is closed calls nothing.
func (r *Resource[T]) RefreshThen(done func(err error)) {
	if !r.closed {
		r.after = append(r.after, done)
		r.Refresh()
	}
}

// settled calls what waited for the load.
func (r *Resource[T]) settled(err error) {
	waiting := r.after
	r.after = nil
	for _, done := range waiting {
		done(err)
	}
}

// Refreshing is true while a Refresh is in flight.
func (r *Resource[T]) Refreshing() reactive.Value[bool] { return r.quiet }

func (r *Resource[T]) start(quiet bool) {
	if r.closed {
		return
	}
	r.abort()
	r.seq++
	seq := r.seq
	if !quiet {
		r.clearErr()
		r.state.Set(Loading)
	}
	r.quiet.Set(quiet)
	settled := false
	cancel := r.load(func(v T, err error) {
		if seq != r.seq || r.closed || settled {
			return
		}
		settled = true
		r.cancel = nil
		reactive.Batch(func() {
			r.quiet.Set(false)
			if err != nil {
				r.err.Set(err)
			} else {
				r.clearErr()
			}
			if err != nil {
				if !quiet {
					r.state.Set(Failed)
				}
				return
			}
			r.data.Set(v)
			r.state.Set(Ready)
		})
		if err != nil && quiet && r.fail != nil {
			r.fail(err)
		}
		r.settled(err)
	})
	if !settled && seq == r.seq {
		r.cancel = cancel
	}
}

// Set replaces the data locally, without a request, and marks the resource
// Ready. It cancels a load in flight.
func (r *Resource[T]) Set(v T) {
	if r.closed {
		return
	}
	r.abort()
	r.seq++
	reactive.Batch(func() {
		r.clearErr()
		r.quiet.Set(false)
		r.data.Set(v)
		r.state.Set(Ready)
	})
	r.settled(nil)
}

func (r *Resource[T]) clearErr() {
	if r.err.Get() != nil {
		r.err.Set(nil)
	}
}

// Close cancels the load in flight and ignores further reloads.
func (r *Resource[T]) Close() {
	r.abort()
	r.quiet.Set(false)
	r.closed = true
	r.after = nil
}

func (r *Resource[T]) abort() {
	if cancel := r.cancel; cancel != nil {
		r.cancel = nil
		cancel()
	}
}
