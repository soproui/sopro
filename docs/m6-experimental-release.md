# M6 — Experimental release v0.1 report

**Date:** 25/12/2026
**Scope:** the first release: verification in a second browser, fresh measurements, installation outside a checkout, and one place each for the limitations and the backlog.

v0.1 is an experimental release of a research project. It shows that a declarative, reactive UI written in Go and compiled by TinyGo can deliver an administrative application of realistic size in about 200 KB, with no JavaScript framework. It does not show that Sopro is ready for production: see [limitations.md](limitations.md).

## What this milestone added

| Path | Contents |
|---|---|
| `cmd/sopro/version.go`, `new.go` | `sopro version`; `sopro new` builds against the release the command was installed from, and resolves it |
| `docs/benchmarks/v0.1-*.json` | Engine benchmarks in Chrome and Safari |
| `docs/limitations.md`, `docs/backlog.md` | The current limitations and what comes next |
| `CHANGELOG.md`, `CONTRIBUTING.md`, `SECURITY.md` | Release housekeeping |
| `docs/assets` | The logo |

Since the M5 report the catalog also grew; that work is described in [catalog-overlays-grid-and-pickers.md](catalog-overlays-grid-and-pickers.md).

## Verification

Machine: Apple M5, macOS 26.7.3. Go 1.27.4, TinyGo 0.45.0, Binaryen 133. Chrome 159 (headless), Safari 27.2.

- `gofmt`, `go vet`, `go build` for WebAssembly and `go test ./...` pass. Statement coverage: `reactive` 98.3%, `core` 97.6%, `router` 96.1%, `client` 95.7%, `ui/admin` 93.8%, `json` 93.7%, `ui` 93.4%.
- **Browser suite: 28 of 28.** The seven scenarios (counter, hello, layout, admin, crud, site, reference) pass with TinyGo and with Go, in Chrome and in Safari. This is the first run in Safari that includes the data grid, the pickers, popovers, the drawer and the tree; nothing had to be changed for it.
- The site scenario covers 23 pages with 53 accessibility audits; the reference scenario makes 37 audits and ends with the same number of live listeners (29) after 4 cycles through 7 pages and 3 layouts.
- `scripts/check-budgets.sh`: every budget met, every output audited for foreign JavaScript.
- **Installation outside a checkout** was tested against a local module proxy holding this tree as `v0.1.0`: `go install …/cmd/sopro@v0.1.0`, `sopro new`, `sopro build` and `sopro audit` in an empty directory, with TinyGo given by `SOPRO_TINYGO`. It was not tested against the real module proxy, which is only possible after the tag exists.

Not verified: Firefox (not installed on this machine), screen readers, real key presses, real devices, Linux, and CI, which runs for the first time when this is pushed.

## Sizes

Brotli, TinyGo, every file the browser downloads (`scripts/check-budgets.sh`):

| Output | Bytes | Budget |
|---|---:|---:|
| examples/counter (no widgets) | 29,893 | 100 KB |
| examples/hello | 33,734 | 100 KB |
| examples/layout | 48,137 | 100 KB |
| examples/admin | 74,002 | 500 KB |
| examples/crud | 123,257 | 300 KB |
| examples/reference | 214,385 | 500 KB |
| docs/site (23 pages, every component) | 188,336 | 300 KB |

## Engine benchmarks

`sopro bench`: a keyed list built with `core`, `html` and `reactive`, each scenario timed including forced layout. Milliseconds.

Chrome 159 headless, 5 page loads × 10 repetitions:

| Scenario | TinyGo median | TinyGo p95 | Go median | Go p95 |
|---|---:|---:|---:|---:|
| Startup (first mount) | 114.3 | 121.3 | 127.9 | 139.9 |
| Create 1,000 rows | 41.8 | 48.5 | 48.0 | 62.7 |
| Replace 1,000 rows | 45.5 | 54.5 | 56.9 | 61.9 |
| Append 1,000 rows | 42.1 | 45.7 | 55.3 | 57.7 |
| Update every 10th row | 2.9 | 3.3 | 3.0 | 3.5 |
| Update one cell (mean of 1,000) | 0.021 | 0.024 | 0.016 | 0.016 |
| Swap two rows | 1.0 | 1.4 | 0.9 | 1.3 |
| Remove one row | 0.9 | 1.2 | 0.9 | 1.0 |
| Clear 1,000 rows | 4.1 | 4.7 | 5.5 | 7.1 |
| Mount 100 rows | 4.5 | 7.7 | 4.9 | 7.2 |
| Unmount 100 rows | 0.5 | 0.6 | 0.7 | 1.0 |

