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
- 2026-12-27 `tests/browser/scenarios/homolog.js` `d185d9c0cfb7` · reviewed, behavior unchanged · [[domains/testing]]
- 2026-12-27 `docs/benchmarks/v0.4.md` `692b54b65709` · reviewed, behavior unchanged · [[flows/release]], [[plans/v0-4-5-log-viewer-and-example]]
- 2026-12-27 `CHANGELOG.md` `d5dcca9fb010` · reviewed, behavior unchanged · [[decisions/gaps-are-filled-in-v0-4-x]]
- 2026-12-27 `ui/styles/ui.css` `ab7913fd6fd4` · notes updated · [[design/tokens]], [[design/typography-and-icons]], [[domains/visual-identity]], [[rules/css-sections-need-markers]], [[rules/visual-work-starts-at-the-design-system]] · Compared the 22 examples, styles, generated tutor data and regression scenarios with the design, tutor, admin kit and testing notes.
- 2026-12-27 `ui/admin/styles/admin.css` `587579b29db9` · notes updated · [[design/geometry-and-density]], [[domains/admin-kit]], [[rules/css-sections-need-markers]], [[rules/visual-work-starts-at-the-design-system]] · Compared the 22 examples, styles, generated tutor data and regression scenarios with the design, tutor, admin kit and testing notes.
- 2026-12-27 `tests/browser/scenarios/touchsite.js` `e32b1437bce4` · notes updated · [[domains/testing]] · Compared the 22 examples, styles, generated tutor data and regression scenarios with the design, tutor, admin kit and testing notes.
- 2026-12-27 `tests/browser/scenarios/site.js` `9dd85c0fe3a1` · notes updated · [[domains/testing]] · Compared the 22 examples, styles, generated tutor data and regression scenarios with the design, tutor, admin kit and testing notes.
- 2026-12-27 `tests/browser/scenarios/homolog.js` `172b007034dc` · notes updated · [[domains/testing]] · Compared the 22 examples, styles, generated tutor data and regression scenarios with the design, tutor, admin kit and testing notes.
- 2026-12-27 `docs/site/static/search/pt-BR.json` `eb087fd577aa` · notes updated · [[domains/tutor]], [[rules/tutor-texts-are-translated]] · Compared the 22 examples, styles, generated tutor data and regression scenarios with the design, tutor, admin kit and testing notes.
- 2026-12-27 `docs/site/static/search/es.json` `85cae85c0a14` · notes updated · [[domains/tutor]], [[rules/tutor-texts-are-translated]] · Compared the 22 examples, styles, generated tutor data and regression scenarios with the design, tutor, admin kit and testing notes.
- 2026-12-27 `docs/site/static/search/en.json` `37dff6aeaff6` · notes updated · [[domains/tutor]], [[rules/tutor-texts-are-translated]] · Compared the 22 examples, styles, generated tutor data and regression scenarios with the design, tutor, admin kit and testing notes.
- 2026-12-27 `docs/site/static/i18n/pt-BR.json` `45ab3485295d` · notes updated · [[domains/tutor]], [[flows/changing-the-tutor]], [[rules/tutor-texts-are-translated]] · Compared the 22 examples, styles, generated tutor data and regression scenarios with the design, tutor, admin kit and testing notes.
- 2026-12-27 `docs/site/static/i18n/es.json` `2ea5fd0cbf07` · notes updated · [[domains/tutor]], [[flows/changing-the-tutor]], [[rules/tutor-texts-are-translated]] · Compared the 22 examples, styles, generated tutor data and regression scenarios with the design, tutor, admin kit and testing notes.
- 2026-12-27 `docs/site/site.css` `f0952bc68790` · notes updated · [[domains/tutor]] · Compared the 22 examples, styles, generated tutor data and regression scenarios with the design, tutor, admin kit and testing notes.
- 2026-12-27 `docs/site/pages_workspace.go` `dd97deb85f01` · notes updated · [[domains/tutor]] · Compared the 22 examples, styles, generated tutor data and regression scenarios with the design, tutor, admin kit and testing notes.
- 2026-12-27 `docs/site/pages_dataview.go` `d9852ec9bb5e` · notes updated · [[domains/tutor]] · Compared the 22 examples, styles, generated tutor data and regression scenarios with the design, tutor, admin kit and testing notes.
- 2026-12-27 `docs/site/pages_color.go` `5c30b3b6c1ee` · notes updated · [[domains/tutor]] · Compared the 22 examples, styles, generated tutor data and regression scenarios with the design, tutor, admin kit and testing notes.
- 2026-12-27 `docs/site/comp_selection.go` `40f460d10baf` · notes updated · [[domains/tutor]] · Compared the 22 examples, styles, generated tutor data and regression scenarios with the design, tutor, admin kit and testing notes.
- 2026-12-27 `docs/site/comp_new_navigation.go` `6dba5d56442c` · notes updated · [[domains/tutor]] · Compared the 22 examples, styles, generated tutor data and regression scenarios with the design, tutor, admin kit and testing notes.
- 2026-12-27 `docs/site/comp_new_forms.go` `740d7cefbd19` · notes updated · [[domains/tutor]] · Compared the 22 examples, styles, generated tutor data and regression scenarios with the design, tutor, admin kit and testing notes.
- 2026-12-27 `docs/site/comp_navigation.go` `9b9f9ba24d50` · notes updated · [[domains/tutor]] · Compared the 22 examples, styles, generated tutor data and regression scenarios with the design, tutor, admin kit and testing notes.
- 2026-12-27 `docs/site/comp_forms.go` `00e779f5f2d4` · notes updated · [[domains/tutor]] · Compared the 22 examples, styles, generated tutor data and regression scenarios with the design, tutor, admin kit and testing notes.
- 2026-12-27 `docs/site/comp_display.go` `a168827d6411` · notes updated · [[domains/tutor]] · Compared the 22 examples, styles, generated tutor data and regression scenarios with the design, tutor, admin kit and testing notes.
- 2026-12-27 `docs/site/comp_dates.go` `9d931e5a618c` · notes updated · [[domains/tutor]] · Compared the 22 examples, styles, generated tutor data and regression scenarios with the design, tutor, admin kit and testing notes.
- 2026-12-27 `docs/site/comp_data.go` `c3cc8bfb1cc2` · notes updated · [[domains/tutor]] · Compared the 22 examples, styles, generated tutor data and regression scenarios with the design, tutor, admin kit and testing notes.
- 2026-12-27 `docs/site/comp_admin.go` `ab1befe700f0` · notes updated · [[domains/tutor]] · Compared the 22 examples, styles, generated tutor data and regression scenarios with the design, tutor, admin kit and testing notes.
- 2026-12-27 `ui/styles/ui.css` `0f28508cc550` · notes updated · [[design/tokens]], [[design/typography-and-icons]], [[domains/visual-identity]], [[rules/css-sections-need-markers]], [[rules/visual-work-starts-at-the-design-system]] · Reviewed the shared styling, examples, translated playground controls, generated catalogs, search and browser checks against the design and tutor notes.
- 2026-12-27 `tests/browser/scenarios/site.js` `4f9e3f48dcbe` · notes updated · [[domains/testing]] · Reviewed the shared styling, examples, translated playground controls, generated catalogs, search and browser checks against the design and tutor notes.
- 2026-12-27 `tests/browser/scenarios/pwa.js` `4d537ec2fb6b` · notes updated · [[domains/testing]] · Reviewed the shared styling, examples, translated playground controls, generated catalogs, search and browser checks against the design and tutor notes.
- 2026-12-27 `tests/browser/scenarios/homolog.js` `ef489b8df049` · notes updated · [[domains/testing]] · Reviewed the shared styling, examples, translated playground controls, generated catalogs, search and browser checks against the design and tutor notes.
<!-- opm:reviewed:end -->

## Notes

Write remarks about pending reviews here.
