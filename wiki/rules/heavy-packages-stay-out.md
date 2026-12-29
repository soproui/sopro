---
type: rule
title: "Heavy packages stay out of the framework"
status: active
aliases:
  - fmt
  - encoding/json
  - strconv
code_paths:
  - internal/num/num.go
  - internal/urlenc/urlenc.go
  - json/decode.go
  - json/encode.go
updated: 2026-12-27
reviewed_sources:
  - "json/decode.go@2b8992de3888"
  - "json/encode.go@254411e1f723"
verified_at: 2026-12-28
---

# Heavy packages stay out of the framework

Packages an application imports do not use `fmt`, `encoding/json`, reflection, `net/url`, the Unicode case tables, `strconv.Atoi` or `strconv.ParseInt`. Use `json`, `internal/num`, `internal/urlenc` and `ui.Fold`. Avoid passing `float64` to JavaScript where an integer does.

## Why

Under TinyGo `encoding/json` alone took a small program from 15 KB to 274 KB compressed; `strconv.Atoi` costs about 12 KB.

## Where it applies

[[domains/application-layer]] and every package of the framework. Tools in `cmd/` and tests are free to use them.

## Evidence

- Measurements in `docs/adr/0004-async-data-json-and-forms.md` and `docs/adr/0005-tooling-css-selection-and-accessibility.md`.
- Enforced by the budgets, not by a test of imports.
