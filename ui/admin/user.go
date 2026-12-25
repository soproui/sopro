package admin

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

// UserMenuEl is the result of UserMenu. It has every ui.DropdownEl option
// (AlignEnd, Up, Class).
type UserMenuEl struct {
	*ui.DropdownEl
	avatar *ui.AvatarEl
}

// UserMenu returns the user's avatar and name as a button that opens a menu
// of items (usually ui.MenuItem). It is self-contained and can be placed in
// an app bar, at the top or bottom of a sidebar, in a footer or anywhere
// else.
func UserMenu(name string, items ...core.Component) *UserMenuEl {
	avatar := ui.Avatar(name).Size(ui.Small)
	trigger := ui.HBox(
		avatar,
		html.Span(html.Text(name)).Class("sopro-user-name"),
	).Gap(8).Align(ui.AlignCenter)
	return &UserMenuEl{ui.Dropdown(trigger, items...).Class("sopro-user-menu"), avatar}
}

// Image sets the user's picture. Call it before the dropdown options.
func (u *UserMenuEl) Image(src string) *UserMenuEl { u.avatar.Image(src); return u }

// BellEl is the result of NotificationBell.
type BellEl struct {
	count   reactive.Value[int]
	onClick func()
	label   func(unread int) string
}

// NotificationBell returns a bell button with a badge showing the number of
// unread notifications. The badge is hidden at zero. What the click does,
// and where the count comes from, is up to the application.
func NotificationBell(unread reactive.Value[int]) *BellEl {
	return &BellEl{count: unread, label: func(n int) string {
		if n == 0 {
			return "Notifications"
		}
		return "Notifications, " + strconv.Itoa(n) + " unread"
	}}
}

// OnClick sets the function called when the bell is activated.
func (b *BellEl) OnClick(handler func()) *BellEl { b.onClick = handler; return b }

// Label sets the function that produces the accessible name from the unread
// count, for applications in other languages.
func (b *BellEl) Label(fn func(unread int) string) *BellEl { b.label = fn; return b }

// Mount implements core.Component.
func (b *BellEl) Mount(ctx *core.Context) dom.Node {
	sc := ctx.Scope()
	label := reactive.NewComputed(sc, func() string { return b.label(b.count.Get()) }, b.count)
	any := reactive.NewComputed(sc, func() bool { return b.count.Get() > 0 }, b.count)
	badge := html.Span(html.TextFunc(b.count, func(n int) string {
		if n > 99 {
			return "99+"
		}
		return strconv.Itoa(n)
	})).Class("sopro-badge", "sopro-badge--danger", "sopro-bell-count").Attr("aria-hidden", "true")

	button := ui.IconButton(icons.Bell()).Variant(ui.Ghost).Class("sopro-bell")
	button.Element().Add(core.If(any, badge, nil)).
		BindAttr("aria-label", label).BindAttr("title", label)
	if b.onClick != nil {
		button.OnClick(b.onClick)
	}
	return button.Mount(ctx)
}
