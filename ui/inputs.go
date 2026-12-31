package ui

import (
	"strconv"
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/internal/num"
	"github.com/soproui/sopro/reactive"
)

// LabelPosition is where a control shows its label.
type LabelPosition uint8

const (
	// LabelDefault follows FieldDefaults, and is LabelAbove without them.
	LabelDefault LabelPosition = iota
	// LabelAbove puts the label on its own line, above the control.
	LabelAbove
	// LabelBeside puts the label before the control, on the same line.
	LabelBeside
	// LabelFloating shows the label inside an empty control and moves it
	// to the top edge when the control has focus or a value.
	LabelFloating
	// LabelInset keeps the label on the top edge of the control.
	LabelInset
)

// FieldDefaults is what the controls inside WithFields share.
type FieldDefaults struct {
	// Label is the position of the labels.
	Label LabelPosition
}

var fieldDefaultsKey = core.NewKey[FieldDefaults]("ui.FieldDefaults")

// WithFields returns child with d as the defaults of the controls inside
// it, so that a form states once where its labels go:
//
//	ui.WithFields(ui.FieldDefaults{Label: ui.LabelBeside}, form.View(...))
//
// A control that sets its own LabelPosition keeps it.
func WithFields(d FieldDefaults, child Component) Component {
	return core.Provide(fieldDefaultsKey, d, child)
}

// fieldBase holds what the controls with a label share: label, help, the
// required mark and the disabled state. S is the control's own type, so the
// methods chain without losing it.
type fieldBase[S any] struct {
	self     S
	label    Component
	help     string
	required bool
	disabled reactive.Value[bool]
	classes  []string
	attrs    [][2]string
	labelPos LabelPosition
	// labelClass hides the label from view, when HideLabel was called.
	labelClass string
	// extra is what the methods an application may never call do to the
	// control element, so that it does not ship them.
	extra []func(el *html.Element)
	// width and grow are the place of the field in an HBox.
	width Length
	grow  int
	// counter, when set, is shown under the control and announced with it.
	counter reactive.Value[string]
}

// Label sets the visible label. Every control needs one.
func (b *fieldBase[S]) Label(text string) S {
	b.label = nil
	if text != "" {
		b.label = html.Text(text)
	}
	return b.self
}

// LabelOf is Label with a text that changes.
func (b *fieldBase[S]) LabelOf(text reactive.Value[string]) S {
	b.label = html.TextOf(text)
	return b.self
}

// HideLabel keeps the label for assistive technology and does not show it,
// for a control whose place already says what it is: a search in a toolbar,
// the only field under a title.
func (b *fieldBase[S]) HideLabel() S { b.labelClass = "sopro-sr-only"; return b.self }

// LabelPosition sets where the label goes (default: above, or what
// WithFields says). Checkbox, Switch and RadioGroup keep their own layout.
func (b *fieldBase[S]) LabelPosition(p LabelPosition) S { b.labelPos = p; return b.self }

// Help sets a hint shown under the control.
func (b *fieldBase[S]) Help(text string) S { b.help = text; return b.self }

// Required marks the control as required, visually and for assistive
// technology. The rule itself is a validator of the field.
func (b *fieldBase[S]) Required() S { b.required = true; return b.self }

// Disabled disables the control while v is true.
func (b *fieldBase[S]) Disabled(v reactive.Value[bool]) S { b.disabled = v; return b.self }

// Placeholder sets the placeholder. It does not replace the label.
func (b *fieldBase[S]) Placeholder(text string) S { return b.Attr("placeholder", text) }

// PlaceholderOf is Placeholder with a text that changes.
func (b *fieldBase[S]) PlaceholderOf(text reactive.Value[string]) S {
	return b.onControl(func(el *html.Element) { el.BindAttr("placeholder", text) })
}

// Autofocus gives the control the focus when it appears, in the page or in
// a dialog that opens. Use it on one control at most, where typing is what
// the user came for: a sign-in, a search.
func (b *fieldBase[S]) Autofocus() S {
	return b.onControl(func(el *html.Element) {
		el.Use(func(ctx *core.Context, n dom.Node) {
			ctx.OnMount(func() {
				if inside := n.Focusables(); len(inside) > 0 { // a group of options
					n = inside[0]
				}
				n.SetAttr("autofocus", "autofocus") // what a dialog looks for when it opens
				n.Focus()
			})
		})
	})
}

