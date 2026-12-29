---
type: decision
title: "Architecture decision records"
status: active
aliases:
  - ADR
code_paths:
  - docs/adr
updated: 2026-12-27
reviewed_sources:
  - "docs/adr@e4c390a3b7ab"
verified_at: 2026-12-27
---

# Architecture decision records

The repository keeps its own records. They are the authority; this note says what each one settles.

| Record | Settles |
|---|---|
| `docs/adr/0001-compilation-and-bridge.md` | Pinned toolchain, flags, `syscall/js`, explicit dependencies |
| `docs/adr/0002-component-contract.md` | `Mount`, `core.Func`, regions by key, two `dom` implementations, responsive layout in CSS |
| `docs/adr/0003-theme-styling-and-admin-kit.md` | Tokens as the styling API, native dialog, independent admin blocks |
| `docs/adr/0004-async-data-json-and-forms.md` | Callbacks that return a cancel function, own JSON, forms outside the tree |
| `docs/adr/0005-tooling-css-selection-and-accessibility.md` | Styles chosen by the binary, audit, structural accessibility checks |
| `docs/adr/0006-reference-application-session-and-callback-stack.md` | HttpOnly cookie, preferences through the bridge, 256 KB stack |
| `docs/adr/0007-mount-methods-are-not-inlined.md` | `//go:noinline` on every `Mount` |
| `docs/adr/0008-the-callback-stack-is-320-kb.md` | 320 KB stack, tested with 80 KB (owner, 2026-12-27) |

## Superseded in part

- ADR 0002 says a duplicate key panics; since v0.4.1 the second item is left out.
- ADR 0002 says there is no `OnMount`; ADR 0003 added it.
- ADR 0004 left the generation of codecs for later; `sopro generate codec` came in v0.3.0. It also rejected hash routing, which v0.3.0 added as an option.
- ADR 0005 gives the tutor 300 KB; the budget is now 1600 KB.

## Decided outside the records

- [[decisions/charts-are-svg-built-in-go]], [[decisions/gaps-are-filled-in-v0-4-x]], [[decisions/audit-fixes-of-v0-4-1]]
