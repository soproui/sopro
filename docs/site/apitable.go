//go:build js && wasm

package main

import (
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/ui"
)

// The tables of a page of a component. What they list is not written in
// the page: api_gen.go holds, for each function and type a page names, the
// signatures and the comments read from the code (see indexer/api.go), so
// a table cannot say what the code does not.

// member is one function or method: its name, how it is called, the first
// sentence of its comment, and whether it takes what is called when
// something happens.
type member struct {
	name, sig, doc string
	event          bool
}

// apiEntry is a function, or a type with its methods and the types it
// embeds.
type apiEntry struct {
	function bool
	members  []member
	embeds   []string
}

// apiEl is a table of functions and methods, or of events.
type apiEl struct {
	events   bool
	names    []string
	worded   map[string]string
	extra    []prop
	defaults map[string]string
}

// api is the table of the properties and methods of what names lists,
// separated by spaces: constructors and types of packages ui and ui/admin.
// A line given here, by the name of a member, words it in place of the
// comment of the code; a line of no member is added at the end.
func api(names string, rows ...prop) *apiEl {
	return newAPI(false, names, rows)
}

// events is the table of the methods of the types in names that take what
// is called when something happens.
func events(names string, rows ...prop) *apiEl {
	return newAPI(true, names, rows)
}

func newAPI(events bool, names string, rows []prop) *apiEl {
	a := &apiEl{events: events, names: strings.Fields(names), worded: map[string]string{}, defaults: map[string]string{}}
	for _, r := range rows {
		a.worded[leading(r.name)] = r.desc
	}
	a.extra = rows
	return a
}

// Defaults says what members are when they are not called, in pairs of a
// name and its value as code.
func (a *apiEl) Defaults(pairs ...string) *apiEl {
	for i := 0; i+1 < len(pairs); i += 2 {
		a.defaults[pairs[i]] = pairs[i+1]
	}
	return a
}

// leading is the identifier the name of a line starts with: Variant, of
// "Variant(v)".
func leading(name string) string {
	for i, r := range name {
		if !(r == '_' || r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z') {
			return name[:i]
		}
	}
	return name
}

// inlineEmbeds is how many methods an embedded type may have for them to be
// listed with the ones of the type that embeds it. It is the same number as
// in the indexer.
const inlineEmbeds = 8

// rows is the lines of the table and the larger types whose methods the
// documented ones have too.
func (a *apiEl) rows() (out []member, also []string) {
	seen := map[string]bool{}
	// owner is the type a table is of, while its lines are gathered: what
	// it embeds returns it, written S in the code (fieldBase[S], adorn[S]).
	owner := ""
	var methods func(name string, top bool)
	methods = func(name string, top bool) {
		if top {
			owner = name
		}
		e, ok := apiOf[name]
		if !ok {
			panic("site: api_gen.go has no " + name + ": run go run ./docs/site/indexer")
		}
		if !top && len(e.members) > inlineEmbeds {
			if !a.events {
				also = append(also, name)
			}
			return
		}
		for _, m := range e.members {
			if m.event == a.events && !seen[m.name] {
				seen[m.name] = true
				if !top && strings.HasSuffix(m.sig, ") S") {
					m.sig = m.sig[:len(m.sig)-1] + "*" + owner
				}
				out = append(out, m)
			}
		}
		for _, inner := range e.embeds {
			methods(inner, false)
		}
	}
	for _, name := range a.names {
		if e, ok := apiOf[name]; ok && e.function {
			if !a.events {
				out = append(out, e.members[0])
			}
			continue
		}
		methods(name, true)
	}
	return out, also
}

// Mount is kept small on purpose. It is one of the cases of the call every
// element makes to mount its children, so what it keeps on the stack is
// kept at every level of a deep page: the table is built somewhere else.
//
//go:noinline
func (a *apiEl) Mount(ctx *core.Context) dom.Node {
	return a.table().Mount(ctx)
}

// table builds the table.
//
//go:noinline
func (a *apiEl) table() *html.Element {
	rows, also := a.rows()
	if len(rows) == 0 {
		panic("site: a table of " + strings.Join(a.names, " ") + " would be empty")
	}
	withDefaults := len(a.defaults) > 0
	head := html.Tr(html.Th(said("Name")).Attr("scope", "col"), html.Th(said("Signature")).Attr("scope", "col"))
	caption := "Properties and methods"
	if a.events {
		head = html.Tr(html.Th(said("Event")).Attr("scope", "col"), html.Th(said("Signature")).Attr("scope", "col"))
		caption = "Events"
	}
	if withDefaults {
		head.Add(html.Th(said("Default")).Attr("scope", "col"))
	}
	if a.events {
		head.Add(html.Th(said("When it is called")).Attr("scope", "col"))
	} else {
		head.Add(html.Th(said("Description")).Attr("scope", "col"))
	}
	body := html.Tbody()
	used := map[string]bool{}
	for _, m := range rows {
		used[m.name] = true
		desc := m.doc
		if words, ok := a.worded[m.name]; ok {
			desc = words
		}
		row := html.Tr(
			html.Th(html.Code(html.Text(m.name)).Class("doc-inline")).Attr("scope", "row"),
			html.Td(html.Code(html.Text(m.sig)).Class("doc-sig")),
		)
		if withDefaults {
			cell := html.Td()
			if v := a.defaults[m.name]; v != "" {
				cell.Add(html.Code(html.Text(v)).Class("doc-inline"))
			} else {
				cell.Add(html.Text("—"))
			}
			row.Add(cell)
		}
		body.Add(row.Add(html.Td(saidInline(desc))))
	}
	// What the page words that is of no member: a combination, a rule.
	for _, r := range a.extra {
		if used[leading(r.name)] {
			continue
		}
		row := html.Tr(html.Th(html.Code(html.Text(r.name)).Class("doc-inline")).Attr("scope", "row"), html.Td(html.Text("—")))
		if withDefaults {
			row.Add(html.Td(html.Text("—")))
		}
		body.Add(row.Add(html.Td(saidInline(r.desc))))
	}
	out := html.Div(html.Div(html.Table(
		html.El("caption", said(caption)).Class("sopro-sr-only"),
		html.Thead(head), body,
	).Class("sopro-table", "doc-props", "doc-api")).Class("sopro-table-wrap")).Class("doc-api-box").Attr("data-testid", "api")
	if a.events {
		out.Attr("data-testid", "events")
	}
	for _, name := range also {
		names := html.Span()
		for i, m := range apiOf[name].members {
			if i > 0 {
				names.Add(html.Text(", "))
			}
			names.Add(html.Code(html.Text(m.name)).Class("doc-inline"))
		}
		out.Add(html.P(said("It also has the methods of"), html.Text(" "), html.Code(html.Text(name)).Class("doc-inline"),
			html.Text(": "), names, html.Text(".")).Class("doc-muted"))
	}
	return out
}

// related is the links to the pages of components used with this one, by
// the identifiers of the catalog.
func related(ids ...string) ui.Component {
	return cards(byID(ids...))
}
