//go:build js && wasm

// Command site is Sopro's documentation, written with Sopro: every page is
// a Go function and every example on it is the real component, running.
//
//	sopro dev ./docs/site
package main

import (
	"strconv"

	"github.com/soproui/sopro"
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/i18n"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/router"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
	"github.com/soproui/sopro/ui/icons"
	"github.com/soproui/sopro/ui/themes"
)

var (
	app    *router.Router
	toasts = ui.NewToaster()

	collapsed = reactive.NewSignal(false)
	drawer    = reactive.NewSignal(false)
	dark      = reactive.NewSignal(false)
	filter    = reactive.NewSignal("")
)

func navigate(href string) {
	drawer.Set(false)
	app.Navigate(href)
	// A new page starts at its top, as a page load would.
	if main, ok := dom.Query("#sopro-main"); ok {
		main.Focus()
	}
}

// toAnchor scrolls to the section the address points at, if it is on the
// page. The browser does it by itself for a link followed on the page, but
// not for an address opened: the section does not exist yet when it looks.
func toAnchor() {
	id := dom.Anchor()
	for _, c := range id {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
			return
		}
	}
	if id == "" {
		return
	}
	if target, ok := dom.Query("#" + id); ok {
		target.ScrollIntoView()
	}
}

func main() {
	root, ok := dom.Query("#app")
	if !ok {
		panic("site: #app not found")
	}
	loadCatalog()
	all := append(routes(), router.NotFound(func(p router.Params) core.Component {
		return page("Page not found", "There is no page of the documentation at this address.",
			html.P(html.Code(html.Text(p.Get("path"))).Class("doc-inline")),
			ui.HBox(button("Go to the first page").Variant(ui.Primary).OnClick(func() { navigate("/") })))
	}))
	app = router.New(all...)
	loadMenu(app.Path().Get())
	// The part of the menu that holds the page opens with it, however the
	// page was reached: a link, the back button, an address typed.
	reactive.NewEffect(reactive.NewScope(), func() { reveal(app.Path().Get()) }, app.Path())

	// The tutor is written in English, and its other languages are catalogs
	// that give each English text in them (see tr.go). The language is the
	// one in the address (?lang=es), for that visit only; or the one chosen
	// before; or the first the browser asks for that the tutor has.
	i18n.Start(i18n.Config{
		Languages: []string{"en", "es", "pt-BR"},
		Load:      i18n.Files("/static/i18n"),
		Remember:  languageKey,
		Initial:   router.QueryValue(dom.Search(), "lang"),
		Changed:   func(lang string) { ui.SetLocale(locales[lang]) },
	}, func(error) { mount(root) })
	select {} // keep the program alive to receive events
}

// languageKey is where the language the reader chose is kept.
const languageKey = "sopro-docs-language"

// shell changes when what takes its texts at creation has to be created
// again: with the language, and when a change of language fails.
var (
	shellRev = reactive.NewSignal(0)
	shell    = reactive.NewComputed(nil, func() string {
		return i18n.Language().Get() + " " + strconv.Itoa(shellRev.Get())
	}, i18n.Language(), shellRev)
)

// mount builds the tutor, once its language is known.
func mount(root dom.Node) {
	filterBox := html.Input("text").Class("sopro-input", "sopro-sidebar-hide", "doc-filter").
		Attr("data-testid", "filter").On("input", func(e dom.Event) { filter.Set(e.Value()) })
	core.Mount(root, ui.Box(
		core.Switch(i18n.Language(), func(string) core.Component { return admin.SkipLink(tr("Skip to content")) }),
		ui.HBox(
			admin.Sidebar(
				// The word in the logo is dark; the dark scheme has its own file.
				ui.Box(core.Switch(dark, func(on bool) ui.Component {
					file := "/static/logo.png"
					if on {
						file = "/static/logo-dark.png"
					}
					return html.Img(dom.Href(file), "Sopro UI").Class("doc-logo", "sopro-sidebar-hide").
						Attr("width", "150").Attr("height", "32")
				}), versionLine()).Padding(8),
				// The field keeps what was typed in it across a change of
				// language: only its name changes.
				core.Func(func(ctx *core.Context) core.Component {
					name := reactive.NewComputed(ctx.Scope(), func() string { return tr("Filter pages") }, i18n.Language())
					return filterBox.BindAttr("placeholder", name).BindAttr("aria-label", name)
				}),
				core.Switch(i18n.Language(), func(string) core.Component { return core.Switch(filter, menu) }),
			).Collapsed(collapsed).MobileDrawer(drawer).Width(ui.Px(250)),
			ui.VBox(
				core.Switch(shell, func(string) core.Component { return appBar() }),
				admin.Content(app.Outlet()),
			).Grow(1).MinWidth(ui.Px(0)),
		).MinHeight(ui.VH(100)),
		toasts.View(),
		search(),
	))
	dom.SetTimeout(0, toAnchor)
}

