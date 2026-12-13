package domain

import (
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"
)

// MealType identifies a meal slot in the daily plan.
type MealType string

const (
	MealBreakfast MealType = "breakfast"
	MealLunch     MealType = "lunch"
	MealDinner    MealType = "dinner"
)

// MealRequirement describes a meal the itinerary must schedule: its type,
// allowed time window, budget and duration.
type MealRequirement struct {
	Type     MealType      `json:"meal_type"`
	Window   TimeWindow    `json:"window"`
	Budget   Money         `json:"budget"`
	Duration time.Duration `json:"duration_minutes"`
}

// Validate checks that the requirement is non-nil, has a supported meal type, a
// valid time window, a positive duration that fits inside the window, and a
// valid budget. It returns ErrNilMealRequirement, ErrUnsupportedMealType,
// ErrInvalidMealTimeDuration, ErrInvalidMealTimeEndTime or a window/budget
// error; all match with errors.Is.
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

// TimeWindow is a start/end pair of local times describing an interval of the day.
type TimeWindow struct {
	Start LocalTime `json:"start"    example:"09:00"`
	End   LocalTime `json:"end"      example:"18:00"`
}

// Validate checks that both bounds are valid times and that the start is before
// the end. It returns ErrInvalidTripEndTime when the window is empty or
// inverted; every error matches with errors.Is.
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
