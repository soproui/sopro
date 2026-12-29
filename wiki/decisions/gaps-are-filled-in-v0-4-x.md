---
type: decision
title: "Gaps are filled in v0.4.x"
status: active
aliases:
  - roadmap
  - next version
code_paths:
  - CHANGELOG.md
updated: 2026-12-27
reviewed_sources:
  - "CHANGELOG.md@64a61ab45fc6"
verified_at: 2026-12-29
---

# Gaps are filled in v0.4.x

## Context

A review of what administrative screens need showed what Sopro lacked.

## Decision and authority

The owner decided on 2026-12-27 to fill the gaps in v0.4.2 to v0.4.5 and to keep v0.5 for a large change, whose content they have not described.

| Version | Content | State |
|---|---|---|
| v0.4.2 | `Chip`, badge dot, outlined buttons, dialog header and bands, tutor addresses by name | published |
| v0.4.3 | `ui/chart`, `ui.Every` | published |
| v0.4.4 | [[plans/v0-4-4-tree-menu-and-query]] | published |
| v0.4.5 | [[plans/v0-4-5-log-viewer-and-example]] | not started |

## Reasons and consequences

Decisions that break compatibility wait for v0.5: [[decisions/open-api-decisions]]. The approved plan covers the order of the work; publishing each version still needs its own yes: [[rules/publish-only-when-authorized]].

## Implementation evidence

- `CHANGELOG.md`, sections v0.4.2 and v0.4.3.
