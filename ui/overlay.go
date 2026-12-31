package ui

import (
	"unicode/utf8"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui/icons"
)

// MenuItem returns an action for a Dropdown menu. Use OnClick to handle its
// selection; the menu closes afterwards.
func MenuItem(label string) *ButtonEl {
	// Items leave the Tab order: the menu is one stop, the arrows move inside.
	el := html.Button(html.Text(label)).Class("sopro-menu-item").Attr("role", "menuitem").Attr("tabindex", "-1")
	return &ButtonEl{el: el, base: "sopro-menu-item"}
}

// DropdownEl is the result of Dropdown.
type DropdownEl struct {
	trigger Component
	items   []Component
	classes []string
	label   string
	variant Variant
	end, up bool
	lined   bool
}

// floatMenu shows the menu in list beside anchor and keeps it there, for
// as long as ctx lives. placement and gap are those of dom.Node.AnchorTo.
func floatMenu(ctx *core.Context, list, anchor *html.Ref, placement string) {
	n, ok := list.Node()
	if a, has := anchor.Node(); ok && has {
		ctx.OnCleanup(n.AnchorTo(a, placement))
	}
}

// Dropdown returns a button that opens a menu of items below it, or above
// it when there is no room below.
//
// Keyboard: Enter or Space opens the menu and focuses the first item; the
// arrow keys, Home and End move between items and a letter goes to the next
// item starting with it; Escape closes it and returns focus to the button;
// Tab closes it and moves on. Clicking outside also closes it.
func Dropdown(trigger Component, items ...Component) *DropdownEl {
	return &DropdownEl{trigger: trigger, items: items, variant: Ghost}
}

// AlignEnd aligns the menu with the end edge of the button instead of the
// start edge. The menu still goes to the other edge when it would leave the
// window.
func (d *DropdownEl) AlignEnd() *DropdownEl { d.end = true; return d.Class("sopro-dropdown--end") }

// Up opens the menu above the button, or below it when there is no room
// above.
func (d *DropdownEl) Up() *DropdownEl { d.up = true; return d.Class("sopro-dropdown--up") }

// Variant draws the button as a Button of that variant: Primary for the main
// action of a page, when it can be done in more than one way. It is Ghost
// unless this says otherwise.
func (d *DropdownEl) Variant(v Variant) *DropdownEl { d.variant = v; return d }

// Outlined gives the button a border: the look of a plain Button, or that of
// Button.Outlined when it has a Variant.
func (d *DropdownEl) Outlined() *DropdownEl { d.lined = true; return d }

// Label sets the accessible name of the button, for triggers without text.
func (d *DropdownEl) Label(text string) *DropdownEl { d.label = text; return d }

// Class adds CSS classes to the dropdown container.
func (d *DropdownEl) Class(names ...string) *DropdownEl {
	d.classes = append(d.classes, names...)
	return d
}

// Mount implements Component. Whether the menu is open is state of the
// mounted instance.
//
//go:noinline
func (d *DropdownEl) Mount(ctx *core.Context) dom.Node {
	open := reactive.NewSignal(false)
	expanded := reactive.NewComputed(ctx.Scope(), func() string {
		if open.Get() {
			return "true"
		}
		return "false"
	}, open)
	var button, wrapper html.Ref
	triggerID := NewID("sopro-menu-button")

	trigger := html.Button(d.trigger).Class("sopro-btn", "sopro-dropdown-trigger").
		ID(triggerID).Attr("aria-haspopup", "menu").BindAttr("aria-expanded", expanded).
		OnClick(func() { open.Set(!open.Get()) }).Ref(&button)
	if !d.lined || d.variant != Ghost {
		trigger.Class("sopro-btn--" + string(d.variant))
		if d.lined {
			trigger.Class("sopro-btn--outlined")
		}
	}
	if d.label != "" {
		trigger.Attr("aria-label", d.label)
	}

	closeAndRefocus := func() {
		open.Set(false)
		if n, ok := button.Node(); ok {
			n.Focus()
		}
	}
	menu := core.If(open, core.Func(func(mctx *core.Context) core.Component {
		var list html.Ref
		items := func() []dom.Node {
			n, _ := list.Node()
			return menuItems(n) // its own: not those of a submenu that is open
		}
		focusAt := func(i int) {
			if it := items(); len(it) > 0 {
				it[(i+len(it))%len(it)].Focus()
			}
		}
		mctx.OnMount(func() {
			placement := "bottom"
			if d.up {
				placement = "top"
			}
			if d.end {
				placement += "-end"
			} else {
				placement += "-start"
			}
			floatMenu(mctx, &list, &button, placement)
			focusAt(0)
		})
		// A click anywhere outside closes the menu.
		mctx.OnCleanup(dom.Root().On("click", func(e dom.Event) {
			if n, ok := wrapper.Node(); ok && !e.TargetWithin(n) {
				open.Set(false)
			}
		}))
		el := html.Div(d.items...).Class("sopro-menu").Attr("role", "menu").
			Attr("popover", "manual").Attr("data-gap", "4").Ref(&list)
		if d.label != "" {
			el.Attr("aria-label", d.label)
		} else {
			el.Attr("aria-labelledby", triggerID)
		}
		return el.
			OnClick(closeAndRefocus). // runs after the item's own handler
			On("keydown", func(e dom.Event) {
				switch key := e.Key(); {
				case key == "ArrowDown":
					moveFocus(items(), 1)
				case key == "ArrowUp":
					moveFocus(items(), -1)
				case key == "Home":
					focusAt(0)
				case key == "End":
					focusAt(-1)
				case key == "Tab":
					// Focus leaves with the browser's default move; a menu
					// left open behind it would cover the page.
					open.Set(false)
					return
				case !e.Modified() && typeAhead(items(), key):
				default:
					return
				}
				e.PreventDefault()
			})
	}), nil)

	return html.Div(trigger, menu).Class("sopro-dropdown").Class(d.classes...).Ref(&wrapper).
		On("keydown", func(e dom.Event) {
			if e.Key() == "Escape" && open.Get() {
				e.StopPropagation() // do not also close an enclosing drawer or dialog
				closeAndRefocus()
			}
		}).Mount(ctx)
}

