---
type: rule
title: "Never undo with Git commands"
status: active
aliases:
  - git stash
  - git checkout
updated: 2026-12-27
---

# Never undo with Git commands

Undo an experiment by editing it back by hand. Do not use `git checkout -- file`, `git reset --hard` or `git stash` on a tree with uncommitted work. To compare with another commit, use a temporary `git worktree`.

## Why

A `git checkout` of `cmd/sopro/build.go` once discarded uncommitted work that had to be written again, and a stash during a running test broke its build.

## Where it applies

Every measurement of size before and after a change.

## Evidence

- Decided: owner.
- Observed: incidents of 2026-12-26 ([[sources/session-history]]).
