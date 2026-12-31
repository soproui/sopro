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
  - ui/card.go
  - ui/list.go
  - ui/segmented.go
  - ui/filter.go
  - ui/progress.go
  - ui/accordion.go
  - ui/palette.go
  - ui/theme.go
  - ui/v047_data_test.go
  - ui/v047_display_test.go
  - ui/calendar.go
  - ui/data.go
updated: 2026-12-31
reviewed_sources:
  - "ui/accordion.go@cf1785ddfd68"
  - "ui/card.go@73db69e8e3cc"
  - "ui/chip.go@a064b3d356ca"
  - "ui/data.go@8e2473f7362e"
  - "ui/filter.go@c1fee55865f5"
  - "ui/list.go@3e975f8da6da"
  - "ui/locale.go@67a47a59bc42"
  - "ui/log.go@146638ad29de"
  - "ui/menu.go@05e4028830d4"
  - "ui/overlay.go@3bb8f7ac1758"
  - "ui/palette.go@27c19f997697"
  - "ui/progress.go@a9d5c2223c14"
  - "ui/segmented.go@dbb60aa62530"
  - "ui/theme.go@9eb8a20b4c2d"
  - "ui/tree.go@4eb73407fe24"
  - "ui/tree_load.go@18e0eaf64e22"
  - "ui/ui.go@b1fc16aca7c2"
  - "ui/v047_data_test.go@644f87540ee3"
  - "ui/v047_display_test.go@70c76fbaa63b"
  - "ui/widgets.go@fcdca646e56c"
verified_at: 2026-12-31
---

# Component library

Package `ui`: layout, controls, overlays, navigation, dates, feedback and data components, plus `ui/icons` and `ui/themes`. The tutor's page of each component is the best description of what it does.

## Where things are

| Subject | Files |
|---|---|
| Layout, tokens and themes | `ui/ui.go`, `ui/layout.go`, `ui/theme.go`, `ui/themes/themes.go` |
| Buttons, badges, chips, alerts | `ui/widgets.go`, `ui/chip.go` |
| Cards, lists, names and values, segmented options | `ui/card.go`, `ui/list.go`, `ui/segmented.go` |
| Search of a toolbar, progress, accordion | `ui/filter.go`, `ui/progress.go`, `ui/accordion.go` |
| Dialog, drawer, form dialog, popover, window, bottom sheet | `ui/overlay.go`, `ui/formdialog.go`, `ui/popover.go`, `ui/window.go` |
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
- `Replace` takes the whole text and `Tail` its last lines (v0.4.7). Both compare the text of the lines and add only what is new, so the reader keeps the place.
- Lines do not wrap and nothing streams them: the application adds them. Limits are in `docs/limitations.md`.

## Source view (v0.4.8)

- `SourceView` is a read-only `textarea`, not a block of text: Tab reaches it and Ctrl+A selects only it. Its text is written as `defaultValue`: writing `value` leaves the caret at the end, and the box jumps there when it gets the focus.
- `copying` (`ui/source.go`) is the button that copies and the word beside it, shared with `LogView`.

## Dialogs (v0.4.7)

- What an option adds to a `Dialog` is a function field, so a dialog without it does not carry it.
- A marker of a CSS section has to be a `sopro-*` class: `sopro-drawer--docked` and not `is-docked`. `TestRealStylesheetsAreWellFormed` checks it.
- A docked drawer closes and opens again when the breakpoint is crossed; `moving` keeps that from telling the application that it closed.

## Cards, themes and pages of options (v0.4.7)

- `Card`, `Alert` and `FilterText` have types of their own. In a card, its own methods come before those of `Layout`, which return `*Layout`.
- A card with `Href` or `OnClick` is one control: nothing that is pressed goes inside it.
- `SetThemes(light, dark)` follows `SetScheme` and the system; `SetTheme` takes its place. A mounted part with `Scheme` gets the theme of its scheme (`dressPart`, `schemed`), and its own `Theme` wins. A color the document already has is not written: the rules `[style*="--sopro-..."]` derive shades from any color on the element.
- `ui.Fragment` is a `span` with `display: contents`; `Layout.As` changes the tag of any container. `Drawer.Sticky` keeps a docked drawer in view.
- `SearchPages` of `Combobox` and `MultiSelect` counts pages from 1.
- A button has a look for each variant, filled and outlined. The design draws only the primary, the secondary, the discreet and the destructive one; `Success`, `Warning` and `Info` take the color of the state, with the surface as text. A variant is a class made of names, so one without a rule compiles and draws the default.

## Known gaps

- `Tree` has no type-ahead, no reload of one node already loaded and no count at the end of a row: [[plans/v0-4-4-tree-menu-and-query]].
- The full list is `docs/limitations.md`, "Components".

## Related

- [[domains/data-grid]], [[domains/forms]], [[domains/charts]], [[domains/admin-kit]]
- [[rules/applications-pay-only-for-what-they-use]]
