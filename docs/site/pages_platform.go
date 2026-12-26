//go:build js && wasm

package main

import (
	"strconv"
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/network"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/storage"
	"github.com/soproui/sopro/ui"
)

// badge is a badge whose text is one of the tutor.
func badge(v ui.Variant, text string) core.Component {
	return html.Span(said(text)).Class("sopro-badge", "sopro-badge--"+string(v))
}

// watched is a line of the network demo: an address, what is known of it
// and the button that asks again.
func watched(sc *reactive.Scope, id, label, url string) ui.Component {
	service := network.Watch(sc, url)
	asked := reactive.NewSignal(0)
	return ui.HBox(
		html.Span(said(label)).Class("doc-platform-label"),
		html.Div(core.Switch(service.State(), func(s network.State) core.Component {
			switch s {
			case network.Reachable:
				return badge(ui.Success, tr0("It answers"))
			case network.Unreachable:
				return badge(ui.Danger, tr0("No answer"))
			}
			return badge(ui.Info, tr0("Asking"))
		})).Attr("data-testid", id).BindAttr("data-asked", reactive.NewComputed(sc, func() string {
			return strconv.Itoa(asked.Get())
		}, asked)),
		button("Ask now").Size(ui.Small).Attr("data-testid", id+"-ask").OnClick(func() {
			asked.Set(asked.Get() + 1)
			service.Check()
		}),
	).Gap(10).Align(ui.AlignCenter).Wrap()
}

func networkPage() ui.Component {
	return page("Network",
		"Whether there is a network, as a value the interface follows, and whether a server answers, asked only when it matters.",
		section("Is there a network",
			example(
				core.Func(func(ctx *core.Context) ui.Component {
					return ui.Box(core.If(network.Online(),
						badge(ui.Success, tr0("The browser has a network")),
						badge(ui.Warning, tr0("The browser has no network")),
					)).Attr("data-testid", "net-online")
				}),
				`core.If(network.Online(),
    ui.Badge("The browser has a network").Variant(ui.Success),
    ui.Badge("The browser has no network").Variant(ui.Warning),
)`),
			prose("`network.Online()` is a reactive value that follows the browser. Turn the network of the machine off and the line above changes; nothing was asked of any server to know it."),
			note(ui.Warning, "The browser only knows when the machine has no network at all. With one, the way out may be closed and the server may be down, and `Online` still reads true. Never take it as a promise that the next request will arrive."),
		),
		section("Does the server answer",
			example(
				core.Func(func(ctx *core.Context) ui.Component {
					return ui.VBox(
						watched(ctx.Scope(), "net-up", tr0("A file of this site"), dom.Href("/static/logo.png")),
						watched(ctx.Scope(), "net-down", tr0("An address that is not there"), dom.Href("/static/nothing-here.json")),
					).Gap(10)
				}),
				`api := network.Watch(ctx.Scope(), "/api/health")

core.Switch(api.State(), func(s network.State) core.Component {
    switch s {
    case network.Reachable:
        return ui.Badge("It answers").Variant(ui.Success)
    case network.Unreachable:
        return ui.Badge("No answer").Variant(ui.Danger)
    }
    return ui.Badge("Asking") // network.Unknown, before the first answer
})

ui.Button("Ask now").OnClick(api.Check)`),
			prose("`network.Watch` asks one address with a `GET` that no cache answers, and keeps what it found. An answer with a status from 200 to 299 is `Reachable`; another status, no answer within the time allowed or no network is `Unreachable`."),
			list(
				"It asks once at the start, and again each time the browser finds a network after losing it.",
				"Nothing is asked on a schedule unless one is given: `Every(time.Minute)`. The schedule rests while the page is out of sight or the browser has no network.",
				"`Timeout(d)` is how long a check may take, five seconds unless set. `Check()` asks now.",
				"It stops with the scope it was given, and lets go of the check on its way.",
			),
			code(`
api := network.Watch(ctx.Scope(), "/api/health").
    Every(time.Minute).
    Timeout(3 * time.Second)`),
			prose("Give it an address that costs the server little and says the API is up. The answer is about that moment: a request made right after can still fail, and has to be handled as any request is."),
		),
		section("Saying it without getting in the way",
			prose("An application that is offline is better served by a quiet sign than by a screen that blocks: what is on the page can still be read. Show the sign where it does not cover the work, keep what was typed, and let the user try again."),
			code(`
core.If(network.Online(), nil,
    ui.Alert(ui.Warning, html.Text("You are offline. What you see may be out of date.")))`),
			prose("For requests that fail when the network comes and goes, see `Retry` in Data and JSON: the client can send again what is safe to repeat."),
		),
	)
}

