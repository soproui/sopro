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
updated: 2026-12-28
reviewed_sources:
  - "bridge@28f4dbf71461"
  - "cmd/sopro@71732f458af4"
  - "scripts@04dc33f2182d"
verified_at: 2026-12-28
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

- `sopro dev -load-time 4s` sends the WebAssembly file slowly, to look at the splash screen. It is a made-up time and exists only there: a build has no minimum time, by decision of the owner.
- `sopro dev` answers `/sw.js` with a worker that removes itself and what an older one kept. It then loads every open page of the address again. Chrome only looks for it when the old worker is idle, about 30 s; Firefox and Safari change in seconds. `sopro build` warns when its release is not that of the module; a build from a checkout does not.

## Traps

- `.tools/sopro` is a built copy. After changing Go or CSS run `go build -o .tools/sopro ./cmd/sopro`, or a build uses the old one.
- `GOOS=js go vet` fails on test files; use `GOOS=js GOARCH=wasm go build ./...`.

## Evidence

- `docs/adr/0001-compilation-and-bridge.md`, `docs/adr/0005-tooling-css-selection-and-accessibility.md`, `docs/content-security-policy.md`.
- Flow: [[flows/building-an-application]].
