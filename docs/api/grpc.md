# gRPC API (`services/route_generator`)

The planner is a gRPC service. Contracts live in `contracts/proto/tripmate/route_generator/` and generated Go code in `contracts/gen/go` - never edit generated files by hand.

## Service

```proto
service RouteGeneratorService {
  rpc GenerateRoute(GenerateRouteRequest) returns (GenerateRouteResponse);
}
```

```mermaid
sequenceDiagram
    participant A as app (client)
    participant V as Validation interceptor
    participant S as RouteGeneratorService
    participant R as Repository
    participant DB as PostgreSQL

    A->>V: GenerateRoute(request)
    V->>V: protovalidate request
    V->>S: valid request
    S->>R: FindCandidates / opening hours / prices
    R->>DB: SQL
    DB-->>R: rows
    S->>S: build itinerary
    S-->>V: response
    V->>V: protovalidate response
    V-->>A: GenerateRouteResponse
```

## Request

`GenerateRouteRequest` describes the planning constraints:

| Field group | Meaning |
|---|---|
| `name`, `planning_area` | Trip label and the city to plan in |
| `start_coordinates` | Where the day starts |
| `start_date`, `end_date` | Calendar range to plan |
| `daily_schedule` | Earliest/latest times available each day (`HH:MM`) |
| `meal_requirements` | Meal type, time window, duration, budget |
| `budget` | Trip budget (`amount_minor_units`, `currency`) |
| `interests` | History, nature, food, architecture |
| `time_zone` | IANA zone of the destination |

## Response

`GenerateRouteResponse` carries a route:

```text
Route
└── days[]            (date, day_number)
    ├── stops[]       (place, position, coordinates, arrival/departure,
    │                  visit duration, opening hours, categories, interests)
    └── legs[]        (from_stop, to_stop, travel mode, distance, duration)
```

Travel modes: walking, cycling, driving, transit.

## Validation

Both request and response are validated by the protovalidate interceptor against the `buf.validate` rules in the proto files (`gt`, `min_items`, CEL expressions, ...). A validation failure is returned as `InvalidArgument` with field-level violations in the status details.

The rules are part of the contract: if a value can legally exist in the database but the proto forbids it, that is a contract bug, not a client bug.

## Status codes

| Code | When |
|---|---|
| `InvalidArgument` | Request fails proto validation, or domain validation of input |
| `NotFound` | Referenced data does not exist |
| `Canceled` / `DeadlineExceeded` | Context canceled or deadline hit (propagated, not rewritten) |
| `Internal` | Unexpected failure - bug, malformed dependency response |
| `Unavailable` | A dependency (e.g. database) is unreachable |

Rules:

- Map errors **once** at the transport boundary; never re-wrap an error that is already a `status.Error` (that nests the serialized status in the message and drops details).
- Preserve the code and message when adding context: `status.Errorf(status.Code(err), "generate route: %s", status.Convert(err).Message())`.
- Details from the original status survive only if the status is passed through unchanged.

## Deadlines and resources

- Clients should always set a deadline on the RPC.
- The server bounds database work with `POSTGRES_OPTIMEOUT`; a hung query cannot hold the RPC forever.
- The connection pool is shared per process; long-running handlers must not hold connections while doing CPU work.

## Compatibility

The proto module is checked by `buf breaking` against `main`. Rules: additive changes only - new fields with new numbers, never renumber or change types; deprecate with `reserved` instead of deleting.

```sh
cd contracts
buf lint
buf breaking --against '../.git#branch=main,subdir=contracts/proto'
buf generate
```
