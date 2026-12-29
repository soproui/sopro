package ui

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui/icons"
)

// MenuSeparator returns a line between two groups of items of a menu.
func MenuSeparator() Component {
	return html.Div().Class("sopro-menu-separator").Attr("role", "separator")
}

// MenuLabel returns a line of text in a menu that is not an item, such as the
// name of a group or of who is signed in. The arrows pass over it.
func MenuLabel(text string) Component {
	return html.Div(html.Text(text)).Class("sopro-menu-title").Attr("role", "presentation")
}

// MenuItemKeys is MenuItem with the keys of its shortcut shown at the end,
// such as "Ctrl+S". It only shows and announces them: the shortcut itself
// is handled by the application.
func MenuItemKeys(label, keys string) *ButtonEl {
	item := MenuItem(label)
	item.el.Add(html.Span(html.Text(keys)).Class("sopro-menu-keys").Attr("aria-hidden", "true"))
	return item.Attr("aria-keyshortcuts", keys)
}

// menuItems returns the items of a menu the user can reach, without those
// of the menus inside it.
func menuItems(list dom.Node) []dom.Node {
	var own []dom.Node
	for _, n := range list.ByRole("menuitem") {
		for p, ok := n.Parent(); ok; p, ok = p.Parent() {
			if role := p.Attr("role"); role == "menu" || role == "menubar" {
				if p.Equal(list) {
					own = append(own, n)
				}
				break
			}
		}
	}
	return own
}

// focusItem moves the focus to the first item of a menu, or to the last.
func focusItem(list dom.Node, last bool) {
	if items := menuItems(list); len(items) > 0 {
		if last {
			items[len(items)-1].Focus()
		} else {
			items[0].Focus()
		}
	}
}

// menuKeys handles the keys that move the focus inside a menu: the up and
// down arrows, Home, End and a letter, which goes to the next item that
// starts with it. It reports whether the key was one of them.
func menuKeys(e dom.Event, list dom.Node) bool {
	items := menuItems(list)
	switch key := e.Key(); {
	case key == "ArrowDown":
		moveFocus(items, 1)
	case key == "ArrowUp":
		moveFocus(items, -1)
	case key == "Home":
		focusItem(list, false)
	case key == "End":
		focusItem(list, true)
	case !e.Modified() && typeAhead(items, key):
	default:
		return false
	}
	e.PreventDefault()
	return true
}

// sideKeys returns the arrow keys that go forward and back in the
// direction of the text around n.
func sideKeys(n dom.Node) (forward, back string) {
	if n.RTL() {
		return "ArrowLeft", "ArrowRight"
	}
	return "ArrowRight", "ArrowLeft"
}

func boolText(on bool) string {
	if on {
		return "true"
	}
	return "false"
}

// SubMenuEl is the result of SubMenu.
type SubMenuEl struct {
	label string
	icon  Component
	items []Component
}

// SubMenu returns an item that opens another menu beside it, for a
// Dropdown, a ContextMenu, a menu of a MenuBar or another SubMenu.
//
// It opens with a click, Enter, Space, the arrow that points to it or the
// pointer over it, and closes with Escape or the opposite arrow, which give
// the focus back to the item.
func SubMenu(label string, items ...Component) *SubMenuEl {
	return &SubMenuEl{label: label, items: items}
}

// Icon puts an icon before the label.
func (s *SubMenuEl) Icon(icon Component) *SubMenuEl { s.icon = icon; return s }

