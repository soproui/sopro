# Changelog

Sopro is experimental: until v1.0 any release may change any API. Changes that break applications are listed under "Changed" from v0.1.0 on.

## v0.4.8 — 2026-12-31

What the first real application found in use: a number changed by the wheel, a button that lost the first click, a list over the field above, and a new version that was not told.

### Added

- `ui.SourceView`: a text as it is written, such as a configuration file, to read, select and copy, with letters of one width and lines that do not wrap. `OnCopy` tells the application whether the browser copied.
- `dom.RefuseClipboard`, for native tests: copying fails, as in a browser that does not allow it.

### Changed

- The list of a `Combobox` or `MultiSelect` opens under its control, and is shorter when there is less room; the content of a dialog scrolls to make some. It goes up only when there is no room under it, and then the label stays in sight. Before, it went up as soon as it did not fit whole, over the field above.

### Fixed

- The wheel of the mouse no longer changes the value of a `NumberInput` that has the focus: the page scrolls.
- The buttons of a `FormDialog`, the one that closes a `Dialog` or `Drawer`, and `SubmitButton` answer to the first click. Leaving the field showed or cleared its message when the press began, which moved the button from under the pointer. Giving up no longer shows the message for a moment, nor on the next opening.
- `pwa.Update` is told of a new version to a page that was loaded again while that version was still arriving. Such a page did not learn of it until the application was opened again.

## v0.4.7 — 2026-12-29

What a first real application missed: the client, the language and the tools; forms and dialogs; cards and lists; the grid, the log and the charts; and the frame of an administrative application.

### Added

- `client.Events` reads a stream of server-sent events and opens it again when it falls.
- `Client.OnResponse` sees the status and the headers of every answer; `dom.Cookie` reads a cookie. `StatusError` also reads the `errors` object, with a list for each field.
- `Resource.Refresh` and `Refreshing`: load again without leaving the state `Ready`.
- `File.Text`, `File.TextAs` and `File.Bytes` read a file the user chose.
- `DataGridFunc`, `TableFunc`, `VirtualListFunc`, `core.ForFunc` and `core.SwitchFunc`, for data that cannot be compared with `==`.
- `RouteDef.RemountOn` and `Router.SetQuery`.
- `ui.FormatNumber`, `FormatDate`, `FormatDateTime`, `ParseTime` and `Below`; `DataView.Int64` and `Decimal`.
- `pwa.AutoUpdate` keeps an application on its newest build.
- Package `serve`: `serve.FS` answers with a build embedded in a Go program.
- `sopro generate codec` writes maps with text keys, and the tag option `null`.
- `sopro dev -load-time 4s` makes the application arrive slowly, to look at the splash screen.
- `ui.FormDialog`: a form in a dialog, busy while it is sent, which closes when the server accepts it and shows what the server refused.
- `ui.PasswordInput`: a password with a button that shows it.
- `ConfirmDialog.Wait` keeps the question open until the server answers; `Typed` and `TypedOf` ask for a name before the button works.
- `Dialog`: `Width`, `Icon`, `TitleOf` and `Persistent`, one that only the application closes. `Drawer`: `Icon`, `TitleOf` and `Docked`, a column beside the page from a breakpoint on.
- `Button.Busy`, `LabelOf` and `HeadingOf`; `Disabled` may be called more than once, and any of the values disables it.
- `Combobox.Free` and `MultiSelect.Free` take what was typed.
- `OptionsOf` for `Select`, `RadioGroup` and `CheckboxGroup`; `Select.Empty`; `RadioGroup.Extra`; `TreeOf`, a tree whose items change.
- `LabelOf`, `PlaceholderOf`, `HideLabel` and `Autofocus` for fields; `OnEnter`; `NumberInput.EmptyAt`; `Switch.Variant`; `Chip.Attr`; `Form.ClearError`.
- `Locale.ShowPassword` and `TypeToConfirm`.
- `Card`: `Title`, `Subtitle`, `Icon`, `Actions`, `Footer`, `Gap`, `Flush`, `Collapsible` below a breakpoint, and `Href` or `OnClick` for one that is pressed as a whole.
- `ui.List`, items with a second line, something at each end, and a click or a link; `ui.KeyValues`, names and values to read; `ui.Segmented`, joined options of which one is always chosen.
- `Alert.Title` and `Icon`; `ProgressBar.Variant`, `Thresholds` and `Indeterminate`; `Button.Block`, `AlignStart` and a tone for a ghost button; `Heading.Size`; `Avatar.Icon`, `Square` and `Variant`; `MenuLabel`; `Subtitle`, `Leading` and `Trailing` of an `AccordionItem`.
- `FilterText`: `Icon`, `Clearable`, `Width`, `MinWidth`, `MaxWidth`, `Grow` and `Class`.
- `ui/icons` has 115 icons.
- `DataGrid`: `OnRowClick`, `RowClass`, `Current`, which marks the record open beside the grid, and `ToolbarRow`; `ui.RowMenu` gives each row a menu.
- `Log.Replace` and `Log.Tail`, with `ui.LogLines`, for a source that is read whole or by its last lines.
- Charts: `Series.Color`, `AtLeast` and `Window`.
- `CommandPalette`: `Placeholder`, `Grouped` and `Footer`.
- `Combobox.SearchPages` and `MultiSelect.SearchPages` ask the server for the next page as the user reaches the end of the list.
- `Dropdown.Variant` and `Outlined`.
- `ui.SetThemes`: a theme for the light and another for the dark. `Theme.Apply` puts a theme on an element.
- `Sidebar`: `Scheme`, `Theme`, `Class`, `Attr`, `ExpandOnHover` and `Remember`. `NavMenu.Size`.
- `admin.BottomNav`, the navigation of a phone, and `admin.NavAction`, an item that does something instead of going somewhere.
- `AppBar.Busy` shows a line while the page waits, and `Client.Busy` says when it does.
- `ConfirmDialog`: `LabelsOf`, `Variant`, `Disabled`, `Icon`, `CloseLabel`, and for `Typed` the methods `IgnoreCase` and `TypedLabel`. `FormDialog`: `LabelsOf`, `Variant`, `Disabled` and `CloseLabel`. `ui.ErrKeepOpen` leaves either open without a message.
- `Drawer.Sticky` keeps a docked drawer in view, with a scroll of its own; `Drawer.Class`.
- `Combobox.OptionsOf` and `MultiSelect.OptionsOf`. `Width` and `Grow` for every field.
- `Card.SubtitleOf` and `Open`, the signal of a card that closes; `Alert.TitleOf`; `ListItem.Beside`, `Under` and `End`; `Text.Caption`; `Button.IconBelow`, only the icon on a narrow viewport.
- `ui.Fragment`, several components as one without a box, and `As`, the tag of any container.
- `DataGrid`: `OnRowClickIf`, for the rows that open something; `GridColumn.CardTitle` and `CardSkipEmpty`, and `CardsSkipEmpty`.
- `Resource.RefreshThen`, `OnRefreshError`, `Quiet` and `LastError`. `Router.PushQuery`.
- `ui.FormatTime`, `FormatTimeSeconds`, `FormatDateTimeSeconds`, `FormatWeekday` and `FormatNumberUpTo`; `dom.Now`; `DateLocale.DayNames`.
- `Button` and `Dropdown` have a look for `Success`, `Warning` and `Info`, also with `Outlined`; they drew the default one, and so did `ConfirmDialog.Variant(ui.Warning)`.
- `Theme.FontMono`. `Scheme.Apply` puts a scheme on an element.
- `serve.Missing` answers while a build has no `index.html`.
- `File.Text`, `TextAs` and `Bytes` return a function that gives up.

### Changed

- `static/` takes `.ttf` and `.otf`, and the icon of the page is also looked for in `static/icons/`.
- `sopro build` warns when it is not of the release the application uses.
- `sopro dev` removes the service worker a build had left at the same address.
  Chrome may take half a minute to do it.
