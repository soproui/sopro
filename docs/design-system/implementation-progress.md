# Visual identity in v0.4: implementation progress

This file is the working record of applying the identity of this folder to
the framework, the tutor and the examples. It is written so that the work
can be picked up after an interruption. The design files of this folder are
the reference and are not edited by the implementation.

## Where the values come from

The owner of the project asked for the identity exactly as proposed, so the
design file is read, not interpreted.

- `sopro-ui-design-system.md`: the rules. Where it and a board disagree,
  the text wins (it says so itself).
- `sopro-ui-design-system.figcraft` (a zip; `document.json` holds
  `variables`, `styles`, `pages`, `nodes`): every node has its size, fill,
  stroke, radius, padding, text style and the variable it is bound to. A
  read-only script prints a board as a tree; the values of the components
  below were taken from the masters of pages 02, 03 and 04 and from the
  orders screen of page 00, not measured on the pictures.
- `previas/`: the boards, to look at the whole.

## Baseline, before any change (commit `eefe37c`)

Brotli bytes of a first visit, from `./scripts/check-budgets.sh`:

| Application | Bytes | Budget |
| --- | ---: | ---: |
| examples/counter | 30,530 | 100 KB |
| examples/hello | 35,201 | 100 KB |
| examples/layout | 48,786 | 100 KB |
| examples/crud | 134,668 | 300 KB |
| examples/admin | 78,745 | 500 KB |
| examples/reference | 266,092 | 500 KB |
| docs/site (tutor) | 987,067 | 1000 KB |

`ui/styles/ui.css` is 90,555 bytes raw, with 65 `@when` groups. The tutor
has 13 KB of room: every step is measured.

A copy of the tutor as it was is built in `/tmp/sopro-before` (served on
127.0.0.1:8085 while the work goes on) for side-by-side comparison.

## What the audit found

- The stylesheet is already driven by tokens: 7 colors outside tokens, 36
  uses of `color-mix`, radii through `--sopro-radius-*` (2/4/6px, which is
  what the identity asks for).
- The public tokens are few: primary, background, surface, foreground,
  muted, subtle, border, the four status colors, overlay, fonts, radius,
  border width, density, shadows, duration and three z-indexes. The
  identity needs more roles: hover and selected surfaces, a strong border,
  the states of the primary color, a text color of the brand, and a subtle
  background and a border for each status.
- Density is one multiplier (`--sopro-density`: 0.85, 1, 1.15), applied to
  the height and the padding of controls. The identity names three
  densities by the height of a control (32, 36, 44px) and wants an
  automatic one.
- The dark scheme followed from the system uses other values than the dark
  scheme chosen explicitly. They become one.
- Badges and chips are pills (`999px`); the identity uses 24px of height
  and a radius of 4px.
- 22 rules use a shadow; the identity keeps shadows for what floats.

## Decisions

1. **Tokens.** Every existing `--sopro-*` token keeps its name and
   meaning. The values of each scheme are the variables of the design file,
   written as they are: the shades of the primary color (`-hover`,
   `-active`, `-subtle`, `-selected`, `-border`, `-text`), `surface-hover`,
   `surface-muted`, `border-muted`, `border-strong`, `placeholder`,
   `disabled`, `disabled-background`, `neutral`, `neutral-subtle`,
   `danger-solid` and a `-subtle` and a `-border` for each status. They are
   not computed for the default theme, because a mix does not give the
   colors of the boards (the active teal is Deep Pine, the tints are
   mintier than a mix with white).
2. **A color the application brings.** A theme is written on an element as
   custom properties. Rules that match that (`[style*="--sopro-primary:"]`
   and the like) compute the shades of the color that changed, with
   `color-mix`, on that element. So `Theme.Primary("#4f46e5")` alone gives
   every state, with no Go code and nothing in the page until a theme is
   set. A stylesheet that sets `--sopro-primary` on `:root` sets the shades
   it wants beside it; this goes in the migration guide.
3. **Density.** `--sopro-density` stays the public multiplier. `Compact` is
   32px, the new `Standard` 36px, `Comfortable` 44px, `Spacious` stays as a
   name for it. With no density chosen, a coarse pointer gets controls of
   44px through `--sopro-control-base` (`@media (pointer: coarse)`), and
   the space between things does not grow: only the target does. A density
   chosen by the application sets both and wins. `ui.Auto` was taken (it is
   a length), so the name is `ui.AutoDensity`.
4. **Two marks of selection.** As in the masters: 3px of the primary color
   for where the user is (navigation item, tab, split bar, alert), 2px of
   the text color of the brand for the chosen option of a list (tree, time,
   command palette). A checked row of a grid is tinted and has no mark.
5. **Focus.** 2px inside the edge of a control, as drawn. One departure,
   on purpose: over the primary button the drawn ring is the brand color on
   the brand color and cannot be seen, so there it stands 1px outside.
6. **Fonts.** The system font stack stays the default, with Inter first
   when it is installed; nothing is downloaded.
7. **Labels.** The masters of page 02 draw the label of a field at 12/16
   (their compact library); the text of the specification says Action
   (14/20, 600) for a label. The text wins.
8. **Scope.** Existing components only. Kanban, carousel, event calendar,
   authentication flows and the offline lock of the boards stay proposals.

## Steps

