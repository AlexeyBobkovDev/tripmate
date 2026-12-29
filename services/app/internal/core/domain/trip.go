package domain

import (
	"fmt"
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

// Trip is a planned journey owned by a user.
type Trip struct {
	MealRequirements []MealRequirement
	DailySchedule    DailySchedule

	StartDate time.Time
	EndDate   time.Time

	CreatedAt time.Time
	UpdatedAt time.Time
	// DeletedAt is nil until the trip is soft-deleted.
	DeletedAt *time.Time

	Budget Money

	Name         string
	PlanningArea string

	TimeZone string

	Interests []Interest

	StartCoordinates Coordinates

	ID      int64
	OwnerID int64
	// Version is the optimistic-lock version, incremented on every update.
	Version int64
}

// Validate checks the trip's identity, schedule, budget, interests, time zone,
// and timestamps. It returns ErrNilTrip for a nil receiver; all sentinel errors
// match with errors.Is.
func (t *Trip) Validate() error {
	if t == nil {
		return core_errors.ErrNilTrip
	}
	if err := t.validateStartDate(); err != nil {
		return err
	}
	if err := t.validateEndDate(); err != nil {
		return err
	}
	if err := t.validateBase(); err != nil {
		return err
	}
	return nil
}

func (t *Trip) validateBase() error {
	if err := t.validateIdentity(); err != nil {
		return err
	}
	if err := t.validateSchedule(); err != nil {
		return err
	}

	return t.validateTail()
}

func (t *Trip) validateIdentity() error {
	if err := validateID(t.ID); err != nil {
		return err
	}
	if err := validateID(t.OwnerID); err != nil {
		return err
	}
	if err := validateVersion(t.Version); err != nil {
		return err
	}
	if err := validateTripName(t.Name); err != nil {
		return err
	}
	if err := validatePlanningArea(t.PlanningArea); err != nil {
		return err
	}

	return validateCoordinates(t.StartCoordinates)
}

func (t *Trip) validateSchedule() error {
	if err := t.DailySchedule.Validate(); err != nil {
		return err
	}
	for _, mealRequirement := range t.MealRequirements {
		if err := mealRequirement.Validate(); err != nil {
			return err
		}
	}

	return nil
}

func (t Trip) validateStartDate() error {
	return validateTripStartDate(t.StartDate)
}

func (t Trip) validateEndDate() error {
	return validateTripEndDate(t.EndDate)
}

func (t *Trip) validateTail() error {
	if err := validateBudget(t.Budget); err != nil {
		return err
	}
	if err := validateInterests(t.Interests); err != nil {
		return err
	}
	if err := validateTimeZone(t.TimeZone); err != nil {
		return err
	}
	if err := validateCreatedAt(t.CreatedAt); err != nil {
		return err
	}
	if err := validateUpdatedAt(t.UpdatedAt); err != nil {
		return err
	}
	if err := validateDeletedAt(t.DeletedAt); err != nil {
		return err
	}

	return validateTripDatesOrder(t.StartDate, t.EndDate, t.CreatedAt, t.UpdatedAt, t.DeletedAt)
}

// ApplyPatch validates patch, merges its set fields into the trip, and
// validates the result. The trip's Version must equal patch.Version or
// ErrDifferentVersions is returned. The trip is modified only on success; on
// error it is left unchanged.
func (t *Trip) ApplyPatch(patch *TripPatch) error {
	if t == nil {
		return core_errors.ErrNilTrip
	}
	if err := patch.Validate(); err != nil {
		return fmt.Errorf("validate trip patch: %w", err)
	}

	tmp := *t

	if tmp.Version != patch.Version {
		return core_errors.ErrDifferentVersions
	}

	if patch.Name.Set {
		tmp.Name = *patch.Name.Value
	}
	if patch.PlanningArea.Set {
		tmp.PlanningArea = *patch.PlanningArea.Value
	}
	if patch.StartCoordinates.Set {
		tmp.StartCoordinates = *patch.StartCoordinates.Value
	}
	if patch.StartDate.Set {
		tmp.StartDate = *patch.StartDate.Value
		if err := tmp.validateStartDate(); err != nil {
			return err
		}
	}
	if patch.EndDate.Set {
		tmp.EndDate = *patch.EndDate.Value
		if err := tmp.validateEndDate(); err != nil {
			return err
		}
	}
	if patch.DailySchedule.Set {
		tmp.DailySchedule = *patch.DailySchedule.Value
	}
	if patch.MealRequirements.Set {
		tmp.MealRequirements = *patch.MealRequirements.Value
	}
	if patch.Budget.Set {
		tmp.Budget = *patch.Budget.Value
	}
	if patch.Interests.Set {
		tmp.Interests = *patch.Interests.Value
	}
	if patch.TimeZone.Set {
		tmp.TimeZone = *patch.TimeZone.Value
	}

	if err := tmp.validateBase(); err != nil {
		return fmt.Errorf("validate patched trip: %w", err)
	}

	*t = tmp

	return nil
}

// NewTrip builds a Trip from persisted fields, including its identity,
// version, and timestamps.
func NewTrip(
	id int64,
	ownerID int64,
	version int64,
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
	createdAt time.Time,
	updatedAt time.Time,
	deletedAt *time.Time,
) *Trip {
	return &Trip{
		ID:               id,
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
		CreatedAt:        createdAt,
		UpdatedAt:        updatedAt,
		DeletedAt:        deletedAt,
	}
}
