package users_service

import (
	"context"
	"fmt"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

func (s *UsersService) DeleteUser(
	ctx context.Context,
	userID int64,
) error {
	if userID <= 0 {
		return fmt.Errorf("invalid user id: must be greater than 0, got %d: %w", userID, core_errors.ErrBadRequest)
	}
	return s.usersRepository.DeleteUser(ctx, userID)
}
