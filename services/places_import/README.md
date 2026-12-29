# places_import

`places_import` fills the `places` catalog that the route generator reads. It
is a CLI, not a network service: one run fetches places for a city or a
bounding box, maps them onto the TripMate domain, deduplicates them and writes
them into the `route_generator` PostgreSQL schema. OpenStreetMap is the base
catalog; All The Places GeoJSON files can be imported too.

The route generator only uses rows with `status = 'active'`
(`services/route_generator/internal/features/generate-route/repository/postgres/find_candidates.go`),
so the importer marks active places, refreshes them, and deactivates places
that disappeared upstream.

## Where the schema and enums live

The database is the source of truth. This importer never invents a table or an
enum value: it writes exactly what the route generator migrations create.

| What | Where |
|---|---|
| `cities` | `services/route_generator/migrations/000002_cities.up.sql` |
| `places`, `place_type`, `place_category`, `place_interest`, `opening_hours_status` enums | `services/route_generator/migrations/000003_places.up.sql` |
| `place_opening_hours` | `services/route_generator/migrations/000004_place_opening_hours.up.sql` |
| `place_sources` (provenance) | `services/route_generator/migrations/000005_place_sources.up.sql` |
| opening hour exceptions, intervals, recurring exceptions | `services/route_generator/migrations/000006` ... `000009` |
| `place_ticket_prices` | `services/route_generator/migrations/000010_place_ticket_prices.up.sql` |
| Nizhny Novgorod seed | `services/route_generator/migrations/000011_seed_nizhny_novgorod.up.sql` |

The Go mirror of those enums and models is
`services/places_import/internal/core/domain/`:
`category.go` (`place_category`), `place_type.go` (`place_type`, `status`),
`interest.go` (`place_interest`), `opening_hours.go`
(`opening_hours_status`), `source.go` (`place_sources`) and `place.go`
(`Place` with `Validate` mirroring every table CHECK).

`places.status` is a `VARCHAR(30)` with a CHECK, not an enum; the accepted
values are `active`, `inactive` and `temporarily_closed`.

## How a run works

```
OSM Overpass ──> osm provider ──> domain.Candidate ──> Importer ──> postgres repository
All The Places  ──> alltheplaces provider ──> domain.Candidate ──> Importer ──> postgres repository
Wikimedia API ──> wiki enricher  (description, website, phone)
```

- `internal/features/places/provider/osm/` - Overpass query
  (`BuildQuery`, `overpass.go`), tag mapping (`mapping.go`, `Mapper`), opening
  hours (`opening_hours.go`), ticket prices (`ticket_price.go`),
  Wikipedia/Wikidata enrichment (`wikipedia.go`).
