package domain

import core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"

// Money is an amount in minor currency units together with its currency.
type Money struct {
	Currency         string `json:"currency"              validate:"required,alpha"  example:"RUB"`
	AmountMinorUnits int64  `json:"amount_minor_units"    validate:"required,min=1"  example:"1500000"`
}

// Validate checks that the amount is positive and the currency is supported. It
// returns ErrInvalidBudget or ErrUnsupportedCurrency, which match with
// errors.Is.
func (m Money) Validate() error {
	if m.AmountMinorUnits <= 0 {
		return core_errors.ErrInvalidBudget
	}
	if m.Currency != "RUB" {
		return core_errors.ErrUnsupportedCurrency
	}

	return nil
}
