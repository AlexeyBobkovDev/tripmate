package generate_route_dto

import "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"

// PlaceRecord is a place row loaded from PostgreSQL together with its weekly
// schedule and date exceptions.
type PlaceRecord struct {
	CityName           string
	Name               string
	Description        string
	PlaceType          domain.PlaceType
	Categories         []domain.Category
	Interests          []domain.Interest
	Address            string
	WebsiteURL         *string
	Phone              *string
	OpeningHoursStatus domain.OpeningHoursStatus
	Status             string
	Schedule           []Schedule
	Exceptions         []Exception

	ID                   int64
	Latitude             float64
	Longitude            float64
	VisitDurationMinutes int
}
