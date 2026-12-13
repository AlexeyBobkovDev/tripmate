package core_pgx_pool_adapters

import (
	"errors"
	"fmt"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"
	core_postgres_pool_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/repository/postgres/pool/errors"
)

// MapErrors converts pgx and PostgreSQL errors into project sentinel errors:
// no rows, foreign-key violations, unique violations (ErrConflict) and unknown
// errors. The results match the sentinels with errors.Is.
func MapErrors(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return core_postgres_pool_errors.ErrNoRows
	}

	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.Code {
		case pgerrcode.ForeignKeyViolation:
			return fmt.Errorf(
				"%w: %w",
				core_postgres_pool_errors.ErrViolatedForeignKey,
				err,
			)
		case pgerrcode.UniqueViolation:
			return fmt.Errorf(
				"%w: %w",
				core_errors.ErrConflict,
				err,
			)
		}
	}

	return fmt.Errorf(
		"%w: %w",
		core_postgres_pool_errors.ErrUnknown,
		err,
	)
}
