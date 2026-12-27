---
type: flow
title: "A change reaches the page"
status: active
aliases:
  - flush
  - reactivity
code_paths:
  - reactive/scheduler.go
  - reactive/signal.go
  - reactive/effect.go
  - docs/execution-model.md
updated: 2026-12-27
reviewed_sources:
  - "docs/execution-model.md@d485b9f49807"
verified_at: 2026-12-27
---

# A change reaches the page

From `Signal.Set` to the page showing the new value, all before `Set` returns.

## Diagram

```mermaid
flowchart TD
    A([A handler sets a signal]) --> B{Is the value different?}
    B -->|no| Z([Nothing happens])
    B -->|yes| C[Queue the effects that follow it, by depth]
    C --> D{Inside a batch?}
    D -->|yes| E[Wait for the outermost batch]
    D -->|no| F{Is an effect waiting?}
    E --> P{Did the batch panic?}
    P -->|yes| Q[Forget the waiting effects]
    P -->|no| F
    Q --> Z
    F -->|yes| G{Has it run 100 times in this flush?}
    F -->|no| H([The page is up to date])
    G -->|yes| I([Panic that names the cause])
    G -->|no| J[Run the shallowest effect]
    J --> F
```

## Steps

1. `Signal.Set` compares and tells the subscribers; an effect enters the queue once (`enqueue` in `reactive/scheduler.go`).
2. `Batch` holds the queue; `leave` runs it with `flush`, or forgets it with `drop` after a panic.
3. An effect changes the one attribute, text or region it owns: [[domains/rendering-core]].

What an effect follows is declared: [[rules/effects-declare-dependencies]].

## Evidence

- Code: `reactive/scheduler.go`, `reactive/signal.go`, `reactive/effect.go`.
- Test: `reactive/hardening_test.go`. Contract: `docs/execution-model.md`.
