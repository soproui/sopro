# M4 — Tooling, documentation, accessibility, benchmarks and themes report

**Date:** 24/12/2026
**Scope:** complete command line, documentation written with Sopro, automated accessibility checks, reproducible benchmarks, ready-made themes, CSS selected by use, and CI.

## Result

The command line now covers the whole cycle (`new`, `dev`, `build`, `serve`, `size`, `audit`, `test`, `bench`). The documentation is a Sopro application of 18 pages with live examples. An accessibility audit runs inside the browser tests and fails them. Benchmarks run in a real browser and already led to one fix in the engine. CSS is selected per application from what its binary uses. All 24 browser combinations pass (6 applications × TinyGo and Go × Chrome and Safari).

Two things remain unverified and are stated wherever they matter: no screen reader was used, and the CI workflow has never run because nothing has been pushed.

The design decisions are in [ADR 0005](adr/0005-tooling-css-selection-and-accessibility.md). The environment is the same as in the [M0 report](m0-feasibility.md).

## What was added

| Area | Contents |
|---|---|
| `cmd/sopro` | `new`, `dev` (watch, rebuild, reload, `-proxy`), `audit`, `test`, `bench`; `build -precompress`; `serve` sends `.br`/`.gz` copies |
| `internal/cssbundle` | Stylesheet sections selected by class names found in the binary; comment and whitespace removal |
| Build | The application's own `.css` files are appended to the stylesheet |
| `docs/site` | The documentation: 3 start pages, 8 concept pages, 7 component pages |
| `tests/browser` | Accessibility audit with a self-test; scenario for the documentation site |
| `benchmarks/app`, `benchmarks/sizes` | Engine benchmark subject; one size probe per API family |
| `ui/themes` | `HighContrast`, `HighContrastDark`, `Square`, `Rounded`, `Dense` |
| `ui`, `ui/admin` | Font-weight tokens, `Theme.Get`, `Theme.FontWeights`; `admin.SkipLink`, focusable `admin.Content` |
| `core` | `For` moves the minimum number of nodes |
| `router` | `Params.Int` |
| `scripts` | `check-budgets.sh`, `measure-sizes.sh`; Linux in `install-toolchain.sh` |
| `.github/workflows/ci.yml` | Format, vet, native tests, budgets with audit, browser suite |
| Documents | `THIRD-PARTY-NOTICES.md`, `docs/accessibility.md` |

## Size

Total of `dist/` in bytes with TinyGo, measured by `sopro size` (Brotli quality 11), before and after this milestone.

| Application | M3 | M4 | Budget |
|---|---:|---:|---:|
| `counter` | 28,313 | 28,313 | 100,000 |
| `hello` | 34,420 | 32,051 | 100,000 |
| `layout` | 48,353 | 46,507 | 100,000 |
| `admin` | 71,119 | 69,539 | 500,000 |
| `crud` | 123,175 | 118,688 | 300,000 |
| `docs/site` | — | 121,052 | 300,000 |

`scripts/check-budgets.sh` builds all six, checks each budget and audits each output. With the standard Go compiler `crud` is 641,621 bytes and the site 667,856.

### CSS by use

| Application | Stylesheet, M3 (Brotli) | Stylesheet, M4 (Brotli) |
|---|---:|---:|
| `hello` | 3,788 | 1,424 |
| `layout` | 3,788 | 1,486 |
| `admin` | 4,849 | 3,013 |
| `crud` | 4,849 | 3,864 |

`hello` ships no rule for tables, dialogs, forms or toasts; `crud` ships them. This is the specification's test of "CSS of unused widgets stays out", done with two applications of different sizes. The M3 column is the whole `ui.css` (plus `admin.css` for the last two) as committed in M3, compressed the same way.

### Cost per API family

`scripts/measure-sizes.sh`: Brotli size of the WebAssembly binary of a minimal program that uses one family, and what it adds to the empty program (17,935 bytes). Costs overlap, so they do not add up.

| Probe | Added (bytes) | Probe | Added (bytes) |
|---|---:|---|---:|
| `reactive` | 2,988 | `dialog` | 13,175 |
| `list` (keyed `For`) | 7,643 | `toast` | 13,324 |
| `layout` | 1,347 | `router` | 14,389 |
| `button` | 2,982 | `client` (with JSON decoding) | 18,300 |
| `display` | 1,783 | `form` | 22,117 |
| `theme` | 1,386 | `table` | 21,771 |
| `dropdown` | 13,513 | `admin` | 31,847 |
| | | `json` with floating point | 36,851 |

Findings:

- `strconv.ParseInt` and `strconv.Atoi` cost about 12 KB, through the error type that quotes its input. Replaced by an internal parser: the `client` probe went from 30,027 to 18,300 bytes and `crud` lost about 3.7 KB.
- Floating-point JSON costs about 17 KB when `Float` is called, and nothing when it is not. Not addressed.
- The step from about 3 KB to about 13 KB between simple widgets and overlays was not broken down further.

## Benchmarks

