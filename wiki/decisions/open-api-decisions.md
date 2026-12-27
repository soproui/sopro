---
type: decision
title: "Open decisions"
status: proposed
aliases:
  - pending decisions
  - comparable
code_paths:
  - docs/limitations.md
updated: 2026-12-27
reviewed_sources:
  - "docs/limitations.md@7ee4d5e32e46"
verified_at: 2026-12-27
---

# Open decisions

Waiting for the owner. None is implemented; do not start one without an approved plan.

- [ ] Rows of `DataGrid` must be `comparable`, so a struct with a slice does not compile. Idea on the table: compare by key, with an optional function that says when to redraw. It changes a public signature.
- [ ] `ui.Locale` is read when a component is created; changing language means building the screen again.
- [ ] The state of a grid is text with separators, which forbids some characters in column IDs.
- [ ] A component mounted twice shares its state.
- [ ] Offline, a route whose last part has a dot does not get the page.
- [ ] What the large change of v0.5 is.

## Related

- [[domains/data-grid]], [[domains/application-layer]], [[plans/v0-5-candidates]]

## Evidence

- `docs/limitations.md`, "Found by the audit of v0.4.0 and left as they are".