// onControl keeps something to do to the control element when it is built.
func (b *fieldBase[S]) onControl(fn func(el *html.Element)) S {
	b.extra = append(b.extra, fn)
	return b.self
}

// dress applies to a control element the attributes and the behavior asked
// for by the application.
func (b *fieldBase[S]) dress(el *html.Element) {
	for _, a := range b.attrs {
		el.Attr(a[0], a[1])
	}
	for _, fn := range b.extra {
		fn(el)
	}
}

// Attr sets an attribute of the control element, such as "autocomplete".
func (b *fieldBase[S]) Attr(name, value string) S {
	b.attrs = append(b.attrs, [2]string{name, value})
	return b.self
}

// Class adds CSS classes to the field container.
func (b *fieldBase[S]) Class(names ...string) S {
	b.classes = append(b.classes, names...)
	return b.self
}

// Width sets the width of the whole field: a short code beside a name.
func (b *fieldBase[S]) Width(l Length) S { b.width = l; return b.self }

// Grow sets how much of the free space the field takes inside an HBox.
//
//	ui.HBox(ui.Select(drive).Label("Drive").Width(ui.Px(96)), ui.Input(share).Label("Share").Grow(1))
func (b *fieldBase[S]) Grow(factor int) S { b.grow = factor; return b.self }

// sized applies Width and Grow to the element of the field.
func sized(root *html.Element, width Length, grow int) *html.Element {
	if width != "" {
		root.Style("width", string(width))
	}
	if grow > 0 {
		root.Style("flex", strconv.Itoa(grow)+" 1 0")
	}
	return root
}

// errorLine is the message under a control. Once it has been shown the
// stylesheet can keep its room, so that what is below does not move while
// the user corrects it.
func errorLine(id string, shown reactive.Value[string]) *html.Element {
	return html.P(html.TextOf(shown)).ID(id).Class("sopro-field-error").Attr("aria-live", "polite").
		Use(func(ctx *core.Context, n dom.Node) {
			reactive.NewEffect(ctx.Scope(), func() {
				if shown.Get() != "" {
					n.ToggleClass("was-shown", true)
				}
			}, shown)
		})
}

func (b *fieldBase[S]) hasAttr(name string) bool {
	for _, a := range b.attrs {
		if a[0] == name {
			return true
		}
	}
	return false
}

// labelParts is the content of the label: the text and the required mark.
func (b *fieldBase[S]) labelParts() []core.Component {
	if b.label == nil {
		return nil
	}
	parts := []core.Component{b.label}
	if b.required {
		parts = append(parts, html.Span(html.Text(" *")).Class("sopro-required").Attr("aria-hidden", "true"))
	}
	return parts
}

// fieldFrame is what frame gives to the function that builds the control.
type fieldFrame struct {
	id      string // for the control, which the label points to
	labelID string
	// decorate applies the attributes every control element needs.
	decorate func(el *html.Element) *html.Element
}

// described returns the ids of the texts announced with the control, and
// the elements of the help and of the counter.
func (b *fieldBase[S]) described(id string) (ids string, help, counter core.Component) {
	ids = id + "-error"
	if b.counter != nil {
		ids = id + "-count " + ids
		counter = html.P(html.TextOf(b.counter)).ID(id + "-count").Class("sopro-counter")
	}
	if b.help != "" {
		ids = id + "-help " + ids
		help = html.P(html.Text(b.help)).ID(id + "-help").Class("sopro-help")
	}
	return ids, help, counter
}

// decorator returns the function that applies to a control element what
// every control shares.
func (b *fieldBase[S]) decorator(ctx *core.Context, described string, shown reactive.Value[string]) func(*html.Element) *html.Element {
	invalid := reactive.NewComputed(ctx.Scope(), func() string {
		if shown.Get() != "" {
			return "true"
		}
		return "false"
	}, shown)
	return func(el *html.Element) *html.Element {
		el.Attr("aria-describedby", described).BindAttr("aria-invalid", invalid)
		b.dress(el)
		if b.required {
			el.Attr("aria-required", "true")
		}
		if b.disabled != nil {
			el.BindBoolProp("disabled", b.disabled)
		}
		return el
	}
}

