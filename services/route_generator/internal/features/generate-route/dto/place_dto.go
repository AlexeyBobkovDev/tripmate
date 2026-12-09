package generate_route_dto

import "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"

type PlaceRecord struct {
	ID                   int
	CityName             string
	Name                 string
	Description          string
	PlaceType            domain.PlaceType
	Categories           []domain.Category
	Interests            []domain.Interest
	Latitude             float64
	Longitude            float64
	Address              string
	WebsiteURL           *string
	Phone                *string
	VisitDurationMinutes int
	OpeningHoursStatus   domain.OpeningHoursStatus
	Status               string
	Schedule             []Schedule
	Exceptions           []Exception
}
