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

// Pin keeps a column in view while the grid scrolls sideways.
type Pin uint8

// Pin positions.
const (
	PinNone  Pin = iota
	PinStart     // stays at the start edge
	PinEnd       // stays at the end edge
)

// GridColumn describes one column of a DataGrid.
type GridColumn[T any] struct {
	// ID identifies the column in the list of hidden columns. It defaults
	// to Title and must not contain a comma.
	ID    string
	Title string
	// Cell renders the column for one row.
	Cell func(row T) Component
	// Sort, when non-empty, makes the header a button that sorts by this
	// field name; see GridEl.Sort.
	Sort string
	// End aligns the column to the end edge, for numbers and actions.
	End bool
	// Width is a CSS width such as "120px".
	Width string
	// Pin keeps the column in view while the grid scrolls sideways.
	// Columns pinned to the start are shown first and those pinned to the
	// end last, whatever their position in the list.
	Pin Pin
	// Hidden makes the column start hidden; the user shows it with the
	// column chooser.
	Hidden bool
	// Locked keeps the column out of the column chooser: it is always
	// shown. Use it for the column that identifies the row.
	Locked bool
	// CardTitle makes the column the title of each card, where the grid is
	// shown as Cards: first, in bold and without its name beside it.
	CardTitle bool
	// CardSkipEmpty leaves the column out of the cards where it has nothing
	// to show; see GridEl.CardsSkipEmpty.
	CardSkipEmpty bool
}

func (c GridColumn[T]) id() string {
	if c.ID != "" {
		return c.ID
	}
	return c.Title
}

// Selection is the set of selected rows of a DataGrid, by key. It belongs
// to the application, so it outlives the page of rows on screen: rows
// selected on one page stay selected when the user moves to another.
//
// It is a reactive.Source: effects and computed values can depend on it.
type Selection[K comparable] struct {
	keys  map[K]struct{}
	order []K
	count *reactive.Signal[int]
	rev   *reactive.Signal[int]
}

// NewSelection returns an empty selection.
func NewSelection[K comparable]() *Selection[K] {
	return &Selection[K]{keys: map[K]struct{}{}, count: reactive.NewSignal(0), rev: reactive.NewSignal(0)}
}

// Subscribe implements reactive.Source.
func (s *Selection[K]) Subscribe(notify func()) (cancel func()) { return s.rev.Subscribe(notify) }

// Has reports whether the key is selected.
func (s *Selection[K]) Has(key K) bool { _, ok := s.keys[key]; return ok }

// Keys returns the selected keys, in the order they were selected.
func (s *Selection[K]) Keys() []K { return append([]K(nil), s.order...) }

// Count is the number of selected rows.
func (s *Selection[K]) Count() reactive.Value[int] { return s.count }

// Set selects or deselects the keys.
func (s *Selection[K]) Set(on bool, keys ...K) {
	changed, removed := false, false
	for _, key := range keys {
		if s.Has(key) == on {
			continue
		}
		changed = true
		if on {
			s.keys[key] = struct{}{}
			s.order = append(s.order, key)
			continue
		}
		delete(s.keys, key)
		removed = true
	}
	if removed {
		// One pass whatever the number of keys: deselecting every row of a
		// long list must not look for each of them in the order.
		order := make([]K, 0, len(s.keys))
		for _, key := range s.order {
			if s.Has(key) {
				order = append(order, key)
			}
		}
		s.order = order
	}
	if changed {
		s.changed()
	}
}

// Toggle inverts the selection of one key.
func (s *Selection[K]) Toggle(key K) { s.Set(!s.Has(key), key) }

// Clear deselects everything.
func (s *Selection[K]) Clear() {
	if len(s.order) == 0 {
		return
	}
	clear(s.keys)
	s.order = nil
	s.changed()
}

func (s *Selection[K]) changed() {
	reactive.Batch(func() {
		s.count.Set(len(s.order))
		s.rev.Set(s.rev.Get() + 1)
	})
}

