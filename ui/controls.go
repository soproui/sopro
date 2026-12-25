package ui

import (
	"strconv"
	"unicode/utf8"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui/icons"
)

// Option is one choice of a Select or RadioGroup.
type Option struct{ Value, Label string }

type controlKind uint8

const (
	kindInput controlKind = iota
	kindTextArea
	kindSelect
	kindCheckbox
	kindSwitch
	kindRadio
)

// Control is a form control with its label, help text and error message:
// the result of Input, TextArea, Select, Checkbox, Switch and RadioGroup.
//
// The label is tied to the control, the help and error texts are announced
// with it (aria-describedby), and an invalid value is exposed as
// aria-invalid. The error text comes from the field.
//
// Prefix, Suffix, Loading, ReadOnly, Clearable and Counter apply to Input
// and TextArea; the other kinds ignore them.
type Control struct {
	fieldBase[*Control]
	adorn[*Control]
	kind       controlKind
	text       *Field[string]
	flag       *Field[bool]
	options    []Option
	typ        string
	clearable  bool
	clearLabel string
	limit      int
	mask       *maskHooks
}

// maskHooks is what a control needs from a mask. They are function values
// set by Control.Mask so that an application that never calls it does not
// ship the mask engine.
type maskHooks struct {
	bind   func(el *html.Element, control *html.Ref, f *Field[string])
	format func(raw string) string
}

func newControl(kind controlKind) *Control {
	c := &Control{kind: kind}
	c.self, c.owner = c, c
	return c
}

// Input returns a single-line text input bound to f.
func Input(f *Field[string]) *Control {
	c := newControl(kindInput)
	c.text, c.typ = f, "text"
	return c
}

// TextArea returns a multi-line text input bound to f.
func TextArea(f *Field[string]) *Control {
	c := newControl(kindTextArea)
	c.text = f
	return c
}

// Select returns a native drop-down list bound to f.
func Select(f *Field[string], options ...Option) *Control {
	c := newControl(kindSelect)
	c.text, c.options = f, options
	return c
}

// RadioGroup returns a group of radio buttons bound to f.
func RadioGroup(f *Field[string], options ...Option) *Control {
	c := newControl(kindRadio)
	c.text, c.options = f, options
	return c
}

// Checkbox returns a checkbox bound to f.
func Checkbox(f *Field[bool]) *Control {
	c := newControl(kindCheckbox)
	c.flag = f
	return c
}

// Switch returns an on/off switch bound to f. Use it for settings that
// apply immediately; use Checkbox for values sent with a form.
func Switch(f *Field[bool]) *Control {
	c := newControl(kindSwitch)
	c.flag = f
	return c
}

// Type sets the type of an Input: "email", "password", "search", "tel",
// "url", "number", "date"... The default is "text".
func (c *Control) Type(typ string) *Control { c.typ = typ; return c }

// Rows sets the visible height of a TextArea, in lines.
func (c *Control) Rows(n int) *Control { return c.Attr("rows", strconv.Itoa(n)) }

// Clearable adds a button that empties an Input or TextArea, shown while
// there is something to clear and the control can be edited.
func (c *Control) Clearable() *Control { c.clearable = true; return c }

// ClearLabel sets the accessible name of the button of Clearable (default:
// the locale's, "Clear").
func (c *Control) ClearLabel(text string) *Control { c.clearLabel = text; return c }

// Counter limits an Input or TextArea to max characters and shows how many
// were typed, as "12/200", under the control.
func (c *Control) Counter(max int) *Control { c.limit = max; return c }

// Inline lays the options of a RadioGroup in a row that wraps, instead of
// one per line.
func (c *Control) Inline() *Control { return c.Class("sopro-field--inline") }

// Mask formats the text of an Input as it is typed. The field holds the
// text without the literals of the mask; validate it with MaskComplete.
// A mask made only of digits asks a phone for the numeric keyboard.
func (c *Control) Mask(m Mask) *Control {
	c.mask = &maskHooks{format: m.Format, bind: func(el *html.Element, control *html.Ref, f *Field[string]) {
		el.On("input", func(e dom.Event) {
			n, _ := control.Node()
			text := e.Value()
			raw, shown, pos := m.edit(text, n.Caret(), f.Get(), e.InputType())
			if shown != text {
				n.SetProp("value", shown)
				n.SetCaret(pos)
			}
			f.Set(raw)
		})
	}}
	if m.numeric() && !c.hasAttr("inputmode") {
		c.Attr("inputmode", "numeric")
	}
	return c
}

