package ui

import (
	"strings"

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
// page, and over a dialog that is open; where it is mounted does not
// matter. While a dialog is open the browser leaves everything outside it
// out of reach, so a message is then seen and not pressed.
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
	})).Class("sopro-toasts").Attr("popover", "manual").
		Use(func(ctx *core.Context, n dom.Node) {
			raise := func() {
				if len(t.items.Get()) > 0 {
					n.Raise()
				}
			}
			ctx.OnMount(func() { reactive.NewEffect(ctx.Scope(), raise, t.items) })
			raiseToasts = raise
			ctx.OnCleanup(func() { raiseToasts = nil })
		})
}

// ConfirmEl is the result of ConfirmDialog.
type ConfirmEl struct {
	open            *reactive.Signal[bool]
	title           string
	name            reactive.Value[string]
	body            []Component
	onConfirm       func()
	confirm, cancel string
	variant         Variant
	confirmOf       reactive.Value[string]
	off             reactive.Value[bool]
	icon            Component
	closeLabel      string
	loose           bool                     // set by IgnoreCase
	ask             func(name string) string // set by TypedLabel
	// Set by Wait and Typed, so that a dialog without them does not ship
	// what they do.
	wait  func(*confirming)
	typed func(*confirming)
}

// confirming is a ConfirmDialog being mounted.
type confirming struct {
	sc          *reactive.Scope
	dialog      *DialogEl
	yes, no     *ButtonEl
	act         func()
	cancelFirst bool // the focus starts on the button that gives up
}

// ConfirmDialog returns a modal dialog that asks the user to confirm an
// action. Confirming closes it and calls onConfirm; canceling, Escape and
// the backdrop only close it. Focus starts on the cancel button, so Enter
// pressed by reflex does nothing destructive.
//
// With Wait the action is sent to a server and the dialog stays until it
// answers; onConfirm is then nil.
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

// LabelsOf is Labels with a confirm button whose text changes, for a dialog
// that serves both "Turn on" and "Turn off".
func (c *ConfirmEl) LabelsOf(confirm reactive.Value[string], cancel string) *ConfirmEl {
	c.confirmOf, c.cancel = confirm, cancel
	return c
}

// Danger styles the confirm button for a destructive action.
func (c *ConfirmEl) Danger() *ConfirmEl { return c.Variant(Danger) }

// Variant styles the confirm button, Primary by default. Warning is for what
// can be undone but reaches many.
func (c *ConfirmEl) Variant(v Variant) *ConfirmEl { c.variant = v; return c }

// Disabled keeps the confirm button from being pressed while v is true.
func (c *ConfirmEl) Disabled(v reactive.Value[bool]) *ConfirmEl { c.off = v; return c }

// Icon shows an icon before the title.
func (c *ConfirmEl) Icon(icon Component) *ConfirmEl { c.icon = icon; return c }

// CloseLabel sets the accessible name of the close button (default "Close").
func (c *ConfirmEl) CloseLabel(text string) *ConfirmEl { c.closeLabel = text; return c }

// TitleOf makes the title follow a value, in the place of the one given at
// construction: "Delete Ana Lima?".
func (c *ConfirmEl) TitleOf(title reactive.Value[string]) *ConfirmEl { c.name = title; return c }

// keepOpen is an error with nothing to say.
type keepOpen struct{}

func (keepOpen) Error() string { return "" }

// ErrKeepOpen, given to the done of a ConfirmDialog with Wait, of a
// FormDialog or of a Form, says that it did not work and that the user has
// been told elsewhere: the dialog stays, free again, without a message.
var ErrKeepOpen error = keepOpen{}

