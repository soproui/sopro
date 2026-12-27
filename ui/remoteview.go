package ui

import (
	"maps"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
)

// RemoteQuery is what a RemoteView asks its server for: one page of a list
// that is searched, filtered and sorted there.
type RemoteQuery struct {
	Page     int // 1-based
	PageSize int // 0 leaves it to the server
	Search   string
	Sort     SortBy
	// Filters holds the filters that have a value, by field.
	Filters map[string]string
}

func (q RemoteQuery) same(o RemoteQuery) bool {
	return q.Page == o.Page && q.PageSize == o.PageSize && q.Search == o.Search && q.Sort == o.Sort &&
		maps.Equal(q.Filters, o.Filters)
}

// RemoteView is a list that lives on a server: the page shown, the order,
// the search and the filters are sent to it, and it answers with the rows
// of that page and how many rows the whole list has. It has the names of
// DataView, which does the same to rows held in memory, so that a screen
// changes from one to the other without changing its grid.
type RemoteView[T any] struct {
	load    func(q RemoteQuery, done func(rows []T, total int, err error)) (cancel func())
	search  *reactive.Signal[string]
	filters map[string]*reactive.Signal[string]
	sort    *reactive.Signal[SortBy]
	page    *reactive.Signal[int]
	size    *reactive.Signal[int]

	rows    *reactive.Signal[[]T]
	total   *reactive.Signal[int]
	pages   *reactive.Signal[int]
	loading *reactive.Signal[bool]
	failed  *reactive.Signal[bool]
	more    *reactive.Signal[bool]
	query   *reactive.Signal[RemoteQuery]
	err     error

	endless bool
	delay   int
	// quiet is set while the view changes the page itself, which is not a
	// reason to ask again.
	quiet bool
	// asked is whether a request has been sent, and force whether the next
	// one goes even for the query already shown.
	asked, force bool
	seq          int
	wait, cancel func()
	closed       bool
}

// NewRemoteView returns a view of a list on a server. load asks for one
// page: it calls done with the rows, the number of rows of the whole list
// and the error, and returns what cancels the request, as client.Get does:
//
//	list := ui.NewRemoteView(ctx.Scope(), func(q ui.RemoteQuery, done func([]Customer, int, error)) func() {
//		return client.Get(api, "/customers?"+encode(q), func(p client.Page[Customer], err error) {
//			done(p.Items, p.Total, err)
//		})
//	})
//
// The first request leaves when the code that created the view has
// finished, so what is set right after, such as a page read from the
// address, is part of it. After that a change asks again, once: the
// request in flight is canceled, an answer that comes late is ignored, and
// nothing is asked for the query already shown. A new search, filter or
// order goes back to the first page.
//
// The view lives as long as sc, the scope of the screen that shows it.
func NewRemoteView[T any](sc *reactive.Scope, load func(q RemoteQuery, done func(rows []T, total int, err error)) (cancel func())) *RemoteView[T] {
	v := &RemoteView[T]{
		load:    load,
		search:  reactive.NewSignal(""),
		filters: map[string]*reactive.Signal[string]{},
		sort:    reactive.NewSignal(SortBy{}),
		page:    reactive.NewSignal(1),
		size:    reactive.NewSignal(0),
		rows:    reactive.NewSignalFunc[[]T](nil, func(a, b []T) bool { return false }),
		total:   reactive.NewSignal(0),
		pages:   reactive.NewSignal(1),
		loading: reactive.NewSignal(true),
		failed:  reactive.NewSignal(false),
		more:    reactive.NewSignal(false),
		query:   reactive.NewSignalFunc(RemoteQuery{}, RemoteQuery.same),
		delay:   300,
	}
	v.search.Subscribe(func() { v.changed(v.delay) })
	v.sort.Subscribe(func() { v.changed(0) })
	v.size.Subscribe(func() { v.changed(0) })
	v.page.Subscribe(func() {
		if !v.quiet {
			v.arm(0)
		}
	})
	if sc != nil {
		sc.OnCleanup(v.close)
	}
	v.arm(0)
	return v
}

// PageSize sets how many rows a page has.
func (v *RemoteView[T]) PageSize(rows int) *RemoteView[T] { v.size.Set(rows); return v }

// Delay sets how long the search and the filters have to be quiet before
// the server is asked, in milliseconds: 300 until this is called. The
// page and the order never wait.
func (v *RemoteView[T]) Delay(ms int) *RemoteView[T] { v.delay = ms; return v }

// Endless makes the rows add up: each page asked for joins the ones
// before, for a list that grows as the user reaches its end. More asks for
// the next page, and a new search, filter or order starts over.
func (v *RemoteView[T]) Endless() *RemoteView[T] { v.endless = true; return v }

// Search is the text searched for. Bind it to an input.
func (v *RemoteView[T]) Search() *reactive.Signal[string] { return v.search }

// Filter is the filter of a field: what is sent for it, "" for none.
func (v *RemoteView[T]) Filter(field string) *reactive.Signal[string] {
	f := v.filters[field]
	if f == nil {
		f = reactive.NewSignal("")
		v.filters[field] = f
		f.Subscribe(func() { v.changed(v.delay) })
	}
	return f
}

// Sort is the order of the list. Give it to DataGrid.Sort.
func (v *RemoteView[T]) Sort() *reactive.Signal[SortBy] { return v.sort }

