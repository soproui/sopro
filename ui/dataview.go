package ui

import (
	"slices"
	"strconv"
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/internal/num"
	"github.com/soproui/sopro/reactive"
)

// DataView filters, sorts and pages rows that are all in memory, which is
// what a Table or a DataGrid leaves to whoever provides its rows. When the
// rows are on a server the server does this; a DataView is for the lists
// an application already has whole.
//
// The view is described once (Text, Number, Compare, Match) and then
// driven by signals: the text of each filter, the search, the order and
// the page. Rows is the page to show.
type DataView[T any] struct {
	sc      *reactive.Scope
	source  reactive.Value[[]T]
	fields  []viewField[T]
	filters map[string]*reactive.Signal[string]
	changed *reactive.Signal[int] // bumped when a filter changes
	search  *reactive.Signal[string]
	sorts   *reactive.Signal[[]SortBy]
	sort    *reactive.Signal[SortBy]
	page    *reactive.Signal[int]
	size    *reactive.Signal[int]

	filtered *reactive.Computed[[]T]
	rows     *reactive.Computed[[]T]
	count    *reactive.Computed[int]
	pages    *reactive.Computed[int]
}

type viewField[T any] struct {
	name  string
	less  func(a, b T) bool
	match func(row T, query string) bool
	text  func(T) string // what the search looks at; nil for none
}

// NewDataView returns a view of the rows of source. The view lives as long
// as sc, the scope of the screen that shows it (ctx.Scope()); nil is for a
// view that lives as long as the application.
func NewDataView[T any](sc *reactive.Scope, source reactive.Value[[]T]) *DataView[T] {
	v := &DataView[T]{
		sc: sc, source: source,
		filters: map[string]*reactive.Signal[string]{},
		changed: reactive.NewSignal(0),
		search:  reactive.NewSignal(""),
		sorts:   reactive.NewSignalFunc[[]SortBy](nil, slices.Equal[[]SortBy]),
		sort:    reactive.NewSignal(SortBy{}),
		page:    reactive.NewSignal(1),
		size:    reactive.NewSignal(0),
	}
	v.filtered = reactive.NewComputedFunc(sc, v.compute, nil, source, v.changed, v.search, v.sorts)
	v.count = reactive.NewComputed(sc, func() int { return len(v.filtered.Get()) }, v.filtered)
	v.pages = reactive.NewComputed(sc, func() int {
		size := v.size.Get()
		if size <= 0 {
			return 1
		}
		return max(1, (v.count.Get()+size-1)/size)
	}, v.count, v.size)
	v.rows = reactive.NewComputedFunc(sc, func() []T {
		all, size := v.filtered.Get(), v.size.Get()
		if size <= 0 {
			return all
		}
		from := min((max(v.page.Get(), 1)-1)*size, len(all))
		return all[from:min(from+size, len(all))]
	}, nil, v.filtered, v.page, v.size)

	// A new filter, search or order starts again from the first page, and
	// the page never points past the last one.
	first := true
	reactive.NewEffect(sc, func() {
		if first {
			first = false
			return
		}
		v.page.Set(1)
	}, v.changed, v.search, v.sorts)
	reactive.NewEffect(sc, func() {
		if p := v.page.Get(); p > v.pages.Get() {
			v.page.Set(v.pages.Get())
		} else if p < 1 {
			v.page.Set(1)
		}
	}, v.pages, v.page)
	// Sort is the first of Sorts, for the tables that sort by one column.
	reactive.NewEffect(sc, func() {
		one := v.sort.Get()
		if all := v.sorts.Get(); (len(all) > 0 && all[0] == one) || (len(all) == 0 && one.Field == "") {
			return
		}
		if one.Field == "" {
			v.sorts.Set(nil)
		} else {
			v.sorts.Set([]SortBy{one})
		}
	}, v.sort)
	reactive.NewEffect(sc, func() {
		var one SortBy
		if all := v.sorts.Get(); len(all) > 0 {
			one = all[0]
		}
		v.sort.Set(one)
	}, v.sorts)
	return v
}

// MatchText reports whether text passes a filter of text, whatever the case
// and the accents: it contains query, or query starts with a condition and
// text starts with the rest (^), ends with it ($), is equal to it (=) or
// does not contain it (!). It is what FilterByText writes.
func MatchText(text, query string) bool {
	if len(query) > 1 {
		rest := Fold(query[1:])
		switch query[0] {
		case '^':
			return strings.HasPrefix(Fold(text), rest)
		case '$':
			return strings.HasSuffix(Fold(text), rest)
		case '=':
			return Fold(text) == rest
		case '!':
			return !ContainsFold(text, query[1:])
		}
	}
	return ContainsFold(text, query)
}

