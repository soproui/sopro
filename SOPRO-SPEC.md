# Sopro UI — Technical and product specification

**Version:** 0.4 — documentation, internationalization and offline  
**Date:** 26/12/2026  
**Status:** research project; v0.3.0 released and v0.4 in preparation, experimental, no stable API  
**Proposed license:** MIT  
**Working name:** Sopro UI — availability of trademark, domain and repository not yet verified.  
**Tagline:** Write Go. Ship less.

## Decision history

- v0.1 (23/12/2026): initial architecture, TinyGo-first, declarative UI, headless, composable admin panel.
- v0.2 (24/12/2026): definitive decision not to integrate Inertia or JavaScript frameworks/libraries; own navigation and reactivity in Go; asynchronous APIs; DOM bridge in minimal native JavaScript; performance budget from the proof of concept onward; enterprise catalog mandatory for the v1.0 line.
- v0.3 (25/12/2026): v0.1.0 released. The state of every part of this specification is tracked in [docs/evolution-audit.md](docs/evolution-audit.md) (implemented, partial, absent, with measured sizes) and what is known not to work in [docs/limitations.md](docs/limitations.md). Sections 3 to 13 describe the target; where they and those two documents disagree about what exists today, the documents are right. Added: the rules of section 17.
- v0.4 (26/12/2026): the tutor is the product of the version, in three languages, behind a real splash screen, installable and read offline as the Sopro Pocket Guide. What it needed became packages for applications: `i18n`, `network`, `storage`, `pwa`, a boot loader in every application. Sopro is stated to be for management systems, and its default look and its data grid follow that. No Node.js and no JavaScript library, still. SQLite, the origin private file system and synchronization were left for v0.5. Added: sections 18 and 19. The steps, with what each decided and what it left out, are in [docs/v0.4-roadmap.md](docs/v0.4-roadmap.md).

## 1. Vision

Sopro is a Brazilian open source framework for developing interactive, responsive, enterprise web applications entirely through a declarative API in Go. The application code runs in the browser compiled to WebAssembly. The frontend consumes APIs from any backend, including Laravel, Goravel, conventional Go, Rust and Java.

Its goal is to combine productivity, visual freedom and low execution cost, especially for SaaS, ERPs, CRMs, dashboards and administrative systems. The functional breadth of mature libraries such as MudBlazor serves as product inspiration, but the project will have original implementation, API, documentation, components and visual identity. No third-party code or asset will be copied without respecting its license and its attributions.

Personal, independent research project for 2027, with no commercial obligation. Possible future uses do not condition the architecture or the decisions of the project.

## 2. Principles and limits

The terms MUST, MUST NOT and MAY indicate a mandatory requirement, a prohibition and an option, respectively.

- **WASM-first and TinyGo-first:** TinyGo is the priority compilation target. The conventional Go compiler MAY be kept as a secondary target, provided that its maintenance is justifiable.
- **Declarative Go:** the developer MUST NOT need to write JavaScript, TypeScript, Razor, JSX or a custom template language.
- **Minimal, own JavaScript:** exclusively native JavaScript (Vanilla JS) in the infrastructure required for WASM initialization and browser integration, in addition to the compiler's official support. All application logic, reactivity, routing and components MUST remain in Go. Do not promise literally zero JavaScript in the browser.
- **Absolute independence from JS frameworks:** do NOT use, embed or require Inertia, HTMX, Alpine.js, React, Vue, Angular, Svelte, SolidJS, jQuery or any third-party JavaScript framework/library. No Inertia adapter will be developed. Do not include Bootstrap or Tailwind as a visual foundation. External testing tools may exist only in the engineering environment, never as distributed dependencies nor as a prerequisite for compiling an application.
- **API-oriented SPA:** the frontend controls pages and interactions; the server delivers data, not HTML fragments for partial swapping. REST/JSON first; alternative protocol only through optional adapters.
- **Complete enterprise components:** the stable line needs to cover what is necessary to create an administrative system from start to finish, without depending on another UI toolkit.
- **Real DOM:** generate semantic HTML and real CSS; do not draw the whole interface in Canvas or WebGL.
- **Lightness:** optional features must not be included in the core for convenience. Measure before optimizing.
- **Composition:** any container must accept arbitrary components, including third-party components and components of the application itself.
- **Independent styling:** no theme, palette, font, CSS library or appearance must be mandatory.
- **Backend autonomy:** no mandatory dependency on Laravel, Goravel, a database or a specific RPC protocol.
- **Static distribution:** the application must be able to be hosted as static files on an HTTPS server or CDN, with suitable route configuration.
- **Accessibility and internationalization:** preserve semantics, keyboard navigation, focus, languages and locale formatting.
- **No mandatory dependency on Node.js/NPM** to create, compile and serve an application.

### Out of initial scope

