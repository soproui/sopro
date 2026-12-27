---
type: flow
status: developing
code_paths:
updated: "{{date:YYYY-MM-DD}}"
---

# {{title}}

One sentence: where the flow starts and where it ends.

## Diagram

```mermaid
flowchart TD
    A([Start: what triggers the flow]) --> B[First step]
    B --> C{A question the business asks?}
    C -->|yes| D[What happens then]
    C -->|no| E[What happens otherwise]
    D --> F([End])
    E --> F
```

## Steps

1. Say each step in a sentence and name the function that performs it in backticks.
2. Link the rule behind each decision with a wikilink.

## Evidence

- Code: declare the files in `code_paths` above, so the flow is queued for review when they change.
- Test: the test that proves the path, or "not yet asserted".
