package domain

import (
	"encoding/json"
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

// MealType identifies a meal, such as breakfast or dinner.
type MealType string

const (
	MealBreakfast MealType = "breakfast"
	MealLunch     MealType = "lunch"
	MealDinner    MealType = "dinner"
)

// MealRequirement describes a meal the traveler wants during a trip: a time
// window, meal type, budget, and duration.
type MealRequirement struct {
	Window   TimeWindow    `json:"window"`
	Type     MealType      `json:"meal_type"                               example:"breakfast"`
	Budget   Money         `json:"budget"`
	Duration time.Duration `json:"duration_minutes"  swaggertype:"integer" example:"60"`
}

// MarshalJSON encodes the requirement with the duration expressed in whole
// minutes.
func (m MealRequirement) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Window   TimeWindow `json:"window"`
		Type     MealType   `json:"meal_type"`
		Budget   Money      `json:"budget"`
		Duration int64      `json:"duration_minutes"`
	}{m.Window, m.Type, m.Budget, int64(m.Duration / time.Minute)})
}

// Validate checks that the meal type is supported, the time window is valid,
// the duration is positive and fits the window, and the budget is valid. It
// returns ErrNilMealRequirement for a nil receiver, ErrUnsupportedMealType,
// ErrInvalidMealTimeDuration, or ErrInvalidMealTimeEndTime; all sentinel errors
// match with errors.Is.
func (ml *MealRequirement) Validate() error {
	if ml == nil {
		return core_errors.ErrNilMealRequirement
	}
	if err := validateMealType(ml.Type); err != nil {
		return err
	}

	if err := ml.Window.Validate(); err != nil {
		return err
	}

	if ml.Duration <= 0 {
		return core_errors.ErrInvalidMealTimeDuration
	}

	startMinutes, err := ml.Window.Start.MinutesSinceMidnight()
	if err != nil {
		return err
	}

	endMinutes, err := ml.Window.End.MinutesSinceMidnight()
	if err != nil {
		return err
	}

	windowDuration := time.Duration(endMinutes-startMinutes) * time.Minute
	if ml.Duration > windowDuration {
		return core_errors.ErrInvalidMealTimeEndTime
	}

	if err := ml.Budget.Validate(); err != nil {
		return err
	}

	return nil
}

// TimeWindow is a start-end pair of local times.
type TimeWindow struct {
	Start LocalTime `json:"start"    example:"09:00"`
	End   LocalTime `json:"end"      example:"18:00"`
}

// Validate checks that both times are valid and that Start is before End. It
// returns ErrInvalidTripEndTime when the window is empty or inverted.
func (tw TimeWindow) Validate() error {
	if err := tw.Start.Validate(); err != nil {
		return err
	}
	if err := tw.End.Validate(); err != nil {
		return err
	}
	startMinutes, err := tw.Start.MinutesSinceMidnight()
	if err != nil {
		return err
	}

	endMinutes, err := tw.End.MinutesSinceMidnight()
	if err != nil {
		return err
	}

	if startMinutes >= endMinutes {
		return core_errors.ErrInvalidTripEndTime
	}
	return nil
}