Complete backend, ORM, authentication as an identity server, desktop runtime, graphics engine, visual editor, SSR/hydration, template language and own compiler. Inertia, JavaScript framework dependencies and navigation based on HTML fragments from the server are outside the architecture, not just outside the MVP. PWA/offline, advanced charts and RPC integration come in after validation of the core. Do not promise superiority over Blazor or JavaScript frameworks without evidence.

## 3. Architecture

```text
Go application
   │
   ├── ui / ui/admin (optional components)
   ├── router / client / theme (optional packages)
   │
   └── core (composition, state, lifecycle and scheduler)
          │
          └── dom (renderer and events)
                 │
                 └── bridge (own Vanilla JS + WASM support)
                        │
                        └── DOM + CSS + Web APIs

Go/TinyGo ──compilation──> app.wasm
Native Go CLI ──packaging──> HTML + CSS + WASM + minimal JS
```

### 3.1 Proposed packages

| Package | Responsibility |
|---|---|
| core | Component contract, mounting, lifecycle, runtime and context |
| reactive | Typed signals, computed, effects, batch and disposal |
| dom | Browser interface, rendering, operations and events |
| html | Low-level semantic HTML elements |
| ui | Structural components and reusable widgets |
| ui/admin | Optional administrative blocks and structures |
| theme | Tokens, variants, themes and style rules |
| router | SPA navigation and parameters |
| client | HTTP client, reactive data and optional cache |
| storage | Browser storage adapters |
| cmd/sopro | Native CLI, scaffolding, build, dev and diagnostics |
| examples | Real demonstration applications |
| benchmarks | Comparable scenarios, scripts and published results |

Dependencies must point from the upper layers to the lower ones. Core and reactive do not import UI, admin or theme. The reactive logic must be testable in native Go without a browser. Environment interfaces are isolated to allow mocks and tests. Do not introduce separate Go modules without need; the initial separation is by package.

## 4. Declarative contract

The application declares the structure of an interface using Go functions and typed options. Mounting creates the DOM elements, binds the reactive resources and returns a disposable identifier/handle. A component is a reusable description/factory; its mounted instance has its own identity and state. The same description can be mounted more than once without inadvertently sharing local state.

The API must offer:
- positional children and composite containers;
- named slots when semantically useful (Header, Body, Footer etc.);
- custom functions that return components;
- typed properties and events;
- controlled references to elements when necessary;
- lists with stable keys and conditional branches;
- dependency context and resource cleanup.

Example of the desired ergonomics (Go pseudocode; signatures not yet published):

```go
func MetricCard(label, value string) ui.Component {
    return ui.Card(
        ui.VBox(
            ui.Text(label).Muted(),
            ui.Heading(value),
        ).Gap(8),
    ).Padding(16)
}

func Dashboard() ui.Component {
    return ui.VBox(
        ui.Heading("Dashboard"),
        ui.Grid(
            MetricCard("Clientes", "248"),
            MetricCard("Pedidos", "126"),
            MetricCard("Receita", "R$ 48 mil"),
        ).Columns(1).SM(ui.Columns(2)).LG(ui.Columns(3)).Gap(16),
        CustomersTable(),
    ).Gap(24)
}
```

The public API must remain idiomatic, with generics only where they bring useful typing, avoiding reflection and unnecessary stringly typed configuration.

## 5. Reactive engine and rendering

### 5.1 Initial strategy

No full Virtual DOM and no global reconciliation on every change. Mount the initial tree once and bind reactive expressions directly to texts, attributes, properties, styles or dynamic regions. Structural changes use localized reconciliation with stable keys.

- Signal[T]: read, write, subscription and configurable comparison when necessary.
- Computed[T]: traceable dependencies and consistent evaluation.
- Effect: subscription and execution with cancellation.
- Batch: groups multiple changes and avoids redundant updates.
- Scope: ownership of listeners, subscriptions, timers, JS callbacks and effects.
- Scheduler: update queue, deduplication, ordering and protection against cycles.
- For/If: localized update, preserving identity, focus and state when possible.

Start with explicit dependencies, simple to test and compatible with TinyGo; evaluate automatic tracking only if the benefit outweighs the complexity. Do not assume that goroutines mean parallelism in the browser. Heavy work may use optional workers, after measurement.

```go
func Counter() ui.Component {
    count := reactive.NewSignal(0)
    return ui.HBox(
        ui.TextValue(count),
        ui.Button("Incrementar").OnClick(func() {
            count.Set(count.Get() + 1)
        }),
    )
}
```

### 5.2 DOM and bridge

Initially implement a simple, own bridge, without dependencies, using syscall/js if compatible with the chosen TinyGo version and the JavaScript support required by the compiler. The bridge exposes createElement, textContent, attributes, properties, classes, insertion/removal and events. Evaluate batched calls and event delegation with benchmarks; do not build a complex binary protocol without demonstrated need.

Responsibilities of the bridge: initialize the WASM; access DOM, History, Fetch, clipboard and storage as requested; forward events with the minimum of data; register/release callbacks; return asynchronous results to Go. No JavaScript router, Virtual DOM, state manager, widget library or business rule. Components, declarative rendering and decisions about which operations to apply to the DOM stay in Go.

