---
type: rule
title: "Every tutor text is translated"
status: active
aliases:
  - i18n
  - translation
code_paths:
  - docs/site/indexer
  - docs/site/static/i18n
  - docs/site/static/search
updated: 2026-12-27
reviewed_sources:
  - "docs/site/static/i18n@ee4be2cce610"
  - "docs/site/static/search@fbd95a34bbea"
verified_at: 2026-12-27
---

# Every tutor text is translated

A text added or changed in the tutor needs its Spanish and Brazilian Portuguese before a release, and the generated files must be up to date.

## Why

The key of a text is a hash of the English text, so any change shows as a text to translate again.

## Where it applies

[[flows/changing-the-tutor]].

## Evidence

- `docs/site/indexer/extract_test.go`, `TestTheFilesAreUpToDate`; it runs with `go test ./...` and so in CI.