- `Form.SetError` shows the message of a field the form does not have without the name of the field before it.
- The messages of a `Toaster` are shown over an open dialog.
- The width of a `Dialog` or `Drawer` counts its border: 400 pixels are 400, and not 402.
- `Card`, `Alert` and `FilterText` return types of their own. An `Alert` no longer has the methods `Variant` and `Size`: its variant is the first argument.
- `chart.Series` has a field that is not exported: a literal without the names of its fields stops compiling. Use `chart.Of`.
- An item of a `NavMenu` without an icon shows its first letter only in a collapsed sidebar, and a long name takes two lines.
- `Gap` of `admin.Content` stacks what is in it.
- A part of the page with its own scheme has the theme `SetThemes` gave to that scheme. `SetThemes` leaves out a color the document already has, so that its shades do not move.
- A `ToolbarRow` with nothing but a `SelectionBar` is always there, and says that none is selected: the rows no longer move when the first one is.
- A `FormDialog` hangs from the top of the window, and in a dialog the message of a field keeps its room once shown: what is below no longer moves while the user corrects it.
- The list of a `Combobox` in a dialog leaves the buttons at the bottom in reach. A second press on a `MultiSelect` puts its list away.
- The messages of a `Toaster` are not over the buttons of an open drawer.
- A collapsed sidebar shown whole over the page has a line on the side of the content.

### Fixed

- `dom.CopyText` works in a page over plain HTTP.
- `sopro build -precompress` leaves hidden files alone.
- `FilterText` with an icon no longer grows in height inside a `VBox`.
- In Safari an installed application at times never learned that it was ready to work without a network, because the page waited for a registration that Safari did not answer before speaking to its service worker.

## v0.4.6 — 2026-12-27

A page for each component, with what it can do, and the shared styles brought back in line with the design boards.

### Added

- The tutor has a page for each component, related ones side by side in the menu. Each shows its capabilities one by one, with a live example and its code, and most have a playground that turns them on and off.
- New pages: Spacer, IconButton, Form, LineChart, BarChart, PieChart, RadarChart, SparkChart, Pager, Dot, Icons, Menu, SkipLink, PageHeader, Heading and Text. All in English, Spanish and Brazilian Portuguese.
- A test that fails when a method in the table of a component's page is in none of its examples.

### Changed

- Tables and data grids have a surface and a stronger header. Selected rows, tree items, times, command palette entries and line tabs carry a 3px mark.
- Date and time buttons sit inside the outline of their control; the list of times scrolls and marks the chosen one.
- Badges, chips, table headers, step numbers and notification counts follow the 12/16 text size. A narrow `Pager` shows fewer controls.

### Fixed

- On a touched screen, a step of a `Stepper` that shows only its number answers on 44px; it was 38px wide.

## v0.4.5 — 2026-12-27

The log of a server, and an example of an administrative application as a whole.

### Added

- `ui.LogView` shows the last lines of a `ui.Log`, creating only the ones in view. It follows the lines that arrive while the reader is at the end, stays where it is when they scroll up and counts the new ones, searches, filters by level and copies the lines shown.
- `examples/console`: an administrative application for an invented directory and file server, with a dashboard, a directory, files and permissions, shares and the server. It runs with data in memory and is part of the browser tests.
- `Locale.LogLevels`, `LogToEnd`, `LogNewLines`, `Copy` and `Copied`, in English, Brazilian Portuguese and Spanish. A locale written by an application that does not have them shows them in English.

### Changed

- `sopro build` gives TinyGo goroutines a stack of 320 KB instead of 256 KB, because mounting a page of the tutor came to need more than a quarter of the old size ([ADR 0008](docs/adr/0008-the-callback-stack-is-320-kb.md)). Build again to get it.

## v0.4.4 — 2026-12-27

A tree that is filled as it is opened, and an address that keeps what a page has open.

### Added

- `Tree` loads children on demand: a node marked `Lazy` asks the function given to `Load` for them when it first opens, shows a spinner while it waits, and on an error says it under the node with a button to try again. An empty answer makes the node a leaf, and what was asked is canceled when the tree leaves the page.
- `Tree.Opened` binds the open items to a list, both ways. An item that is not loaded yet opens when it arrives.
- `Tree.Menu` gives each item a menu of its own, asked with the ID of the item.
- `ContextMenu.Items` asks the items at each opening, so that they depend on what was clicked; with none, the browser's menu is left alone.
- `router.Query` and `router.QueryList` are a parameter of the query as a signal, both ways. Setting one replaces the history entry.
- `Locale.Retry`, in English, Brazilian Portuguese and Spanish. A locale written by an application shows an empty button until it has it.

## v0.4.3 — 2026-12-27

Charts, and a reading taken again and again: what a panel of a server needs.

### Added

- `ui/chart`, a package of its own: `chart.Line` and `chart.Bar` draw one or several series as SVG built by Sopro, with no library loaded; bars stand or lie on their side (`Horizontal`), side by side or one on top of the other (`Stacked`). `chart.Pie` cuts a circle by the share of each value and lists the slices beside it with value and share, and `Donut` opens its middle and writes the sum there. `chart.Radar` is a web with an axis for each name and a shape for each series. `chart.Spark` is a line with no axes to put beside a number. Every chart answers the pointer: a rule and a lit point on each line, a band behind the bars of a value, the slice of a pie brought forward with its row in the list and written in the middle of a donut, the nearest axis of a radar, and the other series faded while one is pointed at in the legend. A chart comes in moving, once, unless the system asks for less motion. A chart follows its values (`chart.Of` takes a signal, `chart.Push` adds a reading and drops the oldest), and only the shape that changed is written again. `Range`, `Unit`, `Format`, `Labels`, `LabelsOf`, `Area` and `Height` set what it shows. The pointer, and the arrows when the chart has the focus, show the values of one point. The colors of the series are `--sopro-chart-1` to `--sopro-chart-6`. An application that does not import the package does not pay for it.
- `ui.Every(scope, ms, fn)` calls a function every so often until its scope ends, and not while the page is out of sight.
- The tutor has a page for `Chart`.

## v0.4.2 — 2026-12-27

The first of the releases that fill what an administrative product asked of Sopro and did not find: small pieces that many screens use.

### Added

- `Chip`: a short label in a box of its own, with `Variant`, `Icon`, `Count` and `CountOf`. `Selected` makes it a button that turns on and off, `Choice` one of a set of which one is picked, as the filters over a list are, and `OnRemove` gives it a button that takes it away. The chips of `MultiSelect` are drawn by the same styles.
- `Badge(...).Dot()`: a point of the color of the badge before its text. `Dot(variant)` is the point alone, to mark a state beside the words that say it.
- `Button(...).Outlined()`: a variant as a line and a text over the surface, for `Primary` and `Danger`. It is how an action that destroys is drawn beside a safer one.
- `Dialog`, `Drawer` and `BottomSheet` have `Header`: what the band at the top shows in the place of the title, such as a picture, a name and a status. The title then names the dialog for assistive technology and is not drawn.
- The tutor: a page for `Chip`; in the page of `DataGrid`, a row with a picture, a title and a line under it; and a component is found by its name as written in code, so `/ui/datagrid` and `/library/tree` lead to its page.

### Changed

- A dialog is drawn as the boards of the design draw it: the title and the footer are bands of the subtle color at its edges, and only the body between them scrolls, in a `Dialog` as it already did in a `Drawer`. The elements changed with it: a `<dialog>` holds `.sopro-dialog-panel`, and that holds `.sopro-dialog-head`, `.sopro-dialog-body` and, with a footer, `.sopro-dialog-foot`, in the place of the `VBox` and the `HBox` there were. The padding of 20px is now of the body and comes from the style sheet. CSS of an application that reached into a dialog through `.sopro-v` or `.sopro-h` must name the new classes.
- `Badge` returns `*BadgeEl`, where it returned `*Widget`. The methods it had are the same; only code that named the type changes.
- The budget of the tutor is 1500 KB, where it was 1000 KB: the catalog reached it. The budgets of the applications are as they were.

