package trips_postgres_repository

import (
	core_postgres_pool "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool"
)

// TripsRepository persists and reads trips in PostgreSQL.
type TripsRepository struct {
	pool core_postgres_pool.Pool
}

// NewTripsRepository returns a repository backed by pool.
func NewTripsRepository(
	pool core_postgres_pool.Pool,
) *TripsRepository {
	return &TripsRepository{
		pool: pool,
	}
}
