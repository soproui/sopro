# Audit after v0.1 and the plan for the evolution

> This is the state of the tree at v0.1.0, kept as it was written, with notes added as its steps were done. What v0.4 added (translations, the loader and the splash screen, the network, storage beyond `localStorage`, installed applications, the data grid of a management system) is in [the roadmap for v0.4](v0.4-roadmap.md), with its sizes in [benchmarks/v0.4.md](benchmarks/v0.4.md).

Written on 2026-12-25, on the tree of v0.1.0 plus static files in the build. It answers one question: what does Sopro have today, measured, and what has to change for it to carry complete enterprise applications without losing what makes it small.

Everything stated as a fact here was read in the source or measured on this tree. What was not verified says so.

## 1. How the audit was done

- Read: the specification, the six ADRs, the milestone reports, `docs/limitations.md` and `docs/backlog.md`.
- Read in full: `reactive`, `core`, `bridge/bridge.js`, `cmd/sopro`. Read by its public surface and by searching for specific risks: `dom`, `html`, `ui`, `ui/admin`, `router`, `client`, `json`.
- Built every example with TinyGo 0.45.0 and Binaryen 133 and measured each file (section 3).
- Ran `go vet`, the unit tests and the tutor's browser scenarios in Chrome and Safari.

Not done in this audit: no profiling of memory in a long session, no measurement on a modest device, no Firefox, no screen reader. Those remain open (section 6).

## 2. What exists

| Layer | Package | Lines (code / tests) | State |
|---|---|---|---|
| Reactivity | `reactive` | 330 / 253 | Signals, computed, effects with explicit dependencies, batching, scopes with children. Cycle detection (100 runs per flush). |
| Browser | `dom` | 1,364 / 24 | `syscall/js` behind a small API, with an in-memory twin used by every native test. Storage, media queries, timers, fetch, clipboard, history. |
| Components | `core` | 433 / 396 | Mount, unmount, context values, `If`, `Switch`, keyed `For`. |
| Elements | `html` | 385 / 121 | Semantic elements, events, reactive text and attributes. No way to set HTML from data. |
| Widgets | `ui` | 5,486 / 2,244 | 70 constructors: layout, theme, display, overlays, forms, pickers, table, data grid, tree. |
| Admin | `ui/admin` | 560 / 388 | Sidebar, app bar, navigation, breadcrumb, user menu, bell, page header, footer. |
| Themes, icons | `ui/themes`, `ui/icons` | 153 / 66 | Five ready themes; 20 icons, each a function, so unused ones are not shipped. |
| Data | `json`, `client`, `router` | 1,254 / 706 | Reflection-free JSON, HTTP client with cancellation and typed errors, `Resource`, router with guards and a base path. |
| Tooling | `cmd/sopro` | 1,400 / 65 | `new`, `dev`, `build`, `serve`, `size`, `audit`, `test`, `bench`, `version`. |
| JavaScript | `bridge/bridge.js` | 124 lines, 1,997 bytes Brotli | Loader, storage guards, focus helpers, pinned-column offsets, popover placement. |

## 3. Baseline

TinyGo 0.45.0, `-opt z -no-debug`, Binaryen 133, macOS arm64. Bytes; "transfer" is the Brotli (`-q 11`) total of every file of the build. The compiler's support script (`runtime.js`, 4,378 bytes Brotli) and the bridge (1,997) are the same in every row.

| Build | WASM raw | WASM gzip -9 | WASM Brotli | CSS Brotli | Transfer |
|---|---:|---:|---:|---:|---:|
| counter | 79,608 | 28,167 | 23,534 | — | 30,078 |
| hello | 88,003 | 30,935 | 25,934 | 1,499 | 33,992 |
| layout | 159,176 | 50,091 | 40,301 | 1,576 | 48,436 |
| admin | 270,628 | 81,773 | 64,487 | 3,278 | 74,324 |
| crud | 503,026 | 150,426 | 113,064 | 4,132 | 123,757 |
| reference | 985,637 | 288,546 | 203,005 | 5,578 | 215,143 |
| tutor | 1,190,603 | 355,030 | 246,102 | 6,279 | 308,741 |

The tutor's total includes 49,777 bytes of images (logo and page icon), which do not compress.

Timings of the engine at v0.1 are in `docs/benchmarks/v0.1-*.json` (a keyed list on `core` and `html` alone: create, update, swap and remove rows).

### 3.1 Widgets

