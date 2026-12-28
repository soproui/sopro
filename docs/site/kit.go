//go:build js && wasm

package main

import (
	"strconv"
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

// The pieces the pages are written with. They are ordinary components made
// from the public API, like the ones an application would write.

// page lays out one documentation page: its title, what it is about, its
// sections, and beside them, where there is room, the list of the sections.
func page(title, lead string, body ...ui.Component) ui.Component {
	return pageOf([]core.Component{said(title)}, lead, body...)
}

// component lays out the page of a component. Its title is the name the
// component has in the code, the same in every language. Such a page has
// the same parts as every other, in the same order, and none that is empty:
//
//	section("Basic usage", example(...))      the least that works, with its imports
//	section("...", ...)                       variations and examples, each with its code
//	section("Properties and methods", api("Name NameEl", ...))
//	section("Events", events("NameEl", ...))  when it has any
//	section("Keyboard and accessibility", ...) when there is something to say
//	section("Related components", related("id", ...))
//
// The indexer refuses a page of the library that does not start with
// "Basic usage" or has these out of order.
func component(name, lead string, body ...ui.Component) ui.Component {
	return pageOf([]core.Component{html.Text(name)}, lead, body...)
}

// pageOf is page for a title that is more than one text.
func pageOf(title []core.Component, lead string, body ...ui.Component) ui.Component {
	head := []ui.Component{
		html.H1(title...).Class("sopro-heading").Attr("data-testid", "page-title"),
		html.P(said(lead)).Class("doc-lead"),
	}
	// A group of sections is put in the page as if they were written there.
	var flat []ui.Component
	for _, c := range body {
		if g, ok := c.(sectionGroup); ok {
			flat = append(flat, g...)
		} else {
			flat = append(flat, c)
		}
	}
	body = flat
	var sections []*sectionEl
	taken := map[string]bool{}
	for _, c := range body {
		if s, ok := c.(*sectionEl); ok {
			s.id = slug(s.title)
			for n := 2; taken[s.id]; n++ {
				s.id = slug(s.title) + "-" + strconv.Itoa(n)
			}
			taken[s.id] = true
			sections = append(sections, s)
		}
	}
	text := ui.VBox(append(head, body...)...).Gap(20).Class("doc-text")
	if len(sections) < 2 {
		return text
	}
	return html.Div(text, index(sections)).Class("doc-with-index")
}

// sectionEl is a part of a page under a level 2 heading.
type sectionEl struct {
	title, id string
	body      []ui.Component
}

// sectionGroup is several sections returned by one function.
type sectionGroup []ui.Component

// Mount implements core.Component.
//
//go:noinline
func (g sectionGroup) Mount(ctx *core.Context) dom.Node { return ui.VBox(g...).Gap(20).Mount(ctx) }

// sections puts several sections where one component is expected.
func sections(list ...ui.Component) ui.Component { return sectionGroup(list) }

// section starts a part of a page with a level 2 heading. A section put
// directly in a page gets an address of its own and a line in the index.
func section(title string, body ...ui.Component) ui.Component {
	return &sectionEl{title: title, body: body}
}

// Mount implements core.Component.
//
//go:noinline
func (s *sectionEl) Mount(ctx *core.Context) dom.Node {
	heading := html.H2(said(s.title)).Class("sopro-heading")
	var top ui.Component = heading
	if s.id != "" {
		// The address of a section comes from its title in English, so it
		// is the same in every language.
		heading.Attr("id", s.id)
		// In hash mode the "#" holds the address of the page, so a section
		// cannot have one.
		if !hashRoutes() {
			link := html.A(html.Text("#")).Class("doc-anchor").Attr("href", "#"+s.id)
			top = html.Div(heading, named(link, "aria-label", s.title, func(title string) string {
				return tr("Link to the section") + " " + title
			})).Class("doc-heading")
		}
	}
	return ui.VBox(append([]ui.Component{top}, s.body...)...).Gap(12).Mount(ctx)
}

// index lists the sections of a page. It is shown beside the page on a wide
// screen and stays in view while the page scrolls.
func index(sections []*sectionEl) ui.Component {
	list := html.Ul()
	for _, s := range sections {
		link := html.A(said(s.title)).Attr("href", "#"+s.id)
		if hashRoutes() {
			link = html.A(said(s.title)).Attr("href", dom.Href(dom.Path())).On("click", func(e dom.Event) {
				e.PreventDefault()
				if target, ok := dom.Query("#" + s.id); ok {
					target.ScrollIntoView()
				}
			})
		}
		list.Add(html.Li(link))
	}
	return named(html.Nav(html.P(said("On this page")).Class("doc-index-title"), list).
		Class("doc-index").Attr("data-testid", "index"), "aria-label", "On this page", nil)
}

// hashRoutes reports whether the tutor was built with -routes hash.
func hashRoutes() bool { return strings.HasPrefix(dom.Href("/"), "#") }

// slug turns a title into what can be the address of a section: lower case
// letters and digits, with a hyphen for anything else.
func slug(title string) string {
	var b strings.Builder
	gap := false
	for _, c := range strings.ToLower(title) {
		if c >= 'a' && c <= 'z' || c >= '0' && c <= '9' {
			if gap && b.Len() > 0 {
				b.WriteByte('-')
			}
			gap = false
			b.WriteRune(c)
		} else {
			gap = true
		}
	}
	if b.Len() == 0 {
		return "section"
	}
	return b.String()
}

// prose is a paragraph. Text between backticks is shown as code.
func prose(text string) ui.Component {
	return html.P(saidInline(text)).Class("doc-prose")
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
		ul.Add(html.Li(saidInline(item)))
	}
	return ul
}