// SelectionBar returns a bar shown only while rows are selected: a text
// with how many, made by label, followed by the actions that apply to them.
// The count is announced to screen readers as it changes.
func SelectionBar[K comparable](sel *Selection[K], label func(n int) string, actions ...Component) Component {
	return core.Func(func(ctx *core.Context) core.Component {
		some := reactive.NewComputed(ctx.Scope(), func() bool { return sel.count.Get() > 0 }, sel.count)
		children := append([]Component{
			html.Span(html.TextFunc(sel.count, label)).Class("sopro-selection-count"),
		}, actions...)
		return html.Div(core.If(some, HBox(children...).Gap(8).Align(AlignCenter).Wrap(), nil)).
			Class("sopro-selection-bar").Attr("role", "status").
			// What the stylesheet writes where the bar keeps its room.
			Attr("data-none", label(0))
	})
}

// GridEl is the result of DataGrid.
type GridEl[T any, K comparable] struct {
	rows        reactive.Value[[]T]
	key         func(T) K
	same        func(a, b T) bool
	cols        []GridColumn[T]
	caption     string
	empty       Component
	busy        reactive.Value[bool]
	sort        *reactive.Signal[SortBy]
	classes     []string
	minWidth    Length
	cards       bool
	cardsAlways bool
	cardsSkip   bool
	selection   *Selection[K]
	selectAll   string
	selectRow   func(T) string
	detail      func(T) Component
	expand      string
	expanded    map[K]*reactive.Signal[bool]
	hidden      *reactive.Signal[string]
	toolbars    [][]Component
	footer      []Component
	striped     bool
	lines       bool
	maxHeight   Length

	// What OnRowClick, RowClass, Current and RowMenu add to each row, and
	// what RowMenu puts around the grid.
	rowParts []func(ctx *core.Context, row T, body, tr *html.Element)
	around   func(frame Component) Component

	// Virtual rows: set by VirtualRows, so that a grid without them does
	// not carry their code.
	rowHeight int
	height    Length
	body      func(ctx *core.Context, v *gridView, table *html.Element, cols any, role func(*html.Element, string) *html.Element)
	frame     func(wrap *html.Element, v *gridView)
	// Set by SortMany.
	sortHead func(sc *reactive.Scope, th *html.Element, title, field string) *html.Element
	// Set by ColumnFilters and ColumnFooters.
	parts     *gridParts
	extraRows func(thead, table *html.Element, n int, cell func(i int, footer bool) (string, *html.Element))
	// Set by ResizeColumns and ReorderColumns: what each adds to a title,
	// and what the table is built again for.
	heads   []func(ctx *core.Context, th *html.Element, info headInfo)
	rebuild func(sc *reactive.Scope) reactive.Value[string]
	// Set by ColumnMenu: counts the changes the user made to the columns,
	// which build the table again.
	changed *reactive.Signal[int]
	// Set by GroupRows: its state, the band over the titles, what builds
	// the table again, the body with the groups and the item it gives the
	// menu of a column.
	groups      *rowGroups[T]
	groupTotals func(rows []T) ColumnParts
	band        Component
	regroup     reactive.Value[string]
	groupBody   func(ctx *core.Context, table *html.Element, cols any, role func(*html.Element, string) *html.Element)
	groupItem   func(id string) Component
	// Set by EditRows: the cell of a column while its row is edited, the
	// buttons of a row, what goes under a row and the new row.
	editCell  func(id string, row T, lead bool, shown func(T) Component) Component
	editTools func(row T, lead bool) Component
	rowNote   func(row T, lead bool, span int, role func(*html.Element, string) *html.Element) Component
	lead      func(ctx *core.Context, cols any, role func(*html.Element, string) *html.Element) Component
}

// gridView is what one mounted grid shares between its container and its
// table, which is built again when the visible columns change.
type gridView struct {
	wrap     html.Ref
	onScroll func()
}

