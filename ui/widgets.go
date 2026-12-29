package ui

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
)

// Label is a piece of text: the result of Text, TextValue and Heading.
type Label struct {
	el      *html.Element
	heading bool
}

// Text returns inline text.
func Text(s string) *Label { return &Label{el: html.Span(html.Text(s))} }

// Heading returns a level 2 heading; see Label.Level.
func Heading(s string) *Label {
	return &Label{el: html.H2(html.Text(s)).Class("sopro-heading"), heading: true}
}

// HeadingOf returns a level 2 heading whose text changes; see Label.Level.
func HeadingOf(s reactive.Value[string]) *Label {
	return &Label{el: html.H2(html.TextOf(s)).Class("sopro-heading"), heading: true}
}

// Printable lists the types TextValue can show without a format function.
type Printable interface {
	string | bool | int | int8 | int16 | int32 | int64 | uint | uint8 | uint16 | uint32 | uint64
}

// TextValue returns inline text that follows a reactive value. For other
// types or custom formatting use TextFunc.
func TextValue[T Printable](v reactive.Value[T]) *Label {
	return TextFunc(v, format[T])
}

// TextFunc returns inline text that shows format(v) and follows v.
func TextFunc[T any](v reactive.Value[T], format func(T) string) *Label {
	return &Label{el: html.Span(html.TextFunc(v, format))}
}

func format[T Printable](v T) string {
	switch x := any(v).(type) {
	case string:
		return x
	case bool:
		return strconv.FormatBool(x)
	case int:
		return strconv.Itoa(x)
	case int8:
		return strconv.Itoa(int(x))
	case int16:
		return strconv.Itoa(int(x))
	case int32:
		return strconv.Itoa(int(x))
	case int64:
		return strconv.FormatInt(x, 10)
	case uint:
		return strconv.FormatUint(uint64(x), 10)
	case uint8:
		return strconv.Itoa(int(x))
	case uint16:
		return strconv.Itoa(int(x))
	case uint32:
		return strconv.FormatUint(uint64(x), 10)
	case uint64:
		return strconv.FormatUint(x, 10)
	}
	return ""
}

// Mount implements Component.
//
//go:noinline
func (l *Label) Mount(ctx *core.Context) dom.Node { return l.el.Mount(ctx) }

// Element returns the underlying element, as an escape hatch.
func (l *Label) Element() *html.Element { return l.el }

// Bold renders the text with a heavier weight.
func (l *Label) Bold() *Label { return l.Class("sopro-bold") }

// Muted renders the text in the secondary text color.
func (l *Label) Muted() *Label { return l.Class("sopro-muted") }

// Caption renders the text a size smaller, for what helps to read something
// else: a unit, a time, a note under a value.
func (l *Label) Caption() *Label { return l.Class("sopro-caption") }

// Level sets the heading level (1 to 6) of a Heading. It does not change
// other labels.
func (l *Label) Level(n int) *Label {
	if n < 1 || n > 6 {
		panic("ui: heading level must be between 1 and 6")
	}
	if l.heading {
		l.el.As("h" + strconv.Itoa(n))
	}
	return l
}

// Size gives a Heading the size of another level, 1 to 6, without changing
// what it is: a level 2 as small as a level 4. It does not change other
// labels.
func (l *Label) Size(level int) *Label {
	if l.heading {
		l.Class("sopro-heading--" + strconv.Itoa(min(max(level, 1), 6)))
	}
	return l
}

// Class adds CSS classes.
func (l *Label) Class(names ...string) *Label { l.el.Class(names...); return l }

// Attr sets an attribute.
func (l *Label) Attr(name, value string) *Label { l.el.Attr(name, value); return l }

// Variant is the visual intent of a widget.
type Variant string

// Variants. Widgets ignore the ones that make no sense for them.
const (
	Primary Variant = "primary"
	Danger  Variant = "danger"
	Success Variant = "success"
	Warning Variant = "warning"
	Info    Variant = "info"
	Ghost   Variant = "ghost" // no border or background until hovered
)

// Size is the scale of a widget. The default is medium.
type Size string

// Sizes.
const (
	Small Size = "sm"
	Large Size = "lg"
)