// Text describes a field of text: it sorts in alphabetical order, the
// search keeps the rows that contain what was typed, whatever the case and
// the accents, and its filter does the same or follows a condition written
// before the text; see MatchText.
func (v *DataView[T]) Text(field string, get func(T) string) *DataView[T] {
	return v.add(viewField[T]{
		name:  field,
		less:  func(a, b T) bool { return Fold(get(a)) < Fold(get(b)) },
		match: func(row T, query string) bool { return MatchText(get(row), query) },
		text:  get,
	})
}

// Number describes a field with a whole number: it sorts by value, and its
// filter takes a number (120), a comparison (>100, >=100, <50, <=50) or a
// range (100..200). Text that is none of these keeps no row.
func (v *DataView[T]) Number(field string, get func(T) int) *DataView[T] {
	return v.Int64(field, func(row T) int64 { return int64(get(row)) })
}

// Int64 is Number for numbers that do not fit an int, which has 32 bits in
// the browser: a size in bytes, a time in seconds since 1970.
func (v *DataView[T]) Int64(field string, get func(T) int64) *DataView[T] {
	return v.add(viewField[T]{
		name:  field,
		less:  func(a, b T) bool { return get(a) < get(b) },
		match: func(row T, query string) bool { return matchNumber(get(row), query, parseWhole) },
	})
}

// Decimal is Number for numbers with decimals. The filter takes them with
// the decimal separator of the locale or with a point.
func (v *DataView[T]) Decimal(field string, get func(T) float64) *DataView[T] {
	return v.add(viewField[T]{
		name:  field,
		less:  func(a, b T) bool { return get(a) < get(b) },
		match: func(row T, query string) bool { return matchNumber(get(row), query, parseDecimal) },
	})
}

// Compare describes how a field sorts, for an order that is neither that
// of text nor that of a number: a date, a status with an order of its own.
func (v *DataView[T]) Compare(field string, less func(a, b T) bool) *DataView[T] {
	return v.add(viewField[T]{name: field, less: less})
}

// Match describes how a field is filtered: match reports whether the row
// stays for the text of the filter, which is never empty.
func (v *DataView[T]) Match(field string, match func(row T, query string) bool) *DataView[T] {
	return v.add(viewField[T]{name: field, match: match})
}

// add merges the description with what the field already has.
func (v *DataView[T]) add(f viewField[T]) *DataView[T] {
	for i := range v.fields {
		if old := &v.fields[i]; old.name == f.name {
			if f.less != nil {
				old.less = f.less
			}
			if f.match != nil {
				old.match = f.match
			}
			if f.text != nil {
				old.text = f.text
			}
			return v
		}
	}
	v.fields = append(v.fields, f)
	return v
}

func (v *DataView[T]) field(name string) *viewField[T] {
	for i := range v.fields {
		if v.fields[i].name == name {
			return &v.fields[i]
		}
	}
	return nil
}

// Filter returns the text of the filter of a field. Bind a control to it
// (FilterText, FilterSelect); an empty text does not filter.
func (v *DataView[T]) Filter(field string) *reactive.Signal[string] {
	s := v.filters[field]
	if s == nil {
		s = reactive.NewSignal("")
		v.filters[field] = s
		cancel := s.Subscribe(func() { v.changed.Set(v.changed.Get() + 1) })
		if v.sc != nil {
			v.sc.OnCleanup(cancel)
		}
	}
	return s
}

// ClearFilters empties every filter and the search.
func (v *DataView[T]) ClearFilters() {
	// As one change: the rows are worked out once, not once a filter.
	reactive.Batch(func() {
		for _, s := range v.filters {
			s.Set("")
		}
		v.search.Set("")
	})
}

// Search returns the text looked for in every field described with Text. A
// row stays when one of them contains it.
func (v *DataView[T]) Search() *reactive.Signal[string] { return v.search }

// Sort returns the order by one field, for Table.Sort and DataGrid.Sort.
// It is the first of Sorts.
func (v *DataView[T]) Sort() *reactive.Signal[SortBy] { return v.sort }

// Sorts returns the order by several fields, the first being the one that
// matters most, for SortMany.
func (v *DataView[T]) Sorts() *reactive.Signal[[]SortBy] { return v.sorts }

