package domain

import "time"

// WorkingHours is the opening hours of a place on a specific date.
type WorkingHours struct {
	Date   time.Time
	Status OpeningHoursStatus
	OpeningHours
}
