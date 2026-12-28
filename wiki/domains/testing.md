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
updated: 2026-12-27
reviewed_sources:
  - "tests/browser@8e990b91e998"
verified_at: 2026-12-27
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

The full matrix in three browsers took about 13 minutes on 2026-12-27.

## Tests with a purpose of their own

- `TestSmallStack`: the reference application with 80 KB of stack, a quarter of the build; the tutor with 112 KB since v0.4.6. `TestHomologation`: every tutor page at 320px. `TestTouch`: a coarse pointer in Chrome.
- The `console` example has its own scenario and a budget of 500 KB in `scripts/check-budgets.sh`.
- The dispatch frame grows with each component type the tutor links, so `TestSmallStack` can fail after a new component: [[troubleshooting]].
- `hardening_test.go` in several packages: the defects of the audit of v0.4.0.
- The tutor scenario checks that navigation starts at the top and translated properties retain their field IDs. Homologation checks a stacked sidebar preview and a single pager row at 320px. The PWA scenario checks that the invitation sits above the content without covering it.

## Traps

- Do not edit Go, CSS, JavaScript or tests while a browser run is going on.
- Safari needs the screen unlocked and its window painted; see [[troubleshooting]].
- A failure that repeats is a failure. One that passes when repeated has so far been timing, mostly in Safari; say so in the report.

## Evidence

- Last full run before v0.4.3: Chrome and Firefox passed. In Safari `TestHomologation` failed ("a table at 768px") and `TestBoot` failed once and passed three times when repeated.
- The v0.4.6 Chrome scenarios measure the first examples against the design boards. Homologation checks line heights, sizes, filtering and mobile drawer navigation. The site scenario checks draft changes, color contrast and numeric ordering of formatted reais. The touch scenario checks all 65 time choices at 44px minimum.
