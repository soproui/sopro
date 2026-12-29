---
type: flow
title: "Release"
status: active
aliases:
  - publish
  - tag
  - GitHub release
  - publicar
code_paths:
  - .github/workflows/ci.yml
  - .github/workflows/pages.yml
  - sopro.go
updated: 2026-12-27
reviewed_sources:
  - ".github/workflows/ci.yml@8446423bae2b"
  - "sopro.go@82a022548299"
verified_at: 2026-12-29
---

# Release

From a finished change to a published version. It was followed for v0.4.1, v0.4.2 and v0.4.3.

## Diagram

```mermaid
flowchart TD
    A([Change finished]) --> B[Update version, changelog, README, limits and sizes]
    B --> C[Native tests, vet, format, budgets, indexer check]
    C --> D[Full browser matrix]
    D --> E{Did everything pass?}
    E -->|a failure repeats| F[Fix the cause]
    F --> C
    E -->|known Safari failure only| G[Report it as not validated]
    E -->|yes| H{Did the owner authorize this version?}
    G --> H
    H -->|no| I([Wait])
    H -->|yes| J[Commit by explicit paths]
    J --> K[Tag and push over SSH]
    K --> L[Create the GitHub release]
    L --> M[Check CI and the published site]
    M --> N([Report to the owner])
```

## Steps

1. Version in `sopro.go`, and `CHANGELOG.md`, `README.md`, `SOPRO-SPEC.md`, `docs/limitations.md`, `docs/benchmarks/v0.4.md`, `docs/migrating-to-v0.4.md` when something breaks, and the `@vX.Y.Z` in `docs/site/pages_learn.go` and `docs/site/pages_tutorial.go`.
2. Run the checks of [[domains/testing]].
3. Commit on `main` by path ([[rules/design-files-are-read-only]]), subject `Sopro UI vX.Y.Z`, following [[rules/commits-show-only-the-author]]. Check [[rules/project-stays-independent]].
4. `git tag -a vX.Y.Z -m "Sopro UI vX.Y.Z"` and `git push git@github.com:soproui/sopro.git main vX.Y.Z`. HTTPS has no credentials. Pushing to the address does not update `origin/main` locally, so `git status` may say "ahead" when nothing is pending; `git ls-remote origin main` tells the truth.
5. `gh` was not logged in: releases were made in the owner's Chrome at `https://github.com/soproui/sopro/releases/new?tag=...`.
6. The tag starts the Pages workflow; `main` starts CI. The page served has `<meta name="sopro-revision">` with the commit.

Permission: [[rules/publish-only-when-authorized]]. A published tag is not moved; a correction is a new patch version.

## Evidence

- `.github/workflows/ci.yml`, `.github/workflows/pages.yml`, `sopro.go`.
