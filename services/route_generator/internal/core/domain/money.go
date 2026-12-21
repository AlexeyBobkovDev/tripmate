package domain

import core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"

// Money is an amount in minor currency units (kopeks for RUB) together with
// its currency code.
type Money struct {
	Currency         string
	AmountMinorUnits int64
}

// Validate checks that the amount is positive and the currency is RUB. It
// returns ErrInvalidBudget or ErrUnsupportedCurrency, which match with errors.Is.
func (m Money) Validate() error {
	if m.AmountMinorUnits <= 0 {
		return core_errors.ErrInvalidBudget
	}
	if m.Currency != "RUB" {
		return core_errors.ErrUnsupportedCurrency
	}

	return nil
}
