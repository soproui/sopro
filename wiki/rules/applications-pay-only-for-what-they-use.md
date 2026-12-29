---
type: rule
title: "Applications pay only for what they use"
status: active
aliases:
  - size budget
  - lean
  - orçamento
code_paths:
  - scripts/check-budgets.sh
updated: 2026-12-27
reviewed_sources:
  - "scripts/check-budgets.sh@b2621ec57981"
verified_at: 2026-12-28
---

# Applications pay only for what they use

A feature must not grow an application that does not use it, and the budget of an application is never raised to make a change fit. Only the budget of the tutor may grow, and the new number is reported.

## Why

Lightness is one of the two strengths the owner wants kept; the other is an API that reads naturally at the call site. The tutor holds every example, so its size is not what an application pays (owner, 2026-12-25 and 2026-12-27).

## Where it applies

[[domains/build-and-cli]], [[rules/optional-grid-features-are-functions]], [[rules/css-sections-need-markers]].

## Evidence

- `scripts/check-budgets.sh`: counter, hello and layout 100 KB; crud 300 KB; admin and reference 500 KB; tutor 1600 KB since v0.4.7 (1500 KB before).
- CI runs it on every push to `main`.