// appBar is the bar at the top of every page: the menu, the search, the
// language and the scheme.
func appBar() core.Component {
	return admin.AppBar(
		ui.IconButton(icons.Menu()).Label(tr("Toggle menu")).Variant(ui.Ghost).
			OnClick(admin.ToggleSidebar(collapsed, drawer)),
		ui.Text(tr("Documentation")).Muted().Class("doc-bar-title"),
		ui.Spacer(),
		searchButton(),
		languageSelect(),
		core.Switch(dark, func(on bool) ui.Component {
			if on {
				return ui.IconButton(icons.Sun()).Label(tr("Use the light scheme")).Variant(ui.Ghost).
					Attr("data-testid", "scheme").OnClick(func() { setDark(false) })
			}
			return ui.IconButton(icons.Moon()).Label(tr("Use the dark scheme")).Variant(ui.Ghost).
				Attr("data-testid", "scheme").OnClick(func() { setDark(true) })
		}),
	).Sticky()
}

// languageSelect changes the language of the tutor. The page, where it is
// scrolled to and what was done in its examples stay.
func languageSelect() core.Component {
	current := i18n.Language().Get()
	sel := html.El("select").Class("sopro-input", "doc-language").
		Attr("aria-label", tr("Language")).Attr("data-testid", "language")
	for _, lang := range i18n.Languages() {
		option := html.El("option", html.Text(languageNames[lang])).Attr("value", lang).Attr("lang", lang)
		if lang == current {
			option.Attr("selected", "")
		}
		sel.Add(option)
	}
	return sel.On("change", func(e dom.Event) {
		i18n.Set(e.Value(), func(err error) {
			if err != nil {
				// The language stays: the bar is made again to say so.
				toasts.Error(tr("The texts of this language could not be loaded"))
				shellRev.Set(shellRev.Get() + 1)
			}
		})
	})
}

// The site's appearance: a scheme and one of the ready-made themes.
var themeName = reactive.NewSignal("default")

func setDark(on bool) {
	dark.Set(on)
	if on {
		ui.SetScheme(ui.Dark)
	} else {
		ui.SetScheme(ui.Light)
	}
	applyTheme(themeName.Get())
}

func applyTheme(name string) {
	themeName.Set(name)
	switch name {
	case "contrast":
		if dark.Get() {
			ui.SetTheme(themes.HighContrastDark())
		} else {
			ui.SetTheme(themes.HighContrast())
		}
	case "square":
		ui.SetTheme(themes.Square())
	case "rounded":
		ui.SetTheme(themes.Rounded())
	case "dense":
		ui.SetTheme(themes.Dense())
	default:
		ui.SetTheme(nil)
	}
}

// versionLine says which Sopro this tutor was built from: the version of
// the source and, when the build was given one, its revision.
func versionLine() ui.Component {
	line := html.P(html.Text("v"+sopro.Version+" · ")).Class("doc-version", "sopro-sidebar-hide").Attr("data-testid", "version")
	if meta, ok := dom.Query(`meta[name="sopro-revision"]`); ok {
		if rev := meta.Attr("content"); rev != "" {
			return line.Add(html.Text(rev))
		}
	}
	return line.Add(said("local build"))
}
