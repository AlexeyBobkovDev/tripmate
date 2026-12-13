package domain

// Place is a candidate point of interest with its metadata and opening hours.
type Place struct {
	CityName           string
	Name               string
	Description        string
	PlaceType          PlaceType
	Categories         []Category
	Interests          []Interest
	Address            string
	WebsiteURL         *string
	Phone              *string
	OpeningHoursStatus OpeningHoursStatus
	Status             string
	WorkingHours       []WorkingHours

	ID                   int64
	Latitude             float64
	Longitude            float64
	VisitDurationMinutes int
}
