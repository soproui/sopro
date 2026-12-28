# Accessibility: what is checked and what is not

**Status on 27/12/2026 (v0.4.6).** Sopro's components are built on native elements and are audited automatically for structural problems. They have **not** been tested with a screen reader, and no test presses real keys. Nothing here is a conformance claim.

## Automated audit

`tests/browser/harness.js` contains an audit that runs inside the real-browser scenarios, in Chrome, Firefox and Safari, with both compilers. It runs on every page of the documentation site (and on every ready-made theme in the light and dark schemes; a dialog and a toast open; a 380px viewport), and at chosen states of the examples (the three admin layouts, a list, an empty list, a failed load, a form showing validation errors, a confirmation dialog).

| Rule | WCAG 2.2 criterion it supports |
|---|---|
| The document has `lang` and a title | 3.1.1, 2.4.2 |
| Every button, link, input, select and text area has an accessible name | 4.1.2, 1.3.1, 2.5.3 |
| Every `label for`, `aria-labelledby`, `aria-describedby`, `aria-controls` points to an element that exists | 1.3.1, 4.1.2 |
| Ids are unique | 4.1.2 |
| No custom role without keyboard access; no positive `tabindex` | 2.1.1, 2.4.3 |
| Images have `alt`; SVGs are hidden or named | 1.1.1 |
| Dialogs, menus, radio groups, tables and repeated `nav` regions are named | 1.3.1, 2.4.1 |
| Table headers have `scope` | 1.3.1 |
| A control with `aria-invalid="true"` has a non-empty description | 3.3.1 |
| One `main`, one `h1`, heading levels do not skip | 1.3.1, 2.4.6 |
| Every visible text has 4.5:1 contrast against what is painted behind it (3:1 for large text) | 1.4.3 |

The audit tests itself: a fragment with one violation of each kind must be reported, so a rule that stops working fails the suite. A color it cannot interpret is reported as a problem instead of being skipped.

`ui/themes` has a native test that requires 7:1 (AAA) for the token pairs of the high-contrast themes.

The reference application (`examples/reference`) is audited at 31 points: the login form with and without an error, every screen, a form rejected by the server, an empty list, a failed load, a confirmation dialog, the three layouts at 1280px and 380px with the drawer open, and the dark, high-contrast and dense themes.

## Behavior covered by scenarios

- Dialog: opens as a modal, focus moves in and returns to the opener, a native close (what Escape does) keeps the state in sync, the page behind does not scroll.
- Dropdown: opening focuses the first item, arrow keys move, Escape closes and restores focus. Home, End, type-ahead, closing on Tab, the menu being named by its button and the items staying out of the Tab order are covered by a native test, not in a browser.
- Mobile drawer: focus moves into it when it opens; Escape closes it and focus returns to the menu button. While open it is a modal dialog and the rest of the page is `inert`. (The Tab trap, the isolation and a drawer that starts open are covered by native tests, not in a browser.)
- Form: focus goes to the first invalid control on submit and to the field the server rejected; errors are tied to their controls.
- Tabs: the arrow keys, Home and End select and move focus; only the selected tab is in the Tab order; the panel is labelled by its tab.
- Skip link: first focusable element, focuses `main`, does not change the URL.
- Drawer: opens as a modal dialog on the edge of the viewport and takes focus.
- Popover: opens next to its button inside the viewport, takes focus, Escape closes it and restores focus. (The Tab trap and closing on an outside click are covered by a native test.)
- Tooltip: shown on focus, hidden on blur, and it is the description (`aria-describedby`) of its control. (Hover and Escape are covered by a native test.)
- Accordion: each title is a button in a heading with `aria-expanded`; one section at a time with `Single`.
- Data grid: the header checkbox is indeterminate when some rows are selected; the expand button carries `aria-expanded`; the card layout keeps the table roles explicitly.
- Combobox and multi-select: the list is tied to the control (`aria-controls`, `aria-activedescendant`), typing filters, Enter picks. (Arrow movement, Escape, Backspace on chips and remote search are covered by native tests.)
- Date picker: the calendar opens with focus on the selected day, the arrows cross months, picking returns focus to the text control. (Home, End, Page Up and Page Down are covered by a native test.)
- Tree: one tab stop; the arrows move, expand and collapse; Enter selects.
- Confirmation: focus starts on the cancel button.

These use synthetic events (`dispatchEvent`, `click()`, `focus()`). Activation of native buttons and links by Enter and Space, and movement with Tab, are provided by the browser and are assumed, not tested.

## Not covered

- **Screen readers.** Not tested with VoiceOver, NVDA, JAWS or TalkBack.
- **Real key presses.** No test drives the keyboard through the browser's input pipeline.
- **Visible focus.** Focus styles exist for every interactive widget; their presence is not asserted, because `:focus-visible` cannot be triggered reliably from script.
- **Non-text contrast** (1.4.11), **reflow and zoom** to 400% (1.4.10), **text spacing** (1.4.12), **target size** (2.5.8).
- **Motion.** `prefers-reduced-motion` sets the transition duration to zero; not asserted in a browser.
- **Focus in Firefox.** The scenarios run headless there, without focus events of its own (see [limitations.md](limitations.md)).
- **Real mobile devices.**

## Manual script (not yet executed)

For whoever can run it, with VoiceOver on macOS (Cmd+F5) and Safari, on `examples/crud` served by `go run ./examples/api/serve`:

1. Load `/`. Press Tab once: "Skip to content, link" is announced. Activate it; the next Tab lands inside the page, not in the menu.
2. Open the rotor (VO+U). Landmarks list a navigation named "Main", the main region and a navigation named "Breadcrumb". Headings list one level-1 heading.
3. Go to Customers. The table is announced with its name and its row and column counts; moving across a row reads the column header with each cell.
4. Activate the "Name" header. The sort direction is announced.
5. Type in Search. After the results change, the page position text ("Page 1 of 1") is announced without moving focus.
6. Activate "New customer" and submit the empty form. Focus moves to Name and its error is read with the field. Each field reads its label, required state and help text.
7. Save a valid customer. The toast "… was saved" is announced without moving focus.
8. Activate a Delete button. The dialog title and text are read, focus is on Cancel, and VO cannot reach the page behind. Escape closes it and focus returns to the Delete button.
9. Repeat steps 1, 6 and 8 with the keyboard alone, VoiceOver off, checking that focus is always visible.

Record the browser, the screen reader version and each step's result in this file.