// ButtonEl is the result of Button, IconButton and MenuItem.
type ButtonEl struct {
	el   *html.Element
	base string                 // CSS class that variants and sizes derive from
	icon bool                   // it has no text
	off  []reactive.Value[bool] // the values of Disabled and Busy
}

// Button returns a button with a text label.
func Button(label string) *ButtonEl {
	return &ButtonEl{el: html.Button(html.Text(label)).Class("sopro-btn"), base: "sopro-btn"}
}

// IconButton returns a square button that shows only an icon. It has no
// visible text, so Label is required for it to be accessible.
func IconButton(icon Component) *ButtonEl {
	return &ButtonEl{el: html.Button(icon).Class("sopro-btn", "sopro-btn--icon"), base: "sopro-btn", icon: true}
}

// Mount implements Component.
//
//go:noinline
func (b *ButtonEl) Mount(ctx *core.Context) dom.Node { return b.el.Mount(ctx) }

// Element returns the underlying element, as an escape hatch.
func (b *ButtonEl) Element() *html.Element { return b.el }

// OnClick sets the function called when the button is activated by mouse,
// touch or keyboard.
func (b *ButtonEl) OnClick(handler func()) *ButtonEl { b.el.OnClick(handler); return b }

// Disabled disables the button while v is true. Called more than once, or
// with Busy, any of the values disables it.
func (b *ButtonEl) Disabled(v reactive.Value[bool]) *ButtonEl {
	b.off = append(b.off, v)
	if len(b.off) == 1 {
		b.el.Use(func(ctx *core.Context, n dom.Node) {
			sources := make([]reactive.Source, len(b.off))
			for i, v := range b.off {
				sources[i] = v
			}
			reactive.NewEffect(ctx.Scope(), func() {
				off := false
				for _, v := range b.off {
					off = off || v.Get()
				}
				n.SetBoolProp("disabled", off)
			}, sources...)
		})
	}
	return b
}

// Busy shows, while v is true, that what the button does is being done: a
// spinner before the label, or in the place of its icon, and the button
// disabled, so that it is not asked for twice.
func (b *ButtonEl) Busy(v reactive.Value[bool]) *ButtonEl {
	// Always there and hidden by the stylesheet: every button carries the
	// code of its methods, and core.If would weigh in all applications.
	b.el.Prepend(html.Span().Class("sopro-spinner", "sopro-spinner--sm").Attr("aria-hidden", "true")).
		BindAttrWhen("aria-busy", "true", v)
	return b.Disabled(v)
}

// LabelOf makes the text of the button follow a value: "Start", "Stop". On
// an IconButton it is the accessible name and the tooltip that follow it.
func (b *ButtonEl) LabelOf(text reactive.Value[string]) *ButtonEl {
	if b.icon {
		b.el.BindAttr("aria-label", text).BindAttr("title", text)
		return b
	}
	b.el.Use(func(ctx *core.Context, n dom.Node) {
		ctx.OnMount(func() {
			inside := n.ChildNodes()
			label := inside[len(inside)-1] // what comes with it is put before
			reactive.NewEffect(ctx.Scope(), func() { label.SetText(text.Get()) }, text)
		})
	})
	return b
}

// Variant sets the visual intent.
func (b *ButtonEl) Variant(v Variant) *ButtonEl { return b.Class(b.base + "--" + string(v)) }

// Size sets the scale.
func (b *ButtonEl) Size(s Size) *ButtonEl { return b.Class(b.base + "--" + string(s)) }

// Outlined draws the button of a variant as a line and a text of its color
// over the surface, instead of a filled shape. Use it for an action that
// destroys beside one that is safer, so that the two are told apart and the
// safer one weighs more.
func (b *ButtonEl) Outlined() *ButtonEl { return b.Class(b.base + "--outlined") }

// Tone gives the text and the icon the color of a variant and leaves the
// shape alone: with Variant(Ghost), a discreet action that still says it
// destroys.
func (b *ButtonEl) Tone(v Variant) *ButtonEl { return b.Class("sopro-btn--tone-" + string(v)) }

// Block makes the button as wide as its container.
func (b *ButtonEl) Block() *ButtonEl { return b.Class("sopro-btn--block") }

// AlignStart puts the content at the start of the button instead of its
// middle, which shows when it is wider than its text.
func (b *ButtonEl) AlignStart() *ButtonEl { return b.Class("sopro-btn--start") }

