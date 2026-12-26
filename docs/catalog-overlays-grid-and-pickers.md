# Catalog: overlays, data grid and pickers

Work done after M5, on the branch `catalog-hardening`, in response to an external audit of the component catalog. It has two parts: fixes to what existed, and three groups of new components.

## Fixes to the foundation

| Area | Change |
|---|---|
| Form | A successful submit commits the values that were sent, so an edit made during the request stays dirty. Validators run once per validation. `Field.Remove` takes a field out of a form. A field whose control is disabled is not validated. |
| Focus | `Focusables` leaves out elements that are hidden, disabled through a fieldset or inside an inert subtree. |
| Dropdown | Menu named by its button, items out of the Tab order, Home and End, type-ahead, Tab closes. |
| Mobile drawer | A modal dialog while open: the rest of the page is inert. A drawer that starts open takes focus. Growing past the breakpoint closes it. |
| Tabs | DOM ids no longer come from the application's ids. `Manual()` separates moving focus from activating. |
| Pagination | A page past the end is shown and treated as the last one. |
| Toast | Stays while hovered or focused. |
| CSS | Logical properties and tokens for the switch, the skip link and the drawer. |
| Browser audit | Container roles (menu, dialog, radiogroup) are no longer accepted when named only by their content. |

Not done from the audit: collision-aware placement for `Dropdown` (the new `Popover` has it), a lifecycle for the timers of `Toaster`, narrower builder types, a locale provider, prefix-safe CSS section markers and tests for the icons.

## New components

| Group | Components |
|---|---|
| Disclosure and feedback | `Accordion`, `ProgressBar`, `Skeleton`, `SkeletonText` |
| Overlays | `Drawer` (a dialog on the start or end edge), `Popover`, `Tooltip` |
| Data | `DataGrid` with pinned columns, a column chooser, `Selection` and `SelectionBar`, expandable rows and a card layout below 768px |
| Forms | `Combobox` (with `Search` for remote options), `MultiSelect`, `DatePicker`, `NumberInput`, `CurrencyInput`, `NewFieldFunc`, `NewListField`, `NotEmpty` |
| Navigation | `Tree` |

Floating elements (`Popover`, `Tooltip`, the list of a combobox, the calendar and, since v0.3, every menu) use the browser's popover top layer when it exists, so they are not clipped by scrolling ancestors and sit above dialogs. Their position is computed in the bridge: preferred side, the opposite one when there is no room, kept inside the viewport, followed on scroll and resize.

Pinned columns of the grid are positioned with offsets measured in the browser, because the automatic table layout does not give a column exactly the width it was asked for.

## Sizes

Brotli, TinyGo, every file of the output (`scripts/check-budgets.sh`):

| Output | After M5 | Now | Budget |
|---|---:|---:|---:|
| examples/counter | 28,437 | 29,893 | 100 KB |
| examples/hello | 32,296 | 33,734 | 100 KB |
| examples/layout | 46,723 | 48,137 | 100 KB |
| examples/crud | 119,296 | 123,257 | 300 KB |
| examples/admin | 70,052 | 74,002 | 500 KB |
| examples/reference | 170,879 | 214,385 | 500 KB |
| docs/site | 124,792 | 188,386 | 300 KB |

Every application pays about 1.4 KB for the larger bridge (focus, isolation, anchoring and pinned-column helpers), whether it uses them or not. The documentation site grew by 63 KB because it now shows every new component. The reference application grew by 39 KB when it started using them (see below).

## In the reference application

`examples/reference` uses the new components where an admin application would:

- **Customers** is a `DataGrid`: the name pinned at the start and the actions at the end, cards on a phone, a column chooser whose choice is kept in `localStorage` with the other preferences, and a row that expands into the customer's three latest orders, loaded when it is expanded and shown in a nested grid.
- **Bulk deletion**: the selection is by ID and survives paging and filtering. The API has no bulk endpoint, so the customers are deleted one request at a time after a single confirmation; a failure stops the run, says how many were deleted and leaves the rest selected.
- **Orders** can be filtered by customer with a `Combobox` that searches on the server (`Search`), and by a range of dates with two `DatePicker`s. The filters live in the URL like the others; a customer that arrives in a link is fetched once so that the field can show a name (`Known`).

To support this, `GET /api/orders` gained the `customer`, `from` and `to` filters, and `Combobox`/`MultiSelect` gained `Known`, for labels of values that are not among the current options.

The customer form is still a page, not a `Drawer`: its address (`/customers/new`, `/customers/{id}`) is part of what the application demonstrates.

## What was verified

- `go vet`, `go build` for WebAssembly and `go test ./...` pass. `ui` is at 93.3% statement coverage.
- Chrome, headless, TinyGo and Go: the seven scenarios pass with both compilers. The reference scenario now makes 37 accessibility audits and covers the grid, the expanded row, the column chooser, bulk deletion and the new filters. The site scenario now covers 23 pages and 53 accessibility audits, and checks with real layout: the drawer on the edge, the popover and the calendar inside the viewport, the tooltip beside its control, pinned columns while the grid scrolls, the detail row staying in view, the card layout at 380px, and the combobox list as wide as its control.

## Known limitations

- **Safari and Firefox were not run.** Popover top layer, `inert`, container query units (`cqw`), `:dir()` and `ResizeObserver` are used; all are in current versions of the three engines, but that is a reading of compatibility tables, not a test.
- No screen reader was used. Keyboard behavior is tested with synthetic events.
- `Combobox` filters ignoring the case of unaccented letters only, to keep the Unicode case tables out of the binary. Use `Search` when accents matter.
- `DataGrid` in card layout hides the header row, and with it sorting and the select-all checkbox.
- `DataGrid` has no column filters, resizing, reordering, inline editing, grouping, virtualization or export.
- `Tree` does not load children on demand and has no type-ahead.
- `DatePicker` picks one date: no range, no time.
- `NumberInput` holds an `int`, which has 32 bits in WebAssembly. `CurrencyInput` holds an `int64`.
- Charts and file upload remain out of scope.
