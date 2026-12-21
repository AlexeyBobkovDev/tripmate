package domain

// Place is a point of interest returned by the route generator.
type Place struct {
	CityName    string
	Name        string
	Description string
	PlaceType   PlaceType
	Categories  []Category
	Interests   []Interest
	Address     string
	// WebsiteURL and Phone are nil when the place has no such contact info.
	WebsiteURL   *string
	Phone        *string
	Status       string
	WorkingHours []WorkingHours

	ID                   int
	Latitude             float64
	Longitude            float64
	VisitDurationMinutes int
}
