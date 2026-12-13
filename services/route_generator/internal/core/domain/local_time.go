package domain

import (
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"
)

// LocalTime is a wall-clock time of day in HH:MM format.
type LocalTime string

// Validate checks that the value parses as HH:MM with hours 00-23 and minutes
// 00-59. It returns ErrInvalidLocalTime, ErrInvalidLocalTimeHours or
// ErrInvalidLocalTimeMinutes, which match with errors.Is.
func (lt LocalTime) Validate() error {
	localTime, err := time.Parse("15:04", string(lt))
	if err != nil {
		return core_errors.ErrInvalidLocalTime
	}

	if localTime.Hour() < 0 || localTime.Hour() > 23 {
		return core_errors.ErrInvalidLocalTimeHours
	}
	if localTime.Minute() < 0 || localTime.Minute() > 59 {
		return core_errors.ErrInvalidLocalTimeMinutes
	}
	return nil
}

// MinutesSinceMidnight returns the number of minutes elapsed since midnight, or
// ErrInvalidLocalTime when the value is not a valid HH:MM time.
func (lt LocalTime) MinutesSinceMidnight() (int, error) {
	localTime, err := time.Parse("15:04", string(lt))
	if err != nil {
		return 0, core_errors.ErrInvalidLocalTime
	}
	return localTime.Hour()*60 + localTime.Minute(), nil
}
