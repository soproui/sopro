# M0 — Feasibility report

**Date:** 24/12/2026
**Scope:** interactive counter in TinyGo, comparison with conventional Go, DOM bridge, initial metrics.

This report is a snapshot of M0. Later numbers are in the [M1 report](m1-core.md).

## Result

The counter compiles with TinyGo 0.45.0, runs in Chrome and Safari and weighs 28.1 KB compressed with Brotli, against a 100 KB budget for "hello + counter". The same code compiled with conventional Go weighs 461 KB, over the budget.

## Environment

| Item | Version |
|---|---|
| Machine | Apple M5, macOS 26.7.3 |
| Go | 1.27.4 |
| TinyGo | 0.45.0 (LLVM 22.1.4) |
| Binaryen (`wasm-opt`) | 133 |
| Chrome | 159 (headless) |
| Safari | 27.2 |

## Size

Bytes of `dist/`, measured by `sopro size` (Gzip level 9, Brotli quality 11).

| File | TinyGo raw | TinyGo Gzip | TinyGo Brotli | Go raw | Go Gzip | Go Brotli |
|---|---:|---:|---:|---:|---:|---:|
| `app.wasm` | 77,668 | 27,792 | 23,160 | 2,031,229 | 600,461 | 456,907 |
| `runtime.js` | 18,014 | 4,963 | 4,378 | 16,992 | 4,332 | 3,753 |
| `bridge.js` | 843 | 482 | 411 | 843 | 482 | 411 |
| `index.html` | 460 | 291 | 190 | 460 | 293 | 190 |
| **Total** | **96,985** | **33,528** | **28,139** | **2,049,524** | **605,568** | **461,261** |

### TinyGo flag variants

Total of `dist/` with Brotli. The default build flags are those of the first row.

| Extra flags | Total Brotli | Works in Chrome? | Note |
|---|---:|---|---|
| none (default) | 28,139 | yes | |
| `-panic trap` | 22,972 | yes | panics no longer show a message |
| `-gc leaking` | 21,909 | yes | never frees memory; not viable for a long-running application |
| `-scheduler none` | 18,313 | **no** | `exports.resume is not a function`: events do not reach Go |
| all three | 12,655 | **no** | same error |

## Behavior verified in the browser

`go test -tags browser ./tests/browser` compiles the counter with each compiler, serves the files and runs the checks below. It passed in all four combinations (TinyGo and Go, Chrome and Safari).

- Three clicks produce exactly three mutations, all inside the counter element; nodes keep their identity.
- Local clicks make no network request.
- Unmounting removes the listener: live callbacks drop from 2 to 1 (the remaining one is the mount button).
- 500 mount and unmount cycles do not accumulate callbacks, and a remount starts with fresh state.

## Latency and startup

One run per combination, on `localhost`, without HTTP compression.

| Combination | Click to updated DOM (mean of 2,000) | Until the counter appears |
|---|---:|---:|
| TinyGo, Chrome | 17.2 µs | 92 ms |
| Go, Chrome | 22.6 µs | 149 ms |
| TinyGo, Safari | 17.5 µs | 27 ms |
| Go, Safari | 13.5 µs | 32 ms |

These numbers are only an order of magnitude:

- Click latency is far below a 60 Hz frame (16.7 ms) with both compilers. The difference between them is within noise: in other runs Chrome ranged from 9 to 29 µs.
- Startup time in Chrome includes launching the browser itself and depends on test order; in repeated runs both compilers landed between 90 and 190 ms, with no stable winner.
- Browser timers (100 µs in Chrome, 1 ms in Safari) cannot time a single click, so there is no p50 or p95.

## Native tests

`go test ./...` covers `reactive` (signals, effects, batch, ordering, disposal by scope, cancellation during notification, cycle detection) and the static server. `BenchmarkSignalSetWithEffect` measures 36 ns per `Set` with one effect, without allocation.

## Real incompatibilities and limitations

1. The TinyGo package does not include `wasm-opt`; without Binaryen the build fails.
2. `-scheduler none` breaks event delivery (see the table).
3. TinyGo's `wasm_exec.js` and Go's are different and not interchangeable.
4. Firefox was not tested: it is not installed on this machine. The specification's compatibility gate remains open on this point.
5. Safari has no headless mode: the test opens a visible tab and does not close it.
6. The toolchain install script has checksums only for macOS arm64.

## Outside M0

JSON and Fetch in TinyGo, IME, memory across repeated navigation, cold load over a real network with real compression, CI and the automated check for the absence of JS libraries. Today `dist/` contains only the compiler's `wasm_exec.js` and our own `bridge.js`, but that was checked by hand.
