package generate_route_service

import (
	"time"

	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"
)

type FindCandidatesCriteria struct {
	Date      time.Time
	CityName  string
	Interests []domain.Interest
}