const demoSpace = "sopro-docs-demo"

// keptField is a field whose text is kept in a box.
func keptField(sc *reactive.Scope, id, label string, box *storage.Box) ui.Component {
	text := reactive.NewSignal("")
	storage.Keep(sc, box, "note", text)
	return html.Label(
		html.Span(said(label)).Class("doc-platform-label"),
		html.Input("text").Class("sopro-input").Attr("data-testid", id).
			BindProp("value", text).
			On("input", func(e dom.Event) { text.Set(e.Value()) }),
	).Class("doc-platform-field")
}

// notesDemo is a list of notes kept in a database.
func notesDemo() ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		db := storage.Open(demoSpace)
		ctx.OnCleanup(db.Close)
		notes := reactive.NewSignalFunc([][2]string(nil), func(a, b [][2]string) bool { return false })
		// shown counts the times the notes were read: what the list follows.
		shown := reactive.NewSignal(0)
		failure := reactive.NewSignal("")
		gone := false
		ctx.OnCleanup(func() { gone = true })
		told := func(err error) bool {
			if err != nil && !gone {
				failure.Set(err.Error())
			}
			return err != nil || gone
		}
		// load reads the keys and then each note, one after the other.
		load := func() {
			db.Keys("note/", func(keys []string, err error) {
				if told(err) {
					return
				}
				var all [][2]string
				var next func(i int)
				next = func(i int) {
					if i == len(keys) {
						notes.Set(all)
						shown.Set(shown.Get() + 1)
						return
					}
					db.Get(keys[i], func(v string, _ bool, err error) {
						if told(err) {
							return
						}
						all = append(all, [2]string{keys[i], v})
						next(i + 1)
					})
				}
				next(0)
			})
		}
		load()
		text := reactive.NewSignal("")
		add := func() {
			if text.Get() == "" {
				return
			}
			// A number after the last one, written so that keys sort in the
			// order of writing.
			last := 0
			if all := notes.Get(); len(all) > 0 {
				last, _ = strconv.Atoi(strings.TrimPrefix(all[len(all)-1][0], "note/"))
			}
			number := strconv.Itoa(last + 1)
			key := "note/" + strings.Repeat("0", 8-len(number)) + number
			db.Set(key, text.Get(), func(err error) {
				if !told(err) {
					text.Set("")
					load()
				}
			})
		}
		return ui.VBox(
			html.Form(
				html.Input("text").Class("sopro-input").Attr("data-testid", "store-db-input").
					Attr("aria-label", tr("A note")).BindProp("value", text).
					On("input", func(e dom.Event) { text.Set(e.Value()) }),
				button("Keep").Size(ui.Small).Attr("type", "submit").Attr("data-testid", "store-db-add"),
				button("Forget all").Size(ui.Small).Attr("type", "button").Attr("data-testid", "store-db-clear").OnClick(func() {
					db.Clear(func(err error) {
						if !told(err) {
							load()
						}
					})
				}),
			).Class("doc-platform-form").On("submit", func(e dom.Event) {
				e.PreventDefault()
				add()
			}),
			core.Switch[string](failure, func(message string) core.Component {
				if message == "" {
					return nil
				}
				return ui.Alert(ui.Danger, html.Text(message))
			}),
			core.Switch[int](shown, func(int) core.Component {
				list := html.Ul().Class("doc-platform-notes").Attr("data-testid", "store-db-list")
				for _, note := range notes.Get() {
					list.Add(html.Li(html.Text(note[1])))
				}
				if len(notes.Get()) == 0 {
					list.Add(html.Li(said("Nothing kept yet.")).Class("doc-muted"))
				}
				return list
			}),
		).Gap(10)
	})
}

