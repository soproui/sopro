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
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/router"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
	"github.com/soproui/sopro/ui/icons"
	"github.com/soproui/sopro/ui/themes"
)

type entry struct {
	path    string
	title   string
	summary string
	render  func() ui.Component
}

type group struct {
	title   string
	summary string
	entries []entry
}

// The table of contents. The menu, the routes, the cards of the first page
// and the previous/next links all come from it.
var contents = []group{
	{"Start", "Install the tools and build a first application.", []entry{
		{"/", "Home", "What Sopro is and where to go next.", home},
		{"/start", "Getting started", "From an empty directory to a page that reloads when you save.", gettingStarted},
		{"/tutorial", "Tutorial", "Build a task list in six steps, each one running on the page.", tutorialPage},
		{"/cli", "Command line", "Create, develop, build, measure and audit an application.", commandLine},
	}},
	{"Concepts", "How an application is put together.", []entry{
		{"/reactivity", "Reactivity", "Signals, computed values and effects.", reactivity},
		{"/components", "Components", "Functions that return a tree, with state and cleanup.", componentsPage},
		{"/layout", "Layout", "Rows, columns and grids that respond to the viewport.", layoutPage},
		{"/theming", "Theming", "Colors, corners, density and fonts, changed at run time.", theming},
		{"/routing", "Routing", "Pages with addresses, parameters and guards.", routing},
		{"/data", "Data and JSON", "Requests, cancellation and asynchronous loads.", dataPage},
		{"/forms", "Forms", "Fields, validation and submission.", formsPage},
		{"/localization", "Localization", "Texts, dates and numbers in the language of the application.", localePage},
		{"/accessibility", "Accessibility", "What the components do for you, and what was not tested.", accessibility},
	}},
	{"Components", "Every component, live, with the properties you can change.", []entry{
		{"/ui/button", "Button", "Variants, sizes, icons and state.", buttonPage},
		{"/ui/display", "Display", "Card, badge, avatar, alert, progress and skeleton.", displayPage},
		{"/ui/overlays", "Overlays", "Dialog, drawer, popover, tooltip and menu.", overlaysPage},
		{"/ui/windows", "Sheets and windows", "Drawers on any edge, a bottom sheet and floating windows.", windowsPage},
		{"/ui/menus", "Menus", "Menu bar, context menu and menus inside menus.", menusPage},
		{"/ui/tabs", "Tabs", "Panels switched by a row of tabs.", tabsPage},
		{"/ui/stepper", "Stepper", "The steps of a task, in order.", stepperPage},
		{"/ui/palette", "Command palette", "A palette of commands and shortcuts heard anywhere.", palettePage},
		{"/ui/accordion", "Accordion", "Sections that open and close.", accordionPage},
		{"/ui/inputs", "Form controls", "Input, select, checkbox, radio and switch.", inputsPage},
		{"/ui/pickers", "Pickers and numbers", "Combobox, multi-select, date, number and currency.", pickersPage},
		{"/ui/dates", "Dates and times", "Calendar, date, period, month, year and time.", datesPage},
		{"/ui/form-structure", "Form structure", "Fieldset, form section, checkbox group and joined controls.", groupsPage},
		{"/ui/upload", "File upload", "Files chosen or dropped, listed before they are sent.", uploadPage},
		{"/ui/tree", "Tree", "A hierarchy that expands, with keyboard navigation.", treePage},
		{"/ui/table", "Table", "Rows and columns with sorting and paging.", tablePage},
		{"/ui/grid", "Data grid", "Pinned columns, selection, expandable rows and cards.", gridPage},
		{"/ui/virtual", "Long lists", "Thousands of rows, only the ones in view built.", virtualPage},
		{"/ui/dataview", "Filters and totals", "Column filters, several orders, pages and totals over rows in memory.", dataViewPage},
		{"/ui/remote", "Lists on a server", "Pages or endless scrolling over a list the server searches and sorts.", remotePage},
		{"/ui/feedback", "Toast and confirm", "Messages that go away and questions that wait.", feedbackPage},
		{"/ui/admin", "Admin kit", "Sidebar, app bar, navigation and user menu.", adminPage},
		{"/ui/workspace", "Workspace tabs", "Each open screen in a tab that keeps its state.", workspacePage},
	}},
	{"Recipes", "Complete small screens that put the components together.", []entry{
		{"/recipes/registry", "A registry", "A list, a form in a drawer and a confirmation before deleting.", registryRecipe},
		{"/recipes/master-detail", "Master and detail", "A list beside what belongs to the chosen row.", masterDetailRecipe},
		{"/recipes/query", "Query and bulk operations", "Filters above a list, and actions on the selected rows.", queryRecipe},
		{"/recipes/fields", "Dependent fields", "Options, visibility and totals that follow other fields.", fieldsRecipe},
	}},
}

