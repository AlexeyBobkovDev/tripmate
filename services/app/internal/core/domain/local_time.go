package domain

import (
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

// LocalTime is a wall-clock time of day in "HH:MM" format.
type LocalTime string

// Validate parses the time and checks that its hour and minute are in range. It
// returns ErrInvalidLocalTime, ErrInvalidLocalTimeHours, or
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

// MinutesSinceMidnight returns the time as minutes elapsed since midnight. It
// returns ErrInvalidLocalTime when the value is not in "HH:MM" format.
func (lt LocalTime) MinutesSinceMidnight() (int, error) {
	localTime, err := time.Parse("15:04", string(lt))
	if err != nil {
		return 0, core_errors.ErrInvalidLocalTime
	}
	return localTime.Hour()*60 + localTime.Minute(), nil
}
