package domain

import (
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

type TripPatch struct {
	Name             Nullable[string]
	PlanningArea     Nullable[string]
	StartCoordinates Nullable[Coordinates]

	StartDate Nullable[time.Time]
	EndDate   Nullable[time.Time]

	DailySchedule    Nullable[DailySchedule]
	MealRequirements Nullable[[]MealRequirement]

	Budget    Nullable[Money]
	Interests Nullable[[]Interest]
	TimeZone  Nullable[string]

	OwnerID int64
	Version int64
}

func (t *TripPatch) Validate() error {
	if t == nil {
		return core_errors.ErrNilTripPatch
	}
	if err := validateID(t.OwnerID); err != nil {
		return err
	}
	if err := validateVersion(t.Version); err != nil {
		return err
	}
	if t.Name.Set {
		if t.Name.Value == nil {
			return core_errors.ErrInvalidArgument
		}
		if err := validateTripName(*t.Name.Value); err != nil {
			return err
		}
	}
	if t.PlanningArea.Set {
		if t.PlanningArea.Value == nil {
			return core_errors.ErrInvalidArgument
		}
		if err := validatePlanningArea(*t.PlanningArea.Value); err != nil {
			return err
		}
	}
	if t.StartCoordinates.Set {
		if t.StartCoordinates.Value == nil {
			return core_errors.ErrInvalidArgument
		}
		if err := validateCoordinates(*t.StartCoordinates.Value); err != nil {
			return err
		}
	}

	if t.StartDate.Set {
		if t.StartDate.Value == nil {
			return core_errors.ErrInvalidArgument
		}
		if err := validateTripStartDate(*t.StartDate.Value); err != nil {
			return err
		}
	}
	if t.EndDate.Set {
		if t.EndDate.Value == nil {
			return core_errors.ErrInvalidArgument
		}
		if err := validateTripEndDate(*t.EndDate.Value); err != nil {
			return err
		}
	}
	if t.StartDate.Set && t.EndDate.Set {
		if t.StartDate.Value != nil && t.EndDate.Value != nil {
			if t.StartDate.Value.After(*t.EndDate.Value) {
				return core_errors.ErrInvalidTripEndDate
			}
		}
	}

	if t.DailySchedule.Set {
		if t.DailySchedule.Value == nil {
			return core_errors.ErrInvalidArgument
		}
		if err := t.DailySchedule.Value.Validate(); err != nil {
			return err
		}
	}

	if t.MealRequirements.Set {
		if t.MealRequirements.Value == nil {
			return core_errors.ErrInvalidArgument
		}
		for _, mealRequirement := range *t.MealRequirements.Value {
			if err := mealRequirement.Validate(); err != nil {
				return err
			}
		}
	}

	if t.Budget.Set {
		if t.Budget.Value == nil {
			return core_errors.ErrInvalidArgument
		}
		if err := validateBudget(*t.Budget.Value); err != nil {
			return err
		}
	}
	if t.Interests.Set {
		if t.Interests.Value == nil {
			return core_errors.ErrInvalidArgument
		}
		if err := validateInterests(*t.Interests.Value); err != nil {
			return err
		}
	}
	if t.TimeZone.Set {
		if t.TimeZone.Value == nil {
			return core_errors.ErrInvalidArgument
		}
		if err := validateTimeZone(*t.TimeZone.Value); err != nil {
			return err
		}
	}

	return nil
}

func NewTripPatch(
	ownerID int64,
	version int64,
	name Nullable[string],
	planningArea Nullable[string],
	startCoordinates Nullable[Coordinates],
	startDate Nullable[time.Time],
	endDate Nullable[time.Time],
	dailySchedule Nullable[DailySchedule],
	mealRequirements Nullable[[]MealRequirement],
	budget Nullable[Money],
	interests Nullable[[]Interest],
	timeZone Nullable[string],
) *TripPatch {
	return &TripPatch{
		OwnerID:          ownerID,
		Version:          version,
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
