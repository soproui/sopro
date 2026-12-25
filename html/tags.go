package html

import "github.com/soproui/sopro/core"

// The constructors below cover the common semantic elements. Unused ones are
// removed from the binary by the compiler. Use El for any other tag.

// Div returns a <div> element: a generic block container.
func Div(children ...core.Component) *Element { return El("div", children...) }

// Span returns a <span> element: a generic inline container.
func Span(children ...core.Component) *Element { return El("span", children...) }

// P returns a <p> element: a paragraph.
func P(children ...core.Component) *Element { return El("p", children...) }

// Main returns a <main> element: the main content landmark.
func Main(children ...core.Component) *Element { return El("main", children...) }

// Header returns a <header> element: a header landmark.
func Header(children ...core.Component) *Element { return El("header", children...) }

// Footer returns a <footer> element: a footer landmark.
func Footer(children ...core.Component) *Element { return El("footer", children...) }

// Nav returns a <nav> element: a navigation landmark.
func Nav(children ...core.Component) *Element { return El("nav", children...) }

// Section returns a <section> element: a document section.
func Section(children ...core.Component) *Element { return El("section", children...) }

// Article returns a <article> element: a self-contained article.
func Article(children ...core.Component) *Element { return El("article", children...) }

// Aside returns a <aside> element: complementary content.
func Aside(children ...core.Component) *Element { return El("aside", children...) }

// H1 returns a <h1> element: a level 1 heading.
func H1(children ...core.Component) *Element { return El("h1", children...) }

// H2 returns a <h2> element: a level 2 heading.
func H2(children ...core.Component) *Element { return El("h2", children...) }

// H3 returns a <h3> element: a level 3 heading.
func H3(children ...core.Component) *Element { return El("h3", children...) }

// H4 returns a <h4> element: a level 4 heading.
func H4(children ...core.Component) *Element { return El("h4", children...) }

// H5 returns a <h5> element: a level 5 heading.
func H5(children ...core.Component) *Element { return El("h5", children...) }

// H6 returns a <h6> element: a level 6 heading.
func H6(children ...core.Component) *Element { return El("h6", children...) }

// Ul returns a <ul> element: an unordered list.
func Ul(children ...core.Component) *Element { return El("ul", children...) }

// Ol returns a <ol> element: an ordered list.
func Ol(children ...core.Component) *Element { return El("ol", children...) }

// Li returns a <li> element: a list item.
func Li(children ...core.Component) *Element { return El("li", children...) }

// A returns a <a> element: a hyperlink.
func A(children ...core.Component) *Element { return El("a", children...) }

// Strong returns a <strong> element: strong importance.
func Strong(children ...core.Component) *Element { return El("strong", children...) }

// Em returns a <em> element: stress emphasis.
func Em(children ...core.Component) *Element { return El("em", children...) }

// Code returns a <code> element: a fragment of code.
func Code(children ...core.Component) *Element { return El("code", children...) }

// Pre returns a <pre> element: preformatted text.
func Pre(children ...core.Component) *Element { return El("pre", children...) }

// Form returns a <form> element: a form.
func Form(children ...core.Component) *Element { return El("form", children...) }

// Label returns a <label> element: a caption for a form control.
func Label(children ...core.Component) *Element { return El("label", children...) }

// Output returns a <output> element: the result of a user action.
func Output(children ...core.Component) *Element { return El("output", children...) }

// Table returns a <table> element: a table.
func Table(children ...core.Component) *Element { return El("table", children...) }

// Thead returns a <thead> element: a table head.
func Thead(children ...core.Component) *Element { return El("thead", children...) }

// Tbody returns a <tbody> element: a table body.
func Tbody(children ...core.Component) *Element { return El("tbody", children...) }

// Tr returns a <tr> element: a table row.
func Tr(children ...core.Component) *Element { return El("tr", children...) }

// Th returns a <th> element: a table header cell.
func Th(children ...core.Component) *Element { return El("th", children...) }

// Td returns a <td> element: a table data cell.
func Td(children ...core.Component) *Element { return El("td", children...) }

// Button returns a <button type="button"> element, which never submits a form
// by accident. Set the type attribute to "submit" when that is intended.
func Button(children ...core.Component) *Element {
	return El("button", children...).Attr("type", "button")
}

// Input returns an <input> element of the given type.
func Input(typ string) *Element { return El("input").Attr("type", typ) }

// Textarea returns a <textarea> element.
func Textarea() *Element { return El("textarea") }

// Img returns an <img> element. The alt text is required: pass "" only for
// purely decorative images.
func Img(src, alt string) *Element { return El("img").Attr("src", src).Attr("alt", alt) }