- Do not use innerHTML with untrusted data.
- Separate properties from attributes; handle inputs, focus, selection, IME composition and events correctly.
- Support SVG when appropriate.
- Release callbacks and listeners on unmount; interrupt pending operations tied to the instance.
- Do not keep a continuous render loop with a static UI.
- Preserve scroll and focus in updates that do not remove the element.
- The bridge layer must be internally replaceable and have a documented contract.
- Text, semantic HTML, CSS and layout are the responsibility of the browser.

### 5.3 AJAX and partial update — without HTMX or Inertia

Normative flows:

1. **Local interaction:** click, keyboard or touch → bridge → Go handler → signal → Go scheduler → specific DOM operations → browser. There is no HTTP request and no global rebuild of the page.
2. **Remote interaction:** Go handler → asynchronous HTTP client → Fetch → JSON API → typed deserialization in Go → change of signals → localized DOM patch. The server does not return HTML fragments to replace the interface.
3. **Navigation:** Go router → History API through the bridge → mounting/unmounting of the page → data fetching, if necessary. Loading, error and cancellation are explicit states.

The functional equivalent of HTMX's partial swap happens on the client, through reactivity, and not through the insertion of HTML from the server. Allow AJAX calls without blocking browser events; cancel obsolete requests, ignore out-of-order responses and keep the interface responsive. Test that local clicks do not trigger traffic and that the filter selector changes only the dependent regions. The developer does not need to write JavaScript.

## 6. Layout and composition

| Component | Semantic implementation |
|---|---|
| Box / Container | Generic container with dimensions and spacing |
| HBox / VBox | Horizontal / vertical Flexbox |
| Grid | CSS Grid, columns, rows, span and breakpoints |
| Flex / Spacer | Alignment, distribution, grow, shrink and fill |
| Stack | Overlay with positioning control |
| ScrollArea | Scroll region and keyboard access |
| SplitPane | Adjustable and accessible split |
| AppShell | Application layout structure without mandatory positions |

Every container allows arbitrary nesting: HBox inside Grid, Grid inside VBox, cards containing forms, tabs containing other layouts and so on. Children can come from other modules.

Properties: Width, Height, Min/Max, Grow, Shrink, Gap, Padding, Margin, Align, Justify, Wrap, Overflow, GridSpan, Position and responsive properties. Use explicit CSS units when applicable. Mobile-first breakpoints must generate CSS classes/rules, not depend on Go recalculation on every resize. Media/container queries when pertinent. Allow arbitrary CSS and HTML via an explicit escape hatch.

## 7. Declarative admin panel — central requirement

Do not offer only a rigid administrative template. Offer a kit of independent pieces that the developer can assemble, extend, reposition or replace. The AppShell is optional and can be built with the same public HBox, VBox and Grid.

### 7.1 Blocks

AppBar, Sidebar, NavigationMenu, NavGroup, NavItem, Breadcrumb, SearchBox, IconButton, NotificationBell, Badge, Avatar, UserMenu, Dropdown, Drawer, Divider, Spacer, Footer, Content and PageHeader.

- Sidebar: left/right, expanded, compact with icons only, or hidden; configurable width; groups, levels, active indicator, shortcuts and independent scrolling.
- Mobile: sidebar convertible into a drawer with overlay, focus, closing by Escape and focus return. Topbar and sidebar must not cause page overflow.
- AppBar: fixed, sticky or static; accepts arbitrary content; can be omitted.
- NotificationBell and UserMenu: standalone widgets, positionable in the topbar, top/bottom of the sidebar, footer or another region.
- Avatar: image, initials, fallback and optional menu. No mandatory location.
- Menu state: signal controllable by the app; optional preference persistence, without storing credentials.
- Actions, navigation and counts are controlled by the app. Menu visibility is not backend authorization.
- Shell does not depend on a specific theme.

### 7.2 Example of composition by the application itself

```go
func AdminLayout(body ui.Component) ui.Component {
    collapsed := reactive.NewSignal(false)

    return ui.HBox(
        admin.Sidebar(
            ui.VBox(
                Brand(),
                admin.NavMenu(
                    admin.NavItem("Dashboard", "/"),
                    admin.NavItem("Clientes", "/clientes"),
                    admin.NavGroup("Financeiro",
                        admin.NavItem("Receitas", "/receitas"),
                        admin.NavItem("Despesas", "/despesas"),
                    ),
                ),
                ui.Spacer(),
                admin.UserMenu(CurrentUser()),
            ).Grow(1),
        ).Collapsed(collapsed).MobileDrawer(),

        ui.VBox(
            admin.AppBar(
                ui.IconButton("menu").Label("Alternar menu").
                    OnClick(func() { collapsed.Set(!collapsed.Get()) }),
                admin.Breadcrumb(),
                ui.Spacer(),
                admin.SearchBox(),
                admin.NotificationBell(UnreadCount()),
            ),
            admin.Content(body).Grow(1),
        ).Grow(1),
    ).MinHeight(ui.VH(100))
}
```