## v0.4.1 — 2026-12-27

Corrections only: no new component and no new API. An audit of v0.4.0 from outside reproduced 31 defects, with 37 tests. They are fixed here, and each test stays as a regression test (`hardening_test.go` in each package).

### Changed

- Effects run in the order of what they read: a value calculated from another is up to date before any effect that reads it runs, so an effect no longer sees one value changed and another, calculated from it, still to change. Effects of the same depth run in the order they were triggered, as before.
- `reactive.Batch` whose function panics does not run the effects it triggered.
- `Scope.Dispose` is a batch: an effect triggered by a cleanup runs after everything was released, and not at all when it is of what is being disposed.
- `reactive.NewEffect` in a scope that was already disposed does not run its function.
- `core.For` leaves out the second of two items with the same key, and says so in the console, where it used to panic: data from a server must not take the screen down.
- A route with `:name(int)` matches up to 2147483647, the same under TinyGo and Go.
- `i18n.T` with a count takes the forms of a plural from the language in use before those of the first language: a `zero` written only in English is no longer shown in Portuguese.
- `sopro build -pwa`: the build a page says it is of now covers the page too.

### Fixed

- `reactive`: disposing a scope after a cleanup of one of its children panicked never returned.
- `core`: a component that, while it was mounted inside `Switch`, `If` or `For`, changed the value they follow left nodes of the old content in the page; unmounting panicked when a cleanup changed the value of an `If` beside it.
- `router`: with `Block`, the back button on a page that held nothing added an entry to the history, and the next back came to the same page; of two blockers the second was not asked when the first let the navigation through; a `+` in a path became a space.
- `DataGrid` with `EditRows`: a column hidden while its row was edited was neither checked nor saved, and one shown then was drawn empty; the row given to `save` was the one from before the list was loaded again, and the editing went on for a row that was no longer there; a row equal to the one being added was edited with it, and the row being added could be selected.
- `ReorderColumns` with `ColumnMenu`: what the user pinned was undone when a column was hidden or moved.
- `GroupTotals` before `GroupRows` showed no totals.
- `RemoteView.Endless`: `Loading` could stay true for ever after `More`.
- Forms: after `Form.Reset`, the rows of a `FieldList` were submitted without waiting for their `CheckAsync`; `Field.Rule` kept the field subscribed after `Remove`; a field disabled while its `CheckAsync` was on its way held the form back with the answer.
- `MultiSelect`, `Combobox` and `CommandPalette` kept one subscription for every chip or option ever shown, until the component left.
- `CloseTab` and `admin.Workspace` mounted the first tab for a moment when the selected one was closed, and `KeepAlive` kept it.
- `Dropdown`: the arrows went into an open `SubMenu` instead of to the next item.
- `Calendar` and `DatePicker`: an arrow onto a day that cannot be picked left the grid out of the order of Tab. The arrows now go on to the next day that can be picked.
- `Window` and `BottomSheet`: a second pointer down before the first was up left three listeners on the page.
- `Pager`: the size chosen at the start was not marked in the list; `PageSlots` panicked for a total below zero.
- `client`: `Head` and `Options` panicked on an answer that came at once; a request canceled after such an answer was still tried again; `OnError` did not see an answer that could not be decoded; `Headers.Get` did not find a name written with capitals.
- `i18n.Need` while `Set` was loading a language canceled the change.
- `network.Watch` panicked without a scope, and turned to unreachable after an answer that came at once.
- `storage.Memory().Migrate` showed its mark among the keys and ran again after `Clear`.

- A page with `admin.UserMenu` in its app bar, or with a grid as cards, grew past a narrow window when its letters were wider or its scrollbar took room, as in Chrome on Linux: the name of the user did not give way, and neither did the box that selects every row nor a long value in a card. The name is now cut with an ellipsis, and the box and the values wrap.
- `ui.ColumnFilters`, `ui.ColumnFooters` and the totals of a group lost the part of a column that has no `ID`: the column is found by its `Title`, as everywhere else.
- `Selection.Set(false, keys...)` looked for each key in the order of selection: deselecting 20,000 rows is now one pass.
- `DataView.ClearFilters` is one change: the rows are worked out once, not once for each filter.

## v0.4.0 — 2026-12-27

A tutor that teaches, in three languages, installed and read without a network, and a look of its own. The documentation was organized into four areas with a search of everything in it, a path of lessons and a page for every component; `i18n` gives an application its texts in several languages; the build writes a splash screen with the real progress of the start and, when asked, a manifest and a service worker that never mix two builds; `network` and `storage` are the platform an application that works offline stands on. The data grid became the grid of a management system: a frame, filters and a menu in its titles, groups with totals, rows edited in place, a pager. And Sopro has a visual identity: Sopro Teal, cool neutrals, corners of 4 and 6px, three densities named by the height of a control and one that follows the device, areas of touch of 44px, and a line of 3px beside where the user is. [What changes for an application written for v0.3](docs/migrating-to-v0.4.md).

### Added

- `admin.NavGroup(...).Open(signal)`: whether a group of the menu is open lives in a signal of the application, which can open the group of the current page and remember what the user opened.
- `admin.Crumb(label, "")`: a step of a breadcrumb with no address is shown as text, for a level that has no page.
- `icons.Copy()`, `icons.Check()` and `icons.Code()`.
- `ui.CommandPalette(open, label).Source(find, deps...)`: the palette shows what a function finds for what was typed, in the order it gives, and asks again when a signal it depends on changes, for results that arrive later. `Command.Detail` is a second line under the label.
- The tutor has a search of everything in it: pages, sections, the functions, methods and options of the tables, and the text around them, whatever the case and the accents. Ctrl+K or Command+K opens it, and so does a button at the top of every page; a result opens its page at its section. It looks in an index written from the source of the pages by `go run ./docs/site/indexer`, a file of 28 KB compressed that is asked for the first time the search opens.
- The directory `static` of an application accepts `.json`: data the application asks for when it needs it.
- Package `i18n`: the texts of an application in more than one language. A catalog is a JSON file for each language, asked for when the language is chosen (`i18n.Files`), with groups of keys, values put where a text says `{name}`, plurals by the rule of the language, and a part of the texts in a file of its own (`i18n.Need`). `i18n.Start` chooses the language the user chose before, or the first the browser asks for that the application has, or the default; `i18n.T` gives a text, `i18n.Text` and `i18n.Bind` give one that follows `i18n.Set` in place, and a text missing in a language comes from the first one. An application that does not import the package does not carry it.
- Package `locale/es`: the texts of the components, dates and numbers in Spanish.
- The tutor is in English, Spanish and Brazilian Portuguese. A choice at the top of every page changes the language where the reader is: the texts follow in place, so the page, where it was scrolled to and what was typed in a playground stay. It opens in the language chosen before, or in the one the browser asks for; `?lang=es` in an address opens a language for that visit only. The search has an index for each language. The pages are written once, in English: the catalog of a language gives each English text in it, `docs/site/indexer` writes the catalogs and the indexes from the source, and a test fails when a text lacks a translation. The translations were not reviewed by a person.
- `i18n.Config.Initial`: a language asked for in this visit, such as one in the address, which is not kept as the choice of the user.
- `ui.ColorPicker(color)`: a color chosen in an area of how vivid and how light it is, with a bar for the hue, a field for its code and, with `Swatches`, colors offered to pick with one click. The color is a signal that holds `#rrggbb` and follows every movement of the pointer and of the keys. `ui.ParseColor`, `ui.FormatColor` and `ui.ReadableOn`, the text color, black or white, that contrasts more with a background. Three texts were added to `Locale`.
- The tutor has a choice of colors at the top of every page: a color picker that sets the primary color of the theme while one looks, kept between visits. The dark scheme takes a lighter one of it.
- A splash screen written by the build. An application with a `splash.json` beside its main package opens with a screen that is in the page before any WebAssembly runs: a logo, a title, one of seven indicators (`linear`, `circular`, `spinner`, `dots`, `minimal`, `logo`, `terminal`), the percentage and what is going on in words, in the colors of the light and the dark scheme, leaving with a fade, a scale, a slide or at once. Its words are in the language of the reader, in English, Spanish and Portuguese, or those the file gives. A template and a stylesheet of one's own can take the place of the indicator. Every variant is about 1.2 KB compressed, and an application without the file gets none of it; `sopro build -splash none` leaves it out. Package `splash` describes the screen, for the build and for whoever shows the same one.
- The start of an application is told in the page: `data-sopro-boot` on the root is `loading`, `starting`, `ready` or `failed`, `--sopro-load-progress` is how much of the application arrived, from 0 to 1, and the event `sopro:boot` on the document carries the same with the bytes. The progress is real: bytes counted as they arrive against the size the build wrote in the page, while the browser compiles what it has, with no second download and no buffer.
- `dom.Ready()`, which `core.Mount` calls, `dom.AdoptStyles(css)` and `dom.Node.BootPreview(...)`.
- `themes.Business()` and `themes.BusinessDark()`: the look of a company system, with a blue that is not loud, cool grays, firmer borders and corners that are almost square. Its texts reach a contrast of 4.5:1.
- `icons.Book()`, `icons.Grid()` and `icons.Drop()`.
- `dom.Languages()`, the languages the user asked the browser for, and `json.Decoder.IsObject()`.
- `dom.Anchor()`, what is after the `#` of the address, and `dom.Node.ScrollIntoView()`.

