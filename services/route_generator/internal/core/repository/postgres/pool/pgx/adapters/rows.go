package core_pgx_pool_adapters

import (
	"github.com/jackc/pgx/v5"
)

// PgxRows adapts pgx.Rows and maps iteration errors.
type PgxRows struct {
	pgx.Rows
}

// Scan copies the current row into dest and maps pgx errors.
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

// Close releases the rows.
func (r PgxRows) Close() {
	r.Rows.Close()
}

// Err returns the first iteration error, mapped to project sentinels.
func (r PgxRows) Err() error {
	return MapErrors(r.Rows.Err())
}

// CommandTag returns the tag of the executed statement.
func (r PgxRows) CommandTag() PgxCommandTag {
	return PgxCommandTag{r.Rows.CommandTag()}
}
