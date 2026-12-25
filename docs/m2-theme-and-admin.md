# M2 — Theme and admin kit report

**Date:** 24/12/2026
**Scope:** design tokens, selective CSS, first styled widgets and declarative admin layouts.

## Result

The token system, the first styled widgets, the overlays and the admin kit are implemented. `examples/admin` shows one application in three administrative layouts that differ only in composition, with color scheme, primary color, corner radius and density changed at runtime through CSS custom properties. Built with TinyGo it weighs 69.9 KB with Brotli, against a 500 KB budget for "dashboard/admin". All scenarios pass in Chrome and Safari with both compilers.

The design decisions are in [ADR 0003](adr/0003-theme-styling-and-admin-kit.md). The environment is the same as in the [M0 report](m0-feasibility.md).

## What was added

| Package | Contents |
|---|---|
| `ui` | `Theme`, `SetTheme`, `SetScheme`, scoped theme and scheme; `Card`, styled `Button` with variants and sizes, `IconButton`, `Badge`, `Avatar`, `Divider`, `Alert`, `Spinner`, `Dropdown`, `MenuItem`, `Dialog`; focus helpers |
| `ui/icons` | 12 original line icons, one function each |
| `ui/admin` | `Sidebar` (expanded, compact, right, mobile drawer), `AppBar`, `Content`, `NavMenu`, `NavItem`, `NavGroup`, `Breadcrumb`, `UserMenu`, `NotificationBell` |
| `core` | `OnMount` and `Switch` |
| `dom` | SVG elements, focus queries, `<dialog>` control, `MatchMedia`, event target and modifier checks |
| `html` | `SVG`, `Prepend`, `BindAttrWhen` |

## Size

Total of `dist/` in bytes, measured by `sopro size` (Gzip level 9, Brotli quality 11).

| Example | TinyGo raw | TinyGo Gzip | TinyGo Brotli | Go Brotli | Budget |
|---|---:|---:|---:|---:|---:|
| `counter` | 98,380 | 33,737 | 28,314 | 461,911 | 100,000 |
| `hello` | 119,916 | 39,885 | 33,390 | 471,575 | 100,000 |
| `layout` | 190,115 | 58,274 | 47,269 | 495,270 | — |
| `admin` | 295,140 | 87,740 | 69,927 | 544,578 | 500,000 |

Breakdown of `admin` built with TinyGo:

| File | Raw | Gzip | Brotli |
|---|---:|---:|---:|
| `app.wasm` | 255,936 | 77,474 | 61,110 |
| `runtime.js` | 18,014 | 4,963 | 4,378 |
| `bridge.js` | 843 | 482 | 411 |
| `styles.css` | 19,834 | 4,511 | 3,843 |
| `index.html` | 513 | 310 | 185 |

- With TinyGo, `admin` uses 14% of its budget. With conventional Go it is over the budget (545 KB).
- `hello` grew from 30.8 KB to 33.4 KB since M1, and `layout` from 42.7 KB to 47.3 KB. About 2.1 KB of each is the larger `ui` stylesheet, which now carries the tokens and every widget style whether used or not; the rest is WebAssembly.
- The `ui` stylesheet is 13,489 bytes raw (2,762 with Brotli) and the `admin` one 6,345 (1,537).
- `counter` does not import `ui` and still ships no CSS.

## Behavior verified in the browser

`go test -tags browser ./tests/browser` passes in all 16 combinations (4 examples, TinyGo and Go, Chrome 159 headless and Safari 27.2). The `admin` scenario checks:

- **Three layouts by composition:** sidebar left with the user menu at its bottom and the bell in the bar; compact sidebar with user menu and bell in the bar; sidebar on the right. Each has exactly one `main`, one `aside` and one app bar.
- **Navigation:** clicking an item changes the page, moves `aria-current`, updates the breadcrumb and makes no network request.
- **Compact sidebar:** narrower than 80 px, labels hidden visually but still present, with tooltips.
- **User menu:** opening focuses the first item; arrow keys move; Escape closes and returns focus; selecting runs the action; an outside click closes; it opens upwards from the sidebar and downwards from the bar, inside the viewport.
- **Notification bell:** the badge and the accessible label follow the count; the badge disappears at zero.
- **Theme at runtime:** dark and system schemes, primary color, corner radius and density change computed styles of existing elements, and the page is never reloaded.
- **Dialog:** opens as a modal, is labelled by its title, takes focus, locks page scroll, returns focus to the opener, and stays in sync when closed natively.
- **No leaks:** 30 cycles through the three layouts and three routes leave the number of live listeners and of DOM elements unchanged.
- **Mobile (400 px viewport), left and right sidebars:** the drawer starts off-canvas and hidden with no horizontal overflow; the menu button opens it on screen with a backdrop and moves focus into it; Escape closes it and returns focus; navigating or clicking the backdrop closes it.

## Timings

One run per combination on `localhost`; order of magnitude only.

| Measurement | TinyGo, Chrome | Go, Chrome | TinyGo, Safari | Go, Safari |
|---|---:|---:|---:|---:|
| `admin`: one cycle of 3 layout changes and 9 route changes | 7.7 ms | 10.0 ms | 8.9 ms | 8.6 ms |

A cycle is 12 full remounts of the shell or of the page, so one remount costs well under 1 ms.

## Native tests

`go test ./...` covers every package on the in-memory DOM, including the theme, each widget's markup and roles, the dropdown and dialog keyboard and focus behavior, the drawer's focus containment and the navigation state.

## Limitations

1. Keyboard behavior in the browser was exercised with synthetic key events; the native Escape of `<dialog>` was represented by calling `close()`. No test used a screen reader.
2. A compact sidebar does not scroll on its own (see ADR 0003).
3. Dropdown menus have no collision detection with the viewport.
4. `AppShell`, `SearchBox`, `Footer`, `PageHeader`, horizontal navigation and `Drawer` as a standalone component are not implemented. The third layout uses the right sidebar, one of the two options the specification allows.
5. Forms, tables, tabs and toasts are M3. The navigation has no router: the URL does not change.
6. RTL was written with logical properties but not tested.
7. No screenshot-based visual tests yet: the look was checked by computed styles and by eye.
8. Firefox remains untested.

## How to reproduce

```sh
./scripts/install-toolchain.sh
go test ./...
go run ./cmd/sopro build -title "Sopro Admin" -o dist/admin ./examples/admin
go run ./cmd/sopro size -budget-kb 500 dist/admin
go run ./cmd/sopro serve dist/admin   # http://127.0.0.1:8080
SOPRO_BROWSERS=chrome,safari SOPRO_RESULTS_DIR=$PWD/benchmarks/results \
  go test -tags browser ./tests/browser -v -count=1
```
