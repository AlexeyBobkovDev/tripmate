package generate_route_postgres_repository

import core_postgres_pool "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/repository/postgres/pool"

// GenerateRouteRepository reads route-generation data from PostgreSQL.
type GenerateRouteRepository struct {
	pool core_postgres_pool.Pool
}

// NewGenerateRouteRepository wraps pool in a repository.
func NewGenerateRouteRepository(
	pool core_postgres_pool.Pool,
) *GenerateRouteRepository {
	return &GenerateRouteRepository{
		pool: pool,
	}
}
