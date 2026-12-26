//go:build js && wasm

package main

import (
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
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
}

func newKnobs() *knobs { return &knobs{form: ui.NewForm()} }

// flag adds a property that is on or off.
func (k *knobs) flag(label string, on bool) *ui.Field[bool] {
	f := ui.NewField(k.form, label, on)
	k.sources = append(k.sources, f)
	k.controls = append(k.controls, ui.Switch(f).Label(label))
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
	k.controls = append(k.controls, ui.Select(f, options...).Label(label))
	return f
}

// text adds a property typed by the reader.
func (k *knobs) text(label, initial string) *ui.Field[string] {
	f := ui.NewField(k.form, label, initial)
	k.sources = append(k.sources, f)
	k.controls = append(k.controls, ui.Input(f).Label(label))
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
		panel := html.El("fieldset", html.El("legend", html.Text("Properties"))).Class("doc-knobs")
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
			ui.Button("Copy").Size(ui.Small).Variant(ui.Ghost).Class("doc-copy").Label("Copy the code").
				Icon(core.If(copied, icons.Check(), icons.Copy())).
				OnClick(func() {
					dom.CopyText(text(), func(ok bool) {
						if !ok {
							toasts.Error("The browser did not allow copying")
							return
						}
						toasts.Success("Code copied")
						copied.Set(true)
						dom.SetTimeout(2000, func() { copied.Set(false) })
					})
				}),
		).Class("doc-code-head"),
		html.Pre(html.Code(content)).Class("doc-code").
			Attr("tabindex", "0").Attr("role", "region").Attr("aria-label", label+" code").Attr("data-lang", lang),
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
			html.Td(inline(r.desc)...),
		))
	}
	return html.Div(html.Table(
		html.El("caption", html.Text(caption)).Class("sopro-sr-only"),
		html.Thead(html.Tr(
			html.Th(html.Text("Property")).Attr("scope", "col"),
			html.Th(html.Text("What it does")).Attr("scope", "col"),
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
