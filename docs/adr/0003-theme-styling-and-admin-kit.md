# ADR 0003 — Theme, styling and admin kit in M2

**Date:** 24/12/2026
**Status:** accepted (M2 approved on 24/12/2026)

## Context

M2 had to give Sopro a default look that can be changed without recompiling, the first styled widgets, overlays that are accessible, and administrative building blocks that are composed rather than configured. The specification requires stable token names, runtime theming through CSS, no mandatory visual identity, independent admin blocks and a shell built from the public containers.

## Decisions

### 1. The public styling API is the `--sopro-*` custom properties

| Group | Tokens |
|---|---|
| Color | `primary`, `primary-foreground`, `background`, `surface`, `foreground`, `muted`, `subtle`, `border`, `danger`, `success`, `warning`, `info`, `overlay` |
| Type | `font-family`, `font-mono`, `font-size`, `line-height` |
| Shape | `radius-md` (base), `radius-sm` and `radius-lg` (derived), `border-width` |
| Scale | `density` (multiplies control height and padding), `control-height`, `control-padding` (derived) |
| Depth and motion | `shadow-sm`, `shadow-md`, `shadow-lg`, `duration`, `z-appbar`, `z-menu`, `z-drawer` |
| Component | `sidebar-width` |

Class names and properties starting with `--_` or with a single letter are internal.

### 2. `ui.Theme` only writes tokens

`ui.NewTheme().Primary(...).BorderRadius(...)` builds a list of token values. `ui.SetTheme` writes them as inline custom properties on the document element; `Layout.Theme` writes them on one container. No widget reads a theme in Go, so a theme change never re-renders anything and the same result can be obtained from a plain stylesheet.

Hover and tinted states are derived in CSS with `color-mix`, so changing `primary` alone is enough.

### 3. Color scheme is an attribute

`data-sopro-scheme` on the document element or on any container takes `light`, `dark` or `system`. The default is light; `system` follows `prefers-color-scheme`. `prefers-reduced-motion` sets `--sopro-duration` to zero.

### 4. The default identity is neutral

A gray scale, system fonts and the teal `#0f766e` from the specification's example as the primary color. It is a starting point; the definitive identity remains an open decision.

### 5. `ui` styles the document root

The `ui` stylesheet sets background, text color and font on `:root` and removes the body margin. An application that wants no default look does not import `ui` and builds on `html`.

### 6. Overlays use what the browser provides

- `ui.Dialog` is a native `<dialog>` opened with `showModal()`: focus containment, inert background, Escape, top layer and focus restoration come from the browser. Go keeps the `open` signal in sync and mounts the body only while open.
- `ui.Dropdown` is a button plus an absolutely positioned menu, with arrow keys, Escape, outside click and focus return implemented in Go.
- The mobile drawer is the sidebar itself, repositioned by a media query. Go adds the focus move, the Tab containment and Escape.

### 7. `core` gained `OnMount` and `Switch`

`ctx.OnMount(fn)` runs once the nodes being mounted are attached to the document, which focus management needs. `core.Switch(value, render)` generalizes `If` to any comparable value and is what the admin example uses for pages and layouts.

### 8. Admin blocks are ordinary components

`admin.Sidebar`, `AppBar`, `Content`, `NavMenu`, `NavItem`, `NavGroup`, `Breadcrumb`, `UserMenu` and `NotificationBell` have no knowledge of each other's position. `AppBar` and `Content` are `ui.Layout` containers with a semantic tag. The three reference layouts in `examples/admin` differ only in how the same calls are nested.

`NavMenu` shares the current path and the navigation callback with its items through the component context, so the M3 router can provide the same values without changing the items.

### 9. Icons are functions

`ui/icons` has one function per icon, built from original SVG path data. `IconButton` takes the icon component.

### 10. CSS stays selected per package

`ui` (2.8 KB with Brotli) and `ui/admin` (1.5 KB) each ship one stylesheet. Per-component selection was not implemented: the whole CSS is 3.8 KB of a 69.9 KB page.

## Differences from the specification's examples

The examples in the specification are explicitly pseudocode. Three were changed deliberately:

- `ui.IconButton("menu")` became `ui.IconButton(icons.Menu())`. Looking icons up by name needs a global registry, which would keep every icon in the binary.
- `Sidebar.MobileDrawer()` takes the signal that opens the drawer, separate from `Collapsed`. `admin.ToggleSidebar(collapsed, drawer)` gives a menu button the single behavior the example implies.
- `admin.NavItem` learns whether it is active from `NavMenu.Current(path)` instead of from a router that does not exist yet.

## Alternatives considered

- **Themes as Go values read by widgets:** every theme change would need reactive plumbing through every widget and a re-render. CSS inheritance already does this.
- **A custom modal (div, focus trap, inert handling in Go):** more code and more ways to get accessibility wrong than the native element.
- **Popover API with CSS anchor positioning for menus:** avoids clipping by overflow, but anchor positioning is too recent to be the only implementation.
- **Sass or a CSS build step for the token and breakpoint repetition:** adds a build dependency to save a few hundred compressed bytes.
- **Separate `Drawer` component for mobile:** the navigation tree would be mounted twice or moved between containers; one element restyled by a media query keeps a single instance and its state.

## Consequences

- A compact sidebar has `overflow: visible` so a menu opened from it is not clipped; a compact sidebar taller than the viewport does not scroll on its own.
- `Dropdown` menus are positioned relative to their button only: there is no collision detection with the viewport edges. The application chooses `AlignEnd` and `Up`.
- `color-mix`, `:has()`, `dvh` and native `<dialog>` set the browser baseline at roughly Chrome 111, Safari 16.4 and Firefox 121.
- Every application that imports `ui` now ships the token and widget CSS, used or not: `hello` grew 2.6 KB.
- The collapsed-sidebar rules are written twice in the stylesheet (plain sidebars, and drawer sidebars above the breakpoint).
- `ui.SetTheme` and `ui.SetScheme` act on the document and are not reactive values; an application that wants to show the current choice keeps its own signal.