Safari 27.2, 3 page loads × 10 repetitions. Safari's timer has a resolution of 1 ms, so the small numbers are floors:

| Scenario | TinyGo median | TinyGo p95 | Go median | Go p95 |
|---|---:|---:|---:|---:|
| Startup (first mount) | 17 | 18 | 24 | 25 |
| Create 1,000 rows | 49 | 60 | 47 | 63 |
| Replace 1,000 rows | 55 | 58 | 52.5 | 55 |
| Append 1,000 rows | 50 | 52 | 50 | 53 |
| Update every 10th row | 2 | 2 | 2 | 2 |
| Swap two rows, remove one row, unmount 100 rows | 1 | 1 | 1 | 1 |
| Clear 1,000 rows | 6 | 7 | 7 | 13 |
| Mount 100 rows | 6 | 9 | 5 | 11 |

After 50 more cycles of create, clear, mount and unmount, live listeners stay at 9 with both compilers in both browsers; TinyGo's runtime memory is unchanged, Go's grew by 256 KB in Chrome and 512 KB in Safari. At rest for one second, no timer and no animation frame is scheduled.

Reading them:

- Local updates fit easily in a 60 Hz frame. Creating 1,000 rows at once does not, in either browser: lists of that size should be paged until virtualization exists.
- The numbers are within noise of the M4 run; the catalog work did not slow the engine.
- The startup figures of the two browsers are not comparable with each other: Chrome is headless and started cold for the measurement, Safari is a running application.
- These measure the engine, on one machine. They say nothing about other frameworks, none of which was measured.

Reproduce with `go run ./cmd/sopro bench -browser chrome -o out.json` (or `-browser safari`).

## Definition of done for the first MVP (specification, section 15)

| Item | State | Evidence |
|---|---|---|
| Counter compiled by TinyGo, no JavaScript written by the app | Done | `examples/counter`, `examples/hello`; `sopro audit` |
| Arbitrary nesting, responsive layouts, keyed list | Done | `examples/layout`; `core.For` tests |
| Signals update localized elements and dispose of subscriptions | Done | `reactive` and `core` tests; listener counts in `admin`, `crud`, `reference` |
| Forms, basic validation, accessible dialogs, paginated table | Done | `crud` and `reference` scenarios |
| Dashboard/CRUD via a real example API, with loading, error and cancellation | Done | `reference` scenario |
| Three admin panel variations by public composition | Done | `examples/reference/shell.go`; `examples/admin` |
| Change color, font, borders and theme without recompiling | Done | `admin`, `site` and `reference` scenarios |
| Layouts pass keyboard, focus, mobile and desktop testing | Partly | Synthetic key events and 380px/1280px frames, in Chrome and Safari; no real key presses, no real devices |
| Static build without Node, selective CSS, CLI, absence of JS frameworks verified | Done | `sopro build`, `sopro audit`, `scripts/check-budgets.sh` |
| Routing, Fetch and local patches by the Go engine | Done | `router`, `client`; no partial HTML anywhere |
| Reproducible benchmarks and measured budget, with limitations | Done | `sopro bench`, `docs/benchmarks/`, this report |
| MIT license, README, documentation, dependency notices | Done | `LICENSE`, `README.md`, `docs/site`, `THIRD-PARTY-NOTICES.md` |
| No commercial use assumed | Done | Nothing in the repository assumes one |

The compatibility gate of section 12 also asks for Firefox, which is still not tested. That item, and the "Partly" above, are the first entries of the [backlog](backlog.md).

## How to reproduce

```sh
./scripts/install-toolchain.sh
go test ./...
SOPRO_BROWSERS=chrome,safari go test -tags browser ./tests/browser -v
./scripts/check-budgets.sh
go run ./cmd/sopro bench -o out.json
```
