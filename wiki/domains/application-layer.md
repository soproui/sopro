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
updated: 2026-12-31
reviewed_sources:
  - "client@f2451cea3c35"
  - "json@b94deb2ff13e"
  - "locale@192fe7101455"
  - "pwa@f27024dfebc1"
  - "router@7c4121a18293"
verified_at: 2026-12-28
---

# Application layer

What an application needs around its screens: `router`, `client`, `json`, `i18n`, `locale`, `network`, `storage` and `pwa`.

## Contracts

- `router.Query` and `router.QueryList` (`router/query.go`) are signals bound to the address both ways. Setting replaces the history entry through `Replace`, so `Guard` and `Block` see it; a held change puts the signal back. `SetQuery` changes several at once; `Route(...).RemountOn(names...)` builds a page again for a parameter of the query. They follow the address until their scope is disposed, also across a change of path.
- Everything that waits takes a callback and returns a function that cancels it; after the cancel the callback is never called. No goroutine is needed.
- `router`: routes over the History API or hash, layouts, `:id(int)` up to 2147483647, `Guard`, and `Block` for unsaved work. Guards decide what is shown and are not access control.
- `client`: typed errors, `Resource` turns a load into signals, `Retry` repeats only methods that are safe to repeat, upload with progress. `Resource.Refresh` loads without leaving `Ready`. `client.Events` (`client/events.go`) reads server-sent events from a request, so it carries the headers of `OnRequest`, and opens again by itself. `StatusError` reads `fields` and `errors`.
- `Client.Busy` is true while a request is on its way; streams do not count.
- `json`: codecs without reflection, written by `sopro generate codec`, maps with text keys included; the tag option `null` writes a nil slice or map as `null`.
- `i18n`: one language at a time. `i18n.Text` and `i18n.Bind` change in place; a string given to a component is read when it is created, so that part is built again with `core.Switch(i18n.Language(), ...)`.
- `storage`: `Box` is synchronous (memory, `localStorage`, `sessionStorage`); `Database` is asynchronous (IndexedDB).
- `pwa`: every file of a build is kept and checked by SHA-256; a page never mixes two builds, and a new one is used when the reader accepts it, or when `AutoUpdate` finds it safe.
- `serve.FS` (`serve/serve.go`) is for the server: it answers with a build embedded in a Go program, with an entity tag, since an embedded file has no time.
- `serve.Missing` answers while a build has no `index.html`. Methods other than GET and HEAD get 405 on purpose.
- `Resource`: `RefreshThen` is told once when a load ends, with the outcome of the one that took its place if there was one; `Quiet` makes dependencies refresh instead of reload; `OnRefreshError` and `LastError` tell what the state does not. `Router.PushQuery` is `SetQuery` with an entry in the history.

## Traps

- `updatefound` is for the pages that are open when a version starts to arrive. One loaded again meanwhile must look at `reg.installing` too, or `pwa.Update` stays false (fixed in v0.4.8).
- The first load after a publication still shows the build in use: the worker answers with a whole build and brings the next one beside it. `pwa.AutoUpdate` moves to it when the application allows, and `pwa.Update` says that it waits.

- In Safari `serviceWorker.register` and `update` at times never settle: nothing may wait for them. `bridge/bridge.js` speaks to the worker before registering.
- Safari refuses to change the address after about 100 changes in 30 seconds.
- Offline, an address whose last part has a dot is taken for a file and does not get the page.
- An open tutor keeps its old version until it is accepted: see [[troubleshooting]].

## Evidence

- `docs/adr/0004-async-data-json-and-forms.md`, `docs/adr/0006-reference-application-session-and-callback-stack.md`, `SOPRO-SPEC.md` section 18.
