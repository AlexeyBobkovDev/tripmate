package generate_route_dto

import (
	"time"

	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"
)

type Exception struct {
	ExceptionDate time.Time
	domain.OpeningHours
}
