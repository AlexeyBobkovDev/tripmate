# Application database (`app` schema)

PostgreSQL database owned by `services/app`. DDL lives in [`services/app/migrations`](../../services/app/migrations) - **the migrations are the source of truth**; this page explains intent, invariants and how to work with it.

## Entity relationships

```mermaid
erDiagram
    users ||--o{ trips : owns
    trips ||--o{ meal_requirements : has
    trips ||--o{ routes : has
    routes ||--o{ route_days : has
    route_days ||--o{ route_stops : has
    route_days ||--o{ route_legs : has
    route_stops ||--o{ opening_hours : has
    trips ||--o{ trip_visitor_categories : has
```

## Table catalog

| Area | Tables | Purpose |
|---|---|---|
| Identity | `users` | Account profile, hashed password, version, soft-delete marker |
| Planning | `trips` | The planning constraints: area, start location, dates, daily schedule, budget, time zone |
| Planning | `meal_requirements` | Meal windows per trip: type, start/end time, duration, budget |
| Planning | `trip_visitor_categories` | Visitor categories used for ticket-price estimates |
| Itinerary | `routes` | A generated itinerary for a trip, with status and version |
| Itinerary | `route_days` | One calendar day of a route |
| Itinerary | `route_stops` | A place visited in a day: position, times, coordinates, opening-hours status |
| Itinerary | `route_legs` | Travel between two stops: mode, distance, duration |
| Itinerary | `opening_hours` | Opening intervals of a stop (minutes from midnight) |

## Conventions

| Concern | Convention |
|---|---|
| Primary keys | `BIGSERIAL` -> Go `int64` |
| Foreign keys | `BIGINT` with `REFERENCES ... ON DELETE CASCADE` where a child cannot outlive its parent |
| Optimistic locking | `version BIGINT NOT NULL DEFAULT 1`; updates use `WHERE ... AND version = $n` and `version = version + 1` |
| Soft delete | `deleted_at TIMESTAMPTZ`; every read filters `deleted_at IS NULL` |
| Audit columns | `created_at`, `updated_at` (bumped on every update), `deleted_at` |
| Instants | `TIMESTAMPTZ` |
| Wall-clock times | `TIME` - never convert them between time zones |
| Money | `amount_minor_units BIGINT` + `currency CHAR(3)` |
| Small bounded values | `INT` / `SMALLINT` (day number, position, minutes, metres) |

## Invariants

- A row is visible only if `deleted_at IS NULL`.
- `version` changes exactly once per successful update; a stale version affects zero rows and becomes `409`.
- A trip belongs to one owner; a route belongs to one trip; a day to one route; a stop and a leg to one day.
- A stop's `opening_hours_status` is a known enum value; an `opening_hours` row is either closed with no times, or open with both times and `closes_at > opens_at`.
- A meal window has `start_time < end_time`; a budget is positive.
- Coordinates are bounded by the database `CHECK` constraints - and those constraints must actually reject invalid values (a tautological `OR` expression does not).

## Common queries and indexing

The hot access patterns drive the indexes:

| Query | Filter |
|---|---|
| List trips | `owner_id`, `deleted_at IS NULL` |
| Get trip | `id`, `owner_id` |
| List routes of a trip | `trip_id` |
| Get route aggregate | `route_id` on days, `route_day_id` on stops/legs/opening hours |
| Patch with lock | `id` + `version` |

Every foreign key used in a join should have an index; verify with `EXPLAIN ANALYZE` on realistic data, not by guessing.

## Reading a route

Loading a full route is a tree walk. The intended shape is a handful of batched queries rather than one per child row:

```sql
SELECT ... FROM app.route_stops WHERE route_day_id = ANY($1);
```

Then group in Go by parent ID. See the N+1 discussion in [`tech-doc.md`](../tech-doc.md).

## Migrations

```sh
make -C services/app migrate-up       # apply
make -C services/app migrate-down     # roll back one
make -C services/app migrate-create name=add_something
```

Rules:

1. Migrations are **append-only**: never edit a file that has been applied anywhere - not even in development. Write a new one.
2. Every `up` has a `down`; the `down` must say what it cannot restore.
3. Review destructive operations (`DROP`, `TYPE` narrowing) before running.
4. After a migration, run the integration tests - they apply the full chain to a fresh database.
