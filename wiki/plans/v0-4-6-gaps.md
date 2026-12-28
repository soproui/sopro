---
type: plan
title: "Component gaps found while writing the v0.4.6 pages"
status: proposed
aliases:
  - component gaps
  - audit list
phase: idea
updated: 2026-12-27
---

# Component gaps found while writing the v0.4.6 pages

Input for the owner's audit ([[plans/v0-4-6-component-pages]]). Read from the source and the CSS on 2026-12-27; **none was reproduced in a browser**. Nothing here is decided or fixed.

## Likely defects

- MultiSelect disabled: the remove buttons of the chips still work.
- Combobox and MultiSelect with `Search`: "No results" is shown while the first answer is pending.
- `NewFieldFunc`: a value `equal` treats as the same is not stored, so a case-insensitive comparison swallows edits.
- `Mask` of digits only sets `inputmode="numeric"` even on controls that ignore the mask.
- `CheckboxGroup.Required` and `InputGroup.Required` draw the mark only; no control gets `aria-required`.
- `FieldList` with `Min`: a failed validation cannot move focus to the list.
- Disabled menu items have no disabled style, and the arrow keys try to focus them.
- Workspace: on a pinned tab the first menu item is disabled, so the menu opened by keyboard probably leaves focus outside. Without `Label`, the tab menu of WorkspaceTabs is named "Close".
- Methods with no visible effect: `Gap`, `Align`, `Justify`, `Wrap` on Box and Card; `Bold` on Heading; `Size` on Badge, Alert, Divider, Dot, EmptyState and menu items; `Variant` on Spinner and Divider; `Outlined` on menu items and on buttons other than Primary and Danger.
- SplitPane: `Initial` is not clamped to `Min` and `Max` when first shown.
- AspectRatio with `MinHeight`: in Firefox and Safari the height becomes a width through the ratio, which can pass the edge of a phone (seen in the homologation, 2026-12-27).

## Missing capabilities

| Component | Missing |
|---|---|
| List | there is no such component: Table, DataView, VirtualList and RemoteView are the closest |
| Box, stacks, Grid | reverse order, row and column gap apart, per-side spacing, auto-fit columns, unequal column widths, row span |
| Center, Spacer, AspectRatio | one axis only; fixed-size spacer; contain or focal point, fallback for a broken image |
| ScrollArea, SplitPane | scroll-to, scroll event, stick to bottom; collapse, resize event, more than two panes |
| Button, IconButton | busy state, trailing icon, link form, full width, group, pressed state, badge; `Success`, `Warning` and `Info` look like the default; the tooltip of IconButton does not show on touch or focus |
| Text, Heading | size, color, alignment, truncation; number and date formats; heading size apart from level |
| Form | error summary, hook before reset, leave guard for navigation inside the application |
| TextArea, Select | auto-grow; disabled options, groups, reactive options, read-only, loading, placeholder |
| NumberInput, CurrencyInput | empty apart from 0, decimals, percent, thousands, limits and clear for currency; values are 32-bit |
| Fieldset, FormSection, InputGroup | own error; collapsing and actions; disabled and one error area |
| ColorPicker, FileUpload | binding to a form field, validation, progress, maximum count, saved files, paste |
| Checkbox, Switch, RadioGroup, CheckboxGroup | indeterminate, read-only, saving state, disabled option, description, select all |
| Combobox, MultiSelect | clear, read-only, loading, error, create new, rich options, maximum, collapsed chips |
| YearPicker, TimePicker | `Locale` for the year; AM and PM |
| Table, Grid | row click, selection and footer on Table; export, print, remembered pinning; grouping with virtual rows |
| Charts, SparkChart | click, hiding series, series colors, axis titles, export; tooltip and size on the spark |
| Log, Tree, VirtualList | level filter, wrap, download; checkboxes, search, drag and drop; variable height, keyboard |
| DataView, RemoteView | decimal and date fields; built-in error and retry |
| Pagination, Pager | `Class`, labels of Pager |
| Alert, Card, Badge, Chip, Avatar | title, actions, dismiss; header and footer; icon; size; group and status |
| Skeleton, Accordion, Icons | table and card presets; event and open from code; only 32 icons |
| Menu, Dropdown, MenuBar, ContextMenu, SubMenu | checkable items, controlled open, events, disabled menu |
| Tabs, Stepper, CommandPalette, Shortcut, SkipLink | change event, optional steps, search loading, scope and help list, choice of target |
| Toaster, ConfirmDialog | action such as undo, position, limit; busy state, type to confirm |
| Dialog, Drawer, Popover, Tooltip, BottomSheet, Window | dialog width, close event, block closing with unsaved work, delay, snap points, minimize and maximize |
| Sidebar, AppBar, PageHeader, NavMenu, Breadcrumb | remembered state, title slot, back button, badges, collapsing a long trail |
| UserMenu, NotificationBell, Workspace | second line; disabled and announced count; reordering tabs |
| MetricCard | it is an example in the specification, not a component |
