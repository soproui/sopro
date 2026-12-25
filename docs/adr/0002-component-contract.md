# ADR 0002 — Component contract and rendering in M1

**Date:** 24/12/2026
**Status:** accepted (M1 approved on 24/12/2026)

## Context

M1 had to define what a component is, how it is mounted and unmounted, how dynamic regions update, how the layers are tested without a browser and how layout CSS reaches the application. The specification rules out a full virtual DOM and asks for localized updates, stable keys, an idiomatic Go API and a binary that carries only what is used.

## Decisions

### 1. A component is a description with one method

```go
type Component interface {
    Mount(ctx *Context) dom.Node
}
```

`Mount` creates the DOM for one instance and returns its root: an element, a text node, or a document fragment when it produces zero or several nodes. It registers effects and listeners on the context's scope and does not attach the node; the caller does. `core.Mount(root, c)` returns a handle with `Unmount()`.

Nothing is diffed after mounting. Reactive bindings patch the single attribute, property or text node they own.

### 2. Instance state lives in `core.Func`

State created while building a description is shared by every mount of that description. State that must be per instance is created inside `core.Func(func(ctx) Component)`, which runs on each mount. This keeps the specification's `func Counter() ui.Component` style valid and makes the difference explicit instead of hiding it behind hooks.

### 3. `If` and `For` own a region marked by a comment node

- `core.If(cond, then, otherwise)` unmounts the outgoing branch, releasing its scope, and mounts the incoming one at the same position.
- `core.For(items, key, render)` reconciles by key: surviving keys keep their node, state and focus and are moved only when needed; new keys are mounted; missing keys are unmounted.
- An item whose key survives but whose value changed (`!=`) is re-rendered in place. This is why items must be comparable.
- Each `For` item must render exactly one node, so it can be moved as a unit. Keys must be unique; a duplicate panics.

### 4. Two `dom` implementations selected by build tag

`dom_js.go` wraps `syscall/js`; `dom_fake.go` is an in-memory DOM with the same API plus test helpers. `core`, `html` and `ui` are tested with plain `go test`. The fake is never compiled into WASM.

### 5. Element descriptions store static settings as data

`html.Element` keeps attributes, styles and properties in a slice of small structs applied by one `switch`; only events and bindings use closures.

### 6. One `Layout` type for every container

`ui.Box`, `HBox`, `VBox`, `Grid` and `Spacer` all return `*ui.Layout`, so every method chains in any order and any container nests in any other.

### 7. Responsive layout is CSS, driven by inline custom properties

Go writes one custom property per property and breakpoint (`--_cols`, `--_cols-sm`, ...). A static stylesheet resets each to `initial` on `.sopro-box`, so values never inherit into nested containers, and media queries select the value for the current width, falling back to the smaller breakpoint. No Go code runs on resize. Breakpoints: 640, 768, 1024 and 1280 px.

### 8. CSS is selected by imported package

`sopro build` runs `go list -deps` on the application and ships the stylesheet of each Sopro package found. An application that does not import `ui` gets no CSS file.

## Alternatives considered

- **DOM behind an interface with a mock:** every DOM call would become a dynamic dispatch and the compiler could no longer inline or prune them. Build tags cost nothing in the binary.
- **Virtual DOM or re-rendering a component on change:** excluded by the specification; it also makes the cost of an update proportional to the size of the component instead of the size of the change.
- **`For` passing a per-item signal to `render`:** updates a changed item without re-rendering, but forces every field to be read through a reactive binding. Re-rendering one row keeps `render func(T) Component` simple. Applications that need finer updates can put signals inside the item.
- **Wrapper element around `If` and `For`:** simpler bookkeeping, but it breaks `ul > li`, table rows and direct grid children.
- **Breakpoint classes generated per value (utility CSS):** needs a CSS generator in the build, and the class set depends on the values used. Custom properties need one static file.
- **`@property` with `inherits: false`:** would replace the `initial` resets, but requires newer browsers for no gain.
- **Separate types per container:** `Grid(...).Gap(16).Columns(3)` would not compile once `Gap` returned a base type. The cost of one type is that `Columns` is accepted, and ignored, on a non-grid container.

## Consequences

- Unmounting a subtree runs one cleanup per dynamic region and listener inside it. Nodes are detached before cleanups run, so this does not cause layout, but a very large subtree pays a linear cost. To be measured with the DataGrid.
- `For` reads `nextSibling` once per item outside the unchanged prefix of the list. Appending and removing are cheap; a full reorder costs one read per item.
- A changed item loses its row-local state (it is re-rendered). Documented on `core.For`.
- The reactive scheduler and `dom.LiveCallbacks` are package-level state: the framework assumes one UI thread.
- There is no `OnMount` hook yet (code that needs the node attached to the document, such as focusing). It is needed for dialogs in M2.
- The names of the custom properties starting with `--_` are internal and may change; the public, stable token names arrive with the theme in M2.
