---
type: domain
title: "Testing"
status: active
aliases:
  - browser tests
  - Safari
  - matrix
  - testes
code_paths:
  - tests/browser
  - tests/conventions
  - .github/workflows/ci.yml
updated: 2026-12-28
reviewed_sources:
  - ".github/workflows/ci.yml@8446423bae2b"
  - "tests/browser@0e81f0759c56"
  - "tests/conventions@94da8c0b0ebf"
verified_at: 2026-12-31
---

# Testing

Behavior is tested natively on the in-memory DOM; what depends on layout, focus or a browser API is tested in real browsers.

## Commands

| What | Command |
|---|---|
| Native | `go test ./...`, `go vet ./...`, `gofmt -l` on tracked files |
| Builds for the browser | `GOOS=js GOARCH=wasm go build ./...` |
| Sizes and audit | `./scripts/check-budgets.sh` |
| Tutor files | `go run ./docs/site/indexer -check` |
| Browsers | `SOPRO_BROWSERS=chrome,firefox,safari go test -tags browser ./tests/browser -count=1 -timeout 3000s -v` |
| Narrow run | add `SOPRO_COMPILERS=tinygo`, `SOPRO_EXAMPLES=site` or `-run TestExamples` |

The full matrix in three browsers took about 13 minutes on 2026-12-27. One process for each browser, at the same time, is faster: compile once with `go test -c` and run it with `SOPRO_BROWSERS` set to each. The CI job runs them one after the other and has 50 minutes; at 30 it was canceled during Firefox.

## Tests with a purpose of their own

- `TestPlatform`: events of a server, the content of a file, a cookie and a copy, on `tests/browser/platform`, an application made only for it.
- `TestForms`: the focus, Escape, what is over what and the docked drawer, on `tests/browser/forms`. Events that it sends to the application go to `document.documentElement`, which is `dom.Root()`.
- `TestDisplay`: cards, lists and small parts at 1100, 900 and 360px, on `tests/browser/display`.
- `TestShell`: the sidebar under the pointer, the bottom navigation, the line of the app bar, rows, the log read whole and the pages of a `Combobox`, on `tests/browser/shell`.
- `TestPanels`: what stays in reach and what does not move, on `tests/browser/panels`: a form in a dialog while its messages come and go, a list over the buttons of a dialog, a sticky drawer with a message beside it, the cards of a grid.
- `TestDevRemovesTheWorker`: a build with a service worker and then `sopro dev` at the same address. The worker that leaves loads the page of the scenario again too, so the scenario keeps in the session where it was.
- `TestSmallStack`: the reference application with 80 KB of stack, a quarter of the build; the tutor with 112 KB since v0.4.6. `TestHomologation`: every tutor page at 320px. `TestTouch`: a coarse pointer in Chrome.
- The `console` example has its own scenario and a budget of 500 KB in `scripts/check-budgets.sh`.
- The dispatch frame grows with each component type the tutor links, so `TestSmallStack` can fail after a new component: [[troubleshooting]].
- `hardening_test.go` in several packages: the defects of the audit of v0.4.0.
- The tutor scenario checks that navigation starts at the top and translated properties retain their field IDs. Homologation checks a stacked sidebar preview and a single pager row at 320px. The PWA scenario checks that the invitation sits above the content without covering it.
- `tests/conventions/variants_test.go` checks that `ui.css` has a rule for each state of each widget that takes a `Variant`; the panels scenario checks the buttons in both schemes, contrast included.

## Traps

- The fake DOM treats an element that left the page as still focused, and lays nothing out. A test of focus also asks if the page contains the element, and what depends on the browser goes to a browser scenario.
- `TestPWA` builds the tutor more than once: a change of CSS between the builds makes it fail. Two runs of Safari at the same time make both end with no result.
- In `TestPWA` the scenario may start listening after the worker has answered, when all comes from the cache; it reads what the page shows instead.
- `sopro` carries the styles of the packages inside it: after a change of CSS, build the command again and restart `sopro dev`, or the page has the new Go with the old styles.
- An example added to a page of the tutor can break the tutor scenario when it counts what is on the page: look for the first one, not for all.
- Do not edit Go, CSS, JavaScript or tests while a browser run is going on.
- Safari needs the screen unlocked and its window painted; see [[troubleshooting]].
- A failure that repeats is a failure. One that passes when repeated has so far been timing, mostly in Safari; say so in the report.

## Evidence

- Last full run before v0.4.3: Chrome and Firefox passed. In Safari `TestHomologation` failed ("a table at 768px") and `TestBoot` failed once and passed three times when repeated.
- The v0.4.6 Chrome scenarios measure the first examples against the design boards. Homologation checks line heights, sizes, filtering and mobile drawer navigation. The site scenario checks draft changes, color contrast and numeric ordering of formatted reais. The touch scenario checks all 65 time choices at 44px minimum.