`sopro bench -suite widgets` drives `benchmarks/widgets`: record screens with 30 and 100 controls of six kinds, and list screens with 50 and 1,000 rows (six columns, two pinned, a badge, two icon buttons and a selection checkbox per row). Median of 50 samples in Chrome 159 (5 page loads) and of 30 in Safari 27.2 (3 loads), milliseconds, TinyGo, same machine. Safari's clock has a 1 ms resolution. Full results: `docs/benchmarks/widgets-chrome.json` and `widgets-safari.json`.

| Scenario | Chrome | Safari |
|---|---:|---:|
| Mount a form of 30 controls | 2.9 | 4 |
| Mount a form of 100 controls | 7.6 | 11 |
| Type in one field of the 100 | 0.2 | < 1 |
| Validate the 100 | 0.8 | 7.5 |
| Unmount the form of 100 | 0.5 | 1 |
| Mount a grid of 50 rows | 15.5 | 25.5 |
| Leave the grid of 50 for the form of 30 | 4.3 | 6 |
| Come back to the grid of 50 | 13.2 | 22 |
| Mount a grid of 1,000 rows | 307 | 478 |
| Reverse the order of the 1,000 | 40 | 131 |
| Select all 1,000 | 36 | 56 |
| Unmount the grid of 1,000 | 15.7 | 46 |

What each screen keeps alive while shown (the same in both browsers):

| Screen | Elements | Callbacks | Heap |
|---|---:|---:|---:|
| Form, 30 controls | 154 | 56 | 25 KB |
| Form, 100 controls | 505 | 184 | 149 KB |
| Grid, 50 rows | 1,362 | 151 | 67 KB |
| Grid, 1,000 rows | 27,012 | 3,001 | 1,860 KB |

After 50 more cycles of form, grid, form, empty: 9 callbacks before and 9 after, heap in use 1,403 KB before and after. Nothing leaks in this path. At rest nothing is scheduled.

What the numbers say:

- **Forms are not a problem.** A hundred controls mount in half a frame and typing touches one field.
- **A page of 50 rows costs about one frame**, and the grid, not the form, is what a navigation pays for.
- **A thousand grid rows cost 19 frames in Chrome and 29 in Safari**, five to seven times the engine's bare list of the same length (42 ms at v0.1). A grid row is 27 elements and 3 callbacks against 7 and 1; the cost follows the number of elements, each of which is several crossings into JavaScript. The 95th percentile is above one second, while the WebAssembly memory grows.
- Three levers, in order of expected gain: do not create the rows that are not on screen (virtualization), create a row in fewer crossings (batched creation in the bridge), and make a row out of fewer elements (the grid wraps each cell text in a `span`). The first changes what the grid can be used for; the other two make every page of it cheaper.

Not measured yet: CPU and network throttling, a modest device, a cold start against a cached one, and a long session of a real application.

## 4. Findings

### 4.1 Reactive engine

- Sound and small. Subscriptions are released by scopes; a disposed child scope is unlinked from its parent (tested with 1,000 children). An effect disposed while queued does not run.
- **Dependencies are explicit.** A forgotten one is a stale screen and nothing detects it. Automatic tracking would cost code and a global "current effect"; the cheaper answer is a development-build check that reports a signal read by an effect that does not list it. Open decision.
- **A computed value is eager**: it recalculates when a dependency changes even when nobody reads it. Fine at today's scale; it matters for derived state of a 100,000-row grid.
- No benchmark of allocations per update in the browser. The native benchmark exists (`BenchmarkSignalSetWithEffect`).

### 4.2 DOM layer and bridge

- Every listener registered through `html` is tied to the component's scope and releases its JavaScript callback on unmount. `dom.LiveCallbacks` counts them; the examples show the count and the browser scenarios compare it before and after mounting and unmounting.
- **Each listener is one `js.FuncOf`.** A grid page of 50 rows with three controls per row holds 150 or more callbacks. Event delegation (one listener per container, dispatch by a data attribute) would cut that and the cost of mounting rows. It is the main candidate for an engine change and needs a measurement first.
- **Each DOM call crosses the WebAssembly boundary.** Creating an element with a class, two attributes and a text is five crossings. A batched "create this subtree" call in the bridge could cut it; this is exactly the kind of abstraction that must prove itself in a benchmark before being written.
- Global listeners exist only while something is open: popover placement listens to `scroll` and `resize`, and an open menu or popover listens to `click` on the root to close itself. Nothing global is held by a closed component.
- `dom` has 24 lines of tests of its own; it is exercised through every other package's tests, not directly.

