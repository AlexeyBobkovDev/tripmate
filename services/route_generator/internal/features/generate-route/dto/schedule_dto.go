package generate_route_dto

import "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"

// Schedule is one weekday's opening hours for a place. WeekDayNumber is
// 1-based with Monday as 1.
type Schedule struct {
	domain.OpeningHours
	WeekDayNumber int
}
