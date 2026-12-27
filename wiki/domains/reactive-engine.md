---
type: domain
title: "Reactive engine"
status: active
aliases:
  - signals
  - scheduler
  - scope
  - batch
code_paths:
  - reactive
  - docs/execution-model.md
updated: 2026-12-27
reviewed_sources:
  - "docs/execution-model.md@d485b9f49807"
verified_at: 2026-12-27
---

# Reactive engine

Package `reactive`: signals, computed values, effects, batches and scopes. It imports nothing from the browser, so it is tested natively.

## How it works

- `Signal.Set` stops when the value is equal; otherwise it queues the effects that follow it, and they run before `Set` returns.
- Since v0.4.1 the queue is ordered by depth: an effect never sees a signal changed and a computed of it still to change. Before that it ran in order of arrival, which an outside review reproduced as an inconsistent read.
- `Batch` runs the queued effects once at the end; if its function panics, they do not run.
- A `Scope` owns effects, listeners, timers and requests. Disposing it runs the cleanups in reverse order, children first, as a batch.
- An effect may run 100 times in one flush (`maxRunsPerFlush`); then the scheduler panics with a message.
- The state of the scheduler belongs to the package: one thread, no locks.

## Rules and flows

- [[rules/effects-declare-dependencies]]
- [[flows/a-change-reaches-the-page]]

## Evidence

- Contract: `docs/execution-model.md`. Regression tests: `reactive/hardening_test.go`.
