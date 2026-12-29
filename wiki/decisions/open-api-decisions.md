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
  - "docs/limitations.md@ab99d7a474e4"
verified_at: 2026-12-28
---

# Open decisions

Waiting for the owner. None is implemented; do not start one without an approved plan.

- [x] Rows of `DataGrid` had to be `comparable`. Decided on 2026-12-28 for v0.4.7: `DataGridFunc` and the like take the comparison, and `DataGrid` stays as it was ([[plans/v0-4-7-gaps-of-a-real-application]]).
- [ ] `ui.Locale` is read when a component is created; changing language means building the screen again.
- [ ] The state of a grid is text with separators, which forbids some characters in column IDs.
- [ ] A component mounted twice shares its state.
- [ ] Offline, a route whose last part has a dot does not get the page.
- [ ] What the large change of v0.5 is.

## Related

- [[domains/data-grid]], [[domains/application-layer]], [[plans/v0-5-candidates]]

## Evidence

- `docs/limitations.md`, "Found by the audit of v0.4.0 and left as they are".
