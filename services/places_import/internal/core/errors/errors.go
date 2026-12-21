// Package core_errors defines the sentinel errors of the places importer.
//
// Every domain validation error wraps one of these sentinels, so callers
// classify failures with errors.Is instead of matching messages. The package
// is named core_errors to avoid clashing with the standard errors package.
package core_errors

import "errors"

// Sentinel errors for place validation. Each matches with errors.Is.
var (
	ErrInvalidPlaceName     = errors.New("invalid place name: must not be empty and at most 255 characters")
	ErrInvalidDescription   = errors.New("invalid place description: must not be empty")
	ErrInvalidAddress       = errors.New("invalid address: must not be empty")
	ErrInvalidPlaceType     = errors.New("invalid place type: must be a supported place type")
	ErrInvalidCategories    = errors.New("invalid categories: must contain at least one supported category")
	ErrInvalidInterests     = errors.New("invalid interests: must contain at least one supported interest")
	ErrInvalidLatitude      = errors.New("invalid latitude: must be a finite number between -90 and 90")
	ErrInvalidLongitude     = errors.New("invalid longitude: must be a finite number between -180 and 180")
	ErrInvalidWebsiteURL    = errors.New("invalid website URL: must be an http(s) URL without spaces")
	ErrInvalidPhoneNumber   = errors.New("invalid phone number: must be a valid E.164 number")
	ErrInvalidVisitDuration = errors.New("invalid visit duration: must be a positive number of minutes that fits SMALLINT")
	ErrInvalidOpeningStatus = errors.New("invalid opening hours status: must be known, unrestricted or unknown")
	ErrInvalidPlaceStatus   = errors.New("invalid place status: must be active, inactive or temporarily_closed")
)

// Sentinel errors for weekly opening hours. Each matches with errors.Is.
var (
	ErrInvalidDayOfWeek    = errors.New("invalid day of week: must be between 1 and 7")
	ErrInvalidOpeningHours = errors.New("invalid opening hours: open days need ordered times inside the day and closed days need empty times")
)

// ErrInvalidBBox is returned when a bounding box is not south,west,north,east
// with valid coordinates.
var ErrInvalidBBox = errors.New("invalid bounding box")

// ErrGeocodingFailed is returned when a city cannot be resolved to a bounding
// box. It wraps the HTTP, JSON or empty-result cause when there is one.
var ErrGeocodingFailed = errors.New("geocoding failed")

// Sentinel errors for one-off and recurring opening hour exceptions. Each
// matches with errors.Is.
var (
	ErrInvalidExceptionDate     = errors.New("invalid exception date: must be set")
	ErrInvalidExceptionReason   = errors.New("invalid exception reason: must not be empty")
	ErrInvalidExceptionInterval = errors.New("invalid exception interval: times must be ordered and inside one day")
	ErrInvalidRecurrenceType    = errors.New("invalid recurrence type: must be annual_date or nth_weekday_of_month")
	ErrInvalidRecurrenceFields  = errors.New("invalid recurrence fields: they must match the recurrence type")
	ErrInvalidRecurrenceMonth   = errors.New("invalid recurrence month: must be between 1 and 12")
	ErrInvalidRecurrenceDay     = errors.New("invalid recurrence day of month: must be a valid day of the month")
	ErrInvalidRecurrenceWeekday = errors.New("invalid recurrence day of week: must be between 1 and 7")
	ErrInvalidRecurrenceWeek    = errors.New("invalid recurrence week of month: must be between 1 and 5 or -1")
	ErrInvalidValidFrom         = errors.New("invalid valid_from: must be set")
	ErrInvalidValidUntil        = errors.New("invalid valid_until: must be after valid_from")
)

// Sentinel errors for ticket prices. Each matches with errors.Is.
var (
	ErrInvalidVisitorCategory = errors.New("invalid visitor category: must be adult, child, student or senior")
	ErrInvalidPriceStatus     = errors.New("invalid price status: must be paid, free or unknown")
	ErrInvalidPrice           = errors.New("invalid price: paid and free prices need an amount and currency, unknown prices need none")
	ErrInvalidCurrency        = errors.New("invalid currency: must be a three letter uppercase code")
	ErrInvalidVerifiedAt      = errors.New("invalid verified_at: must be set")
)

// Sentinel errors for place sources. Each matches with errors.Is.
var (
	ErrInvalidProvider        = errors.New("invalid provider: must not be empty")
	ErrInvalidExternalType    = errors.New("invalid external type: must not be empty")
	ErrInvalidExternalID      = errors.New("invalid external id: must be greater than 0")
	ErrInvalidSourceURL       = errors.New("invalid source URL: must be an http(s) URL")
	ErrInvalidSourceUpdatedAt = errors.New("invalid source updated_at: must be set")
)
