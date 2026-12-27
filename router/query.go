package router

import (
	"slices"
	"strings"

	"github.com/soproui/sopro/internal/urlenc"
	"github.com/soproui/sopro/reactive"
)

// Query returns a parameter of the query as a signal bound to the address,
// both ways: the signal follows the address, also with the back button, and
// setting it writes the address. So a page keeps in its address what it has
// open:
//
//	file := r.Query(ctx.Scope(), "file")
//	ui.Tree(nodes...).Selected(file)
//
// Setting replaces the history entry, so that the back button does not go
// through every value; use Navigate where it should. The other parameters
// are kept, and an empty value takes the parameter out. When a Guard or a
// Block does not let the change through, the signal goes back to what the
// address says.
//
// The signal stops following when sc is disposed; in a page that is the
// scope of a core.Func.
func (r *Router) Query(sc *reactive.Scope, name string) *reactive.Signal[string] {
	read := func() string { return QueryValue(r.location.Get().Query, name) }
	s := reactive.NewSignal(read())
	reactive.NewEffect(sc, func() { s.Set(read()) }, r.location)
	reactive.NewEffect(sc, func() {
		if s.Get() == read() {
			return
		}
		r.writeQuery(name, []string{s.Get()})
		s.Set(read())
	}, s)
	return s
}

// QueryList is Query for a list, written as the parameter repeated,
// "open=a&open=b", so that an item may contain any character. Empty items
// are left out. It fits ui.Tree.Opened:
//
//	ui.Tree(nodes...).Opened(r.QueryList(ctx.Scope(), "open"))
func (r *Router) QueryList(sc *reactive.Scope, name string) *reactive.Signal[[]string] {
	read := func() []string { return queryValues(r.location.Get().Query, name) }
	s := reactive.NewSignalFunc(read(), slices.Equal[[]string])
	reactive.NewEffect(sc, func() { s.Set(read()) }, r.location)
	reactive.NewEffect(sc, func() {
		if slices.Equal(s.Get(), read()) {
			return
		}
		r.writeQuery(name, s.Get())
		s.Set(read())
	}, s)
	return s
}

// writeQuery replaces the address with one where name has values.
func (r *Router) writeQuery(name string, values []string) {
	at := r.location.Get()
	at.Query = withQuery(at.Query, name, values)
	r.Replace(at.String())
}

// queryValues returns every value of name in a raw query that is not empty.
func queryValues(query, name string) []string {
	var out []string
	for query != "" {
		var pair string
		pair, query, _ = strings.Cut(query, "&")
		k, v, _ := strings.Cut(pair, "=")
		if urlenc.Unescape(k) == name && v != "" {
			out = append(out, urlenc.Unescape(v))
		}
	}
	return out
}

// withQuery returns query with the pairs of name replaced by values, where
// the first of them was, and the other pairs as they were written.
func withQuery(query, name string, values []string) string {
	var out []string
	placed := false
	place := func() {
		if placed {
			return
		}
		placed = true
		for _, v := range values {
			if v != "" {
				out = append(out, urlenc.Escape(name)+"="+urlenc.Escape(v))
			}
		}
	}
	for query != "" {
		var pair string
		pair, query, _ = strings.Cut(query, "&")
		if k, _, _ := strings.Cut(pair, "="); urlenc.Unescape(k) == name {
			place()
		} else if pair != "" {
			out = append(out, pair)
		}
	}
	place()
	return strings.Join(out, "&")
}
