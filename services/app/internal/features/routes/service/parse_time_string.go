package routes_service

import (
	"fmt"
	"time"
)

// parseTimeString parses an "HH:MM" wall-clock time into a time.Time anchored
// to 1970-01-01 UTC so it can be safely encoded as a protobuf Timestamp.
func parseTimeString(timeStr string) (time.Time, error) {
	parsedTime, err := time.Parse("15:04", timeStr)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse time %q: %w", timeStr, err)
	}

	return time.Date(1970, time.January, 1, parsedTime.Hour(), parsedTime.Minute(), 0, 0, time.UTC), nil
}
