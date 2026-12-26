# Known limitations of v0.1

This is the list to read before deciding to build something with Sopro. The milestone reports in this directory describe each limitation where it was found; they are history and are not updated. This page is.

## Stability

- **No API is stable.** Names, signatures and behavior may change in any release before v1.0. There is no deprecation period.
- **No security review.** The framework renders data as text and has no way to set HTML from a value, and that is tested. A built page carries [a Content Security Policy](content-security-policy.md) that the browser tests run under. Nothing else has been reviewed by anyone but its author.
- It has not been used in a production application.

## What was not verified

- **Firefox** runs every browser scenario, headless. A headless Firefox never has an active window, so it sends no focus events and `:focus` matches nothing: the test harness sends the events itself, and what a focused control looks like (the skip link, the floating label) is checked in Chrome and Safari only. Nobody has used the components in Firefox by hand.
- **Screen readers** were never used. The components are built on native elements and pass an automated structural audit; the manual script in [accessibility.md](accessibility.md) has not been executed.
- **Real key presses and real devices.** Keyboard behavior is tested with synthetic events, phones with 380px frames on a desktop browser. No touch, no virtual keyboard, no IME.
- **Linux and Windows.** Everything was developed and measured on one machine (macOS, arm64). The toolchain script has Linux entries that had not been executed when this was written; Windows is not supported by the script.
- **Older browsers.** Only the current Chrome and Safari were run. There is no list of minimum versions.
- `cmd/sopro` has no unit tests; `sopro dev` was tested by hand.

## Engine

- **The stack of a callback is limited.** TinyGo runs event handlers on a goroutine with a fixed stack; `sopro build` sets it to 256 KB. The pages of the tutor and the reference application mount with less than 64 KB, and a test keeps it so ([ADR 0007](adr/0007-mount-methods-are-not-inlined.md)). A recursion without limit can still overflow it, and the failure is silent: the page stops responding, with no message. A type of your own with a `Mount` method should be marked `//go:noinline`; components written as functions need nothing.
- **In WebAssembly `int` has 32 bits.** `NumberInput` holds an `int`; `CurrencyInput` holds an `int64` for that reason.
- Effects declare their dependencies explicitly; a forgotten dependency is a stale screen, and nothing detects it.
- Lists are keyed and move the fewest nodes; creating 1,000 rows at once takes about three frames. Page long lists or give them virtual rows.
- JSON codecs are written by hand; there is no generator.
- `fmt`, `encoding/json`, reflection and the Unicode case tables are kept out of the framework to keep the binary small. An application that imports them pays for them (tens of kilobytes).

- A browser may refuse to change the address: Safari does after a hundred changes in thirty seconds. The application goes on and the address bar stays behind until the next change that is accepted; a reload in between opens the older address.

## Components