- `internal/features/places/provider/alltheplaces/` - All The Places GeoJSON
  provider (CC0 places and opening hours from companies' own websites).
- `internal/features/places/provider/twogis/` - optional 2GIS enrichment
  (opening hours, phone, website).
- `internal/features/places/service/` - orchestration, city resolution,
  deduplication, statistics (`importer.go`).
- `internal/features/places/repository/postgres/repository.go` - all SQL.
- `cmd/places_import/main.go` - the CLI and the report.

## Sources

- **OpenStreetMap through Overpass** - the base catalog (`-provider osm`, the
  default). Only named objects with a mapped `tourism`, `historic`, `leisure`
  or `amenity` tag are requested (see `tagRules` in `provider/osm/mapping.go`).
- **OpenStreetMap through a local PBF file** - `-pbf region.osm.pbf` streams a
  Geofabrik extract (`https://download.geofabrik.de/`) with bounded memory
  instead of querying Overpass. The same tag filtering and mapping applies;
  `-bbox` keeps one city of a regional file. Only nodes are imported from a
  PBF file (a way or relation has no single coordinate); the report counts the
  skipped ways and relations.
- **All The Places** - `-atp places.geojson` reads a local All The Places
  GeoJSON file (`https://alltheplaces.xyz`, CC0). It uses the same tag rules
  and opening hours parser as OSM. One file is one spider, not a whole city,
  so an unseen place never deactivates anything.
- **Wikipedia/Wikidata** - enrichment of the OSM elements that have
  `wikipedia`/`wikidata` tags (`-wikipedia=false` disables it).
- **2GIS** - optional enrichment (`-provider 2gis` or `all`,
  `TWOGIS_API_KEY` required). It is paged search, so it never prunes.

The city is geocoded with Nominatim unless `-bbox` is given.

## Running an import

Prerequisites: the `route_generator` database is running and reachable from the
host. From the repository root:

```bash
make route-generator-postgres-up
make route-generator-postgres-port-forward   # exposes it on 127.0.0.1:5433
```

Then, from `services/places_import`:

```bash
make import                                  # Nizhny Novgorod, OSM, Wikipedia enrichment
make import CITY="Kazan"                     # any city Nominatim knows
make import ARGS='-city "Nizhny Novgorod" -bbox 56.31,43.99,56.34,44.02 -limit 50'
make dry-run                                 # fetch and map, print the report, write nothing
make bulk-import PBF=/data/nizhny-novgorod.osm.pbf
make bulk-import PBF=/data/volga-fed.osm.pbf ARGS='-city "Nizhny Novgorod" -bbox 56.0,43.5,56.5,44.5'
```

A scheduled run repeats the import until the process is stopped with
Ctrl+C/SIGTERM (it finishes the run in flight first):

```bash
make import ARGS='-city "Nizhny Novgorod" -schedule 6h'
```

The cleanup command lists the places written after a point in time and deletes
them only when `CLEANUP_APPLY=1`, so a verification import can be removed
without touching older data:

```bash
make cleanup CLEANUP_SINCE=2026-12-20T00:00:00Z
make cleanup CLEANUP_SINCE=2026-12-20T00:00:00Z CLEANUP_APPLY=1
```

Without `make`:

```bash
cd services/places_import
ROUTE_GENERATOR_POSTGRES_HOST=127.0.0.1 ROUTE_GENERATOR_POSTGRES_PORT=5433 \
go run ./cmd/places_import -city "Nizhny Novgorod"
```

The database connection is configured like the route generator's:
`POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`, `POSTGRES_SSLMODE`,
`ROUTE_GENERATOR_POSTGRES_HOST` (or `POSTGRES_HOST`) and
`ROUTE_GENERATOR_POSTGRES_PORT` (or `POSTGRES_PORT`, default `5432`);
`POSTGRES_OPTIMEOUT` (default `15s`) bounds one database operation. The
repository `.env` supplies the credentials; the Makefile overrides host and
port for a host run.

Useful flags (`cmd/places_import/main.go`):

| Flag | Meaning |
|---|---|
| `-city` | city name; default `Nizhny Novgorod` |
| `-bbox s,w,n,e` | explicit bounding box, skips geocoding; also filters `-pbf` |
| `-provider osm\|2gis\|all` | which source runs |
| `-pbf file` | stream a local OSM PBF extract instead of Overpass |
| `-atp file` | read a local All The Places GeoJSON file instead of Overpass |
| `-batch N` | streamed candidates per database transaction (default 100) |
| `-limit N` | process at most N mapped places (trial runs) |
| `-dry-run` | no database writes |
| `-refresh=false` | keep existing rows instead of rewriting them |
| `-overpass URL,...` | use specific Overpass mirrors |
| `-wikipedia=false` | disable Wikipedia/Wikidata enrichment |
| `-language ru\|en\|local\|<code>` | output language: `name:<code>`/`description:<code>` are preferred over plain tags, and `local` uses only the plain tags (default `ru`) |
| `-currency EUR` | currency of a free place when OSM gives none (default `RUB`) |
| `-phone-country-code 49` | country code prepended to national phone numbers without `+`; `7` (default) keeps the Russian 8/7 expansion |
| `-schedule 6h` | repeat the import with this interval until stopped |
| `-cleanup-since RFC3339` | list places created and fully synced after it |
| `-cleanup-apply` | with `-cleanup-since`: delete the listed places |

## Importing another country or language

The mapping is configurable without code changes. For European cities use the
plain OSM tags (`name`, `description`), the local currency for free places and
the city's phone country code:

```bash
make dry-run ARGS='-city "Berlin" -language local -currency EUR -phone-country-code 49'
make import  ARGS='-city "Paris" -language local -currency EUR -phone-country-code 33'
make import  ARGS='-city "Berlin" -language en -currency EUR'
```

With `-language en`, `name:en`/`description:en` are preferred and the generated
fallback description is English (`"Museum in Berlin."`). With `-language local`,
the plain `name`/`description` tags win and the fallback description is English.
Unprefixed `wikipedia` tags use the selected language (`ru` by default, `en`
for `local`).

## Adding a city or region

No code change is needed. A city row is created on first import from the
`-city` value, and a region is just a city name with a `-bbox`:

```bash
make import ARGS='-city "Europe" -bbox 35.0,-25.0,72.0,60.0'   # too big for Overpass
make import ARGS='-city "Vladimir" -bbox 56.10,40.35,56.17,40.45'
```

Use a real `-bbox` for large or ambiguous names: Nominatim returns one
administrative area, which may be wider than you expect. For a full city,
prefer the city's own bounding box from Nominatim (the default) and run
without `-limit`.

## Adding a category mapping

OSM categories are a data table, not scattered conditions:

1. Add or extend a `tagRule` in `tagRules`
   (`internal/features/places/provider/osm/mapping.go`). Use only existing
   `domain.Category`, `domain.Interest` and `domain.PlaceType` values from
   `internal/core/domain/`.
2. Add a case to `TestMapElement` in `mapping_test.go`.
3. Run `go test ./internal/features/places/provider/osm/`.

If a value has no suitable target enum, do not invent one: first look for a
synonym in `category.go`, `interest.go` and `place_type.go`. A new enum value
is a route_generator migration plus a domain constant, and must be justified
in the change.

Unknown source values are never dropped silently: the run report counts them
as `unknown <key>=<value>`.

## Reading the report

Each provider run logs one line (`logStats` in `cmd/places_import/main.go`):

```
fetched=312 mapped=180 inserted=150 updated=20 skipped=10 failed=0 deactivated=3 elapsed=42s
```

- `fetched` - raw upstream records read;
- `mapped` - records processed after mapping;
- `inserted` - new places written;
- `updated` - refreshed places or linked sources;
- `skipped` - sources already current (`-refresh=false` or inactive enrichment);
- `failed` - records that could not be stored (see `failure:` lines);
- `deactivated` - places marked `inactive` because their upstream record
  disappeared.

`diagnostic:` lines explain what was dropped, most frequent first, for
example:

```
diagnostic: no matching category x12
diagnostic: unknown tourism=theme_park x7
diagnostic: closed or disused upstream x5
diagnostic: missing name x2
```

During a run, a `progress` line is printed every 100 mapped candidates.

## Deduplication and idempotency

One place is identified by `place_sources (provider, external_type, external_id)`
- a unique constraint in the schema. A candidate whose source row already
exists refreshes or skips that place, so a moved place is updated, not
duplicated.

A candidate without a source row (for example because the upstream element
changed its type) is matched to an existing place only on strong evidence:

1. the same name (case-insensitive) within 50 meters in the same city;
2. otherwise a shared `website_url` **and** the same name.

Everything else is *ambiguous*, never merged, and inserted separately:

- the same name 50-150 meters away - a chain branch, not a duplicate;
- a shared website with a different name - branches sharing a booking site;
- the name matching one place while the website belongs to another.

Ambiguous cases are printed after each run (`ambiguous: "..." ~ "..." (place
N, M m): reason`) and counted in `AmbiguityCount()`. The first ten are listed;
`-dry-run` shows the same report without writing anything. When a candidate is
not merged but another place owns its website, the website is dropped from the
candidate because `website_url` is unique - the place is still stored.

Merging preserves provenance: the candidate's source row is attached to the
existing place (`LinkSource`), so both upstream identities stay recorded.

Writes are transactional: a single place is written with its source, opening
hours, exceptions and prices in one transaction. Streamed bulk imports group
`-batch` candidates into one transaction (`InBatch`) and retry a failed batch
candidate by candidate, so one bad record cannot lose the rest. The prune step
(`DeactivateMissing`) only runs after a complete, unlimited fetch with a
non-empty upstream list, and never on a run with an explicit `-bbox` or on a
PBF bulk import (a regional file is filtered, and its seen identities are not
retained in memory), so one bad run cannot wipe a city.

## Scheduling

`-schedule 6h` keeps the import running every six hours:
`internal/features/places/scheduler/scheduler.go`.

- One run at a time: the guard rejects a second concurrent run instead of
  queueing it.
- A failed run doubles the delay up to 30 minutes, a successful one restores
  the interval; a small random jitter spreads several deployments.
- SIGINT/SIGTERM cancels the run in flight and exits cleanly.
- Each run logs start, finish, the counters and the error.
- Tests inject a fake clock, so they never sleep.

## Auth

`places_import` is a local CLI with no network API, so it has no end-user auth:
it connects to PostgreSQL with the credentials above. Telegram auth belongs to
the HTTP API of `services/app`: when `TELEGRAM_BOT_TOKEN` is set, a middleware
validates the Mini App `initData` HMAC signature and `auth_date` freshness
(`TELEGRAM_AUTH_MAX_AGE`, default `24h`) and rejects an `ownerID`/`userID` path
value that does not match the authenticated Telegram user (`401` missing,
forged or expired; `403` mismatched). Without the token the API keeps the
development trust model and logs a warning at startup.

## Tests

```bash
cd services/places_import
make test-unit          # go test -race ./...
make test-integration   # go test -tags=integration -race ./...
```

Unit tests cover the domain validation, the OSM/2GIS mapping, opening hours,
the Overpass client, the PBF reader and streaming provider, the geocoder, the
importer (dedup, refresh, prune, batching, report), the scheduler and the
repository timeout. Integration tests in
`internal/features/places/repository/postgres/repository_integration_test.go`
and `internal/features/places/provider/osm/pbf_bulk_integration_test.go`
create a throwaway database, apply the route_generator migrations
(`internal/testutils/postgres.go`) and verify every table, batched
transactions and a triple PBF import (insert, skip, refresh - no new rows).
They skip themselves when no database is configured, so `-tags=integration`
also works without infrastructure.

Two more checks are gated by environment variables, so the offline suite
never touches the network:

```bash
TRIPMATE_PBF_FILE=/tmp/monaco-latest.osm.pbf go test -run TestPBFReader_RealGeofabrikFile -v ./internal/features/places/provider/osm/
TRIPMATE_LIVE_WIKI=1 go test -run TestWikiEnricher_LiveMediaWiki -v ./internal/features/places/provider/osm/
```

To run them locally, start the database and its port-forwarder as above, then:

```bash
POSTGRES_USER=tripmate POSTGRES_PASSWORD=... POSTGRES_DB=tripmate \
POSTGRES_SSLMODE=disable ROUTE_GENERATOR_POSTGRES_HOST=127.0.0.1 ROUTE_GENERATOR_POSTGRES_PORT=5433 \
go test -tags=integration -race -count=1 ./...
```

## Known limitations

- Overpass is a shared public API: use it for development, tests and small
  bounding boxes. For a whole region use `-pbf` with a Geofabrik extract.
- The PBF bulk import reads nodes only: ways and relations (some parks,
  buildings and chains are mapped as ways) are counted in the report but not
  imported. It also never prunes, because it does not retain every seen id.
- The OSM `opening_hours` parser supports a subset of the specification.
  Unsupported syntax is ignored as a whole (the status falls back to
  `unrestricted`/`unknown`), never stored partially.
- Deduplication is deterministic but conservative: exact name + distance or
  name + website. There is no fuzzy or brand matching, so differently named
  duplicates survive as separate places - and are reported as ambiguous
  instead of being merged blindly.
- The 2GIS provider is an enrichment source only; it cannot prove that a place
  disappeared.
- The scheduler runs inside one process: concurrency is guarded there, not
  across several machines.
- Ticket prices are imported from OSM `charge`/`fee` tags only; most places
  have none.
