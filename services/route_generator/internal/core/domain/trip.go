package domain

import (
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"
)

// Trip is the traveler's request: where and when to plan, the daily window,
// meal requirements, budget and interests.
type Trip struct {
	Name         string
	PlanningArea string

	// StartDate and EndDate must be equal and not in the past; the planner
	// currently builds a single-day itinerary.
	StartDate time.Time
	EndDate   time.Time

	DailySchedule    DailySchedule
	MealRequirements []MealRequirement

	Budget   Money
	TimeZone string

	Interests []Interest

	StartCoordinates Coordinates
}

// Validate checks that the trip is non-nil, has a non-empty name and planning
// area, valid start coordinates, future and equal start and end dates, a valid
// daily schedule, valid meal requirements, a positive RUB budget, allowed
// interests and the Europe/Moscow time zone. It returns ErrNilTrip or the first
// field error; all match with errors.Is.
func (t *Trip) Validate() error {
	if t == nil {
		return core_errors.ErrNilTrip
	}
	if err := validateTripName(t.Name); err != nil {
		return err
	}
	if err := validatePlanningArea(t.PlanningArea); err != nil {
		return err
	}
	if err := validateCoordinates(t.StartCoordinates); err != nil {
		return err
	}
	if err := validateTripStartDate(t.StartDate); err != nil {
		return err
	}
	if err := validateTripEndDate(t.EndDate); err != nil {
		return err
	}
	if err := validateTripDatesOrder(t.StartDate, t.EndDate); err != nil {
		return err
	}
	if err := t.DailySchedule.Validate(); err != nil {
		return err
	}
	for _, mealRequirement := range t.MealRequirements {
		if err := mealRequirement.Validate(); err != nil {
			return err
		}
	}
	if err := validateBudget(t.Budget); err != nil {
		return err
	}
	if err := validateInterests(t.Interests); err != nil {
		return err
	}
	if err := validateTimeZone(t.TimeZone); err != nil {
		return err
	}

	return nil
}

// NewTrip builds a Trip from its parts without validating it; call Validate
// before planning.
func NewTrip(
	name string,
	planningArea string,
	startCoordinates Coordinates,
	startDate time.Time,
	endDate time.Time,
	dailySchedule DailySchedule,
	mealRequirements []MealRequirement,
	budget Money,
	interests []Interest,
	timeZone string,
) *Trip {
	return &Trip{
		Name:             name,
		PlanningArea:     planningArea,
		StartCoordinates: startCoordinates,
		StartDate:        startDate,
		EndDate:          endDate,
		DailySchedule:    dailySchedule,
		MealRequirements: mealRequirements,
		Budget:           budget,
		Interests:        interests,
		TimeZone:         timeZone,
	}
}
