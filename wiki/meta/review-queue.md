---
type: meta
title: "Review queue"
updated: 2026-12-27
---

# Review queue

Source changes waiting for a person or an agent to compare them with the notes that describe them. `sync --apply` maintains the marked sections; anything you write outside the markers is kept.

## Pending

<!-- opm:pending:start -->
Nothing is waiting for review.
<!-- opm:pending:end -->

## Coverage gaps

<!-- opm:coverage:start -->
- `ui/` · 8 source files no note documents · suggested owner: [[domains/component-library]]
- `internal/codecgen/sample/` · 2 source files no note documents · suggested owner: [[rules/heavy-packages-stay-out]]
- `benchmarks/app/` · 1 source files no note documents
- `benchmarks/depth/` · 1 source files no note documents
- `benchmarks/sizes/admin/` · 1 source files no note documents
- `benchmarks/sizes/base/` · 1 source files no note documents
- `benchmarks/sizes/button/` · 1 source files no note documents
- `benchmarks/sizes/client/` · 1 source files no note documents
- `benchmarks/sizes/dialog/` · 1 source files no note documents
- `benchmarks/sizes/display/` · 1 source files no note documents
- `benchmarks/sizes/dropdown/` · 1 source files no note documents
- `benchmarks/sizes/form/` · 1 source files no note documents · suggested owner: [[domains/forms]]
- `benchmarks/sizes/json/` · 1 source files no note documents
- `benchmarks/sizes/layout/` · 1 source files no note documents
- `benchmarks/sizes/list/` · 1 source files no note documents
- `benchmarks/sizes/reactive/` · 1 source files no note documents
- `benchmarks/sizes/router/` · 1 source files no note documents
- `benchmarks/sizes/table/` · 1 source files no note documents
- `benchmarks/sizes/theme/` · 1 source files no note documents
- `benchmarks/sizes/toast/` · 1 source files no note documents
- `benchmarks/widgets/` · 1 source files no note documents
- `internal/browser/` · 1 source files no note documents · suggested owner: [[rules/heavy-packages-stay-out]]
- `internal/codecgen/` · 1 source files no note documents · suggested owner: [[rules/heavy-packages-stay-out]]
- `internal/highlight/` · 1 source files no note documents · suggested owner: [[rules/heavy-packages-stay-out]]
- `internal/static/` · 1 source files no note documents · suggested owner: [[rules/heavy-packages-stay-out]]
<!-- opm:coverage:end -->

## Recently reviewed

<!-- opm:reviewed:start -->
- 2026-12-27 `ui/tree_test.go` `1987551e04a5` · notes updated
- 2026-12-27 `ui/tree_load.go` `18e0eaf64e22` · notes updated · [[domains/component-library]]
- 2026-12-27 `ui/tree.go` `fccf659c70b3` · notes updated · [[domains/component-library]]
- 2026-12-27 `ui/styles/ui.css` `4e6beb97c0ec` · reviewed, behavior unchanged · [[design/tokens]], [[design/typography-and-icons]], [[domains/visual-identity]], [[rules/css-sections-need-markers]], [[rules/visual-work-starts-at-the-design-system]]
- 2026-12-27 `ui/menu_test.go` `bc28c9eb2da3` · notes updated
- 2026-12-27 `ui/menu.go` `03ad7afbe5db` · notes updated · [[domains/component-library]]
- 2026-12-27 `ui/locale.go` `9f187a48c146` · notes updated · [[domains/component-library]]
- 2026-12-27 `tests/browser/scenarios/site.js` `0a81676c442d` · reviewed, behavior unchanged · [[domains/testing]]
- 2026-12-27 `sopro.go` `6cf30f0bd2ec` · reviewed, behavior unchanged · [[flows/release]]
- 2026-12-27 `router/query_test.go` `31f592b1afca` · notes updated · [[domains/application-layer]]
- 2026-12-27 `router/query.go` `eb6135994b1c` · notes updated · [[domains/application-layer]]
- 2026-12-27 `locale/ptbr/ptbr.go` `475d4a3646db` · reviewed, behavior unchanged · [[domains/application-layer]]
- 2026-12-27 `locale/es/es.go` `1ad25a84aa60` · reviewed, behavior unchanged · [[domains/application-layer]]
- 2026-12-27 `docs/site/static/search/pt-BR.json` `9e679d99a21b` · reviewed, behavior unchanged · [[domains/tutor]], [[rules/tutor-texts-are-translated]]
- 2026-12-27 `docs/site/static/search/es.json` `64865b8039f1` · reviewed, behavior unchanged · [[domains/tutor]], [[rules/tutor-texts-are-translated]]
- 2026-12-27 `docs/site/static/search/en.json` `65083754f1f5` · reviewed, behavior unchanged · [[domains/tutor]], [[rules/tutor-texts-are-translated]]
- 2026-12-27 `docs/site/static/i18n/pt-BR.json` `388da8e63ca8` · reviewed, behavior unchanged · [[domains/tutor]], [[flows/changing-the-tutor]], [[rules/tutor-texts-are-translated]]
- 2026-12-27 `docs/site/static/i18n/es.json` `d1ccfba826e4` · reviewed, behavior unchanged · [[domains/tutor]], [[flows/changing-the-tutor]], [[rules/tutor-texts-are-translated]]
- 2026-12-27 `docs/site/pages_tutorial.go` `da6f542ad4c1` · reviewed, behavior unchanged · [[domains/tutor]], [[flows/release]]
- 2026-12-27 `docs/site/pages_learn.go` `dd86f9f9dc8c` · reviewed, behavior unchanged · [[domains/tutor]], [[flows/release]]
- 2026-12-27 `docs/site/pages_concepts.go` `31dc9015e0bb` · reviewed, behavior unchanged · [[domains/tutor]]
- 2026-12-27 `docs/site/comp_navigation.go` `2ad46cbdeed8` · reviewed, behavior unchanged · [[domains/tutor]]
- 2026-12-27 `docs/site/comp_data.go` `9bd99a828d8e` · reviewed, behavior unchanged · [[domains/tutor]]
- 2026-12-27 `docs/site/api_gen.go` `8579171c7614` · reviewed, behavior unchanged · [[domains/tutor]]
- 2026-12-27 `docs/limitations.md` `7ee4d5e32e46` · notes updated · [[decisions/audit-fixes-of-v0-4-1]], [[decisions/open-api-decisions]], [[design/design-system]], [[design/geometry-and-density]], [[domains/component-library]], [[domains/data-grid]], [[flows/release]], [[rules/report-what-did-not-run]], [[rules/visual-work-starts-at-the-design-system]]
- 2026-12-27 `docs/benchmarks/v0.4.md` `0c0c63e5bcca` · reviewed, behavior unchanged · [[flows/release]]
- 2026-12-27 `SOPRO-SPEC.md` `b41f723e610c` · reviewed, behavior unchanged · [[rules/defaults-look-like-a-management-system]]
- 2026-12-27 `README.md` `3b56041d2a7b` · reviewed, behavior unchanged
- 2026-12-27 `CHANGELOG.md` `4225f9603a36` · notes updated · [[decisions/gaps-are-filled-in-v0-4-x]]
- 2026-12-27 `docs/design-system/prompt-claude-qa-04.md` `412a9aadbcb4` · needs no note · [[design/design-system]], [[domains/visual-identity]], [[rules/design-files-are-read-only]], [[rules/english-in-the-repository]] · Kept local, not deleted.
<!-- opm:reviewed:end -->

## Notes

Write remarks about pending reviews here.
