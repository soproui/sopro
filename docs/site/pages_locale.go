//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/i18n"
	"github.com/soproui/sopro/locale/es"
	"github.com/soproui/sopro/locale/ptbr"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func localePage() ui.Component {
	k := newKnobs()
	lang := k.pick("Locale", "English", "Português (locale/ptbr)", "Español (locale/es)")
	return page("Localization",
		"One place for what the components say and for how dates and numbers are written.",
		section("Playground",
			playground("locale-demo", k,
				func() string { return lang.Get() },
				func(name string) ui.Component {
					// A component reads the locale when it is created. This
					// page changes it only for what it builds here.
					loc := &ui.English
					switch name {
					case "Português (locale/ptbr)":
						loc = &ptbr.Locale
					case "Español (locale/es)":
						loc = &es.Locale
					}
					ui.SetLocale(loc)
					defer ui.SetLocale(locales[i18n.Language().Get()])

					form := ui.NewForm()
					page := reactive.NewSignal(2)
					open := reactive.NewSignal(false)
					return ui.VBox(
						ui.HBox(
							ui.Box(ui.DatePicker(ui.NewField(form, "due", "2026-03-21")).Label("Date")).Width(ui.Px(200)),
							ui.Box(ui.CurrencyInput(ui.NewField(form, "price", int64(123450))).Label("Amount")).Width(ui.Px(200)),
						).Gap(16).Wrap(),
						ui.Text(loc.FormatDate("2026-12-25")+"  ·  "+loc.FormatNumber(1234567)+"  ·  "+loc.FormatAmount(990, 2)).
							Attr("data-testid", "locale-formats"),
						ui.Pagination(page, reactive.NewSignal(5)),
						ui.HBox(ui.Button("Delete…").Variant(ui.Danger).OnClick(func() { open.Set(true) })),
						ui.ConfirmDialog(open, "Delete?", func() {}),
					).Gap(16)
				},
				func(name string) string {
					if name == "English" {
						return lines(
							`// English is the default: nothing to set.`,
							`loc := ui.CurrentLocale()`,
							`loc.FormatDate("2026-12-25")  // 2026-12-25`,
							`loc.FormatNumber(1234567)     // 1,234,567`,
							`loc.FormatAmount(990, 2)      // 9.90`,
						)
					}
					if name == "Español (locale/es)" {
						return lines(
							`import "github.com/soproui/sopro/locale/es"`,
							" ",
							`ui.SetLocale(&es.Locale) // in main, before building the interface`,
							" ",
							`loc := ui.CurrentLocale()`,
							`loc.FormatDate("2026-12-25")  // 25/12/2026`,
							`loc.FormatNumber(1234567)     // 1.234.567`,
							`loc.FormatAmount(990, 2)      // 9,90`,
						)
					}
					return lines(
						`import "github.com/soproui/sopro/locale/ptbr"`,
						" ",
						`ui.SetLocale(&ptbr.Locale) // in main, before building the interface`,
						" ",
						`loc := ui.CurrentLocale()`,
						`loc.FormatDate("2026-12-25")  // 25/12/2026`,
						`loc.FormatNumber(1234567)     // 1.234.567`,
						`loc.FormatAmount(990, 2)      // 9,90`,
					)
				}),
		),
		section("What a locale holds",
			list(
				"The texts the components show or announce: `Close`, `Cancel`, `No results`, `Page 2 of 5`, the names of the buttons of the calendar and of the landmarks of the admin kit.",
				"The format of dates and the names of months and days. A field always holds `YYYY-MM-DD`, whatever is shown.",
				"The decimal and group separators, and the currency symbol `CurrencyInput` shows.",
			),
			prose("A text given to one component, such as `Pagination(...).Labels(...)` or `Dialog(...).CloseLabel(...)`, still wins over the locale."),
		),
		section("Numbers and dates in it",
			code(`
ui.FormatNumber(1234.5, 1) // "1,234.5", or "1.234,5" in Portuguese

unix, ok := ui.ParseTime("2026-03-01T14:30:00Z") // as servers write it
ui.FormatDate(unix)                             // where the user is
ui.FormatDateTime(unix)        // "2026-03-01 14:30"
ui.FormatDateTimeSeconds(unix) // "2026-03-01 14:30:05"
ui.FormatTime(unix)            // "14:30"; FormatTimeSeconds for "14:30:05"
ui.FormatWeekday(unix)         // "Sunday"

ui.FormatNumberUpTo(1, 1) // "1", and 1.5 is "1.5"

minutes := (dom.Now() - unix) / 60 // dom.Now is the current moment`),
			prose("The time zone is that of the browser. A date with no time is a day where the user is, so it does not change to the day before."),
		),
		section("A locale of your own",
			code(`
de := ui.English          // start from English: a text added in a later
de.Cancel = "Abbrechen"   // version keeps its English value, not an empty one
de.Confirm = "Bestätigen"
de.Decimal, de.Group = ",", "."
de.Date.Order, de.Date.Sep = "dmy", "."
ui.SetLocale(&de)`),
			list(
				"English is in the `ui` package. Other locales are separate packages, `locale/ptbr` and `locale/es`: an application ships only the ones it imports. The Spanish one has no currency, since each country has its own, and writes numbers as Spain does; copy it and change what differs.",
				"`SetLocale` is read when a component is created. To change language while running, set the locale and build the screen again, for example with a `core.Switch` on the language.",
				"The texts of the application itself, and the change of language, are the subject of Translations.",
			),
		),
		section("Searching without accents",
			code(`
ui.Fold("São Paulo")                     // "sao paulo"
ui.ContainsFold("Conceição", "ceicao")   // true`),
			prose("`Combobox` and `MultiSelect` filter this way. It covers the Latin letters of Western and Central European languages; other scripts are compared as they are. The Unicode case tables are left out on purpose: they would add tens of kilobytes to every application."),
		),
		props("Functions",
			prop{"ui.SetLocale(l), ui.CurrentLocale()", "Sets and reads the locale of the application. `SetLocale(nil)` goes back to English."},
			prop{"Locale.FormatDate(iso), ParseDate(text)", "Between `YYYY-MM-DD` and the format of the locale."},
			prop{"Locale.FormatNumber(n)", "An integer with group separators."},
			prop{"Locale.FormatAmount(amount, decimals)", "An amount held in the smallest unit of a currency, as `CurrencyInput` holds it."},
			prop{"ui.Fold(s), ui.ContainsFold(text, part)", "Lowercase and without accents, for searching."},
		),
	)
}
