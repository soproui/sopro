---
type: rule
title: "Visual work starts at the design system"
status: active
aliases:
  - UI work
  - design rule
code_paths:
  - ui/styles
  - ui/admin/styles
updated: 2026-12-27
reviewed_sources:
  - "ui/admin/styles@65602b419f59"
  - "ui/styles@e7e25a0ec631"
verified_at: 2026-12-28
---

# Visual work starts at the design system

Before building or changing anything visual, read [[design/design-system]] and look at the board of the subject. Use its values; do not invent a color, a size or a text style.

## Why

The owner approved the identity screen by screen and asked for it "as proposed". One ruler is what keeps the screens alike: [[decisions/design-direction]].

## Where it applies

- `ui/styles`, `ui/admin/styles`, `ui/grid`, `ui/icons`, the tutor and the examples.
- When a board and the framework cannot agree, write the difference in `docs/limitations.md` and in [[domains/visual-identity]].
- When there is no board, compose from existing components and say that it was not drawn.
