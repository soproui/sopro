# From v0.3 to v0.4

What an application written for v0.3.0 has to know when it moves to v0.4. Nothing was removed from the API: an application builds as it is. What changes is how it looks, and three behaviors.

## What looks different without any change

- **The default theme.** v0.4 has a visual identity of its own. The primary color is Sopro Teal (`#00726e`, and `#007a75` in the dark scheme) where it was `#0f766e`; the neutral colors are cooler in both schemes; corners are 4px for controls and 6px for cards and panels where they were 8px; cards have no shadow; badges are 24px tall with corners of 4px, a tint and a border, where they were filled pills; a disabled control is faded to 65% over a flat background. To keep a color of before, set it in the stylesheet of the application or with `ui.SetTheme`.
- **`ui.Comfortable` is 44px.** The densities are named by the height of a control of one line: `ui.Compact` 32px (it was 30.6), the new `ui.Standard` 36px, `ui.Comfortable` 44px (it was 36) and `ui.Spacious`, kept as a name for it (it was 41.4). An application that called `Density(ui.Comfortable)` to say "the default" now calls `Density(ui.Standard)`, or nothing.
- **A screen that is touched gets controls of 44px** when the application chooses no density (`@media (pointer: coarse)`); the space between things does not change. Choosing a density turns this off. `Density(ui.AutoDensity)` on a theme that had a density gives the choice back to the device.
- **Where controls are 44px, nothing that is pressed is smaller.** Under a finger with no density chosen, and with `ui.Comfortable` on any device, a small button, a filter, a tab and a page of a pager are 44px tall like the other controls, a day of a calendar is up to 44px, and a checkbox, a radio, a switch and the small buttons with an "x" answer on 44px around their center without being drawn larger. A screen designed with `ui.Comfortable` and many small buttons is taller than it was by 4px a button.
- **A grid with `Cards()` shows a bar above the cards** on a phone when a title sorts, filters, has a menu, or the grid has a selection: what the titles did from where they could not be seen.
- **Rows of data.** A row of a `Table` or a `DataGrid` is 44px tall, and 36px with `ui.Compact`; it grows with what it holds. Their titles are 12px, in the muted color, on a band.
- **The admin kit.** The sidebar is 210px wide (it was 240; `Sidebar.Width` still sets it) on the background color, the app bar is 60px tall and 56px below 768px, the content is on the surface color with a padding of 24px and 16px, and the current item of the navigation has a tint and a line of 3px.
- **Tabs, the stepper, alerts.** The current tab has a line of 3px; the marks of a stepper are squares of 24px; an alert is a tint with a line of its tone and no outline.
- **`DataGrid`.** It has a frame, a solid band of titles, a line between columns and a mark on every title that sorts. Two properties tune it: `--sopro-datagrid-head` and `--sopro-datagrid-line`.
- **`Table`.** Its titles are in the text color and the weight of a heading.
- **`admin.NavGroup`.** Its items hang from a guide line, and an item with no icon no longer shows its first letter inside a group.

## What to check

- **A grid inside a `Card` only to have a frame** now has two: take the card away.
- **Styles of the application that reach into the grid.** `DataGrid` is rendered inside `div.sopro-datagrid-frame`, which holds the border. The scrolling container is its child and keeps the classes given with `Class`, so a selector on those classes still finds it, but a border or a radius set on it is now inside the frame. `Height` includes the frame.
- **Filters of text of a `DataView`.** A text that starts with `^`, `$`, `=` or `!` followed by more text is a condition (starts with, ends with, is equal to, does not contain) and no longer text to be found. An application whose users search for texts that start with those characters says so to them, or filters with a function of its own.
- **An application that fails to start** shows a sentence and a button to try again where it showed a blank page. An application that drew its own message for that case over the page should look at the two together.
- **Tests that wait for the application.** `core.Mount` tells the page that the application is on it: `document.documentElement.dataset.soproBoot` is `ready`, and the event `sopro:boot` says so. This is steadier than waiting for an element.
- **Hosts with a strict list of files.** A build of an application with a `pwa.json` writes `manifest.webmanifest` and `sw.js` at the root of the output; `sw.js` has to be served from there, without a long cache, and `sopro audit` knows both. An application without a `pwa.json` gets neither.

## Colors of the application

Every `--sopro-*` property of v0.3 is still there and means the same. The identity adds shades with names of their own: `--sopro-primary-hover`, `-active`, `-subtle`, `-selected`, `-border` and `-text`; `--sopro-surface-hover` and `--sopro-surface-muted`; `--sopro-border-muted` and `--sopro-border-strong`; `--sopro-placeholder`, `--sopro-disabled` and `--sopro-disabled-background`; `--sopro-neutral` and `--sopro-neutral-subtle`; `--sopro-danger-solid`; and a `-subtle` and a `-border` for `danger`, `success`, `warning` and `info`.

