---
type: rule
title: "Publish only when authorized"
status: active
aliases:
  - commit permission
  - push permission
updated: 2026-12-27
---

# Publish only when authorized

No commit, push, tag, release, pull request or deployment without an explicit yes from the owner for that version. An approval covers the version it was given for and not the next one.

## Why

Decided by the owner and repeated at every step of the work.

## Where it applies

The release at the end of [[flows/release]]. A significant change (architecture, many files, hard to undo) also needs a plan approved first.

## Evidence

- Decided: owner; every version from v0.1.0 to v0.4.3 was published after an explicit yes.
