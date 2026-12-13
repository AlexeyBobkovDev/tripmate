package core_pgx_pool_adapters

import "github.com/jackc/pgx/v5/pgconn"

// PgxCommandTag adapts pgconn.CommandTag to core_postgres_pool.CommandTag.
type PgxCommandTag struct {
	pgconn.CommandTag
}
