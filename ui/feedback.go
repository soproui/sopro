package ui

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui/icons"
)

type toast struct {
	id      int
	variant Variant
	text    string
}

// Toaster shows short messages that go away on their own. Create one for
// the application, mount View once near the root and call Show from
// anywhere.
type Toaster struct {
	// Duration is how long a message stays, in milliseconds (default 5000).
	// Zero or less keeps messages until they are dismissed.
	Duration int
	// CloseLabel is the accessible name of the dismiss button.
	CloseLabel string

	items   *reactive.Signal[[]toast]
	seq     int
	cancels map[int]func()
}

// NewToaster returns a toaster with no messages.
func NewToaster() *Toaster {
	return &Toaster{
		Duration:   5000,
		CloseLabel: locale.Dismiss,
		items:      reactive.NewSignalFunc[[]toast](nil, nil),
		cancels:    map[int]func(){},
	}
}

// Show adds a message. Danger and Warning messages interrupt a screen
// reader; the others are announced when it is idle. A message stays while
// the pointer is over it or focus is inside it.
func (t *Toaster) Show(v Variant, message string) {
	t.seq++
	id := t.seq
	t.items.Set(append(append([]toast(nil), t.items.Get()...), toast{id, v, message}))
	t.arm(id)
}

// arm starts the timer that removes a message.
func (t *Toaster) arm(id int) {
	if t.Duration > 0 && t.cancels[id] == nil {
		t.cancels[id] = dom.SetTimeout(t.Duration, func() {
			delete(t.cancels, id)
			t.dismiss(id)
		})
	}
}

// hold stops the timer of a message while the user is on it.
func (t *Toaster) hold(id int) {
	if cancel, ok := t.cancels[id]; ok {
		cancel()
		delete(t.cancels, id)
	}
}

// Success shows a success message.
func (t *Toaster) Success(message string) { t.Show(Success, message) }

// Error shows an error message.
func (t *Toaster) Error(message string) { t.Show(Danger, message) }

// Info shows a neutral message.
func (t *Toaster) Info(message string) { t.Show(Info, message) }

// Clear removes every message and releases their timers.
func (t *Toaster) Clear() {
	for id, cancel := range t.cancels {
		cancel()
		delete(t.cancels, id)
	}
	t.items.Set(nil)
}

func (t *Toaster) dismiss(id int) {
	if cancel, ok := t.cancels[id]; ok {
		cancel()
		delete(t.cancels, id)
	}
	var rest []toast
	for _, it := range t.items.Get() {
		if it.id != id {
			rest = append(rest, it)
		}
	}
	t.items.Set(rest)
}

// View returns the region where the messages appear. It floats over the
// page; where it is mounted does not matter.
func (t *Toaster) View() Component {
	return html.Div(core.For(t.items, func(it toast) int { return it.id }, func(it toast) Component {
		role := "status"
		if it.variant == Danger || it.variant == Warning {
			role = "alert"
		}
		return html.Div(
			html.Span(html.Text(it.text)).Class("sopro-toast-text"),
			IconButton(icons.Close()).Label(t.CloseLabel).Variant(Ghost).Size(Small).
				OnClick(func() { t.dismiss(it.id) }),
		).Class("sopro-toast", "sopro-toast--"+string(it.variant)).Attr("role", role).
			// A message is not taken away from under the pointer or the
			// keyboard: its time starts again when the user leaves it.
			On("mouseenter", func(dom.Event) { t.hold(it.id) }).
			On("focusin", func(dom.Event) { t.hold(it.id) }).
			On("mouseleave", func(dom.Event) { t.arm(it.id) }).
			On("focusout", func(dom.Event) { t.arm(it.id) })
	})).Class("sopro-toasts")
}

// ConfirmEl is the result of ConfirmDialog.
type ConfirmEl struct {
	open            *reactive.Signal[bool]
	title           string
	body            []Component
	onConfirm       func()
	confirm, cancel string
	variant         Variant
}

// ConfirmDialog returns a modal dialog that asks the user to confirm an
// action. Confirming closes it and calls onConfirm; canceling, Escape and
// the backdrop only close it. Focus starts on the cancel button, so Enter
// pressed by reflex does nothing destructive.
func ConfirmDialog(open *reactive.Signal[bool], title string, onConfirm func(), body ...Component) *ConfirmEl {
	return &ConfirmEl{open: open, title: title, body: body, onConfirm: onConfirm,
		confirm: locale.Confirm, cancel: locale.Cancel, variant: Primary}
}

// Labels sets the texts of the confirm and cancel buttons. Name the
// action: "Delete", not "OK".
func (c *ConfirmEl) Labels(confirm, cancel string) *ConfirmEl {
	c.confirm, c.cancel = confirm, cancel
	return c
}

// Danger styles the confirm button for a destructive action.
func (c *ConfirmEl) Danger() *ConfirmEl { c.variant = Danger; return c }

// Mount implements Component.
//
//go:noinline
func (c *ConfirmEl) Mount(ctx *core.Context) dom.Node {
	return Dialog(c.open, c.title, c.body...).Footer(
		Button(c.cancel).Attr("autofocus", "").OnClick(func() { c.open.Set(false) }),
		Button(c.confirm).Variant(c.variant).OnClick(func() {
			c.open.Set(false)
			c.onConfirm()
		}),
	).Mount(ctx)
}
