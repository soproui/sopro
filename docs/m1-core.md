# M1 — Core report

**Date:** 24/12/2026
**Scope:** signals, mounting and unmounting, events, composition, HTML elements, HBox/VBox/Grid and tests.

This report is a snapshot of M1. Later numbers are in the [M2 report](m2-theme-and-admin.md).

## Result

The component contract, the dynamic regions (`If`, keyed `For`), the HTML layer and the layout containers are implemented and pass in Chrome and Safari with both compilers. The specification's counter written against the component API weighs 30.8 KB with Brotli, 2.4 KB more than the M0 baseline that uses no component layer.

The design decisions are in [ADR 0002](adr/0002-component-contract.md). The environment is the same as in the [M0 report](m0-feasibility.md).

## What was added

| Package | Contents |
|---|---|
| `dom` | Browser and in-memory implementations with one API; events with data; properties, classes, styles, fragments and positional insertion |
| `reactive` | `Computed`, the `Value` interface and child scopes |
| `core` | `Component`, `Context`, `Mount`/`Unmount`, `Func`, `If`, `For`, `Provide`/`Use` |
| `html` | Semantic elements with chained settings, events, refs and reactive bindings |
| `ui` | `Box`, `HBox`, `VBox`, `Grid`, `Spacer`, `Text`, `Heading`, `TextValue`, `Button` and responsive properties |
| `ui/styles` | The layout stylesheet, shipped only to applications that import `ui` |

## Size

Total of `dist/` in bytes, measured by `sopro size` (Gzip level 9, Brotli quality 11).

| Example | Uses | TinyGo raw | TinyGo Gzip | TinyGo Brotli | Go Brotli |
|---|---|---:|---:|---:|---:|
| `counter` | `dom` + `reactive` only (M0 baseline) | 98,382 | 33,735 | 28,323 | 461,656 |
| `hello` | the specification's counter on `ui` | 107,465 | 36,800 | 30,765 | 468,171 |
| `layout` | nested layout, `If`, keyed `For`, `Computed` | 167,496 | 52,859 | 42,674 | 492,981 |

Breakdown of `layout` built with TinyGo:

| File | Raw | Gzip | Brotli |
|---|---:|---:|---:|
| `app.wasm` | 145,540 | 46,358 | 37,063 |
| `runtime.js` | 18,014 | 4,963 | 4,378 |
| `bridge.js` | 843 | 482 | 411 |
| `styles.css` | 2,584 | 746 | 623 |
| `index.html` | 515 | 310 | 199 |

- `hello` is within the 100 KB "hello + counter" budget with TinyGo (30.8 KB) and over it with Go (468 KB).
- The `counter` baseline grew 184 bytes since M0 because of the richer `dom` API.
- `counter` gets no CSS file: it does not import `ui`.

## Behavior verified in the browser

`go test -tags browser ./tests/browser` builds each example with each compiler and runs a scenario in the browser. All 12 combinations pass (3 examples, TinyGo and Go, Chrome 159 headless and Safari 27.2).

The `layout` scenario checks:

- **Layout:** HBox children share a row; gaps and padding have the declared values; `Spacer` pushes the last child to the end.
- **No inheritance leaks:** a box nested in a grid with a gap has a gap of 0.
- **Breakpoints:** the application is loaded in viewports of 500, 700 and 1100 px and shows 1, 2 and 4 grid columns; the box with `LG(Span(2))` spans two columns only at 1100 px; no horizontal overflow at any width.
- **Localized patch:** marking a row as done changes one attribute of that row and nothing else.
- **Keyed list:** reversing moves the same nodes and keeps row state; renaming one item replaces only that row; appending inserts without touching existing rows.
- **Conditional region:** hiding and showing the metrics swaps only that region, and the restored region shows current values.
- **Rendering safety:** an item titled `Ship <b>less</b>` is rendered as text.
- **No leaks:** 20 cycles of adding 50 rows, reversing and clearing return the live callback count to the baseline.

## Timings

One run per combination on `localhost`; order of magnitude only (see the caveats in the M0 report).

| Measurement | TinyGo, Chrome | Go, Chrome | TinyGo, Safari | Go, Safari |
|---|---:|---:|---:|---:|
| `hello`: click to updated DOM (mean of 2,000) | 11.4 µs | 12.6 µs | 11.0 µs | 9.0 µs |
| `layout`: 20 cycles of 50 appends, a reverse and a clear | 105 ms | 126 ms | 133 ms | 99 ms |

The list cycle appends one row per click, so each cycle reconciles a growing list 50 times; it is a stress test of the reconciliation, not a realistic interaction.

## Native tests

`go test ./...` covers `reactive`, `core`, `html`, `ui` and the static server on the in-memory DOM. Statement coverage is 98% for `core` and `reactive`.

## Limitations

1. No `OnMount` hook: a component cannot yet run code after its node is attached to the document.
2. `For` items must be comparable and render exactly one node.
3. A `For` item whose value changes is re-rendered and loses its row-local state.
4. `Button` is unstyled; `Muted` uses a hard-coded fallback color until the theme tokens exist.
5. Not covered yet: IME composition, focus preservation across moves (the nodes are preserved, focus was not asserted), SVG, and memory growth measured by the browser.
6. Firefox remains untested.

## How to reproduce

```sh
./scripts/install-toolchain.sh
go test ./...
go run ./cmd/sopro build -o dist/layout ./examples/layout
go run ./cmd/sopro size -budget-kb 100 dist/layout
go run ./cmd/sopro serve dist/layout
SOPRO_BROWSERS=chrome,safari SOPRO_RESULTS_DIR=$PWD/benchmarks/results \
  go test -tags browser ./tests/browser -v -count=1
```
