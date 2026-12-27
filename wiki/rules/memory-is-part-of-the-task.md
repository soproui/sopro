---
type: rule
title: "Memory is part of the task"
status: active
aliases:
  - wiki routine
  - session routine
updated: 2026-12-27
---

# Memory is part of the task

The wiki is the standard memory of the project. A task is finished only when the wiki tells what changed, whichever agent did it.

## Why

Agents opened in new sessions did not know what earlier ones had done. Decided by the owner on 2026-12-27, before the next version.

## Where it applies

- Every person and every agent. The routine is: brief, context, record, sync, review, journal.
- The vault is public and goes in the same commit as the change it describes. Write nothing private in it: no path of a machine, no personal data, no credential, and [[rules/project-stays-independent|no company or client]].
- `code/` is generated from the source and is not in Git.
- A decision is recorded when it is taken. A version has its plan in `plans/` and, when it closes, updates [[current-state]] and [[hot]].
- Nothing forces an agent to obey: `brief` shows what waits for review, so a skipped update appears in the next session.

## Evidence

- Decided: owner, 2026-12-27. Queue: [[meta/review-queue]].
