package ui

import (
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
)

// OnRowClick makes the rows answer a click, and Enter when a row has the
// focus: fn gets the row. A click on something of its own in the row, such
// as a button, a link or a checkbox, and one that ends a selection of text,
// are not of the row.
//
// Each row becomes a stop of Tab. Say in the first column what opens, for
// who hears the row instead of seeing it.
func (g *GridEl[T, K]) OnRowClick(fn func(row T)) *GridEl[T, K] {
	return g.OnRowClickIf(func(T) bool { return true }, fn)
}

// OnRowClickIf is OnRowClick for the rows that can returns true for: the
// folders of a list with files. The others have neither the pointer nor the
// stop of Tab. can is asked again when the row changes.
func (g *GridEl[T, K]) OnRowClickIf(can func(row T) bool, fn func(row T)) *GridEl[T, K] {
	g.rowParts = append(g.rowParts, func(_ *core.Context, row T, _, tr *html.Element) {
		if !can(row) {
			return
		}
		var self html.Ref
		tr.Ref(&self).Class("sopro-datagrid-press").Attr("tabindex", "0").
			On("click", func(e dom.Event) {
				if !e.OnControl() && !dom.TextSelected() {
					fn(row)
				}
			}).
			On("keydown", func(e dom.Event) {
				if n, _ := self.Node(); e.Key() == "Enter" && e.TargetIs(n) {
					e.PreventDefault()
					fn(row)
				}
			})
	})
	return g
}

// RowClass gives each row the CSS classes that fn returns for it, separated
// by spaces: "" for none. They are read again when the row changes.
func (g *GridEl[T, K]) RowClass(fn func(row T) string) *GridEl[T, K] {
	g.rowParts = append(g.rowParts, func(_ *core.Context, row T, body, _ *html.Element) {
		body.Class(strings.Fields(fn(row))...)
	})
	return g
}

// Current marks the row whose key is the one key holds: the record shown
// beside the grid, for instance. It is one row, and has nothing to do with
// the rows the user selects with the checkboxes.
func (g *GridEl[T, K]) Current(key reactive.Value[K]) *GridEl[T, K] {
	g.rowParts = append(g.rowParts, func(ctx *core.Context, row T, body, tr *html.Element) {
		own := g.key(row)
		is := reactive.NewComputed(ctx.Scope(), func() bool { return key.Get() == own }, key)
		body.BindClass("is-current", is)
		tr.BindAttr("aria-current", reactive.NewComputed(ctx.Scope(), func() string { return boolText(is.Get()) }, is))
	})
	return g
}

// RowMenu gives the rows of g a menu of their own in the place of the
// browser's: it opens with the secondary button of the mouse, with a long
// press on a touch screen, and with Shift+F10 when the focus is in the row.
// items is called at each opening, with the row; when it returns none the
// browser's own menu opens. label names the menu for assistive technology.
//
//	ui.RowMenu(grid, "Actions of the order", func(o Order) []ui.Component {
//		return []ui.Component{ui.MenuItem("Open").OnClick(func() { open(o) })}
//	})
//
// Who does not know the secondary button does not find the menu: what is in
// it has to be reached in another way too.
func RowMenu[T any, K comparable](g *GridEl[T, K], label string, items func(row T) []Component) *GridEl[T, K] {
	type placed struct {
		row  T
		node dom.Node
	}
	rows := map[*placed]struct{}{} // the ones on the page
	g.rowParts = append(g.rowParts, func(ctx *core.Context, row T, body, _ *html.Element) {
		body.Use(func(_ *core.Context, n dom.Node) {
			p := &placed{row, n}
			rows[p] = struct{}{}
			ctx.OnCleanup(func() { delete(rows, p) })
		})
	})
	g.around = func(frame Component) Component {
		return ContextMenu(label, frame).Items(func(e dom.Event) []Component {
			for p := range rows {
				if e.TargetWithin(p.node) {
					return items(p.row)
				}
			}
			return nil
		})
	}
	return g
}
