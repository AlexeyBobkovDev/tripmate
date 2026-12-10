package domain

import (
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"
)

func validateID[T ~int | ~int64](id T) error {
	if id <= 0 {
		return core_errors.ErrInvalidID
	}

	return nil
}
