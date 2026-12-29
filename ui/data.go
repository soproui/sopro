package ui

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui/icons"
)

// SortBy says which column a table is sorted by.
type SortBy struct {
	Field string // "" means unsorted
	Desc  bool
}

// Column describes one column of a Table.
type Column[T any] struct {
	Title string
	// Cell renders the column for one row.
	Cell func(row T) Component
	// Sort, when non-empty, makes the header a button that sorts by this
	// field name; see TableEl.Sort.
	Sort string
	// End aligns the column to the end edge, for numbers and actions.
	End bool
	// Width is an optional CSS width such as "120px" or "20%".
	Width string
}

// TableEl is the result of Table.
type TableEl[T any, K comparable] struct {
	rows    reactive.Value[[]T]
	key     func(T) K
	same    func(a, b T) bool
	cols    []Column[T]
	caption string
	empty   Component
	busy    reactive.Value[bool]
	sort    *reactive.Signal[SortBy]
	classes []string
}

// Table returns a data table. rows is the page to show; key identifies a
// row, so rows that stay keep their DOM nodes, focus and state when the
// list changes.
//
// The table shows what it is given: paging, sorting and searching are done
// by whoever provides rows, normally the server.
func Table[T comparable, K comparable](rows reactive.Value[[]T], key func(T) K, cols ...Column[T]) *TableEl[T, K] {
	return TableFunc(rows, key, equal[T], cols...)
}

// TableFunc is Table for rows that cannot be compared with ==, such as a
// struct with a slice in it: same tells whether a row is what it was, and
// one that is not is drawn again.
func TableFunc[T any, K comparable](rows reactive.Value[[]T], key func(T) K, same func(a, b T) bool, cols ...Column[T]) *TableEl[T, K] {
	return &TableEl[T, K]{rows: rows, key: key, same: same, cols: cols}
}

func equal[T comparable](a, b T) bool { return a == b }

// Caption sets the accessible name of the table. It is not shown.
func (t *TableEl[T, K]) Caption(text string) *TableEl[T, K] { t.caption = text; return t }

// Empty sets what is shown, in place of the rows, when there are none and
// the table is not busy.
func (t *TableEl[T, K]) Empty(c Component) *TableEl[T, K] { t.empty = c; return t }

// Busy marks the table as loading while v is true: the rows stay visible
// but dimmed, and assistive technology is told the content is changing.
func (t *TableEl[T, K]) Busy(v reactive.Value[bool]) *TableEl[T, K] { t.busy = v; return t }

// Sort connects the sortable column headers to s. Activating a header
// sorts by its field, ascending; activating it again reverses the order.
func (t *TableEl[T, K]) Sort(s *reactive.Signal[SortBy]) *TableEl[T, K] { t.sort = s; return t }

// Class adds CSS classes to the scrolling container of the table.
func (t *TableEl[T, K]) Class(names ...string) *TableEl[T, K] {
	t.classes = append(t.classes, names...)
	return t
}

// Mount implements Component.
//
//go:noinline
func (t *TableEl[T, K]) Mount(ctx *core.Context) dom.Node {
	head := html.Tr()
	for _, col := range t.cols {
		th := html.Th().Attr("scope", "col")
		if col.End {
			th.Class("sopro-cell--end")
		}
		if col.Width != "" {
			th.Style("width", col.Width)
		}
		if col.Sort == "" || t.sort == nil {
			head.Add(th.Add(html.Text(col.Title)))
			continue
		}
		head.Add(sortHeader(ctx.Scope(), th, col.Title, col.Sort, t.sort))
	}

	body := html.Tbody(core.ForFunc(t.rows, t.key, t.same, func(row T) Component {
		tr := html.Tr()
		for _, col := range t.cols {
			td := html.Td(col.Cell(row))
			if col.End {
				td.Class("sopro-cell--end")
			}
			tr.Add(td)
		}
		return tr
	}))
	if t.empty != nil {
		deps := []reactive.Source{t.rows}
		if t.busy != nil {
			deps = append(deps, t.busy)
		}
		isEmpty := reactive.NewComputed(ctx.Scope(), func() bool {
			return len(t.rows.Get()) == 0 && (t.busy == nil || !t.busy.Get())
		}, deps...)
		body.Add(core.If(isEmpty,
			html.Tr(html.Td(t.empty).Attr("colspan", strconv.Itoa(len(t.cols))).Class("sopro-table-empty")),
			nil))
	}

	table := html.Table(html.Thead(head), body).Class("sopro-table")
	if t.caption != "" {
		table.Attr("aria-label", t.caption)
	}
	if t.busy != nil {
		busy := reactive.NewComputed(ctx.Scope(), func() string {
			if t.busy.Get() {
				return "true"
			}
			return "false"
		}, t.busy)
		table.BindAttr("aria-busy", busy)
	}
	return html.Div(table).Class("sopro-table-wrap").Class(t.classes...).Mount(ctx)
}

