---
type: domain
title: "Admin kit"
status: active
aliases:
  - Sidebar
  - WorkspaceTabs
  - AppBar
code_paths:
  - ui/admin
  - examples/admin
  - examples/reference
  - examples/api
  - docs/reference-api.md
updated: 2026-12-27
reviewed_sources:
  - "ui/admin@c88a2747fbfc"
verified_at: 2026-12-27
---

# Admin kit

Package `ui/admin`: independent blocks for administrative screens. `Sidebar`, `AppBar`, `Content`, `NavMenu`, `Breadcrumb`, `UserMenu`, `NotificationBell` and `WorkspaceTabs` do not know where the others are; a layout is how an application nests them.

## Facts

- `NavMenu.Current(path)` marks the active item; the router gives the path.
- `WorkspaceTabs` keeps the open screens mounted, each with its cost. `Remember` keeps which were open and not what was typed.
- `examples/reference` arranges the same pieces in three layouts, with sign-in by an HttpOnly cookie against `examples/api`.
- `examples/api` is for tests and demonstrations only: fixed public password, no expiry. Never deploy it.
- NotificationBell uses 12/16 text inside its 16px counter. The tutor shows zero, one digit, two digits and the capped count. The Workspace draft example attaches the unsaved marker to Form.Dirty so closing a pristine example needs no confirmation.

## Related

- [[domains/visual-identity]], [[rules/defaults-look-like-a-management-system]]

## Evidence

- `docs/adr/0003-theme-styling-and-admin-kit.md`, `ui/admin/admin_test.go`, `docs/reference-api.md`.
