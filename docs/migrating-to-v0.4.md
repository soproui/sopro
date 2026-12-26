# From v0.3 to v0.4

What an application written for v0.3.0 has to know when it moves to v0.4. Nothing was removed from the API: an application builds as it is. What changes is how it looks, and three behaviors.

## What looks different without any change

- **The default theme.** Cooler neutral colors in both schemes, corners of 4px where they were 8px, rows of tables 4px shorter. The primary color is the same. To keep the look of before, set `--sopro-radius-md: 8px` and the colors the application had, in its stylesheet or with `ui.SetTheme`.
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

## What costs more

The script that starts an application is 1.0 KB larger, compressed, in every application: the progress of the start, the error with its retry and the sign of being ready. The numbers of every example are in [benchmarks/v0.4.md](benchmarks/v0.4.md).

## What is new and optional

None of these is linked into an application that does not call it: `i18n`, `network`, `storage`, `pwa`, a splash screen (`splash.json`), `ui.ColorPicker`, `ui.Pager`, `themes.Business()`, and for a `DataGrid`: `ui.HeaderFilters`, `ui.ColumnMenu`, `ui.GroupRows`, `ui.GroupTotals` and `ui.EditRows`. The [changelog](../CHANGELOG.md) lists them all, and the tutor has a page for each.
