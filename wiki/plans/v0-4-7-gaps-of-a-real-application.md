---
type: plan
title: "v0.4.7: what a real application missed"
status: active
aliases:
  - v0.4.7
  - gaps of a real application
phase: in-progress
updated: 2026-12-28
---

# v0.4.7: what a real application missed

The owner is building a first product with Sopro v0.4.6 and brought a list of 78 obstacles to be implemented in v0.4.7 (2026-12-28). The scope and the stages were approved the same day; the design of the API of each stage was approved before its code, up to stage 3; for stages 4 and 5 the owner asked on the same day to build all that was left and test it at the end. Numbers in parentheses are those of that list, which is private and stays out of this repository ([[rules/project-stays-independent]]).

Two items were already covered (20, 47). Two are repeated by others (12 by 56, 13 by 63).

## Stages

1. **Engine, client and tools** (2, 3, 4, 5, 7, 8, 9, 10, 15, 24, 25, 32, 33, 34, 35, 41, 43, 45, 48, 53): server-sent events; text and bytes of a file; response headers of any request; the `errors` form of a validation answer; fonts and favicon in `static/`; a public handler that serves a build from an `fs.FS`; a warning when CLI and module versions differ; dates and numbers in the language; values that are not comparable; silent reload; query changes; codecs of maps and nil slices; a reactive breakpoint; copying outside a secure context; 64-bit numbers in `DataView`; updating an installed application; a minimum time for the splash screen.
2. **Forms and dialogs** (1, 13, 14, 19, 26, 27, 28, 29, 31, 36, 37, 38, 44, 46, 63, 64, 70): the form dialog, busy buttons, typing a name to confirm, free values in `Combobox` and `MultiSelect`, reactive options and texts, password with a button that shows it.
3. **Cards, lists and display** (6, 16, 17, 18, 21, 22, 23, 39, 40, 42, 55, 57, 58, 59, 60, 61, 62, 65, 68, 71, 75, 76).
4. **Grid, log, charts and palette** (30, 52, 66, 67, 69, 72).
5. **Administrative shell** (11, 12, 49, 50, 51, 54, 56, 73, 74, 77).

The likely defects of [[plans/v0-4-6-gaps]] in a component are reproduced and fixed when its stage touches it.

## Decided by the owner (2026-12-28)

- Six new components are allowed, as an exception to [[decisions/no-new-components-until-v0-6]]: form dialog, list, key and value list, segmented control, bottom navigation, password input.
- Configurable breakpoints (78) stay out.
- The splash screen is always real: a build has no minimum time. Only `sopro dev` takes a made-up loading time, to look at the screen (53).
- The limit of the CI job goes from 30 to 50 minutes.

## Stage 1: built on 2026-12-28, as designed

```go
// Values that are not comparable (32). Switch, For, Table, DataGrid and VirtualList stay as they are.
core.SwitchFunc(value, same, render)
core.ForFunc(items, key, same, render)
ui.TableFunc(rows, key, same, cols...)
ui.DataGridFunc(rows, key, same, cols...)
ui.VirtualListFunc(items, key, same, rowHeight, render)

// Client (2, 4, 5, 33)
client.Events(c, path, func(client.Event)) *client.Stream // Event{Name, ID, Data}; State(), Close()
Client.OnResponse func(status int, h Headers)
dom.Cookie(name string) (string, bool)
(*Resource[T]).Refresh()                                // keeps Ready and the data
(*Resource[T]).Refreshing() reactive.Value[bool]

// Files (3)
(File).Text(done func(string, error))                   // UTF-8, with an error when it is not
(File).TextAs(encoding string, done func(string, error))
(File).Bytes(done func([]byte, error))

// Router (34)
Route(...).RemountOn(names ...string) RouteDef
(*Router).SetQuery(pairs ...string)                     // several parameters in one change

// Language, numbers and screen (15, 24, 41, 45)
ui.FormatNumber(v float64, decimals int) string
ui.FormatDate(unix int64) string
ui.FormatDateTime(unix int64) string
ui.ParseTime(iso string) (unix int64, ok bool)
ui.Below(sc, bp) reactive.Value[bool]
(*DataView[T]).Int64(field, get) ; (*DataView[T]).Decimal(field, get)

// Installed applications and server (9, 48)
pwa.AutoUpdate(safe func() bool)
serve.FS(build fs.FS) http.Handler                      // new package, for the server
```

