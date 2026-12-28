---
type: meta
title: "Memory history"
updated: 2026-12-27
---

# Memory history

## 2026-12-28 — Logo, favicon and icons redrawn from a vector

**Why:** the logo existed only as PNG files, with a darker green in `docs/assets` than on the tutor. The owner asked for the images to be replaced.

**Done:** nine PNG files in `docs/assets` and `docs/site/static`, with the same names and framing. `logo.png` and `logo-dark.png` went from 300x64 to 900x192: the page of the splash screen shows them 96px tall, and a screen of double density needs 192. The other sizes are the same. No code changed.

The owner then asked for the design folder too: `sopro-logo-light.png`, `sopro-logo-dark.png`, the two images inside the `.figcraft` file (40 uses each) and the logo of 80 previews. The boards were exported before and after with the command line of FigCraft: the earlier export equals the previews pixel by pixel, and only the rectangle of the logo changed. The six previews without a logo were left alone. The specification has a new section on the brand folder.

**Evidence:** `go test ./...` passed; the tutor was built with TinyGo within its budget and audited; `TestExamples` (site) and `TestPWA` passed in Chrome with TinyGo. The first page was looked at in both schemes.

**Not run:** Safari, Firefox and the other browser tests. `brief` and `sync` of the memory toolkit stop with a TypeError in `validate.py` (`drift`), so the review queue does not have these files.

**Remains:** not published. The thumbnail inside the `.figcraft` file still shows the earlier logo; it was not redrawn.


## 2026-12-27 — Markdown brought up to v0.4.6

README, limitations, accessibility, backlog, contributing and the v0.4 roadmap corrected against the published version. No code changed.


## 2026-12-27 — v0.4.6 published

Commit, tag v0.4.6 and release authorized by the owner. Includes the visual alignment made after the audit. The whole matrix ran on the final tree: Safari fails at a table at 768px (known); the Firefox sidebar check failed by a fraction of a pixel and passes with 1px of tolerance, rerun in Chrome and Firefox only.


## 2026-12-27 — Recheck the 22 FigCraft findings in v0.4.6

Adjusted shared styles and live examples, regenerated tutor catalogs and added regression coverage. An early formatting change affected editing examples, so the monetary format is now local to the DataView page. Verified 22 pages at two widths, Chrome site and homologation with Go and TinyGo, simulated touch, indexer, unit tests, size and output audit. No release. The design files remain unchanged.


## 2026-12-27 — Aligned shared controls and tutor examples with the design boards

Updated Table, DataGrid, Pager, menu and selection states, date triggers and the layout examples. Split list styles, kept PWA notices in flow and preserved field identity while translating playground captions. Reviewed 16 changes. Native tests, vet, Wasm build, indexer check, tutor audit and budget passed. Chrome with TinyGo passed the site, small stack, homologation, touch and PWA scenarios. Other browsers, physical touch and screen readers were not checked. The local memory validator required a temporary fix for a shadowed path prefix. No commit or publication.


## 2026-12-27 — v0.4.6: a page per component

Every component has its own page with each capability and playgrounds, translated to es and pt-BR; 16 new pages. Coverage test added. One component fix: the touch width of a compact step of Stepper. TestSmallStack runs the tutor with 112 KB (owner). Matrix: Safari homologation still fails at a table at 768px; two intermittent Safari failures passed on rerun. Not committed; the owner will audit the pages.


## 2026-12-27 — v0.4.5 published

The owner authorized commit, push, tag and release of v0.4.5.


## 2026-12-27 — Fixes from the outside audit of v0.4.5

Fixed the findings in LogView and in the console example; see the plan note. go vet, go test, race on ui, indexer check and budgets passed; console 234,287 bytes, tutor 1,084,143. Full matrix: TestSmallStack passed; TestHomologation and TestPWA fail in Safari as before; one tutor run failed in Safari with Go and repeats were intermittent (see troubleshooting). Not committed.


## 2026-12-27 — Callback stack at 320 KB and final matrix of v0.4.5

Owner chose 320 KB with TestSmallStack at 80 KB (docs/adr/0008). go vet, go test and budgets passed. Full matrix in Chrome, Firefox and Safari: TestSmallStack passed; TestHomologation fails in Safari as before; TestPWA gets no result in Safari, as on v0.4.4; the admin example failed once on the drawer in Safari and passed in three reruns. Not committed.


## 2026-12-27 — v0.4.5 built: LogView and the console example

Added ui.LogView with ui.Log and examples/console (five screens, invented data) with a browser scenario and a 500 KB budget. Validation on 2026-12-27: go test ./..., go vet ./..., race on ui and budgets passed; browser matrix in Chrome, Firefox and Safari: TestExamples, TestTouch, TestBasePath, TestHashRoutes and TestBoot passed; TestSmallStack failed for the tutor in the three (see troubleshooting); TestHomologation failed in Safari as before; TestPWA got no result in Safari, also on v0.4.4. After the matrix only the dates of the example changed, and its scenario passed again in the three browsers. Not committed: waiting for the owner.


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
