---
type: domain
title: "Admin kit"
status: active
aliases:
  - Sidebar
  - WorkspaceTabs
  - AppBar
  - BottomNav
code_paths:
  - ui/admin
  - examples/admin
  - examples/reference
  - examples/api
  - docs/reference-api.md
updated: 2026-12-27
reviewed_sources:
  - "ui/admin@3010380bde51"
verified_at: 2026-12-28
---

# Admin kit

Package `ui/admin`: independent blocks for administrative screens. `Sidebar`, `AppBar`, `Content`, `NavMenu`, `Breadcrumb`, `UserMenu`, `NotificationBell` and `WorkspaceTabs` do not know where the others are; a layout is how an application nests them.

## Facts

- `NavMenu.Current(path)` marks the active item; the router gives the path.
- `WorkspaceTabs` keeps the open screens mounted, each with its cost. `Remember` keeps which were open and not what was typed.
- `examples/reference` arranges the same pieces in three layouts, with sign-in by an HttpOnly cookie against `examples/api`.
- `examples/api` is for tests and demonstrations only: fixed public password, no expiry. Never deploy it.
- `Sidebar.Scheme` and `Theme` give the menu a color apart from the page. `Remember` keeps in the browser if it is collapsed and needs a `Collapsed` that is a signal.
- `Sidebar.ExpandOnHover` puts the whole menu over the page. A line on the side of the content tells it from a dark page, where the shadow is not seen. A negative margin keeps the room of the rail; it is animated with the width, or the page would move.
- `BottomNav` is a `NavMenu` with other styles: fixed under 768px, hidden from there on. The styles leave room for it at the end of the page and under the toasts. `NavAction` runs a function.
- `AppBar.Busy(api.Busy())` appears after 0.3 s. A client used by a timer should be another one, or the line shows at each reading.
- `Content.Gap` stacks: the style is found by the variable `--_gap` that `Gap` writes.
- NotificationBell uses 12/16 text inside its 16px counter. The tutor shows zero, one digit, two digits and the capped count. The Workspace draft example attaches the unsaved marker to Form.Dirty so closing a pristine example needs no confirmation.

## Related

- [[domains/visual-identity]], [[rules/defaults-look-like-a-management-system]]

## Evidence

- `docs/adr/0003-theme-styling-and-admin-kit.md`, `ui/admin/admin_test.go`, `ui/admin/v047_test.go`, `TestShell` in a browser, `docs/reference-api.md`.