- Package `network`: `network.Online()`, a reactive value that follows what the
  browser knows of the network, and `network.Watch(scope, url)`, which asks an
  address whether it answers: once, again when the network returns, on a
  schedule only when given one (`Every`), with a `Timeout` and `Check()`.
- Package `storage`: `storage.Local`, `storage.Session` and `storage.Memory`
  give a `Box`, a small store of texts under keys with a namespace, `Migrate`
  for a change of layout, `storage.Read`/`storage.Write` for JSON and
  `storage.Keep` to tie a signal to a key. `storage.Open(name)` gives a
  `Database` in IndexedDB, asynchronous, with `Get`, `Set`, `SetAll` (one
  transaction), `Delete`, `Keys(prefix)`, `Clear`, `Migrate` and `Close`.
  Failures are `storage.ErrFull` and `storage.ErrUnavailable`.
- `client`: `client.Form` sends a body as an HTML form does; `Client.Head` and
  `Client.Options` answer with the `client.Headers` of the response;
  `Client.Retry` sends again a request that got no answer (network failure,
  timeout, 502, 503 or 504), only for `GET`, `HEAD`, `OPTIONS`, `PUT` and
  `DELETE`, never for `POST`, `PATCH` or a file.
- `dom`: `Online`, `OnOnline`, `Hidden`, `BoxGet`/`BoxSet`/`BoxDelete`/`BoxKeys`,
  `OpenDatabase` and `Database`; `Request.NoStore` and `Request.WantHeaders`,
  `Response.Headers`.
- The tutor has the pages Network and Storage, and Data and JSON documents
  every method, forms and trying again.

- `DataGrid`: `Toolbar(...)` and `Footer(...)` put the tools of a list and
  its pages inside the frame of the grid; `Striped()` tints every other row,
  `Lines()` draws a line between the columns, `MaxHeight(length)` makes the
  rows scroll under titles that stay.
- `ui.Pager(page, pages)`, the pages of a long list as a management system
  shows them: first, previous, numbers, next and last; `Items(count, size)`
  adds the text "1 - 15 of 77 items" and `Sizes(size, options...)` the choice
  of the size of a page. `Pagination` stays the small one. `ui.PageSlots` is
  the rule behind the numbers. The locale gained `FirstPage`, `LastPage`,
  `ItemsPerPage`, `PageNumber` and `ItemsOf`.
- `ui.HeaderFilters(grid, filters)`: a funnel in the title of a column opens
  its filter, with a condition, a value and the buttons that apply and clear
  it, and is marked while the filter is in use. `ui.FilterByText`,
  `ui.FilterByNumber` and `ui.FilterByChoice` are the kinds of filter.
- `ui.ColumnMenu(grid)`: a menu in each title to sort the column, pin it to
  the start or the end, let it go and hide it.
- `ui.GroupRows(grid, by, values)`: a band over the titles where a title is
  dropped to group the rows by its column, and a second one to group inside
  the groups. Each group has a row with its value and its count that opens
  and closes it; the band shows the grouping and removes a column from it,
  and the menu of `ui.ColumnMenu` groups too. `ui.GroupTotals(grid, totals)`
  adds a row of totals under each group. The locale gained `GroupHint`,
  `GroupByColumn` and `Ungroup`.
- `ui.EditRows(grid, fields, save)`: a whole row edited in place. Each row
  gains a button that puts a field in every column that has a `RowField`,
  with buttons that save and cancel (Enter and Escape do the same). `Check`
  says what is wrong with a field, under it; `save` answers through `done`,
  now or when a server does, and what went wrong is shown under the row.
  The editor it returns has `Add(blank)`, for a new row from the toolbar,
  and `Edit`, `Save`, `Cancel` and `Editing`. The locale gained `EditRow`
  and `SaveRow`.
- An application that installs and works without a network, written by the
  build with no other tool. With a `pwa.json` beside its main package (name,
  colors, icons), `sopro build` writes `manifest.webmanifest` and a service
  worker, `sw.js`, and the page names them. The worker keeps every file of
  the build, each checked against the hash the build wrote, and answers
  for them without a network, at any address of the application. A newer
  build is downloaded whole in the background and offered only then; a page
  only ever reads the files of the build it started with, and the files of
  an older build go when no page reads them. Everything stays under the
  path of `-base`. An application without the file carries none of this;
  `sopro build -pwa none` leaves it out, and `sopro dev` never writes it.
- Package `pwa`: `Status()`, how far the application is from working
  without a network; `Installable()` and `Install()`; `Installed()`;
  `Update()` and `Apply()`, a newer build that waits and the start of its
  use; `Stale()`, `Check()` and `Supported()`.
- `dom.PWA(notify)`, and `bridge.For(binary, parts...)`, for the parts of
  the bridge the build decides on.
- `ui.MatchText`, and with it the filter of a `Text` field of a `DataView`,
  reads a condition written before the text: `^` starts with, `$` ends
  with, `=` is equal to, `!` does not contain.
- `icons.FirstPage()`, `icons.LastPage()`, `icons.Filter()` and
  `icons.MoreVertical()`.
- The tutor is the Sopro Pocket Guide: an application that can be
  installed and read without a network, in the three languages, with its
  search and its demos. An invitation in a corner, answered once; an action
  at the top that installs where the browser offers to and says how where
  it does not; a line under the version that tells when the guide is whole
  on the device and when there is no network; and the news of a newer
  version, used when the reader says so, with the page left open in another
  window told to load again.
- `dom.Reload()` and `icons.Download()`.
- `sopro serve` and `sopro dev` send a `.webmanifest` as
  `application/manifest+json`.
- A measure of how long each example takes to start, over thirty loads with
  and without what the browser keeps, and of what the tutor holds on to as
  its 59 pages are opened: `SOPRO_MEASURE=start,heap go test -tags browser
  ./tests/browser -run TestMeasure -v`. What v0.4 costs against v0.3.0 is in
  `docs/benchmarks/v0.4.md`, and what changes for an application written
  for v0.3 in `docs/migrating-to-v0.4.md`.
- The specification says what Sopro is for, management systems, and holds
  the contract of this version (section 18) and the roadmap (section 19).

