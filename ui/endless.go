package ui

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
)

// endlessNear is how close to the end of the rows, in pixels, the next
// page is asked for.
const endlessNear = 240

// EndlessRows makes a grid over an endless RemoteView grow as the user
// reaches its end: the grid gets this height and scrolls inside it, with
// its titles in place, and the next page is asked for a little before the
// last row. Under the rows a button does the same, for who does not
// scroll. The rows are the ones of the view:
//
//	list := ui.NewRemoteView(sc, load).PageSize(50).Endless()
//	grid := ui.EndlessRows(ui.DataGrid(list.Rows(), key, cols...), list, ui.Px(480))
//
// Every row asked for stays on the page, so a list read to its end weighs
// what it weighs. It does not go with VirtualRows.
//
// It is a function and not a method of the grid so that a grid without it
// does not carry its code.
func EndlessRows[T comparable, K comparable](g *GridEl[T, K], list *RemoteView[T], height Length) *GridEl[T, K] {
	g.frame = func(wrap *html.Element, v *gridView) {
		near := func() {
			if n, ok := v.wrap.Node(); ok && n.ScrollEnd() < endlessNear {
				list.More()
			}
		}
		wrap.Class("sopro-datagrid--endless").Ref(&v.wrap).Attr("tabindex", "0").
			Style("max-height", string(height)).
			On("scroll", func(dom.Event) { near() })
		wrap.Add(core.Func(func(ctx *core.Context) core.Component {
			// Rows that do not fill the height leave nothing to scroll:
			// look again when they arrive, once they are on the page.
			var wait func()
			reactive.NewEffect(ctx.Scope(), func() {
				// A list that started over is read from its top.
				if n, ok := v.wrap.Node(); ok && list.query.Get().Page == 1 && n.ScrollTop() != 0 {
					n.SetScrollTop(0)
				}
				if wait == nil {
					wait = dom.SetTimeout(0, func() {
						wait = nil
						near()
					})
				}
			}, list.rows)
			ctx.OnCleanup(func() {
				if wait != nil {
					wait()
				}
			})
			return core.If(list.more, html.Div(
				Button(locale.LoadMore).Size(Small).Disabled(list.loading).OnClick(list.More),
			).Class("sopro-datagrid-more"), nil)
		}))
	}
	return g
}