func storagePage() ui.Component {
	return page("Storage",
		"What the application wants to find again: a preference, a filter, a draft. A box answers at once and holds little; a database holds a lot and answers later.",
		section("A box",
			example(
				core.Func(func(ctx *core.Context) ui.Component {
					return ui.VBox(
						keptField(ctx.Scope(), "store-local", tr0("Kept for every tab, until it is cleared"), storage.Local(demoSpace)),
						keptField(ctx.Scope(), "store-session", tr0("Kept for this tab, until it is closed"), storage.Session(demoSpace)),
						html.P(said("Type in both and reload the page. Then open the page in another tab: only the first one is there.")).Class("doc-muted"),
					).Gap(10)
				}),
				`prefs := storage.Local("billing") // or storage.Session, or storage.Memory()

note := reactive.NewSignal("")
storage.Keep(ctx.Scope(), prefs, "note", note) // starts with what is stored, stores what it becomes`),
			code(`
prefs.Set("density", "compact") // an error when the browser has no room, or refuses
density, found := prefs.Get("density")
prefs.Delete("density")
prefs.Keys()  // of this namespace
prefs.Clear() // this namespace, and nothing of the others`),
			list(
				"`storage.Local(namespace)` is `localStorage`: it stays until it is cleared and every tab of the origin sees it.",
				"`storage.Session(namespace)` is `sessionStorage`: it belongs to one tab and ends with it.",
				"`storage.Memory()` lives in the page and is gone with it: for tests, and for where nothing should be left behind.",
				"The namespace keeps the keys of one application, or of a part of it, apart from the others on the same origin.",
				"`Set` fails with `storage.ErrFull` or `storage.ErrUnavailable`, and what was under the key is still there. A browser that refuses to store reads as an empty box.",
			),
			note(ui.Danger, "Every script of the origin, and whoever uses the machine, reads what is kept here. Never keep passwords, tokens or anything the user would not leave on a note beside the screen."),
		),
		section("Values with a shape",
			prose("`storage.Write` keeps as JSON a value that has the methods of the codec (see Data and JSON), and `storage.Read` brings it back:"),
			code(`
//sopro:json
type Filter struct {
    Search string
    Page   int
}

storage.Write(box, "filter", Filter{"ana", 3})
filter, found := storage.Read[Filter](box, "filter") // false when absent or not what is expected`),
		),
		section("When the layout changes",
			prose("A release that keeps things differently has to deal with what the one before left behind. `Migrate` says which layout the code expects and runs once on each box that holds an older one:"),
			code(`
prefs.Migrate(2, func(from int) { // from is 0 for a box that never had a version
    if v, found := prefs.Get("dense"); found { // layout 1 kept a yes or no
        if v == "true" {
            prefs.Set("density", "compact")
        }
        prefs.Delete("dense")
    }
})`),
			prose("The version is kept beside the namespace, not among its keys, and `Clear` does not touch it. A box that holds a newer layout than the code expects is left alone."),
		),
		section("A database",
			example(notesDemo(), `drafts := storage.Open("billing-drafts") // IndexedDB; opened by the first thing asked

drafts.Set("note/"+id, text, func(err error) { /* kept, or why not */ })

drafts.Keys("note/", func(keys []string, err error) { /* in order */ })
drafts.Get(key, func(text string, found bool, err error) { /* ... */ })

drafts.Clear(nil) // the callback may be nil when the answer does not matter`),
			prose("`storage.Open(name)` is a store of texts under keys in IndexedDB. It holds far more than a box, as much as the browser grants the origin, and nothing in it makes the page wait: every method returns at once and answers through its callback."),
			list(
				"The name is the namespace: one database for each application, or part of one.",
				"Keys written as paths, `invoice/31`, make each kind of thing a prefix that `Keys` lists in order.",
				"`SetAll` keeps several pairs in one transaction: all of them or, when it fails, none.",
				"`Migrate(version, change)` is for the line right after `Open`. `change` receives the database, the version it holds and a function to call when done; what the application asks meanwhile waits.",
				"`Close` lets go of the database; the next thing asked opens it again.",
				"An error is `storage.ErrFull` when there is no room, `storage.ErrUnavailable` when the browser refuses to open it, and otherwise what the browser said.",
			),
			note(ui.Info, "The browser may clear what an origin stored when the machine runs short of room, and the user may clear it at any time. Keep here what can be fetched or written again; what must not be lost belongs on the server."),
		),
		section("Which one",
			list(
				"A preference, the state of a screen, something small read while the page is built: a box.",
				"Drafts, lists, documents, anything that grows: a database. A box makes the page wait while it reads and writes, and browsers give it about five megabytes.",
				"Something that must not outlive the tab, as a step of a task in progress: `storage.Session`.",
			),
			prose("Object stores with indexes and cursors, files in the origin's private file system and SQLite are not part of this release."),
		),
	)
}