// typeAhead moves focus to the next item, after the focused one, whose text
// starts with the typed character. It reports whether key was a character.
func typeAhead(items []dom.Node, key string) bool {
	if utf8.RuneCountInString(key) != 1 || key == " " {
		return false
	}
	start := 0
	if active, ok := dom.ActiveElement(); ok {
		for i, n := range items {
			if n.Equal(active) {
				start = i + 1
				break
			}
		}
	}
	for i := range items {
		n := items[(start+i)%len(items)]
		if startsWithFold(n.Text(), key) {
			n.Focus()
			break
		}
	}
	return true
}

// DialogEl is the result of Dialog.
type DialogEl struct {
	open       *reactive.Signal[bool]
	title      string
	body       []Component
	header     []Component
	footer     []Component
	closeLabel string
	classes    []string  // of the <dialog>, set by Drawer and BottomSheet
	head       Component // before the content, set by BottomSheet
	width      Length
	height     Length
	sticky     Length                 // set by Drawer.Sticky
	name       reactive.Value[string] // the title, when it changes
	icon       Component
	fixed      bool                 // set by Persistent
	busy       reactive.Value[bool] // the user cannot close it while it is true
	// dock is set by Drawer.Docked: whether the panel is beside the page.
	dock   func(sc *reactive.Scope) reactive.Value[bool]
	moving bool // between beside and over the page
	// ready is called when the dialog has been shown.
	ready func()
}

// raiseToasts brings the messages of a mounted Toaster over a dialog that
// has just opened.
var raiseToasts func()

// Dialog returns a modal dialog shown while open is true. The body is
// mounted when the dialog opens and unmounted when it closes.
//
// It uses the browser's native <dialog>: focus moves into it, the rest of
// the page becomes inert, Escape closes it and focus returns to where it
// was. Clicking the backdrop or the close button also closes it. Every way
// of closing sets open to false.
func Dialog(open *reactive.Signal[bool], title string, body ...Component) *DialogEl {
	return &DialogEl{open: open, title: title, body: body, closeLabel: locale.Close}
}

// Header sets what the band at the top shows in the place of the title:
// who a record is, with a picture, a name and a status, for example. The
// title is then not drawn, and still names the dialog for assistive
// technology. The close button stays where it is.
func (d *DialogEl) Header(children ...Component) *DialogEl { d.header = children; return d }

// Footer sets the content of the footer, usually the action buttons. It is
// a band at the bottom that stays in place while the body scrolls.
func (d *DialogEl) Footer(children ...Component) *DialogEl { d.footer = children; return d }

// CloseLabel sets the accessible name of the close button (default "Close").
func (d *DialogEl) CloseLabel(text string) *DialogEl { d.closeLabel = text; return d }

// Width sets the width of the dialog (default 480px). It never exceeds the
// viewport.
func (d *DialogEl) Width(l Length) *DialogEl { d.width = l; return d }

// TitleOf makes the title follow a value, in the place of the one given at
// construction: "Edit Ana Lima", for a dialog that serves every record.
func (d *DialogEl) TitleOf(title reactive.Value[string]) *DialogEl { d.name = title; return d }

// Icon shows an icon before the title.
func (d *DialogEl) Icon(icon Component) *DialogEl { d.icon = icon; return d }

