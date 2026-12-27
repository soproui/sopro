package ui

import (
	"strconv"
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
)

// headInfo describes the title of a column of the application to the
// functions that add something to it.
type headInfo struct {
	id, title, width string
	pin              Pin
	button           bool // the title is a button that sorts
}

// colHead is one title of a table that is on screen.
type colHead struct {
	headInfo
	th, grip html.Ref
}

// colHeads is the titles of one table. A grid builds its table again when
// its columns change, so they are collected anew for each context.
type colHeads struct {
	ctx   *core.Context
	heads []*colHead
}

// add returns the record of a title and whether it is the first of a new
// table.
func (t *colHeads) add(ctx *core.Context, th *html.Element, info headInfo) (h *colHead, first bool) {
	if first = ctx != t.ctx; first {
		t.ctx, t.heads = ctx, nil
	}
	h = &colHead{headInfo: info}
	th.Ref(&h.th)
	t.heads = append(t.heads, h)
	return h, first
}

// widthOf returns how wide a node is on screen.
func widthOf(n dom.Node) int {
	_, _, w, _ := n.Box()
	return w
}

// minColumn is the least a column can be made, in pixels.
const minColumn = 48

// colWidth is the width the user gave a column.
type colWidth struct {
	id string
	px int
}

func parseWidths(text string) []colWidth {
	var out []colWidth
	for _, part := range strings.Split(text, ",") {
		if id, px, ok := strings.Cut(part, ":"); ok {
			if n, err := strconv.Atoi(px); err == nil && id != "" {
				out = append(out, colWidth{id, max(n, minColumn)})
			}
		}
	}
	return out
}

func formatWidths(widths []colWidth) string {
	parts := make([]string, len(widths))
	for i, w := range widths {
		parts[i] = w.id + ":" + strconv.Itoa(w.px)
	}
	return strings.Join(parts, ",")
}

func findWidth(widths []colWidth, id string) int {
	for _, w := range widths {
		if w.id == id {
			return w.px
		}
	}
	return 0
}

func putWidth(widths []colWidth, id string, px int) []colWidth {
	for i := range widths {
		if widths[i].id == id {
			widths[i].px = px
			return widths
		}
	}
	return append(widths, colWidth{id, px})
}

// colResize is what ResizeColumns keeps.
type colResize struct {
	widths  *reactive.Signal[string]
	table   colHeads
	applied bool
}

// ResizeColumns lets the user change the width of the columns of the grid,
// and returns the grid. Each title gains a bar at its end: dragging it, or
// the left and right arrows when it has focus, makes the column narrower or
// wider. Text that does not fit a cell is cut with an ellipsis.
//
// widths holds what the user chose as "id:pixels,id:pixels": an application
// reads it to remember the widths and sets it to restore them, or to ""
// to go back to the widths the columns were declared with. nil is for a
// grid that does not remember.
//
// Until the first change the columns have the widths the browser gives
// them. From then on every column has a width in pixels and the table is as
// wide as their sum, which may be more or less than the space it has.
func ResizeColumns[T comparable, K comparable](g *GridEl[T, K], widths *reactive.Signal[string]) *GridEl[T, K] {
	if widths == nil {
		widths = reactive.NewSignal("")
	}
	r := &colResize{widths: widths}
	g.heads = append(g.heads, r.head)
	return g
}

func (r *colResize) head(ctx *core.Context, th *html.Element, info headInfo) {
	h, first := r.table.add(ctx, th, info)
	if first {
		r.applied = false
		ctx.OnMount(func() {
			reactive.NewEffect(ctx.Scope(), func() {
				if r.table.ctx == ctx { // not a table that is going away
					r.apply()
				}
			}, r.widths)
		})
	}

	var release []func()
	stop := func() {
		for _, off := range release {
			off()
		}
		release = nil
	}
	ctx.OnCleanup(stop)
	forward := func() int {
		if n, ok := h.th.Node(); ok && n.RTL() {
			return -1
		}
		return 1
	}
	th.Add(html.Div().Class("sopro-col-resize").Ref(&h.grip).
		Attr("role", "separator").Attr("tabindex", "0").Attr("aria-orientation", "vertical").
		Attr("aria-label", locale.Resize+": "+info.title).Attr("aria-valuemin", strconv.Itoa(minColumn)).
		On("pointerdown", func(e dom.Event) {
			stop()
			set := r.frozen()
			from, _ := e.Point()
			start := findWidth(set, h.id)
			doc := dom.Root()
			release = []func(){
				doc.On("pointermove", func(e dom.Event) {
					x, _ := e.Point()
					r.widths.Set(formatWidths(putWidth(set, h.id, max(minColumn, start+(x-from)*forward()))))
				}),
				doc.On("pointerup", func(dom.Event) { stop() }),
				doc.On("pointercancel", func(dom.Event) { stop() }),
			}
			e.StopPropagation() // not the start of moving the column
			e.PreventDefault()  // no text selection while dragging
		}).
		On("click", func(e dom.Event) { e.StopPropagation() }).
		On("keydown", func(e dom.Event) {
			const step = 16
			by := 0
			switch e.Key() {
			case "ArrowRight":
				by = step * forward()
			case "ArrowLeft":
				by = -step * forward()
			default:
				return
			}
			set := r.frozen()
			r.widths.Set(formatWidths(putWidth(set, h.id, max(minColumn, findWidth(set, h.id)+by))))
			e.PreventDefault()
			e.StopPropagation()
		}))
}

