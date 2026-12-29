---
type: concept
title: "Geometry and density"
status: active
aliases:
  - radius
  - spacing
  - control height
  - densidade
  - raio
code_paths:
  - docs/design-system/sopro-ui-design-system.md
  - docs/design-system/sopro-ui-design-system.figcraft
  - ui/theme.go
  - ui/admin/styles/admin.css
updated: 2026-12-27
reviewed_sources:
  - "ui/admin/styles/admin.css@01fae6cb3605"
  - "ui/theme.go@9eb8a20b4c2d"
verified_at: 2026-12-28
---

# Geometry and density

One set of measures for every screen. A size changes with the density and the function of the control, never from one screen to another.

| Element | Compact | Desktop | Touch |
|---|---|---|---|
| Button and one-line field | 32px | 36px | 44px |
| Row of a grid | 36px | 44px | 44px |
| Corner of controls, badges and chips | 4px | 4px | 4px |
| Corner of cards, panels and dialogs | 6px | 6px | 6px |
| Badge and chip, height | 24px | 24px | 24px |

- Spacing in steps of 4px: 4, 8, 12, 16, 20, 24, 32. Lines of 1px.
- Corner 0 for cells and 2px for progress; nothing is a pill.
- Sidebar 210px; top bar 60px on the desktop and 56px on a phone; content margins 24 and 16px.
- Focus is a 2px outline. The mark of what is active is a 3px line, apart from the border and from the focus.
- Shadows only on what floats. The page itself is flat.
- Boards are 1440 by 864 and 390 by 844. Light and dark have the same geometry.

## Density

Compact is for actions inside a grid and helper tools; desktop is the default; touch is 44px. The owner approved that the same code feels like an ERP on a computer and like an application on a phone.

In the code: `ui.Compact`, `ui.Standard`, `ui.Comfortable` and `ui.AutoDensity`. With none chosen, the kind of pointer decides, not the width of the window: a narrow window with a mouse stays at 36px. The text of an action stays at 14/20 and icons do not grow.

## Known exceptions

- Touch areas under 44px (days of a calendar, tools of a grid title and others) are listed in `docs/limitations.md`, "Visual identity".
- The tutor's sidebar is 250px on purpose; the default of the framework is 210px.

## Evidence

- `Sopro Metrics` in the design file, the specification, and `ui/theme.go`. Checked by `TestTouch` and `TestHomologation`: [[domains/testing]].
