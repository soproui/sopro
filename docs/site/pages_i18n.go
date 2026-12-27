//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/i18n"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func translationsPage() ui.Component {
	// The texts of the example are a namespace: a file of its own for each
	// language, asked for when this page is first opened.
	ready := reactive.NewSignal(false)
	i18n.Need("demo", func(error) { ready.Set(true) })
	count := reactive.NewSignal(2)

	basket := core.Func(func(*core.Context) core.Component {
		return ui.VBox(
			core.Switch(i18n.Language(), func(current string) ui.Component {
				var buttons []ui.Component
				for _, lang := range i18n.Languages() {
					b := ui.Button(languageNames[lang]).Attr("lang", lang).OnClick(func() { i18n.Set(lang, nil) })
					if lang == current {
						b.Variant(ui.Primary).Attr("aria-pressed", "true")
					} else {
						b.Attr("aria-pressed", "false")
					}
					buttons = append(buttons, b)
				}
				return ui.HBox(buttons...).Gap(8).Wrap().Attr("role", "group").
					Attr("aria-label", tr("Language")).Attr("data-testid", "i18n-languages")
			}),
			ui.Card(
				html.H3(i18n.Text("demo:title")).Class("sopro-heading"),
				html.P(i18n.Text("demo:welcome", i18n.Args{"name": "Ana"})).Attr("data-testid", "i18n-welcome"),
				html.P(core.Switch(count, func(n int) ui.Component {
					return i18n.Text("demo:items", i18n.Args{"count": n})
				})).Attr("data-testid", "i18n-items"),
				// The label of a button is a text given when it is created:
				// the two are created again at each change of language. What
				// they count is outside, and stays.
				core.Switch(i18n.Language(), func(string) ui.Component {
					return ui.HBox(
						ui.Button(i18n.T("demo:actions.add")).Variant(ui.Primary).
							Attr("data-testid", "i18n-add").OnClick(func() { count.Set(count.Get() + 1) }),
						ui.Button(i18n.T("demo:actions.empty")).
							Attr("data-testid", "i18n-empty").OnClick(func() { count.Set(0) }),
					).Gap(8).Wrap()
				}),
				html.P(i18n.Text("demo:note")).Class("doc-muted").Attr("data-testid", "i18n-note"),
			),
		).Gap(12).Attr("data-testid", "i18n-demo")
	})

	return page("Translations",
		"The texts of an application in more than one language: a file for each, loaded when asked for, and a change of language that the screen follows.",
		section("A catalog for each language",
			prose("The texts of a language are a catalog: a JSON file of keys and texts, in the directory `static` of the application. A key may be inside a group, and is then written with a dot: `actions.save`."),
			codeFile("static/i18n/pt-BR.json", `
{
  "actions": {"save": "Salvar", "cancel": "Cancelar"},
  "app":     {"welcome": "Bem-vindo, {name}"},
  "cart":    {"items": {"one": "{count} item", "other": "{count} itens"}}
}`),
			code(`
i18n.T("actions.save")                               // "Salvar"
i18n.T("app.welcome", i18n.Args{"name": "Augusto"})  // "Bem-vindo, Augusto"
i18n.T("cart.items", i18n.Args{"count": 3})          // "3 itens"`),
			list(
				"A name between braces is replaced by the value given for it, a string or an integer. A name with no value stays as it is written.",
				"A text with a plural is a group with a form for each case: `one` and `other` in English, Spanish and Portuguese. The value called `count` chooses the form, by the rule of the language: Portuguese says `one` for 0 and 1, English and Spanish only for 1. A form `zero` is used for 0 in a language that has it written; a language without one uses its own form for 0, not the `zero` of another.",
				"A text missing in a language comes from the first language of the application, and one missing there too is shown as its key, so that what is not translated is seen on the screen and not hidden.",
			),
		),
		section("Starting",
			code(`
func main() {
    root, _ := dom.Query("#app")
    i18n.Start(i18n.Config{
        Languages: []string{"en", "es", "pt-BR"},   // the first is the one to fall back to
        Load:      i18n.Files("/static/i18n"),      // /static/i18n/pt-BR.json
        Remember:  "language",                      // keeps the choice in the browser
        Changed:   func(lang string) { ui.SetLocale(locales[lang]) },
    }, func(error) {
        core.Mount(root, app())
    })
    select {}
}`),
			list(
				"The language is the one the user chose before, when `Remember` is set; or the first language asked of the browser that the application has, where `pt` and `pt-PT` find `pt-BR`; or the first of `Languages`.",
				"`Initial` is a language asked for in this visit by other means, such as the address of the page. It comes before the others and is not kept: a link someone shared does not change what the reader prefers.",
				"Only the catalog of that language is asked for, and the one of the first language, for what is missing. The others are loaded if the user changes to them.",
				"The interface is built when the texts are there. With an error, a catalog that did not come, the application can still be shown: its texts are then the ones that did come, or their keys.",
				"`Changed` is where the components get their language: package `i18n` holds the texts of the application, and `ui.SetLocale` the ones of the components and the format of dates and numbers.",
				"The attribute `lang` of the page follows the language, which is what a screen reader pronounces by.",
			),
		),
		section("Texts that follow the language",
			prose("`i18n.T` gives the text at the moment it is called. `i18n.Text` is a component that shows the text and changes it in place when the language changes: nothing around it is built again, so what the user typed, opened or counted stays. Add items to the basket and change the language."),
			example(
				core.If(ready, basket, html.P(said("Loading the texts of the example…")).Class("doc-muted")),
				`
count := reactive.NewSignal(2)

ui.Card(
    html.H3(i18n.Text("demo:title")),
    html.P(i18n.Text("demo:welcome", i18n.Args{"name": "Ana"})),
    html.P(core.Switch(count, func(n int) ui.Component {
        return i18n.Text("demo:items", i18n.Args{"count": n})
    })),
    // A label is a text given when the button is created: this part is
    // created again when the language changes. The count is outside it.
    core.Switch(i18n.Language(), func(string) ui.Component {
        return ui.Button(i18n.T("demo:actions.add")).
            OnClick(func() { count.Set(count.Get() + 1) })
    }),
)

ui.Button("Español").OnClick(func() { i18n.Set("es", nil) })`),
			list(
				"`i18n.Set` asks for the catalog of the language, if it was not loaded yet, and changes the language when it arrives. If it does not arrive the language stays, and the function given to `Set` gets the error.",
				"`i18n.Bind(scope, key)` is the text as a value, for what takes one: an attribute, the label of a field.",
				"`i18n.Language()` is the language as a value. What depends on it in another way, a list sorted by name or a picture with words, is built again with `core.Switch(i18n.Language(), ...)`.",
				"The last sentence of the example is only in the English catalog.",
			),
		),
		section("A file for each part",
			prose("A large application does not need all of its texts to show its first screen. A namespace is a part of them in a file of its own, asked for when the part is opened. Its keys carry its name and a colon."),
			code(`
// static/i18n/pt-BR/orders.json
i18n.Need("orders", func(err error) {
    // the screen of orders can be shown
})
i18n.T("orders:title")`),
			prose("A namespace asked for once follows every change of language after that. The example above is one: its texts are in `static/i18n/<language>/demo.json`."),
		),
		section("What does not follow",
			list(
				"A text read with `i18n.T` and kept: in a variable, in a signal, in a message already shown. Read it where it is used, or use `Text` or `Bind`.",
				"A text given to a component: the label of a button or of a field, the title of a column or of a tab. It is a string, read when the component is created. Create that part of the screen again when the language changes, with `core.Switch(i18n.Language(), ...)`, and keep what must survive, the signals and the form, outside of it, as the example does with its buttons.",
				"The texts of the components themselves. A calendar, a pagination or an empty list read `ui.Locale` when they are created and keep the texts they have. After `ui.SetLocale` in `Changed`, what is created from then on is in the new language.",
				"Dates and numbers already written as text. A field holds its value apart from how it is shown, so building it again writes it in the new format.",
				"The direction of the text. A language written from right to left needs `dir=\"rtl\"` on the page, which the application sets; the components follow it, but this was only tried with the layout, not with a whole translation.",
			),
		),
		section("How this tutor is translated",
			prose("The buttons of the example above change the language of the whole tutor, as the choice at the top of the page does: the tutor is an application with three languages. Its pages are written once, in English, in Go; the catalog of another language gives, for each English text, the same text in it, found by a key made from the English one."),
			list(
				"A paragraph, a title or a line of a table follows the language where it is, so the page is not built again: what was typed in a playground stays, and so does where the page was scrolled to. The code and what runs in the examples are the same in every language.",
				"The menu, the trail above a page and the bar at the top are made of components that take their texts when created: those are created again.",
				"An address may ask for a language: `?lang=es` opens the page in Spanish for that visit and leaves the choice of the reader as it was.",
				"A tool reads the texts from the source of the pages, and a test fails when a language lacks one of them or lost a piece of code that the English text has. The Spanish and the Portuguese were not reviewed by a person.",
			),
		),
		props("Package i18n",
			prop{"i18n.Start(config, ready)", "Chooses the language, loads its texts and calls `ready`."},
			prop{"Config.Languages", "The languages of the application. The first is the default and where a missing text is taken from."},
			prop{"Config.Load", "How a catalog is brought. `i18n.Files(dir)` reads `dir/<language>.json` and `dir/<language>/<namespace>.json`."},
			prop{"Config.Remember", "The key under which the choice is kept in the browser. Empty keeps nothing."},
			prop{"Config.Initial", "A language asked for in this visit, such as one in the address. It is used when the application has it, and is not kept."},
			prop{"Config.Changed", "Called with the language at the start and at each change, before the texts on screen follow."},
			prop{"i18n.T(key, args)", "The text of a key now, with the values of `i18n.Args` in it."},
			prop{"i18n.Text(key, args)", "A component with the text of a key, which follows the language."},
			prop{"i18n.Bind(scope, key, args)", "The text of a key as a value that follows the language."},
			prop{"i18n.Set(language, done)", "Changes the language, loading its texts first."},
			prop{"i18n.Language(), i18n.Languages()", "The language in use, as a value, and the languages of the application."},
			prop{"i18n.Need(namespace, done)", "Loads the texts of a part of the application, in every language used from then on."},
			prop{"i18n.Add(language, namespace, json)", "Adds texts that come with the program instead of from a file."},
			prop{"i18n.Find(key)", "The text of a key as the catalog has it, and whether there is one."},
			prop{"i18n.Match(wanted, have)", "The first language wanted that is among the ones there are."},
			prop{"i18n.Plurals", "The rule of each language for the form a count takes. Add a language here."},
			prop{"i18n.Missing", "A function called for a key that no catalog has."},
		),
	)
}
