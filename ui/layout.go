package ui

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
)

// Space is a step of the spacing scale. Every step is a multiple of one
// unit, 4 pixels unless the theme says otherwise (Theme.Space), and follows
// the density of the theme: a compact theme brings everything closer.
type Space string

// The spacing scale: 4, 8, 12, 16, 24 and 32 pixels with the default unit
// and density.
const (
	SpaceNone Space = "0px"
	SpaceXS   Space = "calc(var(--sopro-space, 4px) * var(--sopro-density))"
	SpaceSM   Space = "calc(var(--sopro-space, 4px) * 2 * var(--sopro-density))"
	SpaceMD   Space = "calc(var(--sopro-space, 4px) * 3 * var(--sopro-density))"
	SpaceLG   Space = "calc(var(--sopro-space, 4px) * 4 * var(--sopro-density))"
	SpaceXL   Space = "calc(var(--sopro-space, 4px) * 6 * var(--sopro-density))"
	Space2XL  Space = "calc(var(--sopro-space, 4px) * 8 * var(--sopro-density))"
)

// GapOf is Gap with a step of the spacing scale, for use with SM, MD, LG
// and XL.
func GapOf(s Space) Prop { return Prop{"--_gap", string(s)} }

// PaddingOf is Padding with a step of the spacing scale.
func PaddingOf(s Space) Prop { return Prop{"--_pad", string(s)} }

// GapOf sets the space between children to a step of the spacing scale.
func (b *Layout) GapOf(s Space) *Layout { return b.set("", []Prop{GapOf(s)}) }

// PaddingOf sets the inner space to a step of the spacing scale.
func (b *Layout) PaddingOf(s Space) *Layout { return b.set("", []Prop{PaddingOf(s)}) }

// Space sets the unit of the spacing scale, in pixels. The default is 4.
func (t *Theme) Space(px int) *Theme { return t.Set("space", strconv.Itoa(px)+"px") }

// StackEl is the result of Stack. It has every property of a Layout; call
// the methods of the stack first, since those of Layout return a *Layout.
type StackEl struct{ *Layout }

// Stack puts its children one under the other, a step of the spacing scale
// apart (SpaceMD unless GapOf or Gap says otherwise).
func Stack(children ...Component) *StackEl { return &StackEl{newBox("sopro-stack", children)} }

// Horizontal puts the children side by side.
func (s *StackEl) Horizontal() *StackEl { s.el.Class("sopro-stack--h"); return s }

// HorizontalFrom puts the children side by side on viewports at least as
// wide as bp and one under the other on narrower ones.
func (s *StackEl) HorizontalFrom(bp Breakpoint) *StackEl {
	s.el.Class("sopro-stack--h-" + bp.name())
	return s
}

// Dividers draws a line between children.
func (s *StackEl) Dividers() *StackEl { s.el.Class("sopro-stack--divided"); return s }

// Center puts its children in the middle of the space it has, in both
// directions. Give it a height, or put it where it is stretched.
func Center(children ...Component) *Layout { return newBox("sopro-center", children) }

// AspectRatio returns a box that keeps the proportion width:height whatever
// its width, filled by child. An image or a video covers it, cropped at
// the edges rather than distorted.
func AspectRatio(width, height int, child Component) *Layout {
	return newBox("sopro-ratio", []Component{child}).
		Style("aspect-ratio", strconv.Itoa(width)+" / "+strconv.Itoa(height))
}

// ScrollEl is the result of ScrollArea. It has every property of a Layout;
// call the methods of the scroll area first.
type ScrollEl struct{ *Layout }

// ScrollArea returns a box that scrolls what does not fit in it, up and
// down unless Horizontal or Both says otherwise. Give it a height or a
// maximum height. It can receive focus, so that the keyboard can scroll it.
func ScrollArea(children ...Component) *ScrollEl {
	l := newBox("sopro-scroll", children)
	l.el.Attr("tabindex", "0")
	return &ScrollEl{l}
}

// Horizontal makes the area scroll sideways instead.
func (s *ScrollEl) Horizontal() *ScrollEl { s.el.Class("sopro-scroll--x"); return s }

// Both makes the area scroll in both directions.
func (s *ScrollEl) Both() *ScrollEl { s.el.Class("sopro-scroll--both"); return s }

// Label names the area for assistive technology and makes it a region.
func (s *ScrollEl) Label(text string) *ScrollEl {
	s.el.Attr("role", "region").Attr("aria-label", text)
	return s
}

// SplitEl is the result of SplitPane.
type SplitEl struct {
	first, second       Component
	vertical, end       bool
	initial, least, max int
	size                *reactive.Signal[int]
	label               string
	classes             []string
}

// SplitPane puts two panes side by side with a bar between them that the
// user drags to give one more room. The first pane has a size in pixels and
// the second takes the rest; until a size is given or the bar is moved,
// each has half.
//
// Keyboard: the bar takes focus; the arrows move it, Home and End take it
// to its limits. A double click puts it back where it started. On a phone
// the panes are one under the other and there is no bar.
func SplitPane(first, second Component) *SplitEl {
	return &SplitEl{first: first, second: second, least: 80}
}

// Vertical puts the panes one above the other. Give the split a height.
func (s *SplitEl) Vertical() *SplitEl { s.vertical = true; return s }

// End makes the second pane the one with a size, and the first take the
// rest: an inspector on the far side of a page.
func (s *SplitEl) End() *SplitEl { s.end = true; return s }

// Initial sets the size of the sized pane at first, in pixels.
func (s *SplitEl) Initial(px int) *SplitEl { s.initial = px; return s }

