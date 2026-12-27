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
- 2026-12-27 `ui/styles/ui.css` `b83ccf19eb62` · reviewed, behavior unchanged · [[design/tokens]], [[design/typography-and-icons]], [[domains/visual-identity]], [[rules/css-sections-need-markers]], [[rules/visual-work-starts-at-the-design-system]]
- 2026-12-27 `ui/log_test.go` `de1dd58dbb9d` · notes updated
- 2026-12-27 `ui/log.go` `20ee35253c80` · notes updated · [[domains/component-library]], [[plans/v0-4-5-log-viewer-and-example]]
- 2026-12-27 `tests/browser/scenarios/console.js` `f53957593115` · notes updated · [[domains/testing]]
- 2026-12-27 `examples/console/server.go` `20f21c58400c` · notes updated · [[plans/v0-4-5-log-viewer-and-example]], [[rules/project-stays-independent]]
- 2026-12-27 `examples/console/main.go` `f424ec59b726` · notes updated · [[plans/v0-4-5-log-viewer-and-example]], [[rules/project-stays-independent]]
- 2026-12-27 `examples/console/files.go` `391a8d04cad6` · notes updated · [[plans/v0-4-5-log-viewer-and-example]], [[rules/project-stays-independent]]
- 2026-12-27 `examples/console/directory.go` `bd5e465af1b1` · notes updated · [[plans/v0-4-5-log-viewer-and-example]], [[rules/project-stays-independent]]
- 2026-12-27 `examples/console/data.go` `e26962957096` · notes updated · [[plans/v0-4-5-log-viewer-and-example]], [[rules/project-stays-independent]]
- 2026-12-27 `examples/console/dashboard.go` `55c9afd6153f` · notes updated · [[plans/v0-4-5-log-viewer-and-example]], [[rules/project-stays-independent]]
- 2026-12-27 `examples/console/console.css` `f4f57e857116` · notes updated · [[plans/v0-4-5-log-viewer-and-example]], [[rules/project-stays-independent]]
- 2026-12-27 `docs/limitations.md` `3b96a6aceaaf` · notes updated · [[decisions/audit-fixes-of-v0-4-1]], [[decisions/open-api-decisions]], [[design/design-system]], [[design/geometry-and-density]], [[domains/component-library]], [[domains/data-grid]], [[flows/release]], [[plans/v0-4-5-log-viewer-and-example]], [[rules/report-what-did-not-run]], [[rules/visual-work-starts-at-the-design-system]]
- 2026-12-27 `docs/adr/0008-the-callback-stack-is-320-kb.md` `0e1e7aa2dc78` · notes updated · [[decisions/architecture-decision-records]]
- 2026-12-27 `CHANGELOG.md` `d2e698406468` · reviewed, behavior unchanged · [[decisions/gaps-are-filled-in-v0-4-x]]
- 2026-12-27 `tests/browser/browser_test.go` `7fdb4b6cbec3` · notes updated · [[domains/testing]]
- 2026-12-27 `docs/limitations.md` `883003722285` · notes updated · [[decisions/audit-fixes-of-v0-4-1]], [[decisions/open-api-decisions]], [[design/design-system]], [[design/geometry-and-density]], [[domains/component-library]], [[domains/data-grid]], [[flows/release]], [[plans/v0-4-5-log-viewer-and-example]], [[rules/report-what-did-not-run]], [[rules/visual-work-starts-at-the-design-system]]
- 2026-12-27 `docs/execution-model.md` `d485b9f49807` · notes updated · [[domains/reactive-engine]], [[flows/a-change-reaches-the-page]]
- 2026-12-27 `docs/adr/0008-the-callback-stack-is-320-kb.md` `d1c6114e4cf8` · notes updated · [[decisions/architecture-decision-records]]
- 2026-12-27 `cmd/sopro/build.go` `dfe94a0f1114` · notes updated · [[domains/build-and-cli]], [[flows/building-an-application]], [[rules/never-undo-with-git]]
- 2026-12-27 `CHANGELOG.md` `08f8c243557b` · reviewed, behavior unchanged · [[decisions/gaps-are-filled-in-v0-4-x]]
- 2026-12-27 `ui/styles/ui.css` `6c38b9c7387b` · reviewed, behavior unchanged · [[design/tokens]], [[design/typography-and-icons]], [[domains/visual-identity]], [[rules/css-sections-need-markers]], [[rules/visual-work-starts-at-the-design-system]]
- 2026-12-27 `ui/log_test.go` `460368a8b347` · notes updated
- 2026-12-27 `ui/log.go` `9a87147678db` · notes updated · [[domains/component-library]], [[plans/v0-4-5-log-viewer-and-example]]
- 2026-12-27 `ui/locale.go` `5906cac4bbed` · notes updated · [[domains/component-library]]
- 2026-12-27 `tests/browser/scenarios/console.js` `35599cb67582` · notes updated · [[domains/testing]]
- 2026-12-27 `tests/browser/browser_test.go` `9f0eff51f9f8` · notes updated · [[domains/testing]]
- 2026-12-27 `sopro.go` `d043c0f899f2` · reviewed, behavior unchanged · [[flows/release]]
- 2026-12-27 `scripts/check-budgets.sh` `0b7b8dd437df` · notes updated · [[domains/build-and-cli]], [[domains/testing]], [[rules/applications-pay-only-for-what-they-use]]
- 2026-12-27 `locale/ptbr/ptbr.go` `8a3f47ea6138` · reviewed, behavior unchanged · [[domains/application-layer]]
- 2026-12-27 `locale/es/es.go` `8dd6a1563886` · reviewed, behavior unchanged · [[domains/application-layer]]
<!-- opm:reviewed:end -->

## Notes

Write remarks about pending reviews here.
