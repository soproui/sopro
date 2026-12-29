package ui

import (
	"slices"
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
)

// Virtual rows: of a long list only the rows in view, and a few around
// them, exist. The rest is empty space of the right height, so the scroll
// bar is the one of the whole list. Every row has the same height, which
// is what lets the position of any row be known without measuring it.

// span is the rows that exist: from, inclusive, to to, exclusive.
type span struct{ from, to int }

// placed is a row and its position among all rows.
type placed[T any] struct {
	row T
	at  int
}

// spare is how many rows exist beyond each end of what is in view, so that
// scrolling shows rows and not a gap.
const spare = 6

// follow keeps the span of the rows that should exist as the scroller
// moves, changes size or the number of rows changes. It returns the span
// and the function to call when the scroller scrolls.
func follow(ctx *core.Context, scroller *html.Ref, rows reactive.Source, count func() int, rowHeight, extra int) (*reactive.Signal[span], func()) {
	rowHeight = max(rowHeight, 1)
	rng := reactive.NewSignal(span{})
	measure := func() {
		top, height := 0, 0
		if n, ok := scroller.Node(); ok {
			top = n.ScrollTop()
			_, height = n.Extent()
		}
		if height <= 0 {
			height = 600 // not laid out yet
		}
		total := count()
		// A list that got shorter may still be scrolled past its end.
		top = min(top, max(0, total*rowHeight-height))
		from := max(0, top/rowHeight-extra)
		to := min(total, (top+height)/rowHeight+1+extra)
		rng.Set(span{min(from, to), to})
	}
	reactive.NewEffect(ctx.Scope(), measure, rows)
	ctx.OnMount(func() {
		measure()
		if n, ok := scroller.Node(); ok {
			ctx.OnCleanup(n.OnResize(measure))
		}
	})
	return rng, measure
}

// placedSame compares rows with their positions, given how to compare rows.
func placedSame[T any](same func(a, b T) bool) func(a, b placed[T]) bool {
	return func(a, b placed[T]) bool { return a.at == b.at && same(a.row, b.row) }
}

// window returns the rows of the span, each with its position.
func window[T any](sc *reactive.Scope, same func(a, b placed[T]) bool, rows reactive.Value[[]T], rng *reactive.Signal[span]) reactive.Value[[]placed[T]] {
	return reactive.NewComputedFunc(sc, func() []placed[T] {
		all, r := rows.Get(), rng.Get()
		r.to = min(r.to, len(all))
		out := make([]placed[T], 0, max(0, r.to-r.from))
		for i := r.from; i < r.to; i++ {
			out = append(out, placed[T]{all[i], i})
		}
		return out
	}, func(a, b []placed[T]) bool { return slices.EqualFunc(a, b, same) }, rows, rng)
}

// pixels is a computed height in pixels, for the space that stands for
// the rows that do not exist.
func pixels(sc *reactive.Scope, rows func() int, rowHeight int, deps ...reactive.Source) reactive.Value[string] {
	return reactive.NewComputed(sc, func() string { return strconv.Itoa(max(0, rows())*rowHeight) + "px" }, deps...)
}

// VirtualEl is the result of VirtualList.
type VirtualEl[T any, K comparable] struct {
	items     reactive.Value[[]T]
	key       func(T) K
	same      func(a, b T) bool
	rowHeight int
	render    func(T) Component
	extra     int
	label     string
	empty     Component
	height    Length
	scrollTo  reactive.Value[int]
	classes   []string
}

// VirtualList shows a long list in a box that scrolls, creating only the
// rows in view: ten thousand items cost what thirty do. Every row is
// rowHeight pixels tall, and what render returns is cut to that height.
// Give the list a height (Height); key identifies an item, as in core.For.
//
// A row that scrolls out of view is unmounted, and with it what was typed
// or focused in it: keep in the items, not in the rows, what must last.
func VirtualList[T comparable, K comparable](items reactive.Value[[]T], key func(T) K, rowHeight int, render func(T) Component) *VirtualEl[T, K] {
	return VirtualListFunc(items, key, equal[T], rowHeight, render)
}

// VirtualListFunc is VirtualList for items that cannot be compared with ==,
// such as a struct with a slice in it: same tells whether an item is what
// it was, and one that is not is rendered again.
func VirtualListFunc[T any, K comparable](items reactive.Value[[]T], key func(T) K, same func(a, b T) bool, rowHeight int, render func(T) Component) *VirtualEl[T, K] {
	return &VirtualEl[T, K]{items: items, key: key, same: same, rowHeight: max(rowHeight, 1), render: render, extra: spare, height: Px(320)}
}

// Height sets the height of the box, 320 pixels by default. Any CSS length
// will do, such as ui.VH(60).
func (v *VirtualEl[T, K]) Height(l Length) *VirtualEl[T, K] { v.height = l; return v }

// Overscan sets how many rows exist beyond each end of what is in view.
// The default is 6; more hides the gaps of a very fast scroll and costs
// more rows.
func (v *VirtualEl[T, K]) Overscan(rows int) *VirtualEl[T, K] { v.extra = max(rows, 0); return v }

// Label names the list for assistive technology.
func (v *VirtualEl[T, K]) Label(text string) *VirtualEl[T, K] { v.label = text; return v }

// Empty sets what is shown when there are no items.
func (v *VirtualEl[T, K]) Empty(c Component) *VirtualEl[T, K] { v.empty = c; return v }

// ScrollTo brings the item at the position held by index to the top of the
// box whenever index changes. A negative position does nothing.
func (v *VirtualEl[T, K]) ScrollTo(index reactive.Value[int]) *VirtualEl[T, K] {
	v.scrollTo = index
	return v
}

