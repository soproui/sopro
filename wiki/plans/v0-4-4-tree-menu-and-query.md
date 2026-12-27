---
type: plan
title: "v0.4.4: tree, context menu and query"
status: active
aliases:
  - lazy tree
  - query string
phase: proposed
updated: 2026-12-27
---

# v0.4.4: tree, context menu and query

Approved in outline by the owner on 2026-12-27; not started. Present the design of the API before coding.

- [ ] `Tree`: children loaded when a node opens, and open nodes controlled by the application. Today `TreeNode.Open` only sets the start.
- [ ] `ContextMenu`: items that depend on what was clicked. Today the items are fixed and `OnOpen` only tells what was clicked.
- [ ] `router`: one parameter of the query as a reactive value in the page. `Location()` is already reactive.

It serves a console screen: a tree, a list, and an address that keeps what is open.

## Related

- [[decisions/gaps-are-filled-in-v0-4-x]], [[domains/component-library]], [[domains/application-layer]]
