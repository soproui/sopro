package ui

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
)

// Placement is the side of its anchor a floating element prefers. The
// opposite side is used when the preferred one has no room.
type Placement string

// Placements. Start and End follow the direction of the text.
const (
	PlaceTop    Placement = "top"
	PlaceBottom Placement = "bottom"
	PlaceStart  Placement = "start"
	PlaceEnd    Placement = "end"
)

// PopoverEl is the result of Popover.
type PopoverEl struct {
	trigger   Component
	content   []Component
	label     string
	placement Placement
	open      *reactive.Signal[bool]
	classes   []string
	// focus, when set, chooses what takes focus when the panel opens.
	focus func(panel dom.Node) bool
}

// Popover returns a button that opens a floating panel next to it, for
// content richer than a menu: a filter, a short form, details.
//
// The panel floats above everything, including dialogs, and stays inside
// the viewport. Opening moves focus into it and Tab stays there; Escape, the
// button or a click outside closes it and focus returns to the button.
func Popover(trigger Component, content ...Component) *PopoverEl {
	return &PopoverEl{trigger: trigger, content: content, placement: PlaceBottom}
}

// Label sets the accessible name of the button and of the panel, for
// triggers without text.
func (p *PopoverEl) Label(text string) *PopoverEl { p.label = text; return p }

// Placement sets the preferred side (default PlaceBottom).
func (p *PopoverEl) Placement(side Placement) *PopoverEl { p.placement = side; return p }

// Open makes the application own whether the panel is open, to open or
// close it from elsewhere, for instance after a form inside it is saved.
func (p *PopoverEl) Open(open *reactive.Signal[bool]) *PopoverEl { p.open = open; return p }

// Class adds CSS classes to the panel.
func (p *PopoverEl) Class(names ...string) *PopoverEl {
	p.classes = append(p.classes, names...)
	return p
}

// Mount implements Component.
//
//go:noinline
func (p *PopoverEl) Mount(ctx *core.Context) dom.Node {
	open := p.open
	if open == nil {
		open = reactive.NewSignal(false)
	}
	expanded := reactive.NewComputed(ctx.Scope(), func() string {
		if open.Get() {
			return "true"
		}
		return "false"
	}, open)
	var button, wrapper html.Ref
	within := false // a click is on its way up from inside the wrapper
	triggerID := NewID("sopro-popover-button")

	trigger := html.Button(p.trigger).Class("sopro-btn", "sopro-btn--ghost", "sopro-popover-trigger").
		ID(triggerID).Attr("type", "button").Attr("aria-haspopup", "dialog").
		BindAttr("aria-expanded", expanded).
		OnClick(func() { open.Set(!open.Get()) }).Ref(&button)
	if p.label != "" {
		trigger.Attr("aria-label", p.label)
	}

	// Focus returns to the button only when it was inside the panel: when
	// the application closes it from elsewhere, focus stays where it is.
	closeAndRefocus := func() {
		open.Set(false)
		if n, ok := button.Node(); ok {
			n.Focus()
		}
	}
	panel := core.If(open, core.Func(func(pctx *core.Context) core.Component {
		var self html.Ref
		pctx.OnMount(func() {
			n, _ := self.Node()
			if anchor, ok := button.Node(); ok {
				pctx.OnCleanup(n.AnchorTo(anchor, string(p.placement)))
			}
			if (p.focus == nil || !p.focus(n)) && !FocusFirst(n) {
				n.Focus()
			}
		})
		pctx.OnCleanup(dom.Root().On("click", func(e dom.Event) {
			// A click inside may have removed its own target, a month of
			// a calendar for instance: the wrapper saw it pass.
			if within {
				within = false
				return
			}
			if n, ok := wrapper.Node(); ok && !e.TargetWithin(n) {
				open.Set(false)
			}
		}))
		el := html.Div(p.content...).Class("sopro-popover").Class(p.classes...).
			Attr("role", "dialog").Attr("popover", "manual").Attr("tabindex", "-1").Ref(&self).
			On("keydown", func(e dom.Event) {
				if e.Key() == "Tab" {
					if n, ok := self.Node(); ok {
						TrapTab(e, n)
					}
				}
			})
		if p.label != "" {
			el.Attr("aria-label", p.label)
		} else {
			el.Attr("aria-labelledby", triggerID)
		}
		return el
	}), nil)

	return html.Span(trigger, panel).Class("sopro-popover-host").Ref(&wrapper).
		OnClick(func() { within = open.Get() }).
		On("keydown", func(e dom.Event) {
			if e.Key() == "Escape" && open.Get() {
				e.StopPropagation() // do not also close an enclosing dialog
				closeAndRefocus()
			}
		}).Mount(ctx)
}

// TooltipEl is the result of Tooltip.
type TooltipEl struct {
	text      string
	child     Component
	placement Placement
}

// Tooltip shows text next to child while the pointer is over it or it has
// keyboard focus; Escape hides it. The text becomes the description of the
// first focusable element of child, so screen readers announce it.
//
// A tooltip only helps: touch users never see it, so it must not hold
// anything needed to use the page. An icon button still needs its Label.
func Tooltip(text string, child Component) *TooltipEl {
	return &TooltipEl{text: text, child: child, placement: PlaceTop}
}

// Placement sets the preferred side (default PlaceTop).
func (t *TooltipEl) Placement(side Placement) *TooltipEl { t.placement = side; return t }

// Mount implements Component.
//
//go:noinline
func (t *TooltipEl) Mount(ctx *core.Context) dom.Node {
	id := NewID("sopro-tooltip")
	var host, tip html.Ref
	var release func()
	hide := func() {
		if release != nil {
			release()
			release = nil
			if n, ok := tip.Node(); ok {
				n.ToggleClass("is-open", false)
			}
		}
	}
	show := func(dom.Event) {
		n, ok := tip.Node()
		anchor, ok2 := host.Node()
		if release != nil || !ok || !ok2 {
			return
		}
		n.ToggleClass("is-open", true)
		release = n.AnchorTo(anchor, string(t.placement))
	}
	ctx.OnMount(func() {
		if n, ok := host.Node(); ok {
			if f := n.Focusables(); len(f) > 0 {
				f[0].SetAttr("aria-describedby", id)
			}
		}
	})
	ctx.OnCleanup(hide)
	return html.Span(
		t.child,
		html.Span(html.Text(t.text)).Class("sopro-tooltip").ID(id).
			Attr("role", "tooltip").Attr("popover", "manual").Ref(&tip),
	).Class("sopro-tooltip-host").Ref(&host).
		On("mouseenter", show).On("focusin", show).
		On("mouseleave", func(dom.Event) { hide() }).
		On("focusout", func(dom.Event) { hide() }).
		On("keydown", func(e dom.Event) {
			if e.Key() == "Escape" {
				hide()
			}
		}).Mount(ctx)
}
