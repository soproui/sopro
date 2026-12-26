//go:build js && wasm

package main

import (
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/i18n"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/router"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
	"github.com/soproui/sopro/ui/icons"
)

// entry is one page of the tutor.
type entry struct {
	// id names the page for good: an address may change, and what is written
	// about a page in another language is found by it.
	id      string
	path    string
	title   string
	summary string
	render  func() ui.Component
	// category is the part of the library the page belongs to, when it is a
	// page of the library.
	category string
	// old lists the addresses the page had before, which still lead to it.
	old []string
	// pkg is the package of what a page of the library shows, when it is not
	// package ui.
	pkg string
}

// part is a section of the tutor: a group of the menu.
type part struct {
	id      string
	title   string
	summary string
	entries []entry
}

// The catalog. The menu, the routes, the breadcrumbs, the previous and next
// links, the page of the library and the cards of the first page all come
// from it, so a page is described once.
var catalog = []part{
	{"start", "Start", "What Sopro is and where to go next.", []entry{
		{id: "home", path: "/", title: "Home", summary: "What Sopro is and where to go next.", render: home},
	}},
	{"learn", "Learn", "Eleven lessons, in order, from what Sopro is to an application on a server.", []entry{
		{id: "learn-meet", path: "/learn/meet", title: "1. Meet Sopro", summary: "What it is, where your code runs, and what the browser receives.", render: lessonMeet},
		{id: "learn-environment", path: "/learn/environment", title: "2. Your environment", summary: "Install the tools, create an application and see it in the browser.", render: lessonEnvironment, old: []string{"/start"}},
		{id: "learn-first", path: "/learn/first-interface", title: "3. A first interface", summary: "Read the program that was created, change it, and watch the page follow.", render: lessonFirst},
		{id: "learn-layout", path: "/learn/layout", title: "4. Layout", summary: "Rows, columns and grids that fit a phone and a wide screen.", render: lessonLayout},
		{id: "learn-reactivity", path: "/learn/reactivity", title: "5. State that the page follows", summary: "A signal, a value derived from it, and what is shown by it.", render: lessonReactivity},
		{id: "learn-forms", path: "/learn/forms", title: "6. Forms", summary: "A field, a control, a check and a submission that waits for its answer.", render: lessonForms},
		{id: "tutorial", path: "/tutorial", title: "Practice: a task list", summary: "Build a task list in six steps, each one running on the page.", render: tutorialPage},
		{id: "learn-navigation", path: "/learn/navigation", title: "7. Pages and navigation", summary: "An address for each screen, and a frame around several of them.", render: lessonNavigation},
		{id: "learn-apis", path: "/learn/apis", title: "8. Talking to a server", summary: "Ask for data, show that it is loading, deal with failure.", render: lessonAPIs},
		{id: "learn-looks", path: "/learn/looks", title: "9. Looks", summary: "Colors, corners, density and fonts, for the whole application or a part.", render: lessonLooks},
		{id: "learn-further", path: "/learn/further", title: "10. Going further", summary: "Other languages, data in the browser, and working without a network.", render: lessonFurther},
		{id: "learn-publish", path: "/learn/publishing", title: "11. Publishing", summary: "Build what goes to a server, see what it weighs, and host it.", render: lessonPublish},
	}},
	{"fundamentals", "Fundamentals", "The two ideas everything else is made of.", []entry{
		{id: "reactivity", path: "/reactivity", title: "Reactivity", summary: "Signals, computed values and effects.", render: reactivity},
		{id: "components", path: "/components", title: "Components", summary: "Functions that return a tree, with state and cleanup.", render: componentsPage},
	}},
	{"looks", "Layout and looks", "Where things go and how they look.", []entry{
		{id: "layout", path: "/layout", title: "Layout", summary: "Rows, columns and grids that respond to the viewport.", render: layoutPage},
		{id: "theming", path: "/theming", title: "Theming", summary: "Colors, corners, density and fonts, changed at run time.", render: theming},
	}},
	{"applications", "Building applications", "What an application needs around its screens.", []entry{
		{id: "routing", path: "/routing", title: "Routing", summary: "Pages with addresses, parameters, layouts and guards.", render: routing},
		{id: "data", path: "/data", title: "Data and JSON", summary: "Requests, cancellation and asynchronous loads.", render: dataPage},
		{id: "network", path: "/network", title: "Network", summary: "Whether there is a network, and whether a server answers.", render: networkPage},
		{id: "storage", path: "/storage", title: "Storage", summary: "Preferences and data kept in the browser, in boxes and in a database.", render: storagePage},
		{id: "pwa", path: "/pwa", title: "Installing and working offline", summary: "An application that installs, opens without a network and updates itself safely.", render: pwaPage},
		{id: "forms", path: "/forms", title: "Forms", summary: "Fields, validation and submission.", render: formsPage},
		{id: "localization", path: "/localization", title: "Localization", summary: "What the components say, and how dates and numbers are written.", render: localePage},
		{id: "translations", path: "/translations", title: "Translations", summary: "The texts of the application in several languages, changed while it runs.", render: translationsPage},
		{id: "accessibility", path: "/accessibility", title: "Accessibility", summary: "What the components do for you, and what was not tested.", render: accessibility},
	}},
	{"library", "Library", "Every component, live, with the properties you can change.", []entry{
		{id: "library", path: "/library", title: "Overview", summary: "The components, by what they are for.", render: libraryPage},
		{id: "button", path: "/ui/button", title: "Button", summary: "Variants, sizes, icons and state.", render: buttonPage, category: "actions"},
		{id: "display", path: "/ui/display", title: "Display", summary: "Card, badge, avatar, alert, progress and skeleton.", render: displayPage, category: "display"},
		{id: "accordion", path: "/ui/accordion", title: "Accordion", summary: "Sections that open and close.", render: accordionPage, category: "display"},
		{id: "inputs", path: "/ui/inputs", title: "Form controls", summary: "Input, select, checkbox, radio and switch.", render: inputsPage, category: "forms"},
		{id: "choices", path: "/ui/choices", title: "Combobox and multi-select", summary: "One choice among many, or several, typed or picked.", render: choicesPage, category: "forms", old: []string{"/ui/pickers"}},
		{id: "numbers", path: "/ui/numbers", title: "Numbers and currency", summary: "A quantity and an amount of money, held as whole numbers.", render: numbersPage, category: "forms"},
		{id: "form-structure", path: "/ui/form-structure", title: "Form structure", summary: "Fieldset, form section, checkbox group and joined controls.", render: groupsPage, category: "forms"},
		{id: "color", path: "/ui/color", title: "Color picker", summary: "A color chosen by eye, by its code or among a few.", render: colorPage, category: "forms"},
		{id: "upload", path: "/ui/upload", title: "File upload", summary: "Files chosen or dropped, listed before they are sent.", render: uploadPage, category: "forms"},
		{id: "dates", path: "/ui/dates", title: "Dates and times", summary: "Calendar, date, period, month, year and time.", render: datesPage, category: "dates"},
		{id: "menus", path: "/ui/menus", title: "Menus", summary: "Menu bar, context menu and menus inside menus.", render: menusPage, category: "navigation"},
		{id: "tabs", path: "/ui/tabs", title: "Tabs", summary: "Panels switched by a row of tabs.", render: tabsPage, category: "navigation"},
		{id: "stepper", path: "/ui/stepper", title: "Stepper", summary: "The steps of a task, in order.", render: stepperPage, category: "navigation"},
		{id: "palette", path: "/ui/palette", title: "Command palette", summary: "A palette of commands and shortcuts heard anywhere.", render: palettePage, category: "navigation"},
		{id: "table", path: "/ui/table", title: "Table", summary: "Rows and columns with sorting and paging.", render: tablePage, category: "data"},
		{id: "grid", path: "/ui/grid", title: "Data grid", summary: "Pinned columns, selection, expandable rows and cards.", render: gridPage, category: "data"},
		{id: "tree", path: "/ui/tree", title: "Tree", summary: "A hierarchy that expands, with keyboard navigation.", render: treePage, category: "data"},
		{id: "virtual", path: "/ui/virtual", title: "Long lists", summary: "Thousands of rows, only the ones in view built.", render: virtualPage, category: "data"},
		{id: "dataview", path: "/ui/dataview", title: "Filters and totals", summary: "Column filters, several orders, pages and totals over rows in memory.", render: dataViewPage, category: "data"},
		{id: "remote", path: "/ui/remote", title: "Lists on a server", summary: "Pages or endless scrolling over a list the server searches and sorts.", render: remotePage, category: "data"},
		{id: "feedback", path: "/ui/feedback", title: "Toast and confirm", summary: "Messages that go away and questions that wait.", render: feedbackPage, category: "feedback"},
		{id: "overlays", path: "/ui/overlays", title: "Overlays", summary: "Dialog, drawer, popover, tooltip and menu.", render: overlaysPage, category: "overlays"},
		{id: "windows", path: "/ui/windows", title: "Sheets and windows", summary: "Drawers on any edge, a bottom sheet and floating windows.", render: windowsPage, category: "overlays"},
		{id: "admin", path: "/ui/admin", title: "Admin kit", summary: "Sidebar, app bar, navigation and user menu.", render: adminPage, category: "administration", pkg: "ui/admin"},
		{id: "workspace", path: "/ui/workspace", title: "Workspace tabs", summary: "Each open screen in a tab that keeps its state.", render: workspacePage, category: "administration", pkg: "ui/admin"},
	}},
	{"recipes", "Recipes", "Complete small screens that put the components together.", []entry{
		{id: "recipe-registry", path: "/recipes/registry", title: "A registry", summary: "A list, a form in a drawer and a confirmation before deleting.", render: registryRecipe},
		{id: "recipe-master-detail", path: "/recipes/master-detail", title: "Master and detail", summary: "A list beside what belongs to the chosen row.", render: masterDetailRecipe},
		{id: "recipe-query", path: "/recipes/query", title: "Query and bulk operations", summary: "Filters above a list, and actions on the selected rows.", render: queryRecipe},
		{id: "recipe-fields", path: "/recipes/fields", title: "Dependent fields", summary: "Options, visibility and totals that follow other fields.", render: fieldsRecipe},
	}},
	{"reference", "Reference", "What to look up while working.", []entry{
		{id: "cli", path: "/cli", title: "Command line", summary: "Create, develop, build, measure and audit an application.", render: commandLine},
		{id: "build", path: "/build", title: "Build and hosting", summary: "What a build holds, a base path, the policy of the page and static files.", render: buildPage},
		{id: "splash", path: "/splash", title: "Splash screen", summary: "What is shown while the application loads, and how its start is told.", render: splashPage},
	}},
}

