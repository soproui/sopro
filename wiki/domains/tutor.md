---
type: domain
title: "Tutor"
status: active
aliases:
  - documentation site
  - Pocket Guide
  - docs/site
code_paths:
  - docs/site/catalog.go
  - docs/site/kit.go
  - docs/site/search.go
  - docs/site/tr.go
  - docs/site/pocket.go
  - docs/site/indexer
updated: 2026-12-27
reviewed_sources:
  - "docs/site/catalog.go@062e0862a57c"
verified_at: 2026-12-27
---

# Tutor

`docs/site` is the documentation, an application written in Sopro, installed as the Sopro Pocket Guide and published at `https://soproui.github.io/sopro/` when a tag is pushed.

## How it is made

- `catalog.go` is the one list of pages: menu, breadcrumbs, order, routes and search come from it, and it is checked when the tutor starts. Old addresses and names such as `/ui/datagrid` lead to the right page.
- `comp_*.go` hold the pages of the components and `pages_*.go` the guides.
- `api_gen.go`, `static/i18n` and `static/search` are written by `docs/site/indexer`; never edit them by hand, apart from merging translations.
- The code beside an example is a string written by hand and can drift from the example.

## Facts

- The owner follows the work at `http://127.0.0.1:8082`; keys `sopro-docs-*` in its `localStorage` are theirs. Use another port for tests.
- The Spanish and Portuguese texts were written by a language model and not reviewed by a person.
- Size at v0.4.3: about 1,057 KB of a 1500 KB budget.

## Related

- [[flows/changing-the-tutor]], [[rules/tutor-texts-are-translated]]
