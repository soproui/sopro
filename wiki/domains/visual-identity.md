---
type: domain
title: "Visual identity"
status: active
aliases:
  - design system
  - tokens
  - density
  - theme
  - identidade visual
code_paths:
  - ui/styles/ui.css
  - ui/theme.go
  - ui/themes/themes.go
  - docs/design-system/implementation-progress.md
updated: 2026-12-27
reviewed_sources:
  - "docs/design-system/implementation-progress.md@727390f31300"
  - "ui/styles/ui.css@202b0cff60a4"
  - "ui/theme.go@9eb8a20b4c2d"
verified_at: 2026-12-29
---

# Visual identity

The look of v0.4, applied to the framework, the tutor and the examples. The source is `docs/design-system/`: the text of `sopro-ui-design-system.md` wins over a board, and both win over `estudo-inicial.md`, which is history.

## How it is applied

- The public styling API is the `--sopro-*` custom properties. No component reads a theme in Go; `ui.SetTheme` only writes tokens.
- The default theme has the exact shades of the design file. A theme color set by an application gets its shades from `color-mix` in rules that match the style attribute. A stylesheet that sets only `--sopro-primary` keeps the default shades.
- Densities by the height of a control: compact 32px, standard 36px, comfortable 44px. `ui.AutoDensity` gives 44px to a coarse pointer without growing the spacing.
- Primary color teal `#00726E`; corners of 4 and 6px; shadows only on what floats. Inter is used only when installed.
- The v0.4.6 alignment gives Table a surface and header, separates DataGrid toolbars from its stronger header, and marks selected rows, tree items, times, palette entries and line tabs with a 3px indicator. The focus outline remains independent. Date and time triggers sit within the input outline. Pager uses its own width to reduce the number of controls. Layout containers stay neutral so cards, labels and data establish the hierarchy.
- The second v0.4.6 review aligned Badge, Chip, table headers, Stepper numbers and NotificationBell counts to the 12/16 scale. The step marker measures 24px including its border. Accordion uses a 16px chevron. TimePicker and DateTimePicker keep their time buttons at least 32px tall or 44px for automatic touch density. The list scrolls and the selected time has a check mark.
- The images of the logo in `docs/assets` and `docs/site/static` are drawn from one vector master since 2026-12-28: waves `#00726E` (`#007A75` in the dark file), leaf `#4FD1AC`, word `#04302E` (`#E6EDF3` in the dark file). The logos of `docs/design-system/`, in the `.figcraft` file and in the previews come from the same master. It is in the brand folder, outside the repository: [[design/design-system]].

## State

- The QA round of v0.4.0 closed every P1 and P2 finding with written exceptions for touch areas.
- Proposals not built: Kanban, event calendar, carousel, sign-in screens, offline lock.
- The dialog bands, the badge dot and the outlined destructive button listed as left in `implementation-progress.md` were added in v0.4.2.

## Related

- [[design/design-system]] maps the design files; values in [[design/tokens]]
- [[rules/design-files-are-read-only]], [[rules/css-sections-need-markers]], [[rules/defaults-look-like-a-management-system]]
