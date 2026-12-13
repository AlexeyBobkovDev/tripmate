# Route-generator database (`route_generator` schema)

PostgreSQL database owned by `services/route_generator`. DDL lives in [`services/route_generator/migrations`](../../services/route_generator/migrations) - **the migrations are the source of truth**; this page explains intent, invariants and how to work with it.

## Entity relationships

```mermaid
erDiagram
    cities ||--o{ places : contains
    places ||--o{ place_opening_hours : weekly
    places ||--o{ place_opening_hour_exceptions : one_off
    places ||--o{ place_opening_hour_recurring_exceptions : recurring
    places ||--o{ place_ticket_prices : prices
    places ||--o{ place_sources : provenance
```

## Table catalog

| Area | Tables | Purpose |
|---|---|---|
| Geography | `cities` | Planning areas (`id BIGSERIAL`, unique name) |
| Catalog | `places` | Points of interest: name, description, type, categories, interests, location, contacts, visit duration, status |
| Hours | `place_opening_hours` | Weekly schedule (`day_of_week` 1-7, minutes, `is_closed`) |
| Hours | `place_opening_hour_exceptions` (+ `_intervals`) | One-off exceptions by date |
| Hours | `place_opening_hour_recurring_exceptions` (+ `_intervals`) | Annual / nth-weekday exceptions |
| Prices | `place_ticket_prices` | Per visitor category, price status, amount, validity |
| Provenance | `place_sources` | Where each place came from |

## Enumerated types

| Enum | Values |
|---|---|
| `place_type` | `exterior`, `interior`, `guided_tour`, `event` |
| `opening_hours_status` | `known`, `unrestricted`, `unknown` |
| `place_category` | `museum`, `art_gallery`, `theater`, `cinema`, `monument`, `historical_site`, `religious_site`, `park`, `garden`, `square`, `street`, `architecture`, `observation_deck`, `entertainment`, `restaurant`, `cafe`, `bar`, `shopping`, `market`, `nature`, `zoo`, `aquarium`, `sports`, `event_venue` |
| `place_interest` | `history`, `nature`, `food`, `architecture` |
| `visitor_category` | `adult`, `child`, `student`, `senior` |
| `price_status` | `paid`, `free`, `unknown` |

## Conventions

| Concern | Convention |
|---|---|
| Primary keys | `BIGSERIAL` -> Go `int64` |
| Geography | `GEOGRAPHY(POINT, 4326)`; always `ST_MakePoint(longitude, latitude)` - **x is longitude** |
| Arrays | Enum arrays (`place_category[]`, `place_interest[]`) with `cardinality > 0` checks |
| Contact data | `website_url` unique when present; `phone` in E.164 |
| Small durations/positions | `SMALLINT` / `INT` |

## The opening-hours unit rule

This is the most dangerous corner of the schema:

- `place_opening_hours` stores **minutes since the start of the week**: `opens_at BETWEEN (day_of_week-1)*1440 AND day_of_week*1440-1`.
- Exception intervals store **minutes from midnight of the exception date** (`0..1439`).
- The domain consumes **minutes from midnight of a concrete date**.

The repository is responsible for converting the weekly form to the day-relative form before handing data to the domain. Mixing the two units shifts every non-Monday day by whole days.

Rules for working here:

1. A wall-clock minute never crosses a service boundary unconverted.
2. `is_closed = true` means no times; open rows need both times and `closes_at > opens_at`.
3. Intervals may cross midnight (`closes_at` up to `opens_at + 1440`).

## Seed data

`000011_seed_nizhny_novgorod` populates the city with 24 real places (Kremlin, streets, embankments, museums, a church, the fair, the cableway, zoo, a few restaurants and bars).

- Coordinates and contacts come from Wikivoyage and official listings; visit durations and descriptions are estimates.
- `opening_hours_status` is `unrestricted` for open-air places and `unknown` for venues - no weekly schedule is invented.
- The insert is idempotent; the down migration removes only the seeded places by name.

## Invariants

- `places.id > 0`, non-empty trimmed name/description/address, at least one category and interest.
- `website_url` matches `^https?://`, `phone` matches `^\+[0-9]{10,15}$`.
- `visit_duration_minutes > 0` and fits the `SMALLINT` column.
- `status IN ('active', 'inactive', 'temporarily_closed')`.
- Ticket prices: `paid` requires a positive amount and a 3-letter uppercase currency.

## Migrations

```sh
make -C services/route_generator migrate-up
make -C services/route_generator migrate-down
make -C services/route_generator migrate-create name=add_something
```

The same rules as everywhere apply: append-only files, reviewed down migrations, integration tests after applying.
