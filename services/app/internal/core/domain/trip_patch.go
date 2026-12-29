package domain

import (
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

// TripPatch carries optional trip updates; only fields with Set true are
// applied.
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

// Validate checks the owner, version, and every set field, and that a patched
// start date does not fall after a patched end date. It returns
// ErrNilTripPatch for a nil receiver; all sentinel errors match with errors.Is.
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
	if err := validateNullable(t.Name, validateTripName); err != nil {
		return err
	}
	if err := validateNullable(t.PlanningArea, validatePlanningArea); err != nil {
		return err
	}
	if err := validateNullable(t.StartCoordinates, validateCoordinates); err != nil {
		return err
	}
	if err := validateNullable(t.StartDate, validateTripStartDate); err != nil {
		return err
	}
	if err := validateNullable(t.EndDate, validateTripEndDate); err != nil {
		return err
	}
	if err := validatePatchedDateRange(t.StartDate, t.EndDate); err != nil {
		return err
	}
	if err := validateNullable(t.DailySchedule, DailySchedule.Validate); err != nil {
		return err
	}
	if err := validateNullable(t.MealRequirements, validateMealRequirements); err != nil {
		return err
	}
	if err := validateNullable(t.Budget, validateBudget); err != nil {
		return err
	}
	if err := validatePatchedInterests(t.Interests); err != nil {
		return err
	}
	if err := validateNullable(t.TimeZone, validateTimeZone); err != nil {
		return err
	}

	return nil
}

func validatePatchedInterests(interests Nullable[[]Interest]) error {
	if err := validateNullable(interests, validateInterests); err != nil {
		return err
	}
	if interests.Set && len(*interests.Value) == 0 {
		return core_errors.ErrInvalidInterest
	}

	return nil
}

func validatePatchedDateRange(startDate, endDate Nullable[time.Time]) error {
	if !startDate.Set || !endDate.Set || startDate.Value == nil || endDate.Value == nil {
		return nil
	}
	if startDate.Value.After(*endDate.Value) {
		return core_errors.ErrInvalidTripEndDate
	}

	return nil
}

func validateMealRequirements(mealRequirements []MealRequirement) error {
	for _, mealRequirement := range mealRequirements {
		if err := mealRequirement.Validate(); err != nil {
			return err
		}
	}

	return nil
}

// NewTripPatch builds a TripPatch from the owner and version it targets plus
// the optional field updates.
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