// category is a part of the library: what a group of components is for.
type category struct{ id, title, summary string }

// The categories of the library, in the order of the menu.
var categories = []category{
	{"actions", "Actions", "What the user presses to make something happen."},
	{"display", "Display", "Content shown, not edited: cards, badges, messages and progress."},
	{"forms", "Forms", "Controls that hold a value of a form, and what groups them."},
	{"dates", "Dates and times", "A day, a period, a month, a year and a time of day."},
	{"navigation", "Navigation", "Ways from one part of a screen, or of an application, to another."},
	{"data", "Data", "Rows: a few in a table, thousands in a list, or pages kept by a server."},
	{"feedback", "Feedback", "Telling the user what happened, and asking before what cannot be undone."},
	{"overlays", "Overlays", "What opens over the page: dialogs, drawers, popovers and windows."},
	{"administration", "Administration", "The shell of an administrative application."},
}

func categoryOf(id string) category {
	for _, c := range categories {
		if c.id == id {
			return c
		}
	}
	return category{}
}

// pages is the catalog in the order of reading, for the previous and next
// links. It is filled by main: a page that lists the others cannot refer to
// the catalog while the catalog is being built from the pages.
var (
	pages  []entry
	partOf = map[string]*part{} // by the path of a page
	parts  []part
)