// DataGrid returns a data table with the features of an administrative
// grid, each one opt-in: pinned columns, columns the user can hide, row
// selection, rows that expand to show details and a card layout for phones.
//
// Like Table it shows the page of rows it is given; paging, sorting and
// searching are done by whoever provides rows. A Table is lighter: prefer
// it when none of these features is needed.
func DataGrid[T comparable, K comparable](rows reactive.Value[[]T], key func(T) K, cols ...GridColumn[T]) *GridEl[T, K] {
	return DataGridFunc(rows, key, equal[T], cols...)
}

// DataGridFunc is DataGrid for rows that cannot be compared with ==, such as
// a struct with a slice in it: same tells whether a row is what it was, and
// one that is not is drawn again. Everything a DataGrid does it does too.
//
//	ui.DataGridFunc(users, userID, func(a, b User) bool {
//		return a.Name == b.Name && slices.Equal(a.Groups, b.Groups)
//	}, columns...)
func DataGridFunc[T any, K comparable](rows reactive.Value[[]T], key func(T) K, same func(a, b T) bool, cols ...GridColumn[T]) *GridEl[T, K] {
	var hidden []string
	for _, c := range cols {
		if c.Hidden && !c.Locked {
			hidden = append(hidden, c.id())
		}
	}
	selectRow := locale.SelectRow
	return &GridEl[T, K]{
		rows: rows, key: key, same: same, cols: cols,
		selectAll: locale.SelectAllRows, selectRow: func(T) string { return selectRow },
		expand:   locale.ShowDetails,
		expanded: map[K]*reactive.Signal[bool]{},
		hidden:   reactive.NewSignal(strings.Join(hidden, ",")),
	}
}

// Caption sets the accessible name of the grid. It is not shown.
func (g *GridEl[T, K]) Caption(text string) *GridEl[T, K] { g.caption = text; return g }

// Empty sets what is shown, in place of the rows, when there are none and
// the grid is not busy.
func (g *GridEl[T, K]) Empty(c Component) *GridEl[T, K] { g.empty = c; return g }

// Busy marks the grid as loading while v is true.
func (g *GridEl[T, K]) Busy(v reactive.Value[bool]) *GridEl[T, K] { g.busy = v; return g }

// Sort connects the sortable column headers to s, as in Table.
func (g *GridEl[T, K]) Sort(s *reactive.Signal[SortBy]) *GridEl[T, K] { g.sort = s; return g }

// Toolbar puts what works on the list above its titles, inside the frame
// of the grid: a search, the buttons that add or export, the chooser of
// columns.
//
//	grid.Toolbar(ui.FilterText(view.Search(), "Search"), ui.Spacer(), ui.Button("New order"))
func (g *GridEl[T, K]) Toolbar(children ...Component) *GridEl[T, K] {
	g.toolbars = append(g.toolbars[:0], children)
	return g
}

// ToolbarRow adds a line under the Toolbar, and may be called more than
// once: the filters under the search, or a SelectionBar. A line with nothing
// but a SelectionBar is always there, and says that none is selected until
// one is: the rows do not move from under the pointer that selects them.
//
//	grid.Toolbar(search, ui.Spacer(), add).ToolbarRow(ui.SelectionBar(picked, countText, remove))
func (g *GridEl[T, K]) ToolbarRow(children ...Component) *GridEl[T, K] {
	g.toolbars = append(g.toolbars, children)
	return g
}

// Footer puts what closes the list under its rows, inside the frame of the
// grid; the pages, most of the time:
//
//	grid.Footer(ui.Pager(view.Page(), view.Pages()).Items(view.Count(), view.PageSize()))
func (g *GridEl[T, K]) Footer(children ...Component) *GridEl[T, K] {
	g.footer = children
	return g
}

// Striped tints every other row, which helps the eye follow a wide one.
func (g *GridEl[T, K]) Striped() *GridEl[T, K] { g.striped = true; return g }

// Lines draws a line between the columns of the rows, as the titles have.
func (g *GridEl[T, K]) Lines() *GridEl[T, K] { g.lines = true; return g }

