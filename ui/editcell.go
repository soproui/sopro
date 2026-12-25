package ui

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
)

// EditCellEl is a value the user edits in place. Create one with EditCell.
type EditCellEl struct {
	value   string
	commit  func(string) string
	kind    string
	options []Option
	label   string
	end     bool
}

// EditCell returns a value that the user edits where it is shown, for a
// cell of a Table or a DataGrid. It is shown as a button with the value; a
// click, Enter, Space or F2 puts a field in its place. Enter, or leaving
// the field, calls commit with what was typed; Escape gives up.
//
// commit stores the value and returns "", or returns why the value is not
// accepted, which is shown under the field while it stays open. It is not
// called when the value did not change. Storing is the application's part:
// it usually changes the rows the grid shows, which draws the row again.
func EditCell(value string, commit func(value string) string) *EditCellEl {
	return &EditCellEl{value: value, commit: commit, kind: "text"}
}

// Type sets the type of the field, such as "number" or "date". The default
// is "text".
func (c *EditCellEl) Type(kind string) *EditCellEl { c.kind = kind; return c }

// Options makes the field a select with these options. The label of the
// option is what the cell shows.
func (c *EditCellEl) Options(options ...Option) *EditCellEl { c.options = options; return c }

// Label names the cell for assistive technology, which reads it before the
// value. Name the cell and its row, as in "Amount of entry 12": it is also
// how the focus finds the cell again after the row is drawn again.
func (c *EditCellEl) Label(text string) *EditCellEl { c.label = text; return c }

// End aligns the value and the field to the end edge, for numbers.
func (c *EditCellEl) End() *EditCellEl { c.end = true; return c }

// text is what the cell shows for a value.
func (c *EditCellEl) text(value string) string {
	for _, o := range c.options {
		if o.Value == value {
			return o.Label
		}
	}
	return value
}

// editFocus is the cell that takes the focus when it is mounted, by its
// label and its value. It is set only while a value typed with the keyboard
// is being stored, for the cell of the row that is drawn again.
var editFocus string

// Mount implements core.Component.
//
//go:noinline
func (c *EditCellEl) Mount(ctx *core.Context) dom.Node {
	shown := reactive.NewSignal(c.value)
	editing := reactive.NewSignal(false)
	fault := reactive.NewSignal("")
	refocus := editFocus != "" && editFocus == c.label+"\x00"+c.value
	if refocus {
		editFocus = ""
	}
	closing := false
	var field html.Ref
	errorID := NewID("sopro-editcell")

	finish := func(value string, byKey bool) {
		if closing {
			return
		}
		if value != shown.Get() {
			// Storing the value may draw the row again, which mounts the
			// cell that takes the place of this one before commit returns:
			// that cell takes the focus.
			closing = true
			if byKey {
				editFocus = c.label + "\x00" + value
			}
			msg := c.commit(value)
			editFocus = ""
			_, mounted := field.Node()
			if msg != "" {
				closing = false
				fault.Set(msg)
				return
			}
			shown.Set(value)
			if !mounted {
				return
			}
		}
		closing = true
		refocus = byKey
		fault.Set("")
		editing.Set(false)
		closing = false
	}

	display := core.Func(func(ctx *core.Context) core.Component {
		var button html.Ref
		b := html.Button(html.TextFunc(shown, c.text)).Class("sopro-editcell-value").Ref(&button).
			OnClick(func() { editing.Set(true) }).
			On("keydown", func(e dom.Event) {
				if e.Key() == "F2" {
					e.PreventDefault()
					editing.Set(true)
				}
			})
		if c.label != "" {
			b.BindAttr("aria-label", reactive.NewComputed(ctx.Scope(), func() string {
				return c.label + ": " + c.text(shown.Get())
			}, shown))
		}
		if refocus {
			refocus = false
			ctx.OnMount(func() {
				if n, ok := button.Node(); ok {
					n.Focus()
				}
			})
		}
		return b
	})

	editor := core.Func(func(ctx *core.Context) core.Component {
		var input *html.Element
		if len(c.options) > 0 {
			input = html.El("select")
			for _, o := range c.options {
				opt := html.El("option", html.Text(o.Label)).Attr("value", o.Value)
				if o.Value == shown.Get() {
					opt.Attr("selected", "")
				}
				input.Add(opt)
			}
		} else {
			input = html.Input(c.kind).Attr("autocomplete", "off")
		}
		input.Class("sopro-input", "sopro-editcell-input").Prop("value", shown.Get()).Ref(&field).
			Attr("aria-describedby", errorID).
			BindAttrWhen("aria-invalid", "true", reactive.NewComputed(ctx.Scope(), func() bool { return fault.Get() != "" }, fault)).
			On("keydown", func(e dom.Event) {
				switch e.Key() {
				case "Enter":
					e.PreventDefault()
					finish(e.Value(), true)
				case "Escape":
					e.PreventDefault()
					e.StopPropagation() // a dialog around the grid stays open
					finish(shown.Get(), true)
				}
			}).
			On("blur", func(e dom.Event) { finish(e.Value(), false) })
		if c.label != "" {
			input.Attr("aria-label", c.label)
		}
		ctx.OnMount(func() {
			if n, ok := field.Node(); ok {
				n.Focus()
			}
		})
		return input
	})

	wrap := html.Span(
		core.If(editing, editor, display),
		html.Span(html.TextOf(fault)).Class("sopro-editcell-error").ID(errorID).Attr("role", "alert"),
	).Class("sopro-editcell")
	if c.end {
		wrap.Class("is-end")
	}
	return wrap.Mount(ctx)
}
