---
type: decision
title: "Design direction"
status: active
aliases:
  - visual identity history
  - Fluent 2
  - Primer
  - decisões de design
code_paths:
  - docs/design-system/sopro-ui-design-system.md
  - docs/design-system/estudo-inicial.md
  - docs/design-system/implementation-progress.md
updated: 2026-12-27
---

# Design direction

How the identity of Sopro was decided, on 2026-12-26 and 2026-12-27, in FigCraft.

| Step | What was decided | By |
|---|---|---|
| 1 | Sopro gets an identity of its own from the color of its logo: clean, fast and flat, corporate and modern, good on a phone and on a computer. Fluent 2 and GitHub Primer inspire it and are not copied | Owner |
| 2 | A first study became `estudo-inicial.md`; a second moved it from many indicators to one task for each screen | Owner kept the second |
| 3 | A whole collection of screens, in one visual standard: tree, dates, cards, calendar, Kanban, sign-in, connection lost, page not found | Owner |
| 4 | An audit of the boards found titles of 18, 22 and 24px and corners of 2 and 4px; everything was normalized to one ruler | Owner asked |
| 5 | Density adapts: an ERP on the desktop, an application on a phone | Owner approved |
| 6 | The data grid as it already worked in the tutor is the reference; it is central to the identity | Owner |
| 7 | Boards say what exists, what is composed and what is proposed, so that the design also guides what will be built | Owner |
| 8 | Pages for typography and for the 32 icons Sopro already had | Owner |
| 9 | Identity applied to the framework, the tutor and the examples in v0.4, with the exact values of the file ("everything as proposed") | Owner |
| 10 | An audit of the implementation by whoever drew it; its findings were fixed before v0.4.0 | Owner |

## Reasons and consequences

- Color comes from the logo: teal `#00726E` to act, deep pine `#04302E` when pressed, mint `#4FD1AC` for links and navigation in the dark.
- Planes and thin lines from Primer, hierarchy of controls from Fluent 2; the short teal line is Sopro's own.
- Exact shades are written for the default theme, because computed mixes did not give the colors of the boards. A color chosen by an application has its shades computed.
- Inter is not shipped: it would cost a download.
- Existing components first. Proposals did not enter v0.4: [[plans/design-proposals]].

## Implementation evidence

- Commit `dc0b0fe` and `docs/design-system/implementation-progress.md`; tokens in [[design/tokens]]; result in [[domains/visual-identity]].
- After it, v0.4.2 added what the boards drew and the components lacked: the bands of a dialog, the dot of a badge, the outlined button.
- 2026-12-27. The owner extended the v0.4.6 audit to implementation. Apply the FigCraft direction to shared Sopro components and the tutor built with them, including layout, lists and data grids.