// toc is contents, for the pages that list the others: they cannot refer
// to contents itself, which refers to them.
var toc []group

var (
	app    *router.Router
	toasts = ui.NewToaster()

	collapsed = reactive.NewSignal(false)
	drawer    = reactive.NewSignal(false)
	dark      = reactive.NewSignal(false)
	filter    = reactive.NewSignal("")
)

// menu lists the pages whose title contains the filter.
func menu(query string) core.Component {
	var groups []core.Component
	for _, g := range contents {
		var items []core.Component
		for _, e := range g.entries {
			if ui.ContainsFold(e.title, query) {
				items = append(items, admin.NavItem(e.title, e.path))
			}
		}
		if len(items) > 0 {
			groups = append(groups, admin.NavGroup(g.title, items...))
		}
	}
	if len(groups) == 0 {
		return ui.Box(ui.Text("No page matches.").Muted()).Padding(8).Attr("data-testid", "no-match")
	}
	return admin.NavMenu(groups...).Label("Documentation").Current(app.Path()).OnNavigate(navigate)
}

func navigate(href string) {
	drawer.Set(false)
	app.Navigate(href)
	// A new page starts at its top, as a page load would.
	if main, ok := dom.Query("#sopro-main"); ok {
		main.Focus()
	}
}

func main() {
	root, ok := dom.Query("#app")
	if !ok {
		panic("site: #app not found")
	}
	toc = contents
	var routes []router.RouteDef
	for _, g := range contents {
		for _, e := range g.entries {
			routes = append(routes, router.Route(e.path, func(router.Params) core.Component { return withPager(e) }))
		}
	}
	routes = append(routes, router.NotFound(func(p router.Params) core.Component {
		return page("Page not found", "There is no documentation page at "+p.Get("path")+".",
			ui.HBox(ui.Button("Go to the first page").Variant(ui.Primary).OnClick(func() { navigate("/") })))
	}))
	app = router.New(routes...)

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
	))
	select {} // keep the program alive to receive events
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

// withPager adds the links to the previous and next pages.
func withPager(e entry) ui.Component {
	var flat []entry
	for _, g := range contents {
		flat = append(flat, g.entries...)
	}
	var links []ui.Component
	for i, f := range flat {
		if f.path != e.path {
			continue
		}
		if i > 0 {
			prev := flat[i-1]
			links = append(links, ui.Button("Previous: "+prev.title).Icon(icons.ChevronLeft()).
				OnClick(func() { navigate(prev.path) }))
		}
		links = append(links, ui.Spacer())
		if i < len(flat)-1 {
			next := flat[i+1]
			links = append(links, ui.Button("Next: "+next.title).Variant(ui.Primary).Attr("data-testid", "next").
				OnClick(func() { navigate(next.path) }))
		}
	}
	return ui.VBox(e.render(), ui.Divider(), ui.HBox(links...).Gap(8).Wrap()).Gap(24).Class("doc-page")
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
