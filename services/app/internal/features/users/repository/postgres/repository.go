package users_postgres_repository

import (
	core_postgres_pool "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool"
)

// UsersRepository persists and reads users in PostgreSQL.
type UsersRepository struct {
	pool core_postgres_pool.Pool
}

// NewUsersRepository returns a repository backed by pool.
func NewUsersRepository(
	pool core_postgres_pool.Pool,
) *UsersRepository {
	return &UsersRepository{
		pool: pool,
	}
}
