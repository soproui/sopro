---
type: flow
title: "Changing the tutor"
status: active
aliases:
  - indexer
  - translate the tutor
code_paths:
  - docs/site/catalog.go
  - docs/site/indexer
  - docs/site/static/i18n
updated: 2026-12-27
reviewed_sources:
  - "docs/site/catalog.go@062e0862a57c"
  - "docs/site/static/i18n@9212782eed0a"
verified_at: 2026-12-27
---

# Changing the tutor

From a new text or page in the tutor to files that pass the tests.

## Diagram

```mermaid
flowchart TD
    A([Edit a page in docs/site]) --> B{Is it a new page?}
    B -->|yes| C[Add its entry to the catalog]
    B -->|no| D[Run the indexer]
    C --> D
    D --> E{Are texts missing in a language?}
    E -->|yes| F[Translate and merge them]
    F --> D
    E -->|no| G[Check that the files are up to date]
    G --> H[Rebuild the command line and the tutor]
    H --> I{Is any page wider than 320px?}
    I -->|yes| A
    I -->|no| J([Ready for the full matrix])
```

## Steps

1. Write the English in Go; use `Columns(1).MD(ui.Columns(2))` rather than a fixed two-column grid.
2. `go run ./docs/site/indexer` writes the API tables, catalogs and search.
3. `-missing es` and `-missing pt-BR` print what lacks a translation; `-merge es file.json` puts it in.
4. `-check` must pass: [[rules/tutor-texts-are-translated]].
5. Run `TestHomologation` and the site scenario: [[domains/testing]].

A new package with components is added to `apiPackages` in `docs/site/indexer/api.go`.

## Evidence

- Code: `docs/site/catalog.go`, `docs/site/indexer`. Test: `docs/site/indexer/extract_test.go`.