// Persistent leaves the dialog open until the application sets open to
// false: there is no close button, and neither Escape nor the backdrop
// closes it. Use it only for what the user has to wait for, such as a
// server that restarts, or cannot go on without answering.
func (d *DialogEl) Persistent() *DialogEl { d.fixed = true; return d }

// locked reports whether the user is kept from closing the dialog now.
func (d *DialogEl) locked() bool { return d.fixed || d.busy != nil && d.busy.Get() }

// Mount implements Component.
//
//go:noinline
func (d *DialogEl) Mount(ctx *core.Context) dom.Node {
	titleID := NewID("sopro-dialog-title")
	title := html.Text(d.title)
	if d.name != nil {
		title = html.TextOf(d.name)
	}
	var beside reactive.Value[bool]
	if d.dock != nil {
		beside = d.dock(ctx.Scope())
	}
	docked := func() bool { return beside != nil && beside.Get() }
	var opener dom.Node // had the focus when a docked panel opened
	leave := func() {
		if d.locked() {
			return
		}
		back := docked() && opener.Valid()
		d.open.Set(false)
		if back {
			opener.Focus() // of a modal one the browser takes care
		}
	}
	var lead Component = html.H2(title).ID(titleID).Class("sopro-dialog-title")
	if len(d.header) > 0 {
		lead = html.Div(d.header...).Class("sopro-dialog-lead")
	}
	head := html.Div().Class("sopro-dialog-head")
	if d.icon != nil {
		head.Add(html.Span(d.icon).Class("sopro-dialog-icon").Attr("aria-hidden", "true"))
	}
	head.Add(lead)
	if !d.fixed {
		x := IconButton(icons.Close()).Label(d.closeLabel).Variant(Ghost).Size(Small).OnClick(leave)
		steady(x, false)
		if d.busy != nil {
			x.Disabled(d.busy)
		}
		head.Add(x)
	}
	content := html.Div(
		head,
		html.Div(d.body...).Class("sopro-dialog-body"),
	).Class("sopro-dialog-panel")
	if len(d.footer) > 0 {
		content.Add(html.Div(d.footer...).Class("sopro-dialog-foot"))
	}

	var n dom.Node
	el := html.El("dialog", d.head, core.If(d.open, content, nil)).Class("sopro-dialog").Class(d.classes...)
	if d.width != "" {
		el.Style("--sopro-panel-width", string(d.width))
	}
	if d.height != "" {
		el.Style("--sopro-panel-height", string(d.height))
	}
	if d.sticky != "" {
		el.Class("sopro-drawer--sticky").Style("--sopro-panel-top", string(d.sticky))
	}
	if len(d.header) > 0 && d.name != nil {
		el.BindAttr("aria-label", d.name)
	} else if len(d.header) > 0 {
		el.Attr("aria-label", d.title)
	} else {
		el.BindAttrWhen("aria-labelledby", titleID, d.open) // the title exists only while open
	}
	if d.fixed || d.busy != nil {
		el.On("cancel", func(e dom.Event) { // Escape
			if d.locked() {
				e.PreventDefault()
			}
		})
	}
	if beside != nil {
		el.BindClass("sopro-drawer--docked", beside)
	}
	n = el.
		On("close", func(dom.Event) {
			// Escape, or CloseDialog below. The browser tells of a close
			// later, when the dialog may have been opened again.
			switch {
			case n.BoolProp("open") || !d.open.Get() || d.moving:
			case d.locked(): // a browser may insist after a second Escape
				n.ShowModal()
			default:
				d.open.Set(false)
			}
		}).
		On("click", func(e dom.Event) {
			if e.TargetIs(n) && !docked() { // the dialog itself has no padding: this is the backdrop
				leave()
			}
		}).Mount(ctx)

	sync := func() {
		switch {
		case !d.open.Get():
			n.CloseDialog()
		case docked():
			// Part of the page: the focus stays where it is.
			opener, _ = dom.ActiveElement()
			n.SetAttr("open", "")
			n.SetBoolProp("open", true)
		default:
			n.ShowModal()
			if d.ready != nil {
				d.ready()
			}
			if raiseToasts != nil {
				raiseToasts()
			}
		}
	}
	// showModal needs the element in the document, so the initial state is
	// applied on mount and later changes by the effect. The effect is
	// registered after the If above, so the content exists before showModal
	// looks for something to focus.
	first := true
	reactive.NewEffect(ctx.Scope(), func() {
		if first {
			first = false
			return
		}
		sync()
	}, d.open)
	ctx.OnMount(sync)
	if beside != nil {
		d.follow(ctx, n, beside, sync)
	}
	return n
}

// DrawerEl is the result of Drawer.
type DrawerEl struct {
	dialog *DialogEl
	sticky Length
	side   []string // the classes of the edge; set by the methods, so that an edge never asked for costs nothing
}