### 4.3 Components and lifecycle

- `For` re-renders the item that changed and keeps the others; `Switch` disposes the old branch before mounting the new one.
- **The toaster's timers are not owned by a scope**: a toaster removed from the page keeps its timers until they fire. Known, listed in the backlog, still open.
- **Mounting is recursive** and TinyGo gives callbacks a fixed stack (256 KB, ADR 0006). An overflow is silent. *Resolved in step 3:* TinyGo was inlining every `Mount` into the interface dispatch function, which then reserved 10 KB per level of nesting. With `//go:noinline` the tutor's deepest page went from about 240 KB of stack to under 48 KB (ADR 0007), and two tests guard it.
- Nothing virtualizes. 1,000 rows take about three frames to create.

### 4.4 Styling

- About 35 tokens as CSS custom properties; themes and schemes change at run time without rebuilding the tree; a subtree can have its own theme and scheme. Reduced motion is respected.
- **Spacing is not a token.** Gaps and paddings are pixel values multiplied by `--sopro-density`. (After this audit, step 9: applications have a spacing scale, `GapOf` and `PaddingOf`; the components themselves still use their own values. The presets `Compact`, `Comfortable` and `Spacious` exist as `ui.Density`.)
- CSS is selected by the symbols present in the binary, by substring: a class name that is a prefix of another can keep a section it does not need. Known, open.
- Breakpoints are media queries on the viewport. A component inside a narrow panel does not adapt; container queries are used in one place only.
- Per-component style overrides exist as `Class`, `Attr` and `Style` on layout; widgets do not all expose `Style`.

### 4.5 Forms

- Typed fields, synchronous validators, server errors mapped by field name, dirty state, submission state, duplicate-submission guard, focus on the first invalid field, removal of a field.
- Asynchronous validation, rules between fields, field arrays and the warning before leaving with unsaved changes were added in step 6. Still missing: a schema that describes a whole form, and steps (a wizard) as a first-class notion.
- `Fieldset` exists only inside `RadioGroup`. There is no general one.

### 4.6 Internationalization

*Since this audit: `ui.Locale`, `locale/ptbr` and `ui.Fold` were added (step 2 of section 7). What follows describes v0.1.0.*

- Built-in texts are English defaults replaceable per instance (`Labels`, `CloseLabel`, …). **There is no locale provider**, so an application in Portuguese repeats its labels on every component.
- Dates have two formats; numbers and currency are formatted by `CurrencyInput` alone.
- Case-insensitive search ignores accents only for unaccented letters, because the Unicode case tables are kept out of the binary on purpose. A small folding table for Latin scripts is the proportionate fix.
- Right-to-left: logical properties are used; never looked at.

### 4.7 Accessibility

- Native elements first (`<dialog>`, `<button>`, `<table>`, `<fieldset>` in the radio group), focus trap and return, `inert` outside drawers, roving focus in tabs, tree and menus, live regions for toasts. An automated structural audit runs in every browser scenario.
- Not verified: any screen reader, real key presses, touch, a virtual keyboard, an IME. The grid's card layout hides the header row, and with it sorting and select-all.

### 4.8 Router, client and storage

- Router: parameters, redirects, guards, base path, no remount on query change. Missing: nested routes, scroll restoration, a way for a mounted page to follow its query string.
- Client: JSON over fetch with cancellation, typed errors, error observer. Missing: timeouts, upload with progress, download, cache, retry, SSE, WebSocket.
- Storage: `localStorage` only, behind guards. No `sessionStorage`, no IndexedDB, no connectivity signal.

### 4.9 Build and tooling

- One Go binary drives everything; no Node.js. The output is audited: only generated files plus inert static files.
- Missing: `sopro doctor` (the checks exist, scattered in `build` and `audit`), a `preview` alias for `serve`, unit tests for most of `cmd/sopro`, state kept across reloads in `dev`.
- Until this change an application could not ship an image or a page icon. `sopro build` now copies the package's `static` directory and writes the icon link.

## 5. Catalog against the requested scope

**I** implemented, **P** partial, **—** absent. "Partial" names what is there.

