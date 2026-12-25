# M5 — Reference application report

**Date:** 24/12/2026
**Scope:** a reference application with sign-in, eight screens and three administrative layouts, its API in Go, and tests for the flows that matter.

## Result

`examples/reference` is a small management system built only from Sopro's public components: sign-in, dashboard, customers with their orders, orders with a guarded change of status, a report, notifications, a profile and preferences. The same pages are shown in three layouts chosen at run time. Built with TinyGo it transfers 170,879 bytes with Brotli, against a budget of 500,000.

Its browser scenario passes in Chrome with TinyGo and with Go. **It was not validated in Safari**: the machine's screen was locked while this milestone was being finished, Safari does not render pages in that state, and the Safari runs of four scenarios failed for that reason (see "Safari" below). This has to be run again with the screen unlocked before the result can be called complete.

Building the application found one limit of the TinyGo runtime that stops a program silently. It is described under "Callback stack" and in [ADR 0006](adr/0006-reference-application-session-and-callback-stack.md).

## What was added

| Area | Contents |
|---|---|
| `examples/reference` | The application: 9 Go files and one stylesheet |
| `examples/api` | Sessions, profile, notifications, orders, dashboard, report; customer filters; `NewSecured` |
| `docs/reference-api.md` | The HTTP contract, written so another backend can implement it |
| `ui` | `Tabs`; `Layout.HideBelow` and `Layout.HideFrom` |
| `ui/admin` | `PageHeader`, `Footer`, `NavMenu.Horizontal`, `Sidebar.DrawerOnly` |
| `client` | `Client.OnError`, a hook for what is common to every failed request |
| `dom`, `bridge` | `StorageGet` and `StorageSet` over `localStorage`, with failures turned into values |
| `cmd/sopro` | TinyGo builds use a 256 KB goroutine stack |
| `tests/browser` | The reference scenario; a failure now reports the last check that passed |
| `benchmarks/depth`, `scripts/measure-depth.sh` | A probe of nesting depth per stack size |
| `docs/site` | A page for Tabs (19 pages); the new admin options |

## The application

| Screen | What it exercises |
|---|---|
| Sign-in | Validation, a rejected attempt, the destination kept in `?next=` |
| Dashboard | A load with spinner, error and retry; figures and the latest orders |
| Customers | Search, two filters, sorting and paging on the server, all kept in the URL; deletion with confirmation |
| Customer | Two tabs with the open one in the URL; a form with server-side validation; the customer's orders, loaded when their tab opens |
| Orders, order | Filter by status; lines that add up to the total; a change of status confirmed in a dialog; a 409 handled by showing the message and reloading |
| Reports | Grouping chosen by the user and done by the server |
| Notifications | One request per action; the bell follows without polling |
| Profile | A form whose saved result updates the user menu and the footer |
| Preferences | Layout, color scheme and theme, applied at once and remembered in `localStorage` |

The three layouts are the three functions in `examples/reference/shell.go`:

1. Sidebar on the left with the user menu at its bottom; bell in the top bar. A drawer on phones.
2. Compact sidebar with icons only; user menu and bell in the top bar.
3. Navigation in the top bar; below 768px the row of links gives way to a button that opens them in a drawer.

Money is an integer number of cents from the API to the screen; the application has no floating-point code.

## Tests

The scenario in `tests/browser/scenarios/reference.js` runs against the real API and checks, in one page load:

- **Session:** every address leads to the login form when signed out; a wrong password is rejected and cleared; the session cookie is not readable by scripts and web storage holds preferences only; an expired session leads to the login form and back to where the user was; signing out ends the session on the server and the back button does not bring a page back.
- **Screens:** each one above, with the counts and sums the API is known to return.
- **Keyboard,** with synthetic key events: arrow keys, Home and End on the tabs; arrow keys in the user menu; Escape closing the drawer with focus returned to the menu button; the skip link.
- **Failures:** a failed load with retry; validation errors from the server on their fields; a conflict (409) on a stale action.
- **Cancellation:** leaving a page cancels its request, as seen by the server.
- **Rendering safety:** a customer named `<img src=x onerror=…>` is shown as text in the table, the toast and the dialog, and nothing runs.
- **Layouts:** each of the three at 1280px by deep link and at 380px, with no horizontal overflow; the drawer of layouts 1 and 3.
- **Accessibility:** the audit of M4 at 31 points, 1,373 text elements checked for contrast.
- **Leaks:** after 4 cycles through 7 pages and 3 layouts, the number of live listeners is the same (28) and no request is in flight.

Native tests: `go test ./...` passes. Coverage: `examples/api` 93.8%, `ui` 90.1%, `ui/admin` 94.2%, `client` 95.7%, `core` 97.6%, `router` 96.1%, `reactive` 98.3%. The application itself has no native tests; it is covered by the browser scenario.

| Browser matrix | Result |
|---|---|
| Chrome 159 headless, 7 applications × TinyGo and Go | 14 of 14 pass |
| Safari 27.2, same 14 | 6 pass; 8 not validated (screen locked) |

### Safari

With the screen locked, `counter`, `hello` and `layout` passed in Safari and `admin`, `crud`, `site` and `reference` failed, with both compilers. The failures are what a page that is not being rendered produces: a CSS transition that never advances (`admin`), `:focus` styles not applied (`site`) and scenarios that never finish (`crud`, `reference`). `admin`, `crud` and `site` passed in Safari in M4, and their code paths were not changed. This explains the failures but does not replace the run:

