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

// fieldBase holds what the specialized controls share: label, help, the
// required mark and the disabled state. S is the control's own type, so the
// methods chain without losing it.
type fieldBase[S any] struct {
	self     S
	label    string
	help     string
	required bool
	disabled reactive.Value[bool]
	classes  []string
	attrs    [][2]string
}

// Label sets the visible label. Every control needs one.
func (b *fieldBase[S]) Label(text string) S { b.label = text; return b.self }

// Help sets a hint shown under the control.
func (b *fieldBase[S]) Help(text string) S { b.help = text; return b.self }

// Required marks the control as required, visually and for assistive
// technology. The rule itself is a validator of the field.
func (b *fieldBase[S]) Required() S { b.required = true; return b.self }

// Disabled disables the control while v is true.
func (b *fieldBase[S]) Disabled(v reactive.Value[bool]) S { b.disabled = v; return b.self }

// Placeholder sets the placeholder. It does not replace the label.
func (b *fieldBase[S]) Placeholder(text string) S { return b.Attr("placeholder", text) }

// Attr sets an attribute of the control element.
func (b *fieldBase[S]) Attr(name, value string) S {
	b.attrs = append(b.attrs, [2]string{name, value})
	return b.self
}

// Class adds CSS classes to the field container.
func (b *fieldBase[S]) Class(names ...string) S {
	b.classes = append(b.classes, names...)
	return b.self
}

// fieldFrame is what frame gives to the function that builds the control.
type fieldFrame struct {
	id      string // for the control, which the label points to
	labelID string
	// decorate applies the attributes every control element needs.
	decorate func(el *html.Element) *html.Element
}

// frame returns the field container: label, the control built by build,
// help and the validation message shown.
func (b *fieldBase[S]) frame(ctx *core.Context, shown reactive.Value[string], build func(fieldFrame) core.Component) *html.Element {
	id := NewID("sopro-field")
	errID := id + "-error"
	described := errID
	var help core.Component
	if b.help != "" {
		described = id + "-help " + errID
		help = html.P(html.Text(b.help)).ID(id + "-help").Class("sopro-help")
	}
	invalid := reactive.NewComputed(ctx.Scope(), func() string {
		if shown.Get() != "" {
			return "true"
		}
		return "false"
	}, shown)
	decorate := func(el *html.Element) *html.Element {
		el.Attr("aria-describedby", described).BindAttr("aria-invalid", invalid)
		for _, a := range b.attrs {
			el.Attr(a[0], a[1])
		}
		if b.required {
			el.Attr("aria-required", "true")
		}
		if b.disabled != nil {
			el.BindBoolProp("disabled", b.disabled)
		}
		return el
	}
	label := html.Label(html.Text(b.label)).Attr("for", id).ID(id + "-label").Class("sopro-label")
	if b.required {
		label.Add(html.Span(html.Text(" *")).Class("sopro-required").Attr("aria-hidden", "true"))
	}
	return html.Div(
		label,
		build(fieldFrame{id: id, labelID: id + "-label", decorate: decorate}),
		help,
		html.P(html.TextOf(shown)).ID(errID).Class("sopro-field-error").Attr("aria-live", "polite"),
	).Class("sopro-field").Class(b.classes...)
}

// attach ties a field to its mounted control, for focus on validation, and
// to the control's disabled state.
func attach[T any](ctx *core.Context, f *Field[T], control *html.Ref, disabled reactive.Value[bool]) {
	f.disabled = disabled
	ctx.OnMount(func() { f.node, _ = control.Node() })
	ctx.OnCleanup(func() { f.node, f.disabled = dom.Node{}, nil })
}

// NumberEl is the result of NumberInput.
type NumberEl struct {
	fieldBase[*NumberEl]
	f        *Field[int]
	min, max *int
	step     int
}

// NumberInput returns a control for a whole number. An empty control is the
// value 0. On leaving the control the number is brought into the range set
// by Min and Max.
func NumberInput(f *Field[int]) *NumberEl {
	n := &NumberEl{f: f, step: 1}
	n.self = n
	return n
}

// Min sets the smallest value accepted.
func (n *NumberEl) Min(v int) *NumberEl { n.min = &v; return n }

// Max sets the largest value accepted.
func (n *NumberEl) Max(v int) *NumberEl { n.max = &v; return n }

// Step sets how much the arrow keys change the value (default 1).
func (n *NumberEl) Step(v int) *NumberEl { n.step = max(v, 1); return n }

func (n *NumberEl) clamp(v int) int {
	if n.min != nil && v < *n.min {
		v = *n.min
	}
	if n.max != nil && v > *n.max {
		v = *n.max
	}
	return v
}

// Mount implements Component.
func (n *NumberEl) Mount(ctx *core.Context) dom.Node {
	f := n.f
	var control html.Ref
	parse := func(text string) int {
		v, _ := num.Atoi(strings.TrimSpace(text))
		return v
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
		return p.decorate(el).
			On("input", func(e dom.Event) { f.Set(parse(e.Value())) }).
			On("blur", func(dom.Event) {
				f.Set(n.clamp(f.Get()))
				if node, ok := control.Node(); ok {
					node.SetProp("value", strconv.Itoa(f.Get()))
				}
				f.Touch()
			})
	})
	attach(ctx, f, &control, n.disabled)
	ctx.OnMount(func() {
		node, _ := control.Node()
		node.SetProp("value", strconv.Itoa(f.Get()))
		// Later changes are written only when they did not come from the
		// control, so that typing is never rewritten under the caret.
		reactive.NewEffect(ctx.Scope(), func() {
			if parse(node.Prop("value")) != f.Get() {
				node.SetProp("value", strconv.Itoa(f.Get()))
			}
		}, f)
	})
	return root.Mount(ctx)
}

// CurrencyEl is the result of CurrencyInput.
type CurrencyEl struct {
	fieldBase[*CurrencyEl]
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
	c := &CurrencyEl{f: f, decimal: ".", group: ",", decimals: 2}
	c.self = c
	return c
}

// Format sets the decimal and the thousands separators (default "." and
// ","). Brazilian and most European formats are Format(",", ".").
func (c *CurrencyEl) Format(decimal, group string) *CurrencyEl {
	c.decimal, c.group = decimal, group
	return c
}

// Decimals sets the number of decimal places of the currency (default 2).
func (c *CurrencyEl) Decimals(n int) *CurrencyEl { c.decimals = min(max(n, 0), 6); return c }

// Symbol shows the currency symbol before the control, for example "R$".
func (c *CurrencyEl) Symbol(text string) *CurrencyEl { c.symbol = text; return c }

// FormatAmount writes an amount in the smallest unit as text with the
// separators of the control: 123450 is "1,234.50".
func (c *CurrencyEl) FormatAmount(amount int64) string {
	neg := amount < 0
	if neg {
		amount = -amount
	}
	digits := strconv.FormatInt(amount, 10)
	for len(digits) <= c.decimals {
		digits = "0" + digits
	}
	whole, frac := digits[:len(digits)-c.decimals], digits[len(digits)-c.decimals:]
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	for i := 0; i < len(whole); i++ {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteString(c.group)
		}
		b.WriteByte(whole[i])
	}
	if c.decimals > 0 {
		b.WriteString(c.decimal)
		b.WriteString(frac)
	}
	return b.String()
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
		if c.symbol == "" {
			return el
		}
		return html.Div(
			html.Span(html.Text(c.symbol)).Class("sopro-input-prefix").Attr("aria-hidden", "true"),
			el,
		).Class("sopro-input-group")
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
