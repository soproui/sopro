# M3 — Data and forms report

**Date:** 24/12/2026
**Scope:** router, HTTP client, JSON, forms, table, pagination, toast and confirmation, demonstrated by a CRUD against a real API.

## Result

`examples/crud` is a customer registry inside the M2 admin shell: routes that survive a reload, a list with server-side paging, search and sorting kept in the URL, a validated form with six kinds of control, deletion with confirmation, and visible loading, error and empty states. It talks to `examples/api`, an ordinary Go HTTP server. Built with TinyGo it transfers 123.2 KB with Brotli, against a 300 KB budget for a CRUD application. The scenario passes in Chrome and Safari with both compilers.

The design decisions are in [ADR 0004](adr/0004-async-data-json-and-forms.md). The environment is the same as in the [M0 report](m0-feasibility.md).

## What was added

| Package | Contents |
|---|---|
| `json` | Reflection-free decoder and encoder with explicit codecs |
| `router` | Routes with parameters, query, redirects, not-found, guards, `Outlet`, `Link`, reactive `Location` and `Path` |
| `client` | `Client`, `Get`, `Send`, `Do` with cancellation; `StatusError`, `NetworkError`, `DecodeError`; `Resource`; `Page` and `Query` |
| `ui` | `Form`, `Field`, validators (`Required`, `MinLen`, `MaxLen`, `Email`, `Check`); `Input`, `TextArea`, `Select`, `RadioGroup`, `Checkbox`, `Switch`, `SubmitButton`; `Table`, `Pagination`, `EmptyState`, `Debounce`; `Toaster`, `ConfirmDialog` |
| `ui/icons` | `ChevronLeft`, `Plus`, `Pencil`, `Trash`, `Users` |
| `ui/admin` | `NavItem` follows sub-paths |
| `dom` | `Fetch` with abort, history (`Path`, `Search`, `PushState`, `ReplaceState`, `OnPopState`), `SetTimeout`, `PendingFetches`; fake network, clock and history for native tests |
| `cmd/sopro` | Absolute asset URLs and the `-base` flag |
| `examples/api` | In-memory customers API with paging, search, sorting, validation errors and test controls (delay, forced failure, cancellation count) |

## Size

Total of `dist/` in bytes, measured by `sopro size` (Gzip level 9, Brotli quality 11).

| Example | TinyGo raw | TinyGo Gzip | TinyGo Brotli | Budget |
|---|---:|---:|---:|---:|
| `counter` | 98,384 | 33,737 | 28,313 | 100,000 |
| `hello` | 126,556 | 41,097 | 34,420 | 100,000 |
| `layout` | 196,715 | 59,448 | 48,353 | — |
| `admin` | 302,154 | 89,085 | 71,119 | 500,000 |
| `crud` | 542,618 | 163,621 | 123,175 | 300,000 |

`sopro size -budget-kb 300 dist/crud` passes.

The CRUD's WebAssembly binary is 113,352 bytes with Brotli, against 61,296 for the admin example: router, client, JSON, forms, table and feedback together cost about 52 KB. Which of them weighs most was not investigated in this milestone.

`hello`, `layout` and `admin` grew by about 1 KB since M2 because `ui.css` now carries the form, table and toast styles.

With the standard Go compiler the CRUD transfers 645,857 bytes with Brotli, over the budget. TinyGo remains the compiler for production.

### Why `encoding/json` is not used

| Minimal TinyGo application | Raw | Brotli |
|---|---:|---:|
| Without JSON | 50,653 | 15,476 |
| Decoding one struct with `encoding/json` | 1,022,889 | 274,130 |

## Behavior verified in the browser

`tests/browser/scenarios/crud.js` drives the built application against the real API, served by the test on the same origin. In Chrome 159 (headless) and Safari 27.2, with TinyGo and with Go:

- **Routes.** Navigation changes the URL, the page, the breadcrumb and the active menu item without a reload. Back and forward work. Deep links (`/customers?page=2&sort=name&order=desc`, `/customers/3`) rebuild the same screen in a fresh document. An unknown route and a missing record show the not-found page. A redirect rewrites the URL.
- **List.** Ten rows per page, total and page count from the server; paging, sorting (`aria-sort`) and search update the URL; a new search or order goes back to page 1.
- **Debounce.** Five keystrokes produce one request.
- **Loading.** The table is marked `aria-busy` and keeps its rows while a slow page loads.
- **Cancellation and order.** With the first of two requests delayed by 700 ms, the second one wins, the first is aborted (the server observes the disconnection) and nothing changes when the slow answer was due.
- **Errors.** A forced 500 shows an alert with the server's message and a retry button; the previous rows stay; retrying recovers.
- **Form accessibility.** Every control has a label; every `aria-describedby` points to an existing element; the radio group is a `fieldset` with a `legend`.
- **Validation.** Submitting an empty form shows the messages, sets `aria-invalid`, moves focus to the first invalid field and sends nothing. Messages clear as values become valid.
- **Server validation.** A 422 puts "This e-mail is already in use" on the e-mail field and moves focus there; values are kept; the button is disabled only while the request is in flight; a second submission meanwhile is ignored.
- **Create, edit, delete.** Each ends with a toast and the list updated. Text with quotes, a line break and non-ASCII characters survives the JSON round trip.
- **Confirmation.** Focus starts on Cancel, returns to the button that opened the dialog, and canceling deletes nothing.
- **Leaving a page.** Navigating away with a request in flight aborts it; afterwards no request is pending and the number of live callbacks is the same as before the first visit.

## Timings

Time until the first page is mounted, on the local machine over loopback, one run each. These are not network measurements.

| | Chrome | Safari |
|---|---:|---:|
| TinyGo | 137 ms | 26 ms |
| Go | 163 ms | 31 ms |

## Native tests

`go test ./...` passes. Statement coverage: `router` 97.0%, `client` 95.6%, `json` 93.7%, `ui` 89.9%. The JSON decoder was fuzzed for 30 seconds (about 9 million inputs) against `encoding/json` without a disagreement on what is valid.

## Limitations

- JSON codecs are written by hand; there is no generator yet.
- The router has no nested routes, no base path and no scroll restoration.
- `Resource` has no cache, retry or optimistic update.
- `Select` is the native element; there is no searchable or multiple select, date picker or file upload.
- `Pagination` has previous and next only, no page numbers or page-size selector.
- `Table` has no selection, column resizing or virtualization.
- All built-in texts ("Page 1 of 6", "Dismiss", "Close") are English defaults that can be replaced per instance; there is no i18n layer.
- The interface validates for convenience. The example server validates again, as every server must.
- Still not tested: Firefox (not installed here), screen readers, real mobile devices.
- Safari tests open visible tabs and leave them open.

## How to reproduce

```sh
./scripts/install-toolchain.sh
go test ./...
SOPRO_BROWSERS=chrome,safari go test -tags browser ./tests/browser -v

go run ./cmd/sopro build -o dist/crud ./examples/crud
go run ./cmd/sopro size -budget-kb 300 dist/crud
go run ./examples/api/serve -dist dist/crud      # http://127.0.0.1:8080
```
