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
  - ui/mask.go
  - ui/combobox.go
  - locale/ptbr/masks.go
updated: 2026-12-27
---

# Forms

State lives outside the tree: `ui.NewForm()` and `ui.NewField(form, name, initial, validators...)`; `ui.Input(field)` and the other controls only draw it.

## How it works

- A validator is `func(T) string` that returns a message or nothing. Messages show after the user leaves a field or submits.
- `CheckAsync` asks a server; submitting waits for it. `Rule` compares fields. `FieldList` holds rows of fields.
- `Form.Submit(send)` validates, focuses the first invalid control, ignores a second submission in flight and gives `send` a `done(err)`.
- An error with `FieldErrors()` puts each message on its field, so `ui` does not import `client`.
- Masks are in `ui/mask.go`; the Brazilian ones in `locale/ptbr/masks.go`.

## Traps

- `Form.SetError` looks at the error itself, not at one it wraps.
- `NumberInput` holds an `int`, which has 32 bits in WebAssembly; `CurrencyInput` holds an `int64`.
- The audit of v0.4.0 found forms sent with invalid values during an asynchronous check; fixed in v0.4.1 with regression tests.

## Evidence

- `docs/adr/0004-async-data-json-and-forms.md`, `ui/formengine_test.go`, `ui/hardening_test.go`.
