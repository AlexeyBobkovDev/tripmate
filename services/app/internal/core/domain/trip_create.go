package domain

import (
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

type TripCreate struct {
	MealRequirements []MealRequirement
	DailySchedule    DailySchedule
	StartDate        time.Time
	EndDate          time.Time

	Budget Money

	Name         string
	PlanningArea string

	TimeZone string

	Interests []Interest

	StartCoordinates Coordinates
	OwnerID          int64
}

func (t *TripCreate) Validate() error {
	if t == nil {
		return core_errors.ErrNilTripCreate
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

	if err := t.validateDates(); err != nil {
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

func (t *TripCreate) validateDates() error {
	if err := validateTripStartDate(t.StartDate); err != nil {
		return err
	}
	if t.StartDate.Before(time.Now()) {
		return core_errors.ErrInvalidTripStartDate
	}
	if err := validateTripEndDate(t.EndDate); err != nil {
		return err
	}
	if t.EndDate.Before(time.Now()) {
		return core_errors.ErrInvalidTripEndDate
	}
	if !t.StartDate.Equal(t.EndDate) {
		return core_errors.ErrInvalidTripEndDate
	}

	return nil
}

func NewTripCreate(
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
) *TripCreate {
	return &TripCreate{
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
