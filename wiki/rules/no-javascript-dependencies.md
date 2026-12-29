---
type: rule
title: "No JavaScript dependencies"
status: active
aliases:
  - npm
  - React
  - chart library
code_paths:
  - cmd/sopro/audit.go
  - bridge/bridge.js
  - go.mod
updated: 2026-12-27
reviewed_sources:
  - "bridge/bridge.js@c0e6275e343f"
verified_at: 2026-12-28
---

# No JavaScript dependencies

No JavaScript framework or library, no Node.js, no npm and no bundler. The browser code is the bridge written here plus the support script of the compiler. Charts are SVG made by Go.

## Why

It is the premise of the project. The owner refused a JavaScript chart library again on 2026-12-27.

## Where it applies

[[domains/build-and-cli]], [[domains/charts]].

## Evidence

- `sopro audit` compares the scripts of a build byte for byte (`cmd/sopro/audit.go`).
- `go.mod` has no dependency.
