---
type: rule
title: "Design files change only on purpose"
status: active
aliases:
  - git add
  - docs/design-system
  - figcraft
updated: 2026-12-27
---

# Design files change only on purpose

The files of `docs/design-system/` are the reference of the identity. A task on code does not edit, move or delete them; it may write only its own progress and QA files there. A change of the design is a task of its own, asked for by the owner or proposed in an issue.

## Why

If the reference moves together with the code, nothing tells whether the code is right. The folder is public so that anyone can take the design and improve it: the owner decided it on 2026-12-27.

## Where it applies

- [[domains/visual-identity]] and any commit: stage by explicit path, never `git add -A`, which once swept unfinished files into a commit.
- A changed design updates the `.figcraft` file, its previews, the specification and the notes of [[design/design-system]] together.
- `docs/design-system/go.mod` keeps these megabytes out of the module that applications download. Do not remove it.

## Evidence

- Decided: owner, 2026-12-26; opened to the public on 2026-12-27.
