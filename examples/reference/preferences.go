//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
	"github.com/soproui/sopro/ui/themes"
)

// Preferences are kept in the browser's localStorage. They are about
// appearance only; nothing about the session or the data is stored there.
const (
	keyLayout = "sopro.reference.layout"
	keyScheme = "sopro.reference.scheme"
	keyTheme  = "sopro.reference.theme"
	// keyCustomerColumns holds the columns hidden in the list of customers.
	keyCustomerColumns = "sopro.reference.customers.columns"
)

var (
	scheme = reactive.NewSignal("system")
	theme  = reactive.NewSignal("default")
)

var themeOptions = []ui.Option{
	{Value: "default", Label: "Default"},
	{Value: "square", Label: "Square corners"},
	{Value: "rounded", Label: "Rounded corners"},
	{Value: "dense", Label: "Dense"},
	{Value: "contrast", Label: "High contrast"},
}

// stored returns the saved value of key when it is one of the allowed
// ones, so a stale or edited entry cannot put the interface in a state it
// does not have.
func stored(key, fallback string, allowed ...string) string {
	if v, ok := dom.StorageGet(key); ok {
		for _, a := range allowed {
			if v == a {
				return v
			}
		}
	}
	return fallback
}

func loadPreferences() {
	layout.Set(int(stored(keyLayout, "1", "1", "2", "3")[0] - '0'))
	scheme.Set(stored(keyScheme, "system", "system", "light", "dark"))
	theme.Set(stored(keyTheme, "default", "default", "square", "rounded", "dense", "contrast"))
	applyAppearance()
}

// applyAppearance only writes design tokens: no component is rebuilt.
func applyAppearance() {
	ui.SetScheme(ui.Scheme(scheme.Get()))
	dark := scheme.Get() == "dark" || (scheme.Get() == "system" && dom.MatchMedia("(prefers-color-scheme: dark)"))
	switch theme.Get() {
	case "square":
		ui.SetTheme(themes.Square())
	case "rounded":
		ui.SetTheme(themes.Rounded())
	case "dense":
		ui.SetTheme(themes.Dense())
	case "contrast":
		if dark {
			ui.SetTheme(themes.HighContrastDark())
		} else {
			ui.SetTheme(themes.HighContrast())
		}
	default:
		ui.SetTheme(ui.NewTheme())
	}
}

func preferencesPage() ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		sc := ctx.Scope()
		form := ui.NewForm()
		layoutField := ui.NewField(form, "layout", string(rune('0'+layout.Get())))
		schemeField := ui.NewField(form, "scheme", scheme.Get())
		themeField := ui.NewField(form, "theme", theme.Get())

		// Each choice applies as it is made and is remembered for the next visit.
		first := true
		reactive.NewEffect(sc, func() {
			if first {
				first = false
				return
			}
			saved := dom.StorageSet(keyLayout, layoutField.Get())
			saved = dom.StorageSet(keyScheme, schemeField.Get()) && saved
			saved = dom.StorageSet(keyTheme, themeField.Get()) && saved
			reactive.Batch(func() {
				scheme.Set(schemeField.Get())
				theme.Set(themeField.Get())
				drawer.Set(false)
				layout.Set(int(layoutField.Get()[0] - '0'))
			})
			applyAppearance()
			if !saved {
				toasts.Info("This browser did not let the preference be saved; it lasts until the page is closed.")
			}
		}, layoutField, schemeField, themeField)

		return ui.VBox(
			admin.PageHeader("Preferences").Description("Saved in this browser. They change how the application looks, not what it does."),
			ui.Card(
				ui.RadioGroup(layoutField,
					ui.Option{Value: "1", Label: "Sidebar"},
					ui.Option{Value: "2", Label: "Compact sidebar"},
					ui.Option{Value: "3", Label: "Top navigation"},
				).Label("Layout").Help("The same pages and components, arranged in three ways."),
				ui.RadioGroup(schemeField,
					ui.Option{Value: "system", Label: "Follow the system"},
					ui.Option{Value: "light", Label: "Light"},
					ui.Option{Value: "dark", Label: "Dark"},
				).Label("Color scheme"),
				ui.Select(themeField, themeOptions...).Label("Theme").Attr(testID("theme")),
			).Class("sopro-v").Gap(20).Attr(testID("preferences")),
		).Gap(24)
	})
}
