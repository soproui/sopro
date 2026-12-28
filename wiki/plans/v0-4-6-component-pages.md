---
type: plan
title: "v0.4.6: one complete page per component"
status: done
aliases:
  - component pages
  - catalog of capabilities
phase: done
updated: 2026-12-27
---

# v0.4.6: one complete page per component

Asked by the owner on 2026-12-27. A documentation release: every component gets a dedicated page that shows all it can do, with a live example and its code for each capability. The owner then audits the visual identity on those pages, and only after that new components and features are taken up.

## Measured before starting (2026-12-27)

- 76 component pages in the catalog of the tutor, 19 calls of the playground.
- 64 component types with 313 exported methods; 70 are not called in any page that builds the type (a count by name, so a lower bound of what is missing). Options given as struct fields were not counted.

## Approved by the owner on 2026-12-27

- One model for every page: basic use, one section per capability, states (disabled, error, empty, loading, selected), what can be put inside it, API, keyboard, related.
- A test that fails when an exported method of a component has no example on its page.
- No pilot: the owner asked for the whole of it. Each component has its own page, related ones together in the menu, with playgrounds where capabilities can be turned on and off. Translated in this version. The budget of the tutor may rise. See [[decisions/no-new-components-until-v0-6]].
- The original scope covered documentation and the touch width of a compact step of `Stepper`. The visual audit extended that scope as recorded below.
- Approved on 2026-12-27: `TestSmallStack` runs the tutor with 112 KB instead of 80 KB (ADR 0008, amendment).
- Later amendment after the visual audit: shared component styling and the tutor examples are now in scope. See [[decisions/design-direction]] and [[domains/visual-identity]].

## How it is built

- `docs/site/indexer/coverage_test.go` (`TestComponentPagesShowEveryCapability`) is the definition of done: every member in the table of a page is called in an example of that page. It reads the tables, so a method left out of a table is not checked.
- `docs/site/states.go` holds what form controls share on their pages: knobs for label, help, required and disabled, and the examples of the states.
- A function may return several sections with `sections(...)`; the indexer anchors each.
- The seven date pages were written first, as the model.

## Checks on 2026-12-27

- Coverage, accessibility of the component pages at 1000px (Chrome) and no sideways scroll at 1000px and 320px passed.
- Browser matrix: Safari `TestHomologation` still fails at "a table at 768px". `reference-go-safari` and the tutor at 112 KB in Safari each failed once in the whole run and passed twice alone; the cause is not known.
- Not checked: the behaviour of each new example by hand, and a second reading of the translations.
- After the visual changes the Chrome TinyGo site scenario passed on 126 pages with 254 accessibility runs. Homologation, coarse pointer, PWA and small stack passed in Chrome. The tutor transfer was 1,411,659 bytes. Other browsers and physical devices were not retested in this round. Example data and code can still be in English.
- Second follow-up on five measured differences and seventeen partial examples. The 22 pages were inspected in wide and narrow windows. Chrome passed the site and homologation scenarios with Go and TinyGo and the coarse pointer scenario with TinyGo. The final drawer close behavior was checked by homologation and by selecting Dashboard on the narrow page. The final local build without PWA passed the output audit and measured 1,412,928 bytes. Safari, Firefox, physical devices and a full dark theme review were outside this pass. See [[domains/tutor]] and [[domains/visual-identity]].

- Before the release, the whole matrix on the final tree: all passed but `TestHomologation` in Safari ("a table at 768px", known) and in Firefox, where a check of the sidebar example failed by a fraction of a pixel; it passed in Chrome and Firefox with 1px of tolerance.

## Gaps found for the audit

- There is no `List` component: DataView, VirtualList, RemoteView and Table are the closest.
- `YearPicker` has no `Locale`.

## Related

- [[domains/tutor]], [[flows/changing-the-tutor]], [[rules/tutor-texts-are-translated]]
- [[design/design-system]]
- [[plans/v0-5-candidates]]
