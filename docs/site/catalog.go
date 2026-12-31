//go:build js && wasm

package main

import (
	"sort"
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
	// preview is a small example of a component, shown with it in the list
	// of them all; only for what is cheap to build.
	preview func() ui.Component
}

// name is the title of a page as it is shown: in the language of the
// reader, except for a component, whose title is its name in the code.
func (e entry) name() string {
	if e.category != "" {
		return e.title
	}
	return tr(e.title)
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
	{"start", "Introduction", "What Sopro is and where to go next.", []entry{
		{id: "home", path: "/", title: "Overview", summary: "What Sopro is and where to go next.", render: home},
	}},
	{"first", "Getting started", "The first three lessons: what Sopro is, the tools, and a first interface.", []entry{
		{id: "learn-meet", path: "/learn/meet", title: "1. Meet Sopro", summary: "What it is, where your code runs, and what the browser receives.", render: lessonMeet},
		{id: "learn-environment", path: "/learn/environment", title: "2. Your environment", summary: "Install the tools, create an application and see it in the browser.", render: lessonEnvironment, old: []string{"/start"}},
		{id: "learn-first", path: "/learn/first-interface", title: "3. A first interface", summary: "Read the program that was created, change it, and watch the page follow.", render: lessonFirst},
	}},
	{"course", "Course", "The lessons that follow, in order, up to an application on a server.", []entry{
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
	{"fundamentals", "Fundamentals", "The ideas everything else is made of.", []entry{
		{id: "components", path: "/components", title: "Components", summary: "Functions that return a tree, with state and cleanup.", render: componentsPage},
		{id: "layout", path: "/layout", title: "Layout", summary: "Rows, columns and grids that respond to the viewport.", render: layoutPage},
		{id: "reactivity", path: "/reactivity", title: "Reactivity", summary: "Signals, computed values and effects.", render: reactivity},
		{id: "theming", path: "/theming", title: "Theming", summary: "Colors, corners, density and fonts, changed at run time.", render: theming},
		{id: "routing", path: "/routing", title: "Routing", summary: "Pages with addresses, parameters, layouts and guards.", render: routing},
	}},
	{"library", "Components", "Every component, live, with the properties you can change.", []entry{
		{id: "library", path: "/library", title: "All components", summary: "Every component, by what it is for, found by its name.", render: libraryPage},
		// ---- layout ----

		{id: "box", path: "/ui/box", title: "Box", summary: "A plain block, with the properties every container has.", render: boxPage, category: "layout"},
		{id: "hbox", path: "/ui/hbox", title: "HBox", summary: "Children side by side, in a row.", render: hboxPage, category: "layout"},
		{id: "vbox", path: "/ui/vbox", title: "VBox", summary: "Children one under the other, in a column.", render: vboxPage, category: "layout"},
		{id: "grid-layout", path: "/ui/grid-layout", title: "Grid", summary: "Columns of the same width, fewer on a narrow screen.", render: gridLayoutPage, category: "layout"},
		{id: "stack", path: "/ui/stack", title: "Stack", summary: "A column with the spacing of the scale, a row from a breakpoint on.", render: stackPage, category: "layout"},
		{id: "center", path: "/ui/center", title: "Center", summary: "What it holds, in the middle of its room.", render: centerPage, category: "layout"},
		{id: "spacer", path: "/ui/spacer", title: "Spacer", summary: "The empty room that pushes what follows to the other end.", render: spacerPage, category: "layout"},
		{id: "aspect-ratio", path: "/ui/aspect-ratio", title: "AspectRatio", summary: "A box that keeps its proportion at any width.", render: aspectRatioPage, category: "layout"},
		{id: "scroll-area", path: "/ui/scroll-area", title: "ScrollArea", summary: "A box that scrolls what does not fit in it.", render: scrollAreaPage, category: "layout"},
		{id: "split-pane", path: "/ui/split-pane", title: "SplitPane", summary: "Two panes and a bar the user drags between them.", render: splitPanePage, category: "layout"},
		// ---- end of layout ----

		// ---- actions ----
		// (in the order of the menu: related ones side by side)
		{id: "button", path: "/ui/button", title: "Button", summary: "What the user presses: variants, sizes, an icon and a state that follows a value.", render: buttonPage, category: "actions",
			preview: func() ui.Component { return ui.Button("Save").Variant(ui.Primary) }},
		{id: "icon-button", path: "/ui/icon-button", title: "IconButton", summary: "A button that shows only an icon, with a name for who cannot see it.", render: iconButtonPage, category: "actions"},
		// ---- end of actions ----

		// ---- forms ----
		// (in the order of the menu: related ones side by side)
		{id: "form", path: "/ui/form", title: "Form", summary: "The fields of a form, their checks and the submission.", render: formPage, category: "forms"},
		{id: "input", path: "/ui/input", title: "Input", summary: "A line of text, with its label, help, error, adornments and masks.", render: inputPage, category: "forms", old: []string{"/ui/inputs"}},
		{id: "password-input", path: "/ui/password-input", title: "PasswordInput", summary: "A password, with a button that shows it.", render: passwordInputPage, category: "forms"},
		{id: "textarea", path: "/ui/textarea", title: "TextArea", summary: "Several lines of text.", render: textAreaPage, category: "forms"},
		{id: "select", path: "/ui/select", title: "Select", summary: "One choice among a few, in the select of the browser.", render: selectPage, category: "forms"},
		{id: "number-input", path: "/ui/number-input", title: "NumberInput", summary: "A whole number inside limits.", render: numberInputPage, category: "forms", old: []string{"/ui/numbers"}},
		{id: "currency-input", path: "/ui/currency-input", title: "CurrencyInput", summary: "An amount of money, held as a whole number.", render: currencyInputPage, category: "forms"},
		{id: "fieldset", path: "/ui/fieldset", title: "Fieldset", summary: "A set of controls under one caption.", render: fieldsetPage, category: "forms", old: []string{"/ui/form-structure"}},
		{id: "form-section", path: "/ui/form-section", title: "FormSection", summary: "A part of a long form, under a heading.", render: formSectionPage, category: "forms"},
		{id: "input-group", path: "/ui/input-group", title: "InputGroup", summary: "Controls joined in one row, under one label.", render: inputGroupPage, category: "forms"},
		{id: "color", path: "/ui/color", title: "ColorPicker", summary: "A color chosen by eye, by its code or among a few.", render: colorPage, category: "forms"},
		{id: "upload", path: "/ui/upload", title: "FileUpload", summary: "Files chosen or dropped, listed before they are sent.", render: uploadPage, category: "forms"},
		// ---- end of forms ----

		// ---- selection ----
		// (in the order of the menu: related ones side by side)
		{id: "checkbox", path: "/ui/checkbox", title: "Checkbox", summary: "A yes or a no.", render: checkboxPage, category: "selection",
			preview: func() ui.Component { return ui.Checkbox(ui.NewField(ui.NewForm(), "preview", true)).Label("Accept") }},
		{id: "switch", path: "/ui/switch", title: "Switch", summary: "Something turned on or off.", render: switchPage, category: "selection",
			preview: func() ui.Component { return ui.Switch(ui.NewField(ui.NewForm(), "preview", true)).Label("Active") }},
		{id: "segmented", path: "/ui/segmented", title: "Segmented", summary: "A few joined options, of which one is always chosen.", render: segmentedPage, category: "selection"},
		{id: "radio-group", path: "/ui/radio-group", title: "RadioGroup", summary: "One choice among a few, all in view.", render: radioGroupPage, category: "selection"},
		{id: "checkbox-group", path: "/ui/checkbox-group", title: "CheckboxGroup", summary: "Several choices among a few, held as a list.", render: checkboxGroupPage, category: "selection"},
		{id: "combobox", path: "/ui/combobox", title: "Combobox", summary: "One choice among many, typed or picked.", render: comboboxPage, category: "selection", old: []string{"/ui/choices", "/ui/pickers"}},
		{id: "multi-select", path: "/ui/multi-select", title: "MultiSelect", summary: "Several choices among many, each a chip.", render: multiSelectPage, category: "selection"},
		// ---- end of selection ----

		// ---- dates ----
		// (in the order of the menu: related ones side by side)
		{id: "calendar", path: "/ui/calendar", title: "Calendar", summary: "A month in the page, for a date that is always in sight.", render: calendarPage, category: "dates", old: []string{"/ui/dates"}},
		{id: "date-picker", path: "/ui/date-picker", title: "DatePicker", summary: "A date typed or picked in a calendar.", render: datePickerPage, category: "dates"},
		{id: "date-range-picker", path: "/ui/date-range-picker", title: "DateRangePicker", summary: "The two dates of a period, with ready-made periods.", render: dateRangePickerPage, category: "dates"},
		{id: "month-picker", path: "/ui/month-picker", title: "MonthPicker", summary: "A month of a year.", render: monthPickerPage, category: "dates"},
		{id: "year-picker", path: "/ui/year-picker", title: "YearPicker", summary: "A year.", render: yearPickerPage, category: "dates"},
		{id: "time-picker", path: "/ui/time-picker", title: "TimePicker", summary: "A time of day, typed or picked from a list.", render: timePickerPage, category: "dates"},
		{id: "date-time-picker", path: "/ui/date-time-picker", title: "DateTimePicker", summary: "A date and a time on one field.", render: dateTimePickerPage, category: "dates"},
		// ---- end of dates ----

		// ---- data ----
		// (in the order of the menu: related ones side by side)
		{id: "table", path: "/ui/table", title: "Table", summary: "Rows and columns with sorting and paging.", render: tableComponent, category: "data"},
		{id: "grid", path: "/ui/grid", title: "DataGrid", summary: "Pinned columns, selection, expandable rows and cards.", render: gridComponent, category: "data"},
		{id: "chart", path: "/ui/chart", title: "Chart", summary: "Lines, areas, bars, pies and radar webs that follow their values, drawn as SVG.", render: chartPage, category: "data", pkg: "ui/chart"},
		{id: "line-chart", path: "/ui/line-chart", title: "LineChart", summary: "Lines and areas of values over a sequence.", render: lineChartPage, category: "data", pkg: "ui/chart"},
		{id: "bar-chart", path: "/ui/bar-chart", title: "BarChart", summary: "Bars, side by side or stacked, standing or lying.", render: barChartPage, category: "data", pkg: "ui/chart"},
		{id: "pie-chart", path: "/ui/pie-chart", title: "PieChart", summary: "The parts of a whole, as a pie or a donut.", render: pieChartPage, category: "data", pkg: "ui/chart"},
		{id: "radar-chart", path: "/ui/radar-chart", title: "RadarChart", summary: "Several measures of a few subjects, drawn as a web.", render: radarChartPage, category: "data", pkg: "ui/chart"},
		{id: "spark-chart", path: "/ui/spark-chart", title: "SparkChart", summary: "A small line beside a number.", render: sparkChartPage, category: "data", pkg: "ui/chart"},
		{id: "log", path: "/ui/log", title: "LogView", summary: "The last lines of a log, followed, searched and copied.", render: logPage, category: "data"},
		{id: "source", path: "/ui/source", title: "SourceView", summary: "A file or another text as it is written, to read, select and copy.", render: sourcePage, category: "data"},
		{id: "tree", path: "/ui/tree", title: "Tree", summary: "A hierarchy that expands, with keyboard navigation.", render: treeComponent, category: "data"},
		{id: "virtual", path: "/ui/virtual", title: "VirtualList", summary: "Thousands of rows, only the ones in view built.", render: virtualPage, category: "data"},
		{id: "dataview", path: "/ui/dataview", title: "DataView", summary: "Column filters, several orders, pages and totals over rows in memory.", render: dataViewPage, category: "data"},
		{id: "remote", path: "/ui/remote", title: "RemoteView", summary: "Pages or endless scrolling over a list the server searches and sorts.", render: remotePage, category: "data"},
		{id: "pagination", path: "/ui/pagination", title: "Pagination", summary: "The pages of a list: previous and next, or numbers to go to.", render: paginationComponent, category: "data",
			preview: func() ui.Component { return ui.Pagination(reactive.NewSignal(2), reactive.NewSignal(5)) }},
		{id: "pager", path: "/ui/pager", title: "Pager", summary: "The pages of a long list, with their size and the count of items.", render: pagerPage, category: "data"},
		// ---- end of data ----

		// ---- display ----

		{id: "alert", path: "/ui/alert", title: "Alert", summary: "A message in the page: information, success, warning or error.", render: alertPage, category: "display", old: []string{"/ui/display"}},
		{id: "card", path: "/ui/card", title: "Card", summary: "A surface with a border, for what belongs together.", render: cardPage, category: "display"},
		{id: "list", path: "/ui/list", title: "List", summary: "Records one under the other, with an icon, two lines and actions.", render: listPage, category: "display"},
		{id: "key-values", path: "/ui/key-values", title: "KeyValues", summary: "The facts of a record: names and their values.", render: keyValuesPage, category: "display"},
		{id: "badge", path: "/ui/badge", title: "Badge", summary: "A small label for a status or a count.", render: badgePage, category: "display",
			preview: func() ui.Component { return ui.Badge("active").Variant(ui.Success) }},
		{id: "dot", path: "/ui/dot", title: "Dot", summary: "A small colored mark for a state.", render: dotPage, category: "display"},
		{id: "chip", path: "/ui/chip", title: "Chip", summary: "A short label with an icon or a count, that may be pressed as a filter.", render: chipPage, category: "display",
			preview: func() ui.Component { return ui.Chip("Users").Count(14) }},
		{id: "avatar", path: "/ui/avatar", title: "Avatar", summary: "A person, by initials or by a picture.", render: avatarPage, category: "display",
			preview: func() ui.Component { return ui.Avatar("Ana Lima") }},
		{id: "spinner", path: "/ui/spinner", title: "Spinner", summary: "A sign that work is going on.", render: spinnerPage, category: "display",
			preview: func() ui.Component { return ui.Spinner("Loading") }},
		{id: "progress-bar", path: "/ui/progress-bar", title: "ProgressBar", summary: "How much of a piece of work is done.", render: progressBarPage, category: "display"},
		{id: "skeleton", path: "/ui/skeleton", title: "Skeleton", summary: "A grey shape in the place of what is loading.", render: skeletonPage, category: "display",
			preview: func() ui.Component { return ui.Skeleton().Width(ui.Px(96)).Height(ui.Px(14)) }},
		{id: "empty-state", path: "/ui/empty-state", title: "EmptyState", summary: "What a list shows when it has nothing to show.", render: emptyStatePage, category: "display"},
		{id: "divider", path: "/ui/divider", title: "Divider", summary: "A line between two parts of a page.", render: dividerPage, category: "display"},
		{id: "icons", path: "/ui/icons", title: "Icons", summary: "The icons of the library, and how to draw your own.", render: iconsPage, category: "display"},
		{id: "accordion", path: "/ui/accordion", title: "Accordion", summary: "Sections that open and close.", render: accordionModelPage, category: "display"},
		// ---- end of display ----

		// ---- navigation ----
		// (in the order of the menu: related ones side by side)
		{id: "menu", path: "/ui/menu", title: "Menu", summary: "The items of a menu: actions, keys, separators.", render: menuPage, category: "navigation"},
		{id: "menu-bar", path: "/ui/menu-bar", title: "MenuBar", summary: "A bar of menus, with menus inside menus.", render: menuBarPage, category: "navigation", old: []string{"/ui/menus"}},
		{id: "context-menu", path: "/ui/context-menu", title: "ContextMenu", summary: "A menu at the point of a click with the secondary button.", render: contextMenuPage, category: "navigation"},
		{id: "sub-menu", path: "/ui/sub-menu", title: "SubMenu", summary: "A menu inside a menu.", render: subMenuPage, category: "navigation"},
		{id: "tabs", path: "/ui/tabs", title: "Tabs", summary: "Panels switched by a row of tabs.", render: tabsComponentPage, category: "navigation"},
		{id: "stepper", path: "/ui/stepper", title: "Stepper", summary: "The steps of a task, in order.", render: stepperPage, category: "navigation"},
		{id: "palette", path: "/ui/palette", title: "CommandPalette", summary: "A dialog where the user types to find a command.", render: palettePage, category: "navigation"},
		{id: "shortcut", path: "/ui/shortcut", title: "Shortcut", summary: "Keys heard anywhere in the page.", render: shortcutPage, category: "navigation"},
		{id: "skip-link", path: "/ui/skip-link", title: "SkipLink", summary: "A link for the keyboard that jumps to the content.", render: skipLinkPage, category: "navigation", pkg: "ui/admin"},
		// ---- end of navigation ----

		// ---- feedback ----

		{id: "toaster", path: "/ui/toaster", title: "Toaster", summary: "Messages that appear over the page and go away.", render: toasterPage, category: "feedback", old: []string{"/ui/feedback"}},
		{id: "confirm-dialog", path: "/ui/confirm-dialog", title: "ConfirmDialog", summary: "A question that waits, before what cannot be undone.", render: confirmDialogPage, category: "feedback"},
		// ---- end of feedback ----

		// ---- overlays ----
		// (in the order of the menu: related ones side by side)
		{id: "dialog", path: "/ui/dialog", title: "Dialog", summary: "A question or a short task, answered before going back to the page.", render: dialogPage, category: "overlays", old: []string{"/ui/overlays"}},
		{id: "form-dialog", path: "/ui/form-dialog", title: "FormDialog", summary: "A form in a dialog that waits for the server.", render: formDialogPage, category: "overlays"},
		{id: "drawer", path: "/ui/drawer", title: "Drawer", summary: "A panel from any edge of the viewport, for a form or the details of a record.", render: drawerPage, category: "overlays", old: []string{"/ui/windows"}},
		{id: "dropdown", path: "/ui/dropdown", title: "Dropdown", summary: "A button that opens a menu of actions.", render: dropdownPage, category: "overlays"},
		{id: "popover", path: "/ui/popover", title: "Popover", summary: "A panel beside its button, for content richer than a menu.", render: popoverPage, category: "overlays"},
		{id: "tooltip", path: "/ui/tooltip", title: "Tooltip", summary: "A short text that explains a control, on hover and on focus.", render: tooltipPage, category: "overlays"},
		{id: "bottom-sheet", path: "/ui/bottom-sheet", title: "BottomSheet", summary: "A sheet at the bottom edge that the user drags away.", render: bottomSheetPage, category: "overlays"},
		{id: "window", path: "/ui/window", title: "Window", summary: "Windows that float over the page, moved and resized.", render: windowPage, category: "overlays"},
		// ---- end of overlays ----

		// ---- typography ----
		// (in the order of the menu: related ones side by side)
		// ---- end of typography ----

		// ---- administration ----
		// (in the order of the menu: related ones side by side)
		{id: "heading", path: "/ui/heading", title: "Heading", summary: "Titles of a page and of its parts.", render: headingPage, category: "typography"},
		{id: "text", path: "/ui/text", title: "Text", summary: "A piece of text, fixed or following a value.", render: textPage, category: "typography"},
		{id: "sidebar", path: "/ui/sidebar", title: "Sidebar", summary: "The region of the navigation: collapsed to icons, on either side, a drawer on a phone.", render: sidebarPage, category: "administration", pkg: "ui/admin", old: []string{"/ui/admin"}},
		{id: "app-bar", path: "/ui/app-bar", title: "AppBar", summary: "The bar at the top, and the regions of a page.", render: appBarPage, category: "administration", pkg: "ui/admin"},
		{id: "page-header", path: "/ui/page-header", title: "PageHeader", summary: "The title of a screen and its actions.", render: pageHeaderPage, category: "administration", pkg: "ui/admin"},
		{id: "nav-menu", path: "/ui/nav-menu", title: "NavMenu", summary: "Links and groups of links, with the current page marked.", render: navMenuPage, category: "administration", pkg: "ui/admin"},
		{id: "breadcrumb", path: "/ui/breadcrumb", title: "Breadcrumb", summary: "The trail of pages that leads to the current one.", render: breadcrumbPage, category: "administration", pkg: "ui/admin"},
		{id: "user-menu", path: "/ui/user-menu", title: "UserMenu", summary: "The avatar and the name of the user, opening a menu.", render: userMenuPage, category: "administration", pkg: "ui/admin"},
		{id: "notification-bell", path: "/ui/notification-bell", title: "NotificationBell", summary: "A bell with the number of unread notifications.", render: notificationBellPage, category: "administration", pkg: "ui/admin"},
		{id: "workspace", path: "/ui/workspace", title: "Workspace", summary: "Each open screen in a tab that keeps its state.", render: workspacePage, category: "administration", pkg: "ui/admin"},
		// ---- end of administration ----

	}},
	{"guides", "Guides", "What an application needs around its screens, one task at a time.", []entry{
		{id: "forms", path: "/forms", title: "Forms", summary: "Fields, validation and submission.", render: formsPage},
		{id: "data", path: "/data", title: "Data and JSON", summary: "Requests, cancellation and asynchronous loads.", render: dataPage},
		{id: "network", path: "/network", title: "Network", summary: "Whether there is a network, and whether a server answers.", render: networkPage},
		{id: "storage", path: "/storage", title: "Storage", summary: "Preferences and data kept in the browser, in boxes and in a database.", render: storagePage},
		{id: "translations", path: "/translations", title: "Translations", summary: "The texts of the application in several languages, changed while it runs.", render: translationsPage},
		{id: "localization", path: "/localization", title: "Localization", summary: "What the components say, and how dates and numbers are written.", render: localePage},
		{id: "pwa", path: "/pwa", title: "Installing and working offline", summary: "An application that installs, opens without a network and updates itself safely.", render: pwaPage},
		{id: "accessibility", path: "/accessibility", title: "Accessibility", summary: "What the components do for you, and what was not tested.", render: accessibility},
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

// area is one of the few places of the tutor, chosen at the top of every
// page: the menu at the side lists only the parts of the one that is open.
type area struct {
	id, title string
	// home is the page an area opens at.
	home  string
	parts []string
}

// The areas, in the order of the bar: learning in sequence, looking a
// component up, getting a task done, and checking a detail.
var areas = []area{
	{"learn", tr0("Learn"), "/", []string{"start", "first", "course", "fundamentals"}},
	{"components", tr0("Components"), "/library", []string{"library"}},
	{"guides", tr0("Guides"), "/forms", []string{"guides", "recipes"}},
	{"reference", tr0("Reference"), "/cli", []string{"reference"}},
}

// areaOf is the area a page is in: the first, for an address of no page.
func areaOf(path string) area {
	if p := partOf[path]; p != nil {
		for _, a := range areas {
			for _, id := range a.parts {
				if id == p.id {
					return a
				}
			}
		}
	}
	return areas[0]
}

// category is a part of the library: what a group of components is for.
type category struct{ id, title, summary string }

// The categories of the library, in the order of the menu.
var categories = []category{
	{"layout", "Layout", "Where things go: rows, columns, grids and the boxes around them."},
	{"actions", "Actions", "What the user presses to make something happen."},
	{"forms", "Forms", "Controls that hold a value of a form, and what groups them."},
	{"selection", "Selection", "One choice among several, or several of them."},
	{"dates", "Dates and times", "A day, a period, a month, a year and a time of day."},
	{"data", "Data", "Rows: a few in a table, thousands in a list, or pages kept by a server."},
	{"display", "Display", "Content shown, not edited: cards, badges and what opens and closes."},
	{"navigation", "Navigation", "Ways from one part of a screen, or of an application, to another."},
	{"feedback", "Feedback", "Telling the user what happened, and asking before what cannot be undone."},
	{"overlays", "Overlays", "What opens over the page: dialogs, drawers, popovers and windows."},
	{"typography", "Typography", "Text and headings, fixed or following a value."},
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
	byName [][2]string // an address by the name of a component, and where it leads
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
	var named []entry
	for i := range parts {
		p := &parts[i]
		if p.id == "library" {
			// The components are read in the order of the menu: the page
			// that lists them, then each category, in the order written
			// here, so that related components stay together.
			rank := func(e entry) int {
				for n, c := range categories {
					if c.id == e.category {
						return n
					}
				}
				return -1
			}
			sort.SliceStable(p.entries, func(a, b int) bool { return rank(p.entries[a]) < rank(p.entries[b]) })
		}
		for _, e := range p.entries {
			claim("id ", e.id, e.title)
			claim("address ", e.path, e.title)
			for _, old := range e.old {
				claim("address ", old, e.title)
			}
			if p.id == "library" && e.category != "" {
				named = append(named, e)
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
	// A component is also found by its name, as written in code, and under
	// the address of the library: /ui/datagrid and /library/grid lead to
	// /ui/grid. An address that a page already has is left to that page.
	for _, e := range named {
		for _, also := range []string{"/ui/" + strings.ToLower(e.title), "/library/" + strings.ToLower(e.title), "/library/" + e.id} {
			if _, taken := seen["address "+also]; !taken {
				seen["address "+also] = e.title
				byName = append(byName, [2]string{also, e.path})
			}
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
	for _, n := range byName {
		out = append(out, router.Redirect(n[0], n[1]))
	}
	return out
}

// ---- The menu ----

// What the user left open in the menu is kept between visits.
const menuKey = "sopro-docs-menu"

var opened = map[string]*reactive.Signal[bool]{}

// groupOf is the group of the menu a page is listed in: its category, for
// a page of the library, and its part, for any other.
func groupOf(path string) string {
	p := partOf[path]
	if p == nil {
		return ""
	}
	if p.id == "library" {
		for _, e := range p.entries {
			if e.path == path && e.category != "" {
				return "category-" + e.category
			}
		}
		return ""
	}
	return p.id
}

// loadMenu opens the groups the user had open, or, on a first visit, only
// the group of the page in the address.
func loadMenu(path string) {
	kept, visited := dom.StorageGet(menuKey)
	keep := func(id string) {
		open := visited && strings.Contains(","+kept+",", ","+id+",")
		opened[id] = reactive.NewSignal(open)
		opened[id].Subscribe(saveMenu)
	}
	for _, p := range parts {
		keep(p.id)
	}
	for _, c := range categories {
		keep("category-" + c.id)
	}
	reveal(path)
}

func saveMenu() {
	var open []string
	for id, is := range opened {
		if is.Get() {
			open = append(open, id)
		}
	}
	sort.Strings(open)
	dom.StorageSet(menuKey, strings.Join(open, ","))
}

// reveal opens the group of the menu that holds a page.
func reveal(path string) {
	if is := opened[groupOf(path)]; is != nil {
		is.Set(true)
	}
}

// menu lists the parts of an area and their pages; in the area of the
// components, the categories and theirs. With a filter, it lists the pages
// of the whole tutor whose title contains it, whatever is open.
func menu(in area, query string) core.Component {
	var groups []core.Component
	group := func(id, title string, entries []entry) {
		var items []core.Component
		for _, e := range entries {
			if ui.ContainsFold(e.name(), query) {
				items = append(items, admin.NavItem(e.name(), e.path))
			}
		}
		if len(items) == 0 {
			return
		}
		g := admin.NavGroup(tr(title), items...).Icon(partIcon(id))
		if query == "" {
			g.Open(opened[id])
		}
		groups = append(groups, g)
	}
	for _, p := range parts {
		if query == "" && areaOf(p.entries[0].path).id != in.id {
			continue
		}
		if p.id != "library" || query != "" {
			group(p.id, p.title, p.entries)
			continue
		}
		// The components: the page that lists them all, then a group for
		// each category.
		groups = append(groups, admin.NavItem(p.entries[0].name(), p.entries[0].path).Icon(icons.Grid()))
		for _, c := range categories {
			var of []entry
			for _, e := range p.entries {
				if e.category == c.id {
					of = append(of, e)
				}
			}
			group("category-"+c.id, c.title, of)
		}
	}
	if len(groups) == 0 {
		return ui.Box(ui.Text(tr("No page matches.")).Muted()).Padding(8).Attr("data-testid", "no-match")
	}
	return admin.NavMenu(groups...).Label(tr("Documentation")).Current(app.Path()).OnNavigate(navigate)
}

// areaLinks is the areas of the tutor as links, the one that is open
// marked. It is in the bar at the top and, on a phone, in the menu.
func areaLinks(testID string) core.Component {
	return core.Func(func(ctx *core.Context) core.Component {
		current := reactive.NewComputed(ctx.Scope(), func() string { return areaOf(app.Path().Get()).id }, app.Path())
		return core.Switch(current, func(now string) core.Component {
			nav := html.El("nav").Class("doc-areas").Attr("aria-label", tr("Areas of the documentation")).Attr("data-testid", testID)
			for _, a := range areas {
				link := pageLink(a.home, html.Text(tr(a.title))).Class("doc-area")
				if a.id == now {
					link.Attr("aria-current", "true")
				}
				nav.Add(link)
			}
			return nav
		})
	})
}

// partIcon is the icon of a part of the tutor, which is what a collapsed
// menu shows of it.
func partIcon(id string) core.Component {
	switch id {
	case "start":
		return icons.Home()
	case "first", "course":
		return icons.Book()
	case "fundamentals":
		return icons.Code()
	case "guides":
		return icons.Folder()
	case "library":
		return icons.Grid()
	case "recipes":
		return icons.Pencil()
	}
	switch strings.TrimPrefix(id, "category-") {
	case "layout":
		return icons.Grid()
	case "actions":
		return icons.Plus()
	case "forms":
		return icons.Pencil()
	case "selection":
		return icons.Check()
	case "dates":
		return icons.Calendar()
	case "data":
		return icons.Chart()
	case "display":
		return icons.File()
	case "navigation":
		return icons.Menu()
	case "feedback":
		return icons.Bell()
	case "overlays":
		return icons.Copy()
	case "typography":
		return icons.Book()
	case "administration":
		return icons.Users()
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
	default:
		trail = append(trail, admin.Crumb(tr(p.title), "/library"), admin.Crumb(tr(categoryOf(e.category).title), ""))
	}
	trail = append(trail, admin.Crumb(e.name(), e.path))
	return ui.Box(admin.Breadcrumb(trail...).Label(tr("Where this page is")).OnNavigate(navigate)).
		Attr("data-testid", "crumbs")
}

// pager is the links to the pages before and after a page.
func allPages() []entry { return pages }

func pager(e entry) ui.Component {
	var links []ui.Component
	// The pages of the area, in the order of its menu: the links do not
	// lead from one area into another.
	var pages []entry
	for _, f := range allPages() {
		if areaOf(f.path).id == areaOf(e.path).id {
			pages = append(pages, f)
		}
	}
	for i, f := range pages {
		if f.path != e.path {
			continue
		}
		if i > 0 {
			prev := pages[i-1]
			links = append(links, ui.Button(tr("Previous:")+" "+prev.name()).Icon(icons.ChevronLeft()).
				OnClick(func() { navigate(prev.path) }))
		}
		links = append(links, ui.Spacer())
		if i < len(pages)-1 {
			next := pages[i+1]
			links = append(links, ui.Button(tr("Next:")+" "+next.name()).Variant(ui.Primary).Attr("data-testid", "next").
				OnClick(func() { navigate(next.path) }))
		}
	}
	return ui.HBox(links...).Gap(8).Wrap().Class("doc-turn")
}

// cards links to pages, each with its summary.
func cards(entries []entry) *html.Element {
	grid := html.Div().Class("doc-cards")
	for _, e := range entries {
		title := said(e.title)
		if e.category != "" {
			title = html.Code(html.Text(e.title))
		}
		card := pageLink(e.path).Class("doc-card")
		if e.preview != nil {
			// What is in the preview is looked at, not used: a control in
			// it would be a control inside a link.
			card.Add(html.Span(e.preview()).Class("doc-card-preview").Attr("aria-hidden", "true").Attr("inert", ""))
		}
		grid.Add(card.Add(
			html.Span(title).Class("doc-card-title"),
			html.Span(said(e.summary)).Class("doc-card-text"),
		))
	}
	return grid
}

// libraryPage is every component, by category and by name: a field finds
// one by what is typed, and each leads to its page.
func libraryPage() ui.Component {
	query := reactive.NewSignal("")
	find := html.Input("search").Class("sopro-input", "doc-find").Attr("data-testid", "find-component").
		On("input", func(e dom.Event) { query.Set(e.Value()) })
	return page("All components",
		"Every component of Sopro, by what it is for and in alphabetical order. Each page shows the component running, the code of what you see, and its properties, methods and events.",
		core.Func(func(ctx *core.Context) core.Component {
			name := reactive.NewComputed(ctx.Scope(), func() string { return tr("Find a component by its name") }, i18n.Language())
			return find.BindAttr("placeholder", name).BindAttr("aria-label", name)
		}),
		core.Switch(i18n.Language(), func(string) core.Component {
			return core.Switch(query, func(q string) core.Component {
				list := html.Div().Class("doc-catalog").Attr("data-testid", "catalog")
				shown := 0
				for _, c := range categories {
					var in []entry
					for _, e := range pages {
						if e.category == c.id && ui.ContainsFold(e.title, q) {
							in = append(in, e)
						}
					}
					if len(in) == 0 {
						continue
					}
					shown++
					sort.Slice(in, func(i, j int) bool { return strings.ToLower(in[i].title) < strings.ToLower(in[j].title) })
					list.Add(html.El("section",
						html.H2(html.Text(tr(c.title))).Class("sopro-heading", "doc-catalog-title"),
						html.P(html.Text(tr(c.summary))).Class("doc-muted"),
						cards(in),
					).Attr("data-category", c.id))
				}
				if shown == 0 {
					return html.P(html.Text(tr("No component has this name."))).Class("doc-muted").Attr("data-testid", "no-component")
				}
				return list
			})
		}),
	)
}