// Mount implements Component.
//
//go:noinline
func (s *SubMenuEl) Mount(ctx *core.Context) dom.Node {
	open := reactive.NewSignal(false)
	var wrap, trigger, list html.Ref
	enter := false // whether the menu takes the focus when it is mounted
	show := func() {
		if n, ok := list.Node(); ok {
			focusItem(n, false)
			return
		}
		enter = true
		open.Set(true)
	}
	hide := func() {
		open.Set(false)
		if n, ok := trigger.Node(); ok {
			n.Focus()
		}
	}

	button := html.Button().Class("sopro-menu-item", "sopro-submenu-trigger").
		Attr("role", "menuitem").Attr("tabindex", "-1").Attr("aria-haspopup", "menu").
		BindAttr("aria-expanded", reactive.NewComputed(ctx.Scope(), func() string { return boolText(open.Get()) }, open)).
		Ref(&trigger).
		On("click", func(e dom.Event) {
			e.StopPropagation() // the menu around this one stays open
			show()
		}).
		On("keydown", func(e dom.Event) {
			n, _ := trigger.Node()
			if forward, _ := sideKeys(n); e.Key() == forward {
				e.PreventDefault()
				e.StopPropagation()
				show()
			}
		})
	if s.icon != nil {
		button.Add(s.icon)
	}
	button.Add(html.Span(html.Text(s.label)).Class("sopro-menu-label"), icons.ChevronRight())

	menu := core.If(open, core.Func(func(mctx *core.Context) core.Component {
		mctx.OnMount(func() {
			// Beside the item, on the other side when there is no room.
			floatMenu(mctx, &list, &trigger, "end-start")
			if n, ok := list.Node(); ok && enter {
				focusItem(n, false)
			}
			enter = false
		})
		return html.Div(s.items...).Class("sopro-menu", "sopro-menu--sub").
			Attr("role", "menu").Attr("aria-label", s.label).
			// The first item in line with the item that opens the menu.
			Attr("popover", "manual").Attr("data-gap", "0").Attr("data-shift", "-5").Ref(&list).
			On("keydown", func(e dom.Event) {
				n, _ := list.Node()
				_, back := sideKeys(n)
				switch {
				case e.Key() == "Escape" || e.Key() == back:
					e.PreventDefault()
					e.StopPropagation()
					hide()
				case menuKeys(e, n):
					e.StopPropagation()
				}
			})
	}), nil)

	return html.Div(button, menu).Class("sopro-submenu").Attr("role", "none").Ref(&wrap).
		On("mouseenter", func(dom.Event) { open.Set(true) }).
		On("mouseleave", func(dom.Event) {
			// A menu the keyboard is in stays open.
			if n, ok := list.Node(); ok {
				if active, has := dom.ActiveElement(); has && n.Contains(active) {
					return
				}
			}
			open.Set(false)
		}).Mount(ctx)
}

// ContextMenuEl is the result of ContextMenu.
type ContextMenuEl struct {
	label   string
	target  Component
	items   []Component
	classes []string
	onOpen  func(e dom.Event) bool
	itemsAt func(e dom.Event) []Component
}

// ContextMenu returns target with a menu of its own in the place of the
// browser's: it opens where the user clicks with the secondary button, or
// presses for a while on a touch screen, and under the element that has the
// focus with Shift+F10 or the menu key. label names the menu for assistive
// technology.
//
// Inside the menu the keys are those of a Dropdown. Escape closes it and
// gives the focus back to where it was; a click outside closes it too.
func ContextMenu(label string, target Component, items ...Component) *ContextMenuEl {
	return &ContextMenuEl{label: label, target: target, items: items}
}

// Class adds CSS classes to the box around the target.
func (c *ContextMenuEl) Class(names ...string) *ContextMenuEl {
	c.classes = append(c.classes, names...)
	return c
}

// OnOpen sets a function called before the menu opens, with the click or
// the key that asks for it. It says whether the menu opens: when it returns
// false the browser's own menu is left alone. Use it to open the menu only
// over part of the target, and to keep what was clicked for the items to
// act on, such as the row of a grid.
func (c *ContextMenuEl) OnOpen(fn func(e dom.Event) bool) *ContextMenuEl { c.onOpen = fn; return c }

// Items makes the items of the menu depend on where it is opened: fn is
// called at each opening, with the click, the touch or the key that asks for
// the menu, and what it returns takes the place of the items given to
// ContextMenu. When it returns none, the browser's own menu is left alone.
//
//	ui.ContextMenu("Actions", files).Items(func(e dom.Event) []ui.Component {
//		if !e.TargetWithin(trash) {
//			return nil
//		}
//		return []ui.Component{ui.MenuItem("Empty")}
//	})
func (c *ContextMenuEl) Items(fn func(e dom.Event) []Component) *ContextMenuEl {
	c.itemsAt = fn
	return c
}

// longPress is how long a finger stays down to open a ContextMenu, in
// milliseconds, and how far it may move meanwhile, in pixels.
const (
	longPress     = 550
	longPressSlop = 10
)

