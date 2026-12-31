package ui

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
)

// SourceViewEl is the result of SourceView.
type SourceViewEl struct {
	text    reactive.Value[string]
	height  Length
	label   string
	onCopy  func(ok bool)
	classes []string
}

// SourceView shows a text as it is written, such as a configuration file, to
// be read, selected and copied, and not changed. Its letters have one width
// and its lines are not wrapped: the box scrolls both ways. A button copies
// the whole text.
//
//	ui.SourceView(config).Label("smb.conf").Height(ui.Px(420))
//
// For the lines of a service, which arrive and have a time and a level, use
// LogView.
func SourceView(text reactive.Value[string]) *SourceViewEl {
	return &SourceViewEl{text: text, height: Px(320)}
}

// Label names the text for assistive technology. Always give it.
func (v *SourceViewEl) Label(text string) *SourceViewEl { v.label = text; return v }

// Height sets the height of the box of the text, 320 pixels by default.
func (v *SourceViewEl) Height(l Length) *SourceViewEl { v.height = l; return v }

// OnCopy sets the function called after the button copied the text, or tried
// to: a browser may refuse, and then ok is false and nothing on the screen
// says so but the application.
//
//	ui.SourceView(config).OnCopy(func(ok bool) {
//	    if !ok {
//	        toasts.Error("The text could not be copied.")
//	    }
//	})
func (v *SourceViewEl) OnCopy(fn func(ok bool)) *SourceViewEl { v.onCopy = fn; return v }

// Class adds CSS classes.
func (v *SourceViewEl) Class(names ...string) *SourceViewEl {
	v.classes = append(v.classes, names...)
	return v
}

// Mount implements Component.
//
//go:noinline
func (v *SourceViewEl) Mount(ctx *core.Context) dom.Node {
	empty := reactive.NewComputed(ctx.Scope(), func() bool { return v.text.Get() == "" }, v.text)
	copied, button := copying(ctx, logTexts(), empty, v.text.Get, v.onCopy)
	// A control that is read-only, and not a block of text: the keyboard
	// moves in it, selects a part or, with Ctrl+A, this text and no other.
	// Its text is the default one: writing the value would leave the caret at
	// the end, and the box would jump there when the keyboard reaches it.
	area := html.Textarea().Class("sopro-source-text").
		Attr("readonly", "readonly").Attr("wrap", "off").Attr("spellcheck", "false").
		Attr("autocomplete", "off").Attr("autocapitalize", "off").
		Style("height", string(v.height)).BindProp("defaultValue", v.text)
	if v.label != "" {
		area.Attr("aria-label", v.label)
	}
	return html.Div(
		html.Div(copied.Class("sopro-source-copied"), button).Class("sopro-source-bar"),
		area,
	).Class("sopro-source").Class(v.classes...).Mount(ctx)
}

// copying returns a button that copies what text gives, disabled while
// there is nothing, and what says beside it that it did.
func copying(ctx *core.Context, texts *Locale, empty reactive.Value[bool], text func() string, then func(ok bool)) (*html.Element, *ButtonEl) {
	copied := reactive.NewSignal(false)
	var forget func()
	ctx.OnCleanup(func() {
		if forget != nil {
			forget()
		}
	})
	button := Button(texts.Copy).Size(Small).Variant(Ghost).Disabled(empty).OnClick(func() {
		dom.CopyText(text(), func(ok bool) {
			if ctx.Scope().Disposed() {
				return
			}
			if then != nil {
				then(ok)
			}
			if !ok {
				return
			}
			copied.Set(true)
			if forget != nil {
				forget()
			}
			forget = dom.SetTimeout(2000, func() { copied.Set(false) })
		})
	})
	return html.Span(core.If(copied, html.Text(texts.Copied), nil)).Attr("role", "status"), button
}
