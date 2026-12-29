---
type: domain
title: "Data grid"
status: active
aliases:
  - DataGrid
  - DataView
  - RemoteView
  - grade
code_paths:
  - ui/grid.go
  - ui/gridcols.go
  - ui/gridgroup.go
  - ui/gridhead.go
  - ui/gridrow.go
  - ui/gridrowedit.go
  - ui/dataview.go
  - ui/remoteview.go
  - ui/endless.go
  - ui/csv.go
  - ui/pager.go
updated: 2026-12-28
reviewed_sources:
  - "ui/dataview.go@4c0e69b9a750"
  - "ui/endless.go@4baa58911835"
  - "ui/grid.go@4a9b1bc5501f"
  - "ui/gridcols.go@99d6a04edd47"
  - "ui/gridgroup.go@c76346fe246d"
  - "ui/gridhead.go@e7d509f4f759"
  - "ui/gridrow.go@126690c831ca"
  - "ui/gridrowedit.go@2afb7f42ad04"
verified_at: 2026-12-28
---

# Data grid

`ui.DataGrid` and the views that feed it. It is what sets Sopro apart for management systems.

## Parts

- `DataGrid(rows, key, columns...)` in `ui/grid.go` draws the rows: pinned and hidden columns, expanded rows, selection, cards on a phone, toolbar and pager inside the frame.
- `DataView` (`ui/dataview.go`) filters, sorts and pages rows in memory. `RemoteView` and `EndlessRows` (`ui/remoteview.go`, `ui/endless.go`) do it with a server.
- Options are functions over the grid: `HeaderFilters`, `ColumnMenu`, `GroupRows`, `GroupTotals`, `EditRows`, `VirtualRows`, `SortMany`, `ResizeColumns`, `ReorderColumns`; see [[rules/optional-grid-features-are-functions]].
- `ui/gridrow.go` (v0.4.7): `OnRowClick`, `RowClass` and `Current` add functions to `rowParts`, which run for each row; `RowMenu` is a package function. `Current` is the record open beside the grid and is apart from `Selection`. `OnRowClickIf` is for rows that are not all pressed. `ToolbarRow` adds lines under the toolbar; one with only a `SelectionBar` keeps its room and says that none is selected, so that the rows do not move from under the pointer.
- Cards: `GridColumn.CardTitle` is the title of each card, and `CardsSkipEmpty` hides the empty cells in the stylesheet, with `:empty` and `:has()`.
- `CSV` and `DownloadCSV` (`ui/csv.go`) export, and protect a value that a spreadsheet would run as a formula.
- The default frame separates the toolbar surfaces from the shaded header. A 3px mark reinforces row selection. A numbered pager within a narrow container keeps the current page and arrows, dropping the outer arrows at the narrowest size. The active page is solid in a grid bar and subtle when standalone.

## Traps

- A row must be `comparable`: a struct with a slice does not compile as a row of `DataGrid`. Use `DataGridFunc`, which takes the comparison.
- The state of hidden columns, order, widths and groups is text: a column ID must not have `,` `:` `|` `#` or `~`.
- A column with no `ID` is found by its `Title`; read it with the method `id()` and not the field.
- `Selection` keeps keys of rows that left the list.
- `VirtualRows` does not go with expanded rows, cards or groups.

## Evidence

- `ui/v047_data_test.go`, `ui/v047_round2_test.go`, `TestShell` and `TestPanels` in a browser.
- `ui/grid_test.go`, `ui/dataview_test.go`, `ui/hardening_test.go`; limits in `docs/limitations.md`.
