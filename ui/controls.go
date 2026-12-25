package ui

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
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
type Control struct {
	kind        controlKind
	text        *Field[string]
	flag        *Field[bool]
	options     []Option
	label, help string
	typ         string
	attrs       [][2]string
	classes     []string
	required    bool
	disabled    reactive.Value[bool]
}

// Input returns a single-line text input bound to f.
func Input(f *Field[string]) *Control { return &Control{kind: kindInput, text: f, typ: "text"} }

// TextArea returns a multi-line text input bound to f.
func TextArea(f *Field[string]) *Control { return &Control{kind: kindTextArea, text: f} }

// Select returns a native drop-down list bound to f.
func Select(f *Field[string], options ...Option) *Control {
	return &Control{kind: kindSelect, text: f, options: options}
}

// RadioGroup returns a group of radio buttons bound to f.
func RadioGroup(f *Field[string], options ...Option) *Control {
	return &Control{kind: kindRadio, text: f, options: options}
}

// Checkbox returns a checkbox bound to f.
func Checkbox(f *Field[bool]) *Control { return &Control{kind: kindCheckbox, flag: f} }

// Switch returns an on/off switch bound to f. Use it for settings that
// apply immediately; use Checkbox for values sent with a form.
func Switch(f *Field[bool]) *Control { return &Control{kind: kindSwitch, flag: f} }

// Label sets the visible label. Every control needs one.
func (c *Control) Label(text string) *Control { c.label = text; return c }

// Help sets an explanatory text shown below the control.
func (c *Control) Help(text string) *Control { c.help = text; return c }

// Type sets the type of an Input: "email", "password", "search", "tel",
// "url", "number", "date"... The default is "text".
func (c *Control) Type(typ string) *Control { c.typ = typ; return c }

// Placeholder sets the hint shown while the control is empty. It does not
// replace the label.
func (c *Control) Placeholder(text string) *Control { return c.Attr("placeholder", text) }

// Rows sets the visible height of a TextArea, in lines.
func (c *Control) Rows(n int) *Control { return c.Attr("rows", strconv.Itoa(n)) }

// Required marks the control as required for assistive technology and
// shows a marker next to the label. The rule itself is the field's
// Required validator.
func (c *Control) Required() *Control { c.required = true; return c }

// Disabled disables the control while v is true.
func (c *Control) Disabled(v reactive.Value[bool]) *Control { c.disabled = v; return c }

// Attr sets an attribute on the control element itself, such as
// "autocomplete" or "maxlength".
func (c *Control) Attr(name, value string) *Control {
	c.attrs = append(c.attrs, [2]string{name, value})
	return c
}

// Class adds CSS classes to the container of the control.
func (c *Control) Class(names ...string) *Control {
	c.classes = append(c.classes, names...)
	return c
}

// Mount implements Component.
func (c *Control) Mount(ctx *core.Context) dom.Node {
	id := NewID("sopro-field")
	errID := id + "-error"
	described := errID
	var shown reactive.Value[string]
	if c.text != nil {
		shown = c.text.shown
	} else {
		shown = c.flag.shown
	}
	invalid := reactive.NewComputed(ctx.Scope(), func() string {
		if shown.Get() != "" {
			return "true"
		}
		return "false"
	}, shown)

	var help core.Component
	if c.help != "" {
		described = id + "-help " + errID
		help = html.P(html.Text(c.help)).ID(id + "-help").Class("sopro-help")
	}
	errText := html.P(html.TextOf(shown)).ID(errID).Class("sopro-field-error").Attr("aria-live", "polite")

	// decorate applies what every control element shares.
	decorate := func(el *html.Element) *html.Element {
		el.Attr("aria-describedby", described).BindAttr("aria-invalid", invalid)
		for _, a := range c.attrs {
			el.Attr(a[0], a[1])
		}
		if c.required {
			el.Attr("aria-required", "true")
		}
		if c.disabled != nil {
			el.BindBoolProp("disabled", c.disabled)
		}
		return el
	}
	labelText := func() []core.Component {
		parts := []core.Component{html.Text(c.label)}
		if c.required {
			parts = append(parts, html.Span(html.Text(" *")).Class("sopro-required").Attr("aria-hidden", "true"))
		}
		return parts
	}

	var control html.Ref
	var root *html.Element
	switch c.kind {
	case kindCheckbox, kindSwitch:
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
			html.Label(input, html.Span(labelText()...)).Class("sopro-check"),
			help, errText,
		)
		f.disabled = c.disabled
		ctx.OnMount(func() { f.node, _ = control.Node() })
		ctx.OnCleanup(func() { f.node, f.disabled = dom.Node{}, nil })

	case kindRadio:
		f := c.text
		group := html.El("fieldset", html.El("legend", labelText()...).Class("sopro-label")).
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
		f.disabled = c.disabled
		ctx.OnMount(func() { f.node, _ = control.Node() })
		ctx.OnCleanup(func() { f.node, f.disabled = dom.Node{}, nil })

	default:
		f := c.text
		f.disabled = c.disabled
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
		decorate(el).ID(id).Ref(&control).
			On(event, func(e dom.Event) { f.Set(e.Value()) }).
			On("blur", func(dom.Event) { f.Touch() })
		root = html.Div(html.Label(labelText()...).Attr("for", id).Class("sopro-label"), el, help, errText)
		// The value is applied once the element has its children, so that a
		// <select> already has the option to select. Writing an unchanged
		// value is skipped: it would move the caret while the user types.
		ctx.OnMount(func() {
			n, _ := control.Node()
			f.node = n
			reactive.NewEffect(ctx.Scope(), func() {
				if n.Prop("value") != f.Get() {
					n.SetProp("value", f.Get())
				}
			}, f)
		})
		ctx.OnCleanup(func() { f.node, f.disabled = dom.Node{}, nil })
	}
	return root.Class("sopro-field").Class(c.classes...).Mount(ctx)
}
