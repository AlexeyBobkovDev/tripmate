package generate_route_dto

import "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"

// Schedule is one weekday's opening hours for a place.
type Schedule struct {
	domain.OpeningHours
	WeekDayNumber int
}
