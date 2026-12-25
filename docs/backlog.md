# Backlog after v0.1

The order of the larger work, with the reasons for it, is in [evolution-audit.md](evolution-audit.md), section 7. This page keeps the smaller, known items.

What is known to be missing, in the order it is likely to be done. It is a list of intentions for a spare-time project, not a schedule. The specification ([SOPRO-SPEC.md](../SOPRO-SPEC.md), section 14) puts all of this under "P1, after the MVP".

## First: what v0.1 left unverified

- Execute the manual screen reader script of [accessibility.md](accessibility.md) with VoiceOver and NVDA, and fix what it finds.
- Test with real key presses (WebDriver actions) instead of synthetic events.
- Make a stack overflow fail loudly. Its cause in deep pages was removed (ADR 0007), but a recursion without limit still stops the program without a message.
- Unit tests for `cmd/sopro`; an automated test of `sopro dev`.

## Foundation

- Dropdown placement that flips and clamps, sharing the popover's positioning.
- One owner for the timers of the toaster, so that a toaster removed from the page cancels them.
- CSS selection markers that cannot be matched by a longer class name.
- Tests for the icons (every icon renders, is hidden from assistive technology, has a unique name).
- Typed builders: decide whether chained setters keep returning the concrete type or move to options, before the API is frozen.
- A JSON codec generator.

## Components

- `DataGrid`: sorting and select-all in card layout, editing of a whole row and moving between cells with the arrow keys, export to XLSX; moving columns by touch and from the column chooser, pinning by the user, fitting a column to its content; a filter by a set of values and by a period; several orders on a touch screen; groups of rows with subtotals.
- Decide whether `Table` remains or becomes a preset of `DataGrid`.
- Dates: several separate dates, week and quarter, duration, AM and PM, two months side by side, arrow keys in the months and years.
- `Tabs`: reorder by dragging, a menu for the tabs that do not fit, a helper to keep the selected tab in the URL.
- Layout: `SplitPane` with more than two panes, a pane that collapses and sizes in percent; shadows at the edges of a `ScrollArea`; move the paddings and gaps of the components to the spacing scale.
- Virtual rows: rows of different heights, virtual columns, loading pages while scrolling, keeping focus in a row that leaves the view, keyboard navigation between rows.
- `Tree` with lazy children and type-ahead.
- Workspace tabs: saving and restoring the open tabs, tabs tied to routes, dragging a tab to another place, a limit of open tabs.
- Menus: checked and radio items, a menu that turns to the other side when it has no room.
- Stepper with optional steps and a wizard that checks each step; a command palette with commands loaded as the user types, recent commands and a second level; shortcuts made of a sequence of keys, and a list of the shortcuts of a page.
- File upload, charts.
- Page numbers and a page-size selector in `Pagination`.

## Application layer

- Router: nested routes, scroll restoration, and a way for a mounted page to follow changes of its query string.
- `Resource`: cache, retry, optimistic updates.
- A form in a drawer or dialog that has its own address (the recipe in the tutor keeps it in a signal).

## Tooling and documentation

- An API reference generated from the source; search in the text of the tutor (the menu can already be filtered); code samples checked against the live examples.
- `sopro dev` that keeps state across rebuilds, if it can be done cheaply.
- Install the pinned toolchain outside a checkout (`sopro toolchain install`).
- Windows support in the toolchain script.

## Measurements

- The same scenarios in other stacks (the specification names Blazor WebAssembly, React and Svelte), with pinned versions and published scripts. Until that exists, nothing here supports a comparison with any other framework.

## Before v1.0

The specification asks for the complete enterprise catalog, a security and stability review, and a performance audit. None of the three has started.
