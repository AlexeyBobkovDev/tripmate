package domain

type Place struct {
	ID                   int
	CityName             string
	Name                 string
	Description          string
	PlaceType            PlaceType
	Categories           []Category
	Interests            []Interest
	Latitude             float64
	Longitude            float64
	Address              string
	WebsiteURL           *string
	Phone                *string
	VisitDurationMinutes int
	Status               string
	OpeningHours         []Schedule
	Exceptions           []Exception
}
