---
type: meta
title: "Troubleshooting"
updated: 2026-12-27
---

# Troubleshooting

Failures met in earlier sessions, with the cause and what worked.

## Program and build

| Symptom | Cause and fix |
|---|---|
| `RuntimeError: unreachable` or `memory access out of bounds`, page left as it was | Stack overflow under TinyGo. Look for a large `Mount` or endless recursion: [[rules/mount-methods-are-not-inlined]] |
| A build ignores a change of Go or CSS | `.tools/sopro` is old: build it again |
| A component has no style in one application | Missing `@when` marker or a class name already taken: [[rules/css-sections-need-markers]] |
| A file such as `pages_windows.go` disappears from the build | Go reads the suffix as an operating system; choose another name |
| An element with `hidden` cannot be shown by CSS | `[hidden] { display: none !important }` is global; use a class |
| An application grew without using the feature | Generic method or closure kept in the binary: [[rules/optional-grid-features-are-functions]] |

## Browser tests

| Symptom | Cause and fix |
|---|---|
| "no result from chrome within 120 s" | Often a syntax error in the scenario, such as a repeated `const`. Join `harness.js` and the scenario and run `node --check` |
| Safari hangs or times out | Screen locked, window covered or many tabs left open. Unlock, keep it in front, close the test tabs |
| Safari `TestHomologation`, "a table at 768px" | Fails in every run since 2026-12-27, also on code that passed before. Guess, not proven: the window is not painted while the machine is in use |
| Safari stops after many navigations | It refuses more than 100 address changes in 30 seconds; the tests pause |
| Focus checks fail in Firefox | Headless Firefox has no focus events; guard with `focusIsReal()` |
| Contrast fails right after a color change | It was read during a transition; wait with `until` |
| "pages wider than 320px" | A fixed two-column grid; use `Columns(1).MD(ui.Columns(2))` |
| It passes on macOS and overflows in CI | Linux has wider letters and a scrollbar that takes room |

## Publishing and the site

| Symptom | Cause and fix |
|---|---|
| The published tutor looks old | The service worker keeps the version until it is accepted. Close every tab or press "Update now"; compare `sopro-revision` in the page |
| `git push` asks for a user name | No HTTPS credentials: push over SSH, [[flows/release]] |
| `git status` says "ahead" after a push | The push went to the address and not to `origin`; check `git ls-remote origin main` |