`sopro bench`, on an Apple M5, macOS 26.7.3. Each scenario is timed including the layout it forces. Milliseconds; median and 95th percentile.

Chrome 159 headless, 5 page loads × 10 repetitions:

| Scenario | TinyGo median | TinyGo p95 | Go median | Go p95 |
|---|---:|---:|---:|---:|
| Startup (first mount) | 112.6 | 164.2 | 128.6 | 134.8 |
| Create 1,000 rows | 45.0 | 55.9 | 56.4 | 76.7 |
| Replace 1,000 rows | 48.5 | 58.2 | 67.8 | 100.5 |
| Append 1,000 rows | 44.1 | 50.0 | 71.5 | 82.5 |
| Update every 10th row | 3.0 | 3.6 | 3.6 | 4.7 |
| Update one cell (mean of 1,000) | 0.018 | — | 0.019 | — |
| Swap two rows | 1.0 | 1.4 | 1.0 | 1.5 |
| Remove one row | 1.0 | 1.2 | 1.0 | 1.3 |
| Clear 1,000 rows | 4.6 | 4.9 | 6.9 | 8.5 |
| Mount 100 rows | 4.8 | 7.9 | 5.8 | 8.1 |
| Unmount 100 rows | 0.4 | 0.5 | 0.8 | 1.1 |

Safari 27.2, 2 page loads × 10 repetitions (Safari's timer has a 1 ms resolution): create 1,000 rows 85 ms with TinyGo and 58.5 ms with Go; swap, remove and unmount 1 ms; update every 10th row 2.5 ms; startup 21.5 ms. Full figures are in `docs/benchmarks/`.

Reading them:

- Local updates fit easily in a 60 Hz frame (16.7 ms). Creating 1,000 rows at once does not: it takes about three frames in Chrome and five in Safari with TinyGo. Lists of that size should be paged, as the table is, until virtualization exists.
- **Fix found by the benchmark:** swapping two rows took 14.2 ms because the list reordering moved nearly every row. With the minimal-move algorithm it takes 1.0 ms; removing one row went from 2.6 to 1.0 ms.
- **No growth under repetition:** after 50 additional cycles of create, clear, mount and unmount, live listeners stay at 9 and TinyGo's runtime memory is unchanged. With Go it grew by 256 KB (one allocation step).
- **Nothing runs at rest:** no timer and no animation frame is requested in one idle second.
- TinyGo's runtime reserved 32 MB after the warm-up, against 13 MB for Go, with about 0.5 MB in use in both. TinyGo's collector does not return or compact memory; this is a known characteristic, recorded here because it matters on phones.

These numbers describe this machine and these scenarios. They are not a comparison with other frameworks; none was measured.

## Accessibility

The audit ran at 33 points of the documentation site and checked the contrast of 1,717 text elements in total, plus the states of the examples listed in [docs/accessibility.md](accessibility.md). It passes in both browsers with both compilers.

Problems it found, now fixed: a closed dialog pointed `aria-labelledby` at a title that did not exist. The skip link and the focusable main region were added on review, not found by the audit.

It did not find contrast problems in the default light and dark schemes, in the indigo primary of the admin example or in the high-contrast themes. That is a statement about these pages, not about every combination of tokens an application may choose.

Not done: any test with a screen reader; real key presses; assertion of visible focus; zoom and reflow; target sizes. The manual script in `docs/accessibility.md` has not been executed.

## Native tests

`go test ./...` passes. Statement coverage: `core` 97.6%, `router` 96.1%, `client` 95.6%, `ui/admin` 93.5%, `json` 93.7%, `ui` 89.2%, `internal/cssbundle` and `ui/themes` 100%. `core.For` is exercised by 400 random edits that check order and node identity. `cmd/sopro` has no unit tests; its commands were exercised by hand and through the scripts and the browser suite.

## Limitations

- **CI has never run.** The workflow is written and its steps pass locally on macOS, but nothing has been pushed. The Linux toolchain entries use the digests GitHub publishes for the release archives and were not executed.
- `sopro new` needs a local checkout until a release is published.
- `sopro dev` reloads the whole page; state is lost. It was tested by hand, not by an automated test.
- `sopro audit` compares the support script with the toolchains installed on the machine running it; with neither installed it can only report that it could not compare.
- Example code in the documentation is written by hand beside the live example and can drift from it.
- The documentation has no search and no API reference generated from the source.
- Spacing is not a token: gaps and paddings are pixel values scaled by `density`.
- Benchmarks cover the engine, not the widgets, and no other framework was measured.
- Still not tested: Firefox, screen readers, real mobile devices.
- Safari tests and benchmarks open visible tabs and leave them open.

## How to reproduce

```sh
./scripts/install-toolchain.sh
go test ./...
SOPRO_BROWSERS=chrome,safari go test -tags browser ./tests/browser -v
./scripts/check-budgets.sh
./scripts/measure-sizes.sh
go run ./cmd/sopro bench -runs 5

go run ./cmd/sopro dev ./docs/site      # the documentation, at http://127.0.0.1:8080
```