// frame returns the field container: label, the control built by build,
// help, counter and the validation message shown.
func (b *fieldBase[S]) frame(ctx *core.Context, shown reactive.Value[string], build func(fieldFrame) core.Component) *html.Element {
	id := NewID("sopro-field")
	described, help, counter := b.described(id)
	pos := b.labelPos
	if pos == LabelDefault {
		if d, ok := core.Use(ctx, fieldDefaultsKey); ok {
			pos = d.Label
		}
	}
	decorate := b.decorator(ctx, described, shown)
	if pos == LabelFloating && !b.hasAttr("placeholder") {
		// The stylesheet tells an empty control by its placeholder.
		plain := decorate
		decorate = func(el *html.Element) *html.Element { return plain(el.Attr("placeholder", " ")) }
	}
	// A control without a label is named by its aria-label, as inside an
	// InputGroup: no empty <label> is left behind.
	var label core.Component
	labelID := ""
	if b.label != nil {
		labelID = id + "-label"
		label = html.Label(b.labelParts()...).Attr("for", id).ID(id+"-label").Class("sopro-label", b.labelClass)
	}
	root := html.Div(
		label,
		build(fieldFrame{id: id, labelID: labelID, decorate: decorate}),
		help,
		counter,
		errorLine(id+"-error", shown),
	).Class("sopro-field").Class(b.classes...)
	sized(root, b.width, b.grow)
	switch pos {
	case LabelBeside:
		root.Class("sopro-field--beside")
	case LabelFloating:
		root.Class("sopro-field--edge", "sopro-field--floating")
	case LabelInset:
		root.Class("sopro-field--edge")
	}
	return root
}

// adorn holds what the text controls can show around the text: a prefix, a
// suffix and a spinner, and whether the text can be changed.
type adorn[S any] struct {
	owner    S
	prefix   []Component
	suffix   []Component
	loading  reactive.Value[bool]
	readOnly reactive.Value[bool]
}

// Prefix shows children before the text, joined to the control: a unit, a
// symbol, an icon. Text given here is read before the control's value.
func (a *adorn[S]) Prefix(children ...Component) S { a.prefix = children; return a.owner }

// Suffix shows children after the text, joined to the control.
func (a *adorn[S]) Suffix(children ...Component) S { a.suffix = children; return a.owner }

// Loading shows a spinner inside the control and marks it as busy while v
// is true, for a value being checked or fetched.
func (a *adorn[S]) Loading(v reactive.Value[bool]) S { a.loading = v; return a.owner }

// ReadOnly keeps the value from being edited while v is true. Unlike a
// disabled control, a read-only one can be focused, read and copied.
func (a *adorn[S]) ReadOnly(v reactive.Value[bool]) S { a.readOnly = v; return a.owner }

// wrap applies the read-only and busy states to el and returns it with the
// prefix, the suffix and the tools around it; el alone when there are none.
// buttons are those drawn inside the control, at its end.
func (a *adorn[S]) wrap(el *html.Element, buttons ...Component) core.Component {
	if a.readOnly != nil {
		el.BindBoolProp("readOnly", a.readOnly)
	}
	if a.loading != nil {
		el.BindAttrWhen("aria-busy", "true", a.loading)
	}
	var inner core.Component = el
	if a.loading != nil || len(buttons) > 0 {
		tools := html.Span().Class("sopro-input-tools")
		if a.loading != nil {
			tools.Add(core.If(a.loading, Spinner(locale.Loading).Size(Small), nil))
		}
		tools.Add(buttons...)
		el.Class("has-tools")
		if a.loading != nil && len(buttons) > 0 || len(buttons) > 1 {
			el.Class("has-two-tools")
		}
		inner = html.Span(el, tools).Class("sopro-input-wrap")
	}
	if len(a.prefix) == 0 && len(a.suffix) == 0 {
		return inner
	}
	group := html.Div().Class("sopro-input-group")
	if len(a.prefix) > 0 {
		group.Add(html.Span(a.prefix...).Class("sopro-input-prefix"))
	}
	group.Add(inner)
	if len(a.suffix) > 0 {
		group.Add(html.Span(a.suffix...).Class("sopro-input-prefix", "sopro-input-suffix"))
	}
	return group
}

