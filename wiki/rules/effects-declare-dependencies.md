---
type: rule
title: "Effects declare their dependencies"
status: active
aliases:
  - dependency tracking
  - stale screen
code_paths:
  - reactive/effect.go
  - reactive/computed.go
updated: 2026-12-27
---

# Effects declare their dependencies

An effect or a computed value follows only the sources given when it is created. Reading a signal inside the function does not subscribe to it.

## Why

The API is explicit, small and testable without a browser. The price is that a forgotten dependency is a screen that does not update, and nothing detects it.

## Where it applies

[[domains/reactive-engine]], [[flows/a-change-reaches-the-page]].

## Evidence

- `NewEffect(scope, fn, deps...)` and `NewComputed(scope, fn, deps...)`.
- Decision: `docs/adr/0001-compilation-and-bridge.md`.
