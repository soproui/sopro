---
type: plan
title: "v0.4.5: log viewer and example"
status: done
aliases:
  - log viewer
phase: done
updated: 2026-12-27
---

# v0.4.5: log viewer and example

Approved in outline and then in design by the owner on 2026-12-27, everything in English. Built the same day and published on the owner's yes, as the tag `v0.4.5`.

- [x] A log viewer component.
- [x] A new example with the five screens of an administrative product, with generic names and invented data, in the matrix of browser tests and with its own budget.

It proves that Sopro is enough for that kind of product, under [[rules/project-stays-independent]].

## Approved design (2026-12-27)

The five screens come from the review that started the v0.4.x work, under generic names.

```go
type LogLine struct{ Time, Text string; Level LogLevel } // Info, Warning, Error, Debug
func NewLog(keep int) *Log          // the buffer: Add, Clear; the oldest lines leave
func LogView(log *Log) *LogViewEl   // Height, Label, Search(signal), Levels(signal), Follow(signal), Class
```

- Virtual rows of one height, so thousands of lines cost what a screenful does; long lines scroll sideways and do not wrap.
- Follows the end while the reader is there; scrolled up, it stays and offers a button to the end with the count of new lines.
- Search marks the matches and hides the other lines; levels are written as text and not only as color. A copy of the lines shown.
- Lines come from the application (`ui.Every` and the client). No streaming transport in this version.
- The boards draw no log: it uses the existing tokens.

`examples/console`: an invented directory and file server, in memory, no API to run. Screens: dashboard (cards, live charts), directory (lazy tree with menu and address, filter chips, grid, properties drawer), files and permissions (grid with chips and pager), shares (cards), server (states, a destructive action with confirmation, the log). Budget of 500 KB; a browser scenario in the matrix, with a narrow window.

## What was built

`ui/log.go` with its tests, three texts of levels and actions in the locales, the CSS section, the tutor page `/ui/log`, `examples/console` with a browser scenario and a budget of 500 KB (234,287 bytes). Sizes are in `docs/benchmarks/v0.4.md`; limits in `docs/limitations.md`.

- In the example, a context menu over the grid finds its row through the accessible row and the object id on the name button: the grid has no row-level context menu of its own.

## Open before publishing

- [x] `TestSmallStack` failed for the tutor with the page of `LogView`; the owner chose a stack of 320 KB tested with 80 KB. See [[troubleshooting]].

## Outside audit (2026-12-27)

Asked by the owner from two other agents. Fixed: the cost of a line arriving (no longer grows with the history, `BenchmarkLogViewAdd`), memory of large batches, marks in text whose lower case changes length, resize while following, the count of new lines at the start, unknown levels, locales without the new texts, an empty result; in the example, a computed without scope, bulk disable, actions of groups, the restart command, names of the row menus and several points of layout.

Left for the owner, since they change components already published: [[plans/v0-5-candidates]].

## Related

- [[decisions/gaps-are-filled-in-v0-4-x]]
