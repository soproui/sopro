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

## TestSmallStack fails for the tutor after a new component

Measured on 2026-12-27 in Chrome, TinyGo, on the tutor (the `reference` application passes):

| Code | 60 KB | 64 KB | 68 KB | 80 KB |
|---|---|---|---|---|
| v0.4.4 | fails | passes | | |
| v0.4.5 | | fails | passes | passes |
| v0.4.5 without the live demo of `LogView` | | passes | | |

- The deepest load seen is `/ui/workspace`. The dispatch function `Component.Mount$invoke` is on the stack once per level of nesting and holds one call site for each linked component type: its frame was 1088 bytes in `docs/adr/0007`, 1952 bytes in v0.4.4 and 1984 with `LogView` linked (`wasm-dis`, functions subtracting from `__stack_pointer`).
- Nothing was found inlined into it. Line mapping of a debug build suggested `ui/overlay.go` was; reading its instructions showed only calls.
- Mounting the log rows after the component is on the page did not help and was taken out.
- The owner chose on 2026-12-27 a stack of 320 KB tested with 80 KB (`docs/adr/0008`).
- An application pays only for the types it links; the tutor links all of them.

## The admin scenario failed once in Safari

On 2026-12-27, in a full matrix, `TestExamples` for `admin` timed out on the drawer in Safari, with TinyGo and with Go. Run three more times alone, it passed every time. The cause is not known.

## Safari runs of the browser tests fail now and then

On 2026-12-27, `TestExamples` for the tutor built with Go failed in Safari three times, each at a different step (the drawer filling the edge, the order of the menu, the splash fading), and one run did not end. Of the other runs of the same code, four passed, as did two of v0.4.4 alternated with them. The cause is not known; Safari is the one installed on the machine, shared with whoever is using it.