- The `errors` object of a validation answer, a text or a list for each field, is read into `StatusError.Fields` (5).
- Codecs: maps with text keys; the tag option `null` writes a nil slice as `null`, and without it nothing changes (35).
- `CopyText` falls back to a copy that works over plain HTTP, with the same signature (43).
- `static/` takes `.ttf` and `.otf`; the favicon is also looked for in `static/icons/` (7, 8).
- `-precompress` skips hidden files (25). `sopro build` warns when its version is not that of the module (10).
- `sopro dev -load-time 4s` slows the delivery of the application, so the real progress takes that long (53). `sopro dev` also answers the address of the service worker with one that removes itself (48).
- WebSocket stays among [[plans/v0-5-candidates]]: every use on the list is served by events.

How it was built, where the design did not say:

- `client.Events` reads the stream from a request and not from `EventSource`, which takes no headers. It waits three seconds, or what the server asks for, and doubles up to half a minute.
- `RemountOn` and the others change nothing for who does not use them. The variants that take a comparison cost 1.5 KB in the reference application, measured with TinyGo, because the plain ones are made of them.
- `ParseTime` takes a date alone as a day where the user is; the browser alone would read it in Greenwich.
- `internal/static` is now `serve.FS` over a directory.
- `tests/browser/platform` is an application only for the tests: events, files, cookie and copy need a real browser.

**Not tried:** a copy by hand over plain HTTP; events behind a proxy.

## Stage 2: built on 2026-12-28, as designed

Approved by the owner on 2026-12-28.

```go
// Dialogs (1, 26, 27, 28, 31)
ui.FormDialog(open, title, form, onSubmit func(done func(error)), body...) // Labels, Danger, Width
ConfirmDialog(...).Wait(func(done func(error)))  // stays open and busy until it answers
ConfirmDialog(...).Typed(name)                   // the name has to be typed to confirm
Dialog.Width(l), TitleOf(value), Icon(c), Persistent()
Drawer.Docked(bp)                                // beside the page from bp on, over it below

// Buttons (29)
Button.Busy(value), LabelOf(value)

// Choices (14, 19, 36, 37)
Combobox(f, ...).Free() ; MultiSelect(f, ...).Free()   // takes what was typed
Select, RadioGroup, CheckboxGroup: OptionsOf(value) ; Select.Empty(label)
RadioGroup.Extra(value, component) ; TreeOf(value)

// Fields (13, 38, 46, 63, 64, 70)
ui.PasswordInput(f)                              // with the button that shows it
LabelOf, PlaceholderOf, HideLabel, Autofocus     // of every field
Input.OnEnter(fn) ; NumberInput.EmptyAt(n) ; Switch.Variant(v)

// Form (44)
Form.ClearError()                                // and SetError shows only the message of an unknown field
```

Messages of a `Toaster` are shown above an open dialog. `Option` gains no field: applications write it as `Option{"a", "A"}`, which would stop compiling.

How it was built, where the design did not say:

- `FormDialog` copies nothing to the initial values: when it closes the form is reset, so it opens clean. To edit, `Field.Init` before opening.
- A dialog that is sending refuses Escape, the backdrop and its close button, through the `busy` value of `DialogEl`.
- The first field is focused **after** `ShowModal`: before it the browser has nothing that can take the focus. In the fake DOM both orders pass; only `TestForms` in a browser shows the difference.
- `TreeOf` reads the open items and the focus before the switch takes the old tree away, and gives the focus back after the new items are registered.
- `Busy` keeps the spinner in the button and CSS hides it. With `core.If` the smallest application grew 3.8 KB, because TinyGo keeps every method of a type used as a component.
- A `Toaster` is a manual popover raised again when a message arrives or a dialog opens; what it cannot do is in `docs/limitations.md`.
- Added beyond the design: `ConfirmDialog.TypedOf` and `TitleOf`, `Button.HeadingOf`, `Chip.Attr`.
- `tests/browser/forms` is an application only for the tests, with its scenario in `TestForms`.