```sh
SOPRO_BROWSERS=safari go test -tags browser ./tests/browser -v
```

## Size

Total of `dist/` in bytes with TinyGo, Brotli quality 11, from `scripts/check-budgets.sh`.

| Application | M4 | M5 | Budget |
|---|---:|---:|---:|
| `counter` | 28,313 | 28,437 | 100,000 |
| `hello` | 32,051 | 32,296 | 100,000 |
| `layout` | 46,507 | 46,723 | 100,000 |
| `crud` | 118,688 | 119,296 | 300,000 |
| `admin` | 69,539 | 70,052 | 500,000 |
| `docs/site` | 121,052 | 124,792 | 300,000 |
| `reference` | — | 170,879 | 500,000 |

The earlier applications grew by 124 to 608 bytes: the bridge gained the storage functions (131 bytes) and the stylesheets the rules for responsive hiding. The site grew by its new page.

The reference application: WebAssembly 161,292; CSS 4,484; JavaScript support 4,919; HTML 184. Raw total 835,283; gzip 238,443. With the standard Go compiler the total is 764,106.

## Callback stack

The first run of the application with TinyGo stopped with `RuntimeError: unreachable` right after signing in. With standard Go it ran.

The cause is the goroutine stack. TinyGo runs each event callback on a goroutine with a fixed stack, 64 KB by default on this target, and the sign-in callback mounts the whole shell and the first page in one recursive pass. The reference scenario fails with stacks of 64, 72, 80 and 88 KB and passes from 96 KB up.

`sopro build` now sets 256 KB. Measured cost with `sopro bench` (Chrome, 3 loads): heap in use 563 KB → 1,153 KB; runtime memory reserved unchanged at 32 MB; no timing outside the variation between runs.

What remains true and is not solved:

- A deeper application can still overflow, and the failure is silent: no message at build time or at run time, the page just stops responding.
- The relation between component nesting and stack use was not established. `scripts/measure-depth.sh` nests plain containers and reported 463 levels at 64 KB but 367 at 128 KB, which cannot both be right; overflow is only detected when the goroutine ends, so a probe can pass after corrupting memory. Those numbers are not used as evidence.

## Definition of done for the first MVP (specification, section 15)

| Item | State | Evidence |
|---|---|---|
| Counter compiled by TinyGo, no JavaScript written by the app | Done | `examples/counter`, `examples/hello`; `sopro audit` |
| Arbitrary nesting, responsive layouts, keyed list | Done | `examples/layout`; `core.For` tests |
| Signals update localized elements and dispose of subscriptions | Done | `reactive` and `core` tests; mutation counts in the `hello` scenario; listener counts in `admin`, `crud`, `reference` |
| Forms, basic validation, accessible dialogs, paginated table | Done | `crud` and `reference` scenarios |
| Dashboard/CRUD via a real example API, with loading, error and cancellation | Done | `reference` scenario |
| Three admin panel variations by public composition | Done | `examples/reference/shell.go`; `examples/admin` |
| Change color, font, borders and theme without recompiling | Done | `admin`, `site` and `reference` scenarios |
| Layouts pass keyboard, focus, mobile and desktop testing | Partly | Synthetic key events and 380px/1280px frames; no real key presses, no real devices |
| Static build without Node, selective CSS, CLI, absence of JS frameworks verified | Done | `sopro build`, `sopro audit`, `scripts/check-budgets.sh` |
| Routing, Fetch and local patches by the Go engine | Done | `router`, `client`; no partial HTML anywhere |
| Reproducible benchmarks and measured budget, with limitations | Done | `sopro bench`, `docs/benchmarks/`, the reports |
| MIT license, README, documentation, dependency notices | Done | `LICENSE`, `README.md`, `docs/site`, `THIRD-PARTY-NOTICES.md` |
| No commercial use assumed | Done | Nothing in the repository assumes one |

Outside this list, the compatibility gate of section 12 asks for Firefox, which is still not tested.

## Limitations

- Safari was not validated in this milestone, as described above.
- CI has still never run; nothing has been pushed.
- Not tested: Firefox, screen readers, real key presses, real mobile devices.
- The stack limit above.
- The example API keeps one account with a fixed password, in memory, with no hashing, attempt limiting or session expiry.
- No upload and no charts: both need components that do not exist yet. The report is a table.
- No internationalization: texts are in English in the code, and dates are shown as `YYYY-MM-DD`.
- Lists are paged, not virtualized.
- A page that reloads its data after a change (an order after its status changes) shows the spinner again for a moment.
- In layout 2 the sidebar stays as a narrow column on phones instead of becoming a drawer.
- `localStorage` preferences are per browser; nothing syncs them to the account.

## How to reproduce

```sh
go test ./...
go test -tags browser ./tests/browser -v                          # Chrome
SOPRO_BROWSERS=safari go test -tags browser ./tests/browser -v    # Safari, screen unlocked
./scripts/check-budgets.sh

go run ./cmd/sopro build -o dist/reference ./examples/reference
go run ./examples/api/serve -secured -dist dist/reference          # ana@example.com / sopro-demo
```
