package domain

import (
	"errors"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/errors"
)

const (
	// MinutesPerDay is the number of minutes in one day.
	MinutesPerDay = 24 * 60
	// DaysPerWeek is the number of days in a week.
	DaysPerWeek = 7
)

// joinError joins err with next, dropping nils.
func joinError(err, next error) error {
	if err == nil {
		return next
	}
	if next == nil {
		return err
	}
	return errors.Join(err, next)
}

// DayOffset returns the first minute of an ISO weekday inside a week
// (Monday = 1), matching the place_opening_hours encoding.
func DayOffset(dayOfWeek int) int {
	return (dayOfWeek - 1) * MinutesPerDay
}

// OpeningHours is one weekly row of route_generator.place_opening_hours.
// Times are minutes from the start of the week: a close after midnight may
// pass the end of its day.
type OpeningHours struct {
	// OpensAt and ClosesAt are nil when IsClosed is true.
	OpensAt  *int
	ClosesAt *int
	// DayOfWeek is the ISO weekday, Monday = 1.
	DayOfWeek int
	// IsClosed marks a day without opening times.
	IsClosed bool
}

// Validate mirrors the place_time_correspondence constraint: a closed day has
// no times, an open day has ordered times inside its day and at most one day
// long.
func (h OpeningHours) Validate() error {
	if h.DayOfWeek < 1 || h.DayOfWeek > DaysPerWeek {
		return core_errors.ErrInvalidDayOfWeek
	}
	if h.IsClosed {
		if h.OpensAt != nil || h.ClosesAt != nil {
			return core_errors.ErrInvalidOpeningHours
		}
		return nil
	}
	if h.OpensAt == nil || h.ClosesAt == nil {
		return core_errors.ErrInvalidOpeningHours
	}

	opens, closes := *h.OpensAt, *h.ClosesAt
	inDay := opens >= DayOffset(h.DayOfWeek) && opens <= h.DayOfWeek*MinutesPerDay-1
	if !inDay || closes <= opens || closes > opens+MinutesPerDay {
		return core_errors.ErrInvalidOpeningHours
	}
	return nil
}

// OpeningHourInterval is one time range of an opening hour exception. Both
// times are nil for a full-day effect, otherwise they are minutes from
// midnight with a close after midnight allowed.
type OpeningHourInterval struct {
	OpensAt  *int
	ClosesAt *int
}

// Validate mirrors the exception interval constraints: either both times are
// nil or both are set with a start inside the day and a bounded ordered range.
func (i OpeningHourInterval) Validate() error {
	if i.OpensAt == nil && i.ClosesAt == nil {
		return nil
	}
	if i.OpensAt == nil || i.ClosesAt == nil {
		return core_errors.ErrInvalidExceptionInterval
	}

	opens, closes := *i.OpensAt, *i.ClosesAt
	if opens < 0 || opens > MinutesPerDay-1 || closes <= opens || closes > opens+MinutesPerDay {
		return core_errors.ErrInvalidExceptionInterval
	}
	return nil
}
