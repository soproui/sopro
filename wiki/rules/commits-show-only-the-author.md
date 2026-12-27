---
type: rule
title: "Commits show only the author"
status: active
aliases:
  - attribution
  - co-author
updated: 2026-12-27
---

# Commits show only the author

Commits, tags, releases and pull requests carry the identity of their author alone, with no co-author or tool attribution lines, even when a tool adds them by default.

## Why

Decided by the owner on 2026-12-25, before the first public push.

## Where it applies

[[flows/release]].

## Evidence

- Decided: owner, 2026-12-25.
- Check: `git log -1 --format=%B` before pushing.