// loadCatalog fills what is derived from the catalog and stops the program,
// saying why, if two pages have the same identifier or the same address.
func loadCatalog() {
	parts = catalog
	seen := map[string]string{}
	claim := func(kind, key, by string) {
		if other, taken := seen[kind+key]; taken {
			panic("site: the " + kind + " " + key + " is of " + other + " and of " + by)
		}
		seen[kind+key] = by
	}
	for i := range parts {
		p := &parts[i]
		for _, e := range p.entries {
			claim("id ", e.id, e.title)
			claim("address ", e.path, e.title)
			for _, old := range e.old {
				claim("address ", old, e.title)
			}
			if p.id == "library" && e.category == "" && e.path != "/library" {
				panic("site: the page " + e.title + " of the library has no category")
			}
			if e.category != "" && categoryOf(e.category).id == "" {
				panic("site: the page " + e.title + " is of a category that does not exist: " + e.category)
			}
			pages = append(pages, e)
			partOf[e.path] = p
		}
	}
}

// routes returns one route for each page and one for each address a page
// had before, which leads to where the page is now.
func routes() []router.RouteDef {
	var out []router.RouteDef
	for _, e := range pages {
		out = append(out, router.Route(e.path, func(router.Params) core.Component { return framed(e) }))
		for _, old := range e.old {
			out = append(out, router.Redirect(old, e.path))
		}
	}
	return out
}

