package generate_route_dto

import (
	"time"

	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"
)

// Exception is a date-specific override of a place's opening hours.
type Exception struct {
	ExceptionDate time.Time
	domain.OpeningHours
}

func (e Exception) Validate() error {
	if err := e.OpeningHours.Validate(); err != nil {
		return core_errors.ErrInvalidWorkingHoursData
	}
	return nil
}
