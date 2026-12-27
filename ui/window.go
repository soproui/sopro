package ui

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui/icons"
)

// trackPointer tracks the pointer from the pointerdown e until it is released,
// telling move how far it has gone and end that it is over. The returned
// function stops following early, when what is dragged goes away.
func trackPointer(e dom.Event, move func(dx, dy int), end func()) (stop func()) {
	x0, y0 := e.Point()
	var offs []func()
	stop = func() {
		for _, off := range offs {
			off()
		}
		offs = nil
	}
	finish := func(dom.Event) {
		stop()
		if end != nil {
			end()
		}
	}
	doc := dom.Root()
	offs = []func(){
		doc.On("pointermove", func(e dom.Event) {
			x, y := e.Point()
			move(x-x0, y-y0)
		}),
		doc.On("pointerup", finish),
		doc.On("pointercancel", finish),
	}
	e.PreventDefault() // no text selection while dragging
	return stop
}

// SheetEl is the result of BottomSheet.
type SheetEl struct {
	dialog *DialogEl
}

// BottomSheet returns a panel that comes up from the bottom edge, shown
// while open is true: the place for the actions or the details of what the
// user just touched on a phone. It is as tall as its content, up to most of
// the viewport, and on a wide screen it stays centered with a width that is
// comfortable to read.
//
// It behaves as Dialog does, and the handle at its top can also be dragged
// down to close it. Dragging is a shortcut: the close button, Escape and
// the backdrop do the same.
func BottomSheet(open *reactive.Signal[bool], title string, body ...Component) *SheetEl {
	return &SheetEl{dialog: Dialog(open, title, body...)}
}

// Height sets the height (default: that of the content). It never exceeds
// the viewport.
func (s *SheetEl) Height(l Length) *SheetEl { s.dialog.height = l; return s }

// Header sets what the band at the top shows in the place of the title,
// which still names the sheet for assistive technology.
func (s *SheetEl) Header(children ...Component) *SheetEl { s.dialog.Header(children...); return s }

// Footer sets the content of the footer, usually the action buttons.
func (s *SheetEl) Footer(children ...Component) *SheetEl { s.dialog.Footer(children...); return s }

// CloseLabel sets the accessible name of the close button (default "Close").
func (s *SheetEl) CloseLabel(text string) *SheetEl { s.dialog.CloseLabel(text); return s }

// Mount implements Component.
//
//go:noinline
func (s *SheetEl) Mount(ctx *core.Context) dom.Node {
	var n dom.Node
	var stop func()
	pulled := 0
	settle := func() {
		n.ToggleClass("is-dragging", false)
		n.SetStyle("transform", "")
		_, _, _, height := n.Box()
		if pulled*3 > max(height, 120) { // more than a third of the way out
			s.dialog.open.Set(false)
		}
		pulled, stop = 0, nil
	}
	s.dialog.classes = []string{"sopro-drawer", "sopro-drawer--block", "sopro-sheet"}
	s.dialog.head = html.Div(html.Span().Class("sopro-sheet-handle")).Class("sopro-sheet-grip").
		Attr("aria-hidden", "true").
		On("pointerdown", func(e dom.Event) {
			n.ToggleClass("is-dragging", true)
			if stop != nil {
				stop()
			}
			stop = trackPointer(e, func(_, dy int) {
				pulled = max(dy, 0)
				n.SetStyle("transform", "translateY("+strconv.Itoa(pulled)+"px)")
			}, settle)
		})
	ctx.OnCleanup(func() {
		if stop != nil {
			stop()
		}
	})
	n = s.dialog.Mount(ctx)
	return n
}

// WindowEl is the result of Window.
type WindowEl struct {
	open       *reactive.Signal[bool]
	title      string
	body       []Component
	closeLabel string
	classes    []string
	fixed      bool
	placed     bool
	x, y, w, h int
	node       dom.Node
}

// The smallest a window gets, and how far an arrow key takes it.
const (
	minWindowWidth  = 200
	minWindowHeight = 120
	windowStep      = 16
)

// windows are the open windows, from the one at the back to the one in
// front.
var windows []*WindowEl

// Window returns a floating panel shown while open is true, for what the
// user keeps at hand while working on the page: notes, a calculator, the
// details of another record. Unlike Dialog it does not block the page.
//
// The user moves it by its title bar and resizes it by its corner, and it
// never leaves the viewport. With focus on the title bar the arrow keys
// move it and Shift with an arrow resizes it. Touching a window brings it
// in front of the others; Escape or its close button closes it, and focus
// returns to where it was. A window opens where it was left.
//
// The body is mounted only while the window is open.
func Window(open *reactive.Signal[bool], title string, body ...Component) *WindowEl {
	return &WindowEl{open: open, title: title, body: body, closeLabel: locale.Close, w: 420, h: 320}
}

// Size sets the width and the height the window opens with, in pixels
// (default 420 by 320).
func (w *WindowEl) Size(width, height int) *WindowEl { w.w, w.h = width, height; return w }

// At sets where the window opens, in pixels from the left and the top of
// the viewport (default: centered).
func (w *WindowEl) At(left, top int) *WindowEl { w.x, w.y, w.placed = left, top, true; return w }

// FixedSize takes the resizing corner away.
func (w *WindowEl) FixedSize() *WindowEl { w.fixed = true; return w }

// CloseLabel sets the accessible name of the close button (default "Close").
func (w *WindowEl) CloseLabel(text string) *WindowEl { w.closeLabel = text; return w }