// Mount implements Component.
//
//go:noinline
func (c *ContextMenuEl) Mount(ctx *core.Context) dom.Node {
	open := reactive.NewSignal(false)
	var x, y int
	var back dom.Node
	var hasBack bool
	show := func(px, py int) {
		if open.Get() {
			open.Set(false)
		} else {
			back, hasBack = dom.ActiveElement()
		}
		x, y = px, py
		open.Set(true)
	}
	hide := func(refocus bool) {
		if !open.Get() {
			return
		}
		open.Set(false)
		if refocus && hasBack {
			back.Focus()
		}
	}
	items := c.items
	wanted := func(e dom.Event) bool {
		if c.onOpen != nil && !c.onOpen(e) {
			return false
		}
		if c.itemsAt == nil {
			return true
		}
		found := c.itemsAt(e)
		if len(found) == 0 {
			return false
		}
		items = found
		return true
	}

	menu := core.If(open, core.Func(func(mctx *core.Context) core.Component {
		var list html.Ref
		mctx.OnMount(func() {
			n, ok := list.Node()
			if !ok {
				return
			}
			// The menu opens at the point, and on the other side of it
			// when it would leave the window.
			mctx.OnCleanup(n.AnchorAt(x, y, "bottom-start"))
			focusItem(n, false)
		})
		mctx.OnCleanup(dom.Root().On("pointerdown", func(e dom.Event) {
			if n, ok := list.Node(); ok && !e.TargetWithin(n) {
				hide(false)
			}
		}))
		return html.Div(items...).Class("sopro-menu", "sopro-context-menu").
			Attr("role", "menu").Attr("aria-label", c.label).
			Attr("popover", "manual").Attr("data-gap", "0").Ref(&list).
			OnClick(func() { hide(true) }). // runs after the item's own handler
			On("contextmenu", func(e dom.Event) {
				// Neither the browser's menu nor this one again.
				e.PreventDefault()
				e.StopPropagation()
			}).
			On("keydown", func(e dom.Event) {
				n, _ := list.Node()
				switch {
				case e.Key() == "Escape":
					e.PreventDefault()
					hide(true)
				case e.Key() == "Tab":
					hide(false)
					return
				case !menuKeys(e, n):
					return
				}
				e.StopPropagation()
			})
	}), nil)

	// A long press on a touch screen.
	var cancelPress func()
	var pressX, pressY int
	stopPress := func() {
		if cancelPress != nil {
			cancelPress()
			cancelPress = nil
		}
	}
	ctx.OnCleanup(stopPress)

	return html.Div(c.target, menu).Class("sopro-context").Class(c.classes...).
		On("contextmenu", func(e dom.Event) {
			stopPress()
			if !wanted(e) {
				return
			}
			e.PreventDefault()
			px, py := e.Point()
			show(px, py)
		}).
		On("keydown", func(e dom.Event) {
			if e.Key() != "ContextMenu" && !(e.Key() == "F10" && e.ShiftKey()) || !wanted(e) {
				return
			}
			e.PreventDefault()
			if active, ok := dom.ActiveElement(); ok {
				left, top, _, height := active.Box()
				show(left, top+height)
			}
		}).
		On("pointerdown", func(e dom.Event) {
			stopPress()
			if !e.Touch() || !wanted(e) {
				return
			}
			pressX, pressY = e.Point()
			cancelPress = dom.SetTimeout(longPress, func() {
				cancelPress = nil
				show(pressX, pressY)
			})
		}).
		On("pointermove", func(e dom.Event) {
			if cancelPress == nil {
				return
			}
			if px, py := e.Point(); px-pressX > longPressSlop || pressX-px > longPressSlop || py-pressY > longPressSlop || pressY-py > longPressSlop {
				stopPress()
			}
		}).
		On("pointerup", func(dom.Event) { stopPress() }).
		On("pointercancel", func(dom.Event) { stopPress() }).
		Mount(ctx)
}

// MenuEl is one menu of a MenuBar. Create one with Menu.
type MenuEl struct {
	label string
	items []Component
}

// Menu returns a menu for a MenuBar: the title shown in the bar and the
// items it opens.
func Menu(label string, items ...Component) *MenuEl { return &MenuEl{label, items} }

// MenuBarEl is the result of MenuBar.
type MenuBarEl struct {
	menus   []*MenuEl
	label   string
	classes []string
}

// MenuBar returns a bar of menus, as at the top of a desktop application.
//
// The bar is one stop of Tab. The left and right arrows go from a menu to
// the next, and keep it open when one is; the down arrow, Enter or Space
// open a menu at its first item and the up arrow at its last; Home and End
// go to the first and the last title. Inside a menu the keys are those of a
// Dropdown. Escape closes the menu and gives the focus back to its title.
func MenuBar(menus ...*MenuEl) *MenuBarEl { return &MenuBarEl{menus: menus} }

