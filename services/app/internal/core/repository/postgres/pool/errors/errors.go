package core_postgres_pool_errors

import (
	"errors"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

// Database-level sentinels produced by MapErrors; each carries CategoryDatabase.
var (
	errNoRows             = errors.New("database: no rows found")
	ErrNoRows             = core_errors.NewError(errNoRows, core_errors.CategoryDatabase)
	errViolatedForeignKey = errors.New("database: foreign key violation")
	ErrViolatedForeignKey = core_errors.NewError(errViolatedForeignKey, core_errors.CategoryDatabase)
	errUnknown            = errors.New("database: unknown error")
	ErrUnknown            = core_errors.NewError(errUnknown, core_errors.CategoryDatabase)
)
