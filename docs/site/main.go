//go:build js && wasm

// Command site is Sopro's documentation, written with Sopro: every page is
// a Go function and every example on it is the real component, running.
//
//	sopro dev ./docs/site
package main

import (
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
		return page("Page not found", "There is no documentation page at "+p.Get("path")+".",
			ui.HBox(ui.Button("Go to the first page").Variant(ui.Primary).OnClick(func() { navigate("/") })))
	}))
	app = router.New(all...)
	loadMenu(app.Path().Get())
	// The part of the menu that holds the page opens with it, however the
	// page was reached: a link, the back button, an address typed.
	reactive.NewEffect(reactive.NewScope(), func() { reveal(app.Path().Get()) }, app.Path())

	// The texts of the tutor are in English in its source; package i18n
	// holds its language and the texts of the examples that have others.
	i18n.Start(i18n.Config{
		Languages: []string{"en", "es", "pt-BR"},
		Load:      i18n.Files("/static/i18n"),
		Remember:  "sopro-docs-language",
	}, func(error) { mount(root) })
	select {} // keep the program alive to receive events
}

// mount builds the tutor, once its language is known.
func mount(root dom.Node) {
	core.Mount(root, ui.Box(
		admin.SkipLink("Skip to content"),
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
				}), html.P(html.Text(versionLine())).Class("doc-version", "sopro-sidebar-hide").Attr("data-testid", "version")).Padding(8),
				html.Input("text").Class("sopro-input", "sopro-sidebar-hide", "doc-filter").
					Attr("placeholder", "Filter pages").Attr("aria-label", "Filter pages").Attr("data-testid", "filter").
					On("input", func(e dom.Event) { filter.Set(e.Value()) }),
				core.Switch(filter, menu),
			).Collapsed(collapsed).MobileDrawer(drawer).Width(ui.Px(250)),
			ui.VBox(
				admin.AppBar(
					ui.IconButton(icons.Menu()).Label("Toggle menu").Variant(ui.Ghost).
						OnClick(admin.ToggleSidebar(collapsed, drawer)),
					ui.Text("Documentation").Muted(),
					ui.Spacer(),
					searchButton(),
					core.Switch(dark, func(on bool) ui.Component {
						if on {
							return ui.IconButton(icons.Sun()).Label("Use the light scheme").Variant(ui.Ghost).
								Attr("data-testid", "scheme").OnClick(func() { setDark(false) })
						}
						return ui.IconButton(icons.Moon()).Label("Use the dark scheme").Variant(ui.Ghost).
							Attr("data-testid", "scheme").OnClick(func() { setDark(true) })
					}),
				).Sticky(),
				admin.Content(app.Outlet()),
			).Grow(1).MinWidth(ui.Px(0)),
		).MinHeight(ui.VH(100)),
		toasts.View(),
		search(),
	))
	dom.SetTimeout(0, toAnchor)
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
func versionLine() string {
	line := "v" + sopro.Version
	if meta, ok := dom.Query(`meta[name="sopro-revision"]`); ok {
		if rev := meta.Attr("content"); rev != "" {
			return line + " · " + rev
		}
	}
	return line + " · local build"
}