- **A theme set from Go** (`ui.SetTheme`, `Layout.Theme`) needs nothing: the shades of a color it sets are computed where the theme is applied.
- **A stylesheet that sets `--sopro-primary` on `:root`** keeps the shades of Sopro Teal for the states, because the stylesheet of the framework cannot know the color changed. Set beside it the ones the application shows, at least `--sopro-primary-hover`, `--sopro-primary-active`, `--sopro-primary-text`, `--sopro-primary-subtle`, `--sopro-primary-selected` and `--sopro-primary-border`, or set the color with `ui.SetTheme`.
- **Text in the brand color** (links, the current tab, the focus ring) uses `--sopro-primary-text`, which is read over both schemes, and not `--sopro-primary`, which is the fill of a button.
- **`--sopro-danger`, `--sopro-success`, `--sopro-warning` and `--sopro-info`** are colors of text and of lines. The background of a destructive button is `--sopro-danger-solid`.

## What costs more

The script that starts an application is 1.0 KB larger, compressed, in every application: the progress of the start, the error with its retry and the sign of being ready. The numbers of every example are in [benchmarks/v0.4.md](benchmarks/v0.4.md).

## What is new and optional

None of these is linked into an application that does not call it: `i18n`, `network`, `storage`, `pwa`, a splash screen (`splash.json`), `ui.ColorPicker`, `ui.Pager`, `themes.Business()`, and for a `DataGrid`: `ui.HeaderFilters`, `ui.ColumnMenu`, `ui.GroupRows`, `ui.GroupTotals` and `ui.EditRows`. The [changelog](../CHANGELOG.md) lists them all, and the tutor has a page for each.

## From v0.4.0 to v0.4.1

v0.4.1 is corrections, and most applications change nothing. What behaves differently:

- **Effects run in the order of what they read.** An effect that follows a signal and a `Computed` of it no longer runs with the signal changed and the computed still to change. Code that counted on the order in which effects of different depths ran, which was the order they were created in, should be looked at.
- **`core.For` with two items of the same key** leaves the second out and writes a line in the console, where it panicked.
- **`reactive.Batch` whose function panics** does not run the effects it triggered.
- **A plural with a count of 0** takes its form from the language in use before the `zero` of the first language: write a `zero` in each language that wants one.
- **A route with `:name(int)`** matches up to 2147483647.
- **`Calendar` and `DatePicker`:** the arrows skip the days that cannot be picked.
- **`EditRows`:** `save` receives the values of the columns that are hidden too, and the row as the list has it now.
- **A build with `pwa.json`** made by v0.4.1 is a different build from the same files built by v0.4.0: a page open during the update is told there is a new version, once.

## From v0.4.1 to v0.4.2

v0.4.2 adds `Chip`, a point of state, outlined buttons and a header of its own in a dialog. Two things an application may have to change:

- **The elements inside a dialog changed.** `Dialog`, `Drawer` and `BottomSheet` now hold `.sopro-dialog-panel`, with `.sopro-dialog-head`, `.sopro-dialog-body` and `.sopro-dialog-foot` in it, and the title and the footer are bands of the subtle color. CSS that reached into a dialog through `.sopro-v` or `.sopro-h`, or that counted on the padding being on the element around everything, must name the new classes. The body has the padding of 20px, and scrolls on its own in a `Dialog` too.
- **`Badge` returns `*BadgeEl`**, where it returned `*Widget`. Only a variable or a function that named the type changes.

## From v0.4.7 to v0.4.8

Applications compile as they are. Build with the command line of the same version: the styles and the script beside the program are inside it. What looks different: the list of a `Combobox` or `MultiSelect` near the end of the window opens under its control, shorter, where it opened above it.

## From v0.4.6 to v0.4.7

v0.4.7 adds a great deal and most applications compile as they are. Build with the command line of the same version: the styles are inside it. What may have to change:

- **`Card`, `Alert` and `FilterText` return types of their own.** Only a variable or a function that named the type changes. An `Alert` no longer has `Variant` and `Size`: its variant is the first argument.
- **`chart.Series`** has a field that is not exported: a literal without the names of its fields stops compiling. Use `chart.Of`.
- **A `ToolbarRow` with nothing but a `SelectionBar`** is always shown, and calls the function of its text with 0.
- **A button of `Success`, `Warning` or `Info`** has the color of its variant, where it looked like one without a variant.
- **The width of a `Dialog` or `Drawer`** counts its border.
- **`SetThemes` and `Sidebar.Scheme`:** a part of the page with its own scheme takes the theme given to that scheme. A theme written again for that part can go.
