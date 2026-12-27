---
type: domain
title: "Application layer"
status: active
aliases:
  - router
  - HTTP client
  - PWA
  - service worker
  - offline
code_paths:
  - router
  - client
  - json
  - i18n
  - locale
  - network
  - storage
  - pwa
updated: 2026-12-27
reviewed_sources:
  - "locale@66acd089d6f6"
  - "router@03d8aaf85bb4"
verified_at: 2026-12-27
---

# Application layer

What an application needs around its screens: `router`, `client`, `json`, `i18n`, `locale`, `network`, `storage` and `pwa`.

## Contracts

- `router.Query` and `router.QueryList` (`router/query.go`) are signals bound to the address both ways. Setting replaces the history entry through `Replace`, so `Guard` and `Block` see it; a held change puts the signal back. They follow the address until their scope is disposed, also across a change of path.
- Everything that waits takes a callback and returns a function that cancels it; after the cancel the callback is never called. No goroutine is needed.
- `router`: routes over the History API or hash, layouts, `:id(int)` up to 2147483647, `Guard`, and `Block` for unsaved work. Guards decide what is shown and are not access control.
- `client`: typed errors, `Resource` turns a load into signals, `Retry` repeats only methods that are safe to repeat, upload with progress.
- `json`: codecs without reflection, written by `sopro generate codec`.
- `i18n`: one language at a time. `i18n.Text` and `i18n.Bind` change in place; a string given to a component is read when it is created, so that part is built again with `core.Switch(i18n.Language(), ...)`.
- `storage`: `Box` is synchronous (memory, `localStorage`, `sessionStorage`); `Database` is asynchronous (IndexedDB).
- `pwa`: every file of a build is kept and checked by SHA-256; a page never mixes two builds, and a new one is used when the reader accepts it.

## Traps

- Safari refuses to change the address after about 100 changes in 30 seconds.
- Offline, an address whose last part has a dot is taken for a file and does not get the page.
- An open tutor keeps its old version until it is accepted: see [[troubleshooting]].

## Evidence

- `docs/adr/0004-async-data-json-and-forms.md`, `docs/adr/0006-reference-application-session-and-callback-stack.md`, `SOPRO-SPEC.md` section 18.
