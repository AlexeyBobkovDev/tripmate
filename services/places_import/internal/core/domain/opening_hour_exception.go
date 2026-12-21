package domain

import (
	"strings"
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/errors"
)

// OpeningHourException is one row of
// route_generator.place_opening_hour_exceptions with its intervals.
type OpeningHourException struct {
	// ExceptionDate is the day the exception applies to, at UTC midnight.
	ExceptionDate time.Time
	// Reason describes the exception; the database requires it non-empty.
	Reason string
	// SourceURL is optional provenance for the exception.
	SourceURL *string
	// Intervals are the time ranges of an open exception; empty when closed.
	Intervals []OpeningHourInterval
	// IsClosed marks a full-day closure.
	IsClosed bool
}

// Validate mirrors the exception table constraints.
func (e OpeningHourException) Validate() error {
	err := error(nil)
	if e.ExceptionDate.IsZero() {
		err = joinError(core_errors.ErrInvalidExceptionDate, err)
	}
	if strings.TrimSpace(e.Reason) == "" {
		err = joinError(core_errors.ErrInvalidExceptionReason, err)
	}
	err = joinError(validateOptionalURL(e.SourceURL), err)
	for _, interval := range e.Intervals {
		err = joinError(interval.Validate(), err)
	}
	return err
}

// RecurrenceType selects how a recurring exception repeats. The values mirror
// the route_generator.exception_recurrence_type enum.
type RecurrenceType string

// Supported recurrence types.
const (
	RecurrenceAnnualDate        RecurrenceType = "annual_date"
	RecurrenceNthWeekdayOfMonth RecurrenceType = "nth_weekday_of_month"
)

// AllowedRecurrenceTypes is the set of recurrence types the database enum
// accepts.
var AllowedRecurrenceTypes = map[RecurrenceType]struct{}{
	RecurrenceAnnualDate:        {},
	RecurrenceNthWeekdayOfMonth: {},
}

// RecurringException is one row of
// route_generator.place_opening_hour_recurring_exceptions with its intervals.
type RecurringException struct {
	// ValidFrom is when the recurrence starts; ValidUntil is optional.
	ValidFrom  time.Time
	ValidUntil *time.Time
	// Reason and SourceURL are optional provenance.
	Reason    *string
	SourceURL *string
	// Month, DayOfMonth, DayOfWeek and WeekOfMonth are set according to
	// RecurrenceType: a date for annual_date, a weekday and week for
	// nth_weekday_of_month.
	Month          *int
	DayOfMonth     *int
	DayOfWeek      *int
	WeekOfMonth    *int
	RecurrenceType RecurrenceType
	// Intervals are the time ranges of an open exception; empty when closed.
	Intervals []OpeningHourInterval
	// IsClosed marks a full-day closure.
	IsClosed bool
}

// Validate mirrors the recurring exception table constraints.
func (e RecurringException) Validate() error {
	err := error(nil)
	if e.ValidFrom.IsZero() {
		err = joinError(core_errors.ErrInvalidValidFrom, err)
	}
	if e.ValidUntil != nil && !e.ValidUntil.After(e.ValidFrom) {
		err = joinError(core_errors.ErrInvalidValidUntil, err)
	}
	if e.Reason != nil && strings.TrimSpace(*e.Reason) == "" {
		err = joinError(core_errors.ErrInvalidExceptionReason, err)
	}
	err = joinError(validateOptionalURL(e.SourceURL), err)
	err = joinError(e.validateRecurrence(), err)
	for _, interval := range e.Intervals {
		err = joinError(interval.Validate(), err)
	}
	return err
}

// validateRecurrence mirrors the place_recurring_recurrence_type constraint
// and the field range checks.
func (e RecurringException) validateRecurrence() error {
	switch e.RecurrenceType {
	case RecurrenceAnnualDate:
		return e.validateAnnualFields()
	case RecurrenceNthWeekdayOfMonth:
		return e.validateNthWeekdayFields()
	default:
		return core_errors.ErrInvalidRecurrenceType
	}
}

// validateAnnualFields checks an annual_date recurrence.
func (e RecurringException) validateAnnualFields() error {
	if e.Month == nil || e.DayOfMonth == nil || e.DayOfWeek != nil || e.WeekOfMonth != nil {
		return core_errors.ErrInvalidRecurrenceFields
	}
	return e.validateAnnualDate()
}

// validateNthWeekdayFields checks an nth_weekday_of_month recurrence.
func (e RecurringException) validateNthWeekdayFields() error {
	if e.Month != nil || e.DayOfMonth != nil || e.DayOfWeek == nil || e.WeekOfMonth == nil {
		return core_errors.ErrInvalidRecurrenceFields
	}
	if *e.DayOfWeek < 1 || *e.DayOfWeek > DaysPerWeek {
		return core_errors.ErrInvalidRecurrenceWeekday
	}
	if week := *e.WeekOfMonth; week < -1 || week == 0 || week > 5 {
		return core_errors.ErrInvalidRecurrenceWeek
	}
	return nil
}

// validateAnnualDate mirrors the month and day_of_month range checks.
func (e RecurringException) validateAnnualDate() error {
	month, day := *e.Month, *e.DayOfMonth
	if month < 1 || month > 12 {
		return core_errors.ErrInvalidRecurrenceMonth
	}
	maxDay := daysInMonth(time.Month(month), 2024)
	if day < 1 || day > maxDay {
		return core_errors.ErrInvalidRecurrenceDay
	}
	return nil
}

// daysInMonth returns the number of days of month in year.
func daysInMonth(month time.Month, year int) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// validateOptionalURL checks that an optional URL is an http(s) URL, mirroring
// the source_url constraints.
func validateOptionalURL(value *string) error {
	if value == nil {
		return nil
	}
	return ValidateURL(*value)
}
