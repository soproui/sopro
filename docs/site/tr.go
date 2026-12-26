//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/i18n"
	"github.com/soproui/sopro/locale/es"
	"github.com/soproui/sopro/locale/ptbr"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

// The tutor is written in English, in its Go source, and that source is
// what the other languages are found by: the catalog of a language gives,
// for each English text, the same text in it. So a page is written once,
// with its examples and its code, and a text that was not translated yet
// is shown in English.
//
// docs/site/indexer reads the texts from the source (the ones given to
// page, section, prose, list, prop, tr, said and the others of this kit),
// and a test fails when a language lacks one of them.

// languageNames are the languages of the tutor as each one calls itself.
var languageNames = map[string]string{"en": "English", "es": "Español", "pt-BR": "Português"}

// locales are what the components say in each language.
var locales = map[string]*ui.Locale{"en": &ui.English, "es": &es.Locale, "pt-BR": &ptbr.Locale}

// textKey is the name of a text in the catalogs: eight hexadecimal digits
// made from the English text (FNV-1a, 32 bits). It has to stay the same as
// the function of the same name of the indexer, which writes the catalogs.
func textKey(text string) string {
	h := uint32(2166136261)
	for i := 0; i < len(text); i++ {
		h = (h ^ uint32(text[i])) * 16777619
	}
	const digits = "0123456789abcdef"
	var out [8]byte
	for i := 7; i >= 0; i-- {
		out[i] = digits[h&15]
		h >>= 4
	}
	return string(out[:])
}

// tr is a text of the tutor in the language in use, at the moment it is
// called. Use it for what is built again when the language changes; what
// stays on screen uses said.
func tr(text string) string {
	if i18n.Language().Get() == "en" {
		return text
	}
	if found, ok := i18n.Find(textKey(text)); ok {
		return found
	}
	return text
}

// tr0 marks a text of the tutor that is translated where it is shown, by
// said or tr: it is here for the indexer to find the text, and gives it
// back as it is.
func tr0(text string) string { return text }

// said is a text of the tutor that follows the language where it is:
// nothing around it is built again.
func said(text string) core.Component { return &saidEl{text} }

type saidEl struct{ text string }

// Mount implements core.Component.
//
//go:noinline
func (s *saidEl) Mount(ctx *core.Context) dom.Node {
	n := dom.TextNode(tr(s.text))
	first := true
	reactive.NewEffect(ctx.Scope(), func() {
		if first {
			first = false
			return
		}
		n.SetText(tr(s.text))
	}, i18n.Language())
	return n
}

// saidInline is a text of the tutor in which what is between backticks is
// shown as code. It follows the language: its pieces are made again, and
// nothing else.
func saidInline(text string) core.Component {
	return core.Switch(i18n.Language(), func(string) core.Component {
		return html.Span(inline(tr(text))...)
	})
}

// named gives an element an attribute that is a text of the tutor, such as
// its accessible name, and keeps it in the language in use. make builds
// the text from the translation, when there is more to it.
func named(el *html.Element, attr, text string, make func(string) string) core.Component {
	return core.Func(func(ctx *core.Context) core.Component {
		return el.BindAttr(attr, reactive.NewComputed(ctx.Scope(), func() string {
			if make != nil {
				return make(tr(text))
			}
			return tr(text)
		}, i18n.Language()))
	})
}

// button is a button whose label is a text of the tutor and follows the
// language.
func button(text string) *ui.ButtonEl {
	b := ui.Button("")
	b.Element().Add(said(text))
	return b
}

// note is a remark set apart from the text around it.
func note(v ui.Variant, text string) ui.Component {
	return ui.Alert(v, saidInline(text))
}
