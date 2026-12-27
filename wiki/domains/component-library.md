---
type: domain
title: "Component library"
status: active
aliases:
  - widgets
  - Dialog
  - Drawer
  - Tree
  - Chip
  - Badge
code_paths:
  - ui/ui.go
  - ui/widgets.go
  - ui/chip.go
  - ui/overlay.go
  - ui/popover.go
  - ui/window.go
  - ui/menu.go
  - ui/tabs.go
  - ui/tree.go
  - ui/calendar.go
  - ui/data.go
updated: 2026-12-27
---

# Component library

Package `ui`: layout, controls, overlays, navigation, dates, feedback and data components, plus `ui/icons` and `ui/themes`. The tutor's page of each component is the best description of what it does.

## Where things are

| Subject | Files |
|---|---|
| Layout, tokens and themes | `ui/ui.go`, `ui/layout.go`, `ui/theme.go`, `ui/themes/themes.go` |
| Buttons, badges, chips, cards | `ui/widgets.go`, `ui/chip.go` |
| Dialog, drawer, popover, window, bottom sheet | `ui/overlay.go`, `ui/popover.go`, `ui/window.go` |
| Menus, palette, shortcuts, tabs, stepper, tree | `ui/menu.go`, `ui/palette.go`, `ui/shortcut.go`, `ui/tabs.go`, `ui/stepper.go`, `ui/tree.go` |
| Dates and times | `ui/calendar.go`, `ui/datepicker.go`, `ui/datepickers.go`, `ui/timepicker.go` |
| Files, color, periodic reading | `ui/upload.go`, `ui/color.go`, `Every` in `ui/data.go` |

## Already there, though often thought missing

An outside evaluation on 2026-12-27 listed these as missing and they exist: `TreeNode.Icon`, an icon on a `MenuItem` (it returns a `ButtonEl`), `Footer` of `Dialog` and `Drawer`, and a reactive `router.Location()`.

## Known gaps

- `Tree` has no lazy children; `ContextMenu` has the same items wherever the click is: [[plans/v0-4-4-tree-menu-and-query]].
- The full list is `docs/limitations.md`, "Components".

## Related

- [[domains/data-grid]], [[domains/forms]], [[domains/charts]], [[domains/admin-kit]]
- [[rules/applications-pay-only-for-what-they-use]]
