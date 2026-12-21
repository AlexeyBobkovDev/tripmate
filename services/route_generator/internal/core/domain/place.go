package domain

// Place is a candidate point of interest with its metadata and opening hours.
// WebsiteURL and Phone are nil when unknown, and WorkingHours holds the hours
// resolved for the planned dates.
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
	Latitude             float64 // degrees
	Longitude            float64 // degrees
	VisitDurationMinutes int     // expected visit length in minutes
}
