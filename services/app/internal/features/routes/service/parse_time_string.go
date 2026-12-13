package routes_service

import (
	"fmt"
	"time"
)

// parseTimeString parses an "HH:MM" wall-clock time into a time.Time on the zero
// date.
func parseTimeString(timeStr string) (time.Time, error) {
	parsedTime, err := time.Parse("15:04", timeStr)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse time %q: %w", timeStr, err)
	}

	return parsedTime, nil
}
