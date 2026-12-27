---
type: rule
title: "Mount methods are not inlined"
status: active
aliases:
  - noinline
  - stack overflow
code_paths:
  - tests/conventions/conventions_test.go
  - docs/adr/0007-mount-methods-are-not-inlined.md
updated: 2026-12-27
---

# Mount methods are not inlined

Every method named `Mount` carries `//go:noinline`, and a large body goes to another function that is not inlined either.

## Why

TinyGo inlines the implementations into the one dispatch function that is on the stack once per level of nesting. Its frame had 10,336 bytes and fell to 1,088. Without this, deep pages stop with `RuntimeError: unreachable` and no message.

## Where it applies

[[domains/rendering-core]]. An application type with its own `Mount` should do the same; components written as functions need nothing.

## Evidence

- `tests/conventions/conventions_test.go`, `TestMountMethodsAreNotInlined`.
- `TestSmallStack` mounts the tutor and the reference application with an 80 KB stack (`docs/adr/0008`).
- Decision: `docs/adr/0007-mount-methods-are-not-inlined.md`.