The developer can move UserMenu to AppBar, remove the bell, add a right sidebar or use horizontal navigation without changing the core. The documentation panel of Sopro itself must use Sopro when the MVP is functional, proving the composition in a real application.

### 7.3 Specific acceptance criteria

Build three variations using the same components and without changing internal code:
1. Sidebar on the left, avatar at the bottom and bell in the top bar.
2. Compact sidebar, avatar and notifications in the top bar.
3. Horizontal navigation or sidebar on the right, with a collapsible menu on mobile.

The same content must remain navigable, responsive, accessible and free of listener leaks after route and mount switches.

## 8. Design system and visual freedom

Separate behavior, structure and presentation. Provide unthemed (headless) primitives, components styled by default and full customization via tokens, typed options and CSS. The default design is original, minimalist and enterprise-oriented; do not reproduce third-party interfaces exactly.

### Tokens

Semantic colors (primary, surface, foreground, muted, border, danger, success, warning), fonts, sizes, weights, spacing, radii, borders, density, shadows, transition duration, z-index and breakpoints. Define stable names for CSS custom properties and documented visual states.

### Customization

```go
theme := ui.NewTheme().
    Primary("#00726e").
    FontFamily("system-ui, sans-serif").
    BorderRadius(6).
    BorderWidth(1).
    Density(ui.Compact)

ui.SetTheme(theme)

ui.Button("Salvar").Variant(ui.Primary).
    BorderRadius(12).Class("save-button")
```

```css
:root {
    --sopro-primary: #00726e;
    --sopro-background: #fff;
    --sopro-foreground: #18181b;
    --sopro-border: #e4e4e7;
    --sopro-font-family: system-ui, sans-serif;
    --sopro-radius-md: 8px;
}
```

Changing colors, fonts, borders and density at runtime must happen through CSS, without recompiling WASM. Allow local overrides, themes scoped by region, manual/system dark mode and reduced-motion preference. System fonts initially; external fonts and icon packs optional. Export base CSS, per-component CSS and stable override mechanisms. Selective style import can start out explicit; build automation only after measurement. Test whether the CSS of unused widgets stays out of the distribution. Tailwind/Bootstrap are optional, never requirements.

## 9. Enterprise catalog and component phases

Sopro must not be limited to a small set of primitives: the product goal is to allow building complete systems (ERP, CRM, SaaS, dashboards, financial management, inventory and administration) with official components. Delivery is progressive, without importing all components into the initial runtime.

**P0** = foundation/MVP; **P1** = mandatory catalog for the stable enterprise v1.0 line; **P2** = later specializations. P1 does not imply implementing everything in 2027. Each family can have independent releases and variants; do not create dozens of trivial wrappers just to increase the count.

| Family | P0 — MVP | P1 — complete enterprise | P2 — specializations |
|---|---|---|---|
| Layout | Box, HBox, VBox, Grid, Flex, Spacer, Container | Stack, ScrollArea, SplitPane, Divider, Responsive, AspectRatio, Toolbar, Accordion | Resizable/docking layout |
| Typography | Text, Heading, Link, Code | Label, Paragraph, List, DescriptionList, Truncate, CopyText | Safe rendered Markdown |
| Actions | Button, IconButton, ButtonGroup | ToggleButton, SplitButton, DropdownButton, LoadingButton | Command palette |
| Forms | Form, Field, Input, TextArea, Checkbox, Radio, Select, Switch | NumberInput, CurrencyInput, PasswordInput, MaskedInput, SearchInput, Autocomplete, Combobox, MultiSelect, RadioGroup, CheckboxGroup, Slider, RangeSlider, DatePicker, DateRangePicker, TimePicker, DateTimePicker, FileInput, FileUpload, ColorPicker, TagInput | RichText, SignaturePad, dynamic form |
| Navigation | Tabs, Sidebar, NavMenu, NavItem, Breadcrumb, Pagination | AppBar, NavGroup, Menu, MenuItem, ContextMenu, Stepper, Drawer, BottomNavigation, TreeView | Advanced hierarchical navigation and global shortcuts |
| Data | Table, DataList, EmptyState | DataGrid, VirtualList, sorting, filters, local/remote pagination, selection, batch actions, row expansion, resizable/reorderable columns, inline editing, basic grouping, optional CSV export | PivotGrid, advanced groupings, spreadsheet |
| Display | Card, Avatar, Badge | Chip, Tag, AvatarGroup, StatCard, Timeline, Image, Progress, Rating | Specialized media |
| Feedback | Alert, Dialog, Spinner, Toast | ConfirmDialog, Snackbar, Skeleton, ProgressBar, Tooltip, Popover, Banner, ErrorState, LoadingOverlay | Advanced feedback center |
| Admin | Sidebar, AppBar, UserMenu, NotificationBell, Content | AppShell, PageHeader, Footer, NavGroup, SearchBox, NotificationPanel, WorkspaceSwitcher, login and session components, compact/mobile menu | Specialized panels |
| Visualization | Indicators, chart adapter | line, bar, area, pie/donut and series charts; legend and tooltip; Calendar, Kanban | Gantt, heatmap, maps and scientific visualizations |
| Interaction | focus, basic shortcuts, keyboard, disabled states | DragDrop, SortableList, Clipboard, Hotkeys, Resizable, debounce | Highly specialized interactions |

