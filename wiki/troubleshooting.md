---
type: meta
title: "Troubleshooting"
updated: 2026-12-31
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
| A test that starts a command never ends when run in the background | A shell makes its background processes ignore an interrupt, and what they start inherits it. Use `Process.Kill`, not `os.Interrupt` |
| "no result from chrome within 120 s" | Often a syntax error in the scenario, such as a repeated `const`. Join `harness.js` and the scenario and run `node --check` |
| Safari hangs or times out | Screen locked, window covered or many tabs left open. Unlock, keep it in front, close the test tabs |
| Safari `TestHomologation`, "a table at 768px"; a drawer that stays outside the page; a sidebar that does not collapse; "no result" | The window is covered by the one in use. Measured on 2026-12-28: 72 frames a second in sight and 0 when covered. Leave the machine alone while Safari runs; the failure now says when the window was covered |
| Safari `TestHomologation`, "a table at 768px", with the window in sight | Fixed in the test in v0.4.7. When scroll bars are always shown (a mouse is connected), Safari leaves the bar, 17px, out of the width a media query sees, so every breakpoint, in CSS and in Go, comes 17px later than `innerWidth` tells. Seen on a page without Sopro. The scenario measures the bar and adds it to the frame |
| Safari `TestPWA`, "kept whole, as the page says" | Fixed in v0.4.7. In Safari `serviceWorker.register` at times never settles, and the page spoke to its worker only after it. Now it speaks at once (`bridge/bridge.js`) |
| Safari `TestPWA`, "the scenario did not end within 110 s" | `await reg.update()` never settled after the scenario removed a page that was still registering its worker. It waits a second before removing one; 8 runs of 8 passed |
| A new build in the same directory is not seen by the browser | Two builds written in the same second have the same `Last-Modified`, and a server that compares only that answers 304. Embedded files served by `serve.FS` use the content and are not affected |
| Safari closes a dialog that was opened right after an Escape made by a script | Safari answers to that Escape too, and later: its `cancel` reaches the dialog of the next opening. Do not send a synthetic Escape before opening a dialog again |
| A synthetic scenario does not show a lost click or a wheel that changes a number | Events made by a script have no default action. The scenario checks what the browser is told (`defaultPrevented`, `readOnly`); the rest needs a real mouse through the protocol of the browser |
| Safari fails where a wide page is expected, or never becomes a table at 768px | The tabs went to the window that was open, narrow or behind another. Since v0.4.7 each run opens a window of its own (`internal/browser`), which needs the permission to control Safari |
| Safari stops after many navigations | It refuses more than 100 address changes in 30 seconds; the tests pause |
| Focus checks fail in Firefox | Headless Firefox has no focus events; guard with `focusIsReal()` |
| Contrast fails right after a color change | It was read during a transition; wait with `until` |
| "pages wider than 320px" | A fixed two-column grid; use `Columns(1).MD(ui.Columns(2))` |
| It passes on macOS and overflows in CI | Linux has wider letters and a scrollbar that takes room |

- In the tutor a language change must preserve the controls, their IDs and the values already typed. Rebuilding a playground field with core.Switch gives it a fresh ID and fails the site scenario even if its signal survives. Update the label text in place.

## Publishing and the site

| Symptom | Cause and fix |
|---|---|
| The published tutor looks old | The service worker keeps the version until it is accepted. Close every tab or press "Update now"; compare `sopro-revision` in the page |
| `git push` asks for a user name | No HTTPS credentials: push over SSH, [[flows/release]] |
| `git status` says "ahead" after a push | The push went to the address and not to `origin`; check `git ls-remote origin main` |

- A long translated offline status can overflow a narrow page after the service worker becomes ready. Check the installed state as well as the first load. The status can wrap inside the platform demonstration.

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
- In v0.4.6 the tutor overflowed 80 KB again, on opening `Tree` with a click, and the owner chose to test it with 112 KB (ADR 0008, amendment). In Safari a run at 112 KB once skipped pages without any error and passed twice after: not explained.
- An application pays only for the types it links; the tutor links all of them.

## The admin scenario failed once in Safari

On 2026-12-27, in a full matrix, `TestExamples` for `admin` timed out on the drawer in Safari, with TinyGo and with Go. Run three more times alone, it passed every time. The cause is not known.

## Safari runs of the browser tests fail now and then

On 2026-12-27, `TestExamples` for the tutor built with Go failed in Safari three times, each at a different step (the drawer filling the edge, the order of the menu, the splash fading), and one run did not end. Of the other runs of the same code, four passed, as did two of v0.4.4 alternated with them. The cause is not known; Safari is the one installed on the machine, shared with whoever is using it.

## Project memory

- If brief or check raises TypeError in validate.drift at startswith, the local toolkit reuses the wiki prefix variable for a Boolean path check. Keep the two variables separate in a disposable toolkit copy. Run validation with that copy against the original project.
