package generate_route_dto

import "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"

type Schedule struct {
	domain.OpeningHours
	WeekDayNumber int
}
