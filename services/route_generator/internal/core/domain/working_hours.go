package domain

import "time"

type WorkingHours struct {
	Date time.Time
	OpeningHours
}