- `DataGrid`: no grouping, and no export other than CSV.
- Menus (`ContextMenu`, `MenuBar`, `SubMenu`): a `ContextMenu` stays at the point of the window where it was opened, and does not follow the page when it scrolls. Its items are the same wherever the click is; `OnOpen` tells the application what was clicked, for items that act on it. There are no items that are checked or chosen among (`menuitemcheckbox`, `menuitemradio`), and `MenuItemKeys` only shows the keys. The long press was written for touch screens and was not tried on one.
- `WorkspaceTabs`: the screens are kept in memory while their tabs are open, each with everything it mounted, so many heavy screens cost what they cost; nothing is unloaded on its own. `Remember` keeps which screens were open, not what was typed in them: a form half filled in is lost in a reload, after the browser asked. The question before closing a tab is shown by `WorkspaceTabs`, so a workspace that is not on the page closes nothing that is marked. Tabs are not tied to the address of the page and cannot be dragged to another place. The browser's own menu is replaced over the tabs only.
- `Window`: it is placed in the viewport, so an ancestor with a CSS transform or filter puts it in the wrong place; mount it near the root of the page. Windows stay under the menus and under every `Dialog`, which is in the browser's top layer. There is no minimizing, maximizing or snapping to the edges, and no list of the open windows. The resizing corner is on the right in right-to-left pages too, and is for a pointer: the keyboard resizes from the title bar. Position and size are kept while the application runs, not across reloads. It was not tried on a touch screen.
- `BottomSheet`: it rests at one height, that of its content or the one given; there are no intermediate heights to drag between, and dragging it up does nothing. Only the handle drags, not the content. Dragging was not tried on a touch screen.
- `Stepper`: it shows the steps and the content of the current one, and nothing else: the Back and Next buttons, and the check of a step before the next, are the application's. The content of a step is unmounted when the user leaves it, so what is typed has to live in signals. A step is "completed" when it is before the current one, which in a free stepper only means that. There are no optional steps and no steps inside steps.
- `CommandPalette`: the commands are a fixed list given when it is created, searched in memory by words that have to be contained, not by likeness or by how recently a command was used, and at most fifty are shown. There are no commands that open a second list.
- `Shortcut`: one key with modifiers, not a sequence of keys. It is heard while a dialog is open too. On a Mac, Option with a letter writes another character, so `alt` with a letter is not heard there. Combinations the browser keeps for itself never reach the page. Two shortcuts with the same keys both run.
- Editing in place (`EditCell`): one cell at a time, with a field of text, a typed input or a select; there is no editing of a whole row and no moving between cells with the arrow keys, as in a spreadsheet (Tab goes through the cells). After a value typed with the keyboard is stored and the row is drawn again, the focus goes to the new cell with the same label and value, so the label should name the cell and its row; when the application stores the value later, the focus is not restored. A value refused when the field loses the focus leaves the field open.
- CSV (`CSV`, `DownloadCSV`): the text is built in memory, in one piece. A value that a spreadsheet would run as a formula gets an apostrophe before it, which some programs show; a column with `Raw` is written as it is, and is then the application's to keep clean. There is no XLSX.
- Resizing columns (`ResizeColumns`): after the first change every column has a width in pixels and the table is their sum, so it can be narrower than its container, and a column shown later gets the width the browser gives it. Widths are whole pixels, at least 48, with no maximum and no "fit to content". Cells cut their text with an ellipsis instead of wrapping. Setting the widths back to "" on a grid with `MinWidth` loses that minimum until the table is built again. The bars are not shown in card layout.
- Moving columns (`ReorderColumns`): with a mouse or the keyboard only; a touch on a title scrolls the grid instead. A column moves among the ones pinned to its side and cannot be pinned or unpinned by the user. Nothing is announced to a screen reader when a column moves. The column chooser does not reorder. In card layout the row of titles is hidden, and with it sorting and the select-all checkbox; the filters and the totals are shown.
- `DataView` works on rows that are all in memory and computes everything again when a filter, the order or the rows change: about 20 ms for 20,000 rows in Chrome. It does not talk to a server; `RemoteView` is for that. `Number` is for whole numbers; dates, decimals and anything else need `Compare` and `Match`. Its filters are one text a field: there is no builder of conditions, no "or" between filters and no filter by a set of values. Sorting text compares it without case and accents, which is not the order of every language.
- `SortMany` needs a click with Shift: there is no way to build an order by several columns on a touch screen, and doing it from the keyboard (Shift+Enter on a title) depends on the browser and was not tested. The footer of a grid is one row, and a total is whatever the application computes: there are no built-in sums or averages. In a grid with virtual rows the footer has no `aria-rowindex`. The card layout on a phone is switched by a media query evaluated in Go, so it follows the viewport, not the width of the grid's container.
- `RemoteView` keeps no page it has shown: going back to a page asks for it again. An endless list keeps every row it asked for on the page and does not go with `VirtualRows`; a row added or removed on the server while the user scrolls can show twice or be skipped, as with any list paged by position. A request that failed is not tried again on its own.
- `Table` and `DataGrid` are separate components with overlapping features.
- Dates: times are in 24 hours, with no AM and PM and no seconds. A period, a month and a year are picked, not typed. In the grids of months and of years the keyboard moves with Tab, not with the arrows. There is no selection of several separate dates, no week or quarter picker, no duration, and no two months side by side in a period. Dates have no time zone: a `DateTimePicker` holds the wall-clock time it shows.
- `Tabs`: tabs cannot be dragged to another place, and tabs that do not fit are reached by scrolling, not from a menu. The enclosed look is drawn for tabs at the top. The scroll buttons are for tabs at the top or the bottom. In `TabsOf` the IDs must be unique and not empty. The close button of a tab is small for a finger.
- Layout: `SplitPane` has two panes and sizes in pixels; there are no nested splits made for you, no pane that collapses, and no size in percent. `ScrollArea` uses the scroll bars of the browser, thin where the browser allows. The components of the library still use their own pixel values multiplied by the density, not the steps of the spacing scale.
- Virtual rows (`VirtualList`, `VirtualRows`): every row has the same height, given in pixels; rows of different heights are not supported, so a grid with virtual rows does not expand rows and does not turn into cards. Only rows are virtual, not columns. A row that scrolls out of view is unmounted, and focus or text typed in it is lost. After a jump to a far position the rows appear on the next frame. The rows must all be in memory: there is no loading of pages while scrolling.
- `Tree` does not load children on demand and has no type-ahead.
- Searching ignores case and accents for Latin letters up to U+017F (`ui.Fold`); other scripts are compared exactly.
- Floating panels (menus, `Popover`, `Tooltip`, the list of a `Combobox`): one side and its opposite are tried, not the four; a panel larger than the window scrolls inside itself; one whose anchor scrolled out of view stays at the edge of the window instead of going with it. In a browser without the popover top layer (before 2024) a panel can still be cut by an ancestor that clips and has a transform.
- `Pagination` has previous and next only.
- Files (`client.Upload`, `client.Download`): one file per request, in the field `file` of a form; there is no upload in pieces, no resuming and no retrying on its own. The progress counts what left the browser, which can be all of a small file before the server has answered. A download passes whole through the memory of the page, and has no progress. The content of a chosen file cannot be read by the application, only sent.
- `FileUpload` sends nothing and shows no progress: the application sends the files and shows how they go. `Accept` and `MaxSize` are a help to the user, not a check. Folders cannot be dropped, files cannot be pasted, and the order of the list cannot be changed. Previews are for the images the browser can show; a very large image is decoded whole for its small picture. Dropping was tested with events made by the tests, not with a file dragged from the system by hand in every browser.
- A request that timed out may still have been carried out by the server: `TimeoutError` says the answer did not come, not that nothing happened.
- No charts, rich text, calendar, stepper or command palette.
- The locale is one for the whole application and is read when a component is created: changing language while running means building the screen again. English and Brazilian Portuguese are provided. There are no plural rules, no relative dates and no time zones.
- Right-to-left layouts use logical CSS properties but were never looked at.
- Spacing is not a token: gaps and paddings are pixel values scaled by `density`.

