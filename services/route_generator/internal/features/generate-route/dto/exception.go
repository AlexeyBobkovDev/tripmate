package generate_route_dto

import (
	"time"

	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"
)

// Exception is a date-specific override of a place's opening hours.
type Exception struct {
	ExceptionDate time.Time
	domain.OpeningHours
}