// Icon shows an icon before the label.
func (b *ButtonEl) Icon(icon Component) *ButtonEl { b.el.Prepend(icon); return b }

// IconBelow leaves only the icon of the button on viewports narrower than
// bp, where a toolbar has no room for words. The text stays for assistive
// technology. The button needs an Icon.
func (b *ButtonEl) IconBelow(bp Breakpoint) *ButtonEl {
	return b.Class("sopro-btn--bare-" + bp.name())
}

// Label sets the accessible name, also shown as a tooltip. Use it on icon
// buttons, whose content is not text.
func (b *ButtonEl) Label(text string) *ButtonEl {
	b.el.Attr("aria-label", text).Attr("title", text)
	return b
}

// BorderRadius overrides the corner radius of this button, in pixels.
func (b *ButtonEl) BorderRadius(px int) *ButtonEl {
	b.el.Style("border-radius", strconv.Itoa(px)+"px")
	return b
}

// Class adds CSS classes.
func (b *ButtonEl) Class(names ...string) *ButtonEl { b.el.Class(names...); return b }

// Attr sets an attribute.
func (b *ButtonEl) Attr(name, value string) *ButtonEl { b.el.Attr(name, value); return b }

// Widget is a simple styled element: the result of Divider, Spinner and
// Dot.
type Widget struct {
	el   *html.Element
	base string
}

// Mount implements Component.
//
//go:noinline
func (w *Widget) Mount(ctx *core.Context) dom.Node { return w.el.Mount(ctx) }

// Element returns the underlying element, as an escape hatch.
func (w *Widget) Element() *html.Element { return w.el }

// Variant sets the visual intent.
func (w *Widget) Variant(v Variant) *Widget { return w.Class(w.base + "--" + string(v)) }

// Size sets the scale.
func (w *Widget) Size(s Size) *Widget { return w.Class(w.base + "--" + string(s)) }

// Class adds CSS classes.
func (w *Widget) Class(names ...string) *Widget { w.el.Class(names...); return w }

// Attr sets an attribute.
func (w *Widget) Attr(name, value string) *Widget { w.el.Attr(name, value); return w }

// BadgeEl is the result of Badge.
type BadgeEl struct{ el *html.Element }

// Badge returns a small label for a count or status.
func Badge(text string) *BadgeEl {
	return &BadgeEl{html.Span(html.Text(text)).Class("sopro-badge")}
}

// Mount implements Component.
//
//go:noinline
func (b *BadgeEl) Mount(ctx *core.Context) dom.Node { return b.el.Mount(ctx) }

// Element returns the underlying element, as an escape hatch.
func (b *BadgeEl) Element() *html.Element { return b.el }

// Variant sets the visual intent.
func (b *BadgeEl) Variant(v Variant) *BadgeEl { return b.Class("sopro-badge--" + string(v)) }

// Size sets the scale.
func (b *BadgeEl) Size(s Size) *BadgeEl { return b.Class("sopro-badge--" + string(s)) }

// Dot shows a point of the color of the badge before its text, as the
// state of a service or of an account is usually marked.
func (b *BadgeEl) Dot() *BadgeEl {
	b.el.Prepend(html.Span().Class("sopro-dot").Attr("aria-hidden", "true"))
	return b
}

// Class adds CSS classes.
func (b *BadgeEl) Class(names ...string) *BadgeEl { b.el.Class(names...); return b }

// Attr sets an attribute.
func (b *BadgeEl) Attr(name, value string) *BadgeEl { b.el.Attr(name, value); return b }

// Dot returns a point of the color of a variant, to mark a state beside the
// words that say it. It is not announced: a color alone says nothing to
// who does not see it, so the state must also be written. An empty variant
// gives a neutral point.
func Dot(v Variant) *Widget {
	w := &Widget{html.Span().Class("sopro-dot").Attr("aria-hidden", "true"), "sopro-dot"}
	if v != "" {
		w.Variant(v)
	}
	return w
}

// Divider returns a horizontal rule between sections.
func Divider() *Widget {
	return &Widget{html.El("hr").Class("sopro-divider"), "sopro-divider"}
}

// AlertEl is the result of Alert.
type AlertEl struct{ el *html.Element }

