---
type: domain
title: "Build and command line"
status: active
aliases:
  - CLI
  - TinyGo
  - CSP
code_paths:
  - cmd/sopro
  - internal/cssbundle
  - internal/toolchain
  - bridge
  - splash
  - scripts
updated: 2026-12-27
reviewed_sources:
  - "cmd/sopro@2f199129284c"
  - "scripts@4ccf5c97226d"
verified_at: 2026-12-27
---

# Build and command line

`cmd/sopro` is one Go binary: `new`, `dev`, `build`, `serve`, `size`, `audit`, `test`, `bench` and `generate codec`.

## Facts

- Pinned: TinyGo 0.45.0 and Binaryen 133 in `.tools/`, by `scripts/install-toolchain.sh`. Go is the one of the machine (`go.mod` asks for 1.27).
- TinyGo runs with `-target wasm -opt z -no-debug -stack-size=320kb`. `-scheduler none` cannot be used.
- The support script must come from the compiler that made the binary.
- `splash.json` and `pwa.json` beside the main package turn on the splash screen and the installed application.
- A Content Security Policy is written by default; `-policy none` leaves it out, as `-splash none` and `-pwa none` do for theirs.
- The build of Sopro's styles reads the compiled binary: [[rules/css-sections-need-markers]].

## Traps

- `.tools/sopro` is a built copy. After changing Go or CSS run `go build -o .tools/sopro ./cmd/sopro`, or a build uses the old one.
- `GOOS=js go vet` fails on test files; use `GOOS=js GOARCH=wasm go build ./...`.

## Evidence

- `docs/adr/0001-compilation-and-bridge.md`, `docs/adr/0005-tooling-css-selection-and-accessibility.md`, `docs/content-security-policy.md`.
- Flow: [[flows/building-an-application]].
