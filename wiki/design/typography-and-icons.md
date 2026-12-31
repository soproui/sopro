---
type: concept
title: "Typography and icons"
status: active
aliases:
  - font
  - Inter
  - text styles
  - iconography
  - tipografia
  - ícones
code_paths:
  - docs/design-system/sopro-ui-design-system.md
  - ui/icons/icons.go
  - ui/styles/ui.css
updated: 2026-12-27
reviewed_sources:
  - "ui/icons/icons.go@3029e382988c"
  - "ui/styles/ui.css@b50a3b86816c"
verified_at: 2026-12-31
---

# Typography and icons

## Text styles

Inter in the design file; the system font in the framework, with Inter first when installed. Weights 400 and 600 only.

| Style in FigCraft | Size / line | Weight | Use |
|---|---|---|---|
| Sopro/Metadado | 12/16 | 400 | Time, origin, helper text |
| Sopro/Estado | 12/16 | 600 | Status, chip, compact header |
| Sopro/Corpo | 14/20 | 400 | Paragraph, typed value, cell |
| Sopro/Ação | 14/20 | 600 | Button, label of a field, active tab |
| Sopro/Seção | 16/24 | 600 | Header of a card, group of fields |
| Sopro/Destaque | 18/24 | 600 | Subtitle, total |
| Sopro/Título | 24/32 | 600 | Title of a screen, main indicator |
| Sopro/Exceção | 48/56 | 600 | The code 404 |

- Numbers in columns are tabular, aligned to the end, with the same precision in the column. With the currency in the title, the rows show only the value.
- Identifiers keep their leading zeros and punctuation.
- The label stays above the field. Masters draw it at 12px; the text says 14/20 and wins.
- A long name wraps before a value is cut; cents are never cut.

## Icons

32 icons of `ui/icons/icons.go`, on a 24 by 24 grid, stroke 2, round ends, no fill, in the color of the text.

| Context | Size |
|---|---|
| Compact mark, such as removing a group | 12px |
| Title of a grid | 14px |
| Expand, collapse, close | 16px |
| Button and field | 18px |
| Main navigation | 20px |

`MoreVertical` opens the menu of a column, `File` is for files, `Drop` for appearance, `User` for the account and `Users` for the register of people. The icon is decorative: the button says the action, with the record when there are several alike.
