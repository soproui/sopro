---
type: decision
title: "Charts are SVG built in Go"
status: active
aliases:
  - SVG
  - canvas
code_paths:
  - ui/chart
updated: 2026-12-27
reviewed_sources:
  - "ui/chart@6cb9e8e82739"
verified_at: 2026-12-28
---

# Charts are SVG built in Go

## Context

A panel of a server needs live charts, and Sopro had none. The owner did not want a chart library in JavaScript.

## Decision and authority

SVG elements created by Go, in a package of its own, `ui/chart`. Approved by the owner on 2026-12-27, who then widened the scope: pie, donut, vertical and horizontal bars, radar, and details on hover.

## Reasons and consequences

- SVG follows the theme, stays sharp, is read in the DOM by tests and by assistive technology.
- Canvas pays off only with tens of thousands of points and loses theme and accessibility. CSS alone draws bars and not lines.
- An application that does not import the package pays nothing: the examples did not grow by a byte.

## Implementation evidence

- Shipped in v0.4.3: [[domains/charts]].