// Mount implements Component.
//
//go:noinline
func (c *Control) Mount(ctx *core.Context) dom.Node {
	if c.kind == kindInput || c.kind == kindTextArea || c.kind == kindSelect {
		return c.mountText(ctx)
	}
	id := NewID("sopro-field")
	var shown reactive.Value[string]
	if c.flag != nil {
		shown = c.flag.shown
	} else {
		shown = c.text.shown
	}
	described, help, _ := c.described(id)
	decorate := c.decorator(ctx, described, shown)
	errText := html.P(html.TextOf(shown)).ID(id+"-error").Class("sopro-field-error").Attr("aria-live", "polite")

	var control html.Ref
	var root *html.Element
	if c.kind == kindRadio {
		f := c.text
		group := html.El("fieldset", html.El("legend", c.labelParts()...).Class("sopro-label")).
			Class("sopro-radio-group").Attr("role", "radiogroup").
			On("focusout", func(dom.Event) { f.Touch() })
		decorate(group)
		for i, o := range c.options {
			radio := html.Input("radio").Class("sopro-radio").Attr("name", id).Attr("value", o.Value).
				On("change", func(dom.Event) { f.Set(o.Value) }).
				Use(func(ctx *core.Context, n dom.Node) {
					reactive.NewEffect(ctx.Scope(), func() {
						if on := f.Get() == o.Value; n.BoolProp("checked") != on {
							n.SetBoolProp("checked", on)
						}
					}, f)
				})
			if c.disabled != nil {
				radio.BindBoolProp("disabled", c.disabled)
			}
			if i == 0 {
				radio.Ref(&control)
			}
			group.Add(html.Label(radio, html.Span(html.Text(o.Label))).Class("sopro-check"))
		}
		root = html.Div(group, help, errText)
		attach(ctx, f, &control, c.disabled)
	} else {
		f := c.flag
		input := decorate(html.Input("checkbox")).ID(id).Class("sopro-checkbox").Ref(&control).
			On("change", func(e dom.Event) { f.Touch(); f.Set(e.Checked()) }).
			Use(func(ctx *core.Context, n dom.Node) {
				reactive.NewEffect(ctx.Scope(), func() {
					if n.BoolProp("checked") != f.Get() {
						n.SetBoolProp("checked", f.Get())
					}
				}, f)
			})
		if c.kind == kindSwitch {
			input.Class("sopro-switch").Attr("role", "switch")
		}
		root = html.Div(
			html.Label(input, html.Span(c.labelParts()...)).Class("sopro-check"),
			help, errText,
		)
		attach(ctx, f, &control, c.disabled)
	}
	return root.Class("sopro-field").Class(c.classes...).Mount(ctx)
}

// mountText mounts Input, TextArea and Select.
func (c *Control) mountText(ctx *core.Context) dom.Node {
	f := c.text
	sc := ctx.Scope()
	typed := c.kind != kindSelect
	if typed && c.limit > 0 {
		c.Attr("maxlength", strconv.Itoa(c.limit))
		limit := "/" + strconv.Itoa(c.limit)
		c.counter = reactive.NewComputed(sc, func() string {
			return strconv.Itoa(utf8.RuneCountInString(f.Get())) + limit
		}, f)
	}
	var control html.Ref
	root := c.frame(ctx, f.shown, func(p fieldFrame) core.Component {
		var el *html.Element
		event := "input"
		switch c.kind {
		case kindTextArea:
			el = html.Textarea().Class("sopro-input", "sopro-textarea")
		case kindSelect:
			el = html.El("select").Class("sopro-input", "sopro-select")
			for _, o := range c.options {
				el.Add(html.El("option", html.Text(o.Label)).Attr("value", o.Value))
			}
			event = "change"
		default:
			el = html.Input(c.typ).Class("sopro-input")
		}
		p.decorate(el).ID(p.id).Ref(&control).On("blur", func(dom.Event) { f.Touch() })
		if m := c.mask; m != nil && c.kind == kindInput {
			m.bind(el, &control, f)
		} else {
			el.On(event, func(e dom.Event) { f.Set(e.Value()) })
		}
		if !typed {
			// The arrow is drawn by the wrapper: a <select> with its
			// native appearance ignores the radius of the theme in Safari.
			return html.Span(el).Class("sopro-select-wrap")
		}
		var clear Component
		if c.clearable {
			// Nothing to clear, or nothing that may be changed: no button.
			sources := []reactive.Source{f}
			if c.disabled != nil {
				sources = append(sources, c.disabled)
			}
			if c.readOnly != nil {
				sources = append(sources, c.readOnly)
			}
			hidden := reactive.NewComputed(sc, func() bool {
				return f.Get() == "" || (c.disabled != nil && c.disabled.Get()) || (c.readOnly != nil && c.readOnly.Get())
			}, sources...)
			label := c.clearLabel
			if label == "" {
				label = locale.Clear
			}
			clear = html.Button(icons.Close()).Attr("type", "button").Class("sopro-input-clear").
				Attr("aria-label", label).BindBoolProp("hidden", hidden).
				OnClick(func() {
					f.Set("")
					if n, ok := control.Node(); ok {
						n.Focus()
					}
				})
		}
		return c.wrap(el, clear)
	})
	f.disabled = withinFieldset(ctx, c.disabled)
	// The value is applied once the element has its children, so that a
	// <select> already has the option to select. Writing an unchanged
	// value is skipped: it would move the caret while the user types.
	ctx.OnMount(func() {
		n, _ := control.Node()
		f.node = n
		m := c.mask
		if c.kind != kindInput {
			m = nil
		}
		reactive.NewEffect(sc, func() {
			v := f.Get()
			if m != nil {
				v = m.format(v)
			}
			if n.Prop("value") != v {
				n.SetProp("value", v)
			}
		}, f)
	})
	ctx.OnCleanup(func() { f.node, f.disabled = dom.Node{}, nil })
	return root.Mount(ctx)
}
