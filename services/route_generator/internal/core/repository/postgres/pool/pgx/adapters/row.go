package core_pgx_pool_adapters

import "github.com/jackc/pgx/v5"

// PgxRow adapts pgx.Row and maps scan errors.
type PgxRow struct {
	pgx.Row
}

// Scan copies the row into dest and maps pgx errors.
func (r PgxRow) Scan(dest ...any) error {
	if err := r.Row.Scan(dest...); err != nil {
		return MapErrors(err)
	}

	return nil
}
