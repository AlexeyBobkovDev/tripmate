package core_pgx_pool_adapters

import (
	"github.com/jackc/pgx/v5"
)

// PgxRows adapts pgx rows to the pool Rows interface, translating errors.
type PgxRows struct {
	pgx.Rows
}

// Scan scans the current row into dest and translates any driver error via
// MapErrors.
func (r PgxRows) Scan(dest ...any) error {
	if err := r.Rows.Scan(dest...); err != nil {
		return MapErrors(err)
	}

	return nil
}

// Next advances to the next row and reports whether one is available.
func (r PgxRows) Next() bool {
	return r.Rows.Next()
}

// Close releases the rows. It must be called when iteration ends.
func (r PgxRows) Close() {
	r.Rows.Close()
}

// Err returns the error encountered during iteration, translated via
// MapErrors, or nil.
func (r PgxRows) Err() error {
	return MapErrors(r.Rows.Err())
}

// CommandTag returns the command tag of the executed statement.
func (r PgxRows) CommandTag() PgxCommandTag {
	return PgxCommandTag{r.Rows.CommandTag()}
}
