# ADR 0005 — Tooling, CSS selection, benchmarks and accessibility checks in M4

**Date:** 24/12/2026
**Status:** accepted

## Context

M4 had to turn the pieces of M0–M3 into something a developer can use and something whose claims can be checked: a complete command line, documentation written with Sopro itself, automated accessibility checks, reproducible benchmarks, ready-made themes and CI. The specification also asks for a test that the CSS of unused widgets stays out of the distribution, and for automated verification that no JavaScript framework or library is shipped.

## Decisions

### 1. CSS is selected by what the binary uses

A Sopro stylesheet is divided into sections. A section may name class names in a `/* @when ... */` line; it is shipped only when one of them occurs in the compiled WebAssembly binary.

This works because both compilers remove the code of widgets the program never calls, and the class-name strings go with it. It was verified before adopting it: `hello` contains `sopro-btn` and none of `sopro-table`, `sopro-dialog` or `sopro-toast`, with TinyGo and with Go.

- Nothing is asked of the developer: no style imports, no configuration.
- A false positive (a section shipped without need) costs bytes; a false negative would break the look. The test in `internal/cssbundle` requires every marker to be a class the section really styles, and the browser scenarios run on the selected CSS.
- A program that writes a Sopro class name by hand (`Class("sopro-v")`) gets its section, because the string is in the binary.
- The same step removes comments and indentation. Rules are not rewritten.

### 2. The application's own CSS is part of the build

Every `.css` file next to the main package is appended after Sopro's, so it can override anything. This is the supported way to add or change styles from CSS; the documentation site uses it.

### 3. The command line is one Go binary

| Command | What it does |
|---|---|
| `new` | Writes a minimal application. Until a release is published it points `go.mod` at a local checkout with a `replace` directive |
| `dev` | Builds, serves, watches by polling modification times, rebuilds and reloads the page through server-sent events. `-proxy` forwards a path prefix to a backend |
| `build` | Gains `-precompress` (`.gz`, and `.br` when the `brotli` tool exists) and `-quiet` |
| `serve` | Sends the precompressed copy when the browser accepts it |
| `audit` | Fails unless the output is exactly: one HTML file, one WebAssembly binary, the bootstrap script byte-identical to Sopro's, the compiler support script byte-identical to the toolchain's, at most one stylesheet, and nothing referenced from another origin |
| `test` | Runs `go test`; `-browser` adds Sopro's own browser suite |
| `bench` | Runs the benchmark scenarios in a real browser and reports medians and 95th percentiles |

Reload is a full page reload, as the specification allows. The reload script exists only in the page served by `dev`.

The audit's guarantee comes from byte equality with known files, not from searching for framework names; the name search is a backstop.

The watcher polls instead of using OS notifications to keep the module free of dependencies. It watches the directories of the package and of its non-standard dependencies, so editing Sopro itself also reloads.

### 4. The documentation is a Sopro application

`docs/site` has one Go function per page. Text, code samples and live examples are ordinary components; no Markdown parser is shipped. Its table of contents drives the menu, the routes and the previous/next links. It is built, audited, measured against a 300 KB budget and tested like the examples.

The code shown next to a live example is a string written by hand beside the component. They can drift apart; nothing checks that they match.

### 5. Accessibility is checked structurally, and the limits are stated

The browser harness audits pages for names, references, ids, landmarks, headings, table headers, described errors and text contrast. It runs inside the scenarios and fails them. A self-test proves each rule can fail. What it does not cover — screen readers, real key presses, visible focus, zoom, target size — is listed in `docs/accessibility.md`, with a manual script that has not been executed.

Changes it led to: `Dialog` no longer references its title while closed; `admin.SkipLink` and a focusable `admin.Content` were added.

### 6. Benchmarks measure the engine in a real browser

`benchmarks/app` is a keyed list built with `core`, `html` and `reactive` only. `sopro bench` builds it with each compiler, loads it several times and times each scenario including forced layout. It also reports listeners and runtime memory before and after 50 extra cycles, and whether anything is scheduled at rest.

The first run found that swapping two rows of 1,000 moved almost every row. `core.For` now computes the longest run of items already in order and moves only the others, with no DOM reads: 14.2 ms became 1.0 ms.

### 7. Size is measured per API family

`benchmarks/sizes` holds one minimal program per family and `scripts/measure-sizes.sh` reports what each adds to an empty program. It showed that `strconv.ParseInt` and `strconv.Atoi` cost about 12 KB under TinyGo, because their error type quotes its input and quoting needs Unicode tables. Sopro now parses integers with a small internal function, exposed to applications as `router.Params.Int`.

### 8. Themes are functions that return tokens

`ui/themes` has `HighContrast`, `HighContrastDark`, `Square`, `Rounded` and `Dense`. Each returns a `*ui.Theme`, so it can be extended with further calls. Font weights became tokens (`font-weight-medium`, `font-weight-bold`).

### 9. CI runs what is run locally

One GitHub Actions job on Linux: pinned toolchain verified by checksum, format, vet, native tests, size budgets with audit, and the browser suite in headless Chrome with both compilers. The toolchain installer gained Linux x86-64 and arm64.

## Alternatives considered

- **Explicit style imports.** Simple and predictable, but one more thing to remember, and forgetting it breaks the look silently.
- **One CSS file per widget package.** Would need a package per widget; rejected as too much structure for the gain.
- **A file-system notification library for `dev`.** Faster reaction, but the module's first dependency. Polling a few hundred files costs little.
- **Markdown for the documentation.** Familiar to write, but needs a parser in the binary or a build step, and examples would not be live components.
- **axe-core for accessibility.** More rules and a known reference, but it is a JavaScript library brought into the test page, and the specification asks to keep dependencies minimal. Worth revisiting as a test-only dependency.
- **Driving the keyboard through the DevTools protocol.** Would allow real key presses in Chrome; needs a WebSocket client. Left for later.

## Consequences

- Applications ship less CSS without doing anything: `hello` went from 34.4 KB to 32.1 KB in total.
- A stylesheet section must list every class that can make it necessary. A new widget needs its `@when` line.
- `sopro new` is not usable outside a checkout until a release exists.
- The CI workflow has never run: nothing has been pushed. The Linux installer paths use the published digests but were not executed here.
- Floating-point JSON (`Decoder.Float`, `Encoder.Float`) still costs about 17 KB when used.
