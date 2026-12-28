---
type: meta
title: "Source coverage"
updated: 2026-12-27
---

# Source coverage

Authoritative documents this memory relies on, the part of the project each one describes and the point at which it was last compared with the implementation. `check` reports relevant changes made after that point.

| Document | Scope | Reviewed at | Reviewed against |
| --- | --- | --- | --- |
| [[current-state]] | `CHANGELOG.md`, `sopro.go` | 2026-12-27 | 647b6a2 |
| `docs/design-system/sopro-ui-design-system.md` | `ui/styles/ui.css`, `ui/theme.go`, `ui/icons/icons.go` | 2026-12-27 | 647b6a2 |

Document: a project-relative path in backticks, or a link to a note. Scope: comma-separated path patterns in backticks. Reviewed against: a commit hash, or `-` when the project has no history yet.

## Read for this memory

- In full: `docs/adr`, `docs/limitations.md`, `docs/execution-model.md`, `docs/backlog.md`, `CONTRIBUTING.md`, `scripts/check-budgets.sh`; in `docs/design-system`, the specification, the QA report and the variables, styles and page list of the FigCraft file.
- In part: `CHANGELOG.md` (v0.4.1 to v0.4.3), `docs/v0.4-roadmap.md`, `SOPRO-SPEC.md` (outline and sections 18 and 19).

## Not examined

- `SOPRO-SPEC.md` and `docs/execution-model.md` were read as documents and not compared with the code.
- The code was read only in public signatures and a few points (`reactive/scheduler.go`, build flags, `TreeNode`). The notes on domains rest mostly on the documents and on earlier sessions.
- Of the 86 boards, the 43 light ones were looked at, most of them reduced on a contact sheet, so small details were not measured. Of the dark ones, only `fundamentos` was opened.
- `estudo-inicial.md` and `implementation-progress.md` were read in part.
- Not opened: `docs/evolution-audit.md`, `docs/accessibility.md`, the milestone reports and most of `docs/site`.
