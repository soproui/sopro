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
updated: 2026-12-28
reviewed_sources:
  - "ui/combobox.go@59e4fd02ee18"
  - "ui/form.go@cda17524e718"
  - "ui/formdialog.go@ca60f41f3624"
  - "ui/inputs.go@0be2fb73da3e"
verified_at: 2026-12-28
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
- The list of a `Combobox` is placed by `soproAnchor` with `data-fit`: in a dialog its floor is the footer, it opens upwards when there is more room there, and it is never under 120px.

## Traps

- `Form.SetError` looks at the error itself, not at one it wraps.
- `NumberInput` holds an `int`, which has 32 bits in WebAssembly; `CurrencyInput` holds an `int64`.
- The audit of v0.4.0 found forms sent with invalid values during an asynchronous check; fixed in v0.4.1 with regression tests.

## Evidence

- `docs/adr/0004-async-data-json-and-forms.md`, `ui/formengine_test.go`, `ui/hardening_test.go`.
