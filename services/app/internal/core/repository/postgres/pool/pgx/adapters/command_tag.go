package core_pgx_pool_adapters

import "github.com/jackc/pgx/v5/pgconn"

// PgxCommandTag adapts a pgx command tag to the pool CommandTag interface.
type PgxCommandTag struct {
	pgconn.CommandTag
}
