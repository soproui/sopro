---
type: flow
title: "Building an application"
status: active
aliases:
  - sopro build
code_paths:
  - cmd/sopro/build.go
  - cmd/sopro/policy.go
  - cmd/sopro/splash.go
  - cmd/sopro/pwa.go
  - internal/cssbundle/cssbundle.go
updated: 2026-12-27
reviewed_sources:
  - "cmd/sopro/build.go@0240da281836"
verified_at: 2026-12-28
---

# Building an application

From `sopro build` to a folder that any static host can serve.

## Diagram

```mermaid
flowchart TD
    A([sopro build]) --> B{Which compiler?}
    B -->|TinyGo, the default| C[Compile with a 320 KB stack]
    B -->|Go| D[Compile for js and wasm]
    C --> E[Take the support script of that compiler]
    D --> E
    E --> F[Keep the styles whose class names are in the binary]
    F --> G[Append the styles of the application]
    G --> H{Is there a splash.json?}
    H -->|yes| I[Write the splash screen in the page]
    H -->|no| K
    I --> K
    K{Is there a pwa.json?}
    K -->|yes| L[Write the manifest]
    K -->|no| J[Write the page and its security policy]
    L --> J
    J --> N[With a pwa.json, write the service worker last]
    N --> M([Output folder])
```

## Steps

1. Compilation and flags: `cmd/sopro/build.go`.
2. Styles: `internal/cssbundle/cssbundle.go`; see [[rules/css-sections-need-markers]].
3. Policy, splash and installed application: `cmd/sopro/policy.go`, `cmd/sopro/splash.go`, `cmd/sopro/pwa.go`.
4. `sopro audit` then checks that nothing foreign is in the output: [[rules/no-javascript-dependencies]].

The order from the splash screen on was read in `cmd/sopro/build.go`; the steps before it come from the documents.

## Evidence

- Code: the files above. Tests: `cmd/sopro/policy_test.go`, `cmd/sopro/pwa_test.go`, `cmd/sopro/splash_test.go`, `TestBoot` and `TestPWA`.