// Wait runs send when the user confirms and keeps the dialog open, busy and
// refusing to close, until send calls done with the outcome. Without an
// error the dialog closes; with one it shows the message and lets the user
// try again or give up.
//
//	ui.ConfirmDialog(open, "Delete the customer?", nil).Danger().
//	    Wait(func(done func(error)) { api.Do("DELETE", path, nil, done) })
func (c *ConfirmEl) Wait(send func(done func(error))) *ConfirmEl {
	c.wait = func(m *confirming) {
		busy, failed := reactive.NewSignal(false), reactive.NewSignal("")
		m.dialog.busy = busy
		m.no.Disabled(busy)
		m.yes.Busy(busy)
		m.dialog.body = append([]Component{core.Switch(failed, func(message string) Component {
			if message == "" {
				return nil
			}
			return Alert(Danger, html.Text(message)).Class("sopro-form-error")
		})}, m.dialog.body...)
		reactive.NewEffect(m.sc, func() {
			if !c.open.Get() {
				failed.Set("")
			}
		}, c.open)
		m.act = func() {
			if busy.Get() {
				return
			}
			failed.Set("")
			busy.Set(true)
			answered := false
			send(func(err error) {
				if answered {
					return
				}
				answered = true
				busy.Set(false)
				if err != nil {
					failed.Set(err.Error())
					return
				}
				c.open.Set(false)
			})
		}
	}
	return c
}

// Typed asks the user to type name before the confirm button works, for
// what cannot be undone and is easy to mistake for another: a domain, a
// database. The server should check it too. IgnoreCase accepts it in any
// case, and TypedLabel changes what the field asks.
func (c *ConfirmEl) Typed(name string) *ConfirmEl { return c.TypedOf(reactive.NewSignal(name)) }

// IgnoreCase makes Typed take "srv01" for "SRV01", for names in which the
// case means nothing. Accents are ignored too.
func (c *ConfirmEl) IgnoreCase() *ConfirmEl { c.loose = true; return c }

// TypedLabel sets the label of the field of Typed, made from the name to
// type; the locale has one.
func (c *ConfirmEl) TypedLabel(label func(name string) string) *ConfirmEl { c.ask = label; return c }

// TypedOf is Typed with a name that changes, for a dialog that serves every
// record.
func (c *ConfirmEl) TypedOf(name reactive.Value[string]) *ConfirmEl {
	c.typed = func(m *confirming) {
		text := reactive.NewSignal("")
		differs := reactive.NewComputed(m.sc, func() bool {
			typed := strings.TrimSpace(text.Get())
			if want := name.Get(); c.loose {
				return typed == "" || Fold(typed) != Fold(want)
			} else {
				return typed == "" || typed != want
			}
		}, text, name)
		reactive.NewEffect(m.sc, func() {
			if !c.open.Get() {
				text.Set("")
			}
		}, c.open)
		m.yes.Disabled(differs)
		m.cancelFirst = false
		id := NewID("sopro-field")
		ask := c.ask
		if ask == nil {
			ask = locale.TypeToConfirm
		}
		m.dialog.body = append(m.dialog.body, html.Form(html.Div(
			html.Label(html.TextFunc(name, ask)).Attr("for", id).Class("sopro-label"),
			html.Input("text").ID(id).Class("sopro-input").Attr("autocomplete", "off").Attr("autocapitalize", "none").
				Attr("spellcheck", "false").Attr("autofocus", "autofocus").
				On("input", func(e dom.Event) { text.Set(e.Value()) }),
		).Class("sopro-field")).Class("sopro-confirm-typed").On("submit", func(e dom.Event) {
			e.PreventDefault()
			if !differs.Get() && (c.off == nil || !c.off.Get()) {
				m.act()
			}
		}))
	}
	return c
}

// Mount implements Component.
//
//go:noinline
func (c *ConfirmEl) Mount(ctx *core.Context) dom.Node {
	m := &confirming{
		sc:     ctx.Scope(),
		dialog: Dialog(c.open, c.title, c.body...),
		yes:    Button(c.confirm).Variant(c.variant),
		no:     Button(c.cancel).OnClick(func() { c.open.Set(false) }),
		act: func() {
			c.open.Set(false)
			if c.onConfirm != nil {
				c.onConfirm()
			}
		},
		cancelFirst: true,
	}
	m.dialog.name, m.dialog.icon = c.name, c.icon
	if c.closeLabel != "" {
		m.dialog.closeLabel = c.closeLabel
	}
	if c.confirmOf != nil {
		m.yes.LabelOf(c.confirmOf)
	}
	if c.off != nil {
		m.yes.Disabled(c.off)
	}
	if c.wait != nil {
		c.wait(m)
	}
	if c.typed != nil {
		c.typed(m)
	}
	if m.cancelFirst {
		m.no.Attr("autofocus", "autofocus")
	}
	return m.dialog.Footer(m.no, m.yes.OnClick(func() { m.act() })).Mount(ctx)
}
