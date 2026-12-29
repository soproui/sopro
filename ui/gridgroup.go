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

// rowGroups is what GroupRows keeps in a grid.
type rowGroups[T any] struct {
	by     *reactive.Signal[string]
	values map[string]func(T) string
	totals func(rows []T) ColumnParts
	// The groups the user closed, by path, and what counts each change.
	closed map[string]bool
	turned *reactive.Signal[int]
	// The rows of each group, by path, as of the last time they were
	// gathered, and how many times that was.
	members map[string][]T
	round   int
	panel   html.Ref
}

// ids returns the columns the rows are grouped by, outermost first.
func (s *rowGroups[T]) ids() []string {
	var out []string
	for _, id := range strings.Split(s.by.Get(), ",") {
		if s.values[id] != nil && !contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

func contains(list []string, s string) bool {
	for _, other := range list {
		if other == s {
			return true
		}
	}
	return false
}

// toggle adds a column to the grouping or takes it out.
func (s *rowGroups[T]) toggle(id string) {
	ids := s.ids()
	var next []string
	for _, other := range ids {
		if other != id {
			next = append(next, other)
		}
	}
	if len(next) == len(ids) {
		next = append(next, id)
	}
	s.by.Set(strings.Join(next, ","))
}

const (
	groupRow = iota
	groupHead
	groupFoot
)

// groupItem is one thing in the body of a grouped grid: a row, the title of
// a group or the totals of a group.
type groupItem[T any] struct {
	kind  uint8
	row   T
	level int
	path  string // of the group; empty for a row
	id    string // the column the group is of
	text  string // the value its rows share
	count int
	round int // of the totals, which are made again with the rows
}

// groupKey tells the items apart. The title of a group is made again when
// its count changes, and its totals whenever the rows do.
type groupKey[K comparable] struct {
	kind  uint8
	key   K
	path  string
	stamp int
}

// gather lays the rows out under their groups. The groups come in the order
// their first rows have, so the order of the rows decides that of the groups.
func (s *rowGroups[T]) gather(rows []T) []groupItem[T] {
	ids := s.ids()
	out := make([]groupItem[T], 0, len(rows)+8)
	s.round++
	s.members = map[string][]T{}
	var walk func(rows []T, level int, path string)
	walk = func(rows []T, level int, path string) {
		if level == len(ids) {
			for _, r := range rows {
				out = append(out, groupItem[T]{row: r})
			}
			return
		}
		id := ids[level]
		get := s.values[id]
		var order []string
		buckets := map[string][]T{}
		for _, r := range rows {
			v := get(r)
			if _, ok := buckets[v]; !ok {
				order = append(order, v)
			}
			buckets[v] = append(buckets[v], r)
		}
		for _, v := range order {
			p := path + "\x00" + id + "=" + v
			in := buckets[v]
			s.members[p] = in
			out = append(out, groupItem[T]{kind: groupHead, level: level, path: p, id: id, text: v, count: len(in)})
			if !s.closed[p] {
				walk(in, level+1, p)
			}
			if s.totals != nil {
				out = append(out, groupItem[T]{kind: groupFoot, level: level, path: p, round: s.round})
			}
		}
	}
	walk(rows, 0, "")
	return out
}

// GroupRows lets the user group the rows of the grid by the value of a
// column, and returns the grid. The grid gains a band over its titles: a
// title dragged there groups the rows by its column, and a second one
// groups them again inside each group. Every group has a row with its value
// and how many rows it holds, which opens and closes it. With ColumnMenu,
// the menu of the column groups as well, for those who do not drag.
//
// values has, by the ID of each column that can group, the text its rows
// are gathered by. by holds the IDs of the columns in use, separated by
// commas: an application reads it to remember the grouping and sets it to
// choose one. nil is for a grid that does not remember.
//
//	ui.GroupRows(grid, nil, map[string]func(Order) string{
//		"city":   func(o Order) string { return o.City },
//		"status": func(o Order) string { return o.Status },
//	})
//
// The rows grouped are the ones the grid was given: with pages, those of
// the page. Groups come in the order of their first rows. It is not for a
// grid with VirtualRows.
func GroupRows[T any, K comparable](g *GridEl[T, K], by *reactive.Signal[string], values map[string]func(T) string) *GridEl[T, K] {
	if by == nil {
		by = reactive.NewSignal("")
	}
	s := &rowGroups[T]{by: by, values: values, closed: map[string]bool{}, turned: reactive.NewSignal(0), totals: g.groupTotals}
	g.groups = s
	g.regroup = by
	title := func(id string) string {
		for _, c := range g.cols {
			if c.id() == id {
				return c.Title
			}
		}
		return id
	}
	g.band = core.Func(func(*core.Context) core.Component { return groupPanel(s, title) })
	g.groupItem = func(id string) Component {
		if values[id] == nil {
			return nil
		}
		label := locale.GroupByColumn
		if contains(s.ids(), id) {
			label = locale.Ungroup
		}
		return MenuItem(label).OnClick(func() { s.toggle(id) })
	}
	g.groupBody = func(ctx *core.Context, table *html.Element, cols any, role func(*html.Element, string) *html.Element) {
		groupBody(g, s, ctx, table, cols.([]gridCol[T]), role, title)
	}
	g.heads = append(g.heads, func(ctx *core.Context, th *html.Element, info headInfo) {
		if values[info.id] != nil && g.body == nil {
			groupDrag(s, ctx, th, info.id)
		}
	})
	return g
}

// GroupTotals gives each group of the grid a row under its rows, for a
// total, a count or an average, and returns the grid. totals is asked for
// what each column shows, by the ID of the column, given the rows of one
// group. The row stays in view while the group is closed. It is for a grid
// with GroupRows.
func GroupTotals[T any, K comparable](g *GridEl[T, K], totals func(rows []T) ColumnParts) *GridEl[T, K] {
	g.groupTotals = totals // for a GroupRows that comes after
	if g.groups != nil {
		g.groups.totals = totals
	}
	return g
}

// groupPanel is the band over the titles: what the rows are grouped by, or
// the invitation to group them.
func groupPanel[T any](s *rowGroups[T], title func(id string) string) Component {
	return html.Div(core.Switch[string](s.by, func(string) Component {
		ids := s.ids()
		if len(ids) == 0 {
			return html.Span(html.Text(locale.GroupHint)).Class("sopro-datagrid-groups-hint")
		}
		chips := html.Div().Class("sopro-datagrid-groups-list").Attr("role", "list")
		for _, id := range ids {
			name := title(id)
			chips.Add(html.Span(
				html.Text(name),
				html.Button(icons.Close()).Class("sopro-group-chip-remove").Attr("type", "button").
					Attr("aria-label", locale.Remove(name)).
					On("click", func(dom.Event) { s.toggle(id) }),
			).Class("sopro-group-chip").Attr("role", "listitem"))
		}
		return chips
	})).Class("sopro-datagrid-bar", "sopro-datagrid-bar--top", "sopro-datagrid-groups").Ref(&s.panel)
}

// groupDrag makes a title something that is dragged to the band.
func groupDrag[T any](s *rowGroups[T], ctx *core.Context, th *html.Element, id string) {
	var (
		release  []func()
		dragging bool
		self     html.Ref
	)
	mark := func(class string, on bool) {
		if n, ok := s.panel.Node(); ok {
			n.ToggleClass(class, on)
		}
	}
	over := func(x, y int) bool {
		n, ok := s.panel.Node()
		if !ok {
			return false
		}
		left, top, width, height := n.Box()
		return x >= left && x < left+width && y >= top && y < top+height
	}
	stop := func() {
		for _, off := range release {
			off()
		}
		release = nil
		if dragging {
			dragging = false
			mark("is-inviting", false)
			mark("is-over", false)
			if n, ok := self.Node(); ok {
				n.ToggleClass("is-grouping", false)
			}
		}
	}
	ctx.OnCleanup(stop)
	th.Class("sopro-col-group").Ref(&self).On("pointerdown", func(e dom.Event) {
		stop()
		fromX, fromY := e.Point()
		doc := dom.Root()
		release = []func(){
			doc.On("pointermove", func(e dom.Event) {
				x, y := e.Point()
				if !dragging {
					if dx, dy := x-fromX, y-fromY; dx > -6 && dx < 6 && dy > -6 && dy < 6 {
						return // a click that trembled
					}
					dragging = true
					mark("is-inviting", true)
					if n, ok := self.Node(); ok {
						n.ToggleClass("is-grouping", true)
					}
				}
				mark("is-over", over(x, y))
			}),
			doc.On("pointerup", func(e dom.Event) {
				x, y := e.Point()
				drop := dragging && over(x, y)
				stop()
				if drop && !contains(s.ids(), id) {
					s.toggle(id)
				}
			}),
			doc.On("pointercancel", func(dom.Event) { stop() }),
		}
	})
}

// groupBody adds to the table its rows under the titles of their groups.
func groupBody[T any, K comparable](g *GridEl[T, K], s *rowGroups[T], ctx *core.Context, table *html.Element, cols []gridCol[T], role func(*html.Element, string) *html.Element, title func(id string) string) {
	sc := ctx.Scope()
	items := reactive.NewComputedFunc(sc, func() []groupItem[T] { return s.gather(g.rows.Get()) },
		func(a, b []groupItem[T]) bool { return false }, g.rows, s.turned)
	span := strconv.Itoa(len(cols))
	table.Add(core.ForFunc(items, func(it groupItem[T]) groupKey[K] {
		switch it.kind {
		case groupHead:
			return groupKey[K]{kind: groupHead, path: it.path, stamp: it.count}
		case groupFoot:
			return groupKey[K]{kind: groupFoot, path: it.path, stamp: it.round}
		}
		return groupKey[K]{key: g.key(it.row)}
	}, func(a, b groupItem[T]) bool {
		return a.kind == b.kind && a.level == b.level && a.path == b.path && a.id == b.id &&
			a.text == b.text && a.count == b.count && a.round == b.round && g.same(a.row, b.row)
	}, func(it groupItem[T]) Component {
		level := strconv.Itoa(it.level)
		switch it.kind {
		case groupHead:
			return core.Func(func(ctx *core.Context) core.Component {
				open := reactive.NewComputed(ctx.Scope(), func() bool { return !s.closed[it.path] }, s.turned)
				expanded := reactive.NewComputed(ctx.Scope(), func() string {
					if open.Get() {
						return "true"
					}
					return "false"
				}, open)
				button := html.Button(
					icons.ChevronRight(),
					html.Span(html.Text(title(it.id)+": ")).Class("sopro-datagrid-group-name"),
					html.Span(html.Text(it.text)).Class("sopro-datagrid-group-value"),
					html.Span(html.Text(strconv.Itoa(it.count))).Class("sopro-datagrid-group-count"),
				).Class("sopro-datagrid-group-toggle").Attr("type", "button").BindAttr("aria-expanded", expanded).
					On("click", func(dom.Event) {
						s.closed[it.path] = !s.closed[it.path]
						s.turned.Set(s.turned.Get() + 1)
					})
				return role(html.Tbody(role(html.Tr(
					role(html.Td(button).Attr("colspan", span).Style("--sopro-group-level", level), "cell"),
				), "row")), "rowgroup").Class("sopro-datagrid-group").BindClass("is-open", open)
			})
		case groupFoot:
			parts := s.totals(s.members[it.path])
			tr := role(html.Tr(), "row")
			for _, col := range cols {
				td := role(col.place(html.Td(), g.cards), "cell")
				if c := parts[col.id()]; c != nil && col.utility == 0 {
					td.Add(c)
				}
				tr.Add(td)
			}
			return role(html.Tbody(tr), "rowgroup").Class("sopro-datagrid-group-foot")
		}
		return g.row(it.row, -1, cols, role)
	}))
}
