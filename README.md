<p align="center"><img src="docs/assets/sopro-ui-logo.png" alt="Sopro UI" width="460"></p>

# Sopro UI

A lightweight, declarative Go UI framework for WebAssembly. TinyGo-first, reactive, highly customizable, and free of JavaScript framework dependencies.

> **Status: v0.1, an experimental release of a research project.** The reactive core, components, layout, a token-based theme, an admin kit, a router, an HTTP client, forms, a data table and a data grid, overlays, pickers, a complete command line, documentation and a reference application exist and are tested in Chrome and Safari. **No API here is stable**: anything may change before v1.0. The components have not been tested with a screen reader or in Firefox. Read the [known limitations](docs/limitations.md) before building on it.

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

Built with TinyGo, this counter transfers 34.0 KB with Brotli, including the WebAssembly binary, the JavaScript support files, the CSS and the HTML. See [examples/hello](examples/hello/main.go). The [admin example](examples/admin/main.go), with three layouts, a dialog, menus and runtime theming, transfers 74.3 KB. The [CRUD example](examples/crud/main.go), with routes, a paginated list, a validated form and a JSON API, transfers 123.8 KB. The [reference application](examples/reference/main.go), with sign-in, eight screens, three layouts, themes, a data grid with bulk actions and server-side autocomplete, transfers 215.1 KB.

## What exists today

| Path | Contents |
|---|---|
| `reactive` | Typed signals, computed values, effects with explicit dependencies, batching and scopes |
| `dom` | Thin DOM access over `syscall/js`, with an in-memory twin for native tests |
| `core` | The component contract: mount, unmount, context, `If` and keyed `For` |
| `html` | Semantic HTML elements with events and reactive bindings |
| `ui` | Layout containers with responsive properties, a spacing scale, stack, center, aspect ratio, scroll area and split pane; theme and color scheme; card, button, badge, avatar, alert, spinner, progress, skeleton, accordion and tabs; dropdown, menu bar, context menu and menus inside menus, stepper, command palette and keyboard shortcuts, dialog, drawer, popover and tooltip; forms with validation, number, currency, combobox, multi-select, calendar and pickers for a date, a period, a month, a year and a time; table, data grid with column filters, totals, sorting by several columns columns the user resizes and moves and cells edited in place, CSV export, a data view that filters, sorts and pages rows in memory, lists and grids with virtual rows, tree, pagination, toast and confirmation |
| `router` | Client-side routes over the History API: parameters, redirects, guards, not-found |
| `client` | JSON requests with cancellation, typed errors and `Resource`, a reactive asynchronous load |
| `json` | Reflection-free JSON with explicit codecs |
| `ui/icons` | Original line icons, one function each |
| `ui/admin` | Sidebar, app bar, navigation, breadcrumb, user menu, notification bell and workspace tabs |
| `bridge` | The bootstrap script shipped with every app (vanilla JS) |
| `ui/themes` | Ready-made themes: high contrast, square, rounded, dense |
| `cmd/sopro` | `new`, `dev`, `build`, `serve`, `size`, `audit`, `test`, `bench` and `version` commands |
| `docs/site` | The tutor: tutorial, component playgrounds and recipes, written with Sopro |
| `benchmarks` | Engine benchmark and size probes per API family |
| `examples` | `counter` (low-level baseline), `hello`, `layout`, `admin`, `crud`, `reference` (the reference application) and `api` (the backend the last two talk to) |
| `tests/browser` | Real-browser tests (Chrome headless, Safari) |

## Documentation

- [The v0.1 release report](docs/m6-experimental-release.md): what was delivered, measured results and what was not verified.
- [Known limitations](docs/limitations.md), the [backlog](docs/backlog.md) and the [changelog](CHANGELOG.md).
- [SOPRO-SPEC.md](SOPRO-SPEC.md): the full requirements.
- Reports with measured sizes, timings and known limitations: [M0 feasibility](docs/m0-feasibility.md), [M1 core](docs/m1-core.md), [M2 theme and admin kit](docs/m2-theme-and-admin.md), [M3 data and forms](docs/m3-data-and-forms.md), [M4 tooling, documentation and accessibility](docs/m4-tooling-docs-and-accessibility.md), [M5 reference application](docs/m5-reference-application.md), [catalog: overlays, data grid and pickers](docs/catalog-overlays-grid-and-pickers.md).
- [The HTTP contract of the reference application](docs/reference-api.md).
- [What the accessibility checks cover and what they do not](docs/accessibility.md).
- **The tutor**, an interactive documentation written with Sopro: a step-by-step tutorial, a playground for every component (change a property, watch the component and its code follow) and recipes for complete screens. Run it with `go run ./cmd/sopro dev ./docs/site`; the `Pages` workflow publishes it on GitHub Pages.
- [Architecture decision records](docs/adr).

## Start an application

Requires Go 1.27 and [TinyGo 0.45.0](https://tinygo.org/getting-started/install/) on `PATH` (or its path in `SOPRO_TINYGO`). Node.js is not needed.

```sh
go install github.com/soproui/sopro/cmd/sopro@v0.1.0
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
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) and [SECURITY.md](SECURITY.md).

## License

MIT. See [LICENSE](LICENSE) and [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md).
