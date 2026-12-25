# ADR 0001 — Compilation and bridge in M0

**Date:** 24/12/2026
**Status:** accepted (M0 approved on 24/12/2026)

## Context

The specification asks for TinyGo as the priority target, conventional Go as a comparison, a minimal bridge written in our own JavaScript, and toolchain versions pinned after a real test. M0 had to decide how to compile, how to talk to the DOM and how to start the WASM module.

## Decisions

1. **Pinned toolchain:** Go 1.27.4, TinyGo 0.45.0 (accepts Go 1.26 to 1.27) and Binaryen 133 for `wasm-opt`, which TinyGo requires and does not bundle. `scripts/install-toolchain.sh` installs TinyGo and Binaryen into `.tools/`, outside Git, checking the SHA-256 of each archive. For now there are checksums only for macOS arm64.
2. **TinyGo build flags:** `-target wasm -opt z -no-debug`. These are the only default flags; smaller variants exist but have a functional cost (see the M0 report).
3. **Conventional Go build flags:** `GOOS=js GOARCH=wasm`, `-trimpath -ldflags "-s -w"`.
4. **DOM access through `syscall/js`:** package `dom` wraps `syscall/js`, which both compilers support. There is no custom protocol and no batched operations.
5. **Bridge:** `bridge/bridge.js`, about 20 lines of vanilla JavaScript, only instantiates and starts the module. The JS support file is the `wasm_exec.js` of the compiler used for the build, copied unchanged.
6. **Reactivity with explicit dependencies:** `reactive.NewEffect(scope, fn, deps...)`. Reading a signal inside `fn` does not subscribe.
7. **Build output:** `index.html` plus `assets/app.<hash>.wasm`, `runtime.<hash>.js` and `bridge.<hash>.js`. (M1 added `styles.<hash>.css`; see ADR 0002.)

## Alternatives considered

- **Bridge with a binary protocol or batched commands:** rejected for now. The specification forbids it without a measured benefit, and a counter click costs about 15 to 20 µs with direct `syscall/js`.
- **Our own reduced `wasm_exec.js`:** TinyGo's file accounts for 4.4 KB of the 28 KB compressed total. Rewriting it couples the project to compiler internals; it is left for when the budget gets tight.
- **Automatic dependency tracking:** postponed, as the specification suggests. The explicit API is smaller and testable without a browser.
- **TinyGo and Binaryen through Homebrew:** rejected because it installs globally and does not pin a version.

## Consequences

- `-scheduler none` cannot be used: TinyGo's `wasm_exec.js` calls `exports.resume` to deliver events, and that export disappears without a scheduler.
- `runtime.js` depends on the compiler; a build must never mix the WASM of one with the JS support of the other. The CLI guarantees this.
- Changing the implementation of `dom` later (batching, event delegation) does not affect `reactive`, which imports nothing from the browser.