// Drawer returns a panel that slides in from an edge of the viewport and
// takes that whole edge, shown while open is true. It comes from the end
// edge unless Start, Top or Bottom says otherwise. Use it for a form or the
// details of a record that should not take the user away from the page.
//
// It behaves as Dialog does: focus moves into it, the page behind is inert,
// Escape, the backdrop or the close button closes it and focus returns to
// where it was. The body is mounted only while it is open and scrolls on
// its own; the title and the footer stay in place.
func Drawer(open *reactive.Signal[bool], title string, body ...Component) *DrawerEl {
	return &DrawerEl{dialog: Dialog(open, title, body...)}
}

// Start makes the drawer come from the start edge (the left, in
// left-to-right text) instead of the end edge.
func (d *DrawerEl) Start() *DrawerEl { d.side = []string{"sopro-drawer--start"}; return d }

// Top makes the drawer come down from the top edge, as wide as the
// viewport. Use it for filters or a search that belong to the whole page.
func (d *DrawerEl) Top() *DrawerEl {
	d.side = []string{"sopro-drawer--block", "sopro-drawer--top"}
	return d
}

// Bottom makes the drawer come up from the bottom edge, as wide as the
// viewport. BottomSheet is the narrower panel that can be dragged away.
func (d *DrawerEl) Bottom() *DrawerEl { d.side = []string{"sopro-drawer--block"}; return d }

// Width sets the width of a drawer on the start or the end edge (default
// 420px). It never exceeds the viewport.
func (d *DrawerEl) Width(l Length) *DrawerEl { d.dialog.width = l; return d }

// Height sets the height of a drawer on the top or the bottom edge (default
// 320px). It never exceeds the viewport.
func (d *DrawerEl) Height(l Length) *DrawerEl { d.dialog.height = l; return d }

// Docked puts the drawer beside the page from the breakpoint on, and leaves
// it over the page below it. There it is part of the layout: it takes its
// Width where it is mounted, as the last child of an HBox beside the grid
// whose record it shows, and the page stays in use while it is open. Escape
// closes it only when it is over the page.
//
//	ui.HBox(ui.Box(grid).Grow(1), ui.Drawer(open, "Order", details).Docked(ui.XL))
func (d *DrawerEl) Docked(from Breakpoint) *DrawerEl {
	d.dialog.dock = func(sc *reactive.Scope) reactive.Value[bool] {
		narrow := Below(sc, from)
		return reactive.NewComputed(sc, func() bool { return !narrow.Get() }, narrow)
	}
	return d
}

// Sticky keeps a Docked drawer in view while the page scrolls beside it, at
// this distance from the top: the height of what is fixed there, such as an
// AppBar, and some room. The drawer is then no taller than the window, and
// its content scrolls inside it.
//
//	ui.Drawer(open, "Order", details).Docked(ui.LG).Sticky(ui.Px(72))
func (d *DrawerEl) Sticky(top Length) *DrawerEl { d.sticky = top; return d }

// Class adds CSS classes to the drawer.
func (d *DrawerEl) Class(names ...string) *DrawerEl {
	d.dialog.classes = append(d.dialog.classes, names...)
	return d
}

// follow changes a panel that is open between beside and over the page.
func (d *DialogEl) follow(ctx *core.Context, n dom.Node, beside reactive.Value[bool], show func()) {
	was := beside.Get()
	reactive.NewEffect(ctx.Scope(), func() {
		if now := beside.Get(); now != was {
			was = now
			if d.open.Get() {
				ctx.OnMount(func() { // after what beside also changes, as the class
					d.moving = true
					n.CloseDialog()
					show()
					d.moving = false
				})
			}
		}
	}, beside)
}

// TitleOf makes the title follow a value, in the place of the one given at
// construction.
func (d *DrawerEl) TitleOf(title reactive.Value[string]) *DrawerEl { d.dialog.TitleOf(title); return d }

// Icon shows an icon before the title.
func (d *DrawerEl) Icon(icon Component) *DrawerEl { d.dialog.Icon(icon); return d }

// Header sets what the band at the top shows in the place of the title,
// which still names the drawer for assistive technology.
func (d *DrawerEl) Header(children ...Component) *DrawerEl { d.dialog.Header(children...); return d }

// Footer sets the content of the footer, usually the action buttons.
func (d *DrawerEl) Footer(children ...Component) *DrawerEl { d.dialog.Footer(children...); return d }

// CloseLabel sets the accessible name of the close button (default "Close").
func (d *DrawerEl) CloseLabel(text string) *DrawerEl { d.dialog.CloseLabel(text); return d }

// Mount implements Component.
//
//go:noinline
func (d *DrawerEl) Mount(ctx *core.Context) dom.Node {
	inner := *d.dialog
	inner.classes = append(append([]string{"sopro-drawer"}, d.side...), inner.classes...)
	inner.sticky = d.sticky
	return inner.Mount(ctx)
}
