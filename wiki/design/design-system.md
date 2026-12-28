---
type: concept
title: "Design system"
status: active
aliases:
  - design folder
  - design files
  - brand
  - logo
code_paths:
  - docs/design-system/sopro-ui-design-system.md
  - docs/design-system/sopro-ui-design-system.figcraft
  - docs/design-system/index.html
  - docs/design-system/sopro-logo-light.png
  - docs/design-system/sopro-logo-dark.png
updated: 2026-12-28
reviewed_sources:
  - "docs/design-system/index.html@cb2b19d57352"
  - "docs/design-system/sopro-logo-dark.png@a11ddfb97da6"
  - "docs/design-system/sopro-logo-light.png@b72b6589dd99"
verified_at: 2026-12-28
---

# Design system

The map of `docs/design-system/`: the visual identity of Sopro, drawn in FigCraft (a Figma clone) and applied in v0.4. Read this before touching anything visual.

## Where to look

| Question | Note |
|---|---|
| Which color or measure, and what is it called in the code? | [[design/tokens]] |
| How tall, how round, how dense? | [[design/geometry-and-density]] |
| Which text style or icon size? | [[design/typography-and-icons]] |
| How is a grid, a form, a selection or an interrupted connection meant to behave? | [[design/interface-patterns]] |
| Which board shows it, and does it exist? | [[design/boards]] |
| Why does it look like this? | [[decisions/design-direction]] |
| What was drawn and not built? | [[plans/design-proposals]] |
| How did it get into the code? | [[domains/visual-identity]] |

## What is in the folder

| File | What it is |
|---|---|
| `sopro-ui-design-system.md` | The specification, in Portuguese. The rules |
| `sopro-ui-design-system.figcraft` | The design: 17 pages, 58 variables, 8 text styles, 41 masters (32 icons, 9 controls) |
| `previas/` | 86 exported boards, in light and dark pairs. Named `<screen>-<desktop or mobile>-<Claro or Escuro>.png` |
| `index.html` | A gallery of the boards with a search of the icons; opens without a server |
| `sopro-logo-light.png`, `sopro-logo-dark.png` | The logo for each scheme |
| `implementation-progress.md` | What was applied, the choices made and the QA of v0.4 |
| `qa-sopro-04.md`, `qa-*.csv`, `qa-evidence/` | The audit of v0.4 and its evidence |
| `estudo-inicial.md` | The first study. **History**: its 13px text, 28px and 32px controls, 34px rows, 240px sidebar and 2px badges were replaced |

## The brand folder

Since 2026-12-28 the brand has a folder of its own, `ManualMarcaSoproUI`, kept by the owner outside this repository: the logo as vectors in six color versions, icons, social images, the palette, the fonts and an 11-page brand manual. For work in FigCraft, take the logo from there and do not redraw it. The specification lists what each subfolder is for. The specification rules screens and components; the manual rules the brand.

## Which one wins

1. The specification.
2. The normalized boards of the FigCraft file.
3. The initial study, only to know where something came from.

Where the code differs on purpose, the difference is written in `docs/limitations.md`, "Visual identity", and in [[domains/visual-identity]].

## Reading the design file

It is a zip. `document.json` holds `variables`, `styles`, `pages` and `nodes`; each node has its size, fill, radius, padding, text style and the variable it is bound to. Take a value from there and not from a picture. Read it without extracting into the folder.

The folder is written in Portuguese. When it may change: [[rules/design-files-are-read-only]].
