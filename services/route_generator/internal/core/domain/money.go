package domain

import core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"

type Money struct {
	Currency         string
	AmountMinorUnits int64
}

func (m Money) Validate() error {
	if m.AmountMinorUnits <= 0 {
		return core_errors.ErrInvalidBudget
	}
	if m.Currency != "RUB" {
		return core_errors.ErrUnsupportedCurrency
	}

	return nil
}
