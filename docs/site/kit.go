//go:build js && wasm

package main

import (
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/ui"
)

// The pieces the pages are written with. They are ordinary components made
// from the public API, like the ones an application would write.

// page lays out one documentation page.
func page(title, lead string, body ...ui.Component) ui.Component {
	head := []ui.Component{
		ui.Heading(title).Level(1).Attr("data-testid", "page-title"),
		html.P(html.Text(lead)).Class("doc-lead"),
	}
	return ui.VBox(append(head, body...)...).Gap(20).Class("doc-page")
}

// section starts a part of a page with a level 2 heading.
func section(title string, body ...ui.Component) ui.Component {
	return ui.VBox(append([]ui.Component{ui.Heading(title).Level(2)}, body...)...).Gap(12)
}

// prose is a paragraph. Text between backticks is shown as code.
func prose(text string) ui.Component {
	return html.P(inline(text)...).Class("doc-prose")
}

func inline(text string) []core.Component {
	var parts []core.Component
	for i, piece := range strings.Split(text, "`") {
		switch {
		case piece == "":
		case i%2 == 1:
			parts = append(parts, html.Code(html.Text(piece)).Class("doc-inline"))
		default:
			parts = append(parts, html.Text(piece))
		}
	}
	return parts
}

// list is a bullet list; items use the same backtick convention as prose.
func list(items ...string) ui.Component {
	ul := html.Ul().Class("doc-list")
	for _, item := range items {
		ul.Add(html.Li(inline(item)...))
	}
	return ul
}

// code is a block of source code. It can be scrolled with the keyboard and
// copied with its button.
func code(src string) ui.Component {
	src = strings.Trim(src, "\n")
	return codeBox(html.Text(src), func() string { return src })
}

// example shows a live component above the code that produces it.
func example(live ui.Component, src string) ui.Component {
	return ui.VBox(
		ui.Box(live).Class("doc-demo").Attr("data-testid", "demo"),
		code(src),
	).Gap(8)
}

// pageLink is a link to another page of this site.
func pageLink(href string, children ...core.Component) *html.Element {
	return html.A(children...).Attr("href", dom.Href(href)).On("click", func(e dom.Event) {
		if e.Modified() {
			return // let the browser open a new tab or window
		}
		e.PreventDefault()
		navigate(href)
	})
}
