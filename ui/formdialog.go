package ui

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
)

// FormDialogEl is the result of FormDialog.
type FormDialogEl struct {
	dialog         *DialogEl
	form           *Form
	send           func(done func(error))
	fields         []Component
	submit, cancel string
	variant        Variant
	submitOf       reactive.Value[string]
	off            reactive.Value[bool]
}

// FormDialog returns a dialog with a form in it: the fields, a button that
// submits and one that gives up. The focus starts on the first field, and
// Enter in a field submits, as the button does.
//
// onSubmit is what Form.Submit takes: it runs when the form is valid and
// calls done with the outcome. Until then the button is busy and the dialog
// cannot be closed. Without an error the dialog closes; with one it stays,
// the messages of the server on their fields and the rest above them.
//
//	ui.FormDialog(open, "New customer", form, func(done func(error)) {
//	    api.Do("POST", "/customers", payload(), done)
//	}, ui.Input(name).Label("Name").Required())
//
// When it closes the form goes back to its initial values, so that it opens
// clean the next time. To edit a record, call Field.Init with what it has
// before opening.
func FormDialog(open *reactive.Signal[bool], title string, form *Form, onSubmit func(done func(error)), body ...Component) *FormDialogEl {
	return &FormDialogEl{dialog: Dialog(open, title), form: form, send: onSubmit, fields: body,
		submit: locale.SaveRow, cancel: locale.Cancel, variant: Primary}
}

// Labels sets the texts of the button that submits, "Save" by default, and
// of the one that gives up.
func (f *FormDialogEl) Labels(submit, cancel string) *FormDialogEl {
	f.submit, f.cancel = submit, cancel
	return f
}

// LabelsOf is Labels with a button that submits whose text changes: "Import
// 12 users".
func (f *FormDialogEl) LabelsOf(submit reactive.Value[string], cancel string) *FormDialogEl {
	f.submitOf, f.cancel = submit, cancel
	return f
}

// Danger styles the button that submits for a destructive action.
func (f *FormDialogEl) Danger() *FormDialogEl { return f.Variant(Danger) }

// Variant styles the button that submits, Primary by default.
func (f *FormDialogEl) Variant(v Variant) *FormDialogEl { f.variant = v; return f }

// Disabled keeps the form from being sent while v is true, for a condition
// that is of no field: a file still being read. For what a field lacks give
// it a validator, whose message says what to do.
func (f *FormDialogEl) Disabled(v reactive.Value[bool]) *FormDialogEl { f.off = v; return f }

// CloseLabel sets the accessible name of the close button (default "Close").
func (f *FormDialogEl) CloseLabel(text string) *FormDialogEl { f.dialog.CloseLabel(text); return f }

// Width sets the width of the dialog (default 480px).
func (f *FormDialogEl) Width(l Length) *FormDialogEl { f.dialog.Width(l); return f }

// TitleOf makes the title follow a value, in the place of the one given at
// construction: "Edit Ana Lima".
func (f *FormDialogEl) TitleOf(title reactive.Value[string]) *FormDialogEl {
	f.dialog.TitleOf(title)
	return f
}

// Icon shows an icon before the title.
func (f *FormDialogEl) Icon(icon Component) *FormDialogEl { f.dialog.Icon(icon); return f }

// Mount implements Component.
//
//go:noinline
func (f *FormDialogEl) Mount(ctx *core.Context) dom.Node {
	d, form := *f.dialog, f.form
	form.transient = true
	id := NewID("sopro-form")
	d.classes = []string{"sopro-dialog--form"}
	var view html.Ref
	d.body = []Component{form.View(func(done func(error)) {
		f.send(func(err error) {
			done(err)
			if err == nil {
				d.open.Set(false)
			}
		})
	}, f.fields...).ID(id).Ref(&view)}
	d.busy = form.submitting
	d.ready = func() {
		// The browser chose the first control of the dialog, which is the
		// close button, unless a field asked for the focus.
		if at, ok := dom.ActiveElement(); ok && at.Attr("autofocus") != "" {
			return
		}
		if n, ok := view.Node(); ok {
			if fields := n.Focusables(); len(fields) > 0 {
				fields[0].Focus()
			}
		}
	}
	// The buttons are outside the form, in the band that stays in view. While
	// this one is disabled, Enter in a field does not submit either.
	submit := Button(f.submit).Variant(f.variant).Attr("type", "submit").Attr("form", id).Busy(form.submitting)
	if f.submitOf != nil {
		submit.LabelOf(f.submitOf)
	}
	if f.off != nil {
		submit.Disabled(f.off)
	}
	cancel := Button(f.cancel).Disabled(form.submitting).OnClick(func() { d.open.Set(false) })
	steady(cancel, false)
	steady(submit, true)
	n := d.Footer(cancel, submit).Mount(ctx)
	// After the effect that takes the content away: the field that had the
	// focus is left then, and its message would wait for the next opening.
	reactive.NewEffect(ctx.Scope(), func() {
		if !d.open.Get() {
			form.Reset()
		}
	}, d.open)
	return n
}

// steady keeps the focus where it is while the button is pressed. A field
// that loses it shows or clears its message, which moves the button from
// under the pointer, and a press that ends elsewhere is not a click. With
// take the button has the focus once released, as it would have had, so
// that the field is left before what the button does.
func steady(b *ButtonEl, take bool) {
	el := b.Element().On("mousedown", func(e dom.Event) { e.PreventDefault() })
	if take {
		var node html.Ref
		el.Ref(&node).On("mouseup", func(dom.Event) {
			if n, ok := node.Node(); ok {
				n.Focus()
			}
		})
	}
}
