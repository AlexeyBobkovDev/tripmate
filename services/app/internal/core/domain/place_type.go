package domain

// PlaceType classifies how a place is visited, for example exterior or guided
// tour.
type PlaceType string

const (
	PlaceTypeExterior   = "exterior"
	PlaceTypeInterior   = "interior"
	PlaceTypeGuidedTour = "guided_tour"
	PlaceTypeEvent      = "event"
)
