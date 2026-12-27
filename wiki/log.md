---
type: meta
title: "Memory history"
updated: 2026-12-27
---

# Memory history

## 2026-12-27 — v0.4.4 built: tree, context menu and query

Tree has Load, Opened and Menu; ContextMenu has Items; the router has Query and QueryList; Locale has Retry. Tutor examples and translations added: [[plans/v0-4-4-tree-menu-and-query]]. Validation: unit tests, vet, gofmt, race on ui and router, budgets, and the browser matrix on Chrome, Firefox and Safari with TinyGo and Go: everything passed except TestHomologation in Safari at 'a table at 768px', which failed the same way before this work. Looked at the lazy tree in Chrome, light and dark. Not run: a real phone or tablet, a screen reader, speed and memory. Not committed.


## 2026-12-27 — Design of the API of v0.4.4 proposed

Tree (lazy children, open nodes, menu by node), ContextMenu items per opening and query parameters as two-way signals, written in [[plans/v0-4-4-tree-menu-and-query]]. From reading ui/tree.go, ui/menu.go and router/router.go. No code changed, no test run. Waiting for the owner.


## 2026-12-27 — Wiki and design files prepared for the public repository

The owner decided to publish `wiki/` and `docs/design-system/` so that whoever clones the project learns from them and can improve the design. Notes were cleared of private context; `wiki/code/` stays out because it is generated. A `go.mod` in the design folder keeps it out of the module applications download: [[rules/design-files-are-read-only]]. README.md and CONTRIBUTING.md point to both.


## 2026-12-27 — Design system mapped and the wiki made the standard

The design folder and the FigCraft file are mapped in [[design/design-system]], with the reasons in [[decisions/design-direction]] and what was not built in [[plans/design-proposals]]. Names of companies and products left the vault. The instruction files of the agents carry the same routine: [[rules/memory-is-part-of-the-task]]. The previews are tracked, so a changed board enters the review queue. No code, design file or commit was changed; no project test was run.


## 2026-12-27 — Project memory created

**Why:** agents opened in new sessions did not know what earlier ones had done.

**Done:** 12 domain notes, 16 rules, 4 flows with diagrams, 5 decision notes, 3 plans, entry pages, an architecture canvas, a generated code map and the record of 68 commits. It started as a local vault.

**Evidence:** [[sources/session-history]] and [[sources/source-coverage]] say what was read and what was not. No application code changed and no test suite was run.

**Remains:** the domain notes rest mostly on documents; compare each with its code when a task touches it. See [[meta/tasks]].


Newest entries first. Preserve previous entries.

## 2026-12-27 — Initialization

Created the memory structure. No functionality has been audited.