| Area | I | P | — |
|---|---|---|---|
| Layout | Box, HBox, VBox, Grid (responsive columns), Spacer, Divider; width, height, min/max, padding, margin, gap, grow, shrink, align, justify, span, overflow, wrap, per-breakpoint values | Flex (HBox/VBox with `Wrap`), Container (`MaxWidth`), Collapse (Accordion), Sticky (app bar only), Toolbar (app bar) | DockPanel, VirtualList, VirtualGrid, DashboardGrid; flex-basis, position, z-index as properties (Stack, Center, AspectRatio, ScrollArea and SplitPane were added in step 9) |
| Theme | Tokens, global and local themes, light, dark, system, run-time change, custom classes and attributes | Density (one factor), per-component style | Spacing tokens, density presets, headless mode, per-corner and per-side borders as API |
| Form controls | Input, TextArea, Select, MultiSelect, Combobox (local and remote), Checkbox, RadioGroup, Switch, NumberInput, CurrencyInput | Password, email, search (Input with `Type`); Autocomplete (Combobox) | MaskedInput, PhoneInput, DecimalInput, PercentageInput, CheckboxGroup, ToggleButton and group, SegmentedControl, Slider, RangeSlider, ColorPicker, Rating, OTPInput, TagInput, FileUpload, ImageUpload, SignaturePad, TreeSelect, TransferList, InputGroup, Fieldset, FormSection, FormArray |
| Input features | Label above, placeholder, help, validation message, disabled, required | Icons (in buttons only) | Label beside, floating, inset; prefix, suffix, embedded buttons, clear, read-only, loading, masks, counter, length limit shown |
| Form engine | Sync validation, reset, dirty, touched, submitting, server errors, duplicate guard, debounce | Dependent and conditional fields (by hand, with `If` and `Field.Remove`) | Async validation with cancellation, cross-field rules, nested forms, arrays, unsaved-changes guard |
| Dates | DatePicker, inline Calendar, DateRangePicker with presets, MonthPicker, YearPicker, TimePicker, DateTimePicker, disabled dates (added after this audit, step 7) | — | Multiple dates, week, quarter, duration, AM/PM, two months side by side |
| Tabs | Four positions, three looks, automatic and manual activation, keyboard, closable and dynamic tabs, scroll buttons, panels lazy, kept or eager (added after this audit, step 8) | — | Reorder by dragging, overflow menu, URL sync helper, WorkspaceTabs |
| Data | DataGrid: single sort, remote paging, pinned columns and header, column chooser persisted, selection and bulk actions, row expansion with nested grid, cards, loading and empty states; Table; Tree; Pagination (previous/next) | Custom renderers (cell functions), error state (by composition) | Multi-sort, column and global filters, local paging, infinite scroll, virtualization, grouped headers, resize, reorder, grouping, totals, footer, inline and row editing, context menu, keyboard cell navigation, copy, CSV, TreeGrid, PropertyGrid, FilterBuilder, ListView |
| Navigation | NavMenu, NavGroup, Breadcrumb, Dropdown menu; MenuBar, ContextMenu and SubMenu (added after this audit, step 13a) | — | MegaMenu, NavigationRail, BottomNavigation, SplitButton, ButtonGroup, CommandPalette, SpeedDial, FAB, Stepper, Wizard, shortcuts |
| Overlays | Dialog, ConfirmDialog, Drawer (start, end), Popover (flips, stays in view), Tooltip; Escape, focus trap and return, scroll lock | Dropdown (does not flip) | Drawer top and bottom, BottomSheet, ConfirmationPopover, FloatingWindow, Lightbox; resize, drag, maximize, minimize |
| Display, feedback | Text, Heading, Icon, Avatar, Badge, Card, Accordion, Divider, Alert, Toast, ProgressBar, Skeleton, Spinner, EmptyState | Link (router link), ErrorState (by composition) | AvatarGroup, Chip, Snackbar, CircularProgress, Timeline, DescriptionList, Statistic, Meter, Carousel, Gallery, ImageViewer, Countdown |
| Admin kit | Sidebar (left, right, collapsed to icons, drawer on a phone), AppBar, Content, Footer, PageHeader, NavMenu, NavGroup, Breadcrumb, UserMenu, NotificationBell; three layouts in the reference application | Theme switcher (written in the examples) | NotificationCenter, TenantSwitcher, LanguageSwitcher, resizable sidebar, bottom navigation, favorites, WorkspaceTabs |
| Charts | — | — | Everything |
| Specialized | — | — | Everything (Scheduler, Gantt, Kanban, …) |
| Integration | GET, POST, PUT, PATCH, DELETE, JSON, cancellation, headers, typed errors, localStorage, debounce | Authentication (session example, error observer) | Timeout, upload, progress, download, cache, SSE, WebSocket, sessionStorage, IndexedDB, connectivity, PWA |
| CLI | new, dev (live reload), build, serve, test, audit, bench, size, version | — | doctor, preview |