// Min sets the least size of each pane, in pixels. The default is 80.
func (s *SplitEl) Min(px int) *SplitEl { s.least = px; return s }

// Max sets the largest size of the sized pane, in pixels.
func (s *SplitEl) Max(px int) *SplitEl { s.max = px; return s }

// Bind keeps the size of the sized pane in a signal of the application,
// which can store it and bring it back. 0 is "not chosen yet".
func (s *SplitEl) Bind(size *reactive.Signal[int]) *SplitEl { s.size = size; return s }

// Label names the bar for assistive technology, for instance "Resize the
// list". Without it the bar is named by the locale.
func (s *SplitEl) Label(text string) *SplitEl { s.label = text; return s }

// Class adds CSS classes to the container.
func (s *SplitEl) Class(names ...string) *SplitEl {
	s.classes = append(s.classes, names...)
	return s
}

// barSize is the thickness of the bar in the stylesheet.
const barSize = 9

// Mount implements Component.
//
//go:noinline
func (s *SplitEl) Mount(ctx *core.Context) dom.Node {
	size := s.size
	if size == nil {
		size = reactive.NewSignal(0)
	}
	if size.Get() == 0 {
		size.Set(s.initial)
	}
	var root, bar, sized html.Ref
	along := func(width, height int) int {
		if s.vertical {
			return height
		}
		return width
	}
	// limits returns the least and the largest size the sized pane can have
	// in the room there is now.
	limits := func() (lo, hi int) {
		lo, hi = s.least, s.least
		if n, ok := root.Node(); ok {
			hi = along(n.Extent()) - barSize - s.least
		}
		if s.max > 0 && s.max < hi {
			hi = s.max
		}
		return lo, max(lo, hi)
	}
	current := func() int {
		if v := size.Get(); v > 0 {
			return v
		}
		if n, ok := sized.Node(); ok {
			return along(n.Extent())
		}
		return 0
	}
	// announce tells assistive technology where the bar is.
	announce := func() {
		n, ok := bar.Node()
		if !ok {
			return
		}
		lo, hi := limits()
		n.SetAttr("aria-valuemin", strconv.Itoa(lo))
		n.SetAttr("aria-valuemax", strconv.Itoa(hi))
		n.SetAttr("aria-valuenow", strconv.Itoa(min(max(current(), lo), hi)))
	}
	set := func(px int) {
		lo, hi := limits()
		size.Set(min(max(px, lo), hi))
		announce()
	}
	// forward is +1 when moving the bar towards the end of the axis makes
	// the sized pane larger.
	forward := func() int {
		f := 1
		if s.end {
			f = -1
		}
		if n, ok := root.Node(); ok && !s.vertical && n.RTL() {
			f = -f
		}
		return f
	}

	// While the bar is dragged the pointer is followed on the whole
	// document, so that it need not stay over the bar.
	var from, start int
	var release []func()
	stop := func() {
		for _, off := range release {
			off()
		}
		release = nil
		if n, ok := root.Node(); ok {
			n.ToggleClass("is-dragging", false)
		}
	}
	ctx.OnCleanup(stop)
	id := NewID("sopro-split")
	label := s.label
	if label == "" {
		label = locale.Resize
	}
	orientation := "vertical" // a bar between panes side by side stands up
	if s.vertical {
		orientation = "horizontal"
	}
	handle := html.Div().Class("sopro-split-bar").Ref(&bar).
		Attr("role", "separator").Attr("tabindex", "0").Attr("aria-orientation", orientation).
		Attr("aria-label", label).Attr("aria-controls", id).Attr("aria-valuenow", "0").
		On("pointerdown", func(e dom.Event) {
			stop()
			from, start = along(e.Point()), current()
			doc := dom.Root()
			release = []func(){
				doc.On("pointermove", func(e dom.Event) {
					set(start + (along(e.Point())-from)*forward())
				}),
				doc.On("pointerup", func(dom.Event) { stop() }),
				doc.On("pointercancel", func(dom.Event) { stop() }),
			}
			if r, ok := root.Node(); ok {
				r.ToggleClass("is-dragging", true)
			}
			e.PreventDefault() // no text selection while dragging
		}).
		On("dblclick", func(dom.Event) {
			size.Set(s.initial)
			announce()
		}).
		On("keydown", func(e dom.Event) {
			const step = 16
			switch e.Key() {
			case "ArrowRight", "ArrowDown":
				set(current() + step*forward())
			case "ArrowLeft", "ArrowUp":
				set(current() - step*forward())
			case "Home":
				set(0)
			case "End":
				_, hi := limits()
				set(hi)
			default:
				return
			}
			e.PreventDefault()
		})

	pane := func(c Component, isSized bool) *html.Element {
		el := html.Div(c).Class("sopro-split-pane")
		if isSized {
			el.Class("sopro-split-pane--sized").ID(id).Ref(&sized)
		}
		return el
	}
	el := html.Div(pane(s.first, !s.end), handle, pane(s.second, s.end)).
		Class("sopro-split").Class(s.classes...).Ref(&root).
		BindStyle("--split", reactive.NewComputed(ctx.Scope(), func() string {
			if v := size.Get(); v > 0 {
				return strconv.Itoa(v) + "px"
			}
			return ""
		}, size))
	if s.vertical {
		el.Class("sopro-split--v")
	}
	ctx.OnMount(func() {
		announce()
		if n, ok := root.Node(); ok {
			ctx.OnCleanup(n.OnResize(announce))
		}
	})
	return el.Mount(ctx)
}