// code is a block of source code, shown as an editor would: on a dark
// background, with the words colored by what they are. Its language is
// told from the code itself; codeIn says it, when the guess would be wrong.
func code(src string) ui.Component {
	return codeIn(highlight.Detect(src), src)
}

// codeIn is a block of code in a language of package highlight.
func codeIn(lang, src string) ui.Component {
	src = strings.Trim(src, "\n")
	return codeBox(lang, languageName(lang), colored(lang, src), func() string { return src })
}

// codeFile is a block of code that is the content of a file: its name is
// shown above it, and says what language it is.
func codeFile(name, src string) ui.Component {
	lang := highlight.Text
	switch name[strings.LastIndexByte(name, '.')+1:] {
	case "go":
		lang = highlight.Go
	case "json":
		lang = highlight.JSON
	case "html":
		lang = highlight.HTML
	case "css":
		lang = highlight.CSS
	case "js":
		lang = highlight.JS
	case "sql":
		lang = highlight.SQL
	case "sh":
		lang = highlight.Shell
	}
	src = strings.Trim(src, "\n")
	return codeBox(lang, name, colored(lang, src), func() string { return src })
}

// languageName is what the header of a block of code says.
func languageName(lang string) string {
	switch lang {
	case highlight.Go:
		return "Go"
	case highlight.JSON:
		return "JSON"
	case highlight.HTML:
		return "HTML"
	case highlight.CSS:
		return "CSS"
	case highlight.Shell:
		return "Terminal"
	case highlight.SQL:
		return "SQL"
	case highlight.JS:
		return "JavaScript"
	}
	return "Text"
}

// tokenClass is the class of each kind of token; a plain one has none.
var tokenClass = [...]string{
	highlight.Keyword: "tk-k", highlight.String: "tk-s", highlight.Comment: "tk-c", highlight.Number: "tk-n",
	highlight.Type: "tk-t", highlight.Func: "tk-f", highlight.Punct: "tk-p",
}

// colored is source code as text, each word in a span of its kind. The
// source is only ever put in text nodes: nothing in it is taken as markup.
func colored(lang, src string) core.Component {
	out := html.Span()
	for _, t := range highlight.Tokens(lang, src) {
		if t.Kind == highlight.Plain {
			out.Add(html.Text(t.Text))
		} else {
			out.Add(html.Span(html.Text(t.Text)).Class(tokenClass[t.Kind]))
		}
	}
	return out
}

// example shows a live component and, under it, a bar that opens the code
// that produces it and copies that code. The code is in the page from the
// start, so that it is found and copied without being opened.
func example(live ui.Component, src string) ui.Component {
	src = strings.Trim(src, "\n")
	lang := highlight.Detect(src)
	open := reactive.NewSignal(false)
	copied := reactive.NewSignal(false)
	box := html.Pre(html.Code(colored(lang, src))).Class("doc-code").
		Attr("tabindex", "0").Attr("role", "region").Attr("data-lang", lang)
	label := languageName(lang)
	return html.Div(
		ui.Box(live).Class("doc-demo").Attr("data-testid", "demo"),
		core.Switch(i18n.Language(), func(string) core.Component {
			return html.Div(
				core.Switch(open, func(is bool) core.Component {
					text := tr("View code")
					if is {
						text = tr("Hide code")
					}
					b := ui.Button(text).Size(ui.Small).Variant(ui.Ghost).Icon(icons.Code()).Class("doc-example-toggle").
						OnClick(func() { open.Set(!is) })
					if is {
						return b.Attr("aria-expanded", "true")
					}
					return b.Attr("aria-expanded", "false")
				}),
				ui.Button(tr("Copy")).Size(ui.Small).Variant(ui.Ghost).Class("doc-copy").Label(tr("Copy the code")).
					Icon(core.If(copied, icons.Check(), icons.Copy())).
					OnClick(func() {
						dom.CopyText(src, func(ok bool) {
							if !ok {
								toasts.Error(tr("The browser did not allow copying"))
								return
							}
							toasts.Success(tr("Code copied"))
							copied.Set(true)
							dom.SetTimeout(2000, func() { copied.Set(false) })
						})
					}),
			).Class("doc-example-bar")
		}),
		html.Div(named(box, "aria-label", "code", func(word string) string { return label + ": " + word })).
			Class("doc-example-code").BindAttrWhen("hidden", "", reactive.NewComputed(nil, func() bool { return !open.Get() }, open)),
	).Class("doc-example")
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
