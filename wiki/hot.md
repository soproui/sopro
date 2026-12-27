---
type: meta
title: "Project context"
updated: 2026-12-27
---

# Project context

Sopro UI is a public, MIT, declarative Go framework for WebAssembly, TinyGo first, for **management systems**, not websites. No virtual DOM, no JavaScript libraries. Module `github.com/soproui/sopro`; tutor at `https://soproui.github.io/sopro/`.

**Now:** v0.4.3 is published (`9013d24`, 2026-12-27); CI run 39 and Pages 27 passed. Next in the approved order: [[plans/v0-4-4-tree-menu-and-query|v0.4.4]], then [[plans/v0-4-5-log-viewer-and-example|v0.4.5]]. v0.5 is kept for a large change.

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

- [ ] Safari: `TestHomologation` fails at "a table at 768px" in every run; the cause is not proven.
- [ ] Waiting for the owner: [[decisions/open-api-decisions]].