## Application layer

- The router has no nested routes and no scroll restoration.
- Under a base path (`sopro build -base`), links made with the router and the admin kit carry the base; an `<a>` written by hand needs `dom.Href`. Requests are not touched: an application that calls `/api/…` calls the root of the site.
- On GitHub Pages a deep link is answered with status 404 and the fallback page, which then shows the right screen. People see no difference; crawlers and link checkers do.
- `Resource` has no cache, retry or optimistic update.
- In the examples, list screens read their filters from the URL when they are mounted; changing only the query string while on the same screen does not apply them again.

## Tooling

- `sopro dev` reloads the whole page; state is lost.
- `sopro audit` compares the support script with the toolchains installed on the machine running it; with neither installed it can only say that it could not compare.
- Outside a checkout the pinned Binaryen is not installed for you; TinyGo then uses whatever `wasm-opt` it finds, and sizes differ slightly from the published ones.
- The tutor has no full-text search and no API reference generated from the source. Its code samples are written by hand beside the live examples (in a playground, beside the function that builds the component) and can drift from them.
- Benchmarks cover the engine and, since v0.1, forms and data grids (`sopro bench -suite widgets`); no other framework was measured, and nothing was measured on a modest device or under throttling.
- Safari tests and benchmarks open visible tabs and leave them open.

## The example API

`examples/api` exists for demonstrations and tests: one account with a fixed, public password, data in memory, no password hashing, attempt limiting or session expiry, and endpoints that exist only for tests. Do not deploy it.