// Class adds CSS classes to the window.
func (w *WindowEl) Class(names ...string) *WindowEl {
	w.classes = append(w.classes, names...)
	return w
}

// Mount implements Component.
//
//go:noinline
func (w *WindowEl) Mount(ctx *core.Context) dom.Node {
	return core.If(w.open, core.Func(w.render), nil).Mount(ctx)
}

// fit keeps the window inside the viewport and no smaller than it may be,
// then puts the element where the numbers say.
func (w *WindowEl) fit() {
	vw, vh := dom.Root().Extent()
	w.w, w.h = max(w.w, minWindowWidth), max(w.h, minWindowHeight)
	if vw > 0 && vh > 0 { // a viewport that can be measured
		w.w, w.h = min(w.w, vw), min(w.h, vh)
		w.x, w.y = min(w.x, vw-w.w), min(w.y, vh-w.h)
	}
	w.x, w.y = max(w.x, 0), max(w.y, 0)
	for i, v := range [4]int{w.x, w.y, w.w, w.h} {
		w.node.SetStyle([4]string{"left", "top", "width", "height"}[i], strconv.Itoa(v)+"px")
	}
}

// raise brings the window in front of the others.
func (w *WindowEl) raise() {
	w.leave()
	windows = append(windows, w)
	for i, o := range windows {
		o.node.SetStyle("z-index", strconv.Itoa(110+i)) // over the app bar, under the menus
	}
}

// leave takes the window out of the open ones.
func (w *WindowEl) leave() {
	for i, o := range windows {
		if o == w {
			windows = append(windows[:i], windows[i+1:]...)
			return
		}
	}
}

func (w *WindowEl) render(ctx *core.Context) Component {
	titleID := NewID("sopro-window-title")
	var stop func()
	// drag follows the pointer, changing what change says from where the
	// window was when the pointer went down.
	drag := func(change func(x, y, width, height, dx, dy int)) func(dom.Event) {
		return func(e dom.Event) {
			x, y, width, height := w.x, w.y, w.w, w.h
			if stop != nil {
				stop() // a second pointer went down before the first left
			}
			stop = trackPointer(e, func(dx, dy int) {
				change(x, y, width, height, dx, dy)
				w.fit()
			}, nil)
		}
	}

	bar := html.Div(html.H2(html.Text(w.title)).ID(titleID).Class("sopro-window-title")).
		Class("sopro-window-bar").Attr("tabindex", "0").Attr("role", "group").Attr("aria-labelledby", titleID).
		On("pointerdown", drag(func(x, y, _, _, dx, dy int) { w.x, w.y = x+dx, y+dy })).
		On("keydown", func(e dom.Event) {
			dx, dy := 0, 0
			switch e.Key() {
			case "ArrowLeft":
				dx = -windowStep
			case "ArrowRight":
				dx = windowStep
			case "ArrowUp":
				dy = -windowStep
			case "ArrowDown":
				dy = windowStep
			default:
				return
			}
			e.PreventDefault() // the page does not scroll
			if e.ShiftKey() && !w.fixed {
				w.w, w.h = w.w+dx, w.h+dy
			} else if !e.ShiftKey() {
				w.x, w.y = w.x+dx, w.y+dy
			}
			w.fit()
		})
	el := html.Div(
		html.Div(
			bar,
			IconButton(icons.Close()).Label(w.closeLabel).Variant(Ghost).Size(Small).
				OnClick(func() { w.open.Set(false) }),
		).Class("sopro-window-head"),
		html.Div(w.body...).Class("sopro-window-body"),
	).Class("sopro-window").Class(w.classes...).
		Attr("role", "dialog").Attr("aria-labelledby", titleID).Attr("tabindex", "-1").
		Use(func(_ *core.Context, n dom.Node) { w.node = n }).
		On("pointerdown", func(dom.Event) { w.raise() }).
		On("focusin", func(dom.Event) { w.raise() }).
		On("keydown", func(e dom.Event) {
			if e.Key() == "Escape" {
				w.open.Set(false)
			}
		})
	if !w.fixed {
		el.Add(html.Div().Class("sopro-window-resize").Attr("aria-hidden", "true").
			On("pointerdown", drag(func(_, _, width, height, dx, dy int) {
				// Never past the edges: growing must not push the window away.
				vw, vh := dom.Root().Extent()
				w.w, w.h = width+dx, height+dy
				if vw > 0 && vh > 0 {
					w.w, w.h = min(w.w, vw-w.x), min(w.h, vh-w.y)
				}
			})))
	}

	ctx.OnMount(func() {
		before, had := dom.ActiveElement()
		if !w.placed {
			// Centered, each one a step away from the one opened before it.
			vw, vh := dom.Root().Extent()
			shift := len(windows) % 8 * 24
			w.x, w.y, w.placed = max(vw-w.w, 0)/2+shift, max(vh-w.h, 0)/2+shift, true
		}
		w.fit()
		w.raise()
		w.node.Focus()
		ctx.OnCleanup(dom.Root().OnResize(w.fit))
		ctx.OnCleanup(func() {
			if stop != nil {
				stop()
			}
			w.leave()
			// Focus that was in the window is on it still, or on the body
			// when the browser has already taken the window away.
			if now, ok := dom.ActiveElement(); had && (!ok || w.node.Contains(now) || now.Equal(dom.Body())) {
				before.Focus()
			}
		})
	})
	return el
}
