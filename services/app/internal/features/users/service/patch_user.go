package users_service

import (
	"context"
	"errors"
	"fmt"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

// PatchUser applies userPatch to userID. It returns ErrConflict when the patch
// targets a stale version and an error wrapping ErrBadRequest when the patch is
// invalid; an invalid ID also wraps ErrBadRequest.
func (s *UsersService) PatchUser(
	ctx context.Context,
	userID int64,
	userPatch *domain.UserPatch,
) (*domain.User, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("invalid user id: must be greater than 0, got %d: %w", userID, core_errors.ErrBadRequest)
	}
	user, err := s.usersRepository.GetUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user %d: %w", userID, err)
	}
	if user.Version != userPatch.Version {
		return nil, fmt.Errorf(
			"patch user %d: expected version %d, current version %d: %w",
			userID,
			userPatch.Version,
			user.Version,
			core_errors.ErrConflict,
		)
	}
	if err = user.ApplyPatch(userPatch); err != nil {
		return nil, fmt.Errorf("apply user patch: %w", errors.Join(err, core_errors.ErrBadRequest))
	}

	user, err = s.usersRepository.PatchUser(ctx, userID, user)
	if err != nil {
		return nil, fmt.Errorf("patch user: %w", err)
	}

	return user, nil
}
