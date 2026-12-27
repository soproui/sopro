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
  - LogView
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
  - ui/tree_load.go
  - ui/locale.go
  - ui/log.go
  - ui/calendar.go
  - ui/data.go
updated: 2026-12-27
reviewed_sources:
  - "ui/locale.go@5906cac4bbed"
  - "ui/log.go@20ee35253c80"
  - "ui/menu.go@03ad7afbe5db"
  - "ui/tree.go@fccf659c70b3"
  - "ui/tree_load.go@18e0eaf64e22"
verified_at: 2026-12-27
---

# Component library

Package `ui`: layout, controls, overlays, navigation, dates, feedback and data components, plus `ui/icons` and `ui/themes`. The tutor's page of each component is the best description of what it does.

## Where things are

| Subject | Files |
|---|---|
| Layout, tokens and themes | `ui/ui.go`, `ui/layout.go`, `ui/theme.go`, `ui/themes/themes.go` |
| Buttons, badges, chips, cards | `ui/widgets.go`, `ui/chip.go` |
| Dialog, drawer, popover, window, bottom sheet | `ui/overlay.go`, `ui/popover.go`, `ui/window.go` |
| Menus, palette, shortcuts, tabs, stepper, tree | `ui/menu.go`, `ui/palette.go`, `ui/shortcut.go`, `ui/tabs.go`, `ui/stepper.go`, `ui/tree.go`, `ui/tree_load.go` |
| Log viewer | `ui/log.go` |
| Dates and times | `ui/calendar.go`, `ui/datepicker.go`, `ui/datepickers.go`, `ui/timepicker.go` |
| Files, color, periodic reading | `ui/upload.go`, `ui/color.go`, `Every` in `ui/data.go` |

## Already there, though often thought missing

An outside evaluation on 2026-12-27 listed these as missing and they exist: `TreeNode.Icon`, an icon on a `MenuItem` (it returns a `ButtonEl`), `Footer` of `Dialog` and `Drawer`, and a reactive `router.Location()`.

## Tree and context menu (v0.4.4)

- `Load`, `Opened` and `Menu` are methods that only set a function field, so a tree that does not call them does not link what they do. `Load` lives in `ui/tree_load.go`.
- A node is expandable when it has children, or is `Lazy` and the tree has `Load`. An empty answer removes it from the open map and takes `aria-expanded` off the element.
- The keys pressed on the retry button are stopped there, or the tree would take Enter as selection.
- `ContextMenu.Items` is asked inside the check that decides whether the menu opens, also on touch at `pointerdown`.

## Log view (v0.4.5)

- `LogView` has its own virtual rows of 24px, built on the helpers of `ui/virtual.go`; `Log` keeps the last `keep` lines.
- Following stops only when the scroll position goes up, so the view moving itself to the end does not turn it off. Trimmed old lines do not move what a reader scrolled up is looking at.
- Lines do not wrap and nothing streams them: the application adds them. Limits are in `docs/limitations.md`.

## Known gaps

- `Tree` has no type-ahead, no reload of one node already loaded and no count at the end of a row: [[plans/v0-4-4-tree-menu-and-query]].
- The full list is `docs/limitations.md`, "Components".

## Related

- [[domains/data-grid]], [[domains/forms]], [[domains/charts]], [[domains/admin-kit]]
- [[rules/applications-pay-only-for-what-they-use]]
