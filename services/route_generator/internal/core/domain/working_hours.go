package domain

import "time"

// WorkingHours is the opening hours of a place on a specific date. Date
// identifies the day the hours apply to.
type WorkingHours struct {
	Date time.Time
	OpeningHours
}
