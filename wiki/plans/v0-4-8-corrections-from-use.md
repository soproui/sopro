---
type: plan
title: "v0.4.8: corrections from use"
status: done
aliases:
  - v0.4.8
  - corrections from use
phase: done
updated: 2026-12-31
code_paths:
  - bridge/bridge.js
  - ui/inputs.go
  - ui/formdialog.go
  - ui/source.go
reviewed_sources:
  - "bridge/bridge.js@46217a9ada87"
  - "ui/formdialog.go@6e4d5441402a"
  - "ui/inputs.go@9967236e58cf"
  - "ui/source.go@908307b9a605"
verified_at: 2026-12-31
---

# v0.4.8: corrections from use

Four defects and one new component, asked for by the owner on 2026-12-31 after using a real application built with v0.4.7. The owner left the number of the version open and asked for it to be built at once. The owner authorized the release the same day.

| Item | Cause | Correction |
|---|---|---|
| The wheel changes a `NumberInput` | Chrome steps a number that has the focus and a listener for the wheel | The control is read-only for the moment in which the browser decides; the page scrolls |
| A button of a form loses the first click | The press moves the focus, the message of the field comes or goes, the button moves, and the release is elsewhere | `steady` (`ui/formdialog.go`): the press does not move the focus. The button that sends takes it when released, so the field is left before the click |
| The list of a `Combobox` covers the field above | It went up as soon as it did not fit whole under the control | Under the control and shorter; the dialog scrolls to make room; up only without room, above the label |
| `pwa.Update` says nothing | A page loaded again while the version arrives gets no `updatefound` | The bridge also follows the worker that is already installing |
| `ui.SourceView` | New | A read-only text control, so the keyboard moves in it and Ctrl+A selects only it |

Found on the way: the button that sends, and `SubmitButton` in a page, lost the click for the same reason; a `FormDialog` closed with a field in focus opened again with the message of that field.

## Kept out

Line numbers and colors of the syntax in `SourceView`.

## Checks

- Native: `ui/v048_test.go`. In a browser: the scenarios `panels` and `pwa`. With the bridge of v0.4.7 both fail where they should.
- With a real mouse, wheel and keyboard, in Chrome and Firefox without a window, by a driver that is not in the repository.
- On 2026-12-31: native tests, budgets and the whole matrix of Chrome and Firefox with both compilers passed.
- Safari, same day: every scenario passed, two of them on a second run. `reference` built with TinyGo gave no answer once, with the window closed by accident during the run, and passed alone. `panels` failed because of the scenario: see [[troubleshooting]]. The real mouse and wheel were not tried there.

## Related

- [[plans/v0-4-7-gaps-of-a-real-application]], [[decisions/no-new-components-until-v0-6]], [[domains/forms]], [[domains/application-layer]]
