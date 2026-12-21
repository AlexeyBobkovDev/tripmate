package routes_postgres_repository

import (
	"time"

	core_postgres_pool "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool"
)

// RoutesRepository persists and reads routes in PostgreSQL.
type RoutesRepository struct {
	pool core_postgres_pool.Pool
}

// NewRoutesRepository returns a repository backed by pool.
func NewRoutesRepository(
	pool core_postgres_pool.Pool,
) *RoutesRepository {
	return &RoutesRepository{
		pool: pool,
	}
}

// durationToSeconds converts a duration to whole seconds for the BIGINT
// duration column.
func durationToSeconds(duration time.Duration) int64 {
	return int64(duration / time.Second)
}

// durationFromSeconds converts a stored seconds count back to a duration.
func durationFromSeconds(seconds int64) time.Duration {
	return time.Duration(seconds) * time.Second
}