The options of a `Combobox` page by page (37) and the button that clears `FilterText` (38) came with the later stages.

## Stage 3: built on 2026-12-28

The owner said to go on with it on 2026-12-28. This is the design; what was built differently is after it.

```go
// New components (17, 22, 42, 68)
ui.List(ui.ListItem(title)...)                   // Text, Leading, Trailing, OnClick, Href, Selected, Disabled
ui.KeyValues(ui.KV(name, component)...)          // read only; Columns(n)
ui.Segmented(value *Signal[string], options...)  // joined buttons, one always chosen; OnChange, Label

// Cards (23, 40, 57, 61, 76)
Card(...).Title(t), Subtitle(t), Icon(c), Actions(...)
Card(...).Flush()                                // no padding, for a list from edge to edge
Card(...).Collapsible(below Breakpoint)
Card(...).Href(path), OnClick(fn)                // a link or a button, with keyboard and focus

// Notices and progress (16, 21, 39, 65)
Alert(...).Title(t), Icon(c)
ProgressBar(...).Variant(v), Thresholds(warning, danger int), Indeterminate(value)

// Buttons, text and small parts (18, 55, 58, 59, 60, 62, 71, 75)
Button.Block(), Tonal(v), AlignStart()
Heading(...).Size(level int)                     // the size, apart from the level
Avatar(...).Icon(c), Square(), Variant(v)
Dropdown: ui.MenuLabel(text)
AccordionItem{Subtitle, Leading}
FilterText(...): Width, MaxWidth, Grow, Class, Icon, Clearable   // with 38, left from stage 2

// Icons (6)
icons: about 60 more for management systems; an icon not used is not linked
```

The segmented control makes three new components, all among the six allowed. `Card`, `Alert` and `FilterText` return a type of their own; a variable declared with the old type stops compiling. (71) was done in stage 2.

Built differently: a soft button is `Variant(ui.Ghost)` with `Tone(ui.Danger)`, and there is no `Tonal`; an `AccordionItem` also has `Trailing`, a card `Footer`, `Gap` and `Level`.

## Stage 4: built on 2026-12-28

```go
// Grid (30, 67)
DataGrid(...).OnRowClick(fn), RowClass(fn), Current(key), ToolbarRow(children...)
ui.RowMenu(grid, label, func(row) []Component)   // a function: a method would weigh on every grid

// Log (52, 66)
log.Replace(ui.LogLines(text)...)                // the whole text each time
log.Tail(ui.LogLines(text)...)                   // only its last lines

// Charts and palette (69, 72)
chart.Of(...).Color(css) ; chart.AtLeast(top), Window(points)
CommandPalette(...).Placeholder(t), Grouped(), Footer(...)

// Left from other stages (37, 57)
Combobox, MultiSelect: SearchPages(func(query, page, done(options, more)) cancel)   // page is from 1 on
Dropdown.Variant(v), Outlined()
```

## Stage 5: built on 2026-12-28

```go
// Themes and sidebar (11, 12, 51, 54, 56, 73)
ui.SetThemes(light, dark) ; Theme.Apply(element)
Sidebar.Scheme, Theme, Class, Attr, ExpandOnHover(), Remember(key) ; NavMenu.Size(s)

// Phone and app bar (49, 50, 74, 77)
admin.BottomNav(items...) ; admin.NavAction(label, fn)
AppBar.Busy(value) ; Client.Busy() ; Content.Gap(n) stacks
```

