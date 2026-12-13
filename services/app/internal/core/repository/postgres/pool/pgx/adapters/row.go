package core_pgx_pool_adapters

import "github.com/jackc/pgx/v5"

// PgxRow adapts a pgx row to the pool Row interface, translating scan errors.
type PgxRow struct {
	pgx.Row
}

// Scan scans the row into dest and translates any driver error via MapErrors.
func (r PgxRow) Scan(dest ...any) error {
	if err := r.Row.Scan(dest...); err != nil {
		return MapErrors(err)
	}

	return nil
}