The term component includes composite widgets, behavior primitives and utilities when it makes sense. Avoid duplicating components with small variations: Variant, Size, Density, Slots and typed options give flexibility without unnecessarily enlarging the API.

### 9.1 Mandatory cross-cutting features

- Typed forms: two-way binding, per-field/global validation, configurable masks, server errors, dirty/touched/disabled/read-only states, reset and asynchronous submit; accessibility through labels and messages associated with the field.
- Data: pagination, filters and sorting with typed contracts; large lists use on-demand virtualization; handling of empty, loading, error and UI permissions.
- Overlays: focus management, Escape, scroll lock when necessary, stacking and responsive positioning.
- Internationalization: translations, formatting of dates, currencies and numbers, RTL support when applicable; do not embed all languages in the bundle.
- Icons: individual SVGs, optional or supplied by the developer, with no mandatory third-party library; accessible labels for icon-only.
- Accessibility, keyboard and theme: acceptance requirement per component, not a later feature.
- Extensibility: slots, arbitrary children, events, local styles and tokens; custom components can be built using the same public API.
- Independent backend: widgets receive data, callbacks and signals; they do not know specific endpoints, ORM or authentication of an application.

### 9.2 DataGrid as a differentiator

The enterprise DataGrid will be a first-class component, with declarative configuration of typed columns, slot-based rendering, selection, per-row/batch actions, server-side pagination, search, filters, sorting, inline editing, virtualization and loading/error states. Implement incrementally: simple Table → paginated DataGrid → virtualization → editing and grouping. Do not mount tens of thousands of rows in the DOM; do not download the whole dataset by default when the server can paginate.

### 9.3 Completeness criterion

Before the stable v1.0, build a reference application containing login, panel, profile, notifications, master/detail record screens, filters, paginated table, editing, deletion with confirmation, forms with complete fields, upload, reports and dashboard, theme switching, responsive menu and handling of API failures. The application must use Sopro's public components without any other UI/JS library. Test all critical flows by keyboard and on mobile and desktop screens.

### 9.4 Implementation rules per component

Each component must document props, events, composition, accessibility, theming, empty/loading/error states when applicable and verifiable examples. Complex components must have keyboard, focus and responsive layout tests. Measure the incremental cost of WASM, CSS and DOM; keep optional dependencies in separate packages and avoid global registries that prevent dead code elimination. The catalog does not authorize bloating the core or loading unused features. Quality precedes quantity.

## 10. Data, navigation and integration

- Own SPA router in Go: History API through the bridge, parameters, query, links, 404 route, redirection, UI guards and integration with the static server's fallback. No Inertia and no external JavaScript routers.
- HTTP: use the browser's Fetch through an adapter; asynchronous requests, cancellation, status, errors and typed deserialization. Validate JSON/HTTP compatibility with TinyGo in the proof of concept; use code generation or explicit codecs if needed.
- Optional Resource/Query: loading/success/error states, bounded cache, invalidation, deduplication and cancellation; no automatic attempt to retry mutations without an explicit decision.
- OpenAPI client generated in the future; REST/JSON as the first integration. SSE, WebSocket and ConnectRPC as later adapters.
- Session and permissions are the responsibility of the backend. Document integration through secure session cookies or tokens according to the chosen backend; do not embed secrets in the WASM. Handle CORS/CSRF according to the authentication model.
- PWA/offline: later, with an optional service worker and an explicit update/cache policy. No automatic persistence of sensitive enterprise data.

## 11. Build, CLI and distribution

Native Go CLI, with TinyGo installed and its version pinned for reproducible builds. Compilation in CI and locally, without a mandatory Node toolchain. No dependency on a JavaScript framework/library in the final artifact; only minimal own scripts and the compiler's runtime/support.

```text
sopro new meu-app   # Scaffold
sopro dev          # Server + rebuild + reload
sopro build        # Production
sopro test         # Tests
sopro bench        # Benchmarks
sopro size         # Size report
```

Expected output:
```text
dist/
  index.html
  assets/app.<hash>.wasm
  assets/runtime.<hash>.js
  assets/bridge.<hash>.js
  assets/styles.<hash>.css
  static/…            # the application's images and fonts, when it has any
```

The build uses the JS support corresponding to the compiler version; serve WASM with the correct MIME type. Generate assets with a hash, immutable cache for the versioned ones, HTML with appropriate updating, optional Brotli/Gzip compression depending on the server. Development uses full reload initially; hot reload with preserved state is not an initial requirement. Do not promise dynamic splitting of the WASM before testing feasibility. Optional packages and dead code elimination must be evaluated on the real binary.

