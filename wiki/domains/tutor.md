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
  - "docs/site/catalog.go@311656a66813"
  - "docs/site/indexer@f1bada4c02d6"
  - "docs/site/kit.go@0efeed375c31"
verified_at: 2026-12-28
---

# Tutor

`docs/site` is the documentation, an application written in Sopro, installed as the Sopro Pocket Guide and published at `https://soproui.github.io/sopro/` when a tag is pushed.

## How it is made

- `catalog.go` is the one list of pages: menu, breadcrumbs, order, routes and search come from it, and it is checked when the tutor starts. Old addresses and names such as `/ui/datagrid` lead to the right page.
- `comp_*.go` hold the pages of the components and `pages_*.go` the guides. Since v0.4.6 every component has a page of its own, in the order of `catalog.go` inside its category, so related ones sit side by side.
- A page shows each capability; `TestComponentPagesShowEveryCapability` fails when a member in its API table is in no example. `states.go` holds what the pages of form controls share, and `sections(...)` lets a function return several sections.
- `api_gen.go`, `static/i18n` and `static/search` are written by `docs/site/indexer`; never edit them by hand, apart from merging translations.
- The code beside an example is a string written by hand and can drift from the example.
- The tutor uses solid example panels with a quiet code bar. Box, HBox, VBox and Grid show customer or order information, and the first DataGrid example starts with a selected customer and turns into cards on a phone. Prose lists and virtual rows have distinct styles. On a narrow phone the sidebar miniature stacks its content. Version and install notices have their own space below the app bar. A navigation from the menu starts at the top.
- The second v0.4.6 review adjusted the SplitPane frame, compact Tabs, loading lines, alert hierarchy, menu actions, palette descriptions and Stepper states. The Sidebar example uses a 210px rail and a mobile drawer. The Workspace opens a draft beside Home and marks it when edited. Billing forms show their recipient, ColorPicker paints an order status, MultiSelect starts with two cities and DateTimePicker applies the choice to a summary. Tree selection drives the detail and file count. DataGrid search updates the total. The DataView ledger uses Brazilian currency at display time only, keeping numeric filters and preserving the plain editing examples.

## Facts

- The owner follows the work at `http://127.0.0.1:8082`; keys `sopro-docs-*` in its `localStorage` are theirs. Use another port for tests.
- The Spanish and Portuguese texts were written by a language model and not reviewed by a person.
- Size at v0.4.6: 1,412,928 bytes of a 1500 KB budget in the local build without PWA. In v0.4.7 it is about 1,534,000 and the budget is 1600 KB.
- The tutor installs a service worker, so a browser that saw an older build may keep showing it: verify the build in a fresh test origin and preserve the reader’s settings.

## Related

- [[flows/changing-the-tutor]], [[rules/tutor-texts-are-translated]]