// MaxHeight keeps the grid at most this tall: past it the rows scroll
// under the titles, which stay in place, as the totals do. It has no
// effect on a grid of cards, nor with VirtualRows or EndlessRows, which
// have a height of their own.
func (g *GridEl[T, K]) MaxHeight(l Length) *GridEl[T, K] { g.maxHeight = l; return g }

// Class adds CSS classes to the scrolling container of the grid.
func (g *GridEl[T, K]) Class(names ...string) *GridEl[T, K] {
	g.classes = append(g.classes, names...)
	return g
}

// MinWidth keeps the table at least this wide, so that it scrolls sideways
// inside its container instead of squeezing its columns. Pinned columns
// only show their effect when the grid scrolls.
func (g *GridEl[T, K]) MinWidth(l Length) *GridEl[T, K] { g.minWidth = l; return g }

// Cards shows each row as a card on viewports narrower than ui.MD: the
// cells are stacked, each one preceded by the title of its column. The
// row of titles is not shown there, so sorting needs another control; the
// filters and the totals are shown.
func (g *GridEl[T, K]) Cards() *GridEl[T, K] { g.cards = true; return g }

// CardsAlways shows each row as a card at every width, as Cards does on
// narrow viewports. It suits a grid inside a narrow panel.
func (g *GridEl[T, K]) CardsAlways() *GridEl[T, K] { g.cards, g.cardsAlways = true, true; return g }

// CardsSkipEmpty leaves out of each card the columns that have nothing to
// show for that row, so that more cards fit on a phone. Empty is a cell
// without a component or with a text that is "". See
// GridColumn.CardSkipEmpty for one column only.
func (g *GridEl[T, K]) CardsSkipEmpty() *GridEl[T, K] { g.cardsSkip = true; return g }

// Selection adds a column of checkboxes bound to sel, and one in the header
// that selects or deselects every row on screen.
func (g *GridEl[T, K]) Selection(sel *Selection[K]) *GridEl[T, K] { g.selection = sel; return g }

// SelectionLabels sets the accessible names of the header checkbox and of
// the checkbox of each row (default "Select all rows" and "Select row").
// Name the row: "Select Ana Souza".
func (g *GridEl[T, K]) SelectionLabels(all string, row func(T) string) *GridEl[T, K] {
	g.selectAll, g.selectRow = all, row
	return g
}

// Detail makes each row expandable: a button at the start of the row shows
// what render returns in a full-width row below it. The content is mounted
// when the row is expanded, so it can load its own data, and it can be
// another DataGrid.
func (g *GridEl[T, K]) Detail(render func(row T) Component) *GridEl[T, K] {
	g.detail = render
	return g
}

// DetailLabel sets the accessible name of the button that expands a row
// (default "Show details").
func (g *GridEl[T, K]) DetailLabel(text string) *GridEl[T, K] { g.expand = text; return g }

// HiddenColumns is the list of hidden column IDs, separated by commas. The
// column chooser changes it; the application can read it to remember the
// choice and set it to restore one.
func (g *GridEl[T, K]) HiddenColumns() *reactive.Signal[string] { return g.hidden }

func (g *GridEl[T, K]) isHidden(id string) bool {
	for _, h := range strings.Split(g.hidden.Get(), ",") {
		if h == id {
			return true
		}
	}
	return false
}

func (g *GridEl[T, K]) setHidden(id string, hide bool) {
	var next []string
	for _, c := range g.cols {
		cid := c.id()
		if c.Locked {
			continue
		}
		if (cid == id && hide) || (cid != id && g.isHidden(cid)) {
			next = append(next, cid)
		}
	}
	g.hidden.Set(strings.Join(next, ","))
}

// ColumnChooser returns a button that opens the list of columns, each with
// a checkbox to show or hide it. Place it near the grid, usually in the
// toolbar above it. Locked columns are not listed.
func (g *GridEl[T, K]) ColumnChooser(label string) Component {
	return Popover(Text(label), core.Func(func(ctx *core.Context) core.Component {
		list := html.Div().Class("sopro-column-chooser").Attr("role", "group").Attr("aria-label", label)
		for _, c := range g.cols {
			if c.Locked {
				continue
			}
			id := c.id()
			shown := reactive.NewComputed(ctx.Scope(), func() bool { return !g.isHidden(id) }, g.hidden)
			list.Add(html.Label(
				html.Input("checkbox").Class("sopro-checkbox").BindBoolProp("checked", shown).
					On("change", func(e dom.Event) { g.setHidden(id, !e.Checked()) }),
				html.Span(html.Text(c.Title)),
			).Class("sopro-check"))
		}
		return list
	}))
}

