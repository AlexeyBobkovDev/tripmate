package domain

import (
	"strings"
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

// timeNow returns the current UTC time. Tests override it to make date
// validation deterministic.
var timeNow = func() time.Time { return time.Now().UTC() }

func validateTripStartDate(startDate time.Time) error {
	if startDate.IsZero() {
		return core_errors.ErrInvalidTripStartDate
	}
	if startDate.Before(timeNow()) {
		return core_errors.ErrInvalidTripStartDate
	}
	return nil
}

func validateTripEndDate(endDate time.Time) error {
	if endDate.IsZero() {
		return core_errors.ErrInvalidTripEndDate
	}
	if endDate.Before(timeNow()) {
		return core_errors.ErrInvalidTripEndDate
	}
	return nil
}

// validateTripDatesOrder checks that the trip is a single day (start equals
// end), starts after it was created, and has consistent system timestamps.
func validateTripDatesOrder(
	startDate,
	endDate time.Time,
	createdAt,
	updatedAt time.Time,
	deletedAt *time.Time,
) error {
	if !startDate.Equal(endDate) {
		return core_errors.ErrInvalidTripEndDate
	}

	if startDate.Before(createdAt) || startDate.Equal(createdAt) {
		return core_errors.ErrInvalidTripStartDate
	}

	return validateSystemDatesOrder(createdAt, updatedAt, deletedAt)
}

func validateBudget(budget Money) error {
	return budget.Validate()
}

// maxTripTextLength matches app.trips.name and app.trips.planning_area
// VARCHAR(100). PostgreSQL counts characters, so the limit is checked in runes.
const maxTripTextLength = 100

func validateTripName(name string) error {
	length := len([]rune(strings.TrimSpace(name)))
	if length == 0 || length > maxTripTextLength {
		return core_errors.ErrInvalidTripName
	}
	return nil
}

func validatePlanningArea(planningArea string) error {
	length := len([]rune(strings.TrimSpace(planningArea)))
	if length == 0 || length > maxTripTextLength {
		return core_errors.ErrInvalidPlanningArea
	}
	return nil
}

func validateCoordinates(coordinates Coordinates) error {
	return coordinates.Validate()
}

func validateInterests(interests []Interest) error {
	if len(interests) == 0 {
		return core_errors.ErrInvalidInterest
	}

	for _, interest := range interests {
		if len([]rune(strings.TrimSpace(string(interest)))) == 0 {
			return core_errors.ErrInvalidInterest
		}
		if _, ok := AllowedInterests[interest]; !ok {
			return core_errors.ErrUnsupportedInterest
		}
	}
	return nil
}

// validateTimeZone checks that timeZone is a resolvable IANA zone. Only
// Europe/Moscow is currently supported.
func validateTimeZone(timeZone string) error {
	if len([]rune(strings.TrimSpace(timeZone))) == 0 {
		return core_errors.ErrInvalidTimeZone
	}
	if _, err := time.LoadLocation(timeZone); err != nil {
		return core_errors.ErrUnsupportedTimezone
	}
	if timeZone != "Europe/Moscow" {
		return core_errors.ErrUnsupportedTimezone
	}
	return nil
}

func validateTripStartTime(startTime time.Time) error {
	if startTime.IsZero() {
		return core_errors.ErrInvalidTripStartTime
	}
	if startTime.Before(timeNow()) {
		return core_errors.ErrInvalidTripStartTime
	}
	return nil
}

func validateTripEndTime(endTime time.Time) error {
	if endTime.IsZero() {
		return core_errors.ErrInvalidTripEndTime
	}
	if endTime.Before(timeNow()) {
		return core_errors.ErrInvalidTripEndTime
	}
	return nil
}
