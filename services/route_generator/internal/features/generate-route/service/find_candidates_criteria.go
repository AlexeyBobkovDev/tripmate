package generate_route_service

import (
	"time"

	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"
)

// FindCandidatesCriteria selects the candidate places used to build a route.
type FindCandidatesCriteria struct {
	Date      time.Time
	CityName  string
	Interests []domain.Interest
}
