---
type: meta
title: "Overview"
updated: 2026-12-27
---

# Overview

Sopro UI builds user interfaces in Go that run in the browser as WebAssembly. A component is a Go function that returns a tree; state is a signal, and what depends on it follows it.

## Who it is for

Developers of administrative, commercial and industrial applications that people work in all day: [[rules/defaults-look-like-a-management-system]]. It is experimental: no API is stable before v1.0, and it has not been used in production.

## Layers

| Layer | Packages | Page |
|---|---|---|
| Reactivity | `reactive` | [[domains/reactive-engine]] |
| Mounting and the DOM | `core`, `html`, `dom`, `bridge` | [[domains/rendering-core]] |
| Components | `ui`, `ui/icons`, `ui/themes`, `ui/chart` | [[domains/component-library]] |
| Administrative blocks | `ui/admin` | [[domains/admin-kit]] |
| Application services | `router`, `client`, `json`, `i18n`, `locale`, `network`, `storage`, `pwa` | [[domains/application-layer]] |
| Tools | `cmd/sopro`, `internal`, `splash` | [[domains/build-and-cli]] |

The map is drawn in [[meta/architecture.canvas|the architecture canvas]].

## Outside its scope

- It renders in the browser only and does not include a backend; `examples/api` is for tests.
- Documents with authority: `SOPRO-SPEC.md` (contract), `docs/limitations.md` (what is not there), `docs/adr` (why). The milestone reports `docs/m0-feasibility.md` to `docs/m6-experimental-release.md` are history.