// gridCol is a column as laid out: one of the application's or one the
// grid adds for selection and expansion.
type gridCol[T any] struct {
	GridColumn[T]
	utility uint8 // 0, utilSelect or utilExpand
	index   int   // position among the visible columns
	offset  string
	edge    bool // the pinned column next to the scrolling ones
}

const (
	utilSelect = 1 + iota
	utilExpand
	utilEdit
)

// layout returns the visible columns in display order with the offsets of
// the pinned ones.
func (g *GridEl[T, K]) layout() []gridCol[T] {
	var start, middle, end []gridCol[T]
	for _, c := range g.cols {
		if !c.Locked && g.isHidden(c.id()) {
			continue
		}
		switch c.Pin {
		case PinStart:
			start = append(start, gridCol[T]{GridColumn: c})
		case PinEnd:
			end = append(end, gridCol[T]{GridColumn: c})
		default:
			middle = append(middle, gridCol[T]{GridColumn: c})
		}
	}
	// The grid's own columns come first and follow the pinning of the
	// start edge, so that they do not scroll away from pinned neighbours.
	pin := PinNone
	if len(start) > 0 {
		pin = PinStart
	}
	var utility []gridCol[T]
	if g.selection != nil {
		utility = append(utility, gridCol[T]{GridColumn: GridColumn[T]{Width: "44px", Pin: pin}, utility: utilSelect})
	}
	if g.detail != nil && g.body == nil {
		utility = append(utility, gridCol[T]{GridColumn: GridColumn[T]{Width: "44px", Pin: pin}, utility: utilExpand})
	}
	if pin == PinStart {
		start = append(utility, start...)
	} else {
		middle = append(utility, middle...)
	}

	// The buttons that edit a row come last, with the columns pinned to the
	// end when there are any.
	if g.editTools != nil {
		tools := gridCol[T]{GridColumn: GridColumn[T]{Width: "92px"}, utility: utilEdit}
		if len(end) > 0 {
			tools.Pin = PinEnd
			end = append(end, tools)
		} else {
			middle = append(middle, tools)
		}
	}

	offsets := func(cols []gridCol[T]) {
		var widths []string
		for i := range cols {
			switch len(widths) {
			case 0:
				cols[i].offset = "0px"
			case 1:
				cols[i].offset = widths[0]
			default:
				cols[i].offset = "calc(" + strings.Join(widths, " + ") + ")"
			}
			if w := cols[i].Width; w != "" {
				widths = append(widths, w)
			}
		}
	}
	offsets(start)
	if len(start) > 0 {
		start[len(start)-1].edge = true
	}
	// End offsets are measured from the end edge: lay them out reversed.
	for i, j := 0, len(end)-1; i < j; i, j = i+1, j-1 {
		end[i], end[j] = end[j], end[i]
	}
	offsets(end)
	if len(end) > 0 {
		end[len(end)-1].edge = true
	}
	for i, j := 0, len(end)-1; i < j; i, j = i+1, j-1 {
		end[i], end[j] = end[j], end[i]
	}
	all := append(append(start, middle...), end...)
	for i := range all {
		all[i].index = i
	}
	return all
}