// Page returns the page shown, starting at 1, for Pagination.
func (v *DataView[T]) Page() *reactive.Signal[int] { return v.page }

// PageSize returns how many rows a page has. 0, the default, is every row
// in one page.
func (v *DataView[T]) PageSize() *reactive.Signal[int] { return v.size }

// Pages returns the number of pages, at least 1.
func (v *DataView[T]) Pages() reactive.Value[int] { return v.pages }

// Rows returns the rows of the page shown: give it to the table.
func (v *DataView[T]) Rows() reactive.Value[[]T] { return v.rows }

// Filtered returns every row that passes the filters, in order, whatever
// the page: what a total, an export or a grid with virtual rows needs.
func (v *DataView[T]) Filtered() reactive.Value[[]T] { return v.filtered }

// Count returns how many rows pass the filters.
func (v *DataView[T]) Count() reactive.Value[int] { return v.count }

func (v *DataView[T]) compute() []T {
	type active struct {
		match func(T, string) bool
		query string
	}
	var filters []active
	for name, s := range v.filters {
		query := strings.TrimSpace(s.Get())
		if f := v.field(name); query != "" && f != nil && f.match != nil {
			filters = append(filters, active{f.match, query})
		}
	}
	search := strings.TrimSpace(v.search.Get())
	sorts := v.sorts.Get()

	all := v.source.Get()
	out := make([]T, 0, len(all))
rows:
	for _, row := range all {
		for _, f := range filters {
			if !f.match(row, f.query) {
				continue rows
			}
		}
		if search != "" {
			found := false
			for _, f := range v.fields {
				if f.text != nil && ContainsFold(f.text(row), search) {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		out = append(out, row)
	}

	type order struct {
		less func(a, b T) bool
		desc bool
	}
	var orders []order
	for _, s := range sorts {
		if f := v.field(s.Field); f != nil && f.less != nil {
			orders = append(orders, order{f.less, s.Desc})
		}
	}
	if len(orders) > 0 {
		slices.SortStableFunc(out, func(a, b T) int {
			for _, o := range orders {
				first, second := -1, 1
				if o.desc {
					first, second = 1, -1
				}
				if o.less(a, b) {
					return first
				}
				if o.less(b, a) {
					return second
				}
			}
			return 0
		})
	}
	return out
}

// matchNumber reports whether n satisfies a filter such as "120", ">100",
// "<=50" or "100..200", whose numbers are read by parse.
func matchNumber[N int64 | float64](n N, query string, parse func(string) (N, bool)) bool {
	query = strings.ReplaceAll(query, " ", "")
	if from, to, ok := strings.Cut(query, ".."); ok {
		lo, ok1 := parse(from)
		hi, ok2 := parse(to)
		return ok1 && ok2 && n >= lo && n <= hi
	}
	op := ""
	for _, o := range []string{">=", "<=", ">", "<", "="} {
		if rest, ok := strings.CutPrefix(query, o); ok {
			op, query = o, rest
			break
		}
	}
	value, ok := parse(query)
	if !ok {
		return false
	}
	switch op {
	case ">=":
		return n >= value
	case "<=":
		return n <= value
	case ">":
		return n > value
	case "<":
		return n < value
	}
	return n == value
}

func parseWhole(text string) (int64, bool) { return num.ParseInt(text) }

// parseDecimal reads a number written with the decimal separator of the
// locale or with a point. strconv.ParseFloat would add its tables to every
// application with a DataView.
func parseDecimal(text string) (float64, bool) {
	if locale.Decimal != "" {
		text = strings.Replace(text, locale.Decimal, ".", 1)
	}
	digits, negative := strings.CutPrefix(text, "-")
	whole, part, _ := strings.Cut(digits, ".")
	if whole+part == "" {
		return 0, false
	}
	v, scale := 0.0, 1.0
	for i, group := range [2]string{whole, part} {
		for _, c := range []byte(group) {
			if c < '0' || c > '9' {
				return 0, false
			}
			v = v*10 + float64(c-'0')
			if i == 1 {
				scale *= 10
			}
		}
	}
	if negative {
		v = -v
	}
	return v / scale, true
}

// FilterSelect returns a small select bound to value, for the filter of a
// column with few values. The first option, with all as its text, does not
// filter.
func FilterSelect(value *reactive.Signal[string], label, all string, options ...Option) Component {
	return core.Func(func(*core.Context) core.Component {
		sel := html.El("select", html.El("option", html.Text(all)).Attr("value", "")).
			Class("sopro-input", "sopro-filter").Attr("aria-label", label)
		for _, o := range options {
			opt := html.El("option", html.Text(o.Label)).Attr("value", o.Value)
			// The value of a select is set before its options exist, so the
			// one it starts with is marked here.
			if o.Value == value.Get() {
				opt.Attr("selected", "")
			}
			sel.Add(opt)
		}
		return sel.BindProp("value", value).On("change", func(e dom.Event) { value.Set(e.Value()) })
	})
}

// ColumnParts gives something to show to the columns of a grid, by the ID
// of each column.
type ColumnParts map[string]Component

// gridParts is what ColumnFilters and ColumnFooters keep in a grid.
type gridParts struct{ filters, footers ColumnParts }

// rows adds the row of filters to the header and the row of totals to the
// table, each when the grid has it. cell returns the ID of a column and a
// cell placed as the column asks; that of the footer carries its title,
// which the layout in cards shows.
func (p *gridParts) rows(thead, table *html.Element, n int, cell func(i int, footer bool) (string, *html.Element)) {
	row := func(parts ColumnParts, class string, footer bool) *html.Element {
		// The roles keep the meaning of the rows when the grid shows cards.
		tr := html.Tr().Class(class).Attr("role", "row")
		for i := 0; i < n; i++ {
			id, td := cell(i, footer)
			if c := parts[id]; c != nil {
				td.Add(c)
			}
			tr.Add(td)
		}
		return tr
	}
	if p.filters != nil {
		thead.Add(row(p.filters, "sopro-datagrid-filters", false))
	}
	if p.footers != nil {
		table.Add(html.El("tfoot", row(p.footers, "sopro-datagrid-footer", true)).Attr("role", "rowgroup"))
	}
}

func partsOf[T any, K comparable](g *GridEl[T, K]) *gridParts {
	if g.parts == nil {
		g.parts = &gridParts{}
		g.extraRows = g.parts.rows
	}
	return g.parts
}

// ColumnFilters gives the grid a row of filters under the titles, and
// returns the grid. filters has the control of each column that filters,
// by the ID of the column: FilterText, FilterSelect or any other.
func ColumnFilters[T any, K comparable](g *GridEl[T, K], filters ColumnParts) *GridEl[T, K] {
	partsOf(g).filters = filters
	return g
}

// ColumnFooters gives the grid a row under the rows, for a total, a count
// or an average, and returns the grid. footers has what each column shows,
// by the ID of the column.
func ColumnFooters[T any, K comparable](g *GridEl[T, K], footers ColumnParts) *GridEl[T, K] {
	partsOf(g).footers = footers
	return g
}

// SortMany makes the headers of the sortable columns of the grid sort by
// several fields, and returns the grid. A click sorts by that column alone,
// as with DataGrid.Sort; a click with Shift adds the column to the order,
// or reverses it when it is already there, and each header in the order
// shows its place. sorts is usually DataView.Sorts.
func SortMany[T any, K comparable](g *GridEl[T, K], sorts *reactive.Signal[[]SortBy]) *GridEl[T, K] {
	g.sortHead = func(sc *reactive.Scope, th *html.Element, title, field string) *html.Element {
		at := func() (int, SortBy) {
			for i, s := range sorts.Get() {
				if s.Field == field {
					return i, s
				}
			}
			return -1, SortBy{}
		}
		aria := reactive.NewComputed(sc, func() string {
			switch i, s := at(); {
			case i < 0:
				return "none"
			case s.Desc:
				return "descending"
			}
			return "ascending"
		}, sorts)
		place := reactive.NewComputed(sc, func() string {
			if i, _ := at(); i >= 0 && len(sorts.Get()) > 1 {
				return strconv.Itoa(i + 1)
			}
			return ""
		}, sorts)
		return th.BindAttr("aria-sort", aria).Add(
			html.Button(
				html.Text(title),
				html.Span().Class("sopro-sort-mark").Attr("aria-hidden", "true"),
				html.Span(html.TextOf(place)).Class("sopro-sort-place"),
			).Class("sopro-sort").Attr("type", "button").
				On("click", func(e dom.Event) {
					i, s := at()
					if !e.ShiftKey() {
						sorts.Set([]SortBy{{Field: field, Desc: i == 0 && len(sorts.Get()) == 1 && !s.Desc}})
						return
					}
					next := slices.Clone(sorts.Get())
					if i < 0 {
						next = append(next, SortBy{Field: field})
					} else {
						next[i].Desc = !next[i].Desc
					}
					sorts.Set(next)
				}),
		)
	}
	return g
}
