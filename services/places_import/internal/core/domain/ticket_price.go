package domain

import (
	"regexp"
	"strings"
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/errors"
)

// urlPattern matches the http(s) URLs accepted by the database CHECKs.
var urlPattern = regexp.MustCompile(`^https?://`)

// currencyPattern matches the three letter uppercase currency codes.
var currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)

// ValidateURL checks that value is an http(s) URL without spaces, mirroring
// the website and source URL constraints.
func ValidateURL(value string) error {
	if !urlPattern.MatchString(value) || strings.ContainsAny(value, " \t\n") {
		return core_errors.ErrInvalidWebsiteURL
	}
	return nil
}

// VisitorCategory is the visitor a ticket price applies to. The values mirror
// the route_generator.visitor_category enum.
type VisitorCategory string

// Supported visitor categories.
const (
	VisitorCategoryAdult   VisitorCategory = "adult"
	VisitorCategoryChild   VisitorCategory = "child"
	VisitorCategoryStudent VisitorCategory = "student"
	VisitorCategorySenior  VisitorCategory = "senior"
)

// AllowedVisitorCategories is the set of visitor categories the database enum
// accepts.
var AllowedVisitorCategories = map[VisitorCategory]struct{}{
	VisitorCategoryAdult:   {},
	VisitorCategoryChild:   {},
	VisitorCategoryStudent: {},
	VisitorCategorySenior:  {},
}

// PriceStatus describes how much is known about a ticket price. The values
// mirror the route_generator.price_status enum.
type PriceStatus string

// Supported price statuses.
const (
	PriceStatusPaid    PriceStatus = "paid"
	PriceStatusFree    PriceStatus = "free"
	PriceStatusUnknown PriceStatus = "unknown"
)

// AllowedPriceStatuses is the set of price statuses the database enum accepts.
var AllowedPriceStatuses = map[PriceStatus]struct{}{
	PriceStatusPaid:    {},
	PriceStatusFree:    {},
	PriceStatusUnknown: {},
}

// TicketPrice is one row of route_generator.place_ticket_prices.
type TicketPrice struct {
	// PriceMinorUnits is the amount in hundredths of the currency unit; nil
	// for an unknown price.
	PriceMinorUnits *int64
	// Currency is the ISO 4217 code; nil for an unknown price.
	Currency *string
	// ValidFrom is when the price takes effect; ValidTo is optional.
	ValidFrom time.Time
	ValidTo   *time.Time
	// SourceURL is optional provenance for the price.
	SourceURL *string
	// VerifiedAt is when the price was last checked upstream.
	VerifiedAt      time.Time
	VisitorCategory VisitorCategory
	PriceStatus     PriceStatus
}

// Validate mirrors the ticket price table constraints.
func (p TicketPrice) Validate() error {
	err := error(nil)
	if _, ok := AllowedVisitorCategories[p.VisitorCategory]; !ok {
		err = joinError(core_errors.ErrInvalidVisitorCategory, err)
	}
	if _, ok := AllowedPriceStatuses[p.PriceStatus]; !ok {
		err = joinError(core_errors.ErrInvalidPriceStatus, err)
	}
	err = joinError(p.validateAmount(), err)
	if p.ValidTo != nil && !p.ValidTo.After(p.ValidFrom) {
		err = joinError(core_errors.ErrInvalidValidUntil, err)
	}
	err = joinError(validateOptionalURL(p.SourceURL), err)
	if p.VerifiedAt.IsZero() {
		err = joinError(core_errors.ErrInvalidVerifiedAt, err)
	}
	return err
}

// validateAmount mirrors the place_ticket_prices_price constraint.
func (p TicketPrice) validateAmount() error {
	switch p.PriceStatus {
	case PriceStatusPaid, PriceStatusFree:
		if p.PriceMinorUnits == nil || p.Currency == nil {
			return core_errors.ErrInvalidPrice
		}
		if p.PriceStatus == PriceStatusPaid && *p.PriceMinorUnits <= 0 {
			return core_errors.ErrInvalidPrice
		}
		if p.PriceStatus == PriceStatusFree && *p.PriceMinorUnits != 0 {
			return core_errors.ErrInvalidPrice
		}
		if !currencyPattern.MatchString(*p.Currency) {
			return core_errors.ErrInvalidCurrency
		}
		return nil
	case PriceStatusUnknown:
		if p.PriceMinorUnits != nil || p.Currency != nil {
			return core_errors.ErrInvalidPrice
		}
		return nil
	default:
		return core_errors.ErrInvalidPriceStatus
	}
}
