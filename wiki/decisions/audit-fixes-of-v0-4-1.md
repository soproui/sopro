---
type: decision
title: "Audit fixes of v0.4.1"
status: active
aliases:
  - audit
  - auditoria
code_paths:
  - reactive/hardening_test.go
  - core/hardening_test.go
  - ui/hardening_test.go
  - docs/limitations.md
updated: 2026-12-27
reviewed_sources:
  - "docs/limitations.md@ab99d7a474e4"
verified_at: 2026-12-28
---

# Audit fixes of v0.4.1

## Context

An outside agent audited commit `a4b1af9` and advised against production use of a screen that saves data. The changelog counts 31 defects with 37 tests; the summary of the report the owner pasted counts 20.

## Decision and authority

Fix all reproduced defects before new components, keep the tests as `hardening_test.go`, and publish v0.4.1. Approved by the owner on 2026-12-27.

## Reasons and consequences

- Effects run by depth: [[flows/a-change-reaches-the-page]].
- `core.For` leaves out a repeated key instead of panicking: data from a server must not take the screen down.
- The arrows of a calendar skip days that cannot be picked, instead of using `aria-disabled` as the report suggested.
- A plural takes the forms of the language in use before those of the fallback.
- What was found and left as it is, is the last section of `docs/limitations.md`.

## Not settled

The report saw a contrast failure once in Chrome when changing to the dark scheme; it passed when repeated and its cause was not isolated.

## Implementation evidence

- Commit `0588b1e`; `reactive/hardening_test.go`, `core/hardening_test.go`, `ui/hardening_test.go`.
