---
type: domain
title: "Forms"
status: active
aliases:
  - Form
  - Field
  - validation
  - validação
code_paths:
  - ui/form.go
  - ui/formengine.go
  - ui/inputs.go
  - ui/formdialog.go
  - ui/mask.go
  - ui/combobox.go
  - locale/ptbr/masks.go
updated: 2026-12-31
reviewed_sources:
  - "ui/combobox.go@59e4fd02ee18"
  - "ui/form.go@ed191686937a"
  - "ui/formdialog.go@6e4d5441402a"
  - "ui/inputs.go@9967236e58cf"
verified_at: 2026-12-31
---

# Forms

State lives outside the tree: `ui.NewForm()` and `ui.NewField(form, name, initial, validators...)`; `ui.Input(field)` and the other controls only draw it.

## How it works

- A validator is `func(T) string` that returns a message or nothing. Messages show after the user leaves a field or submits.
- `CheckAsync` asks a server; submitting waits for it. `Rule` compares fields. `FieldList` holds rows of fields.
- `Form.Submit(send)` validates, focuses the first invalid control, ignores a second submission in flight and gives `send` a `done(err)`.
- An error with `FieldErrors()` puts each message on its field, so `ui` does not import `client`.
- Masks are in `ui/mask.go`; the Brazilian ones in `locale/ptbr/masks.go`.
- `FormDialog` (v0.4.7) is a form in a dialog; `LabelOf`, `PlaceholderOf`, `HideLabel`, `Autofocus` and `OnEnter` are of every text field, `OptionsOf` of every choice.
- `ConfirmDialog` and `FormDialog` share `LabelsOf`, `Variant`, `Disabled` and `CloseLabel`. `ui.ErrKeepOpen` has an empty text: the dialog stays, without a message.
- `errorLine` (`ui/inputs.go`) is the message of every field. Once shown it has the class `was-shown`, and in a dialog the stylesheet keeps its room; a `FormDialog` hangs from the top. So nothing moves while the user corrects a field.
- The list of a `Combobox` is placed by `soproAnchor` with `data-fit`: in a dialog its floor is the footer. It opens under the control, shorter if it must; with room for less than 120px the body of the dialog scrolls once to make some; only then it goes up, above the label of the field. It keeps its side while its options change.

- `steady` (`ui/formdialog.go`) keeps the focus in the field while a button of a form is pressed: the message would move the button, and there would be no click. It is on the buttons of `FormDialog`, on the X of `Dialog` and `Drawer`, and on `SubmitButton`; a `Button` with `type=submit` written by hand does not have it.
- `FormDialog` resets its form after the effect that takes the content away, not before: the field in focus is left when it goes, and its message would wait for the next opening.

## Traps

- A number control that has the focus changes with the wheel in Chrome. `NumberInput` is read-only for that moment; canceling the event would hold the page.

- `Form.SetError` looks at the error itself, not at one it wraps.
- `NumberInput` holds an `int`, which has 32 bits in WebAssembly; `CurrencyInput` holds an `int64`.
- The audit of v0.4.0 found forms sent with invalid values during an asynchronous check; fixed in v0.4.1 with regression tests.

## Evidence

- `docs/adr/0004-async-data-json-and-forms.md`, `ui/formengine_test.go`, `ui/hardening_test.go`.
