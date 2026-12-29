---
type: rule
title: "Optional grid features are functions"
status: active
aliases:
  - generic methods
  - binary growth
code_paths:
  - ui/gridhead.go
  - ui/gridgroup.go
  - ui/gridrowedit.go
  - ui/gridcols.go
  - ui/virtual.go
updated: 2026-12-27
reviewed_sources:
  - "ui/gridcols.go@99d6a04edd47"
  - "ui/gridgroup.go@c76346fe246d"
  - "ui/gridhead.go@e7d509f4f759"
  - "ui/gridrowedit.go@2afb7f42ad04"
  - "ui/virtual.go@17ec7271041b"
verified_at: 2026-12-28
---

# Optional grid features are functions

What a `DataGrid` may or may not have is a free function that takes the grid (`ui.GroupRows(grid, ...)`), with hooks that are not generic, and not a method or a field of the grid.

## Why

Methods and closures of a generic type stay in the binary of every application with a grid. The first form of the filters cost the reference application up to 5.7 KB of raw WebAssembly.

## Where it applies

[[domains/data-grid]]. The same idea put `Pager` outside `Pagination` and masks behind hooks.

## Evidence

- `HeaderFilters`, `ColumnMenu`, `GroupRows`, `EditRows`, `VirtualRows`, `SortMany`, `ResizeColumns` and `ReorderColumns` are functions.
- Contract: `SOPRO-SPEC.md`, section 18.8.
