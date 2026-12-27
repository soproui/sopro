package ui

import (
	"strconv"
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui/icons"
)

const (
	filterByText = iota
	filterByNumber
	filterByChoice
)

// HeaderFilter is the filter of one column, opened from its title; see
// HeaderFilters.
type HeaderFilter struct {
	value   *reactive.Signal[string]
	kind    int
	options []Option
}

// FilterByText is a filter with the conditions of text: contains, starts
// with, ends with, is equal to and does not contain. It writes them the
// way MatchText and DataView.Text read them.
func FilterByText(value *reactive.Signal[string]) HeaderFilter {
	return HeaderFilter{value: value}
}

// FilterByNumber is a filter with the conditions of a number: equal, at
// least, greater, at most, less and between two. It writes them the way
// DataView.Number reads them: 120, >=100, 100..200.
func FilterByNumber(value *reactive.Signal[string]) HeaderFilter {
	return HeaderFilter{value: value, kind: filterByNumber}
}

// FilterByChoice is a filter that keeps one of a few values.
func FilterByChoice(value *reactive.Signal[string], options ...Option) HeaderFilter {
	return HeaderFilter{value: value, kind: filterByChoice, options: options}
}

// HeaderFilters puts a filter in the title of each column that has one, by
// the ID of the column, and returns the grid. The title gains a funnel,
// marked while its filter is in use, that opens the condition, the value
// and the buttons that apply and clear it. The signals are usually those of
// a view:
//
//	ui.HeaderFilters(grid, map[string]ui.HeaderFilter{
//		"account": ui.FilterByText(view.Filter("account")),
//		"amount":  ui.FilterByNumber(view.Filter("amount")),
//		"city":    ui.FilterByChoice(view.Filter("city"), cities...),
//	})
//
// ColumnFilters is the other way: a row of controls always in sight.
func HeaderFilters[T comparable, K comparable](g *GridEl[T, K], filters map[string]HeaderFilter) *GridEl[T, K] {
	g.heads = append(g.heads, func(ctx *core.Context, th *html.Element, info headInfo) {
		f, ok := filters[info.id]
		if !ok {
			return
		}
		open := reactive.NewSignal(false)
		active := reactive.NewComputed(ctx.Scope(), func() bool { return f.value.Get() != "" }, f.value)
		mark := html.Span(icons.Filter()).Class("sopro-head-mark").BindClass("is-active", active)
		panel := core.Func(func(*core.Context) core.Component { return filterPanel(f, open) })
		th.Add(html.Span(Popover(mark, panel).Label(locale.FilterColumn(info.title)).Open(open)).
			Class("sopro-head-tool", "sopro-head-tool--filter"))
	})
	return g
}

// The conditions, as they are written before the value.
var (
	textConditions   = []string{"", "^", "$", "=", "!"}
	numberConditions = []string{"=", ">=", ">", "<=", "<", ".."}
)

// splitFilter reads the text of a filter back into its condition and its
// values.
func splitFilter(kind int, text string) (condition, first, second string) {
	switch kind {
	case filterByNumber:
		if a, b, ok := strings.Cut(text, ".."); ok {
			return "..", a, b
		}
		for _, c := range []string{">=", "<=", ">", "<", "="} {
			if rest, ok := strings.CutPrefix(text, c); ok {
				return c, rest, ""
			}
		}
		return "=", text, ""
	case filterByText:
		if len(text) > 1 && strings.ContainsRune("^$=!", rune(text[0])) {
			return text[:1], text[1:], ""
		}
	}
	return "", text, ""
}

// joinFilter writes a condition and its values as the text of a filter.
func joinFilter(kind int, condition, first, second string) string {
	if first == "" {
		return ""
	}
	if kind == filterByNumber {
		switch condition {
		case "..":
			if second == "" {
				return ">=" + first
			}
			return first + ".." + second
		case "=":
			return first
		}
	}
	if kind == filterByChoice {
		return first
	}
	return condition + first
}

// chooser is a select bound to a signal, without the option that means all.
func chooser(value *reactive.Signal[string], label string, values, labels []string) Component {
	sel := html.El("select").Class("sopro-input", "sopro-filter").Attr("aria-label", label)
	for i, v := range values {
		opt := html.El("option", html.Text(labels[i])).Attr("value", v)
		if v == value.Get() {
			opt.Attr("selected", "")
		}
		sel.Add(opt)
	}
	return sel.BindProp("value", value).On("change", func(e dom.Event) { value.Set(e.Value()) })
}