// ---- The menu ----

// What the user left open in the menu is kept between visits.
const menuKey = "sopro-docs-menu"

var opened = map[string]*reactive.Signal[bool]{}

// loadMenu opens the parts the user had open, or, on a first visit, only
// the part of the page in the address.
func loadMenu(path string) {
	kept, visited := dom.StorageGet(menuKey)
	for _, p := range parts {
		open := visited && strings.Contains(","+kept+",", ","+p.id+",")
		opened[p.id] = reactive.NewSignal(open)
		opened[p.id].Subscribe(saveMenu)
	}
	reveal(path)
}

func saveMenu() {
	var open []string
	for _, p := range parts {
		if opened[p.id].Get() {
			open = append(open, p.id)
		}
	}
	dom.StorageSet(menuKey, strings.Join(open, ","))
}

// reveal opens the part of the menu that holds a page.
func reveal(path string) {
	if p := partOf[path]; p != nil {
		opened[p.id].Set(true)
	}
}

// menu lists the parts and their pages. With a filter, it lists the pages
// whose title contains it, whatever is open.
func menu(query string) core.Component {
	var groups []core.Component
	for _, p := range parts {
		var items []core.Component
		last := ""
		for _, e := range p.entries {
			if !ui.ContainsFold(tr(e.title), query) {
				continue
			}
			if e.category != last {
				last = e.category
				items = append(items, html.Li(html.Text(tr(categoryOf(e.category).title))).
					Class("doc-nav-category", "sopro-sidebar-hide"))
			}
			items = append(items, admin.NavItem(tr(e.title), e.path))
		}
		if len(items) == 0 {
			continue
		}
		group := admin.NavGroup(tr(p.title), items...).Icon(partIcon(p.id))
		if query == "" {
			group.Open(opened[p.id])
		}
		groups = append(groups, group)
	}
	if len(groups) == 0 {
		return ui.Box(ui.Text(tr("No page matches.")).Muted()).Padding(8).Attr("data-testid", "no-match")
	}
	return admin.NavMenu(groups...).Label(tr("Documentation")).Current(app.Path()).OnNavigate(navigate)
}