- `Theme.Unset(token)` takes a token out of a theme, and `--sopro-target`, the side of what a finger can hit: 44px where controls have that height (a screen that is touched with no density chosen, or `ui.Comfortable`) and nothing elsewhere. There, what was drawn smaller than a control is as tall as one (small buttons, filters, the pages of a pager, tabs, the items of a tree, days), and what stays small answers on 44px around its center (checkboxes, radios, switches, the buttons that remove a chip or a group, clear a field or close a tab). The symbols keep their size.
- Browser tests of the identity: `TestHomologation` (the focus in a grid as cards, every page at 320px, the properties of the playgrounds, lists that load) and `TestTouch`, which runs Chrome with a coarse pointer.

### Changed

- Sopro has a visual identity of its own, and every component, the admin
  kit, the tutor and the examples follow it. Sopro Teal (`#00726e`, and
  `#007a75` with Mint Breeze `#4fd1ac` for text in the dark scheme), cool
  neutral colors, flat surfaces, corners of 4px for controls and 6px for
  cards and panels, a focus ring of 2px inside the edge of a control, and
  a short line of the brand beside what is current: the item of the
  navigation, the tab, the option of a list. Shadows stay on what floats.
  The values are the variables of the design file in `docs/design-system`.
- New color properties name the shades of the theme: the states of the
  primary color, a hover and a muted surface, a muted and a strong border,
  the colors of a placeholder and of what is disabled, a neutral pair, and
  a tint and a border for each status. A theme set with `ui.SetTheme` or
  `Layout.Theme` that brings a color gets its shades computed.
- Densities are heights: `ui.Compact` 32px, the new `ui.Standard` 36px and
  `ui.Comfortable` 44px, which was 36px. With no density chosen, a screen
  that is touched gets controls of 44px. Rows of data are 44px, and 36px
  when compact.
- Badges and chips are 24px tall with a tint and a border, not filled
  pills; the marks of a stepper are squares; an alert has a line of its
  tone and no outline; enclosed tabs stand in a band; a switch has the
  corners of every control.
- The sidebar of the admin kit is 210px wide on the background color, the
  app bar is 60px tall (56px below 768px), and the content is on the
  surface color.
- The splash screen and the tutor start in the colors of the identity.
- A filter of text of a `DataView` that starts with `^`, `$`, `=` or `!`
  followed by more text is now a condition and no longer text to be found.
- `DataGrid` is rendered inside a frame, `div.sopro-datagrid-frame`, which
  holds the border; the scrolling container is its child and keeps the
  classes given with `Class`. Every sortable title shows a faint mark before
  it is used. A busy grid shows a turning ring over veiled rows instead of
  dimming them.
- The tutor is described by one catalog of pages, from which the menu, the routes, the breadcrumbs, the previous and next links and the page of all components come. It has four areas at the top (Learn, Components, Guides, Reference), and the menu at the side is the one of the area that is open: its parts open and close, the part of the current page is open and the others are remembered. Filtering the menu looks in every area. Every page says where it is, and a page with sections lists them beside the text on a wide screen, each with an address of its own.
- Every component has a page of its own in the tutor, 73 of them where there were 25 pages, most of them of a family of components, all with the same parts in the same order: what it is, "Basic usage" with the least code that works, the variations and playgrounds there were, "Properties and methods", "Events" when it has any, and "Related components". The title of such a page is the name the component has in the code, in every language. The tables are generated from packages `ui` and `ui/admin` (`go run ./docs/site/indexer`), so a signature is the one of the code, and the indexer refuses a page that names what the code does not have or that has its parts out of order. The code of an example opens under it, with a button to copy it.
- "All components" (`/library`) lists them by category, in the order of the menu, with a field that finds one by its name and a small preview of the ones that are cheap to draw. The categories are Layout, Actions, Forms, Selection, Dates and times, Data, Display, Navigation, Feedback, Overlays and Administration.
- The addresses of the pages that were split lead to the first component of each: `/ui/inputs` to `Input`, `/ui/numbers` to `NumberInput`, `/ui/form-structure` to `Fieldset`, `/ui/choices` and `/ui/pickers` to `Combobox`, `/ui/dates` to `Calendar`, `/ui/display` to `Alert`, `/ui/menus` to `MenuBar`, `/ui/feedback` to `Toaster`, `/ui/overlays` to `Dialog`, `/ui/windows` to `Drawer` and `/ui/admin` to `Sidebar`. The others kept theirs.
- The page about installing has a button that installs the guide, for whoever put the invitation off.
- The tutor starts with a shorter first page (what Sopro is, an example, what the examples weigh, where to go) and a path of eleven lessons, each with code that runs on the page: what Sopro is, the environment, a first interface, layout, state, forms, navigation, a server, looks, what comes next and publishing. The task list of the tutorial is the practice in the middle of it. "Getting started" became lessons 2, 3 and 11 and the page "Build and hosting" of the reference; `/start` leads to lesson 2. A page of the library says which package it is about.
- Code in the tutor looks like an editor: a dark background in both schemes, a header with the language or the file, and one color for each kind of word, in Go, JSON, HTML, CSS, a terminal, SQL and JavaScript. The words are told apart by a small tokenizer of the tutor (`internal/highlight`), not by a library; the code of a playground is colored again as it changes. What the button copies is the source, to the space.
- `DataGrid` looks like a piece of a business system: it has a frame with the corners of the theme, its titles are a solid band, darker than the rows and in the weight of a heading, with a line between one column and the next, and the row of totals is a band like it. The numbers of its cells line up. Two properties tune it from a stylesheet, `--sopro-datagrid-head` and `--sopro-datagrid-line`. The size given to a grid with `Height` now includes its frame. A grid that was put in a `Card` only to have a frame no longer needs one.
- What is inside an `admin.NavGroup` hangs from a line under the icon of the group, with its names under the name of the group. An item there with no icon of its own no longer shows its first letter in the place of one; at the top of a menu it still does, since that is what a collapsed menu shows.
- The titles of a `Table` are in the text color and the weight of a heading, over a firmer line, and no longer in the muted color.
- An application that does not arrive, arrives broken or stops before putting anything on the page now shows a sentence and a button to try again, in the language of the reader, where it showed a blank page. The page never tries again by itself. This is so with and without a splash screen.
- The script that starts an application is sent without its comments and its indentation. With what it gained in this version it is 1.0 KB larger, compressed, in every application.
- `sopro audit` accepts one stylesheet of a splash screen beside the one of the application.

### Fixed

- A `DataGrid` shown as cards (`Cards`, below 768px) clipped the row of its titles to a pixel and left its buttons in the order of Tab: the focus went through each title that sorts, and through the box that selects every row, where nobody could see it. The titles that hold a control are now a bar above the cards, in sight and in the same order: the order of the rows can be changed from a phone, the box that selects every row has its name beside it, and the filter and the menu of a title are there too. A title that holds no control stays for a screen reader only.
- `Theme.Density(ui.AutoDensity)` did nothing, so a theme that had a density kept it. It now takes the density out of the theme, and `ui.SetTheme` takes out of the document what a theme it applied before no longer sets, including when it is the same theme, changed and applied again.
- Under a finger several controls were smaller than the 44px of the identity: small buttons 40px, filters 36px, days 32px, the pages of a pager 26px wide, the tools of a title 22 by 20px, the button of a chip 20px. See `--sopro-target` above; what geometry does not let reach 44px is in the limitations, with its measures.
- A pager wider than a narrow phone wraps.
- The tutor: five pages were wider than a phone of 320px (a field of a fixed width, a long call in the text, the miniature of a shell, the buttons that turn the page) and the bar at the top was wider than it under a finger; none is now, at any width, in the three languages. The playground of the grid shows in its code the empty list its preview shows; a property that depends on another cannot be changed while it would change nothing; the examples of the page of remote lists no longer move while their rows arrive.
- A collapsed sidebar showed the items of an open `admin.NavGroup` as a column of letters among the groups, and nothing of a closed one. It now shows only the top of the menu, and the items of a group in a panel beside it while the pointer or the focus is on the group, open or not; an item of the top shows its name the same way, and the group of the current page is marked. The items of a group are always in the page, not displayed while it is closed.
- The browser tests waited a fixed time for a transition or an answer and failed on a busy machine, which is what failed in CI once during v0.3. They now wait for what they check (`until` takes a check that throws as not true yet, and `eventually` repeats a group of checks), and a search is typed without pauses.
- The browser tests left every tab they opened in Safari open, each with its application alive; after a few hundred, Safari was slow enough for a run to get no answer. A run now closes its tab, where the system lets it control Safari.

