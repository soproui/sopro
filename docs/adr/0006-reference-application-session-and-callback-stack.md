# ADR 0006 — Reference application, session handling and the callback stack in M5

**Date:** 24/12/2026
**Status:** accepted

## Context

M5 had to show that the pieces of M0–M4 are enough for a real application: sign-in, several screens over a JSON API, three administrative layouts built from the same public components, and tests for the flows that matter. Building it exposed gaps in the framework and one limit of the TinyGo runtime that no earlier example had reached.

## Decisions

### 1. The backend is the Go example API, and its contract is a document

`examples/api` gained sessions, a profile, notifications, orders, a dashboard and a report. It stays an in-memory program with the standard library only, so the browser tests and CI run it without a database or another language runtime.

What the application depends on is the contract, written in [docs/reference-api.md](../reference-api.md). A Laravel or any other backend that honors it can replace the example.

### 2. The session is an HttpOnly cookie; the application stores nothing about it

The application learns who is signed in by asking `GET /session` at startup. No token reaches the WebAssembly program, so there is nothing for it to keep in memory, in web storage or in the binary.

- `client.Client.OnRequest` adds an `X-Requested-With` header, which the API requires on state-changing requests.
- `client.Client.OnError` is new: it sees every failed request before the caller's callback and never a canceled one. The application uses it to treat a 401 while signed in as "the session ended".
- A router guard sends a signed-out user to `/login?next=…` and a signed-in user away from it. The guard decides what the interface shows; the API authorizes every request.
- The `next` destination is accepted only when it is a path of the application.
- Session state, the URL and the mounted page change inside one `reactive.Batch`, so no page is ever mounted for a state it should not see.

### 3. Preferences go through the bridge

`dom.StorageGet` and `dom.StorageSet` read and write `localStorage`. The browser throws when storage is blocked or full, and an exception that crosses into WebAssembly stops the program, so the two calls are wrapped in `try`/`catch` in `bridge.js` and failures become values. This added 7 lines to the bridge (541 bytes with Brotli, from 410).

The application stores three values there: layout, color scheme and theme. Values read back are checked against the allowed ones.

### 4. Three layouts are composition, plus four small public options

The layouts of `examples/reference` are three functions that arrange the same components. What they needed and the kit did not have became public options, not special cases:

| Addition | Purpose |
|---|---|
| `NavMenu.Horizontal()` | A flat row of items for an app bar |
| `Sidebar.DrawerOnly()` | A sidebar that exists only as the mobile drawer |
| `Layout.HideBelow(bp)`, `Layout.HideFrom(bp)` | Swap arrangements by viewport width in CSS, with no code running on resize |
| `admin.PageHeader`, `admin.Footer` | The level-1 heading of a page with its actions; a row for the end of the page |
| `ui.Tabs` | Tabs with the selection in a signal of the application, P0 in the specification |

### 5. TinyGo builds use a 256 KB goroutine stack

TinyGo runs every event callback on a goroutine whose stack has a fixed size: 64 KB by default for the WebAssembly target. Mounting is recursive, and mounting the whole shell of the reference application from the callback of the sign-in request overflowed it. The program stops with `RuntimeError: unreachable` and the page stays as it was, with no message.

Measured with the reference scenario at several sizes: it fails at 64, 72, 80 and 88 KB and passes at 96 KB and above. `sopro build` now passes `-stack-size=256kb`, about 2.7 times what this application needs. `-flags` can override it.

Cost, from `sopro bench` (3 page loads, Chrome): the heap in use after the warm-up goes from 563 KB to 1,153 KB; the memory reserved by the runtime is unchanged (32 MB); timings are within the variation between runs. The binary size does not change.

Earlier examples never met the limit because they mount their shell once, from `main`, and later mount only pages.

## Alternatives considered

- **A Laravel backend.** It would need a second project, a database and browser tests that depend on a local PHP environment. The contract document keeps that door open without paying for it now.
- **A token in `localStorage` with an `Authorization` header.** Any script of the origin could read it. The cookie cannot be read by scripts at all.
- **Calling `localStorage` directly from Go.** One blocked-storage exception would stop the application.
- **Keeping the 64 KB stack and mounting in steps.** Deferring part of the mount to a later callback would work around this application but leave the limit where the next one finds it. A larger stack removes the surprise at a measured cost.
- **A layout component with options for the three arrangements.** The specification asks for the opposite: independent pieces and public composition.

## Consequences

- An application deeper than this one can still overflow the stack, and when it does it fails silently. There is no check at build time and no message at run time. `scripts/measure-depth.sh` exists to explore the limit, but its results were not consistent between stack sizes and are not used as evidence here; the evidence is the reference scenario.
- Standard Go builds are not affected: their goroutine stacks grow.
- The bridge is no longer only a loader. It is still audited byte for byte by `sopro audit`.
- The example API has no password hashing, attempt limiting or session expiry. The contract document says so.
