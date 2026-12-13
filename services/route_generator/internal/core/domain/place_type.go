package domain

// PlaceType describes how a place is experienced, such as indoors or outdoors.
type PlaceType string

const (
	PlaceTypeExterior   = "exterior"
	PlaceTypeInterior   = "interior"
	PlaceTypeGuidedTour = "guided_tour"
	PlaceTypeEvent      = "event"
)
