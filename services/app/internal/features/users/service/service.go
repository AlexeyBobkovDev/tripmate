package users_service

import (
	"context"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
)

//go:generate mockgen -source=service.go -destination=mocks/user_repository.go -package mocks
type UsersRepository interface {
	CreateUser(
		ctx context.Context,
		user *domain.UserCreate,
	) (*domain.User, error)
	GetUser(
		ctx context.Context,
		userID int64,
	) (*domain.User, error)
	DeleteUser(
		ctx context.Context,
		userID int64,
	) error
	PatchUser(
		ctx context.Context,
		userID int64,
		user *domain.User,
	) (*domain.User, error)
}

type UsersService struct {
	usersRepository UsersRepository
	passwordHasher  PasswordManager
}

func NewUsersService(
	usersRepository UsersRepository,
	passwordHasher PasswordManager,
) *UsersService {
	return &UsersService{
		usersRepository: usersRepository,
		passwordHasher:  passwordHasher,
	}
}