## v0.3.0 — 2026-12-26

What an administrative application meets once it is real: drawers, sheets and windows on every side, placed by one positioner; file upload with progress, downloads and a client with a timeout; a Content Security Policy on every build; workspace tabs with a limit, a mark for unsaved work and a memory; lists that live on a server, by pages or endless; JSON codecs written by a tool; and a router with layouts, typed segments and a hash mode. Phase 2 of [the plan](docs/evolution-audit.md) is done, except for event delegation, which waits for a benchmark that justifies it; charts and Kanban come next.

### Added

- `Drawer(...).Top()` and `.Bottom()`, with `.Height(length)`: a drawer comes from any of the four edges.
- `BottomSheet(open, title, body...)`: a panel at the bottom, as tall as its content, that can also be dragged down to close.
- `Window(open, title, body...)`: a floating panel that does not block the page. The user moves it by its title bar and resizes it by its corner, with the pointer or the keyboard; it stays in the viewport, comes to the front when touched and opens again where it was left. `Size`, `At`, `FixedSize`.
- `router.Layout(prefix, around, routes...)`: routes inside a layout that stays mounted, with its state, while the user moves between them; only its outlet changes. Layouts nest, and a prefix can be empty. `NotFound` inside a layout is the page for whatever else is under its prefix.
- A route can ask for a number: `/customers/:id(int)` matches only whole numbers, read with `Params.Number`. A last segment starting with `*` takes the rest of the path.
- `sopro build -routes hash`: the address of a page is kept after a `#`, for a host that answers only for the files it has. The application does not change.
- `sopro generate codec [package]` writes the JSON codecs of the structs marked with `//sopro:json` (or `//sopro:json decode`, `//sopro:json encode`), in `name_json.go` beside `name.go`: the same code one writes by hand, with no reflection. Names are in snake case unless a `json` tag says otherwise; the tag also takes `decode`, `encode` and `omitempty`. Strings, booleans, numbers, named types over them, structs with codecs, pointers, slices and embedded structs are written; anything else is refused with the file and the line. `-check` fails when a file is out of date. The codecs of the reference application and of the CRUD example are generated.
- `ui.NewRemoteView(scope, load)`: a list that lives on a server, with the names of `DataView` (`Search`, `Filter`, `Sort`, `Page`, `PageSize`, `Rows`, `Count`, `Pages`) so that a grid, its filters and its pagination work the same over it. One change makes one request; a new search, filter or order goes back to the first page; the search and the filters wait to be quiet (`Delay`); a request overtaken is canceled and a late answer ignored; nothing is asked for what is already shown. `Loading`, `Failed`, `Err`, `Query` and `Reload`.
- `RemoteView.Endless()` with `More()` and `HasMore()`, and `ui.EndlessRows(grid, view, height)`: a grid that asks for the next page as its end is reached, with a button that does the same.
- `dom.Node.ScrollEnd()`: how much of an element's content is below what it shows.
- `ui.Locale` gained `LoadMore`.
- `admin.Workspace` gained a limit, a mark for unsaved work and a way to bring the open tabs back:
  - `Limit(screens)` and `OnFull(fn)`: past the limit a screen does not open, and the application is told.
  - `Unsaved(id, value)` marks the tab of a screen while a value is true, such as the `Dirty` of its form. Closing a marked tab asks first, one question for several tabs, and the browser asks before the page is left. `Discard(id)` closes without asking; `HasUnsaved()` tells whether anything is marked.
  - `Screens(of)`, `Restore(ids, current)` and `Remember(key)`: the open screens and the one shown are kept in the storage of the browser and opened again after a reload.
  - `Texts(texts)` sets the texts about unsaved work; `ptbr.Workspace` has them in Portuguese.
- `ui.Tab` gained `Unsaved`: a text that marks the tab with a dot and is read by assistive technology.
- `client.Upload(api, path, file, done)` sends a file as a form and returns the transfer: `Progress()` is a reactive value from 0 to 100, `Cancel()` stops it, `Field(name, value)` adds values to the form. `client.UploadTo` decodes a JSON answer. The files come from `dom.Event.Files()`, in the `change` of a file input or in a `drop`; a `dom.File` has `Name`, `Size` and `Type`.
- `FileUpload(files)`: an area to choose files by clicking, with the keyboard or by dropping them, over the file input of the browser, and the list of what was chosen, each with a button to take it out. `Accept`, `Multiple`, `MaxSize`, `Previews`, `Disabled`, `Help`, `Prompt`. A file left out is named with the reason. It sends nothing: `ui.NewFiles()` is the list the application reads (`Get`, `Remove`, `Clear`) and sends with `client.Upload`. `ui.FileSize` writes a number of bytes.
- `dom.File.URL()` and `dom.RevokeURL`: an address for the content of a chosen file, for a picture of it in the page.
- `ui.Locale` gained `ChooseFiles`, `FileTooLarge` and `FileNotAccepted`. A locale copied from `ui.English` has them in English.
- `client.Download(api, path, name, done)` requests a file as the client requests anything else, with its headers and its handling of errors, and gives it to the user to save.
- `Client.Timeout`: a request that takes longer is aborted and fails with a `*client.TimeoutError`. For an upload it is the longest silence, not the time for the whole file. Not set, nothing changes.
- The reference application has a Files page, and the example API the endpoints under `/api/files`.
- Each item of a `Tree` carries the ID of its node in `data-id`, so that a `ContextMenu` around the tree knows which item it was opened on. The tree page of the tutor shows it.

### Fixed

- Going from one address that does not exist to another left the page for the first one on the screen.
- In a page written from right to left that scrolls, `Popover`, `Tooltip` and the list of a `Combobox` were off by the width of the scroll bar, which browsers put on the left there.
- In Safari, a request aborted before its answer kept its callbacks for as long as the page lived: every screen left while it was loading held on to a little more memory. The request is now made by the bridge, which lets the callback go at the abort.
- A change of address refused by the browser stopped the application. Safari refuses after a hundred changes in thirty seconds, which a filter kept in the URL can reach. The application now goes on, with the address the browser kept.
- `sopro build` left out the styles of `ContextMenu`, `SubMenu`, `MenuSeparator` and `MenuItemKeys` when the application had no `MenuBar`, the styles of the filters of a `DataGrid` when it did not sort by several columns, and the bars that resize columns when the columns could not also be moved. A section of the stylesheet with several conditions kept only the last one.
- A `Dialog` (and so a `Drawer` or a `CommandPalette`) closed and opened again in the same turn stayed closed: the browser's late report of the close was taken for the user closing it.
- An application with a `Dialog` and no `Drawer` no longer carries the styles of the drawer.

### Changed

