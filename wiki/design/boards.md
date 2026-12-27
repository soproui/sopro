---
type: concept
title: "Boards"
status: active
aliases:
  - previews
  - previas
  - FigCraft pages
  - pranchas
  - telas
code_paths:
  - docs/design-system/sopro-ui-design-system.figcraft
  - docs/design-system/index.html
  - docs/design-system/previas/*.png
updated: 2026-12-27
reviewed_sources:
  - "docs/design-system/index.html@cb2b19d57352"
  - "docs/design-system/previas/*.png@086dd8fd18af"
verified_at: 2026-12-27
---

# Boards

The 17 pages of the FigCraft file and the previews of each in `docs/design-system/previas/`. Every board has a light and a dark version; from page 05 on, a desktop and a mobile one, and page 00 has three screens.

- **Existing**: a component that Sopro has.
- **Composition**: components that exist, arranged as an application would; the rules of business are examples.
- **Proposal**: not built. See [[plans/design-proposals]].

| Page | Subject | Previews start with | State | Shows |
|---|---|---|---|---|
| 00 | Orders | desktop, lista, detalhe | Composition | Consult a queue and approve an order |
| 01 | Foundations | fundamentos-biblioteca | Reference | Colors, text, corners, density |
| 02 | Components | componentes-biblioteca | Existing | Buttons, fields, status, cards, grid; holds the masters |
| 03 | Selection and navigation | selecao-biblioteca | Existing | Pickers, tree, accordion, tabs, stepper |
| 04 | Layers and feedback | feedback-biblioteca | Existing | Menus, dialog, palette, alerts, upload |
| 05 | Compact register | clientes | Composition | Fiscal register of customers |
| 06 | Categories | categorias | Existing | Tree and accordion |
| 07 | Time and schedule | data; agenda | Existing (`data`); proposal (`agenda`) | Date and time pickers; month with events |
| 08 | Kanban | kanban | Proposal | Four stages on the desktop, one at a time on a phone |
| 09 | Cards and carousel | cards | Proposal | Compare customers, with no automatic advance |
| 10 | Color | cor | Existing | Color picker |
| 11 | Access | login, erro, recuperar | Composition | Sign in, correct, recover the password |
| 12 | System states | offline, 404 | Proposal | Connection lost; page not found |
| 13 | DataView and DataGrid | dataview, grupos | Existing on desktop; composition on phone | Entries, groups by city, editing a row |
| 14 | Operations and forms | remessas, faturamento | Composition | Batch selection; order with dependent fields |
| 15 | Typography | tipografia | Reference | The eight text styles |
| 16 | Iconography | iconografia | Existing | The 32 icons |

The file names pages 01 and 15 as proposals because they were drawn before v0.4; their content is applied, so they are marked here as reference.

## Details worth knowing

- `clientes` on the desktop keeps four indicator cards, a form and a compact grid on one screen. It is the dense case, from the first study; `desktop` is the reference for a list with its detail.
- `agenda` offers month, week and day; only the month is drawn. On a phone it is a small month with dots and the list of the day below.
- `kanban` has four columns, a count and an add button in each. On a phone a select chooses the stage and two buttons lead to its neighbors.
- `cards` moves with two buttons and shows "1 de 4" under the marks.
- `dataview` and `grupos` on a phone turn rows into two lines, and editing a row becomes a form with Cancel and Save at the bottom.
- `remessas` and `faturamento` show the tabs of a workspace above the title.
- `data` on a phone offers free times as buttons rather than a list.

Not drawn on boards of their own: floating windows, virtual lists, remote queries, context menus, bottom sheets, and what came after the design file, such as `ui/chart`.

The compositions are not examples of the repository. Rules behind the screens: [[design/interface-patterns]].