// place applies to a header or data cell what its column asks for. The
// offset of a pinned cell is measured in the browser (dom.Node.TrackPins);
// the one computed from the declared widths is only the starting value.
func (c gridCol[T]) place(cell *html.Element, cards bool) *html.Element {
	inset := "var(--sopro-pin-" + strconv.Itoa(c.index) + ", " + c.offset + ")"
	if c.End {
		cell.Class("sopro-cell--end")
	}
	if c.utility != 0 {
		cell.Class("sopro-cell--utility")
	}
	switch c.Pin {
	case PinStart:
		cell.Class("sopro-cell--pin").Style("inset-inline-start", inset).Attr("data-pin", "start")
		if c.edge {
			cell.Class("sopro-cell--pin-start")
		}
	case PinEnd:
		cell.Class("sopro-cell--pin").Style("inset-inline-end", inset).Attr("data-pin", "end")
		if c.edge {
			cell.Class("sopro-cell--pin-end")
		}
	}
	if cards {
		cell.Attr("role", "cell")
		if c.CardTitle {
			cell.Class("sopro-cell--card-title")
		} else if c.Title != "" {
			cell.Attr("data-label", c.Title)
		}
		if c.CardSkipEmpty {
			cell.Class("sopro-cell--skip")
		}
	}
	return cell
}

// Mount implements Component. The table is built again when the set of
// visible columns changes; selection and expanded rows are kept.
//
//go:noinline
func (g *GridEl[T, K]) Mount(ctx *core.Context) dom.Node {
	v := &gridView{}
	columns := reactive.Value[string](g.hidden)
	if g.rebuild != nil {
		columns = g.rebuild(ctx.Scope())
	}
	if g.changed != nil {
		base := columns
		columns = reactive.NewComputed(ctx.Scope(), func() string {
			return base.Get() + "#" + strconv.Itoa(g.changed.Get())
		}, base, g.changed)
	}
	if g.regroup != nil {
		base := columns
		columns = reactive.NewComputed(ctx.Scope(), func() string {
			return base.Get() + "~" + g.regroup.Get()
		}, base, g.regroup)
	}
	wrap := html.Div(core.Switch(columns, func(string) Component {
		return core.Func(func(c *core.Context) core.Component { return g.table(c, v) })
	})).Class("sopro-table-wrap", "sopro-datagrid-wrap").Class(g.classes...)
	if g.frame != nil {
		g.frame(wrap, v)
	} else if g.maxHeight != "" {
		wrap.Class("sopro-datagrid--scroll").Style("max-height", string(g.maxHeight))
	}
	if g.striped {
		wrap.Class("sopro-datagrid--striped")
	}
	if g.lines {
		wrap.Class("sopro-datagrid--lines")
	}
	// The frame holds the table between what the application puts above
	// and below it.
	frame := html.Div().Class("sopro-datagrid-frame")
	for _, bar := range g.toolbars {
		if len(bar) > 0 {
			frame.Add(html.Div(bar...).Class("sopro-datagrid-bar", "sopro-datagrid-bar--top"))
		}
	}
	if g.band != nil && g.body == nil { // rows drawn as they scroll are not grouped
		frame.Add(g.band)
	}
	frame.Add(wrap)
	if len(g.footer) > 0 {
		frame.Add(html.Div(g.footer...).Class("sopro-datagrid-bar", "sopro-datagrid-bar--bottom"))
	}
	if g.busy != nil {
		frame.BindClass("is-busy", g.busy)
	}
	if g.cards && g.body == nil {
		// The card layout is a class, so that it can also be always on.
		wrap.Class("sopro-datagrid--cards")
		if g.cardsSkip {
			wrap.Class("sopro-datagrid--skip")
		}
		if g.cardsAlways {
			wrap.Class("is-cards")
		} else {
			query := MediaBelow(MD)
			narrow := reactive.NewSignal(dom.MatchMedia(query))
			ctx.OnCleanup(dom.OnMediaChange(query, narrow.Set))
			wrap.BindClass("is-cards", narrow)
		}
	}
	if g.around != nil {
		return g.around(frame).Mount(ctx)
	}
	return frame.Mount(ctx)
}