- The list of customers of the reference application is a `RemoteView`: its first request leaves when the screen has been built, not while it is.
- `Workspace.Close`, `CloseOthers` and `CloseAll` wait for the user to confirm when a screen being closed is marked as unsaved. After several tabs are closed, the one shown is the tab after the one that was shown, not the first.
- A page built by `sopro build` carries a Content Security Policy: everything from its own origin, no inline code, no `eval`. **An application that calls an API on another origin has to name it**: `sopro build -connect https://api.example.com`. `-policy "<text>"` writes another policy and `-policy none` writes none. `sopro audit` fails a policy that allows inline code or `eval`. See [the policy](docs/content-security-policy.md).
- `sopro dev` loads its reload script from a file instead of writing it in the page.
- Subscribing to a signal and canceling cost the same however many subscribers it has; before, each copied the whole list, and ten thousand rows following one signal allocated hundreds of megabytes. The rules did not change and are written in [docs/execution-model.md](docs/execution-model.md). Applications got smaller: the reference application by 4.4 KB.
- Every menu is put in place by the code that already placed `Popover`, `Tooltip` and the list of a `Combobox`. The menu of a `Dropdown`, of a `MenuBar` and of a `SubMenu` goes to the other side of what opens it when there is no room, and to its other edge; it is no longer cut by an ancestor that clips, such as a table that scrolls; it follows the page; and it shows above a dialog. `Dropdown(...).Up()` and `.AlignEnd()` are now where the menu goes when it fits. A `ContextMenu` keeps 8 pixels from the edges of the window.
- The bootstrap script is written for each application, without the parts it does not use (preferences, history, requests, files, floating panels): `sopro build` leaves out a part when the compiled program does not name it, as it already did for the stylesheet. The smallest applications got about 1.1 KB smaller. `sopro audit` checks that the script of a build is exactly the one Sopro writes for that program.
- `CSV` writes as text what a spreadsheet would run as a formula: a value that starts with `=`, `+`, `-` or `@` and is not a number gets an apostrophe before it. A column of formulas the application builds sets `Raw: true` in its `CSVColumn`.
- The tutor is published when a version is tagged, not on every push, so the public site shows the last release.

## v0.2.0 — 2026-12-25

The catalog for administrative applications grows: forms, dates, tabs, layout, long lists, a data grid with filters, totals, columns the user arranges and cells edited in place, menus, a stepper, a command palette and workspace tabs. Phase 2 of [the plan](docs/evolution-audit.md) is not finished: overlays on every side and file upload come next.

### Added

- `sopro build` copies the directory `static` of the application's package to the output and uses `static/favicon.svg`, `.png` or `.ico` as the page icon. Images, fonts, `.txt`, `.pdf` and `.webmanifest` are accepted; anything else stops the build. `sopro audit` accepts those files and rejects an SVG that carries a script.
- The tutor shows the project's logo and has a page icon.
- `sopro bench -suite widgets` measures forms of 30 and 100 controls and data grids of 50 and 1,000 rows, and reports what each screen keeps alive. The first results are in `docs/benchmarks/widgets-*.json` and discussed in `docs/evolution-audit.md`.
- `docs/evolution-audit.md`: what exists after v0.1, measured, and the order of the work ahead. The specification gained section 17, the rules for that work.
- `ui.Locale`: one place for the texts of the components, the format of dates and numbers and the currency symbol, set with `ui.SetLocale`. `locale/ptbr` is Brazilian Portuguese. `Locale.FormatDate`, `ParseDate`, `FormatNumber` and `FormatAmount` format values for display.
- `ui.Fold` and `ui.ContainsFold`: searching that ignores case and accents. `Combobox`, `MultiSelect` and type-ahead in menus use them.
- Form controls: `LabelPosition` (`LabelAbove`, `LabelBeside`, `LabelFloating`, `LabelInset`) and `ui.WithFields` to set it for a whole form; `Prefix` and `Suffix` on `Input`, `TextArea`, `NumberInput` and `CurrencyInput`; `Clearable`, `Counter`, `ReadOnly` and `Loading`.
- Masks: `ui.NewMask` describes the shape of a text with digits, letters and literals, and `Input(f).Mask(m)` formats it while it is typed, pasted or deleted, keeping the cursor in place. The field holds the text without the literals. `ui.MaskComplete` validates it; `Mask.Format`, `Strip` and `Complete` apply the same rules outside a control.
- `locale/ptbr`: masks `CPF`, `CNPJ` (letters and digits), `CPFOrCNPJ`, `CEP` and `Phone`, and `ValidCPF`, `ValidCNPJ`, `CheckCPF`, `CheckCNPJ`, `CheckCPFOrCNPJ`, which verify check digits.
- `dom.Node.Caret`, `SetCaret` and `dom.Event.InputType`.
- The browser tests run in Firefox (`SOPRO_BROWSERS=firefox`, headless), locally and in CI. One check was written for what Chrome and Safari do and was corrected: a request aborted before it is sent never reaches the server in Firefox.
- `ui.Fieldset` (a caption for a set of controls; `Disabled` disables them and leaves their fields out of validation), `ui.FormSection` (a part of a long form with a heading, optionally beside its controls), `ui.CheckboxGroup` (checkboxes bound to a list field) and `ui.InputGroup` (controls joined in one row under one label). `RadioGroup` and `CheckboxGroup` have `Inline`.
- `sopro.Version`, the version of the source, and `sopro build -revision <text>`, which the page carries in `<meta name="sopro-revision">`. The tutor shows both under its logo, and the published one is built with the commit.
- Forms: `Field.CheckAsync` (a validation that takes time, asked after the typing stops and abandoned when the value changes; `Submit` waits for it) with `Field.Checking`; `Field.Rule` (a validation that reads other fields and follows them); `ui.NewFieldList` (rows of fields that are added, removed and moved, named by position as `items.2.price`); `ui.LeaveGuard` (the browser asks before closing a tab with unsaved changes); `Field.Name`.
- `Router.Block`: a navigation can be held, for instance to ask about unsaved changes, and completed later. `dom.OnBeforeUnload`.
- Dates and times: `ui.Calendar` (a month in the page), `ui.DateRangePicker` (two dates in two fields, with `Presets` such as `LastDays`, `ThisMonth` and `LastMonth`), `ui.MonthPicker`, `ui.YearPicker`, `ui.TimePicker` (typed as `930` or `9:30`, or picked from a list with a `Step`) and `ui.DateTimePicker`. All of them and `DatePicker` share one calendar: its title opens the months of the year and then the years, and `Disable(fn)` turns off dates such as weekends and holidays. `icons.Clock`; `Locale.ChooseTime`, `DatePart` and `TimePart`. The tutor has a page for them, "Dates and times".
- Tabs: `Position` (`TabsTop`, `TabsBottom`, `TabsStart`, `TabsEnd`), `Variant` (`TabsLine`, `TabsPills`, `TabsEnclosed`), `Fill`, `KeepAlive` (a panel is kept once shown), `Eager` (every panel built at once) and `ScrollButtons`. A `Tab` can have an `Icon` and a `Badge` and be `Disabled` or `Closable`, with `OnClose` and the Delete key. `ui.TabsOf` shows a list of tabs that changes, made with `NewTabList` and shortened with `CloseTab`.
- Layout: a spacing scale (`ui.SpaceXS` to `ui.Space2XL`, used with `GapOf` and `PaddingOf`) that follows the density of the theme and the unit set with `Theme.Space`; `ui.Stack` (a column with the spacing of the scale, a row with `Horizontal` or from a breakpoint with `HorizontalFrom`, `Dividers`); `ui.Center`; `ui.AspectRatio`; `ui.ScrollArea` (`Horizontal`, `Both`, `Label`); and `ui.SplitPane`, two panes with a bar dragged by pointer or moved by keyboard (`Vertical`, `End`, `Initial`, `Min`, `Max`, `Bind`, `Label`). `Locale.Resize`.
- Virtual rows: `ui.VirtualList` shows a long list in a box that scrolls and creates only the rows in view (`Height`, `Overscan`, `ScrollTo`, `Empty`, `Label`), and `ui.VirtualRows(grid, rowHeight, height)` does the same for a grid, with its header always in view, `aria-rowcount` and `aria-rowindex`. In Chrome a grid of 10,000 virtual rows mounts in 9 ms, against 294 ms for 1,000 ordinary rows. `sopro bench -suite widgets` measures both; the tutor has a page, "Long lists".
- Data in memory: `ui.NewDataView` filters, sorts and pages rows an application already has. Fields are described with `Text`, `Number`, `Compare` and `Match`; `Filter(field)`, `Search`, `Sort`, `Sorts`, `Page` and `PageSize` are the signals that drive it; `Rows`, `Filtered`, `Count` and `Pages` are what it gives. A filter of a number takes `120`, `>100`, `<=50` or `100..200`.
- Data grid: `ui.ColumnFilters(grid, parts)` adds a row of filters under the titles and `ui.ColumnFooters(grid, parts)` a row of totals under the rows, both by the ID of the column and both kept in view by a grid with virtual rows; `ui.SortMany(grid, sorts)` sorts by several columns with Shift and numbers the titles; `ui.FilterText` and `ui.FilterSelect` are small controls bound to a signal. The tutor has the page "Filters and totals".
- Data grid: `ui.ResizeColumns(grid, widths)` gives each title a bar that changes the width of its column, by the pointer or the arrow keys, and `ui.ReorderColumns(grid, order)` lets titles be dragged onto one another or moved with Alt and the arrows. Each takes a signal with what the user chose (`"account:240,city:120"`, `"entry,city,account"`), for an application to save and restore, or nil.
- Editing in place: `ui.EditCell(value, commit)` is a component for the cell of a `Table` or a `DataGrid`. A click, Enter, Space or F2 opens a field where the value is shown; Enter or leaving the field stores it, Escape gives up, and `commit` returns why a value is not accepted. `Type`, `Options`, `Label` and `End` configure it. The grid does not know about it, so a grid without it pays nothing.
- CSV: `ui.CSV(rows, columns...)` and `ui.CSVWith(separator, ...)` build the text (RFC 4180), and `ui.DownloadCSV(name, csv)` gives it to the user as a UTF-8 file. `dom.Download(name, mime, content)` gives any text as a file.
- Menus: `ui.ContextMenu(label, target, items...)` opens a menu of the application at the point of a click with the secondary button, under what has the focus with Shift+F10 or the menu key, and after a long press on a touch screen. `ui.MenuBar(menus...)`, with one `ui.Menu(label, items...)` for each title, is a bar of menus with the keyboard of a desktop application. `ui.SubMenu(label, items...)` is an item that opens a menu beside it, `ui.MenuSeparator()` a line between groups and `ui.MenuItemKeys(label, keys)` an item that shows its shortcut; the three work in a `Dropdown` too, which did not change.
- `dom.Event.Touch` reports whether a pointer event came from a finger.
- `ui.Stepper(current, steps...)` shows the steps of a task, numbered and in order, with the content of the current one. The application moves it by a signal; the steps before the current one are marked as completed, `Step.Invalid` marks one with something to correct, and `Free` and `Vertical` change how it is walked and laid out.
- `ui.CommandPalette(open, label, commands...)` is a dialog where the user types to find a command, by its label, group or keywords, whatever the case and the accents, and runs it with Enter.
- `ui.Shortcut(keys, fn)` is a component that shows nothing and calls `fn` when the keys are pressed anywhere while it is mounted; `mod` is Command on Apple devices and Ctrl on the others. `ui.ShortcutLabel(keys)` writes the keys as the user reads them on the device.
- `dom.Event.CtrlKey`, `MetaKey` and `Editable`, and `dom.Apple`.
- Locale: `StepDone` and `StepInvalid`.
- Admin kit: `admin.NewWorkspace()` is the set of screens a user has open, and `admin.WorkspaceTabs(ws)` shows each in a tab that keeps its state. `Open(id, title, content)` opens a screen or shows the tab it already has, `Pin` opens one that cannot be closed and `OpenTab` takes a `ui.Tab`; `Close`, `CloseOthers` and `CloseAll` close tabs, also from the menu of a tab.
- `ContextMenu.OnOpen(fn)` is called with the click or the key that asks for the menu and says whether it opens: for a menu over part of the target only, and to keep what was clicked, such as the row of a grid.
- Locale: `CloseOthers` and `CloseAll`.
- `dom.Node.Overflow`, `ScrollPage`, `OnResize`, `Extent`, `Box`, `RTL`, `ScrollTop` and `SetScrollTop`, and `dom.Event.Point` and `AltKey`.
- `tests/conventions` and `TestSmallStack`: guards for the stack fix below.

