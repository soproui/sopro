---
type: data-model
status: developing
code_paths:
updated: "{{date:YYYY-MM-DD}}"
---

# {{title}}

Tables of one module and how they relate. Drawn on request; see the migrations for the full column list.

## Diagram

```mermaid
erDiagram
    CUSTOMER ||--o{ INVOICE : "places"
    INVOICE ||--|{ INVOICE_ITEM : "contains"
    INVOICE }o..|| USER : "issued by (orm only)"
    CUSTOMER {
        bigint id PK
    }
    INVOICE {
        bigint id PK
        bigint customer_id FK
        string status
    }
```

A solid line is a foreign key that exists in a migration or schema. A dotted line is a relationship declared only in
the ORM or assumed from a column name; its label says which.

## Tables

- `invoices`: what the table holds, in one line; link its entity note when there is one.

## Evidence

- Declare the migrations, schema files and models read for this diagram in `code_paths` above.