// frozen returns the widths chosen so far with, for every column on screen
// that has none, the width it has now.
func (r *colResize) frozen() []colWidth {
	set := parseWidths(r.widths.Get())
	for _, h := range r.table.heads {
		if n, ok := h.th.Node(); ok && findWidth(set, h.id) == 0 {
			set = append(set, colWidth{h.id, max(widthOf(n), minColumn)})
		}
	}
	return set
}

// apply gives the titles the widths chosen and the table their sum.
func (r *colResize) apply() {
	heads := r.table.heads
	if len(heads) == 0 {
		return
	}
	first, ok := heads[0].th.Node()
	if !ok {
		return
	}
	row, _ := first.Parent()
	group, _ := row.Parent()
	table, ok := group.Parent()
	if !ok {
		return
	}
	if r.widths.Get() == "" {
		if r.applied {
			r.applied = false
			for _, h := range heads {
				if n, ok := h.th.Node(); ok {
					n.SetStyle("width", h.width)
				}
			}
			table.SetStyle("width", "")
			table.SetStyle("min-width", "")
		}
		return
	}
	// Measured before anything changes: the columns with no width chosen
	// keep the one they have, and so do the columns of the grid itself.
	set := r.frozen()
	total := 0
	for _, cell := range row.ChildNodes() {
		total += widthOf(cell)
	}
	for _, h := range heads {
		if n, ok := h.th.Node(); ok {
			total += findWidth(set, h.id) - widthOf(n)
		}
	}
	r.applied = true
	for _, h := range heads {
		px := strconv.Itoa(findWidth(set, h.id))
		if n, ok := h.th.Node(); ok {
			n.SetStyle("width", px+"px")
		}
		if n, ok := h.grip.Node(); ok {
			n.SetAttr("aria-valuenow", px)
		}
	}
	table.SetStyle("width", strconv.Itoa(total)+"px")
	table.SetStyle("min-width", "0")
}

// colOrder is what ReorderColumns keeps.
type colOrder struct {
	order *reactive.Signal[string]
	all   func() []string // the IDs of every column, in order
	table colHeads
	focus string // the column to give focus back to after it moved
}

// ReorderColumns lets the user change the order of the columns of the
// grid, and returns the grid. A title is dragged onto another, or moved
// with Alt and the left and right arrows when it has focus. A pinned
// column moves among the ones pinned to the same side, and the others
// among themselves.
//
// order holds the IDs of the columns in the order chosen, separated by
// commas: an application reads it to remember the order and sets it to
// restore one. Columns it does not name come after the ones it names, in
// the order they were declared, so "" is the declared order. nil is for a
// grid that does not remember.
func ReorderColumns[T comparable, K comparable](g *GridEl[T, K], order *reactive.Signal[string]) *GridEl[T, K] {
	if order == nil {
		order = reactive.NewSignal("")
	}
	r := &colOrder{order: order}
	r.all = func() []string {
		ids := make([]string, len(g.cols))
		for i, c := range g.cols {
			ids[i] = c.id()
		}
		return ids
	}
	// Always from the order the columns were declared in, so that an empty
	// order is that one. Each column is taken as the grid has it now: the
	// user may have pinned it or given it a width since.
	declared := r.all()
	arrange := func() {
		sorted, taken := make([]GridColumn[T], 0, len(declared)), make([]bool, len(declared))
		take := func(i int) {
			for _, c := range g.cols {
				if c.id() == declared[i] {
					sorted, taken[i] = append(sorted, c), true
					return
				}
			}
		}
		for _, id := range strings.Split(order.Get(), ",") {
			for i := range declared {
				if !taken[i] && declared[i] == id {
					take(i)
				}
			}
		}
		for i := range declared {
			if !taken[i] {
				take(i)
			}
		}
		g.cols = sorted
	}
	// The table is built again when the order changes, as it is when a
	// column is hidden; the columns are put in order just before.
	g.rebuild = func(sc *reactive.Scope) reactive.Value[string] {
		return reactive.NewComputed(sc, func() string {
			arrange()
			return g.hidden.Get() + "|" + order.Get()
		}, g.hidden, order)
	}
	g.heads = append(g.heads, r.head)
	return g
}

