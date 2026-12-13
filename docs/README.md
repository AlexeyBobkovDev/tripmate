# TripMate Documentation

This folder is the engineering documentation for TripMate. It is written to be read by humans: short sections, diagrams, and a bias toward "what does this mean for me?" over exhaustive reference dumps.

> **Status:** living docs. When code and docs disagree, the code, migrations and OpenAPI spec win - then please fix the doc.

## Where to start

| If you are... | Read |
|---|---|
| New to the project | [`tech-doc.md`](./tech-doc.md) - the 10-minute overview |
| Building a client | [`api/http.md`](./api/http.md) and the Swagger UI (`/swagger/index.html`) |
| Working on the planner | [`api/grpc.md`](./api/grpc.md) |
| Changing the database | [`database/app.md`](./database/app.md) or [`database/route-generator.md`](./database/route-generator.md) |
| Writing or fixing tests | [`testing.md`](./testing.md) |
| Running or deploying it | [`operations.md`](./operations.md) |
| Looking for known bugs | [`bug-audit-2026-12-12.md`](./bug-audit-2026-12-12.md) |

## The documentation map

```mermaid
flowchart LR
    IDX["docs/README.md<br/>you are here"]
    OV["tech-doc.md<br/>system overview"]
    API["api/<br/>http.md, grpc.md"]
    DB["database/<br/>app.md, route-generator.md"]
    TEST["testing.md"]
    OPS["operations.md"]
    AUDIT["bug-audit<br/>known defects"]

    IDX --> OV
    OV --> API
    OV --> DB
    OV --> TEST
    OV --> OPS
    OV --> AUDIT
```

## Conventions used in these docs

- **Diagrams** are Mermaid - GitHub renders them; keep them simple and readable.
- **Code snippets** are illustrative unless a file path is given.
- **"Today"** means the state of the repository, not the roadmap.
- **Bug references** like `AUD-01` or `RG-04` point into the [bug audit](./bug-audit-2026-12-12.md).
- Docs describe the *intended* system; the audit records where the implementation currently falls short.

## Keeping docs honest

1. Change behavior -> change the doc in the same pull request.
2. New endpoint or field -> regenerate Swagger and update `api/http.md` if the contract changed.
3. New migration -> update the matching database page.
4. Fixed a bug from the audit -> update its entry.

Small docs that are true beat big docs that are aspirational.