// Label names the bar for assistive technology.
func (b *MenuBarEl) Label(text string) *MenuBarEl { b.label = text; return b }

// Class adds CSS classes to the bar.
func (b *MenuBarEl) Class(names ...string) *MenuBarEl {
	b.classes = append(b.classes, names...)
	return b
}

// Mount implements Component.
//
//go:noinline
func (b *MenuBarEl) Mount(ctx *core.Context) dom.Node {
	sc := ctx.Scope()
	open := reactive.NewSignal(-1)   // the menu that is open
	current := reactive.NewSignal(0) // the title Tab stops at
	titles := make([]html.Ref, len(b.menus))
	var bar html.Ref
	atLast := false // whether the menu being opened takes the focus at its last item

	focusTitle := func(i int) {
		current.Set(i)
		if n, ok := titles[i].Node(); ok {
			n.Focus()
		}
	}
	show := func(i int, last bool) {
		atLast = last
		current.Set(i)
		open.Set(i)
	}
	hide := func(refocus bool) {
		i := open.Get()
		if i < 0 {
			return
		}
		open.Set(-1)
		if refocus {
			focusTitle(i)
		}
	}

	root := html.Div().Class("sopro-menubar").Class(b.classes...).Attr("role", "menubar").Ref(&bar)
	if b.label != "" {
		root.Attr("aria-label", b.label)
	}
	for i, m := range b.menus {
		isOpen := reactive.NewComputed(sc, func() bool { return open.Get() == i }, open)
		title := html.Button(html.Text(m.label)).Class("sopro-menubar-item").
			Attr("role", "menuitem").Attr("aria-haspopup", "menu").
			BindAttr("aria-expanded", reactive.NewComputed(sc, func() string { return boolText(isOpen.Get()) }, isOpen)).
			BindAttr("tabindex", reactive.NewComputed(sc, func() string {
				if current.Get() == i {
					return "0"
				}
				return "-1"
			}, current)).
			Ref(&titles[i]).
			OnClick(func() {
				if open.Get() == i {
					hide(true)
				} else {
					show(i, false)
				}
			}).
			On("mouseenter", func(dom.Event) {
				// With a menu open, the pointer over another title opens it.
				if at := open.Get(); at >= 0 && at != i {
					show(i, false)
				}
			})
		popup := core.If(isOpen, core.Func(func(mctx *core.Context) core.Component {
			var list html.Ref
			mctx.OnMount(func() {
				floatMenu(mctx, &list, &titles[i], "bottom-start")
				if n, ok := list.Node(); ok {
					focusItem(n, atLast)
				}
			})
			return html.Div(m.items...).Class("sopro-menu").
				Attr("role", "menu").Attr("aria-label", m.label).
				Attr("popover", "manual").Attr("data-gap", "4").Ref(&list).
				OnClick(func() { hide(true) }). // runs after the item's own handler
				On("keydown", func(e dom.Event) {
					if n, ok := list.Node(); ok && menuKeys(e, n) {
						e.StopPropagation()
					}
				})
		}), nil)
		root.Add(html.Div(title, popup).Class("sopro-menubar-menu").Attr("role", "none"))
	}

	ctx.OnCleanup(dom.Root().On("pointerdown", func(e dom.Event) {
		if n, ok := bar.Node(); ok && !e.TargetWithin(n) {
			hide(false)
		}
	}))

	return root.On("keydown", func(e dom.Event) {
		n, ok := bar.Node()
		if !ok || len(b.menus) == 0 {
			return
		}
		at := open.Get()
		i := at
		if i < 0 {
			i = current.Get()
		}
		move := func(to int) {
			to = (to + len(b.menus)) % len(b.menus)
			if at >= 0 {
				show(to, false)
			} else {
				focusTitle(to)
			}
		}
		forward, back := sideKeys(n)
		switch key := e.Key(); {
		case key == forward:
			move(i + 1)
		case key == back:
			move(i - 1)
		case key == "ArrowDown" && at < 0:
			show(i, false)
		case key == "ArrowUp" && at < 0:
			show(i, true)
		case key == "Home" && at < 0:
			focusTitle(0)
		case key == "End" && at < 0:
			focusTitle(len(b.menus) - 1)
		case key == "Escape" && at >= 0:
			e.StopPropagation() // a dialog around the bar stays open
			hide(true)
		case key == "Tab":
			hide(false)
			return
		default:
			return
		}
		e.PreventDefault()
	}).Mount(ctx)
}