// Page is the page shown, 1-based. Give it to Pagination with Pages.
func (v *RemoteView[T]) Page() *reactive.Signal[int] { return v.page }

// Pages is how many pages the list has, at least 1.
func (v *RemoteView[T]) Pages() reactive.Value[int] { return v.pages }

// Rows are the rows of the page shown or, for an endless view, of every
// page asked for so far. They stay while another page is on its way.
func (v *RemoteView[T]) Rows() reactive.Value[[]T] { return v.rows }

// Count is how many rows the whole list has, as the server last said.
func (v *RemoteView[T]) Count() reactive.Value[int] { return v.total }

// Loading is true while the server has not answered. Give it to
// DataGrid.Busy.
func (v *RemoteView[T]) Loading() reactive.Value[bool] { return v.loading }

// Failed is true when the last request failed; Err is its error. The rows
// of before stay.
func (v *RemoteView[T]) Failed() reactive.Value[bool] { return v.failed }

// Err is the error of the last request, or nil.
func (v *RemoteView[T]) Err() error { return v.err }

// Query is the last query sent to the server: follow it to keep the
// address of the page in step with the list.
func (v *RemoteView[T]) Query() reactive.Value[RemoteQuery] { return v.query }

// HasMore is true while an endless view has not shown the whole list.
func (v *RemoteView[T]) HasMore() reactive.Value[bool] { return v.more }

// More asks for the next page of an endless view. It does nothing while a
// request is in flight or when the whole list is shown.
func (v *RemoteView[T]) More() {
	if v.endless && v.more.Get() && !v.loading.Get() {
		v.loading.Set(true) // from now, so that a second call waits for this one
		v.page.Set(v.page.Get() + 1)
	}
}

// Reload asks the server again for what is shown, after something changed
// there. An endless view starts over from its first page.
func (v *RemoteView[T]) Reload() {
	v.force = true
	if v.endless {
		v.setPage(1)
	}
	v.arm(0)
}

func (v *RemoteView[T]) setPage(page int) {
	v.quiet = true
	v.page.Set(page)
	v.quiet = false
}

// changed is called when what defines the list changes: it starts again
// at the first page.
func (v *RemoteView[T]) changed(ms int) {
	v.setPage(1)
	v.arm(ms)
}

// arm asks the server in ms milliseconds, in place of what was waiting.
// Until the first request nothing waits longer than the current turn.
func (v *RemoteView[T]) arm(ms int) {
	if v.closed {
		return
	}
	if !v.asked {
		ms = 0
	}
	if v.wait != nil {
		v.wait()
	}
	v.wait = dom.SetTimeout(ms, func() {
		v.wait = nil
		v.ask()
	})
}

func (v *RemoteView[T]) ask() {
	q := RemoteQuery{Page: max(v.page.Get(), 1), PageSize: v.size.Get(), Search: v.search.Get(), Sort: v.sort.Get()}
	for field, f := range v.filters {
		if value := f.Get(); value != "" {
			if q.Filters == nil {
				q.Filters = map[string]string{}
			}
			q.Filters[field] = value
		}
	}
	if v.asked && !v.force && q.same(v.query.Get()) {
		// What is shown, or already on its way. More may have said that
		// it was loading for a page that is not asked for after all.
		if v.cancel == nil {
			v.loading.Set(false)
		}
		return
	}
	v.asked, v.force = true, false
	if v.cancel != nil {
		cancel := v.cancel
		v.cancel = nil
		cancel()
	}
	v.seq++
	seq := v.seq
	v.err = nil
	settled := false
	reactive.Batch(func() {
		v.query.Set(q)
		v.failed.Set(false)
		v.loading.Set(true)
	})
	cancel := v.load(q, func(rows []T, total int, err error) {
		if settled || seq != v.seq || v.closed {
			return
		}
		settled = true
		v.cancel = nil
		reactive.Batch(func() { v.answer(q, rows, total, err) })
	})
	if !settled && seq == v.seq {
		v.cancel = cancel
	}
}

func (v *RemoteView[T]) answer(q RemoteQuery, rows []T, total int, err error) {
	v.loading.Set(false)
	if err != nil {
		v.err = err
		v.failed.Set(true)
		if v.endless && q.Page > 1 {
			// The page did not come: the next More asks for it again.
			v.setPage(q.Page - 1)
			q.Page--
			v.query.Set(q)
		}
		return
	}
	pages := 1
	if total > 0 && q.PageSize > 0 {
		pages = (total + q.PageSize - 1) / q.PageSize
	}
	v.total.Set(total)
	v.pages.Set(pages)
	if v.endless {
		if q.Page > 1 {
			rows = append(append([]T(nil), v.rows.Get()...), rows...)
		}
		v.rows.Set(rows)
		v.more.Set(len(rows) < total)
		return
	}
	v.rows.Set(rows)
	if q.PageSize > 0 && q.Page > pages {
		// A page past the end, after rows were deleted or a link grew
		// old. A server that answered with its last page is believed;
		// one that answered with nothing is asked for the last page.
		if len(rows) > 0 {
			q.Page = pages
			v.query.Set(q)
			v.setPage(pages)
		} else {
			v.page.Set(pages)
		}
	}
}

func (v *RemoteView[T]) close() {
	v.closed = true
	if v.wait != nil {
		v.wait()
		v.wait = nil
	}
	if v.cancel != nil {
		v.cancel()
		v.cancel = nil
	}
}