// Class adds CSS classes to the box.
func (v *VirtualEl[T, K]) Class(names ...string) *VirtualEl[T, K] {
	v.classes = append(v.classes, names...)
	return v
}

// Mount implements Component.
//
//go:noinline
func (v *VirtualEl[T, K]) Mount(ctx *core.Context) dom.Node {
	sc := ctx.Scope()
	var self html.Ref
	count := func() int { return len(v.items.Get()) }
	rng, onScroll := follow(ctx, &self, v.items, count, v.rowHeight, v.extra)
	total := reactive.NewComputed(sc, func() string { return strconv.Itoa(count()) }, v.items)
	pad := func(rows func() int) Component {
		return html.Div().Class("sopro-virtual-pad").Attr("aria-hidden", "true").
			BindStyle("height", pixels(sc, rows, v.rowHeight, v.items, rng))
	}
	height := strconv.Itoa(v.rowHeight) + "px"
	same := placedSame(v.same)
	root := html.Div(
		pad(func() int { return rng.Get().from }),
		core.ForFunc(window(sc, same, v.items, rng), func(p placed[T]) K { return v.key(p.row) }, same, func(p placed[T]) Component {
			return html.Div(v.render(p.row)).Class("sopro-virtual-item").Style("height", height).
				Attr("role", "listitem").Attr("aria-posinset", strconv.Itoa(p.at+1)).BindAttr("aria-setsize", total)
		}),
		pad(func() int { return count() - rng.Get().to }),
	).Class("sopro-virtual").Class(v.classes...).Ref(&self).
		Attr("role", "list").Attr("tabindex", "0").Style("height", string(v.height)).
		On("scroll", func(dom.Event) { onScroll() })
	if v.label != "" {
		root.Attr("aria-label", v.label)
	}
	if v.empty != nil {
		none := reactive.NewComputed(sc, func() bool { return count() == 0 }, v.items)
		root.Add(core.If(none, html.Div(v.empty).Class("sopro-virtual-empty"), nil))
	}
	if v.scrollTo != nil {
		first := true
		reactive.NewEffect(sc, func() {
			at := v.scrollTo.Get()
			if first { // the position at the start is applied once mounted
				first = false
				ctx.OnMount(func() {
					if n, ok := self.Node(); ok && at > 0 {
						n.SetScrollTop(at * v.rowHeight)
					}
				})
				return
			}
			if n, ok := self.Node(); ok && at >= 0 {
				n.SetScrollTop(at * v.rowHeight)
			}
		}, v.scrollTo)
	}
	return root.Mount(ctx)
}

// VirtualRows makes the grid create only the rows in view, so that it can
// be given thousands of rows at once, and returns the grid. The grid becomes a box at most height
// tall that scrolls, with its header always in view, and every row is
// rowHeight pixels tall: text that does not fit a cell is cut with an
// ellipsis.
//
// A grid with virtual rows does not expand rows (Detail) and does not turn
// into cards (Cards), since both give rows heights of their own. A row
// that scrolls out of view is unmounted: selection is kept, because it
// belongs to the application, and focus inside the row is not.
//
// It is a function and not a method of the grid because of what it costs:
// as a method, TinyGo kept 1.2 KB of it in every application with a grid.
func VirtualRows[T any, K comparable](g *GridEl[T, K], rowHeight int, height Length) *GridEl[T, K] {
	g.rowHeight, g.height = max(rowHeight, 1), height
	g.body = func(ctx *core.Context, v *gridView, table *html.Element, cols any, role func(*html.Element, string) *html.Element) {
		virtualBody(g, ctx, v, table, cols.([]gridCol[T]), role)
	}
	g.frame = func(wrap *html.Element, v *gridView) {
		wrap.Class("sopro-datagrid--virtual").Ref(&v.wrap).Attr("tabindex", "0").
			Style("max-height", string(height)).Style("--sopro-row", strconv.Itoa(g.rowHeight)+"px").
			On("scroll", func(dom.Event) {
				if v.onScroll != nil {
					v.onScroll()
				}
			})
	}
	return g
}

// virtualBody adds to the table the rows in view, between two bodies that
// stand for the rest.
func virtualBody[T any, K comparable](g *GridEl[T, K], ctx *core.Context, v *gridView, table *html.Element, cols []gridCol[T], role func(*html.Element, string) *html.Element) {
	sc := ctx.Scope()
	count := func() int { return len(g.rows.Get()) }
	rng, onScroll := follow(ctx, &v.wrap, g.rows, count, g.rowHeight, spare)
	v.onScroll = onScroll
	ctx.OnCleanup(func() { v.onScroll = nil })
	pad := func(rows func() int) Component {
		return html.Tbody(html.Tr(
			html.Td().Attr("colspan", strconv.Itoa(len(cols))).BindStyle("height", pixels(sc, rows, g.rowHeight, g.rows, rng)),
		)).Class("sopro-virtual-pad").Attr("aria-hidden", "true")
	}
	// The rows of the header and of the footer count as rows of the table.
	lead, trail := 1, 0
	if g.parts != nil && g.parts.filters != nil {
		lead = 2
	}
	if g.parts != nil && g.parts.footers != nil {
		trail = 1
	}
	table.BindAttr("aria-rowcount", reactive.NewComputed(sc, func() string { return strconv.Itoa(count() + lead + trail) }, g.rows))
	same := placedSame(g.same)
	table.Add(
		pad(func() int { return rng.Get().from }),
		core.ForFunc(window(sc, same, g.rows, rng), func(p placed[T]) K { return g.key(p.row) }, same, func(p placed[T]) Component {
			return g.row(p.row, p.at+lead-1, cols, role)
		}),
		pad(func() int { return count() - rng.Get().to }),
	)
}
