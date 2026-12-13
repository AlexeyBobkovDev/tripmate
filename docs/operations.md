# Operations

> Configuration, migrations, logs, timeouts and the troubleshooting runbook.

## TL;DR

- Everything is configured through environment variables, validated at startup.
- Migrations are append-only, per service, with up/down pairs.
- Logs are structured (`zap`) and written to `LOGGER_FOLDER`.
- Every database operation is bounded by `POSTGRES_OPTIMEOUT`.
- Shutdown is graceful, with a 5-second budget.

## Configuration

All configuration comes from the environment (`envconfig`), grouped per component:

| Group | Variables | Notes |
|---|---|---|
| PostgreSQL | `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`, `POSTGRES_HOST`, `POSTGRES_PORT`, `POSTGRES_SSLMODE`, `POSTGRES_OPTIMEOUT` | `OPTIMEOUT` required, `> 0` |
| HTTP server (app) | `APP_SERVER_ADDR` | listen address |
| gRPC server (generator) | `ROUTE_GENERATOR_SERVER_ADDR`, `ROUTE_GENERATOR_SERVER_TO_CONNECT` | listen / dial target |
| Logger | `LOGGER_LEVEL`, `LOGGER_FOLDER` | level defaults to `DEBUG`; folder required |
| Password hasher | `PASSWORDHASHER_*` | Argon2id parameters |
| Rate limiting | `MAX_REQUESTS_AMOUNT`, `WINDOW_SIZE` | both required, `> 0` |
| CORS | `CORS_ALLOWED_ORIGINS`, `CORS_ALLOWED_METHODS`, `CORS_ALLOWED_HEADERS` | comma-separated lists |
| Time | `TIME_ZONE` | IANA name, e.g. `Europe/Moscow` |

`.env.example` is the canonical template. Startup fails fast on missing or invalid values - that is intentional: a misconfigured service should not run half-broken.

## Migrations

Each service owns its migration stream (`services/<svc>/migrations`), managed by `golang-migrate`.

```sh
make -C services/app migrate-up
make -C services/app migrate-down
make -C services/app migrate-create name=add_something
```

Rules:

1. **Never edit an applied migration.** Add a new one - existing databases will not re-run old files.
2. Every up has a down. A down that cannot work (e.g. narrowing a column) must say so in a comment.
3. Review both directions before applying.
4. Migrations run in CI and in integration tests against fresh databases - keep them deterministic and idempotent where reasonable.
5. Seed data (e.g. Nizhny Novgorod places) belongs in its own migration with a guarded, non-destructive down.

## Logs and tracing

- Structured JSON-ish logs via `zap`; one file per process start in `LOGGER_FOLDER`.
- Each request gets an `X-Request-ID`, propagated through context and included in log fields.
- Start/stop of each request is logged at `DEBUG`; errors at `ERROR` with the stack for panics.
- Log levels: `DEBUG` in development, `INFO` in production.

## Timeouts and graceful shutdown

| What | Where | Default |
|---|---|---|
| DB operation | `POSTGRES_OPTIMEOUT` | configured |
| HTTP read/write/idle | server config | set explicitly |
| gRPC | context deadlines from clients | propagated |
| Shutdown | `main` | 5 s, then forced close |

The shutdown context derives from the request context with `context.WithoutCancel`, so values (logger, request ID) survive while cancellation does not - shutdown gets its own 5-second budget.

## Troubleshooting

| Symptom | Likely cause | Fix |
|---|---|---|
| `connection refused` to Postgres | DB not running / wrong port | `make app-postgres-up`, check `.env` |
| `dirty database version` on migrate | A failed migration | Fix the SQL, `migrate force <version>`, re-run |
| Times shift by hours | Process time zone differs from UTC while data is wall-clock | Run with `TZ=UTC`, keep wall-clock values as `TIME`/minutes |
| `429 Too Many Requests` in tests | Shared rate limiter across test cases | Separate client IPs/tokens or disable the limiter for that test |
| Logs in the wrong directory | `LOGGER_FOLDER` missing/relative | Set an absolute path |
| Tests pass locally, fail in CI | Time zone, parallelism or ordering | `-race -shuffle=on`, `TZ=UTC`, `-count=1` |
| Port already in use | Another service or old container | `docker compose down`, change the port |

## Deployment checklist

Before exposing a service:

- [ ] Real authentication/authorization (Telegram identity or else).
- [ ] Secrets from a secret manager, not `.env` files.
- [ ] TLS terminated in front of both services; gRPC with TLS.
- [ ] Database backups and a tested restore.
- [ ] Health/readiness endpoints wired to the orchestrator.
- [ ] Alerts on error rate, latency and DB saturation.
- [ ] Resource limits and connection-pool sizing.
- [ ] Rate limiter keyed by an authenticated identity, not a stub.
- [ ] CORS restricted to real origins.
