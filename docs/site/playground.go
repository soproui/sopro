//go:build js && wasm

package main

import (
	"slices"
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/i18n"
	"github.com/soproui/sopro/internal/highlight"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

// A playground is a live component beside the properties the reader can
// change, above the code that produces what is on screen. It is made of
// ordinary Sopro pieces: a form for the properties, a computed value for
// the chosen configuration and core.Switch to build the component again.

// knobs collects the properties of one playground.
type knobs struct {
	form     *ui.Form
	sources  []reactive.Source
	controls []ui.Component
	// What the property added last takes: when it cannot be used, and a
	// line under it.
	disable func(reactive.Value[bool])
	help    func(string)
	needs   []need
}

// need is a property that acts only while another has one of some values.
type need struct {
	disable func(reactive.Value[bool])
	other   *ui.Field[string]
	values  []string
}

// only says that the property added last acts only while other has one of
// the values. Outside them it cannot be changed: a property that would
// change nothing does not look like one that would.
func (k *knobs) only(other *ui.Field[string], values ...string) {
	k.needs = append(k.needs, need{k.disable, other, values})
}

// note puts a line under the property added last: what it stands for when
// it is not a property of the component, such as the language of the
// reader.
func (k *knobs) note(text string) { k.help(text) }

func newKnobs() *knobs { return &knobs{form: ui.NewForm()} }

// control keeps the field and its value when the reader changes languages.
func (k *knobs) control(c *ui.Control, label string) {
	k.controls = append(k.controls, core.Func(func(ctx *core.Context) ui.Component {
		// Only the text changes. Replacing a control would lose its DOM ID,
		// focus and any edit the browser has not committed yet.
		class := ui.NewID("doc-knob")
		ctx.OnMount(func() {
			if caption, ok := dom.Query("." + class + " :is(.sopro-label, .sopro-check > span)"); ok {
				reactive.NewEffect(ctx.Scope(), func() { caption.SetText(tr(label)) }, i18n.Language())
			}
		})
		return c.Class(class).Label(tr(label))
	}))
}

// flag adds a property that is on or off.
func (k *knobs) flag(label string, on bool) *ui.Field[bool] {
	f := ui.NewField(k.form, label, on)
	k.sources = append(k.sources, f)
	c := ui.Switch(f)
	k.disable, k.help = func(v reactive.Value[bool]) { c.Disabled(v) }, func(t string) { c.Help(t) }
	k.control(c, label)
	return f
}

// pick adds a property with a fixed set of values; the first is the default.
func (k *knobs) pick(label string, values ...string) *ui.Field[string] {
	f := ui.NewField(k.form, label, values[0])
	options := make([]ui.Option, len(values))
	for i, v := range values {
		options[i] = ui.Option{Value: v, Label: v}
	}
	k.sources = append(k.sources, f)
	c := ui.Select(f, options...)
	k.disable, k.help = func(v reactive.Value[bool]) { c.Disabled(v) }, func(t string) { c.Help(t) }
	k.control(c, label)
	return f
}

// text adds a property typed by the reader.
func (k *knobs) text(label, initial string) *ui.Field[string] {
	f := ui.NewField(k.form, label, initial)
	k.sources = append(k.sources, f)
	c := ui.Input(f)
	k.disable, k.help = func(v reactive.Value[bool]) { c.Disabled(v) }, func(t string) { c.Help(t) }
	k.control(c, label)
	return f
}

// playground shows render(state) beside the properties and source(state)
// below them. read builds the state from the knobs; the component is built
// again whenever it changes, so whatever must survive a change (a
// selection, the rows) is created outside render.
func playground[T comparable](id string, k *knobs, read func() T, render func(T) ui.Component, source func(T) string) ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		sc := ctx.Scope()
		state := reactive.NewComputed(sc, read, k.sources...)
		src := reactive.NewComputed(sc, func() string { return strings.Trim(source(state.Get()), "\n") }, state)
		panel := html.El("fieldset", html.El("legend", said("Properties"))).Class("doc-knobs")
		for _, n := range k.needs {
			n.disable(reactive.NewComputed(sc, func() bool { return !slices.Contains(n.values, n.other.Get()) }, n.other))
		}
		for _, c := range k.controls {
			panel.Add(c)
		}
		return ui.VBox(
			html.Div(
				panel,
				html.Div(core.Switch(state, render)).Class("doc-demo", "doc-stage").Attr("data-testid", id),
			).Class("doc-play"),
			// The code of a playground is Go, colored again when it changes.
			codeBox(highlight.Go, "Go", core.Switch(src, func(code string) core.Component {
				return colored(highlight.Go, code)
			}), src.Get),
		).Gap(8)
	})
}

// codeBox is a block of code under a header that names its language or its
// file and holds the button that copies it. What is copied is the source,
// not what is on the screen.
func codeBox(lang, label string, content core.Component, text func() string) ui.Component {
	copied := reactive.NewSignal(false)
	return html.Div(
		html.Div(
			html.Span(html.Text(label)).Class("doc-code-label"),
			// A button takes its name when it is created: this one is created
			// again when the language changes.
			core.Switch(i18n.Language(), func(string) core.Component {
				return ui.Button(tr("Copy")).Size(ui.Small).Variant(ui.Ghost).Class("doc-copy").Label(tr("Copy the code")).
					Icon(core.If(copied, icons.Check(), icons.Copy())).
					OnClick(func() {
						dom.CopyText(text(), func(ok bool) {
							if !ok {
								toasts.Error(tr("The browser did not allow copying"))
								return
							}
							toasts.Success(tr("Code copied"))
							copied.Set(true)
							dom.SetTimeout(2000, func() { copied.Set(false) })
						})
					})
			}),
		).Class("doc-code-head"),
		named(html.Pre(html.Code(content)).Class("doc-code").
			Attr("tabindex", "0").Attr("role", "region").Attr("data-lang", lang),
			"aria-label", "code", func(word string) string { return label + ": " + word }),
	).Class("doc-code-box")
}

// prop documents one property of a component.
type prop struct{ name, desc string }

// props is the table of properties of a component.
func props(caption string, rows ...prop) ui.Component {
	body := html.Tbody()
	for _, r := range rows {
		body.Add(html.Tr(
			html.Th(html.Code(html.Text(r.name)).Class("doc-inline")).Attr("scope", "row"),
			html.Td(saidInline(r.desc)),
		))
	}
	return html.Div(html.Table(
		html.El("caption", said(caption)).Class("sopro-sr-only"),
		html.Thead(html.Tr(
			html.Th(said("Property")).Attr("scope", "col"),
			html.Th(said("What it does")).Attr("scope", "col"),
		)),
		body,
	).Class("sopro-table", "doc-props")).Class("sopro-table-wrap")
}

// lines joins the non-empty lines of a generated source.
func lines(parts ...string) string {
	var out []string
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, "\n")
}

// when returns text if on is true.
func when(on bool, text string) string {
	if on {
		return text
	}
	return ""
}