| # | Step | State |
| --- | --- | --- |
| 1 | Audit, baseline | done |
| 2 | Tokens: colors of both schemes, new roles, shades of custom colors | done |
| 3 | Typography scale, tabular numbers, icon sizes | done: headings 24/18/16, 12px for states and support, tabular numbers in grids, badges, pagination and counts; icons 20px in the navigation, 14px in grid titles, 12px on chips |
| 4 | Density: three levels and automatic | done |
| 5 | Basic components (buttons, fields, selection, badges, cards, alerts) | done, checked in Chrome |
| 6 | Advanced components (dates, menus, overlays, tabs, stepper, tree) | done, checked in Chrome |
| 7 | DataGrid, Table, DataView | done, checked in Chrome |
| 8 | Admin kit (sidebar 210px, app bar 60/56px, active marker) | done |
| 9 | Ready-made themes (high contrast, business, dense) checked | their tests pass (contrast of Business, tokens of the others); shades of their colors are computed by the stylesheet |
| 10 | Tutor and examples | tutor stylesheet, code blocks, splash and PWA colors done; the examples use only tokens and needed the density names of the admin example |
| 11 | Tests, three browsers | Chrome passes; full matrix running |
| 12 | Visual audit at the widths of the brief, light and dark | partly: desktop and frames of 320 and 390px, light and dark, in Chrome (see `docs/limitations.md`) |
| 13 | Sizes and benchmarks compared with the baseline | done: `docs/benchmarks/v0.4.md`, "What the visual identity cost" |
| 14 | Documents (changelog, migration, theming page, limitations) | done |

## Log

- 2026-12-27: audit and baseline recorded; plan written.
- 2026-12-27: tokens of both schemes, densities, first pass over every
  component and the admin kit.
- 2026-12-27: second pass with the values of the design file itself
  (`document.json`), after the owner asked for the identity exactly as
  proposed: exact shades per scheme, disabled at 65%, focus inside the
  edge, square marks of the stepper, the band of enclosed tabs, neutral
  badges, alerts with no outline, the shell of the admin kit (canvas
  sidebar, 3px marker, 60/56px bar, content on the surface).
- 2026-12-27: committed as `dc0b0fe`. After it: the code an example opens
  has the colors of a code block (asked by the owner while following the
  work), the splash screen and the manifest of the tutor start in the
  colors of the identity, texts about densities and shades in the theming
  page in three languages, changelog, migration guide, limitations, sizes.
- Sizes after: counter 30,530 (same), hello 35,917, layout 49,505, crud
  135,604, admin 79,571, reference 267,032, tutor 989,838 bytes. No budget
  was raised.

## QA round of v0.4 (build `6deb91c`)

The audit in `qa-sopro-04.md` was reproduced on a clean build of `e7bf978`,
fixed, and measured again on a clean build of `6deb91c`, served without a
service worker. The numbers below are of that build.

| Finding | Before | After | Result |
| --- | --- | --- | --- |
| P1 hidden focus stops in a grid as cards | Account, City, Amount at 390 and 767px | none: the titles that hold a control are a visible bar | approved |
| P1 `AutoDensity` stuck after another density | the choice stayed in the root style | `Theme.Unset`, and `SetTheme` clears what it wrote | approved |
| P2 touch targets under 44px | 40 kinds of control | 11 kinds, each written in `docs/limitations.md` | approved with exceptions |
| P2 overflow at 320px | /ui/shortcut 77, /ui/sidebar 68, /learn/forms 11, /accessibility 8 | 0 in 107 routes | approved |
| P2 "With rows" code and preview | same code with and without rows | the code gains `customers.Set(nil)` | approved |
| P3 knobs that depend on another | always enabled | disabled outside their context, with a note | approved |

What was run:

- `go test -count=1 ./...`: 27 packages pass. `gofmt`, `go vet`, the wasm
  build and `indexer -check` are clean.
- The browser matrix in Chrome, Firefox and Safari, TinyGo and Go: 71
  passes, 0 failures. It has two new tests, `TestHomologation` and
  `TestTouch` (Chrome with a coarse pointer), and both fail on the code
  before the fixes.
- 107 routes at 320, 390, 768, 1024, 1280, 1440 and 1920px in English,
  Portuguese and Spanish, and with touch at 320, 390 and 768px: no page
  overflows and the console has no error. See `qa-results-tutor.csv`.
- Dark at 390 and 1440px, right to left at 390 and 1440px, 200% zoom and
  200% text: no page overflows.
- The 124 examples open at the first click at 390 and 1440px.
- 100 playground controls at 1440 and 390px: of 190 changes that are
  possible, 188 change the code and the preview. The width of a drawer
  changes only the code while the drawer is closed, and the language of
  the splash screen is the language of the reader, which the page says.
  Ten rows are disabled by their context. See `qa-results-playgrounds.csv`.
- The targets that stay under 44px with touch are in `qa-results-touch.csv`.
- Images of before and after are in `qa-evidence/`.

Not run: a real phone or tablet, a virtual keyboard, a screen reader, and
looking at every page in Firefox and Safari. Touch was emulated in Chrome.

Sizes: counter 30,530, hello 35,956, layout 49,546, crud 135,706, admin
80,115, reference 267,710, tutor 990,055 bytes. No budget was raised.

## What is left

- Looking at every page in Firefox and Safari, and on a real phone.
- A screen reader and a virtual keyboard.
- The bands of a dialog, the dot of a badge and an outlined destructive
  button, which need elements or variants the components do not have.