## 12. Performance and validation criteria

### Experimental budget

| Scenario | Initial compressed transfer target |
|---|---:|
| Hello + counter | <= 100 KB |
| CRUD with form, table and navigation | <= 300 KB |
| Dashboard/admin | <= 500 KB |

Measure the sum of initial HTML, WASM, JavaScript and CSS under the same compression. Do not include images, external fonts or API data in these values; measure those items separately and also publish the raw total and the transferred total. Targets are a research hypothesis, not a guarantee. If they are unfeasible, document the cause and revise the budget explicitly, without omitting results.

### Performance rules from the first commit

- Measure and version a baseline in M0, record the impact per change and compare equivalent TinyGo/Go builds.
- Require zero JavaScript frameworks/libraries in the distributed product; audit the composition of all artifacts and dependencies.
- Separate budget for WASM runtime, JS bridge/runtime, CSS and HTML; measure the incremental cost of each widget family, not just the size of an isolated package.
- Test the elimination of unused components and styles with two applications of different sizes; do not automatically register all widgets.
- Avoid reflection, unnecessary serialization and excessive allocation in hot paths; use batched DOM operations only when a benefit has been measured.
- Do not create polling or a render loop at rest; async and cancellation for I/O; virtualized lists and pagination for large data.
- Use native CSS for responsiveness and animations; avoid per-frame WASM executions without need; respect reduced motion.
- Do not introduce a dependency, cache, worker or complex optimization without an ADR, a benchmark and a justifiable benefit. Performance includes accessibility and correctness: do not sacrifice these properties to obtain better numbers.

Metrics: raw/Brotli/Gzip size; startup time, cold/warm load, INP/event latency, update of one cell, list rendering, CPU usage at rest, memory and growth under repeated navigation. Monitor frames during scroll and record p50/p95 with a fixed environment. Aspirational target of a local update within one 60 Hz frame on reference hardware. The future DataGrid must demonstrate a dataset of 100 thousand records with virtualization (not 100 thousand mounted elements); also test server-side pagination.

### Public comparison suite

Implement the same scenarios, data and UX in Sopro/TinyGo and Sopro/Go; in the future Blazor WASM + MudBlazor, React, Svelte and others. Pin versions, production build, compression, device/browser, network and cache. Publish reproducible scripts, median results and variability. Do not infer general superiority from a hello world. DOM and startup speed must guide the decisions, not the assumption that WASM is always faster.

### Compatibility gate

The proof of concept must compile with the chosen TinyGo version and run in real Chromium, Firefox and Safari or a suitable environment. Test generics, signals, bridge, callbacks, JSON, Fetch, lifecycle, keyboard and disposal. Record limitations and the exact version. Use conventional Go as a comparison, not as a silent escape from the TinyGo-first goal.

## 13. Testing and quality strategy

- Native unit tests: reactive, properties, scheduler and lifecycle.
- WASM tests in the browser: mount/remove, signal changes, keyed lists, events, forms, focus and IME.
- Integration tests: route, example API, errors, cancellation and navigation.
- Automated and manual accessibility tests, keyboard and screen reader.
- Visual tests: light/dark theme, 0 and rounded borders, fonts, density, breakpoints and three admin layouts.
- Memory tests: mount/unmount cycles, repeated routes and lists; no unbounded growth.
- Rendering security tests: data with markup treated as text.
- CI: TinyGo compilation, native test, automated browser and size budget. Relevant regressions block the release or require justification.
- Auditable dependencies, minimal scope, SPDX/third-party notices when applicable. Public documentation and examples with original code.

## 14. Incremental plan for 2027

| Milestone | Deliverable and gate |
|---|---|
| M0 — January | TinyGo hello/counter, Go comparison, DOM bridge, initial metrics and ADR |
| M1 — February/March | Signals, mount/unmount, events, composition, HTML, HBox/VBox/Grid and tests |
| M2 — April/May | Tokens, selective CSS, first widgets and declarative admin layouts |
| M3 — June/July | Router, Fetch/JSON, forms, CRUD, paginated table, API integration |
| M4 — August/September | CLI, documentation using Sopro, accessibility, benchmarks and themes |
| M5 — October/November | Reference application with three admin layouts, Laravel or Go API and comprehensive tests |
| M6 — December | Experimental release v0.1, public results, limitations and backlog |
| P1 — after MVP, revisable schedule | Complete enterprise catalog, reference application, documentation, performance audit; v1.0 only after the completeness criteria |

The schedule is a revisable hobby forecast, not a promise. Do not expand the catalog before the core and performance gates are approved.

## 15. Definition of done for the first MVP

