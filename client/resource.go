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
	err    error
	seq    int
	cancel func()
	closed bool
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
	}
	if sc != nil {
		sc.OnCleanup(r.Close)
	}
	reactive.NewEffect(sc, r.Reload, deps...)
	return r
}

// State returns the load state as a reactive value.
func (r *Resource[T]) State() reactive.Value[State] { return r.state }

// Data returns the last successfully loaded value as a reactive value.
// It keeps the previous value while a new load is in flight or has failed.
func (r *Resource[T]) Data() reactive.Value[T] { return r.data }

// Err returns the error of the last load when the state is Failed.
func (r *Resource[T]) Err() error { return r.err }

// Reload starts a new load, canceling the one in flight.
func (r *Resource[T]) Reload() {
	if r.closed {
		return
	}
	r.abort()
	r.seq++
	seq := r.seq
	r.err = nil
	r.state.Set(Loading)
	settled := false
	cancel := r.load(func(v T, err error) {
		if seq != r.seq || r.closed || settled {
			return
		}
		settled = true
		r.cancel = nil
		reactive.Batch(func() {
			if err != nil {
				r.err = err
				r.state.Set(Failed)
				return
			}
			r.data.Set(v)
			r.state.Set(Ready)
		})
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
	r.err = nil
	reactive.Batch(func() {
		r.data.Set(v)
		r.state.Set(Ready)
	})
}

// Close cancels the load in flight and ignores further reloads.
func (r *Resource[T]) Close() {
	r.abort()
	r.closed = true
}

func (r *Resource[T]) abort() {
	if cancel := r.cancel; cancel != nil {
		r.cancel = nil
		cancel()
	}
}
