---
type: concept
title: "Design tokens"
status: active
aliases:
  - colors
  - palette
  - design variables
  - cores
  - teal
code_paths:
  - docs/design-system/sopro-ui-design-system.figcraft
  - ui/styles/ui.css
updated: 2026-12-27
reviewed_sources:
  - "ui/styles/ui.css@202b0cff60a4"
verified_at: 2026-12-29
---

# Design tokens

The 38 colors of the FigCraft collection `Sopro Colors` and the token that carries each in `ui/styles/ui.css`. Values read from the design file on 2026-12-27.

| Design variable | Token (`--sopro-`) | Light | Dark |
|---|---|---|---|
| bg/canvas | background | #F6F8FA | #0D1117 |
| bg/surface | surface | #FFFFFF | #161B22 |
| bg/subtle | subtle | #F0F3F6 | #1C2128 |
| bg/hover | surface-hover | #EEF1F4 | #21262D |
| bg/muted | surface-muted | #E6EAEF | #262C36 |
| bg/input | (mixed by `input-mix`) | #FFFFFF | #0D1117 |
| bg/disabled | disabled-background | #F6F8FA | #161B22 |
| border/default | border | #D0D7DE | #30363D |
| border/muted | border-muted | #E6EAEF | #21262D |
| border/strong | border-strong | #8C959F | #484F58 |
| fg/default | foreground | #1F2328 | #E6EDF3 |
| fg/muted | muted | #59636E | #8B949E |
| fg/subtle | placeholder | #6E7781 | #7D8590 |
| fg/disabled | disabled | #656D76 | #8B949E |
| fg/on-emphasis | primary-foreground | #FFFFFF | #FFFFFF |
| primary/default | primary | #00726E | #007A75 |
| primary/hover | primary-hover | #005A57 | #006662 |
| primary/active | primary-active | #04302E | #00524E |
| primary/text | primary-text, and focus | #006A66 | #4FD1AC |
| primary/subtle | primary-subtle | #DFF5F2 | #0F2928 |
| primary/selected | primary-selected | #ECF9F7 | #102325 |
| primary/border | primary-border | #7BD4C8 | #1A5652 |
| status/success-fg, -bg, -border | success, -subtle, -border | #1A7F37, #DAFBE1, #82E596 | #3FB950, #12261E, #235D33 |
| status/warning-fg, -bg, -border | warning, -subtle, -border | #7D4E00, #FFF8C5, #D4A72C | #E3B341, #272115, #634813 |
| status/danger-fg, -bg, -border | danger, -subtle, -border | #C21E29, #FFEBE9, #FFACA6 | #FF7B72, #2D1619, #6E282B |
| status/danger-solid | danger-solid | #CF222E | #C9302C |
| status/info-fg, -bg, -border | info, -subtle, -border | #0969DA, #DDF4FF, #80CCFF | #58A6FF, #13233A, #1F4B8E |
| status/neutral-fg, -bg | neutral, -subtle | #424A53, #EFF2F5 | #B1BAC4, #21262D |
| status/neutral-border | (no token of its own) | #D0D7DE | #30363D |

## Names that differ

The design file suggests CSS names that the code does not use. Search by the token of the table and not by the name in the file.

| In the design file | In the code |
|---|---|
| `--sopro-danger` (the solid red) | `--sopro-danger-solid`; in the code `--sopro-danger` is the red of texts |
| `--sopro-danger-fg` | `--sopro-danger` |
| `--sopro-fg-subtle`, `--sopro-fg-disabled` | `--sopro-placeholder`, `--sopro-disabled` |
| `--sopro-disabled-bg`, `--sopro-row-selected`, `--sopro-neutral-fg` | `--sopro-disabled-background`, `--sopro-primary-selected`, `--sopro-neutral` |

## How to use them

- Fill an action with `primary` and white text; write a link, an active item or a focus ring with `primary-text`. In the dark scheme the first is a dark teal and the second is mint, and they are not interchangeable.
- A status has a text color, a subtle background and a border; use the three together.
- White over the two primary fills has a contrast of 5.78:1 and 5.20:1, according to the specification.
- Charts add `--sopro-chart-1` to `-6`, which came in v0.4.3 and are not in the design file: [[domains/charts]].

Measures are in [[design/geometry-and-density]]. Why these colors: [[decisions/design-direction]].
