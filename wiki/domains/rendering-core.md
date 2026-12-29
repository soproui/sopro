---
type: domain
title: "Rendering core"
status: active
aliases:
  - component
  - Mount
  - For
  - fake DOM
code_paths:
  - core
  - html
  - dom
  - docs/adr/0002-component-contract.md
updated: 2026-12-28
reviewed_sources:
  - "core@c41a0a9e39c3"
  - "dom@150387e5ffc5"
verified_at: 2026-12-28
---

# Rendering core

Packages `core`, `html` and `dom`: what a component is, how it is mounted and how regions change. There is no virtual DOM and nothing is compared after mounting.

## How it works

- A `core.Component` has one method, `Mount(ctx) dom.Node`. A component is usually a Go function that returns a tree.
- State for each instance is created inside `core.Func`; state created while building a description is shared by every mount of it.
- `core.If`, `core.Switch` and `core.For` own a region. `For` works by key, moves the fewest nodes, and draws an item again in place when its value changed, which is why items are `comparable`. `ForFunc` and `SwitchFunc` take the comparison instead, for data with slices; the plain ones are made of them.
- A repeated key leaves out the second item with a line in the console (v0.4.1; it used to panic).
- `dom` has two implementations chosen by build tag: `dom/dom_js.go` for the browser and `dom/dom_fake.go`, in memory, for `go test`.

## Traps

- A component of `ui` is mounted once: several keep state in themselves, so build one for each place.
- Mounting is recursive on a fixed stack under TinyGo: [[rules/mount-methods-are-not-inlined]].
- Nodes are JavaScript objects; an exception that crosses into WebAssembly stops the program, so calls that may throw go through `bridge/bridge.js`.

## Evidence

- `docs/adr/0002-component-contract.md`, `core/hardening_test.go`.
