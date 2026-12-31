<p align="center"><img src="docs/assets/sopro-ui-logo.png" alt="Sopro UI" width="460"></p>

# Sopro UI

A lightweight, declarative Go UI framework for WebAssembly. TinyGo-first, reactive, highly customizable, and free of JavaScript framework dependencies.

Sopro is for management systems: administrative, commercial and industrial applications that people work in all day. Its defaults and its data grid look and work the part.

**[Open the tutor](https://soproui.github.io/sopro/)**, an interactive documentation written with Sopro itself: a tutorial, a page for each component with its capabilities live and most with a playground, and recipes for complete screens, in English, Spanish and Brazilian Portuguese. It installs as the Sopro Pocket Guide and is read without a network.

> **Status: v0.4, an experimental release of a research project.** The engine, a catalog of components for administrative applications, a router, an HTTP client, a command line, the documentation and a reference application exist and are tested in Chrome, Firefox and Safari. **No API here is stable**: anything may change before v1.0. The components have not been tried with a screen reader, and touch was emulated in a browser, not tried on a phone. Read the [known limitations](docs/limitations.md) before building on it.

```go
func Counter() ui.Component {
    count := reactive.NewSignal(0)
    return ui.HBox(
        ui.TextValue(count),
        ui.Button("Increment").OnClick(func() {
            count.Set(count.Get() + 1)
        }),
    ).Gap(8)
}
```

A component is a Go function that returns a tree. State is a signal, and what depends on it follows it; there is no virtual DOM, no template language and no build step other than the Go compiler.

## Small on the wire

An application pays for what it uses. What the browser downloads for each example, with Brotli, counting the WebAssembly binary, the JavaScript support files, the CSS and the HTML:

| Example | What it has | Transfer |
|---|---|---|
| [hello](examples/hello/main.go) | The counter above | 35.7 KB |
| [admin](examples/admin/main.go) | Three administrative layouts, a dialog, menus and themes changed at run time | 86.4 KB |
| [crud](examples/crud/main.go) | Routes, a paginated list, a validated form and a JSON API | 147.7 KB |
| [reference](examples/reference/main.go) | Sign-in, eight screens, three layouts, themes, a data grid with bulk actions and server-side autocomplete | 285.6 KB |
| [console](examples/console/main.go) | An administrative application: live charts, a lazy tree kept in the address, data grids, a properties drawer and a log | 245.6 KB |

`./scripts/check-budgets.sh` builds them and fails when one grows past its budget.

## What is in the box

| Area | Components |
|---|---|
| Layout | Rows, columns and grids with responsive properties, a spacing scale, stack, center, aspect ratio, scroll area and split pane |
| Display | Card, button and icon button, list, names and values, badge, chip, dot, avatar, alert, spinner, progress, skeleton, empty state, divider, accordion, line icons |
| Forms | Input, password, text area, select, joined options, checkbox, radio, switch, number, currency, masks, combobox and multi-select; fieldsets and sections; validation, also asynchronous, and a guard for unsaved changes |
| Dates and times | Calendar, and pickers for a date, a period, a month, a year and a time |
| Data | Table; data grid with pinned columns, selection, rows that expand, cards on a phone, column filters, totals, sorting by several columns, columns the user resizes and moves, filters and a menu in the titles, rows in groups with totals, cells and whole rows edited in place, a pager with numbered pages and CSV export; a data view that filters, sorts and pages rows in memory; a remote view over a list on a server; a tree that loads on demand; lists and grids with virtual rows; pagination; line, area, bar, pie, donut and radar charts and sparklines; a log viewer; a source viewer |
| Navigation | Tabs, stepper, dropdown, menu bar, context menu, menus inside menus, command palette and keyboard shortcuts |
| Overlays and feedback | Dialog, drawer on any edge, bottom sheet, floating window, popover, tooltip, toast, confirmation and a form in a dialog |
| Admin kit | Sidebar, app bar, navigation, breadcrumb, user menu, notification bell, the bottom navigation of a phone and workspace tabs, where each open screen keeps its state |
| Look | A theme of tokens changed at run time, light and dark schemes, ready-made themes and original line icons |
| Localization | One place for texts, dates and numbers; Brazilian Portuguese with its masks and document checks, and Spanish; the texts of the application in several languages, changed at run time |
| Platform | A splash screen with the real progress of the start, the state of the network, storage in the browser, and an application that is installed and works offline, written by the build |

## Packages

| Path | Contents |
|---|---|
| `reactive` | Typed signals, computed values, effects with explicit dependencies, batching and scopes |
| `dom` | Thin DOM access over `syscall/js`, with an in-memory twin for native tests |
| `core` | The component contract: mount, unmount, context, `If`, `Switch` and keyed `For` |
| `html` | Semantic HTML elements with events and reactive bindings |
| `ui` | The components, the layout, the theme and the locale |
| `ui/admin` | The admin kit |
| `ui/chart` | Line, area, bar, pie, donut and radar charts and sparklines in SVG, that follow their values and answer the pointer |
| `ui/icons`, `ui/themes` | Line icons, one function each, and ready-made themes: business, high contrast, square, rounded, dense |
| `splash` | The screen an application shows while it loads, written into the page by the build from a `splash.json` |
| `pwa` | Installing and working without a network: the manifest and the service worker the build writes from a `pwa.json`, and what the application knows of them |
| `network` | Whether the browser has a network, as a reactive value, and whether an address answers |
| `storage` | Boxes over memory, `localStorage` and `sessionStorage`, and a database in IndexedDB, with namespaces and versions |
| `locale/ptbr`, `locale/es` | What the components say, dates and numbers in Brazilian Portuguese and in Spanish |
| `i18n` | The texts of the application in several languages: JSON catalogs loaded on demand, plurals, and a change of language at run time |
| `router` | Client-side routes over the History API: parameters, redirects, guards, not-found |
| `client` | JSON requests with cancellation, a timeout and typed errors; `Resource`, a reactive asynchronous load; `Events`, a stream of server-sent events; upload with progress and download |
| `serve` | A handler that serves a build from a Go program, embedded in it or not |
| `json` | Reflection-free JSON with explicit codecs |
| `bridge` | The bootstrap script shipped with every app, without the parts the app does not use (vanilla JS) |
| `cmd/sopro` | `new`, `dev`, `build`, `serve`, `size`, `audit`, `generate`, `test`, `bench` and `version` commands |
| `docs/site` | The tutor |
| `examples` | `counter` (low-level baseline), `hello`, `layout`, `admin`, `crud`, `reference` (the reference application), `console` (an administrative application with data in memory) and `api` (the backend the last two talk to) |
| `benchmarks`, `tests/browser` | Engine benchmark and size probes; tests in real browsers (Chrome, Firefox, Safari) |

## Documentation

- **[The tutor](https://soproui.github.io/sopro/)**. To run it from a checkout: `go run ./cmd/sopro dev ./docs/site`.
- [Changelog](CHANGELOG.md), [known limitations](docs/limitations.md) and the [backlog](docs/backlog.md).
- [The roadmap of v0.4](docs/v0.4-roadmap.md): documentation, translations, working offline and a visual identity; [what it costs, measured](docs/benchmarks/v0.4.md), and [what changes for an application written for v0.3](docs/migrating-to-v0.4.md).
- [Where the project is and where it goes](docs/evolution-audit.md): what exists, measured, and the order of the work ahead. [How Sopro runs](docs/execution-model.md): the order of things between a value changing and the page showing it. For v0.3: [what was checked](docs/v0.3-audit.md) and [the order of the work](docs/v0.3-roadmap.md).
- [SOPRO-SPEC.md](SOPRO-SPEC.md): the full requirements, and the [architecture decision records](docs/adr).
- [wiki](wiki/getting-started.md): how the project works, its rules, decisions and plans, as an Obsidian vault for people and coding agents.
- [docs/design-system](docs/design-system/sopro-ui-design-system.md): the visual identity, with the FigCraft file and its boards (in Portuguese).
- [What the accessibility checks cover and what they do not](docs/accessibility.md).
- [The HTTP contract of the reference application](docs/reference-api.md).
- Reports of each milestone up to v0.1, with measured sizes and timings: [M0 feasibility](docs/m0-feasibility.md), [M1 core](docs/m1-core.md), [M2 theme and admin kit](docs/m2-theme-and-admin.md), [M3 data and forms](docs/m3-data-and-forms.md), [M4 tooling, documentation and accessibility](docs/m4-tooling-docs-and-accessibility.md), [M5 reference application](docs/m5-reference-application.md), [catalog: overlays, data grid and pickers](docs/catalog-overlays-grid-and-pickers.md), [the v0.1 release](docs/m6-experimental-release.md).

## Start an application

Requires Go 1.27 and [TinyGo 0.45.0](https://tinygo.org/getting-started/install/) on `PATH` (or its path in `SOPRO_TINYGO`). Node.js is not needed.

```sh
go install github.com/soproui/sopro/cmd/sopro@v0.4.8
sopro new myapp && cd myapp
sopro dev                             # rebuilds and reloads on save, http://127.0.0.1:8080
sopro build && sopro size             # production build into dist/, and what the browser downloads
```

Sizes in this document were measured with Binaryen 133 as TinyGo's `wasm-opt`; another version gives slightly different numbers.

## Try the examples

From a checkout. The script installs the pinned TinyGo and Binaryen into `.tools/`, verified by checksum (macOS arm64, Linux x86_64 and arm64); nothing is installed system-wide.

```sh
./scripts/install-toolchain.sh
go run ./cmd/sopro build -o dist/admin ./examples/admin
go run ./cmd/sopro size dist/admin
go run ./cmd/sopro serve dist/admin   # http://127.0.0.1:8080
```

The CRUD example and the reference application need their API, which also serves the application:

```sh
go run ./cmd/sopro build -o dist/crud ./examples/crud
go run ./examples/api/serve -dist dist/crud   # http://127.0.0.1:8080

go run ./cmd/sopro build -o dist/reference ./examples/reference
go run ./examples/api/serve -secured -dist dist/reference   # sign in with ana@example.com / sopro-demo
```

## Test

```sh
go test ./...                                    # native, on the in-memory DOM
go test -tags browser ./tests/browser -v         # Chrome headless; SOPRO_BROWSERS=chrome,firefox,safari for all three
./scripts/check-budgets.sh                       # size budgets and output audit
go run ./cmd/sopro bench                         # engine benchmarks in a real browser
SOPRO_MEASURE=start,heap go test -tags browser ./tests/browser -run TestMeasure -v   # how long each example takes to start, and what the tutor holds on to
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) and [SECURITY.md](SECURITY.md).

## License

MIT. See [LICENSE](LICENSE) and [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md).