// partIcon is the icon of a part of the tutor, which is what a collapsed
// menu shows of it.
func partIcon(id string) core.Component {
	switch id {
	case "start":
		return icons.Home()
	case "learn":
		return icons.Book()
	case "fundamentals":
		return icons.Code()
	case "looks":
		return icons.Sun()
	case "applications":
		return icons.Folder()
	case "library":
		return icons.Grid()
	case "recipes":
		return icons.Pencil()
	}
	return icons.Search()
}

// ---- Around a page ----

// framed puts a page between where it is in the tutor and the links to the
// pages before and after it.
func framed(e entry) ui.Component {
	// The page is built once and its texts follow the language where they
	// are. The trail and the links around it are made of components that
	// take their texts when created: those are created again.
	body := []ui.Component{}
	if e.path != "/" {
		body = append(body, core.Switch(i18n.Language(), func(string) core.Component { return crumbs(e) }))
	}
	if e.category != "" {
		// A page of the library says where what it shows comes from.
		pkg := "ui"
		if e.pkg != "" {
			pkg = e.pkg
		}
		body = append(body, html.P(html.Code(html.Text(`import "github.com/soproui/sopro/`+pkg+`"`)).Class("doc-inline")).
			Class("doc-import").Attr("data-testid", "import"))
	}
	body = append(body, e.render(), ui.Divider(),
		core.Switch(i18n.Language(), func(string) core.Component { return pager(e) }))
	return ui.VBox(body...).Gap(24).Class("doc-page")
}

// crumbs is the way to a page: its part, its category and itself. The
// first page has none.
func crumbs(e entry) ui.Component {
	p := partOf[e.path]
	if e.path == "/" || p == nil {
		return ui.Box()
	}
	var trail []admin.CrumbEl
	switch {
	case p.id != "library":
		trail = append(trail, admin.Crumb(tr(p.title), ""))
	case e.path == "/library":
		trail = append(trail, admin.Crumb(tr(p.title), ""))
	default:
		trail = append(trail, admin.Crumb(tr(p.title), "/library"), admin.Crumb(tr(categoryOf(e.category).title), ""))
	}
	trail = append(trail, admin.Crumb(tr(e.title), e.path))
	return ui.Box(admin.Breadcrumb(trail...).Label(tr("Where this page is")).OnNavigate(navigate)).
		Attr("data-testid", "crumbs")
}

// pager is the links to the pages before and after a page.
func pager(e entry) ui.Component {
	var links []ui.Component
	for i, f := range pages {
		if f.path != e.path {
			continue
		}
		if i > 0 {
			prev := pages[i-1]
			links = append(links, ui.Button(tr("Previous:")+" "+tr(prev.title)).Icon(icons.ChevronLeft()).
				OnClick(func() { navigate(prev.path) }))
		}
		links = append(links, ui.Spacer())
		if i < len(pages)-1 {
			next := pages[i+1]
			links = append(links, ui.Button(tr("Next:")+" "+tr(next.title)).Variant(ui.Primary).Attr("data-testid", "next").
				OnClick(func() { navigate(next.path) }))
		}
	}
	return ui.HBox(links...).Gap(8).Wrap()
}

// cards links to pages, each with its summary.
func cards(entries []entry) *html.Element {
	grid := html.Div().Class("doc-cards")
	for _, e := range entries {
		grid.Add(pageLink(e.path,
			html.Span(said(e.title)).Class("doc-card-title"),
			html.Span(said(e.summary)).Class("doc-card-text"),
		).Class("doc-card"))
	}
	return grid
}

// libraryPage is the library by category: what each one is for and the
// pages in it. The components themselves are described on their pages.
func libraryPage() ui.Component {
	var body []ui.Component
	for _, c := range categories {
		var in []entry
		for _, e := range pages {
			if e.category == c.id {
				in = append(in, e)
			}
		}
		body = append(body, section(c.title, prose(c.summary), cards(in)))
	}
	return page("Library",
		"The components, by what they are for. Each page shows the real component running, lets you change its properties and gives the code for what you see.",
		body...)
}
