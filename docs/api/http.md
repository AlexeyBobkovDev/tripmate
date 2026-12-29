# HTTP API (`services/app`)

The public REST API of TripMate. Versioned base path:

```text
/api/v1
```

Interactive reference: `http://localhost:8080/swagger/index.html` (the OpenAPI JSON is served at `/swagger/doc.json`). **The generated OpenAPI spec is the field-level source of truth** - this page explains the conventions and the contract behind it.

## Request lifecycle

```mermaid
sequenceDiagram
    participant C as Client
    participant M as Middleware<br/>(request ID, CORS, rate limit, logger, recovery)
    participant H as HTTP handler
    participant S as Service
    participant R as Repository
    participant DB as PostgreSQL

    C->>M: HTTP request
    M->>H: next handler (or 429/403 early)
    H->>H: decode + validate JSON
    H->>S: domain call
    S->>R: persistence call
    R->>DB: SQL
    DB-->>R: rows
    R-->>S: domain value
    S-->>H: result or domain error
    H-->>C: JSON response + status code
```

## Conventions

| Topic | Rule |
|---|---|
| Format | JSON (`Content-Type: application/json`), `snake_case` field names |
| IDs | Positive `int64` path/body values; `0` or negative -> `400` |
| Time | ISO-8601 dates (`YYYY-MM-DD`) and IANA time zones; wall-clock times as `HH:MM` |
| Money | `amount_minor_units` (`int64`) + ISO-4217 `currency` |
| Concurrency | PATCH bodies carry `version`; a stale version -> `409 Conflict` |
| Deletion | Soft delete; deleted resources are no longer returned (`404`) |
| Pagination | Not implemented yet - list endpoints return all rows for the owner/trip |
| Idempotency | No idempotency keys; a repeated POST creates a new row |

## Endpoints

### Users

| Method | Path | Success | Notes |
|---|---|---|---|
| POST | `/users` | `201` | Validates profile, email, E.164 phone, birth date, password; hashes with Argon2id |
| GET | `/users/{userID}` | `200` | `404` if missing/deleted |
| PATCH | `/users/{userID}` | `200` | Partial update with `version`; `409` on conflict |
| DELETE | `/users/{userID}` | `204` | Soft-deletes the user, their trips, and the routes of those trips |

### Trips

| Method | Path | Success | Notes |
|---|---|---|---|
| POST | `/trips/{ownerID}` | `201` | Trip preferences: name, planning area, start location, dates, budget, interests, time zone |
| GET | `/trips/{ownerID}` | `200` | All trips of the owner |
| GET | `/trips/{ownerID}/{tripID}` | `200` | `404` if the trip is not the owner's |
| PATCH | `/trips/{ownerID}/{tripID}` | `200` | Partial update with `version`; `409` on conflict |
| DELETE | `/trips/{ownerID}/{tripID}` | `204` | Soft-deletes the trip and its routes |

A trip represents the planning constraints:

```json
{
  "name": "Explore Nizhny Novgorod",
  "planning_area": "Nizhny Novgorod",
  "start_location": { "latitude": 56.3269, "longitude": 44.0059 },
  "start_date": "2026-12-30",
  "end_date": "2026-12-30",
  "budget": { "amount_minor_units": 500000, "currency": "RUB" },
  "interests": ["history", "architecture"],
  "time_zone": "Europe/Moscow"
}
```

### Routes

| Method | Path | Success | Notes |
|---|---|---|---|
| POST | `/routes/{ownerID}/{tripID}` | `201` | Calls the route generator, validates and persists the itinerary |
| GET | `/routes/{tripID}` | `200` | List routes of a trip |
| GET | `/routes/{tripID}/{routeID}` | `200` | Full itinerary: days -> stops + legs |
| DELETE | `/routes/{tripID}/{routeID}` | `204` | Soft delete of the route |

Route generation is synchronous: the request returns when the itinerary is persisted. It depends on `route_generator` being reachable - a dependency failure is reported as `500` to the client, never as a partial route.

## Error model

All errors share one shape: a JSON object with a human-readable message. Internal details (SQL, stack traces, driver errors) are logged server-side and never returned.

| Status | Meaning |
|---|---|
| `400 Bad Request` | Malformed JSON, invalid path/query/body value, failed validation |
| `404 Not Found` | Resource does not exist, was deleted, or is not visible |
| `409 Conflict` | Optimistic-lock version mismatch |
| `429 Too Many Requests` | Rate limit exceeded - retry later |
| `500 Internal Server Error` | Unexpected failure (bug, dependency down, DB error) |

Errors are classified by category, not by string matching: domain sentinel errors carry a category (`BadRequest`, `NotFound`, `Conflict`, `Database`, ...), and the handler maps the most specific category in the error chain to a status code.

## Middleware

Applied in declaration order:

1. **Request ID** - `X-Request-ID` on every request.
2. **CORS** - allow-listed origins/methods/headers; preflight handled.
3. **Rate limiting** - sliding window per identity (token or client IP); `429` when exceeded.
4. **Logging / tracing** - structured start/stop logs.
5. **Recovery** - a panic becomes `500`, logged with a stack.

## Authentication and authorization

Not implemented yet. `ownerID` in the path is **not** an authorization mechanism. Identity will come from Telegram: the Mini App sends `initData`, the backend validates its HMAC, and the user is resolved from the Telegram ID.

Before any public deployment: authentication, ownership checks on every resource, and secret management are mandatory.
