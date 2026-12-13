package users_service

import (
	"context"
	"fmt"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

// GetUser returns userID. An invalid ID returns an error wrapping
// ErrBadRequest; ErrNotFound is returned when the user does not exist.
func (s *UsersService) GetUser(
	ctx context.Context,
	userID int64,
) (*domain.User, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("invalid user id: must be greater than 0, got %d: %w", userID, core_errors.ErrBadRequest)
	}
	return s.usersRepository.GetUser(ctx, userID)
}