- [ ] Counter compiled by TinyGo and served as WASM, with no JavaScript written by the app.
- [ ] Arbitrary components nested with HBox/VBox/Grid, responsive layouts and keyed list.
- [ ] Signals update localized elements without global rebuild and dispose of subscriptions.
- [ ] Forms, basic validation, accessible dialogs and paginated table.
- [ ] Dashboard/CRUD via a real example API, with loading, error and cancellation.
- [ ] Three admin panel variations defined only by public composition.
- [ ] Change color, font, borders and theme without recompiling WASM.
- [ ] Layouts pass keyboard, focus, mobile and desktop testing.
- [ ] Static build without mandatory Node, documented selective CSS, essential CLI commands and automated verification of the absence of JavaScript frameworks/libraries.
- [ ] Routing, AJAX/Fetch and local patches done by the Go engine, without Inertia, HTMX or partial HTML from the server.
- [ ] Reproducible benchmarks and measured budget, including known limitations.
- [ ] MIT license, README, documentation and dependency notices.
- [ ] No commercial use assumed; integration with real products only after a stability and security review.

## 16. Instructions for starting development

This specification is the source of requirements. Do not implement the entire catalog in a single task. P0 precedes P1; the v1.0 line requires the enterprise catalog, but each step must preserve the performance budget and independence from third-party JavaScript.

1. Check the installed tools and choose pinned versions of Go and TinyGo after a compatibility test. Do not guess current versions.
2. Create the repository with the working name, README, MIT LICENSE, minimal directories and an ADR on compilation and bridge. Use the authorship defined by the maintainer; do not invent a repository organization.
3. Implement M0: minimal app with an interactive counter. Serve it in a real browser, measure raw and compressed size, latency and disposal. Compare with conventional Go.
4. Deliver a feasibility report, automated tests, reproducible commands and a list of real incompatibilities.
5. Only after approval of M0 implement M1 and freeze the initial contracts. Relevant change proposals must be documented in ADRs with alternatives and trade-offs.
6. At each step, preserve TinyGo-first, check size and tests before advancing, avoid dependencies without justification and update the specification according to approved decisions.

**Pending decisions:** definitive name and domain, toolchain versions, final public API, signals implementation (explicit initially), optimal bridge approach, JSON codecs, measured performance budget and definitive visual identity. Do not present API examples or targets from this specification as already implemented functionality.

## 17. Rules for the evolution after v0.1

These rules were added after the first release and bind every later change.

- **State is declared, not implied.** Each feature is one of: implemented, partial, experimental, planned. The catalog table of [docs/evolution-audit.md](docs/evolution-audit.md) holds the current state and MUST be updated in the same change that alters it. Nothing planned may be described as existing, in this document, in the tutor or in the README.
- **Done means**: implemented, built with TinyGo, exercised in a real browser, with tests, a tutor page with a working playground, accessibility considered and stated, and its cost measured against the baseline. A stub, an empty interface or a mock is not a delivery.
- **Size is measured per family.** A new family of components comes with a size probe in `benchmarks/sizes`. A regression of an existing budget is investigated and either fixed or justified in the changelog.
- **One binary.** An application is one WebAssembly file; TinyGo cannot load code on demand. Optional features are separate packages or separate constructors, removed at build time when unused. Do not describe this as lazy loading.
- **Optional by construction.** Charts, locale data, masks for one country's documents and every specialized module live outside `ui` and are never imported by it.
- **Native first.** An HTML element or CSS feature that does the job is used before Go code, and Go code before bridge code. Every function added to the bridge is listed, with its purpose, in the audit.
- **Engine changes follow numbers.** A change to `reactive`, `dom`, `core` or `html` needs a benchmark that shows the problem before it and the gain after it, and an ADR when it changes a contract.
- **Static files** of an application (images, fonts, documents) are copied from the package's `static` directory. They are the only files in a build that Sopro does not generate, they run nothing, and `sopro audit` enforces both.
- **Breaking changes** are allowed before v1.0 when justified, and are listed under "Changed" in the changelog with what to do about them.

## 18. Documentation, internationalization and offline (v0.4)

This section is the contract of what v0.4 added. What each part costs and what it does not do are in [docs/v0.4-roadmap.md](docs/v0.4-roadmap.md), [docs/limitations.md](docs/limitations.md) and [docs/benchmarks/v0.4.md](docs/benchmarks/v0.4.md).

### 18.1 What Sopro is for

Sopro is for management systems: administrative, commercial and industrial applications that people work in all day. It is not a framework for sites. The default theme, the density of the controls and the data grid MUST look and work like part of such a system without any configuration: neutral colors, small corners, firm lines, numbers that line up. The primary color stays one token, which is the identity of each application. Freedom of look (section 8) is kept: everything is a token or a class that a stylesheet changes without building again.

### 18.2 The tutor

- The tutor (`docs/site`) is an application written in Sopro and is the reference application of the version. Its pages come from one catalog: the menu, the breadcrumbs, previous and next, the routes and the search index are read from it, and an address that existed keeps working.
- A page of a component shows it working, with a playground whose code changes with the properties chosen.
- Code is shown on a dark background in both color schemes, colored by kind of word by a tokenizer that is part of the tutor (`internal/highlight`: Go, JSON, HTML, CSS, shell, SQL and JavaScript), and is copied exactly as it was written.
- The search covers titles, sections, properties and text, ignores accents, opens with Ctrl+K or Cmd+K and works without a network, over an index the repository writes (`docs/site/indexer`), one for each language.

