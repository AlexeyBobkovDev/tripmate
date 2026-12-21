package domain

import (
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/errors"
)

// Interest is what a visitor cares about at a place. The values mirror the
// route_generator.place_interest enum.
type Interest string

// Supported interests, one per route_generator.place_interest value.
const (
	InterestHistory      Interest = "history"
	InterestNature       Interest = "nature"
	InterestFood         Interest = "food"
	InterestArchitecture Interest = "architecture"
)

// AllowedInterests is the set of interests the database enum accepts.
var AllowedInterests = map[Interest]struct{}{
	InterestHistory:      {},
	InterestNature:       {},
	InterestFood:         {},
	InterestArchitecture: {},
}

// validateInterests checks that the list is neither empty nor contains an
// unsupported value, mirroring the places_interests constraint.
func validateInterests(interests []Interest) error {
	if len(interests) == 0 {
		return core_errors.ErrInvalidInterests
	}
	for _, interest := range interests {
		if _, ok := AllowedInterests[interest]; !ok {
			return core_errors.ErrInvalidInterests
		}
	}
	return nil
}
