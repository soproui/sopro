---
type: rule
title: "CSS sections need markers"
status: active
aliases:
  - @when
  - stylesheet
code_paths:
  - internal/cssbundle/cssbundle.go
  - ui/styles/ui.css
  - ui/admin/styles/admin.css
updated: 2026-12-27
reviewed_sources:
  - "ui/admin/styles/admin.css@01fae6cb3605"
  - "ui/styles/ui.css@ed96551e4ee5"
verified_at: 2026-12-28
---

# CSS sections need markers

A section of a Sopro stylesheet starts with `/* @when class-a class-b */` naming every class that can make it necessary. A new component needs its own section and markers.

## Why

The build ships a section only when the compiled binary contains one of those names. A missing marker breaks the look with no error.

## Where it applies

[[flows/building-an-application]], [[domains/visual-identity]].

## Evidence

- `internal/cssbundle/cssbundle.go` and its test, which requires each marker to be a class the section styles.
- Check that a class name is not taken: `sopro-grid` and `sopro-datagrid-footer` collided once each.