func filterPanel(f HeaderFilter, open *reactive.Signal[bool]) Component {
	c, a, b := splitFilter(f.kind, f.value.Get())
	condition, first, second := reactive.NewSignal(c), reactive.NewSignal(a), reactive.NewSignal(b)
	form := html.Form().Class("sopro-head-filter")
	switch f.kind {
	case filterByChoice:
		form.Add(FilterSelect(first, locale.FilterValue, locale.FilterAny, f.options...))
	case filterByNumber:
		form.Add(
			chooser(condition, locale.FilterCondition, numberConditions, locale.NumberConditions[:]),
			FilterText(first, locale.FilterValue),
			core.Switch[string](condition, func(c string) Component {
				if c != ".." {
					return nil
				}
				return FilterText(second, locale.FilterUpTo)
			}),
		)
	default:
		form.Add(
			chooser(condition, locale.FilterCondition, textConditions, locale.TextConditions[:]),
			FilterText(first, locale.FilterValue),
		)
	}
	form.Add(html.Div(
		Button(locale.FilterApply).Variant(Primary).Size(Small).Attr("type", "submit"),
		Button(locale.Clear).Size(Small).OnClick(func() {
			f.value.Set("")
			open.Set(false)
		}),
	).Class("sopro-head-filter-actions"))
	return form.On("submit", func(e dom.Event) {
		e.PreventDefault()
		f.value.Set(joinFilter(f.kind, condition.Get(), strings.TrimSpace(first.Get()), strings.TrimSpace(second.Get())))
		open.Set(false)
	})
}

// ColumnMenu gives the title of each column a menu of what can be done
// with the column, and returns the grid: sort it one way or the other, when
// the grid has Sort and the column sorts; keep it in view at the start or
// at the end while the grid scrolls sideways, or let it go; and hide it,
// unless it is Locked. What the user pins lasts as long as the grid.
func ColumnMenu[T comparable, K comparable](g *GridEl[T, K]) *GridEl[T, K] {
	if g.changed == nil {
		g.changed = reactive.NewSignal(0)
	}
	g.heads = append(g.heads, func(ctx *core.Context, th *html.Element, info headInfo) {
		var col *GridColumn[T]
		for i := range g.cols {
			if g.cols[i].id() == info.id {
				col = &g.cols[i]
			}
		}
		if col == nil {
			return
		}
		var self html.Ref
		pin := func(to Pin) func() {
			return func() {
				// A pinned column needs a width: the one it has on screen.
				if n, ok := self.Node(); ok && col.Width == "" {
					if cell, ok := n.Parent(); ok {
						col.Width = strconv.Itoa(max(widthOf(cell), minColumn)) + "px"
					}
				}
				col.Pin = to
				g.changed.Set(g.changed.Get() + 1)
			}
		}
		var items []Component
		if col.Sort != "" && g.sort != nil {
			items = append(items,
				MenuItem(locale.SortAscending).OnClick(func() { g.sort.Set(SortBy{Field: col.Sort}) }),
				MenuItem(locale.SortDescending).OnClick(func() { g.sort.Set(SortBy{Field: col.Sort, Desc: true}) }),
			)
		}
		if col.Pin != PinStart {
			items = append(items, MenuItem(locale.PinToStart).OnClick(pin(PinStart)))
		}
		if col.Pin != PinEnd {
			items = append(items, MenuItem(locale.PinToEnd).OnClick(pin(PinEnd)))
		}
		if col.Pin != PinNone {
			items = append(items, MenuItem(locale.Unpin).OnClick(pin(PinNone)))
		}
		if g.groupItem != nil && g.body == nil {
			if item := g.groupItem(info.id); item != nil {
				items = append(items, item)
			}
		}
		if !col.Locked {
			items = append(items, MenuItem(locale.HideColumn).OnClick(func() { g.setHidden(info.id, true) }))
		}
		th.Add(html.Span(Dropdown(icons.MoreVertical(), items...).Label(locale.ColumnMenu(info.title)).AlignEnd()).
			Class("sopro-head-tool").Ref(&self))
	})
	return g
}