func (g *GridEl[T, K]) table(ctx *core.Context, v *gridView) core.Component {
	sc := ctx.Scope()
	cols := g.layout()
	role := func(el *html.Element, name string) *html.Element {
		// Explicit roles keep the table semantics when the card layout
		// changes the display of its elements.
		if g.cards && g.body == nil {
			el.Attr("role", name)
		}
		return el
	}

	head := role(html.Tr(), "row")
	for _, col := range cols {
		th := col.place(html.Th().Attr("scope", "col"), false)
		role(th, "columnheader")
		if col.Width != "" {
			th.Style("width", col.Width)
		}
		switch {
		case col.utility == utilSelect:
			if g.cards && g.body == nil {
				// As cards there is no column under the box to say what
				// it selects: the stylesheet writes its name beside it there.
				head.Add(th.Add(html.Label(g.selectAllBox(sc)).Class("sopro-select-all").Attr("data-label", g.selectAll)))
			} else {
				head.Add(th.Add(g.selectAllBox(sc)))
			}
		case col.utility == utilExpand:
			head.Add(th.Add(html.Span(html.Text(g.expand)).Class("sopro-sr-only")))
		case col.utility == utilEdit:
			head.Add(th.Add(html.Span(html.Text(locale.EditRow)).Class("sopro-sr-only")))
		case col.Sort != "" && g.sortHead != nil:
			head.Add(g.sortHead(sc, th, col.Title, col.Sort))
		case col.Sort != "" && g.sort != nil:
			head.Add(sortHeader(sc, th, col.Title, col.Sort, g.sort))
		default:
			head.Add(th.Add(html.Text(col.Title)))
		}
		if col.utility == 0 {
			for _, add := range g.heads {
				add(ctx, th, headInfo{col.id(), col.Title, col.Width, col.Pin, col.Sort != "" && (g.sort != nil || g.sortHead != nil)})
			}
		}
	}

	thead := role(html.Thead(head), "rowgroup")
	table := role(html.Table(thead), "table").Class("sopro-table", "sopro-datagrid")
	for _, col := range cols {
		if col.Pin != PinNone {
			var self html.Ref
			table.Ref(&self)
			ctx.OnMount(func() {
				if n, ok := self.Node(); ok {
					ctx.OnCleanup(n.TrackPins())
				}
			})
			break
		}
	}
	if g.lead != nil {
		table.Add(g.lead(ctx, cols, role))
	}
	if g.body != nil {
		g.body(ctx, v, table, cols, role)
	} else if g.groupBody != nil {
		g.groupBody(ctx, table, cols, role)
	} else {
		table.Add(core.ForFunc(g.rows, g.key, g.same, func(row T) Component {
			return g.row(row, -1, cols, role)
		}))
	}
	if g.empty != nil {
		deps := []reactive.Source{g.rows}
		if g.busy != nil {
			deps = append(deps, g.busy)
		}
		isEmpty := reactive.NewComputed(sc, func() bool {
			return len(g.rows.Get()) == 0 && (g.busy == nil || !g.busy.Get())
		}, deps...)
		table.Add(core.If(isEmpty, html.Tbody(
			html.Tr(html.Td(g.empty).Attr("colspan", strconv.Itoa(len(cols))).Class("sopro-table-empty")),
		), nil))
	}
	// One more row in the header and one in the footer, for the grids
	// that have filters or totals.
	if g.extraRows != nil {
		g.extraRows(thead, table, len(cols), func(i int, footer bool) (string, *html.Element) {
			return cols[i].id(), role(cols[i].place(html.Td(), footer), "cell")
		})
	}
	if g.caption != "" {
		table.Attr("aria-label", g.caption)
	}
	if g.minWidth != "" {
		table.Style("min-width", string(g.minWidth))
	}
	if g.busy != nil {
		table.BindAttr("aria-busy", reactive.NewComputed(sc, func() string {
			if g.busy.Get() {
				return "true"
			}
			return "false"
		}, g.busy))
	}
	return table
}

// row renders one row as its own <tbody>, which holds the row and, while
// expanded, its detail row. A table may have many bodies, and one element
// per item is what core.For needs.
//
// at is the position of the row among all rows when only some of them
// exist (VirtualRows), and -1 otherwise.
// atLead is the place of the row being added, which is before the rows.
const atLead = -2