// attach ties a field to its mounted control, for focus on validation, and
// to the control's disabled state.
func attach[T any](ctx *core.Context, f *Field[T], control *html.Ref, disabled reactive.Value[bool]) {
	f.disabled = withinFieldset(ctx, disabled)
	ctx.OnMount(func() { f.node, _ = control.Node() })
	ctx.OnCleanup(func() { f.node, f.disabled = dom.Node{}, nil })
}

// NumberEl is the result of NumberInput.
type NumberEl struct {
	fieldBase[*NumberEl]
	adorn[*NumberEl]
	f        *Field[int]
	min, max *int
	step     int
	empty    *int
}

// NumberInput returns a control for a whole number. An empty control is the
// value 0, or the one given to EmptyAt. On leaving the control the number is
// brought into the range set by Min and Max.
func NumberInput(f *Field[int]) *NumberEl {
	n := &NumberEl{f: f, step: 1}
	n.self, n.owner = n, n
	return n
}

// Min sets the smallest value accepted.
func (n *NumberEl) Min(v int) *NumberEl { n.min = &v; return n }

// Max sets the largest value accepted.
func (n *NumberEl) Max(v int) *NumberEl { n.max = &v; return n }

// Step sets how much the arrow keys change the value (default 1).
func (n *NumberEl) Step(v int) *NumberEl { n.step = max(v, 1); return n }

// EmptyAt makes v the value of an empty control, which is shown empty
// while the field holds it: EmptyAt(0) for a limit that 0 turns off,
// EmptyAt(-1) where 0 is an answer. Min and Max do not touch it.
func (n *NumberEl) EmptyAt(v int) *NumberEl {
	n.empty = &v
	return n
}

func (n *NumberEl) clamp(v int) int {
	if n.empty != nil && v == *n.empty {
		return v
	}
	if n.min != nil && v < *n.min {
		v = *n.min
	}
	if n.max != nil && v > *n.max {
		v = *n.max
	}
	return v
}

// Mount implements Component.
//
//go:noinline
func (n *NumberEl) Mount(ctx *core.Context) dom.Node {
	f := n.f
	var control html.Ref
	parse := func(text string) int {
		text = strings.TrimSpace(text)
		if text == "" && n.empty != nil {
			return *n.empty
		}
		v, _ := num.Atoi(text)
		return v
	}
	shown := func() string {
		if n.empty != nil && f.Get() == *n.empty {
			return ""
		}
		return strconv.Itoa(f.Get())
	}
	root := n.frame(ctx, f.shown, func(p fieldFrame) core.Component {
		el := html.Input("number").Class("sopro-input", "sopro-input--number").ID(p.id).
			Attr("inputmode", "numeric").Attr("step", strconv.Itoa(n.step)).Ref(&control)
		if n.min != nil {
			el.Attr("min", strconv.Itoa(*n.min))
		}
		if n.max != nil {
			el.Attr("max", strconv.Itoa(*n.max))
		}
		return n.wrap(p.decorate(el).
			On("input", func(e dom.Event) { f.Set(parse(e.Value())) }).
			// Some browsers change the number under the wheel, in the place
			// of scrolling the page. They leave alone a control that is
			// read-only, which this one is while they decide.
			On("wheel", func(dom.Event) {
				if node, ok := control.Node(); ok && !node.BoolProp("readOnly") {
					node.SetBoolProp("readOnly", true)
					dom.SetTimeout(0, func() { node.SetBoolProp("readOnly", false) })
				}
			}).
			On("blur", func(dom.Event) {
				f.Set(n.clamp(f.Get()))
				if node, ok := control.Node(); ok {
					node.SetProp("value", shown())
				}
				f.Touch()
			}))
	})
	attach(ctx, f, &control, n.disabled)
	ctx.OnMount(func() {
		node, _ := control.Node()
		node.SetProp("value", shown())
		// Later changes are written only when they did not come from the
		// control, so that typing is never rewritten under the caret.
		reactive.NewEffect(ctx.Scope(), func() {
			if parse(node.Prop("value")) != f.Get() {
				node.SetProp("value", shown())
			}
		}, f)
	})
	return root.Mount(ctx)
}

