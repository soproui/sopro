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
	follow     *followed                                      // the options, when they change
	empty      Component                                      // the first option of a Select
	extra      func(value string, option Component) Component // set by Extra
	typ        string
	clearable  bool
	clearLabel string
	limit      int
	mask       *maskHooks
	tool       func(control *html.Ref) Component // a button of the control, as that of PasswordInput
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

// OptionsOf makes the options of a Select or RadioGroup follow a value, in
// the place of those given at construction. The field keeps its value while
// no option has it, so the options may arrive after the record.
func (c *Control) OptionsOf(options reactive.Value[[]Option]) *Control {
	c.follow = followOptions(options)
	return c
}

// Empty adds a first option to a Select, with this label and the value "":
// "Any", "None", "Choose a city". Without it a Select whose field is ""
// shows nothing.
func (c *Control) Empty(label string) *Control {
	c.empty = html.El("option", html.Text(label)).Attr("value", "")
	return c
}

// Extra shows a component beside the option of a RadioGroup with this
// value: the time of "At a time", a badge, the price of a plan. It is
// outside the label of the option, so it may be a control.
func (c *Control) Extra(value string, beside Component) *Control {
	before := c.extra
	c.extra = func(v string, option Component) Component {
		if v == value {
			return html.Div(option, beside).Class("sopro-check-row")
		}
		if before != nil {
			return before(v, option)
		}
		return option
	}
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

// PasswordInput returns a text input for a password bound to f, with a
// button that shows what was typed and hides it again. Say what it is for,
// so that the browser offers the right one:
//
//	ui.PasswordInput(password).Label("Password").Attr("autocomplete", "current-password")
//
// Use "new-password" where one is chosen.
func PasswordInput(f *Field[string]) *Control {
	c := Input(f).Type("password")
	c.tool = func(control *html.Ref) Component {
		return core.Func(func(ctx *core.Context) core.Component {
			shown := reactive.NewSignal(false)
			pressed := reactive.NewComputed(ctx.Scope(), func() string { return strconv.FormatBool(shown.Get()) }, shown)
			return html.Button(core.If(shown, icons.EyeOff(), icons.Eye())).Class("sopro-input-clear").
				Attr("aria-label", locale.ShowPassword).Attr("title", locale.ShowPassword).BindAttr("aria-pressed", pressed).
				// The focus and the place of the caret stay in the control.
				On("mousedown", func(e dom.Event) { e.PreventDefault() }).
				OnClick(func() {
					shown.Set(!shown.Get())
					if n, ok := control.Node(); ok {
						if shown.Get() {
							n.SetAttr("type", "text")
						} else {
							n.SetAttr("type", "password")
						}
					}
				})
		})
	}
	return c.Attr("autocapitalize", "none").Attr("spellcheck", "false")
}

// Variant sets the color of a Switch that is on: Warning or Danger for
// what is better left off, Success for a service that runs.
func (c *Control) Variant(v Variant) *Control {
	return c.onControl(func(el *html.Element) { el.Class("sopro-switch--" + string(v)) })
}

// OnEnter sets a function called when Enter is pressed in an Input, with
// the field already holding what was typed. Enter then does not submit the
// form around it.
func (c *Control) OnEnter(fn func()) *Control {
	return c.onControl(func(el *html.Element) {
		el.On("keydown", func(e dom.Event) {
			if e.Key() == "Enter" && !e.Composing() {
				e.PreventDefault()
				fn()
			}
		})
	})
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

// followed is a list of options that changes. each is a function value so
// that an application whose options are fixed does not ship what follows
// them.
type followed struct {
	options reactive.Value[[]Option]
	each    func(build func(Option) Component) Component
}

func followOptions(options reactive.Value[[]Option]) *followed {
	return &followed{options, func(build func(Option) Component) Component {
		return core.For(options, func(o Option) Option { return o }, build)
	}}
}

// caption is the label of a Checkbox or Switch, beside it; nothing when
// there is none, as in a row of a table that names it by aria-label.
func (b *fieldBase[S]) caption() Component {
	if b.label == nil {
		return nil
	}
	return html.Span(b.labelParts()...).Class(b.labelClass)
}

// legend is the label of a group of options.
func (b *fieldBase[S]) legend() Component {
	return html.El("legend", b.labelParts()...).Class("sopro-label", b.labelClass)
}

// addOptions adds the options of a RadioGroup or CheckboxGroup to group:
// those of fixed or, when it is set, those of follow. control becomes what
// takes the focus of the field.
func (b *fieldBase[S]) addOptions(group *html.Element, control *html.Ref, fixed []Option, follow *followed,
	extra func(value string, option Component) Component, build func(Option) *html.Element) {
	add := func(el *html.Element, o Option) Component {
		label := html.Label(el, html.Span(html.Text(o.Label))).Class("sopro-check")
		if extra != nil {
			return extra(o.Value, label)
		}
		return label
	}
	if follow != nil {
		// The first option may change: the group itself takes the focus.
		group.Attr("tabindex", "-1").Ref(control)
		group.Add(follow.each(func(o Option) Component { return add(build(o), o) }))
		return
	}
	for i, o := range fixed {
		el := build(o)
		if i == 0 {
			el.Ref(control)
		}
		group.Add(add(el, o))
	}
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
	errText := errorLine(id+"-error", shown)

	var control html.Ref
	var root *html.Element
	if c.kind == kindRadio {
		f := c.text
		group := html.El("fieldset", c.legend()).
			Class("sopro-radio-group").Attr("role", "radiogroup").
			On("focusout", func(dom.Event) { f.Touch() })
		decorate(group)
		option := func(o Option) *html.Element {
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
			return radio
		}
		c.addOptions(group, &control, c.options, c.follow, c.extra, option)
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
			html.Label(input, c.caption()).Class("sopro-check"),
			help, errText,
		)
		attach(ctx, f, &control, c.disabled)
	}
	return sized(root.Class("sopro-field").Class(c.classes...), c.width, c.grow).Mount(ctx)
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
			if c.empty != nil {
				el.Add(c.empty)
			}
			option := func(o Option) Component {
				return html.El("option", html.Text(o.Label)).Attr("value", o.Value)
			}
			if c.follow != nil {
				el.Add(c.follow.each(option))
			} else {
				for _, o := range c.options {
					el.Add(option(o))
				}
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
		var buttons []Component
		if c.tool != nil {
			buttons = append(buttons, c.tool(&control))
		}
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
			buttons = append(buttons, html.Button(icons.Close()).Attr("type", "button").Class("sopro-input-clear").
				Attr("aria-label", label).BindBoolProp("hidden", hidden).
				OnClick(func() {
					f.Set("")
					if n, ok := control.Node(); ok {
						n.Focus()
					}
				}))
		}
		return c.wrap(el, buttons...)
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
		sources := []reactive.Source{f}
		if c.follow != nil {
			sources = append(sources, c.follow.options) // the one of the field may have arrived
		}
		reactive.NewEffect(sc, func() {
			v := f.Get()
			if m != nil {
				v = m.format(v)
			}
			if n.Prop("value") != v {
				n.SetProp("value", v)
			}
		}, sources...)
	})
	ctx.OnCleanup(func() { f.node, f.disabled = dom.Node{}, nil })
	return root.Mount(ctx)
}
