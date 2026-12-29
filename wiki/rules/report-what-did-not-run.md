---
type: rule
title: "Report what did not run"
status: active
aliases:
  - limitations
  - unverified
code_paths:
  - docs/limitations.md
updated: 2026-12-27
reviewed_sources:
  - "docs/limitations.md@ef571dd4a478"
verified_at: 2026-12-29
---

# Report what did not run

Never simulate a run. Say which tests, browsers and devices were not exercised, and write down a limitation instead of hiding it.

## Why

Decided by the owner. `docs/limitations.md` is the list a user reads before building on Sopro.

## Where it applies

[[domains/testing]], [[flows/release]]. Never executed so far: a real phone or tablet, a virtual keyboard, a screen reader.

## Evidence

- `docs/limitations.md`, "What was not verified".
