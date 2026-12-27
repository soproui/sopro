---
type: concept
title: "Interface patterns"
status: active
aliases:
  - UX patterns
  - master detail
  - offline screen
  - selection
  - padrões de tela
code_paths:
  - docs/design-system/sopro-ui-design-system.md
  - docs/design-system/sopro-ui-design-system.figcraft
updated: 2026-12-27
---

# Interface patterns

How the boards mean a screen to work. The boards are static with invented data; what is drawn is intention, and [[design/boards]] says what exists.

## The signature

A short teal line marks the active context: the module in the navigation, the tab, the row tied to its detail. A soft background, the position and the text reinforce it. Keyboard focus has its own outline.

## One question for each screen

A screen answers one question ("which order needs me, and what am I approving?"). Counts go in the tabs and the total goes under its column, rather than in a row of indicators above. There is one filled button, and it follows the task: with a detail open it is the approval and creating becomes secondary.

## List and detail

- Desktop: the list and a side panel of 379px. Changing the row keeps filters, order and scroll. `Detail` of `DataGrid` expands a row; the side panel is composed by the application.
- In between: collapse the navigation first, then open the detail as a layer, and give the focus back to the row.
- Phone: two lines for each record, client and value first; the detail takes the screen with its actions near the thumb; going back restores the position.

## Data grid

The grid is a central part of the identity: [[domains/data-grid]].

- Count and sum are of every filtered row, before the pages.
- With several orders, each title shows its direction and priority.
- The filter and the menu of a column are apart. Editing a row leaves the others as they are and tells save from cancel.
- A partial selection changes the box of the header and shows a bar of actions; the selection survives a change of tab.

## Forms

Fields depend on each other in view of the user: the country limits the cities, a company purchase reveals the tax field. The reading order on a phone follows the filling.

## When the connection falls (proposal)

For routines that need a connection: keep the screen and what was typed under a dark layer, say there is no connection, block clicks, shortcuts and scroll behind it, keep the focus in the dialog, and let neither Esc nor a click outside unlock it. Offer to try now and check again after five seconds, without announcing the count. Unlock only when the server answers and the session is valid; if a sending was interrupted, ask the server what happened before allowing another. Screens that accept offline use go on working. A page not found blocks nothing.