// Alert returns a message box. Danger and Warning alerts are announced
// immediately by screen readers; the others are announced politely.
func Alert(v Variant, children ...Component) *AlertEl {
	role := "status"
	if v == Danger || v == Warning {
		role = "alert"
	}
	el := html.Div(children...).Class("sopro-alert", "sopro-alert--"+string(v)).Attr("role", role)
	return &AlertEl{el}
}

// Title shows a line in bold, of the color of the alert, over its text.
func (a *AlertEl) Title(text string) *AlertEl { return a.titled(html.Text(text)) }

// TitleOf is Title with a text that changes.
func (a *AlertEl) TitleOf(text reactive.Value[string]) *AlertEl { return a.titled(html.TextOf(text)) }

func (a *AlertEl) titled(text Component) *AlertEl {
	a.el.Prepend(html.Div(text).Class("sopro-alert-title"))
	return a
}

// Icon shows an icon before the text.
func (a *AlertEl) Icon(icon Component) *AlertEl {
	a.el.Class("sopro-alert--icon").Add(html.Span(icon).Class("sopro-alert-mark"))
	return a
}

// Class adds CSS classes.
func (a *AlertEl) Class(names ...string) *AlertEl { a.el.Class(names...); return a }

// Attr sets an attribute.
func (a *AlertEl) Attr(name, value string) *AlertEl { a.el.Attr(name, value); return a }

// Element returns the underlying element, as an escape hatch.
func (a *AlertEl) Element() *html.Element { return a.el }

// Mount implements Component.
//
//go:noinline
func (a *AlertEl) Mount(ctx *core.Context) dom.Node { return a.el.Mount(ctx) }

// Spinner returns an indeterminate progress indicator. The label is what
// screen readers announce, for example "Loading".
func Spinner(label string) *Widget {
	el := html.Span().Class("sopro-spinner").Attr("role", "status").Attr("aria-label", label)
	return &Widget{el, "sopro-spinner"}
}

// AvatarEl is the result of Avatar.
type AvatarEl struct{ el *html.Element }

// Avatar returns a round badge for a person, showing the initials of name.
// The name is also the accessible label.
func Avatar(name string) *AvatarEl {
	el := html.Span(html.Text(initials(name))).Class("sopro-avatar").
		Attr("role", "img").Attr("aria-label", name)
	return &AvatarEl{el}
}

// initials returns the first letter of the first and last words. Case is
// left to CSS (text-transform), which keeps Unicode case tables out of the
// binary.
func initials(name string) string {
	var first, last string
	inWord := false
	for _, r := range name {
		if r == ' ' {
			inWord = false
			continue
		}
		if !inWord {
			inWord = true
			if first == "" {
				first = string(r)
			} else {
				last = string(r)
			}
		}
	}
	return first + last
}

// Image shows a picture over the initials. If it fails to load, the
// initials remain visible.
func (a *AvatarEl) Image(src string) *AvatarEl {
	img := html.Img(src, "").Use(func(ctx *core.Context, n dom.Node) {
		ctx.OnCleanup(n.On("error", func(dom.Event) { n.SetStyle("display", "none") }))
	})
	a.el.Add(img)
	return a
}

// Mount implements Component.
//
//go:noinline
func (a *AvatarEl) Mount(ctx *core.Context) dom.Node { return a.el.Mount(ctx) }

// Element returns the underlying element, as an escape hatch.
func (a *AvatarEl) Element() *html.Element { return a.el }

// Icon shows an icon in the place of the initials, for what is not a person:
// a group, a server. The name is still what is announced.
func (a *AvatarEl) Icon(icon Component) *AvatarEl {
	a.el.Add(html.Span(icon).Class("sopro-avatar-icon"))
	return a
}

// Square draws it with the corners of a control instead of round.
func (a *AvatarEl) Square() *AvatarEl { return a.Class("sopro-avatar--square") }

// Variant sets the color.
func (a *AvatarEl) Variant(v Variant) *AvatarEl { return a.Class("sopro-avatar--" + string(v)) }

// Size sets the scale.
func (a *AvatarEl) Size(s Size) *AvatarEl { a.el.Class("sopro-avatar--" + string(s)); return a }

// Class adds CSS classes.
func (a *AvatarEl) Class(names ...string) *AvatarEl { a.el.Class(names...); return a }