// CurrencyEl is the result of CurrencyInput.
type CurrencyEl struct {
	fieldBase[*CurrencyEl]
	adorn[*CurrencyEl]
	f        *Field[int64]
	decimal  string
	group    string
	decimals int
	symbol   string
}

// CurrencyInput returns a control for an amount of money. The field holds
// the amount in the smallest unit of the currency (cents), as an int64:
// money is never a float, and int has only 32 bits in WebAssembly, which
// would stop near 21 million. The text is formatted when the user leaves the
// control, 1234.5 becoming "1,234.50".
func CurrencyInput(f *Field[int64]) *CurrencyEl {
	c := &CurrencyEl{f: f, decimal: locale.Decimal, group: locale.Group, decimals: 2, symbol: locale.Currency}
	c.self, c.owner = c, c
	return c
}

// Format sets the decimal and the thousands separators, when they differ
// from those of the application's locale.
func (c *CurrencyEl) Format(decimal, group string) *CurrencyEl {
	c.decimal, c.group = decimal, group
	return c
}

// Decimals sets the number of decimal places of the currency (default 2).
func (c *CurrencyEl) Decimals(n int) *CurrencyEl { c.decimals = min(max(n, 0), 6); return c }

// Symbol shows the currency symbol before the control, for example "R$"
// (default: the one of the application's locale). Prefix replaces it.
func (c *CurrencyEl) Symbol(text string) *CurrencyEl { c.symbol = text; return c }

// FormatAmount writes an amount in the smallest unit as text with the
// separators of the control: 123450 is "1,234.50".
func (c *CurrencyEl) FormatAmount(amount int64) string {
	return formatAmount(amount, c.decimals, c.decimal, c.group)
}

// ParseAmount reads what the user typed: digits, with what follows the last
// decimal separator as the fraction. Anything else is ignored, so "R$ 1.234,5"
// reads as 123450 with Format(",", ".").
func (c *CurrencyEl) ParseAmount(text string) int64 {
	neg := strings.Contains(text, "-")
	fracStart := -1
	if c.decimals > 0 && c.decimal != "" {
		fracStart = strings.LastIndex(text, c.decimal)
	}
	var amount int64
	fracDigits := 0
	for i := 0; i < len(text); i++ {
		ch := text[i]
		if ch < '0' || ch > '9' || amount > (1<<52) {
			continue
		}
		if fracStart >= 0 && i > fracStart {
			if fracDigits == c.decimals {
				continue
			}
			fracDigits++
		}
		amount = amount*10 + int64(ch-'0')
	}
	for ; fracDigits < c.decimals; fracDigits++ {
		amount *= 10
	}
	if neg {
		amount = -amount
	}
	return amount
}

// Mount implements Component.
//
//go:noinline
func (c *CurrencyEl) Mount(ctx *core.Context) dom.Node {
	f := c.f
	var control html.Ref
	root := c.frame(ctx, f.shown, func(p fieldFrame) core.Component {
		el := p.decorate(html.Input("text").Class("sopro-input", "sopro-input--currency").ID(p.id).
			Attr("inputmode", "decimal").Attr("autocomplete", "off").Ref(&control)).
			On("input", func(e dom.Event) { f.Set(c.ParseAmount(e.Value())) }).
			On("blur", func(dom.Event) {
				if node, ok := control.Node(); ok {
					node.SetProp("value", c.FormatAmount(f.Get()))
				}
				f.Touch()
			})
		if c.symbol != "" && len(c.prefix) == 0 {
			// The label already says what the amount is.
			c.prefix = []Component{html.Span(html.Text(c.symbol)).Attr("aria-hidden", "true")}
		}
		return c.wrap(el)
	})
	attach(ctx, f, &control, c.disabled)
	ctx.OnMount(func() {
		node, _ := control.Node()
		node.SetProp("value", c.FormatAmount(f.Get()))
		reactive.NewEffect(ctx.Scope(), func() {
			if c.ParseAmount(node.Prop("value")) != f.Get() {
				node.SetProp("value", c.FormatAmount(f.Get()))
			}
		}, f)
	})
	return root.Mount(ctx)
}
