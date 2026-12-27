---
type: plan
title: "v0.5 candidates"
status: active
aliases:
  - roadmap v0.5
phase: proposed
updated: 2026-12-27
---

# v0.5 candidates

A list to choose from, not a commitment. The owner keeps v0.5 for a large change not yet described.

- From `SOPRO-SPEC.md`, section 19: WebSocket and server-sent events, terminal, code editor, file explorer, Kanban, scheduler, gallery of small applications.
- After a note of feasibility: SQLite in WebAssembly, the origin private file system, synchronization.
- The decisions of [[decisions/open-api-decisions]].
- What was drawn and not built: [[plans/design-proposals]].
- Smaller known items: `docs/backlog.md`. Some of it is already done (file upload, charts, whole-row editing, groups, page numbers): check the code before starting one.

## From the audit of v0.4.5 (2026-12-27, not decided)

- A global shortcut opens the command palette over a modal dialog.
- At 768px the sidebar stays open and squeezes grids; the design system says navigation collapses first.
- Clicking the label of a tree node also closes it.
- At 360px the breadcrumb breaks with a separator at the start of the line, and the pager leaves its last button alone.
- `UserMenu` is read with the name twice; a collapsed sidebar does not mark the group of the current page.
- The cost of `Component.Mount$invoke` per level of nesting (`docs/adr/0008`).