- The slices of a pie keep the colors of the theme.
- `ExpandOnHover` keeps the room of the rail with a negative margin that is animated together with the width; without that the page moved while the sidebar opened. `TestShell` found it.

Seventy-five of the 78 items have an answer: 78 is out, 20 and 47 existed. A WebSocket (2) stays out.

## Round 2: built on 2026-12-28

After moving to a copy of the five stages, the owner brought items 79 to 120. No new component: what exists was completed.

```go
// Dialogs (85, 86, 87, 88, 92, 93, 94, 101, 105, 113, 117)
ConfirmDialog, FormDialog: LabelsOf(value, cancel), Variant(v), Disabled(value), CloseLabel(t) ; ConfirmDialog.Icon
ConfirmDialog.Typed(...).IgnoreCase().TypedLabel(func(name) string) ; ui.ErrKeepOpen

// Drawer, fields and lists of options (95, 99, 100, 104, 115)
Drawer.Docked(bp).Sticky(top), Class ; Combobox, MultiSelect: OptionsOf ; every field: Width, Grow

// Display and layout (89, 103, 106, 107, 108, 112, and 41 of the first list)
Card.SubtitleOf, Open(signal) ; Alert.TitleOf ; ListItem.Beside, Under, End ; Text.Caption
ui.Fragment(children...) ; Layout.As(tag) ; Button.IconBelow(bp)

// Grid (102, 116, 119)
OnRowClickIf(can, fn) ; CardsSkipEmpty() ; GridColumn.CardTitle, CardSkipEmpty

// Client, router, server, formats (82, 84, 90, 91, 96, 97, 98, 109, 110, 111)
Resource: RefreshThen(done), OnRefreshError(fn), Quiet(), LastError() ; Router.PushQuery(pairs...)
serve.FS(build, serve.Missing(handler)) ; File.Text, TextAs, Bytes return cancel ; dom.Now()
FormatTime, FormatTimeSeconds, FormatDateTimeSeconds, FormatWeekday, FormatNumberUpTo

// Themes and sidebar (79, 80, 81, 83, 120)
Theme.FontMono ; Scheme.Apply(element) ; a part with its own scheme has the theme of SetThemes
```

- **Nothing moves from under the pointer** (113, 116): a form in a dialog hangs from the top and the room of a message stays once shown, in dialogs only; a line with only a `SelectionBar` is always there. This replaces "shown only while rows are selected" of stage 4.
- **Nothing covers what is to be pressed** (114, 115): the list of a combobox stops at the footer of its dialog, or opens upwards; messages go beside an open drawer, or over its content on a phone.
- A color equal to the one the document has is not written by `SetThemes` (81), because the stylesheet derives shades from any color written on the element. `SetTheme` still writes everything: it does not follow a change of scheme.
- 405 for other methods stays in `serve.FS` (84): a call that missed the API should not get a page and a 200.
- 117 needed no change: `Autofocus` on a field already wins over the first control. `TestPanels` checks it.
- Not done: options of a `Select` with components, which the browser does not draw (36), and `@font-face` from Go (83).

`TestPanels` is the scenario of what depends on measures and focus.

- Item 121, found while the application adopted the round (2026-12-29): the button of `ConfirmDialog.Variant(ui.Warning)` had no look. `Success`, `Warning` and `Info` now have one in every button.

## Read in the source on 2026-12-28

- `precompressDir` (`cmd/sopro/build.go`) does not skip hidden files (25).
- `Resource.Reload` always sets `Loading` (33); `Form.SetError` writes "field: message" for a field it does not have (44); `CopyText` gives up without `navigator.clipboard` (43).
- `Client.Head` and `Client.Options` give the response headers; `Get` and `Send` do not (4).
- `internal/static.Handler` already does what the application wrote by hand, for a directory and only inside this module (9).
- `Switch`, `For`, `DataGrid` and `Table` need `comparable` (32), the first item of [[decisions/open-api-decisions]].

The other items were not reproduced.