// move puts a column before or after another.
func (r *colOrder) move(id, target string, after bool) {
	var next []string
	for _, other := range r.all() {
		switch other {
		case id:
		case target:
			if after {
				next = append(next, target, id)
			} else {
				next = append(next, id, target)
			}
		default:
			next = append(next, other)
		}
	}
	r.order.Set(strings.Join(next, ","))
}

func (r *colOrder) head(ctx *core.Context, th *html.Element, info headInfo) {
	h, _ := r.table.add(ctx, th, info)
	table := &r.table

	// The titles that share the pinning of this one, in order.
	peers := func() []*colHead {
		var out []*colHead
		for _, other := range table.heads {
			if other.pin == h.pin {
				out = append(out, other)
			}
		}
		return out
	}
	rtl := func() bool {
		n, ok := h.th.Node()
		return ok && n.RTL()
	}
	mark := func(other *colHead, class string, on bool) {
		if n, ok := other.th.Node(); ok {
			n.ToggleClass(class, on)
		}
	}

	var (
		release  []func()
		dragging bool
		target   *colHead
		after    bool
	)
	clear := func() {
		if target != nil {
			mark(target, "is-drop-before", false)
			mark(target, "is-drop-after", false)
			target = nil
		}
	}
	stop := func() {
		for _, off := range release {
			off()
		}
		release = nil
		clear()
		if dragging {
			dragging = false
			mark(h, "is-dragging", false)
		}
	}
	ctx.OnCleanup(stop)

	th.Class("sopro-col-move").Attr("aria-keyshortcuts", "Alt+ArrowLeft Alt+ArrowRight")
	if !info.button {
		th.Attr("tabindex", "0")
	}
	th.On("pointerdown", func(e dom.Event) {
		stop()
		from, _ := e.Point()
		doc := dom.Root()
		release = []func(){
			doc.On("pointermove", func(e dom.Event) {
				x, y := e.Point()
				if !dragging {
					if d := x - from; d > -6 && d < 6 {
						return // a click that trembled
					}
					dragging = true
					mark(h, "is-dragging", true)
				}
				clear()
				for _, other := range peers() {
					n, ok := other.th.Node()
					if !ok || other == h {
						continue
					}
					// Above the titles is not among them: that is where a
					// title is taken to group the rows.
					if left, top, width, _ := n.Box(); x >= left && x < left+width && y >= top {
						target, after = other, (x >= left+width/2) != rtl()
						if after {
							mark(other, "is-drop-after", true)
						} else {
							mark(other, "is-drop-before", true)
						}
					}
				}
			}),
			doc.On("pointerup", func(dom.Event) {
				to, behind := target, after
				stop()
				if to != nil {
					r.move(h.id, to.id, behind)
				}
			}),
			doc.On("pointercancel", func(dom.Event) { stop() }),
		}
	})
	th.On("keydown", func(e dom.Event) {
		if !e.AltKey() {
			return
		}
		by := 0
		switch e.Key() {
		case "ArrowRight":
			by = 1
		case "ArrowLeft":
			by = -1
		default:
			return
		}
		if rtl() {
			by = -by
		}
		e.PreventDefault()
		list := peers()
		for i, other := range list {
			if other == h && i+by >= 0 && i+by < len(list) {
				r.focus = h.id
				r.move(h.id, list[i+by].id, by > 0)
				return
			}
		}
	})
	if r.focus == info.id {
		// The table was built again because this column moved: the
		// keyboard stays on it.
		r.focus = ""
		ctx.OnMount(func() {
			n, ok := h.th.Node()
			if !ok {
				return
			}
			if inner := n.Focusables(); info.button && len(inner) > 0 {
				inner[0].Focus()
			} else {
				n.Focus()
			}
		})
	}
}
