---
type: plan
title: "v0.4.4: tree, context menu and query"
status: active
aliases:
  - lazy tree
  - query string
phase: done
updated: 2026-12-27
---

# v0.4.4: tree, context menu and query

Approved in outline by the owner on 2026-12-27, design approved, built and, with the owner's yes, published the same day.

- [x] `Tree`: children loaded when a node opens, and open nodes controlled by the application. Today `TreeNode.Open` only sets the start.
- [x] `ContextMenu`: items that depend on what was clicked. Today the items are fixed and `OnOpen` only tells what was clicked.
- [x] `router`: one parameter of the query as a reactive value in the page. `Location()` is already reactive.

It serves a console screen: a tree, a list, and an address that keeps what is open.

## Design (approved by the owner on 2026-12-27)

All of it is added; no signature that exists changes. The owner chose: setting a query signal replaces the history entry; spinner and error row as proposed. The count of page 06 was not asked for and is not built.

```go
// ui: Tree
type TreeNode struct{ /* as today */ Lazy bool } // has children not loaded yet
func (t *TreeEl) Load(fn func(id string, done func([]TreeNode, error)) (cancel func())) *TreeEl
func (t *TreeEl) Opened(ids *reactive.Signal[[]string]) *TreeEl
func (t *TreeEl) Menu(label string, items func(id string) []Component) *TreeEl

// ui: ContextMenu
func (c *ContextMenuEl) Items(fn func(e dom.Event) []Component) *ContextMenuEl

// router
func (r *Router) Query(sc *reactive.Scope, name string) *reactive.Signal[string]
func (r *Router) QueryList(sc *reactive.Scope, name string) *reactive.Signal[[]string]
```

- Load: called once per node, on its first opening; spinner in the place of the chevron; on error a row with the message and a retry; an empty answer makes a leaf; unmounting the tree cancels. No reload of a node already loaded.
- Opened: wins over `TreeNode.Open`. An ID that is not loaded yet opens, and loads, when its node appears, so an address restores a deep path.
- Items: asked at each opening; an empty answer leaves the browser's menu.
- Query and QueryList: two-way. `Set` replaces the history entry, keeps the other parameters, removes the parameter when empty. A list is a repeated parameter. A navigation held by `Block` puts the signal back.
- Optional parts are linked only when used: [[rules/optional-grid-features-are-functions]].
- The boards draw no loading or error state for a tree ([[design/boards]], page 06): it is a proposal made with the existing tokens. Page 06 also draws a count at the end of each row, which `TreeNode` has not; it is not in this version.

## Related

- [[decisions/gaps-are-filled-in-v0-4-x]], [[domains/component-library]], [[domains/application-layer]]
