# Testing

> How TripMate is tested, what each level is for, and what a red test means.

## TL;DR

- Test **behavior**, not implementation.
- Unit tests are fast; integration tests use a real PostgreSQL; e2e tests run the real server.
- A failing test is a **bug ticket**, not noise - never delete a valid red test to make the suite green.
- Before every commit: `go test ./... -race -count=1`.

## The test pyramid

```mermaid
flowchart TB
    E2E["e2e (build tag)<br/>real server + real database"]
    INT["integration (build tag)<br/>repositories against PostgreSQL"]
    UNIT["unit<br/>domain, services, transport with mocks"]
    E2E --> INT --> UNIT
```

Most tests live at the bottom: pure domain logic and services with mocked repositories. Integration tests prove the SQL actually works. E2E tests prove the wiring.

## Levels

| Level | What it exercises | Dependencies | Tag |
|---|---|---|---|
| Unit | Domain validation, service logic, converters, HTTP/gRPC handlers | Mocks (`gomock`) | none |
| Integration | Repositories, migrations | Real PostgreSQL (Testcontainers) | `integration` |
| E2E | Full request/response across services | Server + databases | `e2e` |
| Fuzz | Parsers and validators against arbitrary input | none | none |
| Benchmark | Hot paths, allocations | none | none |

## Commands

```sh
# everyday
go test ./... -race -count=1

# one package / one test
go test ./internal/core/domain/ -run TestTrip_Validate -v

# integration and e2e (need Docker)
go test -tags integration ./...
go test -tags e2e ./...

# fuzzing (one target at a time)
go test ./internal/core/domain/ -fuzz=FuzzLocalTime -fuzztime=30s

# benchmarks
go test -run=^$ -bench=. -benchmem ./...
```

Make targets wrap the same commands: `make test-unit`, `make test-integration`, `make test-e2e`, `make test`, `make benchmark`.

## Conventions

```go
func TestValidateID(t *testing.T) {
    t.Parallel()

    tests := []struct {
        wantErr error
        name    string
        id      int64
    }{
        {name: "positive", id: 1},
        {name: "zero", id: 0, wantErr: core_errors.ErrInvalidID},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := validateID(tt.id)
            require.ErrorIs(t, err, tt.wantErr)
        })
    }
}
```

- Table-driven with `t.Run`; `t.Parallel` only when there is no shared state.
- `require` for checks that must stop the test; `assert` to keep going.
- `t.Helper()` in helpers so failures point at the caller.
- `t.TempDir()`, `httptest`, `t.Context()` - never hard-coded paths or `context.Background()` in tests.
- No `time.Sleep`: inject a clock or synchronize with channels.
- Mocks are generated: `go generate ./...` (`mockgen`).

## Known-red policy

Some tests are intentionally red: they reproduce a documented bug (see `docs/bug-audit-2026-12-12.md`). They stay in the tree until the bug is fixed - they are the acceptance criterion. A red test must be either a known bug ticket or a new bug you are fixing; anything else is a regression.

## Fuzzing

Use it for parsers and validators:

```go
func FuzzLocalTime(f *testing.F) {
    f.Add("09:30")
    f.Fuzz(func(t *testing.T, value string) {
        lt := LocalTime(value)
        if err := lt.Validate(); err != nil {
            return
        }
        minutes, err := lt.MinutesSinceMidnight()
        require.NoError(t, err)
        require.GreaterOrEqual(t, minutes, 0)
        require.Less(t, minutes, 24*60)
    })
}
```

Property ideas: round-trips, invariants, "never panics", differential tests against a reference implementation.

## Benchmarks

```go
func BenchmarkRouteRead(b *testing.B) {
    b.ReportAllocs()
    for b.Loop() {
        sink, _ = repository.GetRoute(ctx, 1, 1)
    }
}
```

Compare statistically before claiming a win:

```sh
go test -run=^$ -bench=BenchmarkRouteRead -benchmem -count=10 ./... > old.txt
# ... change ...
go test -run=^$ -bench=BenchmarkRouteRead -benchmem -count=10 ./... > new.txt
benchstat old.txt new.txt
```

If `benchstat` says `~`, revert the change.

## Coverage

```sh
go test -cover ./...
go test -coverprofile=cover.out ./... && go tool cover -html=cover.out
```

Coverage is a map of untested paths, not a score. 100% coverage with weak assertions is worthless; 70% with real edge cases is valuable. Do not chase the number.