## 6. Risks

1. **Size grows with the catalog.** The tutor uses every component and transfers 246 KB of WebAssembly; the reference application 203 KB. TinyGo removes unused functions, but one component with many options keeps the code of all of them. Splitting options into separate constructors or packages is what keeps an application that uses a plain grid from paying for inline editing. Each new family must come with its own size probe in `benchmarks/sizes`. Measured in step 11: an option written as a method of a generic component (`GridEl[T, K]`) that stores a function in the component cost 1.2 KB in every application with a grid, used or not, and nothing as a function that takes the grid (`ui.VirtualRows`). Options of generic components that bring code should be functions.
2. **One binary per application.** WebAssembly built by TinyGo cannot load code on demand. "Lazy loading" of modules is not available; optional packages help only at build time. This must be said plainly in the specification.
3. **The callback stack** (4.3) was the failure that would be hardest for a user to diagnose. Its cause was found and removed (ADR 0007); the margin is now about five times what the deepest page needs.
4. **Unverified assistive technology.** Firefox entered the routine with step 4: every scenario runs in it, headless, locally and in CI. No screen reader has been used yet, and every new component adds to that debt.
5. **Scope.** The requested list has about 200 components. Built at the quality bar of this project (tests in two browsers, documentation with a playground, size probe), that is many months of work. The order in section 7 puts first what the reference application and a real back office need.

## 7. Proposed order of work

Each step ends with tests, a TinyGo build, sizes against the baseline, documentation with a playground and the specification updated. Steps marked done are finished; the others have not started.

**Phase 1 — foundation**

1. Benchmarks first: done, section 3.1. They are the baseline for every engine change below.
2. Locale provider: done. `ui.Locale` and `ui.SetLocale`, `locale/ptbr`, formatting helpers, `ui.Fold`.
3. Input: done. Prefix, suffix, clear button, read-only, loading, counter and label positions (above, beside, floating, inset), with `ui.WithFields` for a whole form. `Input`, `TextArea` and `Select` now share the field shell of the other controls.
4. Masks: done. `ui.NewMask` with alternatives and `Input.Mask`; CPF, CNPJ (alphanumeric), CEP and phone with check digits in `locale/ptbr`. Date, time and number masks come with their own controls (steps 7 and `NumberInput`).
5. Grouping: done. `Fieldset`, `FormSection`, `CheckboxGroup` and `InputGroup`.
6. Form engine: done. `CheckAsync` with cancellation, `Rule` between fields, `FieldList`, `LeaveGuard` and `Router.Block`.
7. Calendar: done. One calendar core (days, months, years) under `DatePicker`, `Calendar`, `DateRangePicker` with presets, `MonthPicker`, `YearPicker`, `TimePicker` and `DateTimePicker`; disabled dates.
8. Tabs: done. Four positions, three looks, icon, badge, disabled and closable tabs, a list that changes (`TabsOf`), scroll buttons, and panels built when shown, kept or all at once.
9. Layout: done. `Stack`, `Center`, `AspectRatio`, `ScrollArea` and `SplitPane`; a spacing scale that follows the density (`GapOf`, `PaddingOf`, `Theme.Space`). The density presets (`Compact`, `Comfortable`, `Spacious`) were already there.

**Phase 2 — enterprise applications**