### Changed

- `ui.DateEN` and `ui.DatePT` are gone. The date picker follows the application's locale; use `ui.English.Date` and `ptbr.Locale.Date` where a `DateLocale` is needed.
- `CurrencyInput` takes its separators and symbol from the locale; `Format` and `Symbol` override them.
- `Select` draws its own arrow and is wrapped in `.sopro-select-wrap`. With its native appearance Safari gave it corners of 5px whatever the theme said.
- A control without `Label` no longer renders an empty `<label>`; name it with `Attr("aria-label", ...)`.
- `Input`, `TextArea` and `Select` are built on the same field shell as the other controls: the label has an id and the control is wrapped in `.sopro-input-wrap` or `.sopro-input-group` when it has tools or adornments. The currency symbol of `CurrencyInput` is now a prefix.

### Fixed

- Deep pages could overflow the goroutine stack under TinyGo and stop without a message. Every level of nesting reserved 10 KB because of how TinyGo inlined `Mount` methods; they are now marked `//go:noinline` and the tutor's deepest page needs under 48 KB instead of about 240 KB ([ADR 0007](docs/adr/0007-mount-methods-are-not-inlined.md)). A type of your own that implements `Mount` should carry the same mark.

## v0.1.0 — 2026-12-25

The first release. Everything is new; this is what it contains.

### Engine

- `reactive`: typed signals, computed values, effects with explicit dependencies, batching and scopes that dispose of what they own.
- `dom`: a thin layer over `syscall/js`, with an in-memory implementation that lets components be tested natively. It covers what applications need from the browser: storage, media queries, timers, requests and the clipboard.
- `core`: the component contract (mount, unmount, context), `If`, `Switch` and a keyed `For` that moves the fewest nodes.
- `html`: semantic elements with events and reactive bindings. Text is always text; there is no way to set HTML from data.
- `bridge`: one small script of plain JavaScript, shipped with every application.

### Components

- Layout: `HBox`, `VBox`, `Grid`, `Box`, `Spacer`, with responsive properties.
- Theme: design tokens as CSS custom properties, color schemes, and the `contrast`, `square`, `rounded` and `dense` themes, all changeable at run time.
- Display: card, button, icon button, badge, avatar, alert, spinner, progress bar, skeleton, accordion, tabs, empty state.
- Overlays: dialog, confirmation, drawer, dropdown menu, popover, tooltip, toasts.
- Forms: `Form` and typed `Field`s with validation, text input, textarea, select, checkbox, radio group, switch, number, currency, combobox, multi-select and date picker.
- Data: table, data grid (pinned columns, selection with bulk actions, expandable rows, column chooser, cards on a phone or always), tree, pagination.
- `ui/admin`: sidebar that becomes a drawer, app bar, navigation, breadcrumb, user menu, notification bell.
- `ui/icons`: original line icons.

### Application

- `router`: routes over the History API with parameters, redirects, guards and not-found. An application can be served under a path (`sopro build -base /docs/`): routes stay the same and links carry the base.
- `client`: JSON requests with cancellation, typed errors and `Resource`, a reactive asynchronous load.
- `json`: JSON without reflection, through explicit codecs.

### Tooling

- `sopro new`, `dev`, `build`, `serve`, `size`, `audit`, `test`, `bench` and `version`.
- CSS selected by what the program uses; an audit that the output holds no JavaScript framework or library.
- `sopro build -fallback 404.html` for hosts that serve that file for unknown paths, and a workflow that publishes the tutor on GitHub Pages.

### Examples and documentation

- `counter`, `hello`, `layout`, `admin`, `crud` and `reference`, a reference application with sign-in, eight screens and three layouts, with its API in Go.
- The tutor (`docs/site`), a documentation site written with Sopro: a tutorial in six running steps, a playground for each component whose properties can be changed while the component and its code follow, tables of properties, and four recipes (a registry with a form in a drawer, master and detail, a query screen with bulk operations, fields that depend on each other).

### Known limitations

See [docs/limitations.md](docs/limitations.md).