### 18.3 Internationalization

- Package `i18n` holds the language of the application: catalogs in JSON asked for when needed, namespaces, a fallback language, interpolation, plurals, the language of the browser, a choice that is kept, and a change at run time. A text made with `i18n.Text` or `i18n.Bind` changes in place; a text given to a component as a string is read when the component is created.
- The texts of the components come from `ui.Locale`, with `locale/ptbr` and `locale/es` as optional packages.
- The tutor is written once, in English, in Go. The key of a text is made from the English text, so a text that changes shows as one to translate again, and CI fails when a key, a page or an anchor is missing in a language. English, Spanish and Brazilian Portuguese are complete; the Spanish was not reviewed by a native speaker.
- Translations are files beside the application, never part of the WebAssembly binary, and are measured on their own.

### 18.4 Starting: the loader and the splash screen

- The loader is part of the script every application has. It reports the start in the page (`data-sopro-boot`, `--sopro-load-progress`, the event `sopro:boot`), with the real progress of the download or none, never an invented one, and shows an error with a retry that happens only when asked for. `core.Mount` is the sign that the application is ready.
- A splash screen is optional, written into the page by the build from a file of configuration, shown before WebAssembly runs, translated without it, and absent from the output when turned off. It adds no delay: it leaves when the application is ready.

### 18.5 Network and storage

- `network.Online()` is one reactive value for the page; `network.Watch` checks an address only when asked to.
- The HTTP client retries only methods that are safe to repeat.
- `storage` has two shapes, kept apart on purpose: `Box` (memory, `localStorage`, `sessionStorage`), synchronous, and `Database` (IndexedDB), asynchronous; both with namespaces and versions.

### 18.6 Installed applications

- `sopro build` writes the manifest and the service worker when the application has a `pwa.json`; no tool outside the Go toolchain takes part. `-pwa none` leaves them out.
- A version is every file of a build, kept in one cache and checked against its SHA-256 before it is offered. A page reads files of one build only: pages open while a newer build arrives keep the one they started with. A build that arrives incomplete is refused and the one in use stays.
- A newer version is used when the user says so (`pwa.Update`, `pwa.Apply`), never in the middle of work.
- The base path of the application is the scope of everything: nothing outside it is kept or answered.
- Only what the build wrote is kept. Data of the application offline is the application's, through `storage`.

### 18.7 The Sopro Pocket Guide

The tutor, installed. It MUST: invite without getting in the way of reading and accept a refusal for good; offer the installation where the browser allows it and explain it where it does not; work without a network in the three languages, with the search, the code and the demos that need no server; say when it is whole on the device and when there is no network; and, after a new publication, keep working in the version it has until the new one is whole and the reader accepts it. Preferences (language, color, scheme) survive an update. Nobody installs again for a release.

### 18.8 The data grid of a management system

`DataGrid` has a frame, a solid header, striped rows when asked for, a toolbar and a pager inside the frame, a loading state over the rows and a fixed height with a header that stays. What a grid may or may not have is a function that takes the grid, so that a grid without it does not carry it (see "One binary" in section 17): filters and a menu in the titles (`HeaderFilters`, `ColumnMenu`), grouping with totals (`GroupRows`, `GroupTotals`), editing a whole row in place (`EditRows`), besides resizing, reordering, pinning, virtual rows and export.

### 18.9 Left out of v0.4, on purpose

SQLite in WebAssembly, the origin private file system and synchronization (an outbox, conflicts, push and pull) are for v0.5, each after a note of feasibility: the first two need a worker and, to perform, headers that a static host such as GitHub Pages does not send; the third cannot be tried honestly without a server that plays the other side. Push notifications, background sync and share targets are not offered.

## 19. Roadmap

A forecast that is revised at each release, not a promise.

| Version | Theme |
|---|---|
| 0.1 — Foundation | The engine, the DOM, reactivity, the essential components |
| 0.2 — Enterprise components | Forms, the admin kit, the data grid, layouts |
| 0.3 — Expansion and stability | More components, navigation, fixes, performance |
| 0.4 — Documentation, internationalization and offline | Section 18 |
| 0.5 — Components and applications | To be evaluated: WebSocket and server-sent events, a terminal, a log viewer, a code editor, a file explorer, charts and sparklines, a Kanban and a scheduler; SQLite, the origin private file system and synchronization, if their notes of feasibility allow; a gallery of small applications |
| 0.6 — Real applications | Pilots in real administrative and industrial systems, integration with APIs in Laravel and in Go, and what their use teaches |
| 0.7 to 0.9 — Maturity | The API settled, security, accessibility, compatibility, tests and audits |
| 1.0 — Stable | A stable API, a compatibility policy, complete documentation, real use and contributions |