func (g *GridEl[T, K]) row(row T, at int, cols []gridCol[T], role func(*html.Element, string) *html.Element) Component {
	return core.Func(func(ctx *core.Context) core.Component {
		sc := ctx.Scope()
		key := g.key(row)
		body := role(html.Tbody(), "rowgroup").Class("sopro-datagrid-row")
		tr := role(html.Tr(), "row")
		if at >= 0 {
			tr.Attr("aria-rowindex", strconv.Itoa(at+2)) // the header is row 1
		}
		// A row being added is not one of the rows yet: it is not
		// selected and has no detail.
		lead := at == atLead
		if !lead {
			for _, add := range g.rowParts {
				add(ctx, row, body, tr)
			}
		}

		var open *reactive.Signal[bool]
		if g.detail != nil && g.body == nil && !lead {
			if open = g.expanded[key]; open == nil {
				open = reactive.NewSignal(false)
				g.expanded[key] = open
			}
			body.BindClass("is-expanded", open)
		}
		for _, col := range cols {
			td := col.place(html.Td(), g.cards)
			switch col.utility {
			case utilSelect:
				if lead {
					break
				}
				selected := reactive.NewComputed(sc, func() bool { return g.selection.Has(key) }, g.selection)
				body.BindClass("is-selected", selected)
				td.Add(html.Input("checkbox").Class("sopro-checkbox").Attr("aria-label", g.selectRow(row)).
					BindBoolProp("checked", selected).
					On("change", func(e dom.Event) { g.selection.Set(e.Checked(), key) }))
			case utilExpand:
				if lead {
					break
				}
				button := IconButton(icons.ChevronRight()).Label(g.expand).Variant(Ghost).Size(Small).
					Class("sopro-datagrid-expand").OnClick(func() { open.Set(!open.Get()) })
				button.Element().BindAttr("aria-expanded", reactive.NewComputed(sc, func() string {
					if open.Get() {
						return "true"
					}
					return "false"
				}, open))
				td.Add(button)
			case utilEdit:
				td.Add(g.editTools(row, lead))
			default:
				if g.editCell != nil {
					td.Add(g.editCell(col.id(), row, lead, col.Cell))
				} else {
					td.Add(col.Cell(row))
				}
			}
			tr.Add(td)
		}
		body.Add(tr)
		if g.rowNote != nil {
			body.Add(g.rowNote(row, lead, len(cols), role))
		}
		if open != nil {
			body.Add(core.If(open, core.Func(func(*core.Context) core.Component {
				return role(html.Tr(
					// The inner box stays in view, as wide as the visible part
					// of the grid, while the row itself scrolls sideways.
					role(html.Td(html.Div(g.detail(row)).Class("sopro-datagrid-detail-box")), "cell").
						Attr("colspan", strconv.Itoa(len(cols))),
				), "row").Class("sopro-datagrid-detail")
			}), nil))
		}
		return body
	})
}

// selectAllBox is the header checkbox: checked when every row on screen is
// selected, indeterminate when only some are.
func (g *GridEl[T, K]) selectAllBox(sc *reactive.Scope) Component {
	count := func() (selected, total int) {
		rows := g.rows.Get()
		for _, r := range rows {
			if g.selection.Has(g.key(r)) {
				selected++
			}
		}
		return selected, len(rows)
	}
	all := reactive.NewComputed(sc, func() bool {
		n, total := count()
		return total > 0 && n == total
	}, g.rows, g.selection)
	some := reactive.NewComputed(sc, func() bool {
		n, total := count()
		return n > 0 && n < total
	}, g.rows, g.selection)
	return html.Input("checkbox").Class("sopro-checkbox").Attr("aria-label", g.selectAll).
		BindBoolProp("checked", all).BindBoolProp("indeterminate", some).
		On("change", func(e dom.Event) {
			keys := make([]K, 0, len(g.rows.Get()))
			for _, r := range g.rows.Get() {
				keys = append(keys, g.key(r))
			}
			g.selection.Set(e.Checked(), keys...)
		})
}
