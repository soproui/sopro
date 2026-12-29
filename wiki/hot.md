---
type: meta
title: "Project context"
updated: 2026-12-28
---

# Project context

Sopro UI is a public, MIT, declarative Go framework for WebAssembly, TinyGo first, for **management systems**, not websites. No virtual DOM, no JavaScript libraries. Module `github.com/soproui/sopro`; tutor at `https://soproui.github.io/sopro/`.

**Now:** v0.4.6 is published (tag `v0.4.6`, 2026-12-27): a page per component and the shared styles aligned with the design boards. Next: the owner audits the pages; findings join [[plans/v0-4-6-gaps]]. No new components until v0.6, except six in v0.4.7 ([[decisions/no-new-components-until-v0-6]]). v0.5 is kept for a large change.

## Must not break

- [[rules/publish-only-when-authorized]]: each version needs its own yes.
- [[rules/commits-show-only-the-author]]: no co-author or tool attribution lines.
- [[rules/project-stays-independent]]: no company, client or private product is named.
- [[rules/design-files-are-read-only]]; stage by explicit path, never `git add -A`.
- [[rules/never-undo-with-git]]: no checkout, reset or stash over uncommitted work.
- [[rules/applications-pay-only-for-what-they-use]]: budgets of applications are not raised.
- [[rules/english-in-the-repository]]; the chat is in Portuguese.
- [[rules/report-what-did-not-run]].
- [[rules/memory-is-part-of-the-task]]; the wiki is public, write nothing private in it.

## Navigation

- Anything visual starts at [[design/design-system|the design system]]: [[rules/visual-work-starts-at-the-design-system|rule]].
- [[index|Knowledge map]], [[current-state|Current state]], [[troubleshooting|Troubleshooting]], [[log|History]]

## Active threads

- [ ] v0.4.7 is in progress, the five stages and the second round (items 79 to 120) are built and on `main`; the Safari run and the use by the real application come before the release: [[plans/v0-4-7-gaps-of-a-real-application]].
- [ ] Safari: run the whole matrix with the machine left alone. A covered window is not painted and fails several scenarios, "a table at 768px" among them: [[troubleshooting]].
- [ ] Waiting for the owner: [[decisions/open-api-decisions]].
