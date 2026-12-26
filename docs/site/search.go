//go:build js && wasm

package main

import (
	"strings"
	"unicode/utf8"

	"github.com/soproui/sopro/client"
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/i18n"
	"github.com/soproui/sopro/json"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

// The search of the whole tutor. It is a command palette whose results come
// from an index: a file for each language, written from the source of the
// pages and from the translations by docs/site/indexer, asked for when the
// search is first opened in that language. Until it arrives, and if it
// never does, the pages of the catalog are searched.

// The kinds of item of the index, as the indexer writes them.
const (
	kindPage    = "p"
	kindSection = "s"
	kindAPI     = "a"
)

// found is one thing the search finds.
type found struct {
	kind, path, anchor string
	title, where, text string
	// What is compared with what was typed: without case or accents.
	foldTitle, foldWhere, foldText string
}

func newFound(kind, path, anchor, title, where, text string) found {
	return found{kind, path, anchor, title, where, text, ui.Fold(title), ui.Fold(where), ui.Fold(text)}
}

// searchIndex is the index as the file holds it: a list of lists of six
// texts.
type searchIndex []found

// DecodeJSON implements json.Unmarshaler.
func (x *searchIndex) DecodeJSON(d *json.Decoder) {
	d.Array(func() {
		f := json.Slice(d, func(d *json.Decoder) string { return d.String() })
		if len(f) == 6 {
			*x = append(*x, newFound(f[0], f[1], f[2], f[3], f[4], f[5]))
		}
	})
}

var (
	searching = reactive.NewSignal(false)
	// indexed counts the times what is searched changed.
	indexed  = reactive.NewSignal(0)
	searched []found
	// searchedIn is the language of what is searched.
	searchedIn string
)

// openSearch shows the search, asking for the index the first time.
func openSearch() {
	if lang := i18n.Language().Get(); searchedIn != lang {
		searchedIn, searched = lang, nil
		for _, p := range catalog {
			for _, e := range p.entries {
				searched = append(searched, newFound(kindPage, e.path, "", tr(e.title), tr(p.title), tr(e.summary)))
			}
		}
		client.Get(client.New(""), dom.Href("/static/search/"+lang+".json"), func(x searchIndex, err error) {
			if err == nil && len(x) > 0 && searchedIn == lang {
				searched = x
				indexed.Set(indexed.Get() + 1)
			}
		})
	}
	searching.Set(true)
}

// search is what the shell of the tutor holds: the palette and its keys.
func search() ui.Component {
	return html.Div(
		// The palette takes its name when it is created.
		core.Switch(i18n.Language(), func(string) core.Component {
			return ui.CommandPalette(searching, tr("Search the documentation")).Source(find, indexed)
		}),
		ui.Shortcut("mod+k", openSearch),
	).Attr("data-testid", "search")
}

// searchButton opens the search and says its keys. It is made again with
// the bar it is in, when the language changes.
func searchButton() ui.Component {
	return html.Button(
		icons.Search(),
		html.Span(html.Text(tr("Search"))).Class("doc-search-text"),
		html.El("kbd", html.Text(ui.ShortcutLabel("mod+k"))).Class("doc-search-keys"),
	).Class("doc-search").Attr("type", "button").Attr("aria-label", tr("Search the documentation")).
		Attr("data-testid", "search-open").OnClick(openSearch)
}

// searchMax is how many results are shown.
const searchMax = 30

// find returns what the search shows for what was typed: the best matches,
// those of a kind together.
func find(query string) []ui.Command {
	words := strings.Fields(ui.Fold(query))
	if len(words) == 0 {
		// Nothing typed: where a reader starts.
		var out []ui.Command
		for i := range searched {
			f := &searched[i]
			if f.kind == kindPage && (f.path == "/" || f.path == "/tutorial" || strings.HasPrefix(f.path, "/learn/")) {
				out = append(out, command(f, nil))
			}
		}
		return out
	}
	whole := strings.Join(words, " ")
	type hit struct {
		at, score int
	}
	var hits []hit
	for i := range searched {
		if score := match(&searched[i], words, whole); score > 0 {
			hits = append(hits, hit{i, score})
		}
	}
	// The best first, those of the same score in the order of the tutor.
	// Sorted by hand: package sort would bring reflection into the binary.
	for i := 1; i < len(hits); i++ {
		for j := i; j > 0 && hits[j].score > hits[j-1].score; j-- {
			hits[j], hits[j-1] = hits[j-1], hits[j]
		}
	}
	if len(hits) > searchMax {
		hits = hits[:searchMax]
	}
	// The kinds in the order of their best match, each with its matches in
	// the order of theirs.
	var out []ui.Command
	done := ""
	for _, first := range hits {
		kind := searched[first.at].kind
		if strings.Contains(done, kind) {
			continue
		}
		done += kind
		for _, h := range hits {
			if searched[h.at].kind == kind {
				out = append(out, command(&searched[h.at], words))
			}
		}
	}
	return out
}

// match says how well an item answers the words typed: 0 when one of them
// is nowhere in it, more when they are in what it is called than in what is
// written about it.
func match(f *found, words []string, whole string) int {
	score := 0
	for _, w := range words {
		switch at := strings.Index(f.foldTitle, w); {
		case at == 0:
			score += 30
		case at > 0 && !letter(f.foldTitle[at-1]):
			score += 24
		case at > 0:
			score += 16
		case strings.Contains(f.foldWhere, w):
			score += 4
		case strings.Contains(f.foldText, w):
			score += 2
		default:
			return 0
		}
	}
	if f.foldTitle == whole {
		score += 40
	}
	switch f.kind {
	case kindPage:
		score += 6
	case kindAPI:
		score += 2
	}
	return score
}

func letter(c byte) bool { return c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c >= 0x80 }

// command is a result as the palette shows it.
func command(f *found, words []string) ui.Command {
	c := ui.Command{Label: f.title, Run: func() { goTo(f.path, f.anchor) }}
	switch f.kind {
	case kindPage:
		c.Group, c.Icon, c.Detail = tr("Pages"), icons.File(), excerpt(f.text, nil)
	case kindSection:
		c.Group, c.Icon, c.Detail = tr("Sections"), icons.ChevronRight(), f.where
		if text := excerpt(f.text, words); text != "" && !inTitle(f, words) {
			c.Detail += " — " + text
		}
	default:
		c.Group, c.Icon, c.Detail = tr("Functions, methods and options"), icons.Code(), f.where
		if text := excerpt(f.text, words); text != "" {
			c.Detail += " — " + text
		}
	}
	return c
}

// inTitle reports whether every word is in what the item is called.
func inTitle(f *found, words []string) bool {
	for _, w := range words {
		if !strings.Contains(f.foldTitle, w) {
			return false
		}
	}
	return true
}

// excerptSize is about how many bytes of a text are shown under a result.
const excerptSize = 120

// excerpt is a piece of a text around the first of the words found in it,
// or its beginning.
func excerpt(text string, words []string) string {
	start := 0
	for _, w := range words {
		if at := indexFold(text, w); at >= 0 {
			start = at
			break
		}
	}
	// Start a few words before the match, at the beginning of a word.
	if start > 40 {
		start -= 40
		for start < len(text) && text[start] != ' ' {
			start++
		}
		start++
	} else {
		start = 0
	}
	if start >= len(text) {
		start = 0
	}
	end := len(text)
	if end-start > excerptSize {
		end = start + excerptSize
		for end > start && text[end] != ' ' {
			end--
		}
		if end == start { // one long word
			end = start + excerptSize
			for !utf8.RuneStart(text[end]) {
				end--
			}
		}
	}
	out := text[start:end]
	if start > 0 {
		out = "… " + out
	}
	if end < len(text) {
		out += " …"
	}
	return out
}

// indexFold is where in text a word, already folded, begins, or -1.
func indexFold(text, word string) int {
	for i := 0; i < len(text); i++ {
		if !utf8.RuneStart(text[i]) {
			continue
		}
		end := min(i+2*len(word), len(text))
		for end < len(text) && !utf8.RuneStart(text[end]) {
			end++
		}
		if strings.HasPrefix(ui.Fold(text[i:end]), word) {
			return i
		}
	}
	return -1
}

// goTo opens a page and, when the result is in a section with an address,
// scrolls to it once the page is there.
func goTo(path, anchor string) {
	navigate(path)
	if anchor == "" {
		return
	}
	dom.SetTimeout(0, func() {
		if target, ok := dom.Query("#" + anchor); ok {
			target.ScrollIntoView()
		}
	})
}