10. Event delegation and batched DOM creation, if the benchmarks of step 1 justify them.
11. Virtual rows: done, before step 10. `VirtualList` and `VirtualRows`, with rows of one height. A grid of 10,000 virtual rows mounts in 9 ms in Chrome and keeps 612 elements alive, against 294 ms and 27,012 elements for 1,000 ordinary rows (`docs/benchmarks/widgets-chrome.json`). Step 10 is to be decided on these numbers: what is left to gain is the cost of the rows of one page.
12. Data grid, in three parts.
    - 12a, data: done. `DataView` filters, sorts by several fields and pages rows in memory; the grid gained a row of filters (`ColumnFilters`), a row of totals (`ColumnFooters`) and sorting by several columns (`SortMany`). They are functions that take the grid, not fields of the column or methods: two more fields in `GridColumn` alone cost the reference application, which uses none of this, 2.5 KB of WebAssembly, and the hooks that replaced them cost it 2.5 KB uncompressed, 0.9 KB compressed. Filtering 20,000 rows on a key press takes about 20 ms in Chrome.
    - `Table` versus `DataGrid`: both stay. Measured with TinyGo on a page with one table of one sortable column, compressed with gzip: `Table` adds 19 KB of WebAssembly and 0.4 KB of CSS to a page without it, `DataGrid` 41 KB and 2.4 KB. A `DataView` with filters, totals, several orders and pagination adds 14 KB more. A screen that only lists pays half with `Table`.
    - 12b, columns: done. `ResizeColumns` and `ReorderColumns`, functions that take the grid and a signal with what the user chose. A grid without them pays 0.3 KB for the two hooks. Dragging was tried with a real mouse in Chrome, including a drag that starts on a sort button and must not sort; the automated checks use synthetic pointer events.
    - 12c, editing and export: done. `EditCell` is a component for the cell of a column, not a feature of the grid, and `CSV` a function over the rows, so neither adds a byte to an application that does not use them (the reference application did not change). The browser test found that a byte order mark at the start of a Go string is dropped on its way to JavaScript; `dom.Download` puts it back. Not done: editing of a whole row, moving between cells with the arrows, XLSX.
13. Navigation, in three parts.
    - 13a, menus: done. `ContextMenu`, `MenuBar` with `Menu`, `SubMenu`, `MenuSeparator` and `MenuItemKeys`. They are new components beside `Dropdown`, which was left as it was so that an application with only a dropdown does not grow; `SubMenu` handles its own keys and stops them, which is what lets it work inside the three kinds of menu without them knowing. Tried with a real mouse and keyboard in Chrome; the long press was not tried on a touch screen.
    - 13b, stepper, palette and shortcuts: done. `Stepper`, `CommandPalette`, `Shortcut` and `ShortcutLabel`. The stepper leaves the Back and Next buttons, and the check of each step, to the application. The palette is a native `<dialog>` with a combobox over a listbox. Two texts were added to `Locale`, which every application carries.
    - 13c, workspace: done. `admin.Workspace` and `admin.WorkspaceTabs`, built on `TabsOf` with kept panels and scroll buttons and on `ContextMenu`, which gained `OnOpen` for it. The budget of the tutor went from 500 KB to 1 MB: it shows every component on one site, so it is not what an application pays, and the budgets of the examples and of the reference application did not change.
14. Overlays: done. `Drawer` gained `Top`, `Bottom` and `Height`; `BottomSheet` and `Window` are new. The drawer and the sheet are the native `<dialog>` with other styles, so focus and closing are the browser's; a window is not modal and is an ordinary element placed in the viewport. Each has its own section of CSS, and an application without them did not grow. Writing the browser check for the sheet found that a dialog closed and opened again at once stayed closed, which was fixed in `Dialog`. Moving and resizing were tried with a real mouse in Chrome; dragging the sheet was checked with synthetic pointer events only, and nothing was tried on a touch screen. Not done: minimizing and maximizing a window, snapping to the edges, a sheet with several resting heights.
15. Client: timeout, upload with progress, download; `FileUpload`. Done, as step 3 of [the roadmap for v0.3](v0.3-roadmap.md), which orders what comes next.

**Phase 3 — visualization** (after v0.4, which is about the documentation, translations and working offline: see [the roadmap for v0.4](v0.4-roadmap.md))

16. Charts in a separate package, SVG first: shared scales, axes and legend; line, area, bar, pie, sparkline, gauge.
17. Kanban and scheduler, each with a feasibility note before any code.

**Phase 4 — consolidation**

18. A screen reader in the routine (Firefox is in since step 4); the remaining items of `docs/backlog.md`; the reference application rebuilt on the new components.

Specialized modules (PDF viewer, spreadsheet, rich text, maps, code editor) are not planned. Each needs its own feasibility study, and several cannot be done well without a library the project forbids.

## 8. Decisions that need the maintainer

- **Reactive dependencies**: keep them explicit and add a development-build check, or move to automatic tracking.
- **Event delegation**: an engine change that touches `html` and `dom`. To be decided on the numbers of step 1.
- **`Table` and `DataGrid`**: decided on 2026-12-25, with the sizes of step 12a: both stay.
- **Builders**: decided on 2026-12-25. Chained setters returning the concrete type stay; the whole catalog and the tutor already use them.
- **Package layout**: keep everything in `ui`, or move families to their own packages (`ui/grid`, `ui/calendar`, `charts`). Size probes should decide; a move breaks imports.