// sortHeader turns th into the header of a sortable column: a button that
// sorts by field, and aria-sort telling the current order.
func sortHeader(sc *reactive.Scope, th *html.Element, title, field string, sort *reactive.Signal[SortBy]) *html.Element {
	aria := reactive.NewComputed(sc, func() string {
		switch s := sort.Get(); {
		case s.Field != field:
			return "none"
		case s.Desc:
			return "descending"
		}
		return "ascending"
	}, sort)
	return th.BindAttr("aria-sort", aria).Add(
		html.Button(html.Text(title), html.Span().Class("sopro-sort-mark").Attr("aria-hidden", "true")).
			Class("sopro-sort").Attr("type", "button").
			OnClick(func() {
				s := sort.Get()
				sort.Set(SortBy{Field: field, Desc: s.Field == field && !s.Desc})
			}),
	)
}

// PaginationEl is the result of Pagination.
type PaginationEl struct {
	page           *reactive.Signal[int]
	pages          reactive.Value[int]
	label          string
	previous, next string
	status         func(page, pages int) string
	disabled       reactive.Value[bool]
}

// Pagination returns the controls to move between the pages of a list:
// previous, next and the current position. Pager is the one with numbers,
// for long lists. page is 1-based and is what the
// buttons change; pages is the number of pages.
func Pagination(page *reactive.Signal[int], pages reactive.Value[int]) *PaginationEl {
	return &PaginationEl{
		page: page, pages: pages,
		label: locale.Pagination, previous: locale.PreviousPage, next: locale.NextPage,
		status: locale.PageOf,
	}
}

// Labels sets the texts, for translation: the name of the navigation
// landmark, the names of the two buttons and the position text.
func (p *PaginationEl) Labels(label, previous, next string, status func(page, pages int) string) *PaginationEl {
	p.label, p.previous, p.next, p.status = label, previous, next, status
	return p
}

// Mount implements Component.
//
//go:noinline
func (p *PaginationEl) Mount(ctx *core.Context) dom.Node {
	sc := ctx.Scope()
	// A page past the end, as after a delete or a narrower filter, is shown
	// and treated as the last one; the next move writes a valid page.
	total := func() int { return max(p.pages.Get(), 1) }
	current := func() int { return min(max(p.page.Get(), 1), total()) }
	atStart := reactive.NewComputed(sc, func() bool { return current() <= 1 }, p.page, p.pages)
	atEnd := reactive.NewComputed(sc, func() bool { return current() >= total() }, p.page, p.pages)
	status := reactive.NewComputed(sc, func() string { return p.status(current(), total()) }, p.page, p.pages)
	return html.Nav(
		IconButton(icons.ChevronLeft()).Label(p.previous).Size(Small).Disabled(atStart).
			OnClick(func() { p.page.Set(current() - 1) }),
		html.Span(html.TextOf(status)).Class("sopro-pagination-status").Attr("aria-live", "polite"),
		IconButton(icons.ChevronRight()).Label(p.next).Size(Small).Disabled(atEnd).
			OnClick(func() { p.page.Set(current() + 1) }),
	).Class("sopro-pagination").Attr("aria-label", p.label).Mount(ctx)
}

// EmptyState returns a placeholder for a list or page with nothing to
// show: a title, an explanation and, optionally, what to do next.
func EmptyState(title, description string, actions ...Component) *Widget {
	el := html.Div(html.P(html.Text(title)).Class("sopro-empty-title")).Class("sopro-empty")
	if description != "" {
		el.Add(html.P(html.Text(description)).Class("sopro-muted"))
	}
	if len(actions) > 0 {
		el.Add(html.Div(actions...).Class("sopro-empty-actions"))
	}
	return &Widget{el, "sopro-empty"}
}

// Every calls fn every ms milliseconds, until sc is disposed or stop is
// called: a reading taken again and again, as the load of a server is. Give
// it the scope of the screen that shows the reading, and it ends when the
// user leaves the screen.
//
// While the page is out of sight, in a tab that is not the chosen one or in
// a window that is minimized, fn is not called: nobody is looking, and the
// server is spared. The first call comes ms after Every, so call fn once
// yourself to start with a value.
func Every(sc *reactive.Scope, ms int, fn func()) (stop func()) {
	var cancel func()
	done := false
	var tick func()
	tick = func() {
		cancel = dom.SetTimeout(max(ms, 1), func() {
			if done {
				return
			}
			tick() // before fn, so that a panic in fn does not end the reading
			if !dom.Hidden() {
				fn()
			}
		})
	}
	tick()
	stop = func() {
		done = true
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	if sc != nil {
		sc.OnCleanup(stop)
	}
	return stop
}

// Debounce returns a value that follows v after it has been quiet for ms
// milliseconds. Use it between a search box and the request it triggers.
// The timer is released when sc is disposed.
func Debounce[T comparable](sc *reactive.Scope, v reactive.Value[T], ms int) reactive.Value[T] {
	out := reactive.NewSignal(v.Get())
	var cancel func()
	stop := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	first := true
	reactive.NewEffect(sc, func() {
		if first {
			first = false
			return
		}
		stop()
		cancel = dom.SetTimeout(ms, func() {
			cancel = nil
			out.Set(v.Get())
		})
	}, v)
	if sc != nil {
		sc.OnCleanup(stop)
	}
	return out
}
